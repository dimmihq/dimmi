/*
|--------------------------------------------------------------------------
| Acting On A Page
|--------------------------------------------------------------------------
|
| A step names an element by its number, and Chrome moves a real mouse
| and types real keys, so the product answers as it does to a person. An
| element that something else covers is not clicked blindly: the step
| says what is in the way.
|
*/

package browser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"
)

/*
ErrNoElement means a number names nothing on the page any more, and
ErrCovered that something else is in front of the element.
*/
var (
	ErrNoElement = errors.New("browser: there is no such element on the page now")
	ErrCovered   = errors.New("browser: something is in front of the element")
)

/*
on runs a function with the element as its this, and returns what it
returned.
*/
func (s *Session) on(ctx context.Context, ref int, function string, args ...any) (raw, error) {
	node, ok := s.refs.nodes[ref]
	if !ok {
		return nil, fmt.Errorf("%w: [%d]", ErrNoElement, ref)
	}

	var resolved struct {
		Object struct {
			ID string `json:"objectId"` //nolint:tagliatelle // Chrome's own field name.
		} `json:"object"`
	}

	if err := s.do(ctx, "DOM.resolveNode", params{"backendNodeId": node}, &resolved); err != nil {
		if ctx.Err() != nil {
			return nil, err
		}

		return nil, fmt.Errorf("%w: [%d]", ErrNoElement, ref)
	}

	list := make([]params, 0, len(args))
	for _, a := range args {
		list = append(list, params{"value": a})
	}

	var answer struct {
		Result struct {
			Value raw `json:"value"`
		} `json:"result"`
		Exception raw `json:"exceptionDetails"` //nolint:tagliatelle // Chrome's own field name.
	}

	err := s.do(ctx, "Runtime.callFunctionOn", params{
		"objectId": resolved.Object.ID, "functionDeclaration": function, "arguments": list, "returnByValue": true,
		"awaitPromise": true,
	}, &answer)
	if err != nil {
		return nil, err
	}

	if len(answer.Exception) > 0 {
		return nil, fmt.Errorf("use [%d]: %s", ref, string(answer.Exception))
	}

	return answer.Result.Value, nil
}

/*
spot is where to click an element, and what covers it when something
does.
*/
type spot struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Gone   bool    `json:"gone"`
	Behind string  `json:"behind"`
}

/*
findSpot scrolls the element into view and finds a point of it nothing
covers. A session that is filmed scrolls gently, and only when it has to.
*/
const findSpot = `async function (gently) {
  const el = this.nodeType === 1 ? this : this.parentElement;
  if (!el || !el.isConnected) return { gone: true };
  const now = el.getBoundingClientRect();
  const away = now.top < 0 || now.left < 0 || now.bottom > innerHeight || now.right > innerWidth;
  if (!gently) el.scrollIntoView({ block: "center", inline: "center", behavior: "instant" });
  else if (away) {
    el.scrollIntoView({ block: "center", inline: "nearest", behavior: "smooth" });
    await new Promise((done) => setTimeout(done, 700));
  }
  await new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)));
  let box = null;
  if (this.nodeType === 3) {
    const range = document.createRange();
    range.selectNodeContents(this);
    box = range.getClientRects()[0];
  } else {
    box = Array.from(el.getClientRects()).find((r) => r.width > 0 && r.height > 0) ?? el.getBoundingClientRect();
  }
  if (!box || box.width === 0 || box.height === 0) {
    const label = el.labels?.[0] ?? el.closest("label");
    box = label?.getBoundingClientRect();
    if (!box || box.width === 0) return { gone: true };
  }
  const root = el.getRootNode();
  let front = null;
  for (const [fx, fy] of [[0.5, 0.5], [0.25, 0.5], [0.75, 0.5], [0.5, 0.25], [0.5, 0.75], [0.05, 0.5]]) {
    const x = box.left + box.width * fx, y = box.top + box.height * fy;
    front = (root.elementFromPoint ? root : document).elementFromPoint(x, y);
    const label = front?.closest("label");
    const labels = label && (label.control === el || el.labels?.[0] === label);
    if (front && (el.contains(front) || front.contains(el) || labels)) return { x, y };
  }
  return { behind: front ? (front.getAttribute("aria-label") || front.innerText || front.tagName).slice(0, 80) : "" };
}`

