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

import (
	"context"
	"math"
)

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
the voice, so sound not played yet must be dropped. Read means the voice
finished reading words it was given, or was stopped. TurnDone means the
voice has nothing left to say. Used counts what a turn spent.
*/
const (
	VoiceEventAudio       VoiceEventKind = "audio"
	VoiceEventHeard       VoiceEventKind = "heard"
	VoiceEventSaid        VoiceEventKind = "said"
	VoiceEventAsked       VoiceEventKind = "asked"
	VoiceEventInterrupted VoiceEventKind = "interrupted"
	VoiceEventRead        VoiceEventKind = "read"
	VoiceEventTurnDone    VoiceEventKind = "turn_done"
	VoiceEventUsed        VoiceEventKind = "used"
)

/*
VoiceStyle is how a voice sounds. Each provider answers a style with the
closest of its own voices, so a workspace's choice outlives a change of
provider.
*/
type VoiceStyle string

/*
The voice styles, warm when a workspace chose none.
*/
const (
	VoiceStyleWarm   VoiceStyle = "warm"
	VoiceStyleBright VoiceStyle = "bright"
	VoiceStyleCalm   VoiceStyle = "calm"
	VoiceStyleDeep   VoiceStyle = "deep"
)

/*
VoiceRequest opens a call. Instructions say how to listen and speak, never
what is true: facts come from the agent's replies alone. Reading says how
to read a reply out, for a provider that reads apart from listening.
Expect is what the caller will likely say.
*/
type VoiceRequest struct {
	Style        VoiceStyle
	Instructions string
	Reading      string
	Expect       VoiceExpectation
}

/*
VoiceExpectation helps to write speech down. Languages are the ones the
speaker most likely uses, likeliest first, as ISO 639-1 codes: a short
word fits many languages, and they settle which it was. Names are words a
dictionary lacks, such as the company's name.
*/
type VoiceExpectation struct {
	Languages []string
	Names     []string
}

/*
VoiceHearing is how well the voice heard what it asks about.
*/
type VoiceHearing string

/*
The ways a voice hears. Unclear means the caller spoke and could not be
understood, and Nothing that nobody spoke to the voice. Anything else is
clear.
*/
const (
	VoiceHearingClear   VoiceHearing = "clear"
	VoiceHearingUnclear VoiceHearing = "unclear"
	VoiceHearingNothing VoiceHearing = "nothing"
)

/*
VoiceReadEnd is how the reading of words ended.
*/
type VoiceReadEnd string

/*
The ends of a reading. Strayed means that the voice was stopped because it
said something else than its words, and Interrupted that the caller spoke.
*/
const (
	VoiceReadWhole       VoiceReadEnd = "whole"
	VoiceReadInterrupted VoiceReadEnd = "interrupted"
	VoiceReadStrayed     VoiceReadEnd = "strayed"
)

/*
VoiceEvent is one thing that happened on a call. Audio carries sound.
Text carries words for Heard, Said and Read, and for Asked the voice's own
account of what the caller wants, which is less exact than the words
Heard. Hearing is set for Asked too. AskID names the question a reply
answers. Script is the words that were to be read and End how that went,
both for Read. Usage is set for Used.
*/
type VoiceEvent struct {
	Kind    VoiceEventKind
	Audio   []byte
	Text    string
	Hearing VoiceHearing
	AskID   string
	Script  string
	End     VoiceReadEnd
	Usage   VoiceUsage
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
VoicePrices are what a million tokens of each kind cost, in US dollars.
*/
type VoicePrices struct {
	TextInput        float64
	AudioInput       float64
	CachedTextInput  float64
	CachedAudioInput float64
	TextOutput       float64
	AudioOutput      float64
}

/*
Cost is what the usage costs in millionths of a dollar, rounded up.
*/
func (p VoicePrices) Cost(u VoiceUsage) int64 {
	cost := float64(u.TextInput-u.CachedTextInput)*p.TextInput + float64(u.CachedTextInput)*p.CachedTextInput +
		float64(u.AudioInput-u.CachedAudioInput)*p.AudioInput + float64(u.CachedAudioInput)*p.CachedAudioInput +
		float64(u.TextOutput)*p.TextOutput + float64(u.AudioOutput)*p.AudioOutput
	return int64(math.Ceil(cost))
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
		Reply gives the voice the reply to speak for a question, empty when
		there is nothing to say.
	*/
	Reply(ctx context.Context, askID, text string) error

	/*
		Say has the voice speak the words though the caller asked nothing,
		such as a greeting.
	*/
	Say(ctx context.Context, text string) error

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
VoiceHolder is a session that says the reply is coming when told to. One
that is not says so by itself.
*/
type VoiceHolder interface {
	/*
		Hold has the voice say it is checking. Said is how often it did so
		for this question. A voice that is speaking does nothing.
	*/
	Hold(ctx context.Context, said int) error
}

/*
Voice opens calls with one provider.
*/
type Voice interface {
	/*
		Provider names who hears the call and the model it uses.
	*/
	Provider() (provider, model string)

	/*
		Prices are what the model charges.
	*/
	Prices() VoicePrices

	/*
		Open starts a call and returns once the voice is listening.
	*/
	Open(ctx context.Context, req VoiceRequest) (VoiceSession, error)
}
