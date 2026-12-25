package helpcenters_test

import (
	"bytes"
	"io"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/httpclient/httpclienttest"
	"github.com/dimmihq/dimmi/framework/tenancy"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/actions/helpcenters"
	appmail "github.com/dimmihq/dimmi/app/mail"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/tests"
)

/*
siteFolder is where the tests' team site serves the help center.
*/
const siteFolder = "https://acme.test/help"

/*
checkFolders runs the checks of every folder due, as the queue would.
*/
func (c center) checkFolders(t *testing.T) {
	t.Helper()
	app := c.d.TC.App
	due, err := models.New(app.DB).ListHelpCenterSubfoldersDue(t.Context(), models.ListHelpCenterSubfoldersDueParams{
		DueAt: c.d.TC.Clock.Now().Add(time.Hour), RowLimit: 100,
	})
	require.NoError(t, err)
	for _, d := range due {
		if d.WorkspaceID == c.d.TC.Workspace.Workspace.ID {
			require.NoError(t, app.Actions.HelpSubfolders.Handle(t.Context(), d.WorkspaceID, d.ID))
		}
	}
}

/*
forwards is a team's site that forwards what it is asked for to the help
center, path and all.
*/
func (c center) forwards() fhttp.Handler {
	return fhttp.HandlerFunc(func(w fhttp.ResponseWriter, r *fhttp.Request) {
		res := c.d.TC.Client().Send(r.Method, c.address(r.URL.Path), nil)
		w.WriteHeader(res.Status)
		_, _ = io.Copy(w, bytes.NewReader(res.Body))
	})
}

/*
inFolder has the help center answer in the folder of a team's site that
forwards it, once checked.
*/
func (c center) inFolder(t *testing.T) string {
	t.Helper()
	folder := "/api/v1/help-centers/" + c.id + "/subfolder"
	httpclienttest.New(c.d.TC.App.HTTP).PreventStrayRequests().Serve("GET "+siteFolder+"/*", c.forwards())
	c.d.Owner.PatchJSON(folder, testkit.JSON{"url": siteFolder}).AssertOK()
	c.checkFolders(t)
	c.d.Owner.GetJSON(folder).AssertOK().AssertJSONPath("data.status", "verified").
		AssertJSONPath("data.failure_reason", nil)
	return folder
}

/*
folderPage opens a page the way the team's site passes it on for a
reader at the address.
*/
func (c center) folderPage(path string, cookies ...*fhttp.Cookie) *testkit.Response {
	client := c.d.TC.Client().WithHeader("Accept", "text/html")
	for _, cookie := range cookies {
		client = client.WithCookie(cookie)
	}
	return client.Send("GET", c.address("/help"+path), nil)
}

/*
folderForm posts a form of the help center from its page in the folder.
*/
func (c center) folderForm(path, reader string, values url.Values) *testkit.Response {
	page := string(c.folderPage("/search").AssertOK().Body)
	_, after, _ := strings.Cut(page, `<meta name="form-token" content="`)
	token, _, _ := strings.Cut(after, `"`)
	return c.d.TC.Client().WithHeader("X-Form-Token", token).WithHeader("X-Reader-IP", reader).
		WithHeader("Sec-Fetch-Site", "same-origin").WithHeader("Accept", "text/html").
		WithHeader("Content-Type", "application/x-www-form-urlencoded").
		Send("POST", c.address("/help"+path), values.Encode())
}

