/*
|--------------------------------------------------------------------------
| Choosing From a List
|--------------------------------------------------------------------------
|
| The list of a select is drawn by the browser itself, outside the page:
| nothing in it can be clicked through the page. It is opened with a click
| and walked with the arrow keys, so somebody watching sees the list, the
| way down it, and what is chosen.
|
*/

package browser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

/*
ErrNoChoice means a list does not have what should be chosen, or did not
take it.
*/
var ErrNoChoice = errors.New("browser: the list does not have this choice")

/*
How long an open list is looked at, and the time between two lines of it.
*/
const (
	listOpen  = 600 * time.Millisecond
	lineEvery = 220 * time.Millisecond
)

/*
wayTo says how many lines a choice is below the chosen one, negative when
it is above. Lines that cannot be chosen are passed over by the keys too.
*/
const wayTo = `function (label) {
  const tidy = (t) => t.replace(/\s+/g, " ").trim().toLowerCase();
  if (!this.matches?.("select")) return { missing: true };
  const open = Array.from(this.options).filter((o) => !o.disabled && !o.hidden && !o.closest("optgroup[disabled]"));
  const at = open.findIndex((o) => tidy(o.label) === tidy(label));
  return { missing: at < 0, lines: at - Math.max(open.indexOf(this.selectedOptions[0]), 0) };
}`

/*
Choose picks a line of a select by what it says.
*/
func (s *Session) Choose(ctx context.Context, ref int, label string) error {
	lines, err := s.linesTo(ctx, ref, label)
	if err != nil {
		return err
	}

	at, err := s.spotOf(ctx, ref)
	if err != nil {
		return err
	}

	if err := s.clickAt(ctx, at); err != nil {
		return err
	}

	if err := s.pause(ctx, listOpen); err != nil {
		return err
	}

	key := "ArrowDown"
	if lines < 0 {
		key, lines = "ArrowUp", -lines
	}

	for range lines {
		if err := s.strike(ctx, key); err != nil {
			return err
		}

		if err := s.pause(ctx, lineEvery); err != nil {
			return err
		}
	}

	if err := s.pause(ctx, listOpen); err != nil {
		return err
	}

	if err := s.strike(ctx, "Enter"); err != nil {
		return err
	}

	s.acted(true)

	if err := s.settle(ctx); err != nil {
		return err
	}

	return s.chosen(ctx, ref, label)
}

/*
chosen checks that the list took the choice.
*/
func (s *Session) chosen(ctx context.Context, ref int, label string) error {
	lines, err := s.linesTo(ctx, ref, label)
	if errors.Is(err, ErrNoElement) {
		/* The page moved on once it was chosen. */
		return nil
	}

	if err == nil && lines != 0 {
		err = fmt.Errorf("%w: it still says something else than %q", ErrNoChoice, label)
	}

	return err
}

/*
linesTo is how many lines down a choice is.
*/
func (s *Session) linesTo(ctx context.Context, ref int, label string) (int, error) {
	raw, err := s.on(ctx, ref, wayTo, label)
	if err != nil {
		return 0, err
	}

	var way struct {
		Missing bool `json:"missing"`
		Lines   int  `json:"lines"`
	}
	if err := json.Unmarshal(raw, &way); err != nil {
		return 0, fmt.Errorf("read the list [%d]: %w", ref, err)
	}

	if way.Missing {
		return 0, fmt.Errorf("%w: [%d] has no %q", ErrNoChoice, ref, label)
	}

	return way.Lines, nil
}
