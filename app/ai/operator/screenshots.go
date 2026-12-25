/*
|--------------------------------------------------------------------------
| Screenshots
|--------------------------------------------------------------------------
|
| Writing an article and finding the right screen in a product are two
| jobs, so they are done by two agents. Operator says what each picture
| must show and carries on; a helper with a browser of its own signs in
| to the product, finds each screen and takes the picture, while the run
| goes on. Each picture has a name from the moment it is asked for, which
| the article holds until the picture is there: a suggestion waits for
| its pictures and is refused while one is missing, so an article never
| reaches a teammate with a hole in it.
|
| The helper is a run of its own, on the small model whatever Operator
| answers with, and what it and its browser cost is the workspace's.
|
*/

package operator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/dimmihq/dimmi/framework/encryption"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/models"
)

/*
The names of the screenshot tools, and their bounds: pictures in one
call, helpers in one run, and how long one helper may work.
*/
const (
	toolTakeShots   = "take_screenshots"
	toolReadShots   = "read_screenshots"
	maxShots        = 8
	maxHelpers      = 3
	helperTimeout   = 6 * time.Minute
	shotReference   = "screenshot:"
	maxShotGuidance = 1000
)

/*
Products is what taking screenshots needs: the connections to customers'
products, the captures, the browser, the keys that open a test account's
password, and what an hour of a hosted browser costs in millionths of a
dollar.
*/
type Products struct {
	Connections *products.Connections
	Captures    *products.Captures
	Browser     Browsers
	Keys        *encryption.Keys
	HourMicros  int64
}

/*
Browsers opens browser sessions.
*/
type Browsers interface {
	/*
		Configured reports whether there is a browser to open.
	*/
	Configured() bool

	/*
		Open opens a fresh private window.
	*/
	Open(ctx context.Context, opts browser.Options) (Window, error)
}

/*
Window is one browser window, as browser.Session is one.
*/
type Window interface {
	Looking
	Picturing
	Handling
	Limiting
	Lasting
}

/*
Handling is everything that can be done in a window.
*/
type Handling interface {
	Acting
	Moving
}

/*
Looking is what a window tells about the page it shows.
*/
type Looking interface {
	/*
		Read returns the page as text, or the part under one element.
	*/
	Read(ctx context.Context, under int) (browser.View, error)

	/*
		TargetOf is what the page calls an element.
	*/
	TargetOf(ref int) (browser.Target, bool)

	/*
		Facts are what an element is beyond its name.
	*/
	Facts(ctx context.Context, ref int) (browser.Facts, error)

	/*
		Find is the number of the element a target names, zero without one.
	*/
	Find(ctx context.Context, t browser.Target) (int, error)

	/*
		AsksPassword reports whether the page asks for a password.
	*/
	AsksPassword(ctx context.Context) (bool, error)
}

/*
Picturing is taking a picture in a window.
*/
type Picturing interface {
	/*
		Trouble is an error message that lies over the page, empty without one.
	*/
	Trouble(ctx context.Context) (string, error)

	/*
		Capture takes a picture.
	*/
	Capture(ctx context.Context, shot browser.Shot) (browser.Picture, error)
}

/*
Acting is what can be done in a window.
*/
type Acting interface {
	/*
		Goto opens an address.
	*/
	Goto(ctx context.Context, address string) error

	/*
		Click clicks an element.
	*/
	Click(ctx context.Context, ref int) error

	/*
		Hover holds the mouse over an element.
	*/
	Hover(ctx context.Context, ref int) error

	/*
		Type fills in a field.
	*/
	Type(ctx context.Context, ref int, text string) error

	/*
		Press presses a key.
	*/
	Press(ctx context.Context, key string) error
}

/*
Moving is what can be done in a window with a held button or a wheel.
*/
type Moving interface {
	/*
		Drag picks an element up and drops it on another.
	*/
	Drag(ctx context.Context, from, onto int) error

	/*
		Choose picks a line of a list the browser draws itself.
	*/
	Choose(ctx context.Context, ref int, label string) error

	/*
		Scroll scrolls the page up or down.
	*/
	Scroll(ctx context.Context, way string) error
}

