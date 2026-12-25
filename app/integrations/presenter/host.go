/*
|--------------------------------------------------------------------------
| Hosts
|--------------------------------------------------------------------------
|
| A host is in the picture for a whole video, so their footage is one long
| take: they speak to the viewer, turn to their laptop while they show the
| product, and turn back to say goodbye. The narration was spoken before,
| so the take is told by the second who says what and looks where.
|
*/

package presenter

import (
	"context"
	"fmt"
	"strings"

	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
ReelMost is how long one take of a host can be, in seconds.
*/
const ReelMost = clipMost

/*
Hosting is a take of somebody seated at a laptop: their picture, how long
it is, what they say in it and the narration of it as a WAV file.
*/
type Hosting struct {
	Picture []byte
	Seconds float64
	Beats   []film.Beat
	Sound   []byte
}

/*
Host makes the footage of one take.
*/
func (a *Animator) Host(ctx context.Context, with Access, in Hosting) (Clip, error) {
	if !with.Configured() || (with.Service != Meta && with.Service != OpenRouter) {
		return Clip{}, ErrNotConfigured
	}

	if in.Seconds > ReelMost {
		return Clip{}, ErrTooLong
	}

	ctx, cancel := context.WithTimeout(ctx, clipTimeout)
	defer cancel()

	return a.make(ctx, with, in.Seconds, hostPrompt(in.Beats, in.Seconds), in.Picture, in.Sound)
}

/*
hostPrompt describes a take second by second. Between two lines the model
is told where they look, or it has them stare into the camera all along.
*/
func hostPrompt(beats []film.Beat, seconds float64) string {
	var b strings.Builder

	b.WriteString("Candid single-take footage of a product walkthrough. The presenter is the person in @Image1: " +
		"exactly the same face, age, hair, clothes, body, chair, desk, laptop, framing and background. Locked-off " +
		"tripod camera, no cuts, no zoom, no camera move, 35mm lens. Clean matte skin with real texture, natural " +
		"blinking, small head movements. They stay seated in the same place the whole time and the laptop never " +
		"moves.\nThey speak with tight, accurate lip sync to @Audio1. No other voice, no music.\n")

	at, toViewer := 0.0, len(beats) == 0 || beats[0].ToViewer

	for i, beat := range beats {
		fmt.Fprintf(&b, "%.1f-%.1fs: %s\n", at, beat.From, waiting(toViewer, beat.ToViewer, i == 0))

		how := "eyes on the laptop screen, working on it with small real hand movements, they say"
		if beat.ToViewer {
			how = "looking straight into the camera, they say"
		}

		fmt.Fprintf(&b, "%.1f-%.1fs: %s \"%s\"\n", beat.From, beat.Until, how, beat.Text)

		at, toViewer = beat.Until, beat.ToViewer
	}

	if toViewer {
		fmt.Fprintf(&b, "%.1f-%.1fs: mouth closed, warm smile, holding eye contact until the end.\n", at, seconds)
	} else {
		fmt.Fprintf(&b, "%.1f-%.1fs: mouth closed, still working on the laptop.\n", at, seconds)
	}

	b.WriteString("Hands always have five natural fingers. No captions, no on-screen text, no logos.\n" +
		"Copy the audio from @Audio1 as is.")

	return b.String()
}

/*
waiting is what the host does before a line, by where they looked and
where they look next.
*/
func waiting(from, to, first bool) string {
	switch {
	case first && to:
		return "looking into the camera, a small breath in, mouth closed."
	case first:
		return "already turned to the laptop, eyes on its screen, mouth closed."
	case from && !to:
		return "they turn their head and shoulders to the laptop screen, hands on its keyboard, mouth closed."
	case !from && to:
		return "they lift their eyes from the laptop and turn back to face the camera, mouth closed."
	case to:
		return "holding eye contact, mouth closed."
	default:
		return "mouth closed, eyes on the laptop screen, working on it."
	}
}
