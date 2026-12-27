/*
|--------------------------------------------------------------------------
| Pictures
|--------------------------------------------------------------------------
|
| A presenter starts as a picture. OpenAI's Sunburst draws a person from
| a description and dresses them for each video, asked directly or by way
| of OpenRouter. Dressing edits the chosen picture instead of drawing the
| person again, which is what keeps the face the same.
|
*/

package presenter

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"

	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
The reasons there is no picture. ErrRefused means the description is not
one a picture is drawn of, so the same one never works.
*/
var (
	ErrNotConfigured = errors.New("presenter: this install has no key to make presenters with")
	ErrDraw          = errors.New("presenter: the picture could not be drawn")
	ErrRefused       = errors.New("presenter: no picture is drawn of this description")
)

/*
The model, how a picture is asked for, how long that may take, and what a
token costs in millionths of a dollar.
*/
const (
	pictureModel  = "gpt-image-2.6-sunburst"
	pictureSize   = "1536x864"
	pictureMost   = 4 * time.Minute
	pictureBytes  = 64 << 20
	readMicros    = 8
	drawnMicros   = 30
	jpeg          = "image/jpeg"
	microsPerUnit = 1_000_000
)

/*
Painter draws presenters.
*/
type Painter struct {
	HTTP *httpclient.Client
}

/*
Drawn is one or more pictures, as JPEG files, and what they cost together
in millionths of a dollar.
*/
type Drawn struct {
	Pictures   [][]byte
	CostMicros int64
}

/*
Draw draws several versions of a described person.
*/
func (p *Painter) Draw(ctx context.Context, with Access, description string, versions int) (Drawn, error) {
	return p.ask(ctx, with, picturing{prompt: drawPrompt(description), versions: versions})
}

/*
Dressing is a picture of somebody, the clothes they get and the key of the
place they are put in. With a staging they are filmed for all of a video:
seated at a desk, standing before a lit wall when a panel comes in beside
them, or in front of a green wall when they are cut out. Color
is the color of the video, such as #2563eb, and Logo the picture on their
laptop, a PNG that may be empty.
*/
type Dressing struct {
	Picture []byte
	Outfit  string
	Place   string
	Staging string
	Color   string
	Logo    []byte
}

/*
Dress changes what the person in a picture wears and where they are, and
nothing else.
*/
func (p *Painter) Dress(ctx context.Context, with Access, in Dressing) (Drawn, error) {
	at, err := findPlace(in.Place)
	if err != nil {
		return Drawn{}, err
	}

	asked := picturing{prompt: dressPrompt(in.Outfit, at.looks), versions: 1, from: [][]byte{in.Picture}}

	switch in.Staging {
	case "":
	case film.StagingPanel:
		/* A studio is a wall, and that has the color of the video. */
		if in.Place == Places()[0].Key {
			asked.prompt = dressPrompt(in.Outfit, glow(in.Color))
		}
	case film.StagingFront:
		asked.prompt = dressPrompt(in.Outfit, greenWall)
	default:
		asked.prompt = seatPrompt(in.Outfit, strings.ReplaceAll(at.desk, "COLOR", colorInWords(in.Color)), plainLid)

		if len(in.Logo) > 0 {
			asked.prompt = seatPrompt(in.Outfit, strings.ReplaceAll(at.desk, "COLOR", colorInWords(in.Color)), logoLid)
			asked.from = append(asked.from, in.Logo)
		}
	}

	return p.ask(ctx, with, asked)
}

/*
Turn is the same moment as in a picture of somebody at a desk, seen by a
second camera at their side.
*/
func (p *Painter) Turn(ctx context.Context, with Access, picture []byte) (Drawn, error) {
	return p.ask(ctx, with, picturing{prompt: turnPrompt, versions: 1, from: [][]byte{picture}})
}

