/*
|--------------------------------------------------------------------------
| Hosts
|--------------------------------------------------------------------------
|
| A host is directed like an actor. The narration was spoken before, so a
| take is told by the second who says what, and with it what the face and
| the hands do: a model that is only told to talk to the camera talks like
| a newsreader. What the writer of the script asks for comes first, and a
| repertoire fills in the rest, never the same thing twice in a row.
|
*/

package presenter

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
ReelMost is how long one take of a host can be, in seconds.
*/
const ReelMost = clipMost

/*
Hosting is a take of a host: their picture, the staging it is for, what
is said in it and the narration of it as a WAV file. Number is which take
of the video it is, so that no two are played alike.
*/
type Hosting struct {
	Picture []byte
	Staging string
	Number  int
	Reel    film.Reel
	Sound   []byte
}

/*
Host makes the footage of one take.
*/
func (a *Animator) Host(ctx context.Context, with Access, in Hosting) (Clip, error) {
	if !with.Configured() || (with.Service != Meta && with.Service != OpenRouter) {
		return Clip{}, ErrNotConfigured
	}

	if in.Reel.Seconds() > ReelMost {
		return Clip{}, ErrTooLong
	}

	ctx, cancel := context.WithTimeout(ctx, clipTimeout)
	defer cancel()

	return a.make(ctx, with, ordered{
		plays: in.Reel.Seconds(), buys: in.Reel.Bought(), prompt: hostPrompt(in), picture: in.Picture, sound: in.Sound,
	})
}

/*
toViewer is what a host does while they speak to the viewer, one a line in
turns.
*/
func toViewer() []string {
	return []string{
		"one hand opens to the side on the word that matters, the other rests, a small nod as they land it",
		"both hands shape the idea in front of the chest, then open towards the viewer, eyes bright",
		"head tilts a little, a half smile as if sharing something with a friend, one palm turned up",
		"they lean in for the point, eyebrows up, fingertips together, then ease back and smile",
		"they count it off on two fingers, unhurried, amused by how simple it is",
		"one hand touches the chest for a moment, then turns outwards, a light shrug of one shoulder",
	}
}

/*
atWork is what they do while the product is shown.
*/
func atWork() []string {
	return []string{
		"they glance down at the laptop as they start, one hand on its trackpad, then look back up at the viewer and " +
			"explain it with the other hand",
		"they type a few keys and follow what happens on the screen with a small pleased smile, then " +
			"lift their eyes to " +
			"the viewer for the last words",
		"they look at the viewer, point at the laptop with an open hand, and nod as it does what they say",
	}
}

/*
besideWork is the same seen from the side. There they leave the laptop
alone, or it turns by itself and shows its screen.
*/
func besideWork() []string {
	return []string{
		"they speak to the viewer and present it with an open hand, nodding as it does what they say",
		"they glance down for a moment, pleased, then turn back to the viewer and explain it with both hands",
		"they lean towards the viewer as if letting them in on it, one palm turned up, and smile as it works",
	}
}

/*
presenting is the same for somebody who stands by the product, without a
laptop.
*/
func presenting() []string {
	return []string{
		"they look at the viewer and gesture with an open hand towards the space beside them, as if showing it",
		"they glance beside them at what is happening there, smile, and turn back to the viewer to explain it",
		"both hands move freely with the words, weight shifting from one foot to the other",
	}
}

/*
performance is how anybody on camera acts.
*/
const performance = "Performance: the whole face takes part. Eyebrows lift on the words that " +
	"matter, eyes narrow with a smile, " +
	"the smile comes and goes with what is said. The head moves with the rhythm of the speech, the shoulders " +
	"are loose, they breathe, blink and shift like a real person. Hands rise to speak and come back " +
	"to rest, big enough to be seen, never the same gesture twice. Hair and clothes move with them. Real skin " +
	"texture.\n"

