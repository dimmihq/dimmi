/*
|--------------------------------------------------------------------------
| Speaking
|--------------------------------------------------------------------------
|
| Fish Audio speaks the narration, called directly with an account of its
| own or by way of OpenRouter. Directly it also tells when each word is
| said; by way of OpenRouter that is worked out from the pauses in the
| sound. Both cost the same.
|
*/

package voice

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
Provider is what the voice is recorded under in a run's steps.
*/
const Provider = "voice:fish-audio"

/*
ErrNotConfigured means the install has no key for a voice, and ErrSpeak
that the voice could not be reached or did not answer with sound.
*/
var (
	ErrNotConfigured = errors.New("voice: the workspace has no key for Fish Audio or OpenRouter")
	ErrSpeak         = errors.New("voice: the narration could not be spoken")
)

/*
Where the voices are, and how long one line may take.
*/
const (
	fishPath       = "/v1/tts/stream/with-timestamp"
	openRouterPath = "/audio/speech"
	fishModel      = "s3-pro"
	speakMost      = 90 * time.Second
	soundMost      = 64 << 20
	attempts       = 4
	/* What a byte of text costs, in millionths of a dollar: 15 dollars for a million. */
	byteMicros = 15
)

/*
Access is how to reach the voices for a workspace: the address, without a
slash at the end, and the key. OpenRouter says whose they are, Own that
the key is the workspace's, which then pays for the voice itself.
*/
type Access struct {
	URL, Key        string
	OpenRouter, Own bool
}

/*
Client speaks. Access finds the key for a workspace, ErrNotConfigured
when there is none.
*/
type Client struct {
	HTTP   *httpclient.Client
	Clock  clock.Clock
	Access func(ctx context.Context, workspaceID ids.UUID) (Access, error)
}

/*
Configured reports whether a workspace has a voice to ask.
*/
func (c *Client) Configured(ctx context.Context, workspaceID ids.UUID) bool {
	if c == nil || c.Access == nil {
		return false
	}

	_, err := c.Access(ctx, workspaceID)

	return err == nil
}

/*
Speech is a line to speak for a workspace: the text, the voice and
language by their key and code, and how the workspace says its own words.
*/
type Speech struct {
	WorkspaceID    ids.UUID
	Text           string
	Voice          string
	Language       string
	Pronunciations []Pronunciation
}

/*
Spoken is a line that was spoken: the sound as a WAV file, when its words
are said, and what it cost dimmi in millionths of a dollar: nothing with
a key of the workspace.
*/
type Spoken struct {
	Sound      []byte
	Line       film.Line
	CostMicros int64
}

/*
Speak speaks one line.
*/
func (c *Client) Speak(ctx context.Context, in Speech) (Spoken, error) {
	if c == nil || c.Access == nil {
		return Spoken{}, ErrNotConfigured
	}

	by, err := c.Access(ctx, in.WorkspaceID)
	if err != nil {
		return Spoken{}, err
	}

	voice, err := Find(in.Voice)
	if err != nil {
		return Spoken{}, err
	}

	words := tokens(in.Text, in.Language, in.Pronunciations)
	sent := assembled(in.Text, words)

	pcm, heard, err := c.ask(ctx, request{by: by, voice: voice.ID, language: in.Language, text: sent})
	if err != nil {
		return Spoken{}, err
	}

	pauses, pcm := silences(pcm)

	lasts := seconds(pcm)
	if len(heard) == 0 {
		heard = guessed(words, in.Text, pauses, lasts)
	}

	out := Spoken{Sound: wav(pcm), Line: film.Line{Seconds: lasts, Words: timed(words, heard, lasts)}}
	if !by.Own {
		out.CostMicros = int64(len(sent)) * byteMicros
	}

	return out, nil
}

/*
assembled is the text that is sent: the narration with each word as it
is said.
*/
func assembled(text string, words []token) string {
	var b strings.Builder

	at := 0
	for _, w := range words {
		b.WriteString(text[at:w.from])
		b.WriteString(w.sent)
		at = w.to
	}

	b.WriteString(text[at:])

	return b.String()
}

/*
request is one line as it is sent.
*/
type request struct {
	by                    Access
	voice, language, text string
}

