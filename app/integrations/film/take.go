/*
|--------------------------------------------------------------------------
| Takes
|--------------------------------------------------------------------------
|
| A take is one recording: the film itself, which stays on the recorder's
| disk, and everything the editor has to know about it. The editor never
| looks for anything in the pixels. It is told when each step was taken,
| where on the screen it was, and what every screen in between held.
|
*/

package film

import (
	"time"

	"github.com/dimmihq/dimmi/framework/screen"

	"github.com/dimmihq/dimmi/app/integrations/browser"
)

/*
The window in CSS pixels, how much of its height is filmed, how many
screen pixels make a CSS pixel, and how many pictures a second are taken.
Chrome writes a link's address in the window's bottom corner, and the
camera stops above it.
*/
const (
	WindowWidth  = 1280
	WindowHeight = 760
	FilmedHeight = 720
	Scale        = 2
	Rate         = 60
)

/*
What a step does.
*/
const (
	DoOpen   = "open"
	DoClick  = "click"
	DoType   = "type"
	DoPress  = "press"
	DoPoint  = "point"
	DoDrag   = "drag"
	DoScroll = "scroll"
	DoChoose = "choose"
)

/*
Step is one step to film: what it does, on which element, and with what.
*/
type Step struct {
	Do      string          `json:"do"`
	Address string          `json:"address,omitempty"`
	Key     string          `json:"key,omitempty"`
	Text    string          `json:"text,omitempty"`
	Target  *browser.Target `json:"target,omitempty"`
	Onto    *browser.Target `json:"onto,omitempty"`
}

/*
Box is an area in CSS pixels.
*/
type Box = browser.Box

/*
Shoot is what to film: where the film starts, the steps in their order,
the hosts the browser may reach, what it may do there, and what keeps it
signed in. Undo are the steps that put the product back once the camera
is off.
*/
type Shoot struct {
	Start    string          `json:"start"`
	Steps    []Step          `json:"steps"`
	Undo     []Step          `json:"undo,omitempty"`
	Hosts    []string        `json:"hosts"`
	Changes  bool            `json:"changes"`
	SignedIn browser.Storage `json:"signed_in"`
	Locale   string          `json:"locale,omitempty"`
	TimeZone string          `json:"time_zone,omitempty"`
}

/*
Screen is what was on the screen between two steps.
*/
type Screen struct {
	At time.Time `json:"at"`
	browser.Screen
}

/*
Act is one step as it was filmed: when the pointer set off, when the
step took effect, when it was done and when the page had answered, and
the places it touched.
*/
type Act struct {
	Step
	From    time.Time `json:"from"`
	Effect  time.Time `json:"effect"`
	Done    time.Time `json:"done"`
	Settled time.Time `json:"settled"`
	Box     *Box      `json:"box,omitempty"`
	OntoBox *Box      `json:"onto_box,omitempty"`
}

/*
Take is a finished recording. Screens holds one more than Acts: the
first is the screen before the first step.
*/
type Take struct {
	Screens []Screen       `json:"screens"`
	Acts    []Act          `json:"acts"`
	Trace   []screen.Trace `json:"trace"`
	Frames  []time.Time    `json:"frames"`
	Ended   time.Time      `json:"ended"`
	/* Why the product could not be put back as it was, empty when it was. */
	Unrestored string `json:"unrestored,omitempty"`
}
