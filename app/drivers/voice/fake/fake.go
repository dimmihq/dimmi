/*
|--------------------------------------------------------------------------
| Fake Voice
|--------------------------------------------------------------------------
|
| A test sends the events a provider would, and reads back the sound and
| the replies the call passed on.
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
buffer is how many events, replies and pieces of sound a call holds
before a test reads them.
*/
const buffer = 64

/*
Reply is one reply the voice was given to speak.
*/
type Reply struct {
	AskID string
	Text  string
}

/*
Voice opens fake calls. Err, when set, refuses them.
*/
type Voice struct {
	Err   error
	Calls chan *Call
}

/*
New returns a voice whose calls arrive on its channel.
*/
func New() *Voice {
	return &Voice{Calls: make(chan *Call, buffer)}
}

/*
Provider names the fake.
*/
func (v *Voice) Provider() (string, string) {
	return "fake", "fake-voice"
}

/*
Prices charge a dollar for a million tokens of anything.
*/
func (v *Voice) Prices() contracts.VoicePrices {
	return contracts.VoicePrices{
		TextInput: 1, AudioInput: 1, CachedTextInput: 1, CachedAudioInput: 1, TextOutput: 1, AudioOutput: 1,
	}
}

/*
Open starts a call.
*/
func (v *Voice) Open(_ context.Context, req contracts.VoiceRequest) (contracts.VoiceSession, error) {
	if v.Err != nil {
		return nil, v.Err
	}
	c := &Call{
		Request: req, Events: make(chan contracts.VoiceEvent, buffer),
		Heard: make(chan []byte, buffer), Replies: make(chan Reply, buffer), Holds: make(chan struct{}, buffer),
		closed: make(chan struct{}),
	}
	v.Calls <- c
	return c, nil
}

/*
Call is one fake call. The test sends Events and reads Heard and
Replies.
*/
type Call struct {
	Request contracts.VoiceRequest
	Events  chan contracts.VoiceEvent
	Heard   chan []byte
	Replies chan Reply
	Holds   chan struct{}

	once   sync.Once
	closed chan struct{}
}

/*
Hear keeps the caller's sound.
*/
func (c *Call) Hear(ctx context.Context, pcm []byte) error {
	select {
	case c.Heard <- pcm:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

/*
Reply keeps a reply.
*/
func (c *Call) Reply(ctx context.Context, askID, text string) error {
	select {
	case c.Replies <- Reply{AskID: askID, Text: text}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

/*
Say keeps the words as a reply to no question.
*/
func (c *Call) Say(ctx context.Context, text string) error {
	return c.Reply(ctx, "", text)
}

/*
Hold counts that the voice was asked to say it is checking.
*/
func (c *Call) Hold(ctx context.Context) error {
	select {
	case c.Holds <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

/*
Next returns the test's next event, and io.EOF once the call is closed.
*/
func (c *Call) Next(ctx context.Context) (contracts.VoiceEvent, error) {
	select {
	case e := <-c.Events:
		return e, nil
	case <-c.closed:
		return contracts.VoiceEvent{}, io.EOF
	case <-ctx.Done():
		return contracts.VoiceEvent{}, ctx.Err()
	}
}

/*
Close ends the call.
*/
func (c *Call) Close() error {
	c.once.Do(func() { close(c.closed) })
	return nil
}

/*
Closed is closed once the call has ended.
*/
func (c *Call) Closed() <-chan struct{} {
	return c.closed
}