/*
ask sends a line, again when the voice was busy.
*/
func (c *Client) ask(ctx context.Context, in request) ([]byte, []spoken, error) {
	do := c.fish
	if in.by.OpenRouter {
		do = c.openRouter
	}

	for try := 1; ; try++ {
		pcm, heard, err := do(ctx, in)
		if err == nil && len(pcm) < sampleRate/10 {
			err = ErrSpeak
		}

		var refused *refusedError
		if err == nil || try == attempts || errors.As(err, &refused) || ctx.Err() != nil {
			return pcm, heard, err
		}

		select {
		case <-ctx.Done():
			return nil, nil, fmt.Errorf("speak: %w", ctx.Err())
		case <-c.Clock.After(time.Duration(try*try) * time.Second):
		}
	}
}

/*
refusedError is an answer that will be the same the next time.
*/
type refusedError struct{ status int }

/*
Error names the answer.
*/
func (e *refusedError) Error() string {
	return fmt.Sprintf("voice: the request was refused with %d", e.status)
}

/*
checked makes an error of an answer that is one.
*/
func checked(answer *httpclient.Response) error {
	switch {
	case answer.Status == http.StatusOK:
		return nil
	case answer.Status == http.StatusTooManyRequests || answer.Status >= 500 ||
		answer.Status == http.StatusRequestTimeout:
		return fmt.Errorf("%w: it answered %d", ErrSpeak, answer.Status)
	default:
		return &refusedError{status: answer.Status}
	}
}

/*
openRouter asks for raw samples, which say nothing about their words.
*/
func (c *Client) openRouter(ctx context.Context, in request) ([]byte, []spoken, error) {
	answer, err := c.HTTP.New().WithToken(in.by.Key).Timeout(speakMost).MaxBody(soundMost).
		Post(ctx, in.by.URL+openRouterPath, map[string]any{
			"model": "fish-audio/" + fishModel, "voice": in.voice, "input": in.text, "response_format": "pcm",
		})
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", ErrSpeak, err)
	}

	return answer.Body, nil, checked(answer)
}

/*
fishEvent is one part of a line that is being spoken. The newest
alignment of a chunk is the whole of what is known about it.
*/
type fishEvent struct {
	Audio     string  `json:"audio_base64"`
	Chunk     int     `json:"chunk_seq"`
	Offset    float64 `json:"chunk_audio_offset_sec"`
	Alignment *struct {
		Segments []struct {
			Text  string  `json:"text"`
			Start float64 `json:"start"`
			End   float64 `json:"end"`
		} `json:"segments"`
	} `json:"alignment"`
}

/*
fish asks Fish Audio itself, which tells when each word is said.
*/
func (c *Client) fish(ctx context.Context, in request) ([]byte, []spoken, error) {
	answer, err := c.HTTP.New().WithToken(in.by.Key).WithHeader("model", fishModel).Timeout(speakMost).
		MaxBody(soundMost).Stream().Post(ctx, in.by.URL+fishPath, map[string]any{
		"text": in.text, "reference_id": in.voice, "language": in.language, "format": "pcm",
		"sample_rate": sampleRate, "latency": "normal",
	})
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", ErrSpeak, err)
	}

	defer func() { _ = answer.Close() }()

	if err := checked(answer); err != nil {
		return nil, nil, err
	}

	var pcm []byte

	chunks := map[int]fishEvent{}
	/* A line comes as one event, a megabyte for each nine seconds of it. */
	events := httpclient.SSEUpTo(answer, soundMost)

	for {
		raw, err := events.Next()
		if errors.Is(err, io.EOF) {
			return pcm, told(chunks), nil
		}

		if err != nil {
			return nil, nil, fmt.Errorf("%w: %w", ErrSpeak, err)
		}

		var event fishEvent
		if err := json.Unmarshal([]byte(raw.Data), &event); err != nil {
			continue
		}

		sound, err := base64.StdEncoding.DecodeString(event.Audio)
		if err != nil {
			return nil, nil, fmt.Errorf("%w: %w", ErrSpeak, err)
		}

		pcm = append(pcm, sound...)

		if event.Alignment != nil {
			chunks[event.Chunk] = event
		}
	}
}

/*
told are the words of every chunk on one clock.
*/
func told(chunks map[int]fishEvent) []spoken {
	var out []spoken

	for _, n := range slices.Sorted(maps.Keys(chunks)) {
		for _, s := range chunks[n].Alignment.Segments {
			out = append(out, spoken{text: s.Text, start: s.Start + chunks[n].Offset, end: s.End + chunks[n].Offset})
		}
	}

	return out
}
