/*
|--------------------------------------------------------------------------
| Voice Contract
|--------------------------------------------------------------------------
|
| A voice listens to a caller and speaks to them, and does nothing else.
| It says when the caller finished, hands over what they said, and reads
| out the reply it is given. What to say is always the agent's to
| decide, so a caller talks to the same agent a chat does, and one
| provider's voice can replace another's without the agent changing.
|
| Sound travels both ways as 16-bit little-endian PCM, one channel, at
| VoiceSampleRate.
|
*/

package contracts

import "context"

/*
VoiceSampleRate is the samples a second of the sound a voice hears and
speaks.
*/
const VoiceSampleRate = 24000

/*
VoiceEventKind names what happened on a call.
*/
type VoiceEventKind string

/*
The voice events. Audio is sound to play. Heard is words the caller
said, and Said words the voice spoke. Asked means the caller finished
and the voice waits for a reply. Interrupted means the caller spoke over
the voice, so sound not played yet must be dropped. TurnDone means the
voice has nothing left to say. Used counts what a turn spent.
*/
const (
	VoiceEventAudio       VoiceEventKind = "audio"
	VoiceEventHeard       VoiceEventKind = "heard"
	VoiceEventSaid        VoiceEventKind = "said"
	VoiceEventAsked       VoiceEventKind = "asked"
	VoiceEventInterrupted VoiceEventKind = "interrupted"
	VoiceEventTurnDone    VoiceEventKind = "turn_done"
	VoiceEventUsed        VoiceEventKind = "used"
)

/*
VoiceRequest opens a call. Voice names one of the provider's voices, its
default when empty. Instructions say how to speak, never what is true:
facts come from the agent's replies alone.
*/
type VoiceRequest struct {
	Model        string
	Voice        string
	Instructions string
}

/*
VoiceEvent is one thing that happened on a call. Audio carries sound.
Text carries words for Heard and Said, and for Asked the voice's own
account of what the caller wants, which is less exact than the words
Heard. AskID names the question a reply answers. Usage is set for Used.
*/
type VoiceEvent struct {
	Kind  VoiceEventKind
	Audio []byte
	Text  string
	AskID string
	Usage VoiceUsage
}

/*
VoiceUsage is the tokens one turn of a call spent. The cached counts are
part of the input counts beside them.
*/
type VoiceUsage struct {
	TextInput        int64
	AudioInput       int64
	CachedTextInput  int64
	CachedAudioInput int64
	TextOutput       int64
	AudioOutput      int64
}

/*
VoiceSession is one open call. One goroutine calls Next while others
send sound and replies.
*/
type VoiceSession interface {
	/*
		Hear passes the caller's sound to the voice.
	*/
	Hear(ctx context.Context, pcm []byte) error

	/*
		Reply gives the voice the reply to speak for a question.
	*/
	Reply(ctx context.Context, askID, text string) error

	/*
		Next waits for the next event. It returns io.EOF once the
		provider ended the call normally.
	*/
	Next(ctx context.Context) (VoiceEvent, error)

	/*
		Close ends the call.
	*/
	Close() error
}

/*
Voice opens calls with one provider.
*/
type Voice interface {
	/*
		Open starts a call and returns once the voice is listening.
	*/
	Open(ctx context.Context, req VoiceRequest) (VoiceSession, error)
}
