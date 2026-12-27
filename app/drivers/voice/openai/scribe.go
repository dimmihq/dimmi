/*
|--------------------------------------------------------------------------
| OpenAI Scribe
|--------------------------------------------------------------------------
|
| A Realtime session that only writes down what it hears.
|
*/

package openai

import (
	"context"

	"github.com/dimmihq/dimmi/app/contracts"
)

/*
scribeMicros is what a minute of the transcription model costs.
*/
const scribeMicros = 4500

/*
scribe is one session.
*/
type scribe struct {
	*session
}

/*
MicrosPerMinute is what a minute of sound costs.
*/
func (d *Driver) MicrosPerMinute() int64 {
	return scribeMicros
}

/*
Listen starts a session.
*/
func (d *Driver) Listen(ctx context.Context, expect contracts.VoiceExpectation) (contracts.ScribeSession, error) {
	s, err := d.start(ctx, "?intent=transcription", expect, func(transcription map[string]any) map[string]any {
		return map[string]any{
			"type": "transcription",
			"audio": map[string]any{"input": map[string]any{
				"format":         map[string]any{"type": "audio/pcm", "rate": contracts.VoiceSampleRate},
				"transcription":  transcription,
				"turn_detection": map[string]any{"type": "server_vad"},
			}},
		}
	})
	if err != nil {
		return nil, err
	}
	return &scribe{session: s}, nil
}

/*
Next waits for the next finished sentence.
*/
func (s *scribe) Next(ctx context.Context) (string, error) {
	for {
		e, err := s.session.Next(ctx)
		if err != nil {
			return "", err
		}
		if e.Kind == contracts.VoiceEventHeard {
			return e.Text, nil
		}
	}
}
