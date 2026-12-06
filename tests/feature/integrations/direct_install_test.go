package integrations_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient/httpclienttest"
	"github.com/dimmihq/dimmi/framework/oauthclient"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/enums"
	appevents "github.com/dimmihq/dimmi/app/events"
	appmail "github.com/dimmihq/dimmi/app/mail"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/database/factories"
	"github.com/dimmihq/dimmi/tests"
)

func TestDirectInstall(t *testing.T) {
	t.Parallel()

	t.Run("signs a new person up and attaches the install to their workspace", func(t *testing.T) {
		t.Parallel()
		s := newSlackCase(t, "DIMMI_AUTH__VERIFICATION__REQUIRED=true")
		s.slackKnowsInstaller()
		connected := tests.Record[appevents.IntegrationConnected](s.tc)
		mail := s.tc.Mail()

		authURL, browser := s.startDirect(t, s.tc.Client())
		parsed, err := url.Parse(authURL)
		require.NoError(t, err)
		assert.Equal(t, strings.Join(s.allScopes(), " "), parsed.Query().Get("scope"))
		assert.Contains(t, parsed.Query().Get("user_scope"), "reactions:write")
		assert.Contains(t, parsed.Query().Get("redirect_uri"), "/integrations/slack/callback")

		landing := s.approveDirect(t, browser, authURL, s.directGrant())
		assert.Equal(t, "/slack/finish", landing.String())

		browser.GetJSON("/api/v1/integrations/slack/pending").AssertOK().
			AssertJSONPath("data.account_name", "Team T9").AssertJSONPath("data.name", "Ada Lovelace").
			AssertJSONPath("data.email", "ada@example.com").AssertJSONPath("data.taken", false)

		signedUp := browser.PostJSON("/api/v1/users", testkit.JSON{
			"name": "Ada Lovelace", "email": "ada@example.com", "password": factories.Password,
			"workspace_name": "Team T9", "terms_accepted": true,
		}).AssertCreated()
		workspace := signedUp.String("data.workspaces.0.id")
		browser = browser.WithCookie(signedUp.Cookie(s.tc.App.Session.CookieName()))

		browser.GetJSON("/api/v1/integrations/slack/pending/workspaces").AssertOK().
			AssertJSONPath("data.#", float64(1)).AssertJSONPath("data.0.id", workspace)

		browser.WithHeader("Dimmi-Workspace", workspace).
			PostJSON("/api/v1/integrations/slack/pending/attachments", testkit.JSON{}).AssertForbidden().
			AssertJSONPath("code", "email_unverified")
		sent, _ := tests.LastSent[appmail.VerifyEmailMail](s.tc, mail)
		link := s.tc.Fragment(sent.URL)
		browser.PatchJSON("/api/v1/email-verifications/"+link.Get("id"), testkit.JSON{"token": link.Get("token")}).
			AssertOK()

		res := browser.WithHeader("Dimmi-Workspace", workspace).
			PostJSON("/api/v1/integrations/slack/pending/attachments", testkit.JSON{}).AssertOK().
			AssertJSONPath("data.provider", "slack").AssertJSONPath("data.status", "active")
		assert.False(t, hasToken(string(res.Body)))

		events := connected.All()
		require.Len(t, events, 1)
		assert.Equal(t, "T9", events[0].ExternalAccountID)
		assert.ElementsMatch(t, []string{"channels", "notifications", "operator", "links"}, events[0].Features)
		s.tc.Table("integration_member_grants").AssertHas(map[string]any{"external_user_id": "U9"})
		s.tc.Table("channel_connections").AssertHas(map[string]any{"type": "slack"})

		browser.GetJSON("/api/v1/integrations/slack/pending").AssertNotFound()
	})

	t.Run("attaches at once for a signed-in admin of one workspace", func(t *testing.T) {
		t.Parallel()
		s := newSlackCase(t)
		s.slackKnowsInstaller()

		authURL, browser := s.startDirect(t, s.owner)
		s.approveDirect(t, browser, authURL, s.directGrant())

		browser.GetJSON("/api/v1/integrations/slack/pending/workspaces").AssertOK().
			AssertJSONPath("data.#", float64(1))
		browser.PostJSON("/api/v1/integrations/slack/pending/attachments", testkit.JSON{}).AssertOK()

		s.tc.Table("integration_installations").AssertCount(1)
	})

	t.Run("gives the approver's own token back when someone else attaches", func(t *testing.T) {
		t.Parallel()
		s := newSlackCase(t)
		s.slackKnowsInstaller()
		require.NotEqual(t, "ada@example.com", s.tc.Owner.Email)

		authURL, browser := s.startDirect(t, s.owner)
		s.approveDirect(t, browser, authURL, s.directGrant())
		browser.PostJSON("/api/v1/integrations/slack/pending/attachments", testkit.JSON{}).AssertOK()

		s.tc.Table("integration_installations").AssertCount(1)
		s.tc.Table("integration_member_grants").AssertCount(0)
		assert.Equal(t, []string{"xoxp-U9"}, s.fake.Revoked())
	})

	t.Run("keeps the approver's token when it is the one their own grant already holds", func(t *testing.T) {
		t.Parallel()
		s := newSlackCase(t)
		s.slackKnowsInstaller()

		authURL, browser := s.startDirect(t, s.owner)
		s.approveDirect(t, browser, authURL, s.directGrant())
		browser.PostJSON("/api/v1/integrations/slack/pending/attachments", testkit.JSON{}).AssertOK()

		public := s.owner.GetJSON("/api/v1/integrations").AssertOK().String("data.0.id")
		own := userGrant("T9", "U9")
		own.UserAccess = &oauthclient.Token{Value: "xoxp-U9"}
		s.grantAs(t, s.owner, public, own)
		s.tc.Table("integration_member_grants").AssertCount(1, testkit.Row{"status": "active"})

		authURL, browser = s.startDirect(t, s.owner)
		s.approveDirect(t, browser, authURL, s.directGrant())
		browser.PostJSON("/api/v1/integrations/slack/pending/attachments", testkit.JSON{}).AssertOK()

		s.tc.Table("integration_member_grants").AssertCount(1, testkit.Row{"status": "active"})
		assert.Equal(t, []string{"xoxp-U9"}, s.fake.Revoked(), "only the first, unlinked, approval is given back")
	})

	t.Run("keeps the install waiting when attaching fails", func(t *testing.T) {
		t.Parallel()
		s := newSlackCase(t)
		s.slackKnowsInstaller()
		s.quietInstall(t, slackGrant("T9", s.allScopes()))
		second, err := factories.Workspace(t.Context(), s.tc.App, s.tc.Owner)
		require.NoError(t, err)
		_, err = s.tc.Operator().Exec(t.Context(), `UPDATE workspaces SET deleted_at = now() WHERE id = $1`,
			s.tc.Workspace.Workspace.ID)
		require.NoError(t, err)

		authURL, browser := s.startDirect(t, s.owner)
		s.approveDirect(t, browser, authURL, s.directGrant())
		browser = browser.WithHeader("Dimmi-Workspace", models.PublicID(models.PrefixWorkspace, second.Workspace.ID))

		browser.PostJSON("/api/v1/integrations/slack/pending/attachments", testkit.JSON{}).
			AssertStatus(fhttp.StatusConflict).AssertJSONPath("code", "integration_account_taken")
		browser.GetJSON("/api/v1/integrations/slack/pending").AssertOK().AssertJSONPath("data.account_name", "Team T9")
		assert.Empty(t, s.fake.Revoked())

		_, err = s.tc.Operator().Exec(t.Context(),
			`UPDATE integration_installations SET status = 'disconnected' WHERE workspace_id = $1`,
			s.tc.Workspace.Workspace.ID)
		require.NoError(t, err)

		browser.PostJSON("/api/v1/integrations/slack/pending/attachments", testkit.JSON{}).AssertOK()
		s.tc.Table("integration_installations").AssertHas(map[string]any{"workspace_id": second.Workspace.ID})
		browser.GetJSON("/api/v1/integrations/slack/pending").AssertNotFound()
		browser.PostJSON("/api/v1/integrations/slack/pending/attachments", testkit.JSON{}).AssertNotFound()
	})

	t.Run("keeps a waiting install when another site links to the install address", func(t *testing.T) {
		t.Parallel()
		s := newSlackCase(t)
		s.slackKnowsInstaller()

		authURL, browser := s.startDirect(t, s.tc.Client())
		s.approveDirect(t, browser, authURL, s.directGrant())

		res := browser.WithHeader("Sec-Fetch-Site", "cross-site").Send(fhttp.MethodGet, "/slack/install", nil).
			AssertStatus(fhttp.StatusFound)
		assert.Equal(t, "/slack/finish", res.Header.Get("Location"))
		assert.Empty(t, res.Header.Values("Set-Cookie"))

		res = browser.WithHeader("Sec-Fetch-Site", "same-origin").Send(fhttp.MethodGet, "/slack/install", nil).
			AssertStatus(fhttp.StatusFound)
		assert.Contains(t, res.Header.Get("Location"), "oauth")
		assert.Empty(t, res.Header.Values("Set-Cookie"))
		browser.GetJSON("/api/v1/integrations/slack/pending").AssertOK()
	})

	t.Run("lists every workspace the user manages integrations in", func(t *testing.T) {
		t.Parallel()
		s := newSlackCase(t)
		s.slackKnowsInstaller()
		second, err := factories.Workspace(t.Context(), s.tc.App, s.tc.Owner)
		require.NoError(t, err)
		elsewhere := s.tc.CreateUser()
		third, err := factories.Workspace(t.Context(), s.tc.App, elsewhere)
		require.NoError(t, err)
		_, err = factories.Member(t.Context(), s.tc.App, factories.Membership{
			Workspace: third.Workspace, User: s.tc.Owner, Role: enums.RoleMember,
		})
		require.NoError(t, err)

		authURL, browser := s.startDirect(t, s.owner)
		s.approveDirect(t, browser, authURL, s.directGrant())

		listed := browser.GetJSON("/api/v1/integrations/slack/pending/workspaces").AssertOK().
			AssertJSONPath("data.#", float64(2))
		assert.NotContains(t, string(listed.Body), models.PublicID(models.PrefixWorkspace, third.Workspace.ID))

		chosen := models.PublicID(models.PrefixWorkspace, second.Workspace.ID)
		browser.WithHeader("Dimmi-Workspace", models.PublicID(models.PrefixWorkspace, third.Workspace.ID)).
			PostJSON("/api/v1/integrations/slack/pending/attachments", testkit.JSON{}).AssertForbidden()
		browser.WithHeader("Dimmi-Workspace", chosen).
			PostJSON("/api/v1/integrations/slack/pending/attachments", testkit.JSON{}).AssertOK()

		s.tc.Table("integration_installations").AssertHas(map[string]any{"workspace_id": second.Workspace.ID})
	})

	t.Run("refuses a slack team another workspace holds", func(t *testing.T) {
		t.Parallel()
		s := newSlackCase(t)
		s.slackKnowsInstaller()
		s.install(t, slackGrant("T9", s.allScopes()))
		stranger := s.tc.CreateUser()
		workspace, err := factories.Workspace(t.Context(), s.tc.App, stranger)
		require.NoError(t, err)

		authURL, browser := s.startDirect(t, s.tc.ActingAs(stranger))
		s.approveDirect(t, browser, authURL, s.directGrant())

		browser.GetJSON("/api/v1/integrations/slack/pending").AssertOK().AssertJSONPath("data.taken", true)
		browser.GetJSON("/api/v1/integrations/slack/pending/workspaces").AssertOK().
			AssertJSONPath("data.#", float64(0))
		browser.WithHeader("Dimmi-Workspace", models.PublicID(models.PrefixWorkspace, workspace.Workspace.ID)).
			PostJSON("/api/v1/integrations/slack/pending/attachments", testkit.JSON{}).
			AssertStatus(fhttp.StatusConflict).AssertJSONPath("code", "integration_account_taken")
		s.tc.Table("integration_installations").AssertCount(1)
		assert.Empty(t, s.fake.Revoked())
	})

	t.Run("is claimed only by the browser that approved it, once", func(t *testing.T) {
		t.Parallel()
		s := newSlackCase(t)
		s.slackKnowsInstaller()

		authURL, browser := s.startDirect(t, s.tc.Client())
		callback, err := s.fake.Approve(authURL, s.directGrant())
		require.NoError(t, err)
		parsed, err := url.Parse(callback)
		require.NoError(t, err)

		s.tc.Client().Send(fhttp.MethodGet, parsed.RequestURI(), nil).AssertUnauthorized()
		s.follow(t, browser, callback)

		s.tc.Client().GetJSON("/api/v1/integrations/slack/pending").AssertNotFound()
		s.owner.GetJSON("/api/v1/integrations/slack/pending").AssertNotFound()
		s.owner.PostJSON("/api/v1/integrations/slack/pending/attachments", testkit.JSON{}).AssertNotFound()

		browser.Send(fhttp.MethodGet, parsed.RequestURI(), nil).AssertStatus(fhttp.StatusUnprocessableEntity)
		s.tc.Table("integration_installations").AssertCount(0)
	})

	t.Run("leaves an install from the app to the signed-in teammate", func(t *testing.T) {
		t.Parallel()
		s := newSlackCase(t)
		s.slackKnowsInstaller()

		authURL, browser := s.startDirect(t, s.owner)
		s.approveDirect(t, browser, authURL, s.directGrant())

		callback, err := s.fake.Approve(start(t, browser, testkit.JSON{}), slackGrant("T1", s.allScopes()))
		require.NoError(t, err)
		landing := follow(t, browser, callback)

		assert.Equal(t, "/d/settings/integrations", landing.Path)
		assert.NotEmpty(t, landing.Query().Get("connected"))
		browser.GetJSON("/api/v1/integrations/slack/pending").AssertOK().AssertJSONPath("data.account_name", "Team T9")
	})

	t.Run("expires after an hour", func(t *testing.T) {
		t.Parallel()
		s := newSlackCase(t)
		s.slackKnowsInstaller()

		authURL, browser := s.startDirect(t, s.tc.Client())
		s.approveDirect(t, browser, authURL, s.directGrant())
		s.tc.Clock.Advance(time.Hour + time.Minute)

		browser.GetJSON("/api/v1/integrations/slack/pending").AssertNotFound().
			AssertJSONPath("code", "integration_pending_missing")
	})

	t.Run("lands on the finish page with the reason it stopped", func(t *testing.T) {
		t.Parallel()
		s := newSlackCase(t)

		authURL, browser := s.startDirect(t, s.tc.Client())
		denied, err := s.fake.Deny(authURL)
		require.NoError(t, err)
		assert.Equal(t, "/slack/finish?error=denied", s.follow(t, browser, denied).String())

		authURL, browser = s.startDirect(t, s.tc.Client())
		grid := s.directGrant()
		grid.Raw["is_enterprise_install"] = true
		landing := s.approveDirect(t, browser, authURL, grid)
		assert.Equal(t, "/slack/finish?error=enterprise_install_unsupported", landing.String())
		assert.Len(t, s.fake.Revoked(), 2)
		browser.GetJSON("/api/v1/integrations/slack/pending").AssertNotFound()
	})

	t.Run("does not exist without the shared app", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t)

		tc.Client().Send(fhttp.MethodGet, "/slack/install", nil).AssertNotFound()
	})
}

