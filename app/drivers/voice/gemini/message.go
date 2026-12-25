/*
|--------------------------------------------------------------------------
| Gemini Live Messages
|--------------------------------------------------------------------------
|
| What Google sends during a call. Its field names are camel case, which
| the decoder matches to these fields without tags.
|
*/

package gemini

import (
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/voice/wire"
)

/*
message is one message from Google; any of its parts may be missing.
*/
type message struct {
	SetupComplete *struct{}
	ServerContent *content
	ToolCall      *struct{ FunctionCalls []functionCall }
	UsageMetadata *usage
}

/*
content is sound and words of the turn in progress.
*/
type content struct {
	ModelTurn           *struct{ Parts []part }
	InputTranscription  *transcription
	OutputTranscription *transcription
	Interrupted         bool
	TurnComplete        bool
}

/*
part is a piece of the voice's turn. Data is sound, decoded from base64.
*/
type part struct {
	InlineData *struct{ Data []byte }
}

/*
transcription is a few more words of a transcript.
*/
type transcription struct {
	Text string
}

/*
functionCall is the voice asking the agent.
*/
type functionCall struct {
	ID   string
	Args map[string]any
}

/*
usage is the tokens a turn spent. Thinking is billed as text output and
counted apart.
*/
type usage struct {
	PromptTokensDetails   []modalityCount
	CacheTokensDetails    []modalityCount
	ResponseTokensDetails []modalityCount
	ThoughtsTokenCount    int64
}

/*
modalityCount is the tokens of one kind of content.
*/
type modalityCount struct {
	Modality   string
	TokenCount int64
}

/*
events are what the message means for the call, in the order they
happened.
*/
func (m message) events() []contracts.VoiceEvent {
	var out []contracts.VoiceEvent
	if m.ServerContent != nil {
		out = m.ServerContent.events()
	}
	if m.ToolCall != nil {
		for _, call := range m.ToolCall.FunctionCalls {
			said, _ := call.Args[wire.AskArgument].(string)
			out = append(out, contracts.VoiceEvent{Kind: contracts.VoiceEventAsked, AskID: call.ID, Text: said})
		}
	}
	if m.UsageMetadata != nil {
		out = append(out, contracts.VoiceEvent{Kind: contracts.VoiceEventUsed, Usage: m.UsageMetadata.spent()})
	}
	return out
}

/*
events are what a piece of the turn means for the call. Sound beside an
interruption belongs to the turn that was cut off, so it is dropped.
*/
func (c *content) events() []contracts.VoiceEvent {
	var out []contracts.VoiceEvent
	if t := c.InputTranscription; t != nil && t.Text != "" {
		out = append(out, contracts.VoiceEvent{Kind: contracts.VoiceEventHeard, Text: t.Text})
	}
	if c.Interrupted {
		return append(out, contracts.VoiceEvent{Kind: contracts.VoiceEventInterrupted})
	}
	if c.ModelTurn != nil {
		for _, p := range c.ModelTurn.Parts {
			if p.InlineData != nil && len(p.InlineData.Data) > 0 {
				out = append(out, contracts.VoiceEvent{Kind: contracts.VoiceEventAudio, Audio: p.InlineData.Data})
			}
		}
	}
	if t := c.OutputTranscription; t != nil && t.Text != "" {
		out = append(out, contracts.VoiceEvent{Kind: contracts.VoiceEventSaid, Text: t.Text})
	}
	if c.TurnComplete {
		out = append(out, contracts.VoiceEvent{Kind: contracts.VoiceEventTurnDone})
	}
	return out
}

/*
spent sorts the tokens into what is billed apart.
*/
func (u *usage) spent() contracts.VoiceUsage {
	var out contracts.VoiceUsage
	out.TextInput, out.AudioInput = split(u.PromptTokensDetails)
	out.CachedTextInput, out.CachedAudioInput = split(u.CacheTokensDetails)
	out.TextOutput, out.AudioOutput = split(u.ResponseTokensDetails)
	out.TextOutput += u.ThoughtsTokenCount
	return out
}

/*
split adds up the tokens of sound and of everything else.
*/
func split(counts []modalityCount) (int64, int64) {
	var text, audio int64
	for _, c := range counts {
		if c.Modality == "AUDIO" {
			audio += c.TokenCount
			continue
		}
		text += c.TokenCount
	}
	return text, audio
}
