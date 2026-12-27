package voice

import (
	"encoding/binary"
	"math"
	"strings"
	"unicode/utf8"
)

/*
The sound a voice sends: 16 bit samples of one channel, this many a
second, and the stretch its loudness is measured over. Below quietest is a
pause between words. A soft s at the end of a line is as quiet as that, so
a line only ends where nothing at all is heard, which is below silent.
*/
const (
	sampleRate  = 44100
	sampleBytes = 2
	wavHeader   = 44
	windowSize  = sampleRate / 100
	quietest    = 0.012
	silent      = 0.0005
	shortPause  = 0.09
)

/*
seconds is how long raw samples last.
*/
func seconds(pcm []byte) float64 { return float64(len(pcm)/sampleBytes) / sampleRate }

/*
wav puts the header in front of raw samples that makes them a file.
*/
func wav(pcm []byte) []byte {
	out := make([]byte, 0, wavHeader+len(pcm))
	size := uint32(len(pcm)) //nolint:gosec // A line is at most a few minutes.

	out = append(out, "RIFF"...)
	out = binary.LittleEndian.AppendUint32(out, 36+size)
	out = append(out, "WAVEfmt "...)
	out = binary.LittleEndian.AppendUint32(out, 16)
	out = binary.LittleEndian.AppendUint16(out, 1)
	out = binary.LittleEndian.AppendUint16(out, 1)
	out = binary.LittleEndian.AppendUint32(out, sampleRate)
	out = binary.LittleEndian.AppendUint32(out, sampleRate*sampleBytes)
	out = binary.LittleEndian.AppendUint16(out, sampleBytes)
	out = binary.LittleEndian.AppendUint16(out, sampleBytes*8)
	out = append(out, "data"...)
	out = binary.LittleEndian.AppendUint32(out, size)

	return append(out, pcm...)
}

/*
After is a spoken line that starts later: a WAV file as Speak returns it,
with silence of this many seconds in front.
*/
func After(sound []byte, wait float64) ([]byte, error) {
	if len(sound) <= wavHeader || string(sound[:4]) != "RIFF" {
		return nil, ErrSpeak
	}

	quiet := make([]byte, int(wait*sampleRate)*sampleBytes, int(wait*sampleRate)*sampleBytes+len(sound))

	return wav(append(quiet, sound[wavHeader:]...)), nil
}

/*
Track lays spoken lines, WAV files as Speak returns them, into silence of
this many seconds, each at its moment.
*/
func Track(lasts float64, at []float64, sounds [][]byte) ([]byte, error) {
	out := make([]byte, int(lasts*sampleRate)*sampleBytes)

	for i, sound := range sounds {
		from := int(at[i]*sampleRate) * sampleBytes
		if len(sound) <= wavHeader || string(sound[:4]) != "RIFF" || from < 0 || from >= len(out) {
			return nil, ErrSpeak
		}

		copy(out[from:], sound[wavHeader:])
	}

	return wav(out), nil
}

/*
Cut is a part of a WAV file as Track returns it, between two moments, with
silence of this many seconds in front.
*/
func Cut(sound []byte, from, until, wait float64) ([]byte, error) {
	if len(sound) <= wavHeader || string(sound[:4]) != "RIFF" {
		return nil, ErrSpeak
	}

	pcm := sound[wavHeader:]
	first := min(max(int(from*sampleRate), 0)*sampleBytes, len(pcm))
	after := min(max(int(until*sampleRate)*sampleBytes, first), len(pcm))

	return wav(append(make([]byte, int(wait*sampleRate)*sampleBytes), pcm[first:after]...)), nil
}

/*
silences are the stretches in which nothing is said, and trimmed the
sound without the one at its end.
*/
func silences(pcm []byte) (list [][2]float64, trimmed []byte) {
	from, last := -1, 0
	count := len(pcm) / sampleBytes / windowSize

	for w := range count {
		loud := loudness(pcm[w*windowSize*sampleBytes:][:windowSize*sampleBytes])
		if loud >= silent {
			last = w + 1
		}

		if loud < quietest {
			if from < 0 {
				from = w
			}

			continue
		}

		if at := float64(from) / 100; from >= 0 && float64(w)/100-at >= shortPause {
			list = append(list, [2]float64{at, float64(w) / 100})
		}

		from = -1
	}

	/* A breath after the last sound, so it does not end cut off. */
	keep := min((last+8)*windowSize*sampleBytes, len(pcm))

	return list, pcm[:keep]
}

/*
loudness is the strength of samples, from 0 to 1.
*/
func loudness(pcm []byte) float64 {
	sum := 0.0

	for i := 0; i+1 < len(pcm); i += sampleBytes {
		v := float64(int16(binary.LittleEndian.Uint16(pcm[i:]))) / math.MaxInt16 //nolint:gosec // The bits of a sample.
		sum += v * v
	}

	return math.Sqrt(sum / float64(len(pcm)/sampleBytes))
}

/*
guessed works out when words are said from the sound alone, for a voice
that does not tell: each comma and full stop is a pause that can be
heard, and between two of them words take as long as they are.
*/
func guessed(words []token, text string, pauses [][2]float64, lasts float64) []spoken {
	total := 0.0
	for _, w := range words {
		total += w.weight
	}

	out := make([]spoken, len(words))
	at, begun, since := 0.0, 0, 0.0
	said := 0.0

	for i, w := range words {
		said += w.weight

		end := lasts
		if i < len(words)-1 {
			if !pausesAfter(text[w.from:w.to]) {
				continue
			}

			expected := since + (lasts-since)*said/total
			pause, ok := nearest(pauses, expected, at)

			if !ok {
				continue
			}

			end = pause[0]
			since = pause[1]
		}

		weights := 0.0
		for _, v := range words[begun : i+1] {
			weights += v.weight
		}

		start := at
		for j, v := range words[begun : i+1] {
			took := (end - at) * v.weight / weights
			out[begun+j] = spoken{text: v.sent, start: start, end: start + took}
			start += took
		}

		total -= said
		said, begun, at = 0, i+1, since
	}

	return out
}

/*
pausesAfter reports whether a voice takes a breath after a word.
*/
func pausesAfter(word string) bool {
	r, _ := utf8.DecodeLastRuneInString(strings.TrimRight(word, `"'”’»)`))

	return strings.ContainsRune(".!?,;:。！？，、；：।؟،", r)
}

/*
nearest is the pause closest to a moment, among those after another. One
that is far off belongs to a different word.
*/
func nearest(pauses [][2]float64, to, after float64) ([2]float64, bool) {
	const far = 1.2

	best, ok := [2]float64{}, false

	for _, p := range pauses {
		away := math.Abs(p[0] - to)
		if p[0] > after+0.05 && away < far && (!ok || away < math.Abs(best[0]-to)) {
			best, ok = p, true
		}
	}

	return best, ok
}
