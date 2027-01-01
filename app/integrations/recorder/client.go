package recorder

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/httpclient"

	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
ErrNotConfigured means the install has no machine that records, and
ErrFailed that a machine gave up on a job.
*/
var (
	ErrNotConfigured = errors.New("recorder: no recorder is set up on this install")
	ErrFailed        = errors.New("recorder: the recording failed")
)

/*
How often a job is asked about, how long an answer may take, how long a
whole job may, and how large a video may be. A machine that was asleep
answers its first request late.
*/
const (
	askEvery  = 2 * time.Second
	askMost   = 90 * time.Second
	jobMost   = 20 * time.Minute
	videoMost = 512 << 20
	tries     = 4
)

/*
carryMost is how many finished videos are brought back at once. Each is
whole in memory until it is kept, and hundreds may be done together.
*/
const carryMost = 10

/*
Client asks a machine for recordings. URL is where it is, such as
http://recorder:8090, and Token the secret both know.
*/
type Client struct {
	HTTP  *httpclient.Client
	Clock clock.Clock
	URL   string
	Token string

	carried atomic.Int32
}

/*
Configured reports whether there is a machine to ask.
*/
func (c *Client) Configured() bool { return c != nil && c.URL != "" && c.Token != "" }

/*
Film records the steps under an id and waits for the take.
*/
func (c *Client) Film(ctx context.Context, id string, in film.Shoot) (film.Take, error) {
	if !c.Configured() {
		return film.Take{}, ErrNotConfigured
	}

	if err := c.put(ctx, id, in); err != nil {
		return film.Take{}, err
	}

	status, err := c.wait(ctx, id, StateFilmed)
	if err != nil {
		return film.Take{}, err
	}

	if status.Take == nil {
		return film.Take{}, fmt.Errorf("%w: it has no take", ErrFailed)
	}

	return *status.Take, nil
}

/*
Made is a finished video with its files.
*/
type Made struct {
	Result

	Video  []byte
	Poster []byte
}

/*
Make turns a take into its video, waits for it, brings it back and hands
it to keep. Only a few videos are in memory at once, each until keep
returns.
*/
func (c *Client) Make(ctx context.Context, id string, in Script, keep func(Made) error) error {
	if err := c.put(ctx, id+"/video", in); err != nil {
		return err
	}

	status, err := c.wait(ctx, id, StateMade)
	if err != nil {
		return err
	}

	if status.Result == nil {
		return fmt.Errorf("%w: it has no video", ErrFailed)
	}

	if err := c.carry(ctx, id); err != nil {
		return err
	}
	defer c.carried.Add(-1)

	out := Made{Result: *status.Result}

	if out.Video, err = c.get(ctx, id+"/video"); err != nil {
		return err
	}

	if out.Poster, err = c.get(ctx, id+"/poster"); err != nil {
		return err
	}

	return keep(out)
}

/*
carry waits for a turn to bring a video back. It keeps asking about the
job meanwhile, since a machine nobody asks stops and loses the video.
*/
func (c *Client) carry(ctx context.Context, id string) error {
	for c.carried.Add(1) > carryMost {
		c.carried.Add(-1)

		if err := c.rest(ctx, askEvery); err != nil {
			return err
		}

		if _, err := c.wait(ctx, id, StateMade); err != nil {
			return err
		}
	}

	return nil
}

/*
Still is the picture of a screen, as a JPEG.
*/
func (c *Client) Still(ctx context.Context, id string, screen int) ([]byte, error) {
	return c.get(ctx, fmt.Sprintf("%s/stills/%d", id, screen))
}

/*
Delete has the machine forget a job.
*/
func (c *Client) Delete(ctx context.Context, id string) error {
	answer, err := c.request().Delete(ctx, c.address(id))
	if err != nil {
		return fmt.Errorf("delete a recording: %w", err)
	}

	return refused(answer)
}

/*
address is where a job, or a part of it, is.
*/
func (c *Client) address(path string) string { return strings.TrimSuffix(c.URL, "/") + "/jobs/" + path }

/*
request starts a request to the machine.
*/
func (c *Client) request() *httpclient.Request {
	return c.HTTP.New().WithToken(c.Token).Timeout(askMost).MaxBody(videoMost).WithoutRedirects()
}

/*
put hands something in.
*/
func (c *Client) put(ctx context.Context, path string, in any) error {
	return c.again(ctx, func() error {
		answer, err := c.request().Put(ctx, c.address(path), in)
		if err != nil {
			return fmt.Errorf("reach the recorder: %w", err)
		}

		return refused(answer)
	})
}

/*
get collects a file.
*/
func (c *Client) get(ctx context.Context, path string) ([]byte, error) {
	var out []byte

	err := c.again(ctx, func() error {
		answer, err := c.request().Get(ctx, c.address(path))
		if err != nil {
			return fmt.Errorf("reach the recorder: %w", err)
		}

		out = answer.Body

		return refused(answer)
	})

	return out, err
}

/*
again repeats a request that failed on the way. Every request is safe to
send twice.
*/
func (c *Client) again(ctx context.Context, do func() error) error {
	for try := 1; ; try++ {
		err := do()
		if err == nil || try == tries || errors.Is(err, ErrFailed) {
			return err
		}

		if err := c.rest(ctx, time.Duration(try)*askEvery); err != nil {
			return err
		}
	}
}

/*
rest waits a while.
*/
func (c *Client) rest(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return fmt.Errorf("wait for the recorder: %w", ctx.Err())
	case <-c.Clock.After(d):
		return nil
	}
}

/*
refused makes an error of an answer that is one. What the machine will
not take a second time either is ErrFailed.
*/
func refused(answer *httpclient.Response) error {
	switch {
	case answer.Status < 300:
		return nil
	case answer.Status >= 500 || answer.Status == 429:
		return fmt.Errorf("the recorder answered %d", answer.Status) //nolint:err113 // Only ever retried.
	default:
		return fmt.Errorf("%w: it answered %d", ErrFailed, answer.Status)
	}
}

/*
wait asks about a job until it is done.
*/
func (c *Client) wait(ctx context.Context, id, state string) (Status, error) {
	ctx, cancel := context.WithTimeout(ctx, jobMost)
	defer cancel()

	for {
		var status Status

		err := c.again(ctx, func() error {
			answer, err := c.request().Get(ctx, c.address(id))
			if err != nil {
				return fmt.Errorf("reach the recorder: %w", err)
			}

			if err := refused(answer); err != nil {
				return err
			}

			return answer.JSON(&status)
		})
		if err != nil {
			return Status{}, err
		}

		switch status.State {
		case state:
			return status, nil
		case StateFailed:
			return Status{}, status.err()
		}

		if err := c.rest(ctx, askEvery); err != nil {
			return Status{}, err
		}
	}
}

/*
err is the failure of a job as an error.
*/
func (s Status) err() error {
	switch s.Failure {
	case FailedLost:
		return fmt.Errorf("%w: %s", ErrLost, s.Reason)
	case FailedPlan:
		return fmt.Errorf("%w: %s", film.ErrPlan, s.Reason)
	default:
		return fmt.Errorf("%w: %s", ErrFailed, s.Reason)
	}
}