/*
Limiting is what a window may be kept from.
*/
type Limiting interface {
	/*
		ReadOnly refuses every edit from now on.
	*/
	ReadOnly()

	/*
		Careful refuses what deletes, pays, sends or invites from now on.
	*/
	Careful()
}

/*
Lasting is what holds for as long as a window is open, and past it.
*/
type Lasting interface {
	/*
		Restore starts the window signed in as an earlier one was.
	*/
	Restore(ctx context.Context, in browser.Storage) error

	/*
		Save returns what keeps the window signed in.
	*/
	Save(ctx context.Context) (browser.Storage, error)

	/*
		Billed is what its time is billed under, and how long it is open.
	*/
	Billed() (service string, open time.Duration)

	/*
		Close closes it.
	*/
	Close(ctx context.Context)
}

/*
gallery is the screenshots a run asked for, by the capture's public id,
and the helpers taking them.
*/
type gallery struct {
	shots   map[string]*shot
	order   []string
	helpers []*helper
}

/*
shot is one screenshot a run asked for. Done closes once it was taken or
given up on; row and sees are read only after.
*/
type shot struct {
	id    string
	alt   string
	row   models.ArticleCapture
	sees  string
	done  chan struct{}
	close sync.Once
	/* The steps and marks of the picture this one takes the place of. */
	replay *products.Recipe
	/* The capture had a picture before, which it keeps when a new one fails. */
	kept bool
}

/*
settle marks the shot as done.
*/
func (h *shot) settle() {
	h.close.Do(func() { close(h.done) })
}

/*
helper is one browser agent at work. Done closes when its run is saved.
*/
type helper struct {
	cancel  context.CancelFunc
	done    chan struct{}
	cost    int64
	counted bool
}

/*
shotAsk is one picture as the model asks for it.
*/
type shotAsk struct {
	Shows string `json:"shows"`
	Mark  string `json:"mark"`
	Alt   string `json:"alt_text"`
	/* The address of the picture in an article that this one takes the place of. */
	Replaces string `json:"replaces"`
}

/*
takeShotsSchema is the schema of take_screenshots.
*/
const takeShotsSchema = `{"type":"object","required":["screenshots"],"properties":{
"product":{"type":"string","description":"The name of the connected product, when there is more than one."},
"screenshots":{"type":"array","minItems":1,"maxItems":8,"description":"The pictures the article needs, in the ` +
	`order a reader follows. They are taken one after another in the same browser.",
"items":{"type":"object","required":["shows","alt_text"],"properties":{
"shows":{"type":"string","maxLength":600,"description":"What must be on screen: the page, what is open on it, and ` +
	`what to leave out. Say how to get there if you know, such as 'Project settings, with the Share dialog open'."},
"mark":{"type":"string","maxLength":300,"description":"What to point the reader at and how, such as 'an arrow to ` +
	`the Filters button' or 'number the four view tabs 1 to 4'. Leave out when the picture speaks for itself."},
"alt_text":{"type":"string","maxLength":200,"description":"What the picture shows, in one plain sentence, for ` +
	`people who cannot see it."},
"replaces":{"type":"string","maxLength":300,"description":"When this takes the place of a picture already in the ` +
	`article: that picture's address, as the article shows it, like /help-images/....png. The same screen is then ` +
	`taken again with the marks, blurs and cut the team gave it. Leave out for a picture of another screen."}}}},
"guidance":{"type":"string","maxLength":1000,"description":"Anything that helps find the screens, such as which ` +
	`project or customer to open. Never a password."}}}`

