/*
|--------------------------------------------------------------------------
| Gemini Scribe
|--------------------------------------------------------------------------
|
| Google's live transcription speaks the same protocol as Gemini Live and
| answers in text alone. One session lasts ten minutes at most, after
| which Google ends it and the caller opens another.
|
*/

package gemini

import (
	"context"

	"github.com/dimmihq/dimmi/app/contracts"
)

/*
scribeModel writes speech down as it is spoken.
*/
const scribeModel = "gemini-3.5-transcribe-live"

/*
scribeMicros is what a minute costs: 0.38 cents of sound heard and about
0.26 cents of words written.
*/
const scribeMicros = 6400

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
	s, err := d.start(ctx, map[string]any{
		"model": "models/" + scribeModel, "generationConfig": map[string]any{"responseModalities": []string{"TEXT"}},
		"inputAudioTranscription": transcribing(expect.Languages),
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
