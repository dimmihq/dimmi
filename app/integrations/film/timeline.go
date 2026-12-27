/*
|--------------------------------------------------------------------------
| The Timeline
|--------------------------------------------------------------------------
|
| The narration leads. A step is timed so that it happens as the
| sentence about it ends: the screen before it is held as long as that
| takes, waiting and loading are cut out, and the film plays at its own
| speed whenever something moves.
|
*/

package film

import "time"

/*
Word is one word of a spoken line: which part of the narration it is, in
bytes, and when it is said, in seconds from the line's start.
*/
type Word struct {
	From  int     `json:"from"`
	To    int     `json:"to"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

/*
Line is one scene's narration as it was spoken.
*/
type Line struct {
	Seconds float64 `json:"seconds"`
	Words   []Word  `json:"words"`
}

/*
The silence before the first line and between two, after the last one, how
long a page is seen before it scrolls at the start of a video,
and the time a highlight is shown before a step may cover it.
*/
const (
	firstPause  = 0.6
	pause       = 0.3
	lastPause   = 1.6
	opens       = 0.8
	pointsFirst = 0.9
	early       = 0.15
	/* A page that takes longer than this to answer is cut to its answer. */
	slowAnswer = 1.2
	answerLead = 0.25
	answerTail = 0.45
)

/*
piece is a stretch of the video: the film from a moment on, or one
moment of it held.
*/
type piece struct {
	from, until float64
	still       bool
	a, b        float64
}

/*
spotlight is an element pointed at for a while.
*/
type spotlight struct {
	from, until float64
	box         Box
}

/*
Caption is what is written for a while.
*/
type Caption struct {
	From  float64 `json:"from"`
	Until float64 `json:"until"`
	Text  string  `json:"text"`
	/* Whether it is written over a clip, which leaves no room under it. */
	Over bool `json:"-"`

	/* Where the host is meanwhile. */
	host string
}

/*
Timeline is a video before it is drawn. Said is when each line starts,
Length how long the video is, in seconds.
*/
type Timeline struct {
	Said     []float64
	Length   float64
	Captions []Caption

	shows  []showing
	pieces []piece
	lights []spotlight
	clicks []float64
	holds  [][2]float64
	shots  []shotAt
	frames []float64
	trace  []trail
	/* The host's footage, none without a host. */
	reels []Cue
}

/*
trail is where the pointer was at a moment of the recording.
*/
type trail struct {
	at, x, y float64
}

/*
shotAt is where the camera goes at a moment.
*/
type shotAt struct {
	at   float64
	view view
}

/*
cutter builds a timeline scene by scene.
*/
type cutter struct {
	take  Take
	style Style
	out   Timeline
	now   float64
	last  view
	/* How many slides there were, and whether something else than the product was on last. */
	slides int
	away   bool
}

/*
Cut lays out a plan that was checked, with its spoken lines, for a style.
*/
func Cut(style Style, t Take, p Plan, lines []Line) Timeline {
	c := &cutter{take: t, style: style, last: whole()}
	for _, f := range t.Frames {
		c.out.frames = append(c.out.frames, c.seconds(f))
	}

	for _, p := range t.Trace {
		c.out.trace = append(c.out.trace, trail{at: c.seconds(p.At), x: p.X, y: p.Y})
	}

	for i, s := range p.Scenes {
		lead, tail := pause, early*3
		if i == 0 {
			lead = firstPause
		}

		if i == len(p.Scenes)-1 {
			tail = lastPause
		}

		switch s.Kind {
		case SceneSlide:
			c.slide(s, lines[i], lead, tail)
		case SceneHost:
			c.host(s, lines[i], lead, tail)
		case SceneClip:
			c.clip(s, i, lines[i], tail-early*3)
		default:
			c.scene(s, lines[i], lead, tail)
		}
	}

	c.out.Length = c.now
	c.out.Captions = joinedUp(c.out.Captions)

	return c.out
}

/*
caption adds captions of a scene the host has a place in, and says whether
they are written over the host.
*/
func (c *cutter) caption(list []Caption, host string, over bool) {
	for i := range list {
		list[i].host, list[i].Over = host, over
	}

	c.out.Captions = append(c.out.Captions, list...)
}

/*
seconds is a moment of the recording, counted from its first picture.
*/
func (c *cutter) seconds(at time.Time) float64 {
	return at.Sub(c.take.Frames[0]).Seconds()
}

/*
add puts a piece at the end.
*/
func (c *cutter) add(still bool, lasts, a, b float64) {
	if lasts < 0.001 {
		return
	}

	c.out.pieces = append(c.out.pieces, piece{from: c.now, until: c.now + lasts, still: still, a: a, b: b})
	c.now += lasts
}

/*
scene adds a scene of the product, with the silence before its line and
after it.
*/
func (c *cutter) scene(s Scene, l Line, lead, tail float64) {
	started, on := c.now, c.take.under(s)

	if s.Kind == SceneAct {
		c.raise(c.take.Acts[s.Index-1], c.take.Screens[s.screen()])
	}

	said := c.now + lead
	c.out.Said = append(c.out.Said, said)
	lights := pointed(s, l, said, on)
	c.out.shows = append(c.out.shows, showing{from: started, kind: s.Kind, slide: -1, clip: -1, host: s.Host})
	/* The camera moves while nobody sees the product, unless it has not been seen yet. */
	c.shoot(s, started-c.unseen(), lights)
	c.away = false

	if s.Kind == SceneAct {
		c.act(s, on, said+l.Seconds, lights)
	} else {
		c.add(true, lead+l.Seconds+tail, c.seconds(on.At), 0)

		if n := len(lights); n > 0 {
			lights[n-1].until = said + l.Seconds + min(tail/2, 0.6)
		}
	}

	c.out.lights = append(c.out.lights, lights...)
	c.caption(captions(s.Narration, l, said), s.Host, false)
}

/*
raise plays how the page was scrolled before an action, when it was. A
video that begins with it shows the page as it was for a moment.
*/
func (c *cutter) raise(a Act, before Screen) {
	if a.Raised == nil {
		return
	}

	if c.now == 0 {
		c.add(true, opens, c.seconds(before.At), 0)
	}

	from, until := c.seconds(a.Raising), c.seconds(a.Raised.At)
	c.add(false, until-from, from, until)
}

/*
unseen is how much earlier the camera may go to where it must be.
*/
func (c *cutter) unseen() float64 {
	if c.away && len(c.out.shots) > 0 {
		return travels
	}

	return 0
}

/*
pointed are the highlights of a scene, each lasting until the next.
*/
func pointed(s Scene, l Line, said float64, on Screen) []spotlight {
	var out []spotlight

	after := 0

	for _, h := range s.Highlights {
		var start float64

		start, after = l.spokenAt(s.Narration, h.Phrase, after)

		/* What was on the screen can be gone once the page is scrolled. */
		box, there := on.place(h.Element)
		if !there {
			continue
		}

		from := said + max(start-early, 0)

		if n := len(out); n > 0 {
			out[n-1].until = from
		}

		out = append(out, spotlight{from: from, box: box})
	}

	return out
}

/*
act plays one step so that it is done as its sentence ends, but never
before the last highlight was seen.
*/
func (c *cutter) act(s Scene, on Screen, spoken float64, lights []spotlight) {
	a := c.take.Acts[s.Index-1]
	from, press, done, answered := c.seconds(a.From), c.seconds(a.Effect), c.seconds(a.Done), c.seconds(a.Settled)

	hold := spoken - c.now - (done - from)
	if n := len(lights); n > 0 {
		hold = max(hold, lights[n-1].from+pointsFirst-c.now-(press-from))
	}

	c.add(true, hold, c.seconds(on.At), 0)

	shift := c.now - from
	pressed := press + shift

	if answered-done > slowAnswer {
		c.add(false, done+answerTail-from, from, done+answerTail)
		c.add(false, answerLead+answerTail, answered-answerLead, answered+answerTail)
	} else {
		c.add(false, answered+answerTail-from, from, answered+answerTail)
	}

	if a.Do == DoClick || a.Do == DoType {
		c.out.clicks = append(c.out.clicks, pressed)
	}

	if a.Do == DoDrag {
		c.out.holds = append(c.out.holds, [2]float64{pressed, done + shift})
	}

	if n := len(lights); n > 0 {
		lights[n-1].until = pressed + 0.1
	}

	c.add(true, spoken+pause-c.now, answered+answerTail, 0)
}

/*
at finds the piece a moment of the video is in, and the moment of the
recording it shows.
*/
func (t Timeline) at(now float64) (int, float64) {
	i := 0
	for i < len(t.pieces)-1 && now >= t.pieces[i].until {
		i++
	}

	p := t.pieces[i]
	if p.still {
		return i, p.a
	}

	return i, min(p.a+now-p.from, p.b)
}

/*
ends is the moment of the recording a piece stops at.
*/
func (p piece) ends() float64 {
	if p.still {
		return p.a
	}

	return p.b
}