/*
screenshotTools are the tools that have pictures taken of a customer's
product.
*/
func (e *Engine) screenshotTools() []tool {
	if p := e.Services.Products; p == nil || p.Browser == nil || !p.Browser.Configured() {
		return nil
	}

	return []tool{
		{
			spec: contracts.ToolSpec{
				Name: toolTakeShots,
				Description: "Have screenshots taken of the customer's own product for a help article, with arrows, " +
					"frames or numbers on them. A helper signs in with the workspace's test account and works in the " +
					"background, so ask for every picture the article needs in one call and carry on. It returns the " +
					"Markdown to put in the article for each. Call read_screenshots to learn what each one shows, " +
					"with the exact labels on screen, before you write the steps around it.",
				Schema: schema(takeShotsSchema),
			}, handle: e.takeShots, mainOnly: true, alone: true, group: RoutineGroupKnowledge,
		},
		{
			spec: contracts.ToolSpec{
				Name: toolReadShots,
				Description: "Wait for the screenshots you asked for and read what each shows: the page, the exact " +
					"labels on screen and the clicks that led there. Write the article's steps from this, not from " +
					"memory. Says which could not be taken and why.",
				Schema: schema(`{"type":"object","properties":{}}`),
			}, handle: e.readShots, mainOnly: true, alone: true, group: RoutineGroupKnowledge,
		},
	}
}

/*
takeShots starts a helper on the pictures asked for and names each one.
*/
func (e *Engine) takeShots(ctx context.Context, s *session, args json.RawMessage) (result, error) {
	var in struct {
		Product     string    `json:"product"`
		Screenshots []shotAsk `json:"screenshots"`
		Guidance    string    `json:"guidance"`
	}
	if err := decode(args, &in); err != nil {
		return result{}, err
	}
	if len(in.Screenshots) == 0 || len(in.Screenshots) > maxShots {
		return result{}, fmt.Errorf("%w: \"screenshots\" holds 1 to %d entries", errBadArguments, maxShots)
	}
	for i, a := range in.Screenshots {
		if strings.TrimSpace(a.Shows) == "" {
			return result{}, fmt.Errorf("%w: screenshot %d needs \"shows\"", errBadArguments, i+1)
		}
	}
	if s.gallery == nil {
		s.gallery = &gallery{shots: map[string]*shot{}}
	}
	if len(s.gallery.helpers) >= maxHelpers {
		return result{}, fmt.Errorf("%w: this run already asked for screenshots %d times; use the ones it has",
			errBadArguments, maxHelpers)
	}
	conn, err := e.product(ctx, s, in.Product)
	if err != nil {
		return result{}, err
	}
	b, err := e.openHelper(ctx, s, conn, in.Screenshots)
	if err != nil {
		return result{}, err
	}
	b.guidance = truncate(strings.TrimSpace(in.Guidance), maxShotGuidance)
	e.startHelper(ctx, s, b)
	var text strings.Builder
	fmt.Fprintf(&text, "A helper is taking %d screenshot(s) of %s in the background. Put each where the reader needs "+
		"it, on a line of its own, exactly like this:\n", len(b.shots), conn.Name)
	for i, h := range b.shots {
		fmt.Fprintf(&text, "%d. ![%s](%s%s)\n", i+1, h.alt, shotReference, h.id)
	}
	text.WriteString("Do other reading now if you have any, then call read_screenshots before you write.")
	summary := fmt.Sprintf("Started taking %d screenshots of %s", len(b.shots), conn.Name)
	if len(b.shots) == 1 {
		summary = "Started taking a screenshot of " + conn.Name
	}
	return result{text: text.String(), step: Step{Tool: toolTakeShots, Summary: summary}}, nil
}

/*
errNoProduct tells the model there is nothing to take pictures of.
*/
var errNoProduct = errors.New("no product is connected, so there is nothing to take screenshots of. Write without " +
	"them, and tell the teammate they can connect their product under Settings, Screenshots")

/*
product finds the connection the model named, or the only one.
*/
func (e *Engine) product(ctx context.Context, s *session, name string) (models.ProductConnection, error) {
	list, err := e.Services.Products.Connections.List(ctx, s.m)
	if err != nil {
		return models.ProductConnection{}, err
	}
	if len(list) == 0 {
		return models.ProductConnection{}, errNoProduct
	}
	name = strings.TrimSpace(name)
	names := make([]string, 0, len(list))
	for _, c := range list {
		if strings.EqualFold(c.Name, name) || models.PublicID(models.PrefixProductConnection, c.ID) == name {
			return c, nil
		}
		names = append(names, "\""+c.Name+"\"")
	}
	if len(list) == 1 {
		return list[0], nil
	}
	return models.ProductConnection{}, fmt.Errorf("%w: \"product\" is one of %s", errBadArguments,
		strings.Join(names, ", "))
}