/*
spotOf finds where to point at an element.
*/
func (s *Session) spotOf(ctx context.Context, ref int) (spot, error) {
	var at spot

	value, err := s.on(ctx, ref, findSpot, s.opts.Hand != nil)
	if err != nil {
		return at, err
	}

	if err := json.Unmarshal(value, &at); err != nil {
		return at, fmt.Errorf("find [%d]: %w", ref, err)
	}

	if at.Gone {
		return at, fmt.Errorf("%w: [%d]", ErrNoElement, ref)
	}

	if at.X == 0 && at.Y == 0 {
		return at, fmt.Errorf("%w: %q covers [%d]", ErrCovered, at.Behind, ref)
	}

	return at, nil
}

/*
mouse sends one mouse event. A move says whether the button is down,
since a page only sees something dragged when it is.
*/
func (s *Session) mouse(ctx context.Context, kind string, at spot) error {
	p := params{"type": kind, "x": at.X, "y": at.Y}
	if kind != "mouseMoved" {
		p["button"], p["clickCount"] = "left", 1
		s.held = kind == "mousePressed"
	}

	if s.held {
		p["button"], p["buttons"] = "left", 1
	}

	return s.do(ctx, "Input.dispatchMouseEvent", p, nil)
}

/*
Click clicks an element and waits for what it does.
*/
func (s *Session) Click(ctx context.Context, ref int) error {
	at, err := s.spotOf(ctx, ref)
	if err != nil {
		return err
	}

	if err := s.clickAt(ctx, at); err != nil {
		return err
	}

	return s.settle(ctx)
}

/*
Hover points at an element without clicking, for what shows only then.
*/
func (s *Session) Hover(ctx context.Context, ref int) error {
	at, err := s.spotOf(ctx, ref)
	if err != nil {
		return err
	}

	if err := s.move(ctx, at); err != nil {
		return err
	}

	s.acted(false)
	s.acted(true)

	return s.settle(ctx)
}

/*
keyed is how many characters at the end of a text are typed key by key.
The rest is put in at once, so a long text does not take a minute.
*/
const keyed = 40

/*
Type clicks a field and replaces what it holds, with real keystrokes:
many search boxes only look anything up when a key goes up.
*/
func (s *Session) Type(ctx context.Context, ref int, text string) error {
	if err := s.Click(ctx, ref); err != nil {
		return err
	}

	_, err := s.on(ctx, ref, `function () {
  const field = this.nodeType === 1 ? this : this.parentElement;
  field.focus();
  if (typeof field.select === "function") field.select();
  else getSelection().selectAllChildren(field);
}`)
	if err != nil {
		return err
	}

	if err := s.enter(ctx, text); err != nil {
		return err
	}

	return s.settle(ctx)
}

/*
write puts a text into the focused field. A line break is never a
keystroke, because Enter sends many forms.
*/
func (s *Session) write(ctx context.Context, text []rune) error {
	at := max(len(text)-keyed, 0)
	if err := s.insert(ctx, string(text[:at])); err != nil {
		return err
	}

	for _, r := range text[at:] {
		step := s.stroke
		if unicode.IsControl(r) {
			step = s.insert
		}

		if err := step(ctx, string(r)); err != nil {
			return err
		}
	}

	return nil
}

func (s *Session) insert(ctx context.Context, text string) error {
	return s.do(ctx, "Input.insertText", params{"text": text}, nil)
}

func (s *Session) stroke(ctx context.Context, letter string) error {
	down := params{"type": "keyDown", "key": letter, "text": letter}
	if err := s.do(ctx, "Input.dispatchKeyEvent", down, nil); err != nil {
		return err
	}

	return s.do(ctx, "Input.dispatchKeyEvent", params{"type": "keyUp", "key": letter}, nil)
}

/*
keyCodes are the keys Press knows, with the code Chrome wants for each.
*/
func keyCodes() map[string]int {
	return map[string]int{"Enter": 13, "Escape": 27, "Tab": 9, "ArrowDown": 40, "ArrowUp": 38}
}

/*
Press presses one key.
*/
func (s *Session) Press(ctx context.Context, key string) error {
	s.acted(false)

	if err := s.strike(ctx, key); err != nil {
		return err
	}

	s.acted(true)

	return s.settle(ctx)
}