/*
hostPrompt describes a take second by second. Its last line is one the
model was taught: it keeps the recording as the sound of the clip.
*/
func hostPrompt(in Hosting) string {
	var b strings.Builder

	side := in.Reel.Camera == film.CameraSide

	b.WriteString("A take from a premium product film, with a presenter who is great on camera: " +
		"warm, quick, a little " +
		"playful, talking to one person they like. Nothing about it is stiff or read out.\n" +
		"The presenter is the person in @Image1: exactly the same face, age, hair, clothes and body, the same set, " +
		"framing and light. " + camera(in.Staging, side) + "\n" +
		performance +
		"They speak with tight, accurate lip sync to @Audio1. No other voice, no music.\n")

	at := 0.0

	for i, beat := range in.Reel.Beats {
		if beat.From-at > 0.15 {
			fmt.Fprintf(&b, "%.1f-%.1fs: %s\n", at, beat.From, before(in, i))
		}

		fmt.Fprintf(&b, "%.1f-%.1fs: %s They say \"%s\"\n", beat.From, beat.Until, playing(in, i), beat.Text)

		at = beat.Until
	}

	if rest := in.Reel.Seconds() - at; rest > 0.15 {
		fmt.Fprintf(&b, "%.1f-%.1fs: %s\n", at, in.Reel.Seconds(), after(in))
	}

	b.WriteString("Hands always have five natural fingers. No captions, no on-screen text, " +
		"no new objects, no logos " +
		"other than the ones in the picture.\nCopy the audio from @Audio1 as is.")

	return b.String()
}

/*
camera is where a take is filmed from. It stands still, since the picture
is cut and moved afterwards.
*/
func camera(staging string, side bool) string {
	still := "One take without a cut, the camera locked off, no zoom, 35mm lens. "

	switch {
	case staging == film.StagingFront:
		return still + "They stand in the center in front of a perfectly even green wall, which " +
			"stays pure flat green " +
			"from edge to edge, and never leave the middle of the frame. Hands stay inside the frame."
	case staging == film.StagingPanel:
		return still + "They look into the lens as into the eyes of a friend. They stand in the center " +
			"and never leave the middle third of the frame. Hands stay inside the frame. What is behind them and the " +
			"soft light on it stay exactly as they are."
	case side:
		return still + "This is the second camera, at their side. They speak to the first one, out of frame on the " +
			"right, which is where the viewer is, and never look into this lens. They stay seated in the center " +
			"behind the desk. The laptop on it has its back to this lens. It is fixed to the desk like a prop: from " +
			"the first to the last frame it does not turn, slide, open or close, and only the outside of its lid " +
			"is seen, never its screen. Nobody touches it."
	default:
		return still + "They look into the lens as into the eyes of a friend. They stay seated in the center and the " +
			"laptop never moves: only the back of its lid is seen, and never its screen."
	}
}

/*
playing is what they do with a line: how the script wants it, and
something for the hands.
*/
func playing(in Hosting, i int) string {
	beat, n := in.Reel.Beats[i], in.Number+i
	last := in.Reel.Last && i == len(in.Reel.Beats)-1

	list := toViewer()

	switch {
	case !beat.ToViewer && in.Staging == film.StagingFront:
		list = presenting()
	case !beat.ToViewer && in.Reel.Camera == film.CameraSide:
		list = besideWork()
	case !beat.ToViewer:
		list = atWork()
	}

	does := list[n%len(list)]

	switch {
	case in.Reel.First && i == 0 && beat.ToViewer:
		does = "they lean in as if they had waited to tell this, eyebrows up, and open both hands to the viewer on " +
			"the first words"
	case last && beat.ToViewer:
		does = "they relax and open both hands to the viewer, and the smile grows on the last words, with a small nod"
	}

	/* The rest of a line that another shot began comes to its point, so it is not played like the beginning. */
	if in.Reel.Cut && i == 0 && beat.ToViewer && !last {
		return "Tone and expression: they brighten as they come to the point, a real smile, eyes alive, pleased to " +
			"share it. The body: " + does + "."
	}

	wanted := about(beat.Direction, beat.Text)
	if in.Reel.Camera == film.CameraSide {
		wanted = atSide(wanted)
	}

	if wanted = direction(wanted); wanted != "" {
		return "Tone and expression: " + wanted + ". The body: " + does + "."
	}

	return strings.ToUpper(does[:1]) + does[1:] + "."
}

