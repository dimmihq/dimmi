/*
|--------------------------------------------------------------------------
| The Queue
|--------------------------------------------------------------------------
|
| Callers the agent passed to the team wait here, the one who waited
| longest first. Whenever something changes, one process at a time walks
| the workspace's queue: it rings a free teammate for each caller, one
| teammate at a time in the order the inbox gives out messages, moves on
| from those who did not pick up, and tells every caller where they
| stand. A caller nobody is left to answer goes back to the agent, which
| says so and leaves the conversation with the team in the chat.
|
*/

package voicecalls

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/dimmihq/dimmi/framework/broadcasting"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/log"

	"github.com/dimmihq/dimmi/app/actions/assignment"
	"github.com/dimmihq/dimmi/app/actions/conversations"
	"github.com/dimmihq/dimmi/app/actions/notifications"
	"github.com/dimmihq/dimmi/app/auth/authz"
	appbroadcasting "github.com/dimmihq/dimmi/app/broadcasting"
	"github.com/dimmihq/dimmi/app/models"
)

/*
keepPlace is how long a caller nobody hears of keeps their place, wrapUp
how long a teammate rests between two calls, and turnEvery how often the
queue is walked when nothing seems to change.
*/
const (
	keepPlace = time.Minute
	wrapUp    = 15 * time.Second
	turnEvery = 5 * time.Second
)

/*
missesForAll is how many teammates miss a call before it rings everyone
who is free, and missesForLast how many must have when nobody else is
left to try.
*/
const (
	missesForAll  = 3
	missesForLast = 2
)

/*
eventQueue tells members' screens that the callers who wait changed.
*/
const eventQueue = "call.queue"

/*
standing is where a caller stands: their state, their place, how many
minutes the wait may take and until when the call rings. The agent's
state means that nobody can take the call, and Full that too many wait.
*/
type standing struct {
	State string    `json:"state"`
	Place int       `json:"place,omitempty"`
	Wait  *wait     `json:"wait,omitempty"`
	Until time.Time `json:"until,omitzero"`
	Full  bool      `json:"full,omitempty"`
}

/*
wait is how many minutes a caller will wait, at least and at most.
*/
type wait struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

/*
turn is one walk through a workspace's queue, and what it leaves to tell
once it is saved.
*/
type turn struct {
	calls    *Calls
	q        *models.Queries
	ws       ids.UUID
	now      time.Time
	present  map[string]bool
	entering ids.UUID
	crews    map[string]*crew

	standings map[ids.UUID]standing
	rung      []rungCall
	stopped   []models.VoiceCall
	changed   bool
}

/*
rungCall is a call that starts to ring, who calls and the phones it
rings on.
*/
type rungCall struct {
	call    models.VoiceCall
	visitor string
	phones  notifications.CallPhones
}

/*
enter puts the call at the end of the queue and walks it, and returns
where the caller stands.
*/
func (c *Calls) enter(ctx context.Context, call models.VoiceCall, holder ids.UUID) (standing, error) {
	t, err := c.walk(ctx, call.WorkspaceID, func(ctx context.Context, t *turn) error {
		_, err := t.q.QueueVoiceCall(ctx, models.QueueVoiceCallParams{
			HolderID: holder, Now: t.now, WorkspaceID: call.WorkspaceID, ID: call.ID,
		})
		if err != nil {
			return fmt.Errorf("queue call: %w", err)
		}
		t.entering, t.changed = call.ID, true
		return nil
	})
	if err != nil {
		return standing{State: StateAgent}, err
	}
	return t.standings[call.ID], nil
}

/*
advance walks the workspace's queue because something changed. A failure
is logged: the callers' own servers walk it again within seconds.
*/
func (c *Calls) advance(ctx context.Context, ws ids.UUID) {
	_, err := c.walk(context.WithoutCancel(ctx), ws, func(_ context.Context, t *turn) error {
		t.changed = true
		return nil
	})
	if err != nil {
		log.From(ctx).WarnContext(ctx, "advance call queue", log.Err(err))
	}
}