/*
strike sends one key without waiting for what it does.
*/
func (s *Session) strike(ctx context.Context, key string) error {
	code, ok := keyCodes()[key]
	if !ok {
		return fmt.Errorf("%w: no key %q", ErrNoElement, key)
	}

	p := params{"key": key, "code": key, "windowsVirtualKeyCode": code}

	for _, kind := range []string{"keyDown", "keyUp"} {
		p["type"] = kind

		delete(p, "text")

		if key == "Enter" && kind == "keyDown" {
			p["text"] = "\r"
		}

		if err := s.do(ctx, "Input.dispatchKeyEvent", p, nil); err != nil {
			return err
		}
	}

	return nil
}

/*
Storage is what keeps a session signed in: the browser's cookies, and
what each address keeps in the page's own storage.
*/
type Storage struct {
	Cookies []raw             `json:"cookies"`
	Origin  string            `json:"origin"`
	Local   map[string]string `json:"local"`
}

/*
String hides what is stored: it signs whoever has it in.
*/
func (Storage) String() string { return "[redacted]" }

/*
GoString hides what is stored.
*/
func (Storage) GoString() string { return "[redacted]" }

/*
within names the session's private window, when it opened one.
*/
func (s *Session) within(p params) params {
	if s.context != "" {
		p["browserContextId"] = s.context
	}

	return p
}

/*
Save returns what keeps this session signed in, to start the next one
from.
*/
func (s *Session) Save(ctx context.Context) (Storage, error) {
	var out Storage

	err := s.conn.call(ctx, command{method: "Storage.getCookies", params: s.within(params{})}, &out)
	if err != nil {
		return out, err
	}

	err = s.evaluate(ctx, `({origin: location.origin, local: {...localStorage}})`, &out)

	return out, err
}

/*
cookie leaves out what Chrome reports about a cookie and refuses to take
back, such as a secure one that a plain local address set.
*/
func cookie(kept raw) map[string]any {
	var c map[string]any
	if json.Unmarshal(kept, &c) != nil {
		return nil
	}

	for _, reported := range []string{"size", "session", "sourceScheme", "sourcePort", "priority"} {
		delete(c, reported)
	}

	return c
}

/*
Restore starts the session where another was saved. It is called before
the first page is opened. A cookie Chrome does not take is left out: at
worst the product asks to sign in again.
*/
func (s *Session) Restore(ctx context.Context, in Storage) error {
	for _, kept := range in.Cookies {
		err := s.conn.call(ctx, command{method: "Storage.setCookies", params: s.within(params{
			"cookies": []any{cookie(kept)},
		})}, nil)
		if errors.Is(err, ErrClosed) || ctx.Err() != nil {
			return err
		}
	}

	if len(in.Local) == 0 {
		return nil
	}

	origin, _ := json.Marshal(in.Origin)
	local, _ := json.Marshal(in.Local)
	script := strings.NewReplacer("ORIGIN", string(origin), "LOCAL", string(local)).Replace(
		`if (location.origin === ORIGIN && !localStorage.length) Object.assign(localStorage, LOCAL)`)

	return s.do(ctx, "Page.addScriptToEvaluateOnNewDocument", params{"source": script}, nil)
}

/*
Facts are what an element is to the page, beyond its role and name:
whether clicking it sends a form that asks for more than a search,
whether it is inside a dialog, whether it is a password field or one
that searches what is there, whether it is one of the choices stacked in
a menu or a list, and the text people see on it, which can
differ from the name it gives a screen reader. Reads is empty for an
icon. Choices are those of a list that the browser draws itself, outside
the page, so nothing in it can be clicked, and Holds is what is chosen
there or written in a field.
*/
type Facts struct {
	Submits  bool   `json:"submits"`
	InDialog bool   `json:"in_dialog"`
	Password bool   `json:"password"`
	Searches bool   `json:"searches"`
	Listed   bool   `json:"listed"`
	Reads    string `json:"reads"`

	Holds   string   `json:"holds"`
	Choices []string `json:"choices"`
}

