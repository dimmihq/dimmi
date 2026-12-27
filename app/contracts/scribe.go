/*
|--------------------------------------------------------------------------
| Scribe Contract
|--------------------------------------------------------------------------
|
| A scribe writes down what one person says on a call. Once a teammate
| talks to the visitor no agent listens any more, so each side of the
| call has a scribe of its own, and who said what is never guessed.
|
*/

package contracts

import "context"

/*
ScribeSession writes down one person's words. One goroutine calls Next
while another sends sound.
*/
type ScribeSession interface {
	/*
		Hear passes sound to the scribe, as VoiceSession.Hear does.
	*/
	Hear(ctx context.Context, pcm []byte) error

	/*
		Next waits for the next finished sentence. It returns io.EOF once
		the provider ended the session normally.
	*/
	Next(ctx context.Context) (string, error)

	/*
		Close ends the session.
	*/
	Close() error
}

/*
Scribe opens sessions with one provider.
*/
type Scribe interface {
	/*
		Listen starts a session with someone who will likely say what is
		expected.
	*/
	Listen(ctx context.Context, expect VoiceExpectation) (ScribeSession, error)

	/*
		MicrosPerMinute is what a minute of sound costs, in millionths of a
		dollar.
	*/
	MicrosPerMinute() int64
}
