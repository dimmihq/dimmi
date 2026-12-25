/*
|--------------------------------------------------------------------------
| Reels
|--------------------------------------------------------------------------
|
| The host's footage is ordered in pieces, for the moments they are seen
| and no others, since every second of it costs money. At a desk the
| pieces are shots of a few seconds from two cameras in turns, cut where
| the host takes a breath. Anywhere else one camera runs on.
|
*/

package film

import (
	"cmp"
	"math"
	"strings"
)

/*
The cameras. The front one is spoken to. The side one watches the host
speak to it.
*/
const (
	CameraFront = "front"
	CameraSide  = "side"
)

/*
The shortest reel, the longest shot of a desk and the length one likes to
have, how long the host stays still before they move aside, and the
silence a reel starts with when it cuts into a sentence, in seconds. Footage
is sold in whole seconds: the last picture is held this long rather than
buy one more. A second saved only decides between cuts that are as good, so it
counts as little as moving one by this much.
*/
const (
	reelLeast = 4.0
	shotMost  = 7.5
	shotLikes = 5.5
	stillLeft = 1.2
	reelLead  = 0.5
	reelHeld  = 0.1
	secondFor = 0.2
)

/*
Beat is what the host says in a reel, in seconds from its start, whether
they look at the viewer or at their work, and how they say it.
*/
type Beat struct {
	From, Until float64
	Text        string
	ToViewer    bool
	Direction   string
}

/*
Reel is a stretch of a video that one piece of the host's footage covers.
Lead is how much sooner the footage starts than it is seen. First and Last
tell the ones the video opens and closes with.
*/
type Reel struct {
	Cue

	Until       float64
	Camera      string
	Beats       []Beat
	First, Last bool
}

/*
Seconds is how long its footage is.
*/
func (r Reel) Seconds() float64 { return r.Until - r.From + r.Lead }

/*
Bought is how many seconds of footage it takes.
*/
func (r Reel) Bought() int { return bought(r.Seconds()) }

func bought(seconds float64) int { return int(math.Ceil(max(seconds-reelHeld, reelLeast) - 0.001)) }

/*
Heard is the moment of the video the host has said everything of a reel,
with a breath after it.
*/
func (r Reel) Heard() float64 {
	if len(r.Beats) == 0 {
		return r.From
	}

	return min(r.From-r.Lead+min(r.Beats[len(r.Beats)-1].Until+0.1, float64(r.Bought())), r.Until)
}

/*
stretch is a part of the video in which the host is seen all the time.
*/
type stretch struct{ from, until float64 }

/*
stretches are the parts with the host. One lasts until they melted away.
*/
func (t Timeline) stretches() []stretch {
	var out []stretch

	for i, s := range t.shows {
		until := t.Length
		if i+1 < len(t.shows) {
			until = t.shows[i+1].from
		}

		switch n := len(out); {
		case s.host == "":
			if i > 0 && t.shows[i-1].host != "" {
				out[n-1].until = min(out[n-1].until+melts, t.Length)
			}
		case i > 0 && t.shows[i-1].host != "":
			out[n-1].until = until
		default:
			out = append(out, stretch{s.from, until})
		}
	}

	return out
}

/*
Reels divides what is seen of the host into pieces of footage, none longer
than most seconds.
*/
func (t Timeline) Reels(p Plan, lines []Line, staging string, most float64) []Reel {
	var out []Reel

	for _, s := range t.stretches() {
		first := len(out)

		for from := s.from; from < s.until; {
			until := s.until
			if staging == StagingDesk {
				until = t.breath(p, lines, stretch{from, s.until}, s.began(from))
			}

			if until-from > most {
				until = t.changes(from, most)
			}

			out = append(out, Reel{
				Cue: Cue{From: from, Cut: staging == StagingDesk && from > s.from}, Until: until, Camera: CameraFront,
			})
			from = until
		}

		if staging == StagingDesk {
			t.alternate(out[first:])
		}
	}

	for i := range out {
		out[i].First, out[i].Last = i == 0, i == len(out)-1
		t.fill(&out[i], p, lines)
	}

	return out
}

/*
alternate gives shots that follow each other to the two cameras in turns.
A video opens and closes with the host looking at the viewer.
*/
func (t Timeline) alternate(shots []Reel) {
	last := len(shots) - 1
	opens, closes := shots[0].From == 0, shots[last].Until >= t.Length

	for i := range shots {
		n := i
		if closes && !opens {
			n = last - i
		} else if !opens {
			n++
		}

		if n%2 == 1 && (!closes || i < last) {
			shots[i].Camera = CameraSide
		}
	}
}