/*
startDirect opens /slack/install with the client and returns the
authorize URL and the client holding the install cookie it set.
*/
func (s slackCase) startDirect(t *testing.T, client *testkit.Client) (string, *testkit.Client) {
	t.Helper()

	res := client.Send(fhttp.MethodGet, "/slack/install", nil).AssertStatus(fhttp.StatusFound)

	return res.Header.Get("Location"), client.WithCookie(res.Cookie(s.tc.App.Cookies.InstallName()))
}

/*
approveDirect approves the attempt at the fake Slack and returns where
the callback sends the browser.
*/
func (s slackCase) approveDirect(t *testing.T, browser *testkit.Client, authURL string, grant oauthclient.Grant,
) *url.URL {
	t.Helper()

	callback, err := s.fake.Approve(authURL, grant)
	require.NoError(t, err)

	return s.follow(t, browser, callback)
}

/*
follow opens the callback with the browser and returns where it sends
it.
*/
func (s slackCase) follow(t *testing.T, browser *testkit.Client, callback string) *url.URL {
	t.Helper()

	return follow(t, browser, callback)
}

/*
slackKnowsInstaller makes users.info name the person who approved.
*/
func (s slackCase) slackKnowsInstaller() {
	httpclienttest.New(s.tc.App.HTTP).Serve("https://slack.com/api/*",
		fhttp.HandlerFunc(func(w fhttp.ResponseWriter, r *fhttp.Request) {
			w.Header().Set("Content-Type", "application/json")
			if strings.HasSuffix(r.URL.Path, "/users.info") {
				_, _ = w.Write([]byte(`{"ok":true,"user":{"id":"U9","profile":{"real_name":"Ada Lovelace",` +
					`"email":"ada@example.com"}}}`))

				return
			}
			_, _ = w.Write([]byte(`{"ok":true,"channels":[],"response_metadata":{"next_cursor":""}}`))
		}))
}

/*
directGrant is what Slack returns for an install from its own site: the
bot's token and the approver's own.
*/
func (s slackCase) directGrant() oauthclient.Grant {
	grant := slackGrant("T9", s.allScopes())
	grant.UserAccess = &oauthclient.Token{Value: "xoxp-U9"}
	grant.UserID = "U9"
	grant.UserScopes = []string{"chat:write", "reactions:write"}

	return grant
}