/*
readShots waits for every picture asked for so far and says what each
shows.
*/
func (e *Engine) readShots(ctx context.Context, s *session, _ json.RawMessage) (result, error) {
	if s.gallery == nil || len(s.gallery.order) == 0 {
		return result{}, fmt.Errorf("%w: you have not asked for screenshots yet; call take_screenshots first",
			errBadArguments)
	}
	var b strings.Builder
	taken := 0
	for _, id := range s.gallery.order {
		h := s.gallery.shots[id]
		if err := h.wait(ctx); err != nil {
			return result{}, err
		}
		if h.row.Status != products.StatusReady {
			fmt.Fprintf(&b, "![%s](%s%s)\nNOT taken: %s\nLeave it out of the article.\n\n", h.alt, shotReference, id,
				deref(h.row.Failure))
			continue
		}
		taken++
		fmt.Fprintf(&b, "![%s](%s%s)\nPage: %s\n%s\n\n", h.alt, shotReference, id, h.row.PageTitle, h.sees)
	}
	e.countHelpers(s)
	/* What a page of the product says is not the teammate's word, so nothing it led to applies on its own. */
	s.tainted = true
	summary := fmt.Sprintf("Took %d of %d screenshots", taken, len(s.gallery.order))
	return result{text: strings.TrimSpace(b.String()), step: Step{Tool: toolReadShots, Summary: summary}}, nil
}

/*
wait waits until the shot is done.
*/
func (h *shot) wait(ctx context.Context) error {
	select {
	case <-h.done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("wait for a screenshot: %w", ctx.Err())
	}
}

/*
shotPattern finds the pictures an article names by their capture.
*/
var shotPattern = regexp.MustCompile(`(?:` + shotReference + `)(acap_[0-9a-z]+)`)

/*
placeShots puts the address of each picture an article names in place of
its name, waiting for the ones still being taken. An article that names
one that was not taken is refused, saying which.
*/
func (e *Engine) placeShots(ctx context.Context, s *session, body string) (string, error) {
	named := shotPattern.FindAllStringSubmatch(body, -1)
	if len(named) == 0 {
		return body, nil
	}
	for _, m := range named {
		row, err := e.shotRow(ctx, s, m[1])
		if err != nil {
			return body, err
		}
		if row.Status != products.StatusReady {
			return body, fmt.Errorf("%w: the screenshot %s was not taken: %s. Leave its line out and send this again",
				errBadArguments, m[1], deref(row.Failure))
		}
		body = strings.ReplaceAll(body, m[0], products.PathOf(row))
	}
	return body, nil
}

/*
placeMedia places the pictures and the videos of a text.
*/
func (e *Engine) placeMedia(ctx context.Context, s *session, body string) (string, error) {
	body, err := e.placeShots(ctx, s, body)
	if err != nil {
		return body, err
	}
	return e.placeVideos(ctx, s, body)
}

/*
placeAll places the pictures and videos in every text a proposal writes.
*/
func (e *Engine) placeAll(ctx context.Context, s *session, ops []opInput) error {
	for i := range ops {
		body, err := e.placeMedia(ctx, s, ops[i].Body)
		if err != nil {
			return err
		}
		ops[i].Body = body
		for j := range ops[i].Edits {
			if ops[i].Edits[j].Replace, err = e.placeMedia(ctx, s, ops[i].Edits[j].Replace); err != nil {
				return err
			}
		}
	}
	return nil
}

