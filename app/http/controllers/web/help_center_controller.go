/*
|--------------------------------------------------------------------------
| Help Center Controller
|--------------------------------------------------------------------------
|
| The public help center under the app's /hc/{center} path, or on its
| own subdomain of the help domain: its home, collections, articles,
| search and the Markdown twin of every article. Pages read the
| workspace's published articles; the sample help center answers only
| where no real one exists, as a demo. A help center or page that does
| not exist answers with the help center's own not found page, never
| with anything that reveals what else exists.
|
| The plain forms on articles post here too. With nothing stored yet,
| they send the visitor back to the page they came from in its answered
| state, so the pages can be tried end to end without scripts.
|
*/

package web

import (
	"errors"
	"strings"

	"github.com/dimmihq/dimmi/framework/clock"
	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/i18n"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/view"
	"github.com/dimmihq/dimmi/framework/view/vite"

	"github.com/dimmihq/dimmi/app/actions/changelog"
	"github.com/dimmihq/dimmi/app/actions/feedback"
	"github.com/dimmihq/dimmi/app/actions/helpcenters"
	"github.com/dimmihq/dimmi/app/actions/identity"
	"github.com/dimmihq/dimmi/app/support/helpsample"
	"github.com/dimmihq/dimmi/resources/views/helpcenter"
)

/*
PortalEntry and PortalStyles are the source paths of the public portal's
script and stylesheet. The stylesheet is linked on its own, ahead of the
script, so pages paint styled.
*/
const (
	PortalEntry  = "resources/js/portal/portal.ts"
	PortalStyles = "resources/js/portal/portal.css"
)

/*
HelpCenterController serves the public help center's pages. Assets
serves the images they show; Readers signs readers in through the
team's product. Changelog reads the help center's published changelog
and Subscribers takes the people who want to hear about it. Board is
the board of feature requests. AppURL is where the messenger's loader
and API answer, which a help center on its own host loads across.
Ratings keeps readers' answers about articles, and Passes signs readers
in to the messenger on the help center's pages. Analytics counts views
and searches, and Addresses names the help center's canonical address.
Lang holds the words of the pages in every language.
Clock says how long ago an article changed. Cards draws the pictures
shared articles show. Themes holds the themes
teams publish, IDs reads their public ids, and FormKey signs the
anti-forgery tokens of the pages' forms.
*/
type HelpCenterController struct {
	Library     *helpsample.Library
	Public      *helpcenters.Public
	Readers     *helpcenters.Readers
	Changelog   *changelog.Public
	Subscribers *changelog.Subscribers
	Board       *feedback.Posts
	Assets      fhttp.Handler
	Vite        *vite.Bundle
	Errors      fhttp.Errors
	AppURL      string
	Ratings     *helpcenters.Ratings
	Passes      *identity.Passes
	Analytics   *helpcenters.Analytics
	Addresses   helpcenters.Addresses
	Lang        *i18n.Translator
	Clock       clock.Clock
	Cards       *SocialCards
	Themes      *helpcenters.Themes
	IDs         *ids.Registry
	FormKey     []byte
}

/*
withMessenger has the page load the help center's messenger, if it
shows one, from the app's own address.
*/
func (c *HelpCenterController) withMessenger(center *helpcenter.Center, snap helpcenters.Snapshot) {
	if snap.Messenger.ID == "" {
		return
	}
	center.Messenger, center.MessengerAI = snap.Messenger.ID, snap.Messenger.AI
	center.MessengerIdentity = center.Base + "/messenger-identity"
	center.MessengerSrc = strings.TrimSuffix(c.AppURL, "/") + "/widget/v1/loader.js"
}

/*
Home shows the help center's front page.
*/
func (c *HelpCenterController) Home(w fhttp.ResponseWriter, r *fhttp.Request) {
	center, lib, ok := c.site(w, r)
	if !ok {
		return
	}
	if s, isSite := lib.(*site); isSite {
		h := s.snap.HelpCenter
		if readingLocale(r.Context()) == "" {
			if wants := preferredLocale(r, h); wants != h.Locale {
				w.Header().Set("Location", center.Base+"/"+wants)
				w.Header().Set("Vary", "Accept-Language, Cookie")
				w.WriteHeader(fhttp.StatusFound)
				return
			}
		}
		localize(&center, s.snap, s.at, indexed(samePage("/")))
	}

	c.respond(w, r, fhttp.StatusOK, helpcenter.Home(
		center, lib.Collections(), lib.Popular(), lib.Updates(3),
	))
}

