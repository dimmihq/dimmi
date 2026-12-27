/*
|--------------------------------------------------------------------------
| Fake Scribe
|--------------------------------------------------------------------------
|
| Writes down sound that is text already: a test speaks by sending the
| words as bytes.
|
*/

package fake

import (
	"context"
	"io"
	"sync"

	"github.com/dimmihq/dimmi/app/contracts"
)

/*
Scribe opens fake sessions. Asked, when set, gets what each was told
to expect.
*/
type Scribe struct {
	Asked chan contracts.VoiceExpectation
}

/*
MicrosPerMinute is a dollar a minute.
*/
func (Scribe) MicrosPerMinute() int64 {
	return 1_000_000
}

/*
Listen starts a session.
*/
func (s Scribe) Listen(_ context.Context, expect contracts.VoiceExpectation) (contracts.ScribeSession, error) {
	if s.Asked != nil {
		s.Asked <- expect
	}
	return &session{words: make(chan string, buffer), closed: make(chan struct{})}, nil
}

/*
session is one person written down.
*/
type session struct {
	words  chan string
	once   sync.Once
	closed chan struct{}
}

/*
Hear takes the sound as the words themselves.
*/
func (s *session) Hear(ctx context.Context, pcm []byte) error {
	select {
	case s.words <- string(pcm):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

/*
Next returns the next words.
*/
func (s *session) Next(ctx context.Context) (string, error) {
	select {
	case words := <-s.words:
		return words, nil
	case <-s.closed:
		return "", io.EOF
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

/*
Close ends the session.
*/
func (s *session) Close() error {
	s.once.Do(func() { close(s.closed) })
	return nil
}