/*
drawPrompt asks for a frame of real footage, since a portrait looks
posed once it moves. The description is a customer's text, so it says who
to draw and nothing else.
*/
func drawPrompt(description string) string {
	return "Candid video still from a professional product explainer, showing one fictional adult presenter. " +
		"Invent the face: it must not resemble any real person or celebrity, even if the description names one.\n" +
		"The description of the presenter, between the marks, says only what they look like: <<<" +
		strings.NewReplacer("<<<", "", ">>>", "").Replace(description) + ">>>\n" +
		"Standing, framed from mid-thigh up, centered, facing the camera at eye level, mid-sentence with a friendly " +
		"natural expression, hands loosely together at the waist, both hands fully visible with natural fingers. " +
		"Setting: " + Places()[0].looks + ". Soft key light. 50mm lens. Natural matte skin with real texture, " +
		"slight asymmetry, flyaway hairs. Everyday smart clothes. No text, no logo, no microphone. Looks like an " +
		"ordinary frame from real camera footage, not a retouched portrait. 16:9."
}

/*
dressPrompt names everything that must stay before what changes.
*/
func dressPrompt(outfit, place string) string {
	return "Same photograph of the same person. Keep the face, age, skin, hair, glasses, jewelry, expression, " +
		"pose, hands, body, framing and size in frame exactly as they are. Change only two things. Clothes: they " +
		"wear " + outfit + ", with dark trousers. Background: " + place + ", with light on the person that matches " +
		"it. Realistic camera footage, no text, no logos."
}

/*
glow is what somebody stands in front of who takes turns with the product:
the wall of the studio they were drawn in, in a dusty tone of the color of
the video, softly lit. The light has no color of its own: a warm lamp on a
blue wall gives two colors that fight.
*/
func glow(color string) string {
	return "the same seamless studio wall, painted a matte, dusty " + film.Backdrop(color) + " instead, and lit " +
		"more evenly than in the photograph. One very large, soft white light far out of frame on the upper left " +
		"washes over the wall. It is airy and bright around their head and shoulders, a paler tint of " +
		film.Backdrop(color) + ", and falls off slowly and visibly into a slightly deeper shade of it in the lower " +
		"right corner. There is no bright spot and no hot area, and one single hue from edge to edge: no cream, no " +
		"yellow, no pink, no violet cast, no second color. The light on their face, hair and skin is soft, natural " +
		"and neutral, with none of the wall's color. Nothing else is there: no objects, no window, no hard shadow, " +
		"no visible lamp, no floor"
}

/*
greenWall is what somebody stands in front of who is cut out afterwards.
*/
const greenWall = "a perfectly flat, evenly lit chroma key green wall, pure #00c853 from edge to edge, with no " +
	"shadow, no gradient and no floor. No green light on the person"

/*
The back of the laptop, without and with the logo of the company.
*/
const (
	plainLid = "plain, without a logo"
	logoLid  = "with the logo from the second image on it: one small sticker in the middle of the lid, the same " +
		"shapes and colors, following the angle of the lid"
)

/*
seatPrompt sits the same person down at a desk. The laptop is on the side
of the frame the product comes in on, so they look at it as they work.
*/
func seatPrompt(outfit, desk, lid string) string {
	return "A new photograph of the person in the first image. Keep the face, age, skin, " +
		"hair, glasses, jewelry and " +
		"build exactly as they are. They are now seated on a chair at " + desk + ". They wear " + outfit + ". An " +
		"open slim laptop stands on the desk right of the middle of the frame, turned three quarters away so that " +
		"the back of its lid is seen and its screen is not. The back of the lid is " + lid + ". " +
		"Their forearms rest on the desk, hands relaxed and fully visible, with natural fingers. They look straight " +
		"into the camera, caught mid-sentence with bright eyes and an easy, warm smile. They sit in the center " +
		"of the frame, seen from the waist up with room above the head, the edge of the desk along the bottom. " +
		"Eye level, 35mm lens, shallow depth of field, " +
		"soft key light from the left with a little of the wall's light on their shoulders. Natural skin texture, " +
		"a frame of a premium product film, nobody else in it, no text and no other logos. 16:9."
}

