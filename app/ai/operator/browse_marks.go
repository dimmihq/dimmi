package operator

import (
	"fmt"
	"slices"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/support/markup"
)

/*
mostMarked is the largest part of a picture a mark may be about.
*/
const mostMarked = 0.3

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
and is not most of it, since an arrow at half a picture points at
nothing.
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
		marks = append(marks, recipe.Marks[i])
	}
	recipe.Marks = marks
	closeGaps(in.Marks, out, marks)
	if err := markup.Check(out, markup.Crop{}); err != nil {
		return nil, fmt.Errorf("%w: %w", errBadArguments, err)
	}
	return out, nil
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
