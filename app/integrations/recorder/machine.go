/*
|--------------------------------------------------------------------------
| The Recording Machine
|--------------------------------------------------------------------------
|
| A recording takes a minute or two, so nobody waits on one request for
| it: a job is handed in under an id the caller made up, asked about, and
| collected. A machine makes one video at a time, because a screen that
| shares its processors drops pictures. What a job leaves is kept until
| it is deleted or has not been asked about for a while.
|
*/

package recorder

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"sync"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/process"
	"github.com/dimmihq/dimmi/framework/screen"

	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
Where a job is.
*/
const (
	StateWaiting = "waiting"
	StateFilming = "filming"
	StateFilmed  = "filmed"
	StateMaking  = "making"
	StateMade    = "made"
	StateFailed  = "failed"
)

/*
Why a job failed: a step could not be repeated, the plan or style does
not fit, or something broke.
*/
const (
	FailedLost   = "lost"
	FailedPlan   = "plan"
	FailedBroken = "broken"
)

/*
How long filming and making may take, and how long a job that nobody
asks about is kept.
*/
const (
	filmMost = 6 * time.Minute
	makeMost = 12 * time.Minute
	keptFor  = 30 * time.Minute
)

/*
ErrBusy means a job is still being worked on, and ErrNoJob that there is
none under an id.
*/
var (
	ErrBusy  = errors.New("recorder: the job is not ready for that")
	ErrNoJob = errors.New("recorder: there is no such job")
)

/*
Status is where a job is and what it made so far. Seconds is how long
the machine has worked on it.
*/
type Status struct {
	State   string     `json:"state"`
	Failure string     `json:"failure,omitempty"`
	Reason  string     `json:"reason,omitempty"`
	Take    *film.Take `json:"take,omitempty"`
	Result  *Result    `json:"result,omitempty"`
	Seconds float64    `json:"seconds"`
}

/*
job is one video, from its recording on.
*/
type job struct {
	scratch *process.Scratch
	status  Status
	asked   time.Time
	stop    context.CancelFunc
}

/*
Machine does the jobs.
*/
type Machine struct {
	Programs screen.Programs
	Clock    clock.Clock

	busy chan struct{}
	mu   sync.Mutex
	jobs map[string]*job
}

/*
NewMachine returns a machine with nothing to do.
*/
func NewMachine(programs screen.Programs, c clock.Clock) *Machine {
	return &Machine{Programs: programs, Clock: c, busy: make(chan struct{}, 1), jobs: map[string]*job{}}
}

/*
Film starts a recording under an id. Asking twice for the same one does
nothing the second time.
*/
func (m *Machine) Film(ctx context.Context, id string, in film.Shoot) error {
	m.sweep()

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.jobs[id] != nil {
		return nil
	}

	j, err := m.add(id)
	if err != nil {
		return err
	}

	m.start(ctx, j, work{StateWaiting, StateFilming, StateFilmed, filmMost}, func(ctx context.Context, s *stage) error {
		take, err := s.shoot(ctx, in)
		if err != nil {
			return err
		}

		if err := s.stills(ctx, take); err != nil {
			return err
		}

		m.mu.Lock()
		defer m.mu.Unlock()

		j.status.Take = &take

		return nil
	})

	return nil
}

/*
add adds a job. The caller holds the lock.
*/
func (m *Machine) add(id string) (*job, error) {
	scratch, err := process.NewScratch()
	if err != nil {
		return nil, fmt.Errorf("start a job: %w", err)
	}

	m.jobs[id] = &job{scratch: scratch, asked: m.Clock.Now()}

	return m.jobs[id], nil
}