/*
advanceInTurn walks the queue unless another process did this moment.
*/
func (c *Calls) advanceInTurn(ctx context.Context, ws ids.UUID) {
	moment := strconv.FormatInt(c.Clock.Now().Unix()/int64(turnEvery.Seconds()), 10)
	first, err := c.Cache.Add(ctx, "voice_call_queue:"+ws.String()+":"+moment, []byte("1"), keepPlace)
	if err == nil && !first {
		return
	}
	if _, err := c.walk(context.WithoutCancel(ctx), ws, nil); err != nil {
		log.From(ctx).WarnContext(ctx, "advance call queue", log.Err(err))
	}
}

/*
walk runs one turn of the queue after first, and tells everyone what
came of it once it is saved.
*/
func (c *Calls) walk(
	ctx context.Context, ws ids.UUID, first func(ctx context.Context, t *turn) error,
) (*turn, error) {
	present, err := c.present(ctx, ws)
	if err != nil {
		return nil, err
	}
	var t *turn
	err = c.inWorkspace(ctx, ws, func(ctx context.Context, tx *database.Tx) error {
		t = &turn{
			calls: c, q: models.New(tx), ws: ws, now: c.Clock.Now(), present: present,
			crews: map[string]*crew{}, standings: map[ids.UUID]standing{},
		}
		if err := t.q.LockVoiceCallQueue(ctx, ws.String()); err != nil {
			return fmt.Errorf("lock call queue: %w", err)
		}
		if first != nil {
			if err := first(ctx, t); err != nil {
				return err
			}
		}
		return t.run(ctx)
	})
	if err != nil {
		return nil, err
	}
	t.announce(ctx)
	return t, nil
}

/*
run gives each caller their turn.
*/
func (t *turn) run(ctx context.Context) error {
	queued, err := t.q.ListQueuedVoiceCalls(ctx, models.ListQueuedVoiceCallsParams{
		WorkspaceID: t.ws, SeenSince: t.now.Add(-keepPlace),
	})
	if err != nil {
		return fmt.Errorf("list queued calls: %w", err)
	}
	places := map[string]int{}
	for i, row := range queued {
		who, err := t.crew(ctx, row.Conversation)
		if err != nil {
			return err
		}
		places[who.pool]++
		stands, err := t.give(ctx, row, who, spot{place: places[who.pool], ahead: i})
		if err != nil {
			return err
		}
		if stands.State == StateAgent {
			places[who.pool]--
		}
		if row.VoiceCall.AwayAt == nil {
			t.standings[row.VoiceCall.ID] = stands
		}
	}
	return nil
}

/*
give is one caller's turn. A call that rings goes on until its time is
up, and one whose caller lost the connection keeps its place but rings
for nobody.
*/
func (t *turn) give(
	ctx context.Context, row models.ListQueuedVoiceCallsRow, who *crew, at spot,
) (standing, error) {
	call := row.VoiceCall
	if call.State == StateRinging {
		if until := call.RangAt.Add(t.calls.Config.RingFor); until.After(t.now) {
			return standing{State: StateRinging, Place: at.place, Until: until}, nil
		}
		t.stopped = append(t.stopped, call)
		var err error
		row.VoiceCall, err = t.q.MissVoiceCall(ctx, models.MissVoiceCallParams{
			Now: t.now, WorkspaceID: t.ws, ID: call.ID,
		})
		if err != nil {
			return standing{}, fmt.Errorf("miss call: %w", err)
		}
		clear(t.crews)
		if who, err = t.crew(ctx, row.Conversation); err != nil {
			return standing{}, err
		}
	}
	if call.AwayAt != nil {
		return standing{State: StateWaiting, Place: at.place}, nil
	}
	full := call.ID == t.entering && at.ahead >= t.calls.Config.MaxWaiting
	if full || t.now.Sub(*call.QueuedAt) >= t.calls.Config.MaxWait {
		return t.giveBack(ctx, call, full)
	}
	return t.serve(ctx, row, who, at.place)
}

/*
spot is a caller's place among those of their pool, and how many callers
of the whole workspace are ahead of them.
*/
type spot struct {
	place, ahead int
}