/*
Collection shows a collection and its articles.
*/
func (c *HelpCenterController) Collection(w fhttp.ResponseWriter, r *fhttp.Request) {
	center, lib, ok := c.site(w, r)
	if !ok {
		return
	}

	col, trail, found := lib.Collection(r.PathValue("slug"))
	if !found {
		c.missing(w, r, center, lib)

		return
	}
	if s, isSite := lib.(*site); isSite {
		localize(&center, s.snap, s.at, indexed(s.collectionIn(r.PathValue("slug"))))
	}

	c.respond(w, r, fhttp.StatusOK, helpcenter.CollectionPage(center, lib.Collections(), col, trail))
}

/*
Article shows an article, or its Markdown when the path ends in .md.
*/
func (c *HelpCenterController) Article(w fhttp.ResponseWriter, r *fhttp.Request) {
	center, lib, ok := c.site(w, r)
	if !ok {
		return
	}

	slug, markdown := strings.CutSuffix(r.PathValue("slug"), ".md")

	article, found, err := lib.Article(center, slug)
	if err != nil {
		c.Errors.Render(w, r, err)

		return
	}

	if !found {
		c.missing(w, r, center, lib)

		return
	}

	if article.NoIndex {
		w.Header().Set("X-Robots-Tag", "noindex")
	}

	if markdown {
		source, _ := lib.Markdown(slug)
		writeMarkdown(w, "# "+article.Title+"\n\n> "+article.Description+"\n\n"+markdownHere(r, source))

		return
	}

	if s, isSite := lib.(*site); isSite && !markdown {
		page := indexed(s.articleIn(slug))
		if article.NoIndex {
			page.alternates = false
		}
		localize(&center, s.snap, s.at, page)
	}
	query := r.URL.Query()
	helpful := helpcenter.Helpful{
		Answer: query.Get("helpful"), Commented: query.Has("commented"), Limited: query.Has("limited"),
	}
	c.countView(r, lib, slug)
	if c.Clock != nil {
		article.Age = center.Ago(article.Updated, c.Clock.Now())
	}
	page := helpcenter.ArticlePage(center, lib.Collections(), article, helpful)
	c.respond(w, r, fhttp.StatusOK, page)
}