/*
shotRow is the capture a name stands for, once it is done.
*/
func (e *Engine) shotRow(ctx context.Context, s *session, id string) (models.ArticleCapture, error) {
	if s.gallery != nil {
		if h := s.gallery.shots[id]; h != nil {
			err := h.wait(ctx)
			return h.row, err
		}
	}
	none := fmt.Errorf("%w: there is no screenshot %s; copy the line take_screenshots returned", errBadArguments, id)
	public, err := e.publicID(id, models.PrefixArticleCapture)
	if err != nil || e.Services.Products == nil {
		return models.ArticleCapture{}, none
	}
	row, err := e.Services.Products.Captures.Show(ctx, s.m, public)
	if errors.Is(err, exceptions.ErrNotFound) {
		return row, none
	}
	return row, err
}

/*
openHelper stores a capture for every picture and opens the helper's
run.
*/
func (e *Engine) openHelper(ctx context.Context, s *session, conn models.ProductConnection, asks []shotAsk,
) (*browsing, error) {
	b := &browsing{conn: conn, asks: asks, parent: s}
	for _, a := range asks {
		row, err := e.Services.Products.Captures.Open(ctx, products.Opening{
			Membership: s.m, ConnectionID: conn.ID, RunID: &s.run.ID, Description: truncate(a.Shows, 600),
		})
		if err != nil {
			return nil, err
		}
		alt := strings.NewReplacer("[", "(", "]", ")", "\n", " ").Replace(strings.TrimSpace(a.Alt))
		one := &shot{
			id: models.PublicID(models.PrefixArticleCapture, row.ID), alt: alt, row: row, done: make(chan struct{}),
		}
		if err := e.takeAfter(ctx, s, one, a.Replaces); err != nil {
			return nil, err
		}
		b.shots = append(b.shots, one)
	}
	return b, nil
}

/*
startHelper runs the helper beside the run that asked for it.
*/
func (e *Engine) startHelper(ctx context.Context, s *session, b *browsing) {
	runCtx, cancel := context.WithTimeout(ctx, helperTimeout)
	h := &helper{cancel: cancel, done: make(chan struct{})}
	for _, one := range b.shots {
		s.gallery.shots[one.id] = one
		s.gallery.order = append(s.gallery.order, one.id)
	}
	s.gallery.helpers = append(s.gallery.helpers, h)
	from := *s
	go func() {
		defer cancel()
		defer close(h.done)
		h.cost = e.browse(runCtx, &from, b)
	}()
}

/*
countHelpers adds what finished helpers cost to a routine's run, each
once.
*/
func (e *Engine) countHelpers(s *session) {
	for _, h := range s.gallery.helpers {
		select {
		case <-h.done:
			if !h.counted && s.routine != nil {
				s.routine.addCost(h.cost)
			}
			h.counted = true
		default:
		}
	}
}

/*
closeGallery ends the helpers still at work once the run is over: nobody
waits for their pictures any more. It returns when their runs are saved.
*/
func (e *Engine) closeGallery(s *session) {
	if s.gallery == nil || s.browse != nil || s.sub != nil {
		return
	}
	for _, h := range s.gallery.helpers {
		h.cancel()
		<-h.done
	}
	e.countHelpers(s)
}

/*
lightModel is the model for many small steps that need little thought,
such as finding a screen or reading part of a large pull request: the
default model when the connection offers it, whatever Operator itself
answers with.
*/
func lightModel(s *session) string {
	if listed(s.key, DefaultModel) {
		return DefaultModel
	}
	return s.model
}

/*
secondBrowserModel is the model that tries what the first could not
find, empty when the connection does not offer it.
*/
func secondBrowserModel(s *session) string {
	if lightModel(s) != fallbackBrowserModel && listed(s.key, fallbackBrowserModel) {
		return fallbackBrowserModel
	}
	return ""
}

/*
fallbackBrowserModel gets one try at the pictures the first model missed.
*/
const fallbackBrowserModel = "claude-haiku-5-5"

/*
listed reports whether a connection names a model among those it calls.
*/
func listed(key models.AiProviderKey, model string) bool {
	var names []string
	_ = json.Unmarshal(key.Models, &names)
	return slices.Contains(names, model)
}