/*
serve rings someone for the caller, lets them wait on, or gives them back
to the agent.
*/
func (t *turn) serve(
	ctx context.Context, row models.ListQueuedVoiceCallsRow, who *crew, place int,
) (standing, error) {
	call := row.VoiceCall
	members, everyone, err := t.pick(ctx, call, row.Conversation, who)
	if err != nil {
		return standing{}, err
	}
	if len(members) > 0 {
		return t.ring(ctx, row, who, ringing{members: members, everyone: everyone, place: place})
	}
	if !who.mayFree(call) {
		return t.giveBack(ctx, call, false)
	}
	estimate, err := t.estimate(ctx, call, who, place)
	if err != nil {
		return standing{}, err
	}
	if call.ID == t.entering && estimate != nil && time.Duration(estimate.Min)*time.Minute >= t.calls.Config.MaxWait {
		return t.giveBack(ctx, call, true)
	}
	return standing{State: StateWaiting, Place: place, Wait: estimate}, nil
}

/*
giveBack gives a caller nobody can take back to the agent.
*/
func (t *turn) giveBack(ctx context.Context, call models.VoiceCall, full bool) (standing, error) {
	_, err := t.q.LeaveVoiceCallQueue(ctx, models.LeaveVoiceCallQueueParams{
		Now: t.now, WorkspaceID: t.ws, ID: call.ID,
	})
	if err != nil {
		return standing{}, fmt.Errorf("leave call queue: %w", err)
	}
	t.changed = true
	return standing{State: StateAgent, Full: full}, nil
}

/*
ringing is who a call rings and the caller's place.
*/
type ringing struct {
	members  []ids.UUID
	everyone bool
	place    int
}

/*
ring rings the members for the caller.
*/
func (t *turn) ring(
	ctx context.Context, row models.ListQueuedVoiceCallsRow, who *crew, r ringing,
) (standing, error) {
	call, err := t.q.RingVoiceCall(ctx, models.RingVoiceCallParams{
		MemberIds: r.members, Now: t.now, Everyone: r.everyone || row.VoiceCall.RangEveryone,
		WorkspaceID: t.ws, ID: row.VoiceCall.ID,
	})
	if err != nil {
		return standing{}, fmt.Errorf("ring call: %w", err)
	}
	out := rungCall{call: call, phones: notifications.CallPhones{}}
	if row.Visitor != nil {
		out.visitor = *row.Visitor
	}
	for _, id := range r.members {
		if phones := who.phones[id]; len(phones) > 0 {
			out.phones[id] = phones
		}
	}
	t.rung = append(t.rung, out)
	clear(t.crews)
	return standing{State: StateRinging, Place: r.place, Until: t.now.Add(t.calls.Config.RingFor)}, nil
}

/*
pick chooses who the call rings next, nobody when no one is free who did
not get it yet, and reports whether that is everyone at once.
*/
func (t *turn) pick(
	ctx context.Context, call models.VoiceCall, conv models.Conversation, who *crew,
) ([]ids.UUID, bool, error) {
	fresh := who.free(call.MissedMemberIds, call.DeclinedMemberIds)
	missed := len(call.MissedMemberIds)
	if !call.RangEveryone && (missed >= missesForAll || (missed >= missesForLast && len(fresh) == 0)) {
		if all := who.free(call.DeclinedMemberIds); len(all) > 0 {
			return all, true, nil
		}
	}
	if conv.AssigneeMemberID != nil && slices.Contains(fresh, *conv.AssigneeMemberID) {
		return []ids.UUID{*conv.AssigneeMemberID}, false, nil
	}
	for _, p := range who.pools {
		free := slices.DeleteFunc(slices.Clone(fresh), func(id ids.UUID) bool {
			return !slices.ContainsFunc(p.members, func(m callMember) bool { return m.id == id })
		})
		chosen, err := assignment.PickForCall(ctx, t.q, p.in, free)
		if err != nil {
			return nil, false, err
		}
		if chosen != nil {
			return []ids.UUID{*chosen}, false, nil
		}
	}
	return nil, false, nil
}

