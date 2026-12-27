/*
|--------------------------------------------------------------------------
| Clips
|--------------------------------------------------------------------------
|
| Muse Video 2 makes a picture say a line. It gets the line as it was
| already spoken and is told to keep that sound as it is, so the person
| has the voice of the narration, and when each word is said is known
| without listening to the clip. A clip takes about a minute, so it is
| asked for and then looked after, at Meta or by way of OpenRouter.
|
*/

package presenter

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"

	"github.com/dimmihq/dimmi/app/integrations/film"
	"github.com/dimmihq/dimmi/app/integrations/voice"
)

/*
ErrClip means a clip could not be made, and ErrTooLong that a line takes
longer to say than a clip can be.
*/
var (
	ErrClip    = errors.New("presenter: the clip could not be made")
	ErrTooLong = errors.New("presenter: the line is too long for one clip")
)

/*
The limits of a clip in seconds, and what a second costs in millionths of
a dollar. A clip starts with a breath before the line and ends with a
smile after it.
*/
const (
	clipLeast   = 4
	clipMost    = 30
	soundType   = "audio/wav"
	breath      = 0.5
	smile       = 0.7
	clipTimeout = 5 * time.Minute
	clipPoll    = 4 * time.Second
	clipBytes   = 128 << 20
	askTimeout  = 90 * time.Second
	clipMicros  = 80_000
)

/*
Animator makes clips with Muse.
*/
type Animator struct {
	HTTP  *httpclient.Client
	Clock clock.Clock
}

/*
Saying is a line for the person in a picture: its words, how they were
spoken and, when the script says so, how they are acted.
*/
type Saying struct {
	Picture   []byte
	Text      string
	Direction string
	Spoken    voice.Spoken
}

/*
Clip is a line said on camera: an MP4 file with its own sound, when its
words are said, and what it cost in millionths of a dollar. Line.Seconds
is how much of the file to play.
*/
type Clip struct {
	Video      []byte
	Line       film.Line
	CostMicros int64
}

/*
Say makes the clip of one line.
*/
func (a *Animator) Say(ctx context.Context, with Access, in Saying) (Clip, error) {
	if !with.Configured() || (with.Service != Meta && with.Service != OpenRouter) {
		return Clip{}, ErrNotConfigured
	}

	plays := breath + in.Spoken.Line.Seconds + smile
	if plays > clipMost {
		return Clip{}, ErrTooLong
	}

	sound, err := voice.After(in.Spoken.Sound, breath)
	if err != nil {
		return Clip{}, fmt.Errorf("%w: %w", ErrClip, err)
	}

	ctx, cancel := context.WithTimeout(ctx, clipTimeout)
	defer cancel()

	out, err := a.make(ctx, with, ordered{
		plays: plays, prompt: sayPrompt(in.Text, direction(in.Direction), in.Spoken.Line.Seconds),
		picture: in.Picture, sound: sound,
	})
	if err != nil {
		return out, err
	}

	for _, w := range in.Spoken.Line.Words {
		w.Start, w.End = w.Start+breath, w.End+breath
		out.Line.Words = append(out.Line.Words, w)
	}

	return out, nil
}

/*
ordered is a clip that is wanted: how many seconds it plays, how many are
bought when not just all of them, what happens in it, who and what is heard.
*/
type ordered struct {
	plays          float64
	buys           int
	prompt         string
	picture, sound []byte
}

/*
make orders a clip, waits for it and brings it back.
Its cost is known as soon as it is made, also when the file is lost.
*/
func (a *Animator) make(ctx context.Context, with Access, in ordered) (Clip, error) {
	var asked work

	lasts := max(cmp.Or(in.buys, int(math.Ceil(in.plays))), clipLeast)

	err := a.read(with, &asked, func(r *httpclient.Request) (*httpclient.Response, error) {
		return r.Post(ctx, with.URL+"/videos", order(with.Service, lasts, in.prompt,
			[2]string{dataURL(jpeg, in.picture), dataURL(soundType, in.sound)}))
	})
	if err != nil {
		return Clip{}, err
	}

	done, err := a.finished(ctx, with, asked)
	if err != nil {
		return Clip{}, err
	}

	out := Clip{CostMicros: int64(lasts) * clipMicros, Line: film.Line{Seconds: in.plays}}
	if done.Usage.Cost > 0 {
		out.CostMicros = micros(done.Usage.Cost)
	}

	out.Video, err = a.download(ctx, with, done.ID)

	return out, err
}

