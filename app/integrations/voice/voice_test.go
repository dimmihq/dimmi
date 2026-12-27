package voice

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"math"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/httpclient/httpclienttest"
	"github.com/dimmihq/dimmi/framework/ids"
)

/*
sound makes raw samples: each entry a stretch in seconds, a tone when
positive and silence when negative.
*/
func sound(stretches ...float64) []byte {
	var out []byte

	for _, s := range stretches {
		for i := range int(math.Abs(s) * sampleRate) {
			v := 0.0
			if s > 0 {
				v = math.Sin(float64(i)*0.05) * 9000
			}

			out = binary.LittleEndian.AppendUint16(out, uint16(int16(v))) //nolint:gosec // The bits of a sample.
		}
	}

	return out
}

func TestTokensSayWordsTheWayTheyAreSaid(t *testing.T) {
	t.Parallel()

	text := `Copy the "HMAC" secret from Acme.`
	words := tokens(text, "en", []Pronunciation{{Word: "acme", Say: "Ack-me"}})

	assert.Equal(t, `Copy the "<|phoneme_start|>EY1 CH M AE2 K<|phoneme_end|>" secret from Ack-me.`,
		assembled(text, words))

	for _, w := range words {
		assert.NotContains(t, text[w.from:w.to], " ")
	}

	assert.Equal(t, "HMAC kopieren.", assembled("HMAC kopieren.", tokens("HMAC kopieren.", "de", nil)),
		"the sounds of English words are for English only")
	assert.Len(t, tokens("打开你的项目，然后选择", "zh", nil), 10, "a script without spaces is timed by character")
}

func TestTimedMatchesWordsAndFillsGaps(t *testing.T) {
	t.Parallel()

	words := tokens("Open the HMAC page, then stop.", "en", nil)
	heard := []spoken{
		{"Open", 0, 0.3},
		{"the", 0.3, 0.4},
		{"page", 1.0, 1.4},
		{"then", 1.6, 1.8},
		{"stop", 1.8, 1.9},
	}

	out := timed(words, heard, 2.4)

	require.Len(t, out, 6)
	assert.InDelta(t, 0.4, out[2].Start, 0.001, "a word sent as sounds fills the gap")
	assert.InDelta(t, 1.0, out[2].End, 0.001)
	assert.InDelta(t, 1.0, out[3].Start, 0.001)
	assert.InDelta(t, 2.4, out[5].End, 0.001, "the last word ends with the sound")
}

func TestGuessedFollowsThePauses(t *testing.T) {
	t.Parallel()

	text := "Open the project, then choose the people. Done."
	pcm := sound(1.2, -0.3, 1.5, -0.5, 0.6, -1)
	pauses, pcm := silences(pcm)

	require.Len(t, pauses, 2)
	assert.InDelta(t, 4.18, seconds(pcm), 0.05, "the silence at the end is cut")

	words := tokens(text, "en", nil)
	out := timed(words, guessed(words, text, pauses, seconds(pcm)), seconds(pcm))

	require.Len(t, out, 8)
	assert.InDelta(t, 1.2, out[2].End, 0.03)
	assert.InDelta(t, 1.5, out[3].Start, 0.03)
	assert.InDelta(t, 3.5, out[7].Start, 0.03)
}

func TestALineKeepsTheSoftSoundItEndsWith(t *testing.T) {
	t.Parallel()

	soft := sound(0.3)
	for i := 0; i < len(soft); i += sampleBytes {
		v := int16(binary.LittleEndian.Uint16(soft[i:])) / 40 //nolint:gosec // The bits of a sample.
		binary.LittleEndian.PutUint16(soft[i:], uint16(v))
	}

	_, pcm := silences(slices.Concat(sound(1), soft, sound(-1)))

	assert.InDelta(t, 1.38, seconds(pcm), 0.02, "an s is far quieter than a vowel, and still heard")
}

func TestToldPutsChunksOnOneClock(t *testing.T) {
	t.Parallel()

	var first, second fishEvent
	require.NoError(t, json.Unmarshal([]byte(`{"audio_base64":"`+base64.StdEncoding.EncodeToString([]byte{1, 2})+
		`","chunk_seq":0,"chunk_audio_offset_sec":0,"alignment":{"segments":[{"text":"Hello","start":0,"end":0.4}]}}`),
		&first))
	require.NoError(t, json.Unmarshal([]byte(`{"chunk_seq":1,"chunk_audio_offset_sec":2.5,`+
		`"alignment":{"segments":[{"text":"world","start":0.1,"end":0.4}]}}`),
		&second))

	assert.Equal(t, []spoken{{"Hello", 0, 0.4}, {"world", 2.6, 2.9}}, told(map[int]fishEvent{1: second, 0: first}))
}

/*
A long line comes as one event of several megabytes.
*/
func TestALongLineIsSpoken(t *testing.T) {
	t.Parallel()

	client, err := httpclient.New(httpclient.Config{AllowFakes: true})
	require.NoError(t, err)

	pcm := base64.StdEncoding.EncodeToString(sound(20))
	httpclienttest.New(client).Stub("https://voice.example.test/*", httpclient.Response{
		Status: 200, Body: []byte(`data: {"audio_base64":"` + pcm + `"}` + "\n\n"),
	})

	for _, own := range []bool{false, true} {
		access := func(context.Context, ids.UUID) (Access, error) {
			return Access{URL: "https://voice.example.test", Key: "key", Own: own}, nil
		}
		said, err := (&Client{HTTP: client, Access: access}).
			Speak(t.Context(), Speech{Text: "One long sentence.", Voice: "ethan", Language: "en"})

		require.NoError(t, err)
		assert.InDelta(t, 20, said.Line.Seconds, 0.2)
		assert.Equal(t, own, said.CostMicros == 0, "a workspace's own key is billed by its provider")
	}
}
