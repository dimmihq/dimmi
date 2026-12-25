package operator

import (
	"fmt"
	"slices"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/support/markup"
)

/*
mostMarked is the largest part of a picture a mark may be about, and
wide the part of its width from which something gets a frame: an arrow at
the edge of a wide field seems to point past it.
*/
const (
	mostMarked = 0.6
	wide       = 0.3
)

/*
capturing is one picture as the helper asks for it.
*/
type capturing struct {
	Screenshot int         `json:"screenshot"`
	Around     []int       `json:"around"`
	Shows      string      `json:"what_it_shows"`
	Marks      []askedMark `json:"marks"`
	Unmarked   string      `json:"nothing_to_mark"`
}

/*
askedMark is one mark as the helper asks for it.
*/
type askedMark struct {
	Kind    string `json:"kind"`
	Element int    `json:"element"`
	Number  int    `json:"number"`
}

/*
suit frames one of many choices an arrow was asked for: beside a list,
an arrow seems to point at the next one. A number without one gets its
place in the list.
*/
func (m *askedMark) suit(is browser.Facts, place int) {
	if m.Kind == markup.KindNumber && m.Number == 0 {
		m.Number = place
	}
	if m.Kind == markup.KindArrow && is.Listed {
		m.Kind = markup.KindBox
	}
}

/*
tidied numbers several arrows in one picture: numbers say which is which
and an article can explain each.
*/
func tidied(marks []askedMark) []askedMark {
	arrows := 0
	for _, m := range marks {
		if m.Kind == markup.KindArrow {
			arrows++
		}
	}
	out := slices.Clone(marks)
	if arrows < 2 {
		return out
	}
	for i := range out {
		if out[i].Kind == markup.KindArrow {
			out[i].Kind, out[i].Number = markup.KindNumber, 0
		}
	}
	return out
}

/*
points reports whether a mark shows the reader something, as all but a
blur do.
*/
func points(marks []askedMark) bool {
	return slices.ContainsFunc(marks, func(m askedMark) bool { return m.Kind != markup.KindBlur })
}

/*
drawable are the marks a picture can carry: their element shows in it
and is not most of it, since a frame around a whole picture says nothing.
*/
func drawable(marks []askedMark, picture browser.Picture) []askedMark {
	return slices.DeleteFunc(slices.Clone(marks), func(m askedMark) bool {
		box, shows := picture.Boxes[m.Element]
		return !shows || m.Kind != markup.KindBlur &&
			box.Width*box.Height > picture.Width*picture.Height*mostMarked
	})
}

/*
marksOn puts the marks a picture can carry where their elements are, and
keeps only those in its recipe. A picture none of whose marks can be
drawn is refused: it does not show what it is about.
*/
func marksOn(in capturing, picture browser.Picture, recipe *products.Recipe) ([]markup.Mark, error) {
	in.Marks = framed(in.Marks, picture)
	kept := drawable(in.Marks, picture)
	if len(kept) == 0 && len(in.Marks) > 0 {
		return nil, fmt.Errorf("%w: nothing you want marked shows in that picture, or it is most of the picture; "+
			"show a part of the page that has it, or take the picture without marks", errBadArguments)
	}
	var out []markup.Mark
	var marks []products.RecipeMark
	for i, m := range in.Marks {
		if !slices.Contains(kept, m) {
			continue
		}
		box := picture.Boxes[m.Element]
		out = append(out, markup.Mark{
			Kind: m.Kind, X: box.X, Y: box.Y, Width: box.Width, Height: box.Height, Number: m.Number,
		})
		recipe.Marks[i].Kind = m.Kind
		marks = append(marks, recipe.Marks[i])
	}
	recipe.Marks = marks
	closeGaps(in.Marks, out, marks)
	if err := markup.Check(out, markup.Crop{}); err != nil {
		return nil, fmt.Errorf("%w: %w", errBadArguments, err)
	}
	return joined(out), nil
}

/*
framed turns arrows at wide things into frames.
*/
func framed(marks []askedMark, picture browser.Picture) []askedMark {
	out := slices.Clone(marks)
	for i, m := range out {
		if m.Kind == markup.KindArrow && picture.Boxes[m.Element].Width > picture.Width*wide {
			out[i].Kind = markup.KindBox
		}
	}
	return out
}

/*
frameRoom is how far apart two frames may be and still read as one.
*/
const frameRoom = 6.0

/*
joined puts one frame around frames that touch, such as one on every
choice of a list, which would lie on top of each other.
*/
func joined(marks []markup.Mark) []markup.Mark {
	touch := func(a, b markup.Mark) bool {
		return a.Kind == markup.KindBox && b.Kind == markup.KindBox &&
			a.X <= b.X+b.Width+frameRoom && b.X <= a.X+a.Width+frameRoom &&
			a.Y <= b.Y+b.Height+frameRoom && b.Y <= a.Y+a.Height+frameRoom
	}
	var out []markup.Mark
	for _, m := range marks {
		for {
			i := slices.IndexFunc(out, func(o markup.Mark) bool { return touch(o, m) })
			if i < 0 {
				break
			}
			o := out[i]
			x, y := min(o.X, m.X), min(o.Y, m.Y)
			m.Width, m.Height = max(o.X+o.Width, m.X+m.Width)-x, max(o.Y+o.Height, m.Y+m.Height)-y
			m.X, m.Y = x, y
			out = slices.Delete(out, i, i+1)
		}
		out = append(out, m)
	}
	return out
}

/*
closeGaps counts on from the lowest number asked for without a hole, so
a number whose element does not show never leaves 1 and 3 without a 2.
*/
func closeGaps(asked []askedMark, drawn []markup.Mark, recipe []products.RecipeMark) {
	lowest := 0
	for _, m := range asked {
		if m.Kind == markup.KindNumber && (lowest == 0 || m.Number < lowest) {
			lowest = m.Number
		}
	}
	var numbers []int
	for _, m := range drawn {
		if m.Kind == markup.KindNumber {
			numbers = append(numbers, m.Number)
		}
	}
	slices.Sort(numbers)
	numbers = slices.Compact(numbers)
	for i := range drawn {
		if drawn[i].Kind == markup.KindNumber {
			drawn[i].Number = lowest + slices.Index(numbers, drawn[i].Number)
			recipe[i].Number = drawn[i].Number
		}
	}
}
