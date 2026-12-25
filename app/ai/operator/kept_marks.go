/*
|--------------------------------------------------------------------------
| What The Team Did To A Picture
|--------------------------------------------------------------------------
|
| A teammate blurs a name, numbers the steps and cuts a picture to size.
| When Operator brings the article up to date, the new picture must not
| undo that: a name that was hidden would be public again and nobody
| would notice. So a picture that takes another's place is taken with its
| marks, an edit that drops them is refused, and where they cannot be
| carried over the suggestion says so to the person who reviews it.
|
*/

package operator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/app/support/markup"
)

/*
picturePattern finds the addresses of the pictures in an article.
*/
var picturePattern = regexp.MustCompile(`/help-images/[0-9a-zA-Z-]+\.png`)

/*
takeAfter gives a picture the steps, marks and cut of the one in an
article whose place it takes.
*/
func (e *Engine) takeAfter(ctx context.Context, s *session, h *shot, replaces string) error {
	if strings.TrimSpace(replaces) == "" {
		return nil
	}
	rows, err := e.capturesIn(ctx, s, replaces)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return fmt.Errorf("%w: %q is not a screenshot taken of the product. Copy the picture's address from the "+
			"article, or leave \"replaces\" out", errBadArguments, truncate(replaces, 100))
	}
	old := rows[0]
	recipe, err := products.RecipeOf(old)
	if errors.Is(err, products.ErrNoPicture) {
		return nil
	}
	if err != nil {
		return err
	}
	h.replay = &recipe
	h.row.Recipe, h.row.Marks, h.row.Crop = old.Recipe, old.Marks, old.Crop
	h.row.Width, h.row.Height = old.Width, old.Height
	return nil
}

/*
capturesIn are the screenshots a text shows.
*/
func (e *Engine) capturesIn(ctx context.Context, s *session, text string) ([]models.ArticleCapture, error) {
	paths := picturePattern.FindAllString(text, -1)
	if len(paths) == 0 || e.Services.Products == nil {
		return nil, nil
	}
	return e.Services.Products.Captures.ByPath(ctx, s.m, paths)
}

/*
replays reports whether a picture can be taken by the steps of an
earlier one.
*/
func (h *shot) replays() bool {
	return h.replay != nil && !h.replay.Changes
}

/*
markedAs says what the marks of the picture before are on, for a helper
that has to look for its screen.
*/
func (h *shot) markedAs() string {
	if h.replay == nil {
		return ""
	}
	out := make([]string, 0, len(h.replay.Marks))
	for _, m := range h.replay.Marks {
		out = append(out, m.Kind+" on "+named(m.Target))
	}
	return strings.Join(out, ", ")
}

/*
keepShot keeps a picture that was taken. One that cannot carry what the
team hid is given up on: no other try would do better.
*/
func (e *Engine) keepShot(ctx context.Context, h *shot, taken products.Taken) error {
	row, err := e.Services.Products.Captures.Finish(ctx, h.row, taken)
	if errors.Is(err, products.ErrBlurLost) {
		e.giveUp(ctx, h, refusal(err))
		return nil
	}
	if err == nil {
		h.row = row
	}
	return err
}

/*
uncovered refuses a picture without a blur when the one before had one.
Blurs a teammate placed by hand are put back by themselves.
*/
func (h *shot) uncovered(marks []askedMark) error {
	if h.replay == nil || h.replay.Edited || !blurred(h.row) ||
		slices.ContainsFunc(marks, func(m askedMark) bool { return m.Kind == markup.KindBlur }) {
		return nil
	}
	return fmt.Errorf("%w: the picture this one replaces has private text blurred: %s. Blur it here too",
		errBadArguments, h.markedAs())
}

/*
covered tells the writer that a part of the picture is blurred.
*/
func (h *shot) covered() string {
	if h.replay == nil || !blurred(h.row) {
		return ""
	}
	return "\nThe blur of the picture before is on it. Once you have said what you changed, ask the " +
		"teammate to check that it still covers the right part."
}