/*
Search shows the articles matching the query.
*/
func (c *HelpCenterController) Search(w fhttp.ResponseWriter, r *fhttp.Request) {
	center, lib, ok := c.site(w, r)
	if !ok {
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	results := lib.Search(query)
	c.countSearch(r, lib, query, len(results))
	page := helpcenter.SearchPage(center, lib.Collections(), query, results)
	c.respond(w, r, fhttp.StatusOK, page)
}

/*
Asset serves an image the sample help center's pages show, from the
handler of the sample's files.
*/
func (c *HelpCenterController) Asset(w fhttp.ResponseWriter, r *fhttp.Request) {
	if _, ok := c.center(w, r); !ok {
		return
	}

	file := r.Clone(r.Context())
	file.URL.Path = "/" + r.PathValue("file")
	c.Assets.ServeHTTP(w, file)
}

/*
NotFound answers a path the help center has nothing at.
*/
func (c *HelpCenterController) NotFound(w fhttp.ResponseWriter, r *fhttp.Request) {
	center, lib, ok := c.site(w, r)
	if !ok {
		return
	}

	c.missing(w, r, center, lib)
}

/*
missing answers with the help center's not found page.
*/
func (c *HelpCenterController) missing(w fhttp.ResponseWriter, r *fhttp.Request, center helpcenter.Center,
	lib HelpLibrary,
) {
	if s, ok := lib.(*site); ok {
		h := s.snap.HelpCenter
		rest := prefixOf(h, s.snap.Locale) + strings.TrimPrefix(r.URL.Path, "/hc/"+r.PathValue("center"))
		if to, found := c.Public.Redirect(r.Context(), h, rest); found {
			w.Header().Set("Location", redirectTarget(s.at.base, to))
			w.WriteHeader(fhttp.StatusMovedPermanently)
			return
		}
	}
	if s, ok := lib.(*site); ok {
		localize(&center, s.snap, s.at, unindexed(func(string) (string, bool) { return "/", false }))
	}
	page := helpcenter.NotFoundPage(center, lib.Collections(), lib.Popular())
	c.respond(w, r, fhttp.StatusNotFound, page)
}

/*
site finds the help center the request names and what its pages read:
a real help center when one answers the name, else the sample's demo.
*/
func (c *HelpCenterController) site(w fhttp.ResponseWriter, r *fhttp.Request,
) (helpcenter.Center, HelpLibrary, bool) {
	slug, base := r.PathValue("center"), baseOf(r)
	if c.Public != nil {
		snap, err := c.Public.LoadIn(r.Context(), slug, readingLocale(r.Context()))
		if err == nil {
			return c.publicSite(w, r, snap, base)
		}
		if !errors.Is(err, helpcenters.ErrNoHelpCenter) {
			c.Errors.Render(w, r, err)
			return helpcenter.Center{}, nil, false
		}
	}
	center, ok := c.center(w, r)
	return center, c.Library, ok
}

/*
publicSite serves a real help center in the language the path names,
after sending a reader of a language it does not offer elsewhere.
*/
func (c *HelpCenterController) publicSite(w fhttp.ResponseWriter, r *fhttp.Request, snap helpcenters.Snapshot,
	base string,
) (helpcenter.Center, HelpLibrary, bool) {
	if c.localeAnswered(w, r, snap.HelpCenter, base) {
		return helpcenter.Center{}, nil, false
	}
	keepLanguage(w, r, snap.HelpCenter, base)
	return c.realSite(w, r, snap, base)
}

/*
origin is the scheme and host the reader's browser shows.
*/
func origin(r *fhttp.Request) string {
	if at, ok := folderOf(r.Context()); ok {
		return at.Origin
	}
	if r.TLS != nil {
		return "https://" + r.Host
	}
	return "http://" + r.Host
}

/*
center finds the portal the path names, served on the request's host,
with the visitor when they signed in. An unknown portal gets a bare not
found, since there is no portal to dress the page in.
*/
func (c *HelpCenterController) center(w fhttp.ResponseWriter, r *fhttp.Request) (helpcenter.Center, bool) {
	slug := r.PathValue("center")

	center, ok := c.Library.Center(slug, "/hc/"+slug)
	center.Lang = c.Lang
	if !ok {
		w.WriteHeader(fhttp.StatusNotFound)

		return center, false
	}

	center.Origin = "http://" + r.Host
	if r.TLS != nil {
		center.Origin = "https://" + r.Host
	}

	center.Theming.FormToken = c.formToken(r)
	center.Theming.Assets = c.styles()
	if theme, err := c.Themes.Default(); err == nil {
		center.Theming.Theme = theme
	}
	if cookie, err := r.Cookie(visitorCookie); err == nil && cookie.Value == "1" {
		visitor := helpsample.Visitor()
		center.Visitor = &visitor
	}

	return center, true
}

func (c *HelpCenterController) styles() view.Component {
	return c.Vite.Tags(PortalStyles, PortalEntry)
}

func (c *HelpCenterController) respond(w fhttp.ResponseWriter, r *fhttp.Request, status int, page view.Component) {
	if w.Header().Get("Cache-Control") == "" {
		w.Header().Set("Cache-Control", "no-cache")
		if _, folder := folderOf(r.Context()); folder {
			w.Header().Set("Cache-Control", "private, no-cache")
		}
	}

	if err := view.Respond(w, r, status, underFolder(r, page)); err != nil {
		c.Errors.Render(w, r, err)
	}
}

/*
writeMarkdown sends a page's Markdown twin.
*/
func writeMarkdown(w fhttp.ResponseWriter, source string) {
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(fhttp.StatusOK)
	_, _ = w.Write([]byte(source))
}

/*
back sends the visitor to a page after a form, so reloading it never
posts the form again.
*/
func back(w fhttp.ResponseWriter, to string) {
	w.Header().Set("Location", to)
	w.WriteHeader(fhttp.StatusSeeOther)
}

/*
redirectTarget is where a help center redirect sends the reader. A path
is a page of the help center, kept under its base however many slashes
or backslashes it starts with, so it never reads as another host; a
full address is followed as written.
*/
func redirectTarget(base, to string) string {
	page := strings.TrimLeft(to, "/\\")
	if page == to {
		return to
	}

	return base + "/" + page
}