/*
announce tells the members a call rings for, the callers and the
workspace's screens what the turn changed.
*/
func (t *turn) announce(ctx context.Context) {
	for _, call := range t.stopped {
		t.calls.stopRinging(ctx, call)
	}
	for _, r := range t.rung {
		t.calls.ringTeam(ctx, r, t.now.Add(t.calls.Config.RingFor))
	}
	for id, s := range t.standings {
		if id != t.entering {
			t.calls.tell(ctx, callTopic(id, visitorSide), notice{Kind: noticeStanding, Standing: &s})
		}
	}
	if !t.changed && len(t.rung) == 0 && len(t.stopped) == 0 {
		return
	}
	err := t.calls.Realtime.Publish(context.WithoutCancel(ctx), []string{appbroadcasting.WorkspaceChannel(t.ws)},
		broadcasting.Message{Event: eventQueue, Ephemeral: true, Data: map[string]any{}})
	if err != nil {
		log.From(ctx).WarnContext(ctx, "tell screens about call queue", log.Err(err))
	}
}

/*
Waiting returns the callers waiting for a teammate whose conversation the
member may see, the one who waited longest first.
*/
func (c *Calls) Waiting(ctx context.Context, m authz.Membership) ([]models.ListQueuedVoiceCallsRow, error) {
	var out []models.ListQueuedVoiceCallsRow
	scope := conversations.VisibleScope(m)
	err := c.inWorkspace(ctx, m.Workspace.ID, func(ctx context.Context, tx *database.Tx) error {
		rows, err := models.New(tx).ListQueuedVoiceCalls(ctx, models.ListQueuedVoiceCallsParams{
			WorkspaceID: m.Workspace.ID, SeenSince: c.Clock.Now().Add(-keepPlace),
		})
		if err != nil {
			return fmt.Errorf("list queued calls: %w", err)
		}
		out = slices.DeleteFunc(rows, func(r models.ListQueuedVoiceCallsRow) bool {
			return r.VoiceCall.AwayAt != nil || !scope.Contains(r.Conversation)
		})
		return nil
	})
	return out, err
}

/*
talkTimeFor is how long a workspace's usual talk time is kept before it
is worked out again.
*/
const talkTimeFor = 10 * time.Minute

/*
estimateFrom is how many calls teammates must have finished in the last
estimateDays before a wait can be told from them.
*/
const (
	estimateFrom = 20
	estimateDays = 30
)

/*
estimateStep is what a told wait is rounded to, in minutes.
*/
const estimateStep = 5

/*
estimate is how long a caller at the place will wait: the calls before
theirs shared among the teammates who take calls. Nil when too few calls
were finished to tell.
*/
func (t *turn) estimate(ctx context.Context, call models.VoiceCall, who *crew, place int) (*wait, error) {
	raw, err := t.calls.Cache.Remember(ctx, "voice_call_talk_time:"+t.ws.String(), talkTimeFor,
		func(ctx context.Context) ([]byte, error) {
			row, err := t.q.VoiceCallTalkTime(ctx, models.VoiceCallTalkTimeParams{
				WorkspaceID: t.ws, Since: t.now.AddDate(0, 0, -estimateDays),
			})
			if err != nil {
				return nil, fmt.Errorf("read usual talk time: %w", err)
			}
			return json.Marshal(row)
		})
	if err != nil {
		return nil, fmt.Errorf("estimate wait: %w", err)
	}
	var usual models.VoiceCallTalkTimeRow
	if err := json.Unmarshal(raw, &usual); err != nil {
		return nil, fmt.Errorf("decode usual talk time: %w", err)
	}
	takers := who.takers(call)
	if usual.Calls < estimateFrom || takers == 0 {
		return nil, nil //nolint:nilnil // No estimate is an answer.
	}
	minutes := int(float64(place) * usual.Seconds / float64(takers) / time.Minute.Seconds())
	low := minutes / estimateStep * estimateStep
	return &wait{Min: low, Max: low + estimateStep}, nil
}