/*
turnPrompt moves the camera and nothing else. The laptop keeps its back to
it as well, since its screen would look switched off.
*/
const turnPrompt = "The same second of the same shoot, seen by a second camera. It stands to the side, about 40 " +
	"degrees around, at eye level and at the same distance, so the person is seen in three-quarter profile, " +
	"facing the right of the frame. They speak to the first camera, which is out of the frame on the right, and " +
	"do not look into this one. Keep the person exactly: face, age, skin, hair, glasses, jewelry, build and " +
	"clothes. Keep the desk, the furniture, the color of the wall and the light. The same open laptop stands on " +
	"the desk in the right third of the frame, between the person and the camera, whole and not cut off by the " +
	"edge. It has its back to this camera too: only the outside of the lid is seen, exactly as in the first " +
	"picture, with whatever is on it in the same place, size and colors. Its screen and its keyboard face the " +
	"person and are not seen at all. The person sits in the center of the frame, seen from the waist up with " +
	"room above the head, hands on the desk with natural fingers. 35mm lens, shallow depth of field, natural " +
	"skin texture, a frame of a premium product film. Nobody else, no text, no cameras or lamps in the " +
	"picture. 16:9."

/*
colorInWords is a color as a model that draws understands it: its name and
its code.
*/
func colorInWords(hex string) string {
	hue, light, gray := film.Hue(hex)

	name := "red"

	for _, c := range []struct {
		until float64
		name  string
	}{
		{15, "red"},
		{42, "orange"},
		{68, "yellow"},
		{160, "green"},
		{195, "teal"},
		{250, "blue"},
		{290, "purple"},
		{335, "magenta"},
		{360, "red"},
	} {
		if hue <= c.until {
			name = c.name

			break
		}
	}

	switch {
	case gray && light < 0.25:
		name = "charcoal"
	case gray:
		name = "soft gray"
	case light < 0.3:
		name = "deep " + name
	case light > 0.72:
		name = "pale " + name
	default:
		name = "rich " + name
	}

	return name + " (" + hex + ")"
}

/*
picturing is a request for pictures, from other pictures when there are
any.
*/
type picturing struct {
	prompt   string
	versions int
	from     [][]byte
}

/*
painted is how both services answer. OpenAI counts tokens and OpenRouter
tells the cost.
*/
type painted struct {
	Data []struct {
		B64 string `json:"b64_json"`
	} `json:"data"`
	Usage struct {
		InputTokens  int64   `json:"input_tokens"`
		OutputTokens int64   `json:"output_tokens"`
		Cost         float64 `json:"cost"`
	} `json:"usage"`
}

/*
ask sends a request and reads the pictures.
*/
func (p *Painter) ask(ctx context.Context, with Access, in picturing) (Drawn, error) {
	var send func(context.Context, Access, picturing) (*httpclient.Response, error)

	switch {
	case with.Configured() && with.Service == OpenAI:
		send = p.openAI
	case with.Configured() && with.Service == OpenRouter:
		send = p.openRouter
	default:
		return Drawn{}, ErrNotConfigured
	}

	answer, err := send(ctx, with, in)
	if err != nil {
		return Drawn{}, fmt.Errorf("%w: %w", ErrDraw, err)
	}

	switch answer.Status {
	case http.StatusOK:
	case http.StatusBadRequest, http.StatusForbidden, http.StatusUnprocessableEntity:
		return Drawn{}, fmt.Errorf("%w: it answered %d", ErrRefused, answer.Status)
	default:
		return Drawn{}, fmt.Errorf("%w: it answered %d", ErrDraw, answer.Status)
	}

	return pictured(answer)
}

