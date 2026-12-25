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
place they are put in. Seated has them sit at a desk with a laptop.
*/
type Dressing struct {
	Picture []byte
	Outfit  string
	Place   string
	Seated  bool
}

/*
Dress changes what the person in a picture wears and where they stand,
and nothing else.
*/
func (p *Painter) Dress(ctx context.Context, with Access, in Dressing) (Drawn, error) {
	at, err := findPlace(in.Place)
	if err != nil {
		return Drawn{}, err
	}

	prompt := dressPrompt(in.Outfit, at.looks)
	if in.Seated {
		prompt = seatPrompt(in.Outfit, at.desk)
	}

	return p.ask(ctx, with, picturing{prompt: prompt, versions: 1, from: in.Picture})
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
seatPrompt sits the same person down at a desk. The laptop is on the side
of the frame the product comes in on, so they look at it as they work.
*/
func seatPrompt(outfit, desk string) string {
	return "A new photograph of the same person. Keep the face, age, skin, hair, glasses, jewelry and build exactly " +
		"as they are. They are now seated on a chair at " + desk + ". They wear " + outfit + ". An open slim laptop " +
		"without a logo stands on the desk in front of them, turned three quarters away so that its back and one " +
		"side are seen, right of the middle of the frame. Both hands rest on its keyboard, with natural fingers. " +
		"They look straight into the camera with a relaxed, friendly half smile, mouth closed. They sit in the " +
		"center of the frame, seen from the waist up with room above the head, the edge of the desk along the " +
		"bottom. Eye level, 35mm lens, shallow depth of field, soft daylight from the left. Natural skin texture, " +
		"realistic camera footage, nobody else in focus, no text, no logos. 16:9."
}

/*
picturing is a request for pictures, from another picture when there is
one.
*/
type picturing struct {
	prompt   string
	versions int
	from     []byte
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

	return req.PostMultipart(ctx, with.URL+"/images/edits", map[string]string{
		"model": pictureModel, "prompt": in.prompt, "size": pictureSize, "quality": "high", "output_format": "jpeg",
	}, httpclient.FilePart{
		Field: "image", Filename: "presenter.jpg", ContentType: jpeg, Content: bytes.NewReader(in.from),
	})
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
		body["input_references"] = []any{reference("image_url", dataURL(jpeg, in.from))}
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