/*
order asks for a clip in the words of the service: both take the same
model and files under other names. The files are the picture and the
sound, as data addresses.
*/
func order(service string, lasts int, prompt string, files [2]string) map[string]any {
	if service == Meta {
		return map[string]any{
			"model": "muse-video-2.0", "prompt": prompt, "duration": lasts, "resolution": "720p", "ratio": "16:9",
			"reference_images": []any{map[string]string{"image_url": files[0]}},
			"reference_audios": []any{map[string]string{"audio_url": files[1]}},
		}
	}

	return map[string]any{
		"model": "meta/muse-video-2", "prompt": prompt, "duration": lasts, "resolution": "720p",
		"aspect_ratio": "16:9", "generate_audio": true,
		"input_references": []any{
			reference("image_url", files[0]), reference("audio_url", files[1]),
		},
	}
}

/*
sayPrompt describes the take. Its last line is one the model was taught:
it keeps the recording as the clip's sound instead of saying it again.
*/
func sayPrompt(text, wanted string, seconds float64) string {
	acted := "with an easy smile and one or two open-hand gestures that fit the words, then bring their hands back " +
		"together"
	if wanted != "" {
		acted = "like this: " + wanted
	}

	return "A take from a premium product film, with a presenter who is great on camera: warm, quick, a little " +
		"playful, talking to one person they like. The presenter is the person in @Image1: exactly the same face, " +
		"age, hair, clothes, body, framing and background. One take without a cut, the camera locked off, no zoom, " +
		"50mm lens.\n" + performance +
		"They speak straight to camera, with tight, accurate lip sync to @Audio1. No other voice, no music.\n" +
		"0.0-0.5s: a small breath in, eyes already smiling, mouth closed.\n" +
		fmt.Sprintf("0.5-%.1fs: they say \"", breath+seconds) + text + "\" " + acted + ".\n" +
		"After the line: mouth closed, warm smile, holding eye contact until the end.\n" +
		"Hands always have five natural fingers. No captions, no on-screen text, no logos.\n" +
		"Copy the audio from @Audio1 as is."
}

/*
work is a clip that is being made.
*/
type work struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Usage  struct {
		Cost float64 `json:"cost"`
	} `json:"usage"`
}

/*
finished waits until a clip is made. A look that fails is no reason to
give up on a clip that is paid for.
*/
func (a *Animator) finished(ctx context.Context, with Access, w work) (work, error) {
	for {
		switch w.Status {
		case "completed":
			return w, nil
		case "failed", "cancelled", "expired": //nolint:misspell // The service spells it so.
			return w, fmt.Errorf("%w: the work ended as %s", ErrClip, w.Status)
		}

		select {
		case <-ctx.Done():
			return w, fmt.Errorf("%w: %w", ErrClip, ctx.Err())
		case <-a.Clock.After(clipPoll):
		}

		var next work

		err := a.read(with, &next, func(r *httpclient.Request) (*httpclient.Response, error) {
			return r.Get(ctx, with.URL+"/videos/"+w.ID)
		})
		if err == nil {
			next.ID = w.ID
			w = next
		}
	}
}

/*
download reads a finished clip.
*/
func (a *Animator) download(ctx context.Context, with Access, id string) ([]byte, error) {
	answer, err := a.HTTP.New().WithToken(with.Key).Timeout(askTimeout).MaxBody(clipBytes).
		Get(ctx, with.URL+"/videos/"+id+"/content")
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrClip, err)
	}

	if answer.Status != http.StatusOK || len(answer.Body) == 0 {
		return nil, fmt.Errorf("%w: the file answered %d", ErrClip, answer.Status)
	}

	return answer.Body, nil
}

/*
read sends a request and reads its answer into a value.
*/
func (a *Animator) read(with Access, into any, send func(*httpclient.Request) (*httpclient.Response, error)) error {
	answer, err := send(a.HTTP.New().WithToken(with.Key).Timeout(askTimeout))
	if err != nil {
		return fmt.Errorf("%w: %w", ErrClip, err)
	}

	if answer.Status < http.StatusOK || answer.Status >= 300 {
		return fmt.Errorf("%w: it answered %d", ErrClip, answer.Status)
	}

	if err := answer.JSON(into); err != nil {
		return fmt.Errorf("%w: %w", ErrClip, err)
	}

	return nil
}
