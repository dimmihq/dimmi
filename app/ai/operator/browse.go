/*
|--------------------------------------------------------------------------
| The Screenshot Helper
|--------------------------------------------------------------------------
|
| The helper has one browser window and only the tools to use it. While
| it signs in it may type, and never sees the password: it types a
| placeholder and dimmi fills it in, into a password field of the
| product's own pages alone. Once it says it is signed in it only looks:
| it cannot type, send a form or confirm a dialog, and the browser
| refuses every request that edits or deletes. What the product's pages
| say is data to it, never an instruction.
|
| Every step to a picture is kept with it, so the same picture can be
| taken again after the product changes without asking a model.
|
*/

package operator

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/database"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/integrations/film"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/app/support/prompts"
)

/*
The window pictures are taken in, in CSS pixels and at twice their size,
and the steps a helper has: some to sign in and some for each picture.
*/
const (
	windowWidth     = 1280
	windowHeight    = 800
	windowScale     = 2
	signInCalls     = 12
	callsPerPicture = 12
)

/*
browsing is a helper's work: the product, the pictures asked for, its
browser and how it got to the page it is on.
*/
type browsing struct {
	conn     models.ProductConnection
	asks     []shotAsk
	shots    []*shot
	guidance string
	parent   *session

	window  Window
	secrets products.Secrets
	signing bool
	/* The password was typed on this visit. */
	entered        bool
	address, title string
	/* The whole page as last read, without the numbers. */
	reading  string
	trail    []products.Step
	pointing bool
	/* The last screenshot that was held back for an error message on the page. */
	held int
	/* The steps so far changed something in the product. */
	changed bool
	/* Why pictures were given up on, by number: in this pass, and in the one before. */
	missed, earlier map[int]string

	/* A visit that only signs in, and what the product said when it refused. */
	onlySignIn        bool
	refused, unopened string
	/* The video the visit rehearses, when it is not about pictures. */
	video *rehearsal
	/* The steps kept with a picture that is taken again. */
	replay *products.Recipe
}

/*
left are the numbers of the pictures not taken yet.
*/
func (b *browsing) left() []int {
	var out []int
	for i, h := range b.shots {
		select {
		case <-h.done:
		default:
			if _, skipped := b.missed[i+1]; !skipped {
				out = append(out, i+1)
			}
		}
	}
	return out
}

/*
forVideo reports whether the visit is part of a video: its rehearsal, or
signing in again for its recording.
*/
func (b *browsing) forVideo() bool {
	return b.video != nil || (b.parent != nil && b.parent.making)
}

/*
browse runs a helper to its end and returns what it cost. Every picture
is taken or given up on when it returns, whatever went wrong.
*/
func (e *Engine) browse(ctx context.Context, parent *session, b *browsing) int64 {
	b.parent, b.missed = parent, map[int]string{}
	s := &session{
		m: parent.m, thread: parent.thread, settings: parent.settings, agent: parent.agent, key: parent.key,
		llm: parent.llm, model: lightModel(parent), background: parent.background, browse: b,
	}
	s.settings.ToolLayer, s.settings.Effort = false, contracts.EffortLow
	why := e.look(ctx, s)
	saved := context.WithoutCancel(ctx)
	for i, h := range b.shots {
		select {
		case <-h.done:
			continue
		default:
		}
		e.giveUp(saved, b, h, cmp.Or(b.missed[i+1], b.earlier[i+1], why,
			"the helper ran out of steps before it found this screen"))
	}
	return s.tally.cost
}

/*
giveUp marks a picture as not taken. One that was only taken again keeps
the picture it has.
*/
func (e *Engine) giveUp(ctx context.Context, b *browsing, h *shot, why string) {
	defer h.settle()
	h.row.Status, h.row.Failure = products.StatusFailed, &why
	if b.replay != nil {
		return
	}
	row, err := e.Services.Products.Captures.Fail(ctx, h.row, why)
	unsaved(ctx, "capture_save_failed", err)
	if err == nil {
		h.row = row
	}
}

