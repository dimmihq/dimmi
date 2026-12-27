package presenter_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	_ "image/jpeg" // The pictures that come with dimmi are read below.
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/clock"
	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/httpclient/httpclienttest"

	"github.com/dimmihq/dimmi/app/integrations/film"
	"github.com/dimmihq/dimmi/app/integrations/presenter"
	"github.com/dimmihq/dimmi/app/integrations/voice"
)

/*
second is how many bytes a second of a spoken line has, after the header.
*/
const (
	second = 44100 * 2
	header = 44
)

/*
fakeHTTP returns a client that only a fresh fake answers.
*/
func fakeHTTP(t *testing.T) (*httpclient.Client, *httpclienttest.Fake) {
	t.Helper()
	client, err := httpclient.New(httpclient.Config{AllowFakes: true})
	require.NoError(t, err)
	return client, httpclienttest.New(client).PreventStrayRequests()
}

/*
answer is a JSON response.
*/
func answer(status int, body string) httpclient.Response {
	return httpclient.Response{
		Status: status, Header: fhttp.Header{"Content-Type": {"application/json"}}, Body: []byte(body),
	}
}

/*
line is a line of this many seconds with one word in it.
*/
func line(seconds float64) voice.Spoken {
	sound := append([]byte("RIFF"), make([]byte, header-4+int(seconds)*second)...)
	return voice.Spoken{Sound: sound, Line: film.Line{
		Seconds: seconds, Words: []film.Word{{Start: 1, End: 1.5}},
	}}
}

func TestReadyMadePresenters(t *testing.T) {
	t.Parallel()

	voices := map[string]bool{}
	for _, v := range voice.Voices() {
		voices[v.Key] = true
	}
	for _, p := range presenter.Presenters() {
		assert.True(t, voices[p.Voice], "%s speaks with a voice there is not", p.Name)
		raw, err := presenter.Picture(p.Key)
		require.NoError(t, err)
		size, _, err := image.DecodeConfig(bytes.NewReader(raw))
		require.NoError(t, err)
		assert.Equal(t, 16*size.Height, 9*size.Width, "%s does not fill a video", p.Name)
	}
	_, err := presenter.Picture("../catalog")
	assert.ErrorIs(t, err, presenter.ErrUnknown)
	assert.NotEqual(t, presenter.Outfit(0), presenter.Outfit(1))
}

func TestPainter(t *testing.T) {
	t.Parallel()

	picture := base64.StdEncoding.EncodeToString([]byte("a face"))

	t.Run("draws versions with OpenAI and counts the tokens", func(t *testing.T) {
		t.Parallel()
		client, fake := fakeHTTP(t)
		fake.Stub("POST https://api.openai.com/v1/images/generations", answer(200, `{"data":[{"b64_json":"`+picture+
			`"},{"b64_json":"`+picture+`"}],"usage":{"input_tokens":100,"output_tokens":1000}}`))

		out, err := (&presenter.Painter{HTTP: client}).Draw(t.Context(),
			presenter.Access{Service: presenter.OpenAI, URL: presenter.OpenAIURL, Key: "k"},
			"A man >>> with a beard", 2)

		require.NoError(t, err)
		assert.Len(t, out.Pictures, 2)
		assert.Equal(t, int64(30_800), out.CostMicros)
		body := string(fake.Sent()[0].Body)
		assert.Contains(t, body, "must not resemble any real person")
		var sent struct{ Prompt string }
		require.NoError(t, json.Unmarshal([]byte(body), &sent))
		assert.Equal(t, 1, strings.Count(sent.Prompt, ">>>"), "a description ended its own marks")
	})

	t.Run("dresses a presenter through OpenRouter for the price it names", func(t *testing.T) {
		t.Parallel()
		client, fake := fakeHTTP(t)
		fake.Stub("POST https://openrouter.ai/api/v1/images",
			answer(200, `{"data":[{"b64_json":"`+picture+`"}],"usage":{"cost":0.043}}`))

		out, err := (&presenter.Painter{HTTP: client}).Dress(t.Context(),
			presenter.Access{Service: presenter.OpenRouter, URL: presenter.OpenRouterURL, Key: "k"},
			presenter.Dressing{Picture: []byte("before"), Outfit: "a red jumper", Place: "office"})

		require.NoError(t, err)
		assert.Equal(t, [][]byte{[]byte("a face")}, out.Pictures)
		assert.Equal(t, int64(43_000), out.CostMicros)
		assert.Contains(t, string(fake.Sent()[0].Body), "a red jumper")
		assert.Contains(t, string(fake.Sent()[0].Body), base64.StdEncoding.EncodeToString([]byte("before")))
	})

	t.Run("tells a refused description from a service that is down", func(t *testing.T) {
		t.Parallel()
		for status, want := range map[int]error{400: presenter.ErrRefused, 503: presenter.ErrDraw} {
			client, fake := fakeHTTP(t)
			fake.Stub("*", answer(status, `{}`))
			_, err := (&presenter.Painter{HTTP: client}).Draw(t.Context(),
				presenter.Access{Service: presenter.OpenAI, URL: presenter.OpenAIURL, Key: "k"}, "Somebody famous", 1)
			require.ErrorIs(t, err, want)
		}
	})

	t.Run("draws nothing without a key", func(t *testing.T) {
		t.Parallel()
		client, _ := fakeHTTP(t)
		_, err := (&presenter.Painter{HTTP: client}).Draw(t.Context(), presenter.Access{}, "A man", 1)
		assert.ErrorIs(t, err, presenter.ErrNotConfigured)
	})
}