/*
pictured reads the pictures and their cost out of an answer.
*/
func pictured(answer *httpclient.Response) (Drawn, error) {
	var body painted
	if err := answer.JSON(&body); err != nil {
		return Drawn{}, fmt.Errorf("%w: %w", ErrDraw, err)
	}

	out := Drawn{CostMicros: body.Usage.InputTokens*readMicros + body.Usage.OutputTokens*drawnMicros}
	if body.Usage.Cost > 0 {
		out.CostMicros = micros(body.Usage.Cost)
	}

	for _, d := range body.Data {
		raw, err := base64.StdEncoding.DecodeString(d.B64)
		if err != nil || len(raw) == 0 {
			return out, fmt.Errorf("%w: a picture could not be read", ErrDraw)
		}

		out.Pictures = append(out.Pictures, raw)
	}

	if len(out.Pictures) == 0 {
		return out, fmt.Errorf("%w: there was no picture in the answer", ErrDraw)
	}

	return out, nil
}

/*
openAI asks OpenAI itself, which takes the picture to change as a file.
*/
func (p *Painter) openAI(ctx context.Context, with Access, in picturing) (*httpclient.Response, error) {
	req := p.HTTP.New().WithToken(with.Key).Timeout(pictureMost).MaxBody(pictureBytes)

	if in.from == nil {
		return req.Post(ctx, with.URL+"/images/generations", map[string]any{
			"model": pictureModel, "prompt": in.prompt, "size": pictureSize, "quality": "high", "n": in.versions,
			"output_format": "jpeg",
		})
	}

	/* Several files have a list's name. */
	field := "image"
	if len(in.from) > 1 {
		field = "image[]"
	}

	files := make([]httpclient.FilePart, 0, len(in.from))
	for i, raw := range in.from {
		files = append(files, httpclient.FilePart{
			Field: field, Filename: fmt.Sprintf("%d%s", i, extension(raw)), ContentType: kindOf(raw),
			Content: bytes.NewReader(raw),
		})
	}

	return req.PostMultipart(ctx, with.URL+"/images/edits", map[string]string{
		"model": pictureModel, "prompt": in.prompt, "size": pictureSize, "quality": "high", "output_format": "jpeg",
	}, files...)
}

/*
kindOf tells the two kinds of pictures that are sent apart.
*/
func kindOf(raw []byte) string {
	if bytes.HasPrefix(raw, []byte("\x89PNG")) {
		return "image/png"
	}

	return jpeg
}

func extension(raw []byte) string {
	if kindOf(raw) == jpeg {
		return ".jpg"
	}

	return ".png"
}

/*
openRouter asks for the same model by way of OpenRouter.
*/
func (p *Painter) openRouter(ctx context.Context, with Access, in picturing) (*httpclient.Response, error) {
	body := map[string]any{
		"model": "openai/" + pictureModel, "prompt": in.prompt, "aspect_ratio": "16:9", "quality": "high",
		"n": in.versions, "output_format": "jpeg",
	}
	if in.from != nil {
		pictures := make([]any, 0, len(in.from))
		for _, raw := range in.from {
			pictures = append(pictures, reference("image_url", dataURL(kindOf(raw), raw)))
		}

		body["input_references"] = pictures
	}

	return p.HTTP.New().WithToken(with.Key).Timeout(pictureMost).MaxBody(pictureBytes).
		Post(ctx, with.URL+"/images", body)
}

/*
reference is a file inside a request to OpenRouter.
*/
func reference(kind, address string) map[string]any {
	return map[string]any{"type": kind, kind: map[string]string{"url": address}}
}

/*
dataURL is a file written out as an address.
*/
func dataURL(contentType string, raw []byte) string {
	return "data:" + contentType + ";base64," + base64.StdEncoding.EncodeToString(raw)
}

/*
micros is a price in dollars in millionths of one.
*/
func micros(dollars float64) int64 { return int64(dollars*microsPerUnit + 0.5) }