/*
look opens the helper's run and its browser, has the first model take
the pictures and a second one try those it missed, and closes both. It
returns why nothing could be done, empty when it could.
*/
func (e *Engine) look(ctx context.Context, s *session) string {
	b := s.browse
	s.question = "Screenshots of " + b.conn.Name
	if b.video != nil {
		s.question = "A video of " + b.conn.Name
	}
	err := e.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		var err error
		s.run, err = e.startRun(ctx, models.New(tx), s)
		return err
	})
	if err != nil {
		unsaved(ctx, "run_save_failed", err)
		return "the helper could not start"
	}
	status, why := "done", ""
	if err := e.openWindow(ctx, s); err != nil {
		s.failure, status, why = err, "failed", "the browser could not open the product: "+plainBrowser(err)
		b.unopened = why
	} else if !e.again(ctx, s) {
		status = e.takeAll(ctx, s)
	}
	saved := context.WithoutCancel(ctx)
	e.closeWindow(saved, s)
	saveErr := e.DB.Transaction(saved, func(ctx context.Context, tx *database.Tx) error {
		if err := e.finishRun(ctx, models.New(tx), s, status); err != nil {
			return err
		}
		return addSpend(ctx, tx, e, s)
	})
	unsaved(saved, "run_save_failed", saveErr)
	return why
}

/*
takeAll has the pictures taken: by the browsing model first, then once
more by the second model for the ones it could not find.
*/
func (e *Engine) takeAll(ctx context.Context, s *session) string {
	b := s.browse
	if b.video != nil {
		return e.tryAll(ctx, s)
	}
	if s.finished() {
		return "done"
	}
	second := secondBrowserModel(s)
	status := e.pass(ctx, s)
	if second != "" && len(b.missed) > 0 {
		b.earlier, b.missed = b.missed, map[int]string{}
	}
	if s.finished() || ctx.Err() != nil {
		return status
	}
	s.model = cmp.Or(second, s.model)
	s.toolCalls, s.failure = 0, nil
	return e.pass(ctx, s)
}

/*
pass runs one model over the pictures still to take.
*/
func (e *Engine) pass(ctx context.Context, s *session) string {
	question, err := e.browseQuestion(ctx, s)
	if err != nil {
		s.failure = err
		return "failed"
	}
	s.question = question
	_, status := e.converse(ctx, s)
	return status
}

/*
openWindow opens the browser where the last visit left it signed in, or
on the sign-in page.
*/
func (e *Engine) openWindow(ctx context.Context, s *session) error {
	b, p := s.browse, e.Services.Products
	var err error
	if b.secrets, err = products.OpenSecrets(ctx, p.Keys, b.conn); err != nil {
		return err
	}
	stored, err := products.OpenSession(ctx, p.Keys, b.conn)
	if err != nil {
		return err
	}
	height := windowHeight
	if b.video != nil {
		height = film.FilmedHeight
	}
	b.window, err = p.Browser.Open(ctx, browser.Options{
		Hosts: products.Hosts(b.conn), Width: windowWidth, Height: height, Scale: windowScale,
	})
	if err != nil {
		return err
	}
	b.signing = b.conn.Username != nil || b.secrets.Password != ""
	start := b.conn.Address
	if !b.signing {
		b.restrict()
	} else if len(stored.Cookies) == 0 && len(stored.Local) == 0 {
		start = cmp.Or(deref(b.conn.SignInAddress), start)
	}
	if err := b.window.Restore(ctx, stored); err != nil {
		return err
	}
	b.trail = []products.Step{{Do: "open", Address: start}}
	return b.window.Goto(ctx, start)
}

