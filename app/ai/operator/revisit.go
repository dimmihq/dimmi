/*
|--------------------------------------------------------------------------
| Visiting A Product Again
|--------------------------------------------------------------------------
|
| Two visits a teammate asks for by hand. Testing a connection signs in
| the way a helper does and stops there. Taking a picture again replays
| the steps kept with it, which needs no model: only when the product
| signed the test account out, or moved the screen, does a helper look
| for it as if it were asked for the first time.
|
*/

package operator

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/fault"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/models"
)

/*
The reasons a visit cannot start.
*/
var (
	ErrNoBrowser = fault.New(fault.Conflict, "browser_not_configured",
		"This install has no browser to visit your product with. Set one up under ai.knowledge in its configuration.")
	ErrNoConnection = fault.New(fault.Conflict, "product_not_connected",
		"The product this screenshot is of is no longer connected.")
)

/*
visitor opens the session of a visit no run asked for, with the model
that browses. Its cost counts like any other.
*/
func (e *Engine) visitor(ctx context.Context, m authz.Membership) (*session, error) {
	e.prepare()
	if p := e.Services.Products; p == nil || p.Browser == nil || !p.Browser.Configured() {
		return nil, ErrNoBrowser
	}
	return e.unasked(ctx, m)
}

/*
unasked opens a session no teammate waits for, with the workspace's model.
*/
func (e *Engine) unasked(ctx context.Context, m authz.Membership) (*session, error) {
	s := &session{m: m, background: true}
	err := e.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)
		var err error
		if s.settings, err = LoadSettings(ctx, q, m.Workspace.ID); err != nil {
			return err
		}
		return e.loadModel(ctx, q, s)
	})
	if err != nil {
		return nil, err
	}
	if s.llm, err = e.LLM.ForKey(ctx, s.key); err != nil {
		return nil, fmt.Errorf("open model: %w", err)
	}
	return s, nil
}

/*
TestProduct signs in to a product and returns the connection as it then
stands: when it last signed in, or why it could not.
*/
func (e *Engine) TestProduct(ctx context.Context, m authz.Membership, id ids.UUID) (models.ProductConnection, error) {
	if err := products.RequireManage(m); err != nil {
		return models.ProductConnection{}, err
	}
	p := e.Services.Products
	conn, err := p.Connections.Show(ctx, m, id)
	if err != nil {
		return conn, err
	}
	s, err := e.visitor(ctx, m)
	if err != nil {
		return conn, err
	}
	ctx, cancel := context.WithTimeout(ctx, helperTimeout)
	defer cancel()
	conn.SessionEncrypted = nil
	b := &browsing{conn: conn, onlySignIn: true}
	e.browse(ctx, s, b)
	if b.signing || b.unopened != "" {
		why := cmp.Or(b.unopened, b.refused, "The helper could not find its way through the sign-in page.")
		unsaved(ctx, "product_sign_in_note_failed", p.Connections.SignInFailed(ctx, conn, why))
	}
	return p.Connections.Show(ctx, m, id)
}

/*
Retake takes a picture again and returns the capture with the new
picture beside its earlier ones. The marks land on the elements they
were on.
*/
func (e *Engine) Retake(ctx context.Context, m authz.Membership, id ids.UUID) (models.ArticleCapture, error) {
	if !m.Can("articles:write") {
		return models.ArticleCapture{}, exceptions.ErrForbidden
	}
	p := e.Services.Products
	row, err := p.Captures.Show(ctx, m, id)
	if err != nil {
		return row, err
	}
	if row.ConnectionID == nil {
		return row, ErrNoConnection
	}
	conn, err := p.Connections.Show(ctx, m, *row.ConnectionID)
	if errors.Is(err, exceptions.ErrNotFound) {
		return row, ErrNoConnection
	}
	if err != nil {
		return row, err
	}
	s, err := e.visitor(ctx, m)
	if err != nil {
		return row, err
	}
	ctx, cancel := context.WithTimeout(ctx, helperTimeout)
	defer cancel()
	one := &shot{
		id: models.PublicID(models.PrefixArticleCapture, row.ID), alt: row.Description, row: row,
		done: make(chan struct{}), kept: true,
	}
	recipe, err := products.RecipeOf(row)
	if err != nil {
		return row, err
	}
	one.replay = &recipe
	e.browse(ctx, s, &browsing{conn: conn, shots: []*shot{one}, asks: []shotAsk{{Shows: row.Description}}})
	if one.row.Status != products.StatusReady {
		return row, fault.New(fault.Conflict, "capture_not_retaken", "The screenshot could not be taken again: "+
			deref(one.row.Failure))
	}
	return one.row, nil
}