/*
Make starts the video of a recording that is done, or one that needs no
recording. A plan that was refused can be sent again.
*/
func (m *Machine) Make(ctx context.Context, id string, in Script) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.jobs[id] == nil && in.Plan.Films() {
		return ErrNoJob
	}

	if m.jobs[id] == nil {
		added, err := m.add(id)
		if err != nil {
			return err
		}

		added.status.Take = &film.Take{}
	}

	j := m.jobs[id]

	if j.status.Take == nil || j.status.State == StateMaking || j.status.State == StateWaiting {
		return ErrBusy
	}

	take := *j.status.Take
	j.status.Result, j.status.Failure, j.status.Reason = nil, "", ""

	m.start(ctx, j, work{StateWaiting, StateMaking, StateMade, makeMost}, func(ctx context.Context, s *stage) error {
		result, err := s.render(ctx, take, in)
		if err != nil {
			return err
		}

		m.mu.Lock()
		defer m.mu.Unlock()

		j.status.Result = &result

		return nil
	})

	return nil
}

/*
work is the states of a job before, during and after a piece of work, and
how long that may take.
*/
type work struct {
	before, during, after string
	most                  time.Duration
}

/*
start does work on a job once the machine is free, on a stage of its
own. It goes on after the request that asked for it.
*/
func (m *Machine) start(ctx context.Context, j *job, w work, do func(ctx context.Context, s *stage) error) {
	ctx, stop := context.WithCancel(context.WithoutCancel(ctx))
	j.status.State, j.stop = w.before, stop

	go func() {
		defer stop()

		select {
		case m.busy <- struct{}{}:
		case <-ctx.Done():
			return
		}

		defer func() { <-m.busy }()

		m.set(j, w.during)

		ctx, cancel := context.WithTimeout(ctx, w.most)
		defer cancel()

		began := m.Clock.Now()
		err := m.perform(ctx, j, do)

		m.mu.Lock()
		defer m.mu.Unlock()

		j.status.Seconds += m.Clock.Now().Sub(began).Seconds()
		j.asked, j.status.State = m.Clock.Now(), w.after

		if err != nil {
			j.status.State, j.status.Failure, j.status.Reason = StateFailed, failure(err), err.Error()
		}
	}()
}

/*
perform opens a stage for a piece of work and leaves no browser behind.
*/
func (m *Machine) perform(ctx context.Context, j *job, do func(ctx context.Context, s *stage) error) error {
	s, err := openStage(ctx, m.Programs, m.Clock, j.scratch)
	if err != nil {
		return err
	}
	defer s.screen.Close()

	return do(ctx, s)
}

/*
set changes the state of a job.
*/
func (m *Machine) set(j *job, state string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	j.status.State = state
}

/*
failure is the kind of an error.
*/
func failure(err error) string {
	switch {
	case errors.Is(err, ErrLost):
		return FailedLost
	case errors.Is(err, film.ErrPlan), errors.Is(err, film.ErrStyle):
		return FailedPlan
	default:
		return FailedBroken
	}
}

/*
Status is where a job is.
*/
func (m *Machine) Status(id string) (Status, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	j := m.jobs[id]
	if j == nil {
		return Status{}, ErrNoJob
	}

	j.asked = m.Clock.Now()

	return j.status, nil
}

/*
Open returns a file a job made: a still of a screen by its number, the
video or its poster.
*/
func (m *Machine) Open(id, name string) (io.ReadSeekCloser, error) {
	m.mu.Lock()
	j := m.jobs[id]
	m.mu.Unlock()

	if j == nil {
		return nil, ErrNoJob
	}

	f, err := j.scratch.Open(name)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNoJob, err)
	}

	return f, nil
}

/*
Delete ends a job and removes everything it left.
*/
func (m *Machine) Delete(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if j := m.jobs[id]; j != nil {
		j.stop()
		delete(m.jobs, id)

		_ = j.scratch.Remove()
	}
}

/*
sweep deletes jobs nobody came back for.
*/
func (m *Machine) sweep() {
	m.mu.Lock()

	var old []string

	for id, j := range m.jobs {
		done := j.status.State == StateFilmed || j.status.State == StateMade || j.status.State == StateFailed
		if done && m.Clock.Now().Sub(j.asked) > keptFor {
			old = append(old, id)
		}
	}

	m.mu.Unlock()

	for _, id := range old {
		m.Delete(id)
	}
}

/*
stillName is the file of the still of a screen.
*/
func stillName(number int) string { return "still-" + strconv.Itoa(number) + ".jpg" }