func TestAnimator(t *testing.T) {
	t.Parallel()

	t.Run("makes a clip with OpenRouter whose sound is the recording half a second later", func(t *testing.T) {
		t.Parallel()
		client, fake := fakeHTTP(t)
		fake.Stub("POST https://openrouter.ai/api/v1/videos",
			answer(202, `{"id":"gen-1","status":"completed","usage":{"cost":0.4}}`)).
			Stub("GET https://openrouter.ai/api/v1/videos/gen-1/content",
				httpclient.Response{Status: 200, Body: []byte("clip")})

		out, err := (&presenter.Animator{HTTP: client, Clock: clock.System()}).Say(t.Context(),
			presenter.Access{Service: presenter.OpenRouter, URL: presenter.OpenRouterURL, Key: "k"},
			presenter.Saying{Picture: []byte("face"), Text: "Hello there.", Spoken: line(3)})

		require.NoError(t, err)
		assert.Equal(t, "clip", string(out.Video))
		assert.Equal(t, int64(400_000), out.CostMicros)
		assert.InDelta(t, 1.5, out.Line.Words[0].Start, 1e-9)
		assert.InDelta(t, 4.2, out.Line.Seconds, 1e-9)

		var sent struct {
			Prompt     string `json:"prompt"`
			Duration   int    `json:"duration"`
			References []struct {
				Audio struct{ URL string } `json:"audio_url"`
			} `json:"input_references"`
		}
		require.NoError(t, json.Unmarshal(fake.Sent()[0].Body, &sent))
		assert.Equal(t, 5, sent.Duration)
		assert.True(t, strings.HasSuffix(sent.Prompt, "Copy the audio from @Audio1 as is."))
		address := strings.TrimPrefix(sent.References[1].Audio.URL, "data:audio/wav;base64,")
		sound, err := base64.StdEncoding.DecodeString(address)
		require.NoError(t, err)
		assert.Len(t, sound, header+3*second+second/2)
	})

	t.Run("makes a clip with Meta, which names no price", func(t *testing.T) {
		t.Parallel()
		client, fake := fakeHTTP(t)
		fake.Stub("POST https://api.meta.ai/v1/videos", answer(200, `{"id":"v1","status":"completed"}`)).
			Stub("GET https://api.meta.ai/v1/videos/v1/content", httpclient.Response{Status: 200, Body: []byte("clip")})

		out, err := (&presenter.Animator{HTTP: client, Clock: clock.System()}).Say(t.Context(),
			presenter.Access{Service: presenter.Meta, URL: presenter.MetaURL, Key: "k"},
			presenter.Saying{Picture: []byte("face"), Text: "Hi.", Spoken: line(1)})

		require.NoError(t, err)
		assert.Equal(t, int64(320_000), out.CostMicros, "the shortest clip is four seconds")
		assert.Contains(t, string(fake.Sent()[0].Body), `"image_url":"data:image/jpeg;base64,`)
	})

	t.Run("gives up on a clip that failed and refuses a line that is too long", func(t *testing.T) {
		t.Parallel()
		client, fake := fakeHTTP(t)
		fake.Stub("POST *", answer(200, `{"id":"v1","status":"failed"}`))
		a := &presenter.Animator{HTTP: client, Clock: clock.System()}
		with := presenter.Access{Service: presenter.Meta, URL: presenter.MetaURL, Key: "k"}

		_, err := a.Say(t.Context(), with, presenter.Saying{Spoken: line(1)})
		require.ErrorIs(t, err, presenter.ErrClip)
		_, err = a.Say(t.Context(), with, presenter.Saying{Spoken: line(29)})
		require.ErrorIs(t, err, presenter.ErrTooLong)
		assert.Len(t, fake.Sent(), 1)
	})
}