/*
directionMost is how much of a direction counts, in letters.
*/
const directionMost = 200

/*
direction is what the script says about a line, made harmless: it is a
part of a sentence and quotes nothing.
*/
func direction(text string) string {
	text = strings.Join(strings.Fields(strings.NewReplacer("\"", "", "@", "", "<", "", ">", "").Replace(text)), " ")
	if r := []rune(text); len(r) > directionMost {
		text = string(r[:directionMost])
	}

	return strings.TrimRight(text, ". ")
}

/*
quoted finds the words a direction gives a gesture to.
*/
var quoted = regexp.MustCompile(`["“”‘]([^"“”‘’]+)["“”’]|(?:^|\s)'([^']+)'`)

/*
about is what a direction says about a part of its line: a sentence that
hangs on words of another part is left out.
*/
func about(direction, text string) string {
	bare := func(s string) string {
		return strings.ToLower(strings.TrimRight(strings.ReplaceAll(strings.TrimSpace(s), "’", "'"), ".,!?;:"))
	}

	var out []string

	for _, sentence := range strings.SplitAfter(direction, ". ") {
		there := true
		for _, words := range quoted.FindAllStringSubmatch(sentence, -1) {
			there = there && strings.Contains(bare(text), bare(words[1]+words[2]))
		}

		if there {
			out = append(out, strings.TrimSpace(sentence))
		}
	}

	return strings.Join(out, " ")
}

/*
machine finds a direction that needs the laptop.
*/
var machine = regexp.MustCompile(`(?i)\b(laptop|computer|screen|monitor|trackpad|keyboard|keys|typ(e|es|ing))\b`)

/*
atSide leaves out of a direction what would move the laptop in front of the
second camera.
*/
func atSide(direction string) string {
	var out []string

	for _, sentence := range strings.SplitAfter(direction, ". ") {
		if !machine.MatchString(sentence) {
			out = append(out, strings.TrimSpace(sentence))
		}
	}

	return strings.Join(out, " ")
}

/*
before is what a host does until a line starts, by where they looked and
where they look next.
*/
func before(in Hosting, i int) string {
	next := in.Reel.Beats[i].ToViewer
	was := next

	if i > 0 {
		was = in.Reel.Beats[i-1].ToViewer
	}

	desk := in.Staging != film.StagingFront && in.Staging != film.StagingPanel

	switch {
	case i == 0 && next:
		return "a small breath in, eyes already smiling, mouth closed."
	case i == 0 && desk && in.Reel.Camera != film.CameraSide:
		return "a look at the laptop, a hand on its trackpad, mouth closed."
	case desk && !next && in.Reel.Camera == film.CameraSide:
		return "they glance down for a moment, still smiling, mouth closed."
	case was && !next && desk:
		return "they turn to the laptop and wake it with one hand, still smiling, mouth closed."
	case !was && next && desk && in.Reel.Camera != film.CameraSide:
		return "they leave the laptop and turn back to the viewer, mouth closed."
	default:
		return "a short breath and a nod to what was just said, mouth closed."
	}
}

/*
after is what they do when all is said.
*/
func after(in Hosting) string {
	beats := in.Reel.Beats

	switch {
	case in.Reel.Last:
		return "mouth closed, a warm, satisfied smile that reaches the eyes, holding the look until the end."
	case len(beats) > 0 && !beats[len(beats)-1].ToViewer:
		return "mouth closed, watching what happens with a small smile."
	default:
		return "mouth closed, nodding, at ease, about to go on."
	}
}