/*
breath is where a shot makes way for the next: between two sentences or at
least between two words of a line on camera, and never as the host moves
aside. Of places that are as good it is the one that buys fewer seconds, counted
from when the footage began.
*/
func (t Timeline) breath(p Plan, lines []Line, in stretch, began float64) float64 {
	best, least := in.until, math.Inf(1)
	if in.until-in.from <= shotMost {
		return best
	}

	for i, said := range t.Said {
		if p.Scenes[i].Kind != SceneHost {
			continue
		}

		latest := min(in.from+shotMost, t.stays(i), in.until-reelLeast)

		for n, w := range lines[i].Words {
			at := said + fitted(lines[i].Words, n, began-said)
			if at < in.from+reelLeast || at > latest {
				continue
			}

			before := p.Scenes[i].Narration[lines[i].Words[max(n-1, 0)].From:w.From]
			costs := bought(at-began) + bought(in.until-at+reelLead)
			if off := math.Abs(at-in.from-shotLikes) - rest(before) + secondFor*float64(costs); off < least {
				best, least = at, off
			}
		}
	}

	return best
}

/*
began is when the footage starts of a shot that is seen from a moment on.
*/
func (s stretch) began(from float64) float64 {
	if from > s.from {
		return from - reelLead
	}

	return from
}

/*
fitted is where a cut comes before a word of a line: right before it, or
sooner in the pause when the footage that began at a moment has filled its
last second there.
*/
func fitted(words []Word, n int, began float64) float64 {
	at := words[n].Start - 0.05
	if n == 0 {
		return at
	}

	lasts := at - began - reelHeld
	if full := at - (lasts - math.Floor(lasts)); full >= words[n-1].End+0.05 {
		return full
	}

	return at
}

/*
stays is until when a cut can come in a scene of the host: they sit still
for a while before they move aside.
*/
func (t Timeline) stays(scene int) float64 {
	if scene+1 < len(t.shows) && t.shows[scene+1].host != HostFull {
		return t.shows[scene+1].from - stillLeft
	}

	return t.Length
}

/*
rest is how good a place for a cut is after a word, by the sign it ends
with.
*/
func rest(word string) float64 {
	word = strings.TrimSpace(word)

	switch {
	case word == "":
		return 3 /* A line starts here. */
	case strings.HasSuffix(word, ".") || strings.HasSuffix(word, "?") || strings.HasSuffix(word, "!"):
		return 3
	case strings.HasSuffix(word, ",") || strings.HasSuffix(word, ":") || strings.HasSuffix(word, ";"):
		return 1.5
	default:
		return 0
	}
}

/*
changes is where a reel that starts at a moment makes way for the next
when it can be no longer: with a scene, if it can with one in which the
host is small.
*/
func (t Timeline) changes(from, most float64) float64 {
	best, small := from+most, false

	for _, s := range t.shows {
		if s.from < from+reelLeast || s.from > from+most || t.Length-s.from < reelLeast {
			continue
		}

		if beside := s.host != HostFull; beside || !small {
			best, small = s.from, beside
		}
	}

	return best
}

/*
fill tells a reel what is said in it. One that cuts into a sentence starts
sooner, in silence, so that the host is seen opening their mouth and not
in the middle of a word.
*/
func (t Timeline) fill(r *Reel, p Plan, lines []Line) {
	for i, said := range t.Said {
		scene, words := p.Scenes[i], lines[i].Words
		beat := Beat{
			From: said, Until: said + lines[i].Seconds, Text: scene.Narration, ToViewer: scene.Kind == SceneHost,
			Direction: scene.Direction,
		}

		/* As a host melts away the next line starts without them. */
		if beat.Until <= r.From || beat.From >= r.Until || scene.Host == "" {
			continue
		}

		if beat.From < r.From-0.01 || beat.Until > r.Until+0.01 {
			beat = beat.within(*r, said, words)
		}

		if beat.Text != "" {
			r.Beats = append(r.Beats, beat)
		}
	}

	if len(r.Beats) > 0 && r.Beats[0].From-r.From < reelLead/2 {
		r.Lead = reelLead
	}

	for i := range r.Beats {
		b := &r.Beats[i]
		b.From, b.Until = b.From-r.From+r.Lead, b.Until-r.From+r.Lead
	}
}

/*
within is the part of a line that is said in a reel.
*/
func (b Beat) within(r Reel, said float64, words []Word) Beat {
	first, after := -1, len(words)

	for i, w := range words {
		at := said + w.Start
		if first < 0 && at >= r.From-0.01 {
			first = i
		}

		if at >= r.Until-0.01 {
			after = i

			break
		}
	}

	if first < 0 || after <= first {
		b.Text = ""

		return b
	}

	from, to := words[first].From, len(b.Text)
	b.From = max(b.From, r.From)

	if after < len(words) {
		to, b.Until = words[after].From, said+words[after-1].End
	}

	b.Until = min(b.Until, r.Until)
	b.Text = strings.TrimSpace(b.Text[min(from, to):to])

	if first > 0 {
		b.From = said + words[first].Start
	}

	return b
}

/*
Cameras are the ones a list of reels is filmed with, the front one first.
*/
func Cameras(reels []Reel) []string {
	for _, r := range reels {
		if cmp.Or(r.Camera, CameraFront) == CameraSide {
			return []string{CameraFront, CameraSide}
		}
	}

	return []string{CameraFront}
}
