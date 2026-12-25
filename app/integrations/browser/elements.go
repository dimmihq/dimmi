/*
|--------------------------------------------------------------------------
| What A Picture Shows
|--------------------------------------------------------------------------
|
| A person who marks a picture points at things: this button, that name.
| Where those are is known only while the page is open, so it is measured
| with the picture and kept beside it.
|
*/

package browser

import (
	"context"
	"math"
)

/*
mostElements is how many boxes are kept with a picture.
*/
const mostElements = 300

/*
pointable returns the boxes of what shows in the window: controls and
pictures as they are, and texts as wide as their words.
*/
const pointable = `(() => {
  const controls = "a,button,input,select,textarea,summary,img,svg,canvas,video,tr,[role=button],[role=link]," +
    "[role=tab],[role=menuitem],[role=option],[role=checkbox],[role=switch],[role=radio],[role=combobox]," +
    "[role=dialog],[role=menu],[role=listbox]";
  const boxes = [];
  const keep = (el, r) => {
    const x = Math.max(r.left, 0), y = Math.max(r.top, 0);
    const width = Math.min(r.right, innerWidth) - x, height = Math.min(r.bottom, innerHeight) - y;
    if (width < 8 || height < 8 || width * height > innerWidth * innerHeight * 0.6) return;
    const front = el.getRootNode().elementFromPoint?.(x + width / 2, y + height / 2);
    if (!front || !(el.contains(front) || front.contains(el))) return;
    if (el.checkVisibility && !el.checkVisibility({ opacityProperty: true, visibilityProperty: true })) return;
    boxes.push({ x, y, width, height });
  };
  const walk = (root) => {
    for (const el of root.querySelectorAll("*")) {
      if (el.shadowRoot) walk(el.shadowRoot);
      if (el.matches(controls)) keep(el, el.getBoundingClientRect());
      else if (!el.closest("svg,script,style") && [...el.childNodes].some((n) => n.nodeType === 3 && n.data.trim())) {
        const words = document.createRange();
        words.selectNodeContents(el);
        keep(el, words.getBoundingClientRect());
      }
    }
  };
  walk(document);
  return boxes;
})()`

/*
elements are the boxes of what shows in an area of the window, measured
from its corner. One that the area cuts through is left out.
*/
func (s *Session) elements(ctx context.Context, frame Box) ([]Box, error) {
	var all []Box
	if err := s.evaluate(ctx, pointable, &all); err != nil {
		return nil, err
	}

	seen := map[Box]bool{}

	var out []Box

	for _, b := range all {
		whole := frame.holds(b.X+1, b.Y+1) && frame.holds(b.X+b.Width-1, b.Y+b.Height-1)
		b = Box{
			X: math.Round(b.X - frame.X), Y: math.Round(b.Y - frame.Y),
			Width: math.Round(b.Width), Height: math.Round(b.Height),
		}

		if !whole || seen[b] || len(out) == mostElements {
			continue
		}

		seen[b] = true
		out = append(out, b)
	}

	return out, nil
}