/*
facts is the script that reads them.
*/
const facts = `function () {
  const el = this.nodeType === 1 ? this : this.parentElement;
  const button = el.closest("button, input[type=submit], input[type=image]");
  const form = button?.form;
  const sends = button && (button.type === "submit" || button.type === "image");
  const fields = form ? Array.from(form.elements).filter((f) => f.matches("input, textarea, select") &&
    !["hidden", "submit", "button", "search"].includes(f.type) && f.getAttribute("role") !== "searchbox") : [];
  const hidden = (n) => {
    for (; n && n !== el.parentElement; n = n.parentElement) {
      const r = n.getBoundingClientRect(), look = getComputedStyle(n);
      if (look.visibility === "hidden" || (look.display !== "contents" && (r.width <= 1 || r.height <= 1)) ||
        look.clip.startsWith("rect(0") || look.clipPath === "inset(50%)") return true;
    }
    return false;
  };
  const words = [], texts = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
  while (texts.nextNode()) if (!hidden(texts.currentNode.parentElement)) words.push(texts.currentNode.data);
  const listed = () => {
    const pressed = "a, button, li, [role]", self = el.closest(pressed), r = self?.getBoundingClientRect();
    if (!r || r.width < r.height * 2 || r.height > 80) return false;
    return [r.top - 8, r.bottom + 8].some((y) => {
      const other = document.elementFromPoint(r.left + r.width / 2, y)?.closest(pressed);
      if (!other || other.contains(self) || self.contains(other)) return false;
      const o = other.getBoundingClientRect();
      return Math.abs(o.width - r.width) < r.width * 0.1 && Math.abs(o.height - r.height) < r.height * 0.3;
    });
  };
  const searches = () => {
    if (!el.matches("input, [contenteditable=true], [role=searchbox], [role=combobox]")) return false;
    if (el.matches("input[type=search], [role=searchbox]") || el.closest("[role=search], search")) return true;
    const about = [el.placeholder, el.name, el.id, el.getAttribute("aria-label"), ...Array.from(el.labels || [], (l) =>
      l.textContent)].join(" ");
    return /\b(search|find|filter|look up)\b/i.test(about) && !/\b(create|add|new)\b/i.test(about);
  };
  const reads = el.matches("select, textarea") ? "" : words.join(" ") || el.placeholder || "";
  return {
    reads: reads.replace(/\s+/g, " ").trim().slice(0, 80),
    submits: Boolean(sends && fields.length > 0),
    in_dialog: Boolean(el.closest("dialog, [role=dialog], [role=alertdialog], [aria-modal=true]")),
    password: el.matches("input[type=password]"),
    holds: (el.matches("select") ? el.selectedOptions[0]?.label ?? "" :
      el.matches("textarea, input:not([type=password], [type=checkbox], [type=radio])") ? el.value : "").slice(0, 80),
    choices: el.matches("select") ? Array.from(el.options, (o) => o.label.trim().slice(0, 60)).slice(0, 40) : [],
    searches: searches(),
    listed: listed(),
  };
}`

/*
Facts reads them.
*/
func (s *Session) Facts(ctx context.Context, ref int) (Facts, error) {
	var out Facts

	value, err := s.on(ctx, ref, facts)
	if err != nil {
		return out, err
	}

	if err := json.Unmarshal(value, &out); err != nil {
		return out, fmt.Errorf("look at [%d]: %w", ref, err)
	}

	return out, nil
}

/*
Trouble is an error message that lies over the page, as a product shows
when something it tried did not work; empty without one.
*/
func (s *Session) Trouble(ctx context.Context) (string, error) {
	var says string

	err := s.evaluate(ctx, `(() => {
  const wrong = /\b(error|failed|went wrong|could not|couldn't|unable to|not allowed|forbidden)\b/i;
  for (const el of document.querySelectorAll("[role=alert], [role=status], [aria-live] > *")) {
    const r = el.getBoundingClientRect(), text = el.innerText?.trim() || "";
    let over = false;
    for (let n = el; n && n !== document.body; n = n.parentElement)
      over = over || getComputedStyle(n).position === "fixed";
    if (over && r.width > 1 && r.height > 1 && r.bottom > 0 && r.top < innerHeight && text.length < 300 &&
      wrong.test(text)) return text.replace(/\s+/g, " ");
  }
  return "";
})()`, &says)

	return says, err
}

/*
AsksPassword reports whether the page shows a password field, which a
page that signed somebody in does not.
*/
func (s *Session) AsksPassword(ctx context.Context) (bool, error) {
	var out bool

	err := s.evaluate(ctx, `Array.from(document.querySelectorAll("input[type=password]"))
  .some((field) => field.checkVisibility())`, &out)

	return out, err
}
