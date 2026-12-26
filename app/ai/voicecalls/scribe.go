/*
|--------------------------------------------------------------------------
| Written Down
|--------------------------------------------------------------------------
|
| While two people talk, each side's words are written into the
| conversation. Sentences said close together become one message, so the
| inbox reads like a talk and not like a ticker. A scribe's session has a
| limit shorter than a call, so an ended one is opened again.
|
*/

package voicecalls

import (
	"context"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/log"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/models"
)

/*
pauseEnds is the silence that ends a message, longMessage the length in
bytes that does, and lastWords the time the words said just before a
call ended have to arrive.
*/
const (
	pauseEnds     = 3 * time.Second
	longMessage   = 600
	lastSentences = 2 * time.Second
	reopenPause   = time.Second
)

/*
bytesPerMinute is a minute of a call's sound.
*/
const bytesPerMinute = contracts.VoiceSampleRate * 2 * 60

/*
scribe writes down one person's side. A nil scribe hears nothing.
*/
type scribe struct {
	calls     *Calls
	pen       contracts.Scribe
	call      models.VoiceCall
	save      func(ctx context.Context, text string) error
	sound     chan []byte
	lines     chan string
	languages []string
	cancel    context.CancelFunc
	done      chan struct{}
}

/*
startScribe opens a scribe that saves what it writes down, nil on a line
without one. It listens to the member, or to the visitor for none.
*/
func (c *Calls) startScribe(
	ctx context.Context, call models.VoiceCall, member *ids.UUID, save func(ctx context.Context, text string) error,
) *scribe {
	line, err := c.Lines.For(ctx, call.WorkspaceID)
	if err != nil || line.Scribe == nil {
		log.From(ctx).WarnContext(ctx, "nobody writes the call down", log.Err(err))
		return nil
	}
	ctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	s := &scribe{
		calls: c, pen: line.Scribe, call: call, save: save, cancel: cancel,
		languages: c.languages(ctx, call, member),
		sound:     make(chan []byte, waiting), lines: make(chan string, waiting), done: make(chan struct{}),
	}
	go s.listen(ctx)
	go s.write(ctx)
	return s
}

/*
hear gives the scribe sound. Sound it can't keep up with is dropped
rather than hold up the call.
*/
func (s *scribe) hear(_ context.Context, pcm []byte) {
	if s == nil {
		return
	}
	select {
	case s.sound <- pcm:
	default:
	}
}

/*
stop waits a moment for the last sentences and saves them.
*/
func (s *scribe) stop() {
	if s == nil {
		return
	}
	select {
	case <-s.calls.Clock.After(lastSentences):
	case <-s.done:
	}
	s.cancel()
	<-s.done
}

/*
listen keeps a session open until the scribe stops.
*/
func (s *scribe) listen(ctx context.Context) {
	defer close(s.lines)
	for ctx.Err() == nil {
		session, err := s.pen.Listen(ctx, s.languages)
		if err != nil {
			if ctx.Err() == nil {
				log.From(ctx).WarnContext(ctx, "open scribe", log.Err(err))
			}
			_ = sleep(ctx, s.calls.Clock, reopenPause)
			continue
		}
		s.session(ctx, session)
	}
}

/*
session passes sound to one session and its sentences on until it ends,
and charges the call for the sound.
*/
func (s *scribe) session(ctx context.Context, session contracts.ScribeSession) {
	hearing, stop := context.WithCancel(ctx)
	heard := make(chan int64, 1)
	go func() {
		var total int64
		defer func() { heard <- total }()
		for {
			select {
			case <-hearing.Done():
				return
			case pcm := <-s.sound:
				if session.Hear(hearing, pcm) != nil {
					return
				}
				total += int64(len(pcm))
			}
		}
	}()
	for {
		line, err := session.Next(ctx)
		if err != nil {
			break
		}
		s.lines <- line
	}
	stop()
	_ = session.Close()
	s.calls.spend(ctx, s.call, <-heard*s.pen.MicrosPerMinute()/bytesPerMinute)
}

/*
write gathers sentences into messages and saves them.
*/
func (s *scribe) write(ctx context.Context) {
	defer close(s.done)
	ctx = context.WithoutCancel(ctx)
	var text strings.Builder
	flush := func() {
		said := strings.TrimSpace(text.String())
		text.Reset()
		if said == "" {
			return
		}
		if err := s.save(ctx, said); err != nil {
			log.From(ctx).WarnContext(ctx, "save spoken words", log.Err(err))
		}
	}
	defer flush()
	pause := s.calls.Clock.NewTimer(pauseEnds)
	defer pause.Stop()
	for {
		select {
		case line, open := <-s.lines:
			if !open {
				return
			}
			text.WriteString(" " + strings.TrimSpace(line))
			if text.Len() > longMessage {
				flush()
			}
			pause.Reset(pauseEnds)
		case <-pause.Chan():
			flush()
		}
	}
}