func TestHelpCenterSubfolders(t *testing.T) {
	t.Parallel()

	t.Run("takes a folder of the team's own site and refuses anything else", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		folder := "/api/v1/help-centers/" + c.id + "/subfolder"
		c.d.Owner.GetJSON(folder).AssertOK().AssertJSONPath("data", nil)
		for address, code := range map[string]string{
			"acme.test": "subfolder_invalid", "https://acme.test/": "subfolder_invalid", "localhost/help": "subfolder_invalid",
			"acme.test/Help Me": "subfolder_path_invalid", "acme.test/a/b/c/d": "subfolder_path_invalid",
			"acme.test/help?x=1": "subfolder_path_invalid", "acme.test/articles": "subfolder_reserved",
			"acme.test/fr": "subfolder_reserved",
		} {
			c.d.Owner.PatchJSON(folder, testkit.JSON{"url": address}).
				AssertStatus(fhttp.StatusUnprocessableEntity).AssertJSONPath("code", code)
		}
		res := c.d.Owner.PatchJSON(folder, testkit.JSON{"url": "https://Acme.test/support/help/"}).AssertOK().
			AssertJSONPath("data.url", "https://acme.test/support/help").AssertJSONPath("data.status", "pending").
			AssertJSONPath("data.path", "/support/help")
		assert.True(t, strings.HasSuffix(res.String("data.forward_to"), c.link("/support/help")))
		c.d.Owner.PatchJSON(folder, testkit.JSON{"url": siteFolder}).
			AssertStatus(fhttp.StatusConflict).AssertJSONPath("code", "subfolder_exists")
		c.d.Owner.Delete(folder).AssertNoContent()
		c.d.Owner.Delete(folder).AssertNotFound()
	})

	t.Run("names the folder in every link once the site forwards it, and not before", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		c.published(t, testkit.JSON{"title": "Export data", "body_markdown": "Use the export button."})
		folder := "/api/v1/help-centers/" + c.id + "/subfolder"
		site := httpclienttest.New(c.d.TC.App.HTTP).PreventStrayRequests().
			StubSequence("GET "+siteFolder+"/*", httpclient.Response{Status: fhttp.StatusNotFound},
				httpclient.Response{Status: fhttp.StatusMovedPermanently}, httpclient.Response{Status: fhttp.StatusOK})
		c.d.Owner.PatchJSON(folder, testkit.JSON{"url": siteFolder}).AssertOK()

		for _, reason := range []string{"status 404", "redirects instead", "page of your own site"} {
			c.d.Owner.PostJSON(folder+"/checks", nil).AssertOK()
			c.checkFolders(t)
			res := c.d.Owner.GetJSON(folder).AssertOK().AssertJSONPath("data.status", "pending")
			assert.Contains(t, res.String("data.failure_reason"), reason)
		}
		preview := string(c.folderPage("").AssertOK().Body)
		assert.Contains(t, preview, `href="/help/articles/export-data"`, "the team can look before switching")
		assert.Equal(t, "private, no-cache", c.folderPage("").Header.Get("Cache-Control"))
		assert.NotContains(t, preview, `rel="canonical" href="https://acme.test`)

		site.Serve("GET "+siteFolder+"/*", c.forwards())
		c.d.Owner.PostJSON(folder+"/checks", nil).AssertOK()
		c.checkFolders(t)
		c.d.Owner.GetJSON("/api/v1/help-centers/"+c.id).AssertOK().
			AssertJSONPath("data.url", siteFolder).AssertJSONPath("data.subfolder_url", siteFolder)

		canonical := `rel="canonical" href="` + siteFolder + `/articles/export-data"`
		assert.Contains(t, string(c.folderPage("/articles/export-data").AssertOK().Body), canonical)
		assert.Contains(t, string(c.page("/articles/export-data").AssertOK().Body), canonical)
		sitemap := string(c.folderPage("/sitemap.xml").AssertOK().Body)
		assert.Contains(t, sitemap, "<loc>"+siteFolder+"/articles/export-data")
		c.folderPage("er/articles/export-data").AssertNotFound()

		c.d.Owner.Delete(folder).AssertNoContent()
		c.d.Owner.GetJSON("/api/v1/help-centers/"+c.id).AssertOK().AssertJSONPath("data.subfolder_url", nil)
	})

	t.Run("never verifies a folder its site forwards to another help center", func(t *testing.T) {
		t.Parallel()
		owner, other := newCenter(t), newCenter(t)
		owner.inFolder(t)
		folder := "/api/v1/help-centers/" + other.id + "/subfolder"
		httpclienttest.New(other.d.TC.App.HTTP).PreventStrayRequests().Serve("GET "+siteFolder+"/*", owner.forwards())
		other.d.Owner.PatchJSON(folder, testkit.JSON{"url": siteFolder}).AssertOK()
		other.checkFolders(t)
		other.d.Owner.GetJSON(folder).AssertOK().AssertJSONPath("data.status", "pending")
	})

	t.Run("loads every file and picture from under the folder", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		c.inFolder(t)
		c.published(t, testkit.JSON{"title": "Export data", "body_markdown": "![A chart](/help-images/chart.png)\n\n" +
			`::embed[Export]{src="/help-videos/0198f0a2-7c11-7a34-9d52-3f1c2b7a9e10.mp4"}`})
		res := c.folderPage("/articles/export-data").AssertOK()
		body := string(res.Body)
		assert.Contains(t, body, `src="/help/help-images/chart.png"`)
		assert.Contains(t, body, `src="/help/help-videos/0198f0a2-7c11-7a34-9d52-3f1c2b7a9e10.mp4"`)
		assert.NotContains(t, body, `="/build/`)
		assert.NotContains(t, body, `="/hc/`)
		assert.Contains(t, string(c.folderPage("/articles/export-data.md").AssertOK().Body), siteFolder+"/help-images/")
		assert.Contains(t, string(c.folderPage("/articles/export-data.md").AssertOK().Body), siteFolder+"/help-videos/")
		link := assetLink.FindStringSubmatch(body)
		if link != nil {
			assert.True(t, strings.HasPrefix(link[1], "/help/theme-assets/"), link[1])
		}
	})

	t.Run("runs a team's theme scripts only where the help center has its own host", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		c.inFolder(t)
		theme := c.upload(map[string]string{
			"theme.json":            `{"api_version": 1, "name": "Acme", "version": "1.0.0"}`,
			"templates/home.liquid": `<h1 class="acme-hero">Hi</h1>{{ 'app.js' | asset_url | script_tag }}`,
			"assets/app.js":         "console.log(1)",
		}).AssertCreated().String("data.id")
		c.d.Owner.PatchJSON("/api/v1/help-centers/"+c.id+"/live-theme", testkit.JSON{"theme_id": theme}).AssertOK()

		res := c.folderPage("").AssertOK()
		home := string(res.Body)
		assert.Contains(t, home, "acme-hero")
		assert.Equal(t, c.hosted(), strings.Contains(home, `<script src="/help/theme-assets/`), home)
		if policy := res.Header.Get("Content-Security-Policy"); !c.hosted() && policy != "" {
			assert.Contains(t, policy, "form-action "+siteFolder+"/")
		}
	})

	t.Run("answers AI assistants and draws link pictures in the folder", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		c.published(t, testkit.JSON{"title": "Export data", "body_markdown": "Open Settings."})
		c.inFolder(t)

		page := string(c.folderPage("/articles/export-data").AssertOK().Body)
		assert.Contains(t, page, siteFolder+"/articles/export-data/social.png")
		assert.Contains(t, page, siteFolder+"/mcp")
		c.folderPage("/articles/export-data/social.png").AssertOK().AssertHeader("Content-Type", "image/png")

		res := c.d.TC.Client().WithHeader("Accept", "application/json, text/event-stream").
			PostJSON(c.address("/help/mcp"), testkit.JSON{
				"jsonrpc": "2.0", "id": 1, "method": "tools/call",
				"params": testkit.JSON{"name": "fetch", "arguments": testkit.JSON{"id": "export-data"}},
			}).AssertOK()
		assert.Contains(t, string(res.Body), siteFolder+"/articles/export-data")
	})

	t.Run("signs a reader in and keeps them in the folder", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		c.proPage(t)
		c.customer(t, "user_ada", "ada@example.com")
		c.inFolder(t)
		c.d.Owner.PatchJSON("/api/v1/help-centers/"+c.id, testkit.JSON{"settings": testkit.JSON{
			"login_url": "https://app.acme.test/login",
		}}).AssertOK()
		page := string(c.folderPage("/search").AssertOK().Body)
		assert.Contains(t, page, "/help/sso/sign-in?next=%2Fhelp%2Fsearch")
		signIn := string(c.folderPage("/sso/sign-in?next=%2Fhelp%2Fsearch").AssertOK().Body)
		assert.Contains(t, signIn, url.QueryEscape(siteFolder+"/sso?next="))

		mail := c.d.TC.Mail()
		c.folderForm("/sso/codes", "198.51.100.4", url.Values{"email": {"ada@example.com"}}).AssertOK()
		mailed, _ := tests.LastSent[appmail.ReaderCodeMail](c.d.TC, mail)
		next := "/help/articles/priority-support"
		res := c.folderForm("/sso/codes/check", "198.51.100.4", url.Values{
			"email": {"ada@example.com"}, "code": {mailed.Code}, "next": {next},
		}).AssertStatus(fhttp.StatusSeeOther).AssertHeader("Location", next)
		cookie := res.Cookie("dimmi_help_reader")
		require.NotNil(t, cookie)
		assert.Equal(t, "/help", cookie.Path)
		assert.True(t, cookie.Secure)
		article := string(c.folderPage("/articles/priority-support", cookie).AssertOK().Body)
		assert.Contains(t, article, "Call us any time.")
	})

	t.Run("counts each reader's own answer, though one site passes them all on", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		c.inFolder(t)
		id := c.published(t, testkit.JSON{"title": "Export data", "body_markdown": "Use the export button."})
		for _, reader := range []string{"198.51.100.4", "198.51.100.5", "198.51.100.5"} {
			c.folderForm("/articles/export-data/feedback", reader, url.Values{"helpful": {"yes"}}).
				AssertStatus(fhttp.StatusSeeOther).
				AssertHeader("Location", "/help/articles/export-data?helpful=yes#feedback")
		}
		c.feedbackOf(id).AssertJSONPath("data.helpful", float64(2))
	})

	t.Run("lets the workspace's messenger answer on the site", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		app := c.d.TC.App
		owns := helpcenters.HelpOrigins{DB: app.DB, Addresses: app.Actions.HelpCenterAddresses}
		id := c.d.TC.Workspace.Workspace.ID
		ctx := tenancy.With(t.Context(), id.String())
		assert.False(t, owns.Owns(ctx, id, "https://acme.test"))
		c.inFolder(t)
		assert.True(t, owns.Owns(ctx, id, "https://acme.test"))
		assert.False(t, owns.Owns(ctx, id, "http://acme.test"))
		assert.False(t, owns.Owns(ctx, id, "https://other.test"))
	})

	t.Run("keeps a verified folder through a lapse and gives it up after the schedule", func(t *testing.T) {
		t.Parallel()
		c := newCenter(t)
		folder := c.inFolder(t)
		httpclienttest.New(c.d.TC.App.HTTP).PreventStrayRequests().
			Stub("GET "+siteFolder+"/*", httpclient.Response{Status: fhttp.StatusBadGateway})
		c.d.TC.Clock.Advance(25 * time.Hour)
		c.checkFolders(t)
		c.d.Owner.GetJSON(folder).AssertOK().AssertJSONPath("data.status", "verified")
		c.d.TC.Clock.Advance(100 * time.Hour)
		c.checkFolders(t)
		c.d.Owner.GetJSON(folder).AssertOK().AssertJSONPath("data.status", "failed")
		c.d.Owner.GetJSON("/api/v1/help-centers/"+c.id).AssertOK().AssertJSONPath("data.subfolder_url", nil)
		assert.False(t, bytes.Contains(c.page("").AssertOK().Body, []byte(siteFolder)))
	})
}