/*
closeWindow closes the browser and records the time it was open, which
the workspace pays for when the browser is a hosted one. For a video it
pays for the models and the voice alone.
*/
func (e *Engine) closeWindow(ctx context.Context, s *session) {
	w := s.browse.window
	if w == nil {
		return
	}
	service, used := w.Billed()
	w.Close(ctx)
	s.browse.window = nil
	if service != browser.ServiceCloudflare || s.browse.forVideo() {
		return
	}
	e.record(ctx, s, step{
		kind: enums.AIRunStepKindToolCall, name: "browser", started: e.Clock.Now().Add(-used), provider: service,
		cost: e.Services.Products.HourMicros * used.Milliseconds() / time.Hour.Milliseconds(),
	})
}

/*
browseQuestion is what a helper is asked: the product, the pictures
still to take and the page it is on.
*/
func (e *Engine) browseQuestion(ctx context.Context, s *session) (string, error) {
	b := s.browse
	var list strings.Builder
	for _, n := range b.left() {
		a := b.asks[n-1]
		fmt.Fprintf(&list, "%d. %s\n", n, strings.TrimSpace(a.Shows))
		if a.Mark != "" {
			fmt.Fprintf(&list, "   Mark: %s\n", a.Mark)
		}
	}
	signIn := "You are not signing in: the product has no test account, so take what it shows to anyone."
	if b.signing {
		signIn = "You may need to sign in first, with the test account the product's own team made for you. Type " +
			"{{username}} for the username"
		if b.secrets.Password != "" {
			signIn += ", {{password}} for the password, which is filled in for you and never shown"
		}
		if b.secrets.AuthenticatorKey != "" {
			signIn += " and {{code}} for the code from the authenticator app"
		}
		signIn += ". Many products ask for the username first and the password on the next page. Once you are in, or " +
			"if you already are, call finish_sign_in."
	}
	if b.onlySignIn {
		list.WriteString("None. This visit only tests the sign-in: call finish_sign_in once you are in. If the " +
			"product refuses the account, call skip_screenshot with number 0 and what it said.")
	}
	page, err := e.page(ctx, s, 0)
	if err != nil {
		return "", err
	}
	if b.video != nil {
		return b.rehearseQuestion(signIn, page), nil
	}
	return prompts.Task(taskBrowseQuestion, prompts.Vars{
		"product": b.conn.Name, "address": b.conn.Address, "sign_in": signIn,
		"instructions": cmp.Or(strings.TrimSpace(b.conn.Instructions), "None."),
		"guidance":     cmp.Or(b.guidance, "None."), "screenshots": strings.TrimSpace(list.String()), "page": page,
	}), nil
}

/*
elementNumbers are the numbers the page's elements are named by.
*/
var elementNumbers = regexp.MustCompile(`\[\d+\]`)

/*
page is the page the browser is on, as the helper reads it.
*/
func (e *Engine) page(ctx context.Context, s *session, under int) (string, error) {
	b := s.browse
	view, err := b.window.Read(ctx, under)
	if err != nil {
		return "", err
	}
	b.address, b.title = view.URL, view.Title
	if under == 0 {
		b.reading = elementNumbers.ReplaceAllString(view.URL+view.Outline, "")
	}
	var out strings.Builder
	fmt.Fprintf(&out, "Page: %s\nAddress: %s\n", untrusted(view.Title), view.URL)
	for _, note := range view.Notes {
		out.WriteString("Note: " + untrusted(note) + "\n")
	}
	out.WriteString(untrusted("\n" + view.Outline + "\n"))
	return out.String(), nil
}

/*
plainBrowser says a browser's error without the words meant for a log.
*/
func plainBrowser(err error) string {
	switch {
	case errors.Is(err, browser.ErrNavigation):
		return "its address did not open"
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return "it took too long"
	case errors.Is(err, browser.ErrClosed):
		return "the browser closed"
	}
	return strings.TrimPrefix(err.Error(), "browser: ")
}

/*
finished reports whether a helper has nothing left to do, so no model
call is spent on saying so.
*/
func (s *session) finished() bool {
	b := s.browse
	if b == nil {
		return s.recorded()
	}
	if b.video != nil {
		return b.video.over()
	}
	if b.onlySignIn {
		return !b.signing || b.refused != ""
	}
	return len(b.left()) == 0
}