/*
errMoved means a kept step names something the page no longer has.
*/
var errMoved = errors.New("the product no longer has this screen where it was")

/*
again replays the steps kept with the pictures that take the place of
earlier ones, reporting whether no picture is left to take. Steps that
changed the product are not taken twice. Nothing is lost when a step no
longer works: a helper then looks for the screen.
*/
func (e *Engine) again(ctx context.Context, s *session) bool {
	b := s.browse
	if !slices.ContainsFunc(b.shots, (*shot).replays) {
		return false
	}
	asks, err := b.window.AsksPassword(ctx)
	if err != nil || asks {
		return false
	}
	b.restrict()
	for _, h := range b.shots {
		if h.replays() {
			e.replay(ctx, s, h)
		}
	}
	if len(b.left()) == 0 {
		return true
	}
	b.signing = b.conn.Username != nil || b.secrets.Password != ""
	b.trail, b.pointing = []products.Step{{Do: "open", Address: b.conn.Address}}, false
	unsaved(ctx, "product_reopen_failed", b.window.Goto(ctx, b.conn.Address))
	return false
}

/*
replay takes one picture by its kept steps, or leaves it for a helper.
*/
func (e *Engine) replay(ctx context.Context, s *session, h *shot) {
	b := s.browse
	taken, err := b.replayed(ctx, *h.replay)
	if err != nil || e.keepShot(ctx, h, taken) != nil {
		return
	}
	if _, err := e.page(ctx, s, 0); err == nil {
		h.sees = b.told(capturing{Shows: "the same screen as the picture it replaces, taken again. It now reads: " +
			truncate(b.reading, maxRetold)}, taken) + h.covered()
	}
	h.settle()
}

/*
maxRetold is how much of a page is told of a picture taken by its kept
steps, which no helper described.
*/
const maxRetold = 4000

/*
replayed follows a recipe to its picture.
*/
func (b *browsing) replayed(ctx context.Context, r products.Recipe) (products.Taken, error) {
	var in capturing
	for _, st := range r.Steps {
		if err := b.replayStep(ctx, st); err != nil {
			return products.Taken{}, err
		}
	}
	b.pointing = r.Pointing
	for _, t := range r.Around {
		ref, err := b.find(ctx, t)
		if err != nil {
			return products.Taken{}, err
		}
		in.Around = append(in.Around, ref)
	}
	for _, m := range r.Marks {
		ref, err := b.find(ctx, m.Target)
		if r.Edited && (errors.Is(err, errMoved) || errors.Is(err, browser.ErrNoElement)) {
			/* The team's own marks take its place. */
			continue
		}
		if err != nil {
			return products.Taken{}, err
		}
		in.Marks = append(in.Marks, askedMark{Kind: m.Kind, Element: ref, Number: m.Number})
	}
	return b.capture(ctx, in)
}

/*
replayStep takes one kept step, under the same rules as a helper's.
*/
func (b *browsing) replayStep(ctx context.Context, st products.Step) error {
	b.trail = append(b.trail, st)
	switch st.Do {
	case "open":
		b.trail = []products.Step{st}
		return b.window.Goto(ctx, st.Address)
	case "press":
		return b.window.Press(ctx, st.Key)
	}
	ref, err := b.find(ctx, *st.Target)
	if err != nil {
		return err
	}
	if st.Do == "point" {
		return b.window.Hover(ctx, ref)
	}
	if st.Do == "type" {
		return b.window.Type(ctx, ref, st.Text)
	}
	if err := b.refuseClick(ctx, ref); err != nil {
		return err
	}
	return b.window.Click(ctx, ref)
}

/*
find is the number of an element a recipe names, on the page as it is.
*/
func (b *browsing) find(ctx context.Context, t browser.Target) (int, error) {
	ref, err := b.window.Find(ctx, t)
	if err != nil {
		return 0, err
	}
	if ref == 0 {
		return 0, errMoved
	}
	return ref, nil
}