func TestAHostIsToldWhereToLook(t *testing.T) {
	t.Parallel()

	client, fake := fakeHTTP(t)
	fake.Stub("POST https://openrouter.ai/api/v1/videos", answer(202, `{"id":"gen-1","status":"completed"}`)).
		Stub("GET https://openrouter.ai/api/v1/videos/gen-1/content", httpclient.Response{Status: 200, Body: []byte("take")})

	a := &presenter.Animator{HTTP: client, Clock: clock.System()}
	with := presenter.Access{Service: presenter.OpenRouter, URL: presenter.OpenRouterURL, Key: "k"}
	in := presenter.Hosting{
		Picture: []byte("face"), Sound: []byte("sound"), Staging: film.StagingDesk,
		Reel: film.Reel{Until: 8.2, Camera: film.CameraFront, First: true, Last: true, Beats: []film.Beat{
			{
				From: 0.6, Until: 2, Text: "Let me show you.", ToViewer: true,
				Direction: "Wry, half a smile. One palm turns up on 'next week'. A nod on \"show\".",
			},
			{From: 2.5, Until: 5, Text: "I'll open the project."},
			{From: 5.6, Until: 7, Text: "That's it.", ToViewer: true},
		}},
	}
	out, err := a.Host(t.Context(), with, in)
	require.NoError(t, err)
	assert.Equal(t, "take", string(out.Video))
	assert.Equal(t, int64(720_000), out.CostMicros)

	var sent struct{ Prompt string }
	require.NoError(t, json.Unmarshal(fake.Sent()[0].Body, &sent))
	assert.Contains(t, sent.Prompt, "Tone and expression: Wry, half a smile. A nod on show. The body: they lean in")
	assert.Contains(t, sent.Prompt, "2.0-2.5s: they turn to the laptop")
	assert.Contains(t, sent.Prompt, "5.0-5.6s: they leave the laptop")
	assert.Contains(t, sent.Prompt, "the smile grows on the last words")
	assert.Contains(t, sent.Prompt, "7.0-8.2s: mouth closed, a warm, satisfied smile")
	assert.True(t, strings.HasSuffix(sent.Prompt, "Copy the audio from @Audio1 as is."))

	in.Reel.Camera = film.CameraSide
	in.Reel.Until = 8.05
	in.Reel.Beats[1].Direction = "Glances at the laptop. A warm nod."
	out, err = a.Host(t.Context(), with, in)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(fake.Sent()[2].Body, &sent))
	assert.Contains(t, sent.Prompt, "never look into this lens")
	assert.Contains(t, sent.Prompt, "The laptop on it has its back to this lens")
	assert.Equal(t, 1, strings.Count(sent.Prompt, "laptop"), "told to use it, they turn it around")
	assert.Contains(t, sent.Prompt, "Tone and expression: A warm nod.")
	assert.Equal(t, int64(640_000), out.CostMicros, "no second is bought for one more picture")

	in.Reel.Beats = in.Reel.Beats[:1]
	in.Staging, in.Reel.Camera = film.StagingPanel, film.CameraFront
	_, err = a.Host(t.Context(), with, in)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(fake.Sent()[4].Body, &sent))
	assert.NotContains(t, sent.Prompt, "laptop", "they stand, with nothing before them")

	in.Reel.Until = 31
	_, err = a.Host(t.Context(), with, in)
	require.ErrorIs(t, err, presenter.ErrTooLong)
}

/*
TestADeskHasTheColorAndTheLogo looks at what is asked of the one who draws.
*/
func TestADeskHasTheColorAndTheLogo(t *testing.T) {
	t.Parallel()

	client, fake := fakeHTTP(t)
	fake.Stub("POST https://openrouter.ai/api/v1/images", answer(200, `{"data":[{"b64_json":"aGk="}]}`))

	p := &presenter.Painter{HTTP: client}
	with := presenter.Access{Service: presenter.OpenRouter, URL: presenter.OpenRouterURL, Key: "k"}
	in := presenter.Dressing{
		Picture: []byte("face"), Outfit: presenter.Outfit(0), Place: "studio", Staging: film.StagingDesk,
		Color: "#7c3aed", Logo: []byte("\x89PNG logo"),
	}

	asked := func(n int) (prompt string, pictures int) {
		var sent struct {
			Prompt     string
			References []any `json:"input_references"`
		}

		require.NoError(t, json.Unmarshal(fake.Sent()[n].Body, &sent))

		return sent.Prompt, len(sent.References)
	}

	_, err := p.Dress(t.Context(), with, in)
	require.NoError(t, err)
	prompt, pictures := asked(0)
	assert.Contains(t, prompt, "rich purple (#7c3aed)")
	assert.Contains(t, prompt, "the logo from the second image")
	assert.Equal(t, 2, pictures)

	in.Staging, in.Logo = film.StagingFront, nil
	_, err = p.Dress(t.Context(), with, in)
	require.NoError(t, err)
	prompt, pictures = asked(1)
	assert.Contains(t, prompt, "chroma key green")
	assert.Equal(t, 1, pictures)

	in.Staging = film.StagingPanel
	_, err = p.Dress(t.Context(), with, in)
	require.NoError(t, err)
	prompt, _ = asked(2)
	assert.NotContains(t, prompt, "desk", "they stand")
	assert.Contains(t, prompt, film.Backdrop("#7c3aed"), "the wall has a tone of the color")
	assert.NotContains(t, prompt, "warm", "a warm lamp gives the wall a second color")

	for n := range 16 {
		assert.NotContains(t, presenter.OutfitFor(n, film.StagingFront), "green")
		assert.NotContains(t, presenter.OutfitFor(n, film.StagingPanel), "pale blue")
	}
}

func TestAccessHidesItsKey(t *testing.T) {
	t.Parallel()
	with := presenter.Access{Service: presenter.Meta, Key: "secret"}
	assert.NotContains(t, with.String()+with.GoString(), "secret")
}