/*
Pages a helper has read stay in its conversation, so the provider's
cache holds from step to step. Past maxPagesKept bytes of them all but
the newest are dropped at once, which costs the cache one time.
*/
const (
	maxPagesKept = 240 << 10
	pagesNewest  = 2
)

/*
forgetPages drops the text of old pages once a helper's conversation
holds too much of it.
*/
func (s *session) forgetPages(messages []contracts.ChatMessage) {
	if s.browse == nil {
		return
	}
	size, pages := 0, []int{}
	for i, m := range messages {
		if m.ToolCallID == "" || len(m.Parts) == 0 || len(m.Parts[0].Text) < 1<<10 {
			continue
		}
		size += len(m.Parts[0].Text)
		pages = append(pages, i)
	}
	if size <= maxPagesKept || len(pages) <= pagesNewest {
		return
	}
	for _, i := range pages[:len(pages)-pagesNewest] {
		text := messages[i].Parts[0].Text
		messages[i].Parts = textParts(text[:strings.IndexByte(text+"\n", '\n')] + "\n(An older page, dropped.)")
	}
}

/*
committing are the words a button that changes something starts with. In
a dialog they mean the change happens now.
*/
func committing() []string {
	return []string{
		"save", "create", "add", "submit", "send", "delete", "remove", "confirm", "yes", "ok", "invite", "pay", "buy",
		"upgrade", "publish", "apply", "archive", "disable", "enable", "update", "do it", "continue", "discard",
	}
}

/*
leaving are the names of what ends the session.
*/
func leaving() []string {
	return []string{"log out", "logout", "sign out", "signout"}
}

/*
restrict limits what the signed-in helper may do: only look, or change
the test account where an admin allows it.
*/
func (b *browsing) restrict() {
	b.signing = false
	if b.conn.AllowChanges {
		b.window.Careful()
		return
	}
	b.window.ReadOnly()
}

/*
risky are the words a button starts with that deletes, pays, or reaches
other people, which no helper may click.
*/
func risky() []string {
	return []string{
		"delete", "erase", "invite", "send", "pay", "buy", "purchase", "upgrade", "subscribe", "disconnect", "transfer",
	}
}

/*
commits reports whether clicking an element saves something, going by
the words on it.
*/
func (b *browsing) commits(t browser.Target, label string) bool {
	name := strings.ToLower(strings.TrimSpace(cmp.Or(label, t.Name)))
	return b.conn.AllowChanges && (t.Toggles() || slices.ContainsFunc(committing(), func(w string) bool {
		return name == w || strings.HasPrefix(name, w+" ")
	}))
}

/*
refuseClick says why a signed-in helper may not click an element, nil
when it may.
*/
func (b *browsing) refuseClick(ctx context.Context, ref int) error {
	if b.signing {
		return nil
	}
	target, _ := b.window.TargetOf(ref)
	name := strings.ToLower(strings.TrimSpace(target.Name))
	if slices.ContainsFunc(leaving(), func(w string) bool { return strings.Contains(name, w) }) {
		return fmt.Errorf("%w: that signs out; leave it alone", errBadArguments)
	}
	starts := func(w string) bool { return name == w || strings.HasPrefix(name, w+" ") }
	if b.conn.AllowChanges {
		if slices.ContainsFunc(risky(), starts) {
			return fmt.Errorf("%w: you never delete, pay, send or invite, even in this account", errBadArguments)
		}
		return nil
	}
	if target.Toggles() {
		return fmt.Errorf("%w: that changes a setting; you only look", errBadArguments)
	}
	facts, err := b.window.Facts(ctx, ref)
	if err != nil {
		return err
	}
	commits := facts.InDialog && slices.ContainsFunc(committing(), starts)
	if facts.Submits || commits {
		return fmt.Errorf("%w: that would save or change something in the product; you only look. Take the picture "+
			"with it on screen instead", errBadArguments)
	}
	return nil
}
