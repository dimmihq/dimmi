/*
|--------------------------------------------------------------------------
| Stopping Feature Request Updates
|--------------------------------------------------------------------------
|
| The link in every feature request mail, answered without signing in.
| Opening it shows the page that asks; a POST stops the mails, from the
| page's button or a mail app's one-click unsubscribe as RFC 8058
| describes, which carries no cookie and no form token: the link's own
| hash is what proves it came from the mail.
|
*/

package web

import (
	"errors"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/feedback"
	views "github.com/dimmihq/dimmi/resources/views/changelog"
)

/*
FeedbackUpdates opens the page that stops feature request updates.
*/
func (c PortalController) FeedbackUpdates(w fhttp.ResponseWriter, r *fhttp.Request) {
	s, link, ok := c.updatesLink(w, r)
	if !ok {
		return
	}
	email, err := c.Board.CheckUpdatesLink(r.Context(), link)
	page := views.Subscription{Email: email, Action: pathHere(r)}
	if page.Invalid, err = linkInvalid(err); err != nil {
		c.Errors.Render(w, r, err)
		return
	}
	c.updatesPage(w, r, s, page)
}

/*
StopFeedbackUpdates stops feature request updates, from the page's
button or a mail app's one-click unsubscribe.
*/
func (c PortalController) StopFeedbackUpdates(w fhttp.ResponseWriter, r *fhttp.Request) {
	r.Body = fhttp.MaxBytesReader(w, r.Body, maxFormBytes)
	s, link, ok := c.updatesLink(w, r)
	if !ok {
		return
	}
	source := "link"
	if r.PostFormValue("List-Unsubscribe") == "One-Click" {
		source = "one_click"
	}
	email, err := c.Board.StopUpdates(r.Context(), link, source)
	page := views.Subscription{Email: email, Action: pathHere(r), Done: true}
	if page.Invalid, err = linkInvalid(err); err != nil {
		c.Errors.Render(w, r, err)
		return
	}
	c.updatesPage(w, r, s, page)
}

/*
updatesLink reads the link the request came by, answering not found
when it names no real help center or contact.
*/
func (c PortalController) updatesLink(w fhttp.ResponseWriter, r *fhttp.Request,
) (liveSite, feedback.UpdatesLinkRequest, bool) {
	s, live, ok := c.live(w, r)
	if !ok {
		return s, feedback.UpdatesLinkRequest{}, false
	}
	contact, err := ids.Parse(r.PathValue("contact"))
	if !live || err != nil || c.Board == nil {
		c.NotFound(w, r)
		return s, feedback.UpdatesLinkRequest{}, false
	}
	return s, feedback.UpdatesLinkRequest{Center: s.help, Contact: contact, Token: r.PathValue("token")}, true
}

/*
linkInvalid says whether the error is only a link that no longer works,
returning any other error.
*/
func linkInvalid(err error) (bool, error) {
	if errors.Is(err, feedback.ErrUpdatesLinkInvalid) {
		return true, nil
	}
	return false, err
}

/*
updatesPage answers with the page, with not found when the link no
longer works.
*/
func (c PortalController) updatesPage(w fhttp.ResponseWriter, r *fhttp.Request, s liveSite, page views.Subscription) {
	status := fhttp.StatusOK
	if page.Invalid {
		status = fhttp.StatusNotFound
	}
	w.Header().Set("Cache-Control", "private, no-store")
	c.respond(w, r, status, views.FeedbackUpdatesPage(s.center, page))
}