/*
blurred reports whether something in a picture is hidden.
*/
func blurred(row models.ArticleCapture) bool {
	var marks []markup.Mark
	_ = json.Unmarshal(row.Marks, &marks)
	return slices.ContainsFunc(marks, func(m markup.Mark) bool { return m.Kind == markup.KindBlur })
}

/*
edited reports whether a teammate changed a picture's marks or cut.
*/
func edited(row models.ArticleCapture) bool {
	recipe, err := products.RecipeOf(row)
	return err == nil && recipe.Edited
}

/*
blurNote is what the reviewer reads when a picture with a blur made way
for one without.
*/
const blurNote = "The old picture had a blurred part and the new one has none. Check it for private " +
	"details before you accept."

/*
keepMarks refuses edits that put a plain picture of a screen in the
place of one the team marked, and returns what the reviewer must know
when a blur is gone with another screen.
*/
func (e *Engine) keepMarks(ctx context.Context, s *session, ops []Operation) (string, error) {
	note := ""
	for _, op := range ops {
		if op.Kind != KindArticleEdit || op.Body == nil {
			continue
		}
		before, err := e.capturesIn(ctx, s, op.Current)
		if err != nil {
			return "", err
		}
		after, err := e.capturesIn(ctx, s, *op.Body)
		if err != nil {
			return "", err
		}
		lost, err := lostBlur(op, before, after)
		if err != nil {
			return "", err
		}
		if lost {
			note = blurNote
		}
	}
	return note, nil
}

/*
lostBlur compares the pictures of an article before and after an edit,
and reports whether more blurred pictures went than came.
*/
func lostBlur(op Operation, before, after []models.ArticleCapture) (bool, error) {
	gone := slices.DeleteFunc(slices.Clone(before), func(r models.ArticleCapture) bool { return shownIn(*op.Body, r) })
	fresh := slices.DeleteFunc(slices.Clone(after), func(r models.ArticleCapture) bool {
		return shownIn(op.Current, r)
	})
	for _, old := range gone {
		if !blurred(old) && !edited(old) {
			continue
		}
		keeps := func(r models.ArticleCapture) bool {
			return (blurred(r) || !blurred(old)) && (edited(r) || !edited(old))
		}
		same := func(r models.ArticleCapture) bool { return screenOf(r) == screenOf(old) }
		if slices.ContainsFunc(fresh, same) && !slices.ContainsFunc(fresh, keeps) {
			return false, fmt.Errorf("%w: your team marked, blurred or cut the picture %s by hand, and the new one "+
				"loses that. Ask take_screenshots for it again with \"replaces\" set to that address, and use the "+
				"picture you get. If it cannot be taken, leave the old picture in and tell the teammate",
				errBadArguments, shownAs(op.Current, old))
		}
	}
	return len(fresh) > 0 && hidden(fresh) < hidden(gone), nil
}

/*
hidden counts the pictures with a blurred part.
*/
func hidden(rows []models.ArticleCapture) int {
	n := 0
	for _, r := range rows {
		if blurred(r) {
			n++
		}
	}
	return n
}

/*
shownAs is the address a text shows a capture under, empty when it does
not.
*/
func shownAs(text string, row models.ArticleCapture) string {
	for _, path := range row.Paths {
		if strings.Contains(text, path) {
			return path
		}
	}
	return ""
}

/*
shownIn reports whether a text shows a capture.
*/
func shownIn(text string, row models.ArticleCapture) bool {
	return shownAs(text, row) != ""
}

/*
screenOf is the page of the product a picture is of.
*/
func screenOf(row models.ArticleCapture) string {
	u, err := url.Parse(row.PageAddress)
	if err != nil {
		return row.PageAddress
	}
	return u.Host + strings.TrimSuffix(u.Path, "/")
}
