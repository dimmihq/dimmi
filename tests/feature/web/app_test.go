package web_test

import (
	"net/url"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/tests"
)

const manifest = `{
  "resources/js/app.tsx": {
    "file": "assets/app-4f2a.js",
    "src": "resources/js/app.tsx",
    "isEntry": true,
    "css": ["assets/app-77aa.css"]
  }
}`

/*
withBuild gives the application a production build of the browser app.
*/
func withBuild() tests.Option {
	return tests.Before(func(a *app.App) {
		a.Frontend = fstest.MapFS{
			".vite/manifest.json": &fstest.MapFile{Data: []byte(manifest)},
			"assets/app-4f2a.js":  &fstest.MapFile{Data: []byte("console.log('app')")},
			"assets/app-77aa.css": &fstest.MapFile{Data: []byte("body{}")},
		}
	})
}

/*
withDevServer points the application at a running Vite dev server.
*/
func withDevServer(t *testing.T) tests.Option {
	t.Helper()

	return tests.WithEnv("DIMMI_FRONTEND__HOT_PATH=" + testkit.TempFile(t, "hot", "http://localhost:5173"))
}

/*
ownPolicy reads the page's policy without the application's own origin,
which the cloud edition lists so help center pages on other hosts can
load the messenger. On the application's own pages it allows nothing
'self' does not already allow.
*/
func ownPolicy(t *testing.T, tc *tests.TestCase, policy string) string {
	t.Helper()

	own, err := url.Parse(tc.App.Application.Config.App.URL)
	require.NoError(t, err)

	return strings.ReplaceAll(policy, " "+own.Scheme+"://"+own.Host, "")
}

/*
nonceOf returns the nonce the policy allows scripts with.
*/
func nonceOf(t *testing.T, policy string) string {
	t.Helper()

	match := regexp.MustCompile(`'nonce-([^']+)'`).FindStringSubmatch(policy)
	require.Len(t, match, 2, policy)

	return match[1]
}

func TestAppPage(t *testing.T) {
	t.Parallel()

	t.Run("serves the app page with the build's tags under a strict policy", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t, withBuild())

		res := tc.Client().WithHeader("Accept", "text/html").Send(fhttp.MethodGet, "/d", nil).AssertOK()

		policy := ownPolicy(t, tc, res.Header.Get("Content-Security-Policy"))
		nonce := nonceOf(t, policy)
		body := string(res.Body)
		assert.Contains(t, body, `<script nonce="`+nonce+`" type="module" src="/build/assets/app-4f2a.js"></script>`)
		assert.Contains(t, body, `<link nonce="`+nonce+`" rel="stylesheet" href="/build/assets/app-77aa.css">`)
		assert.Contains(t, body, `<div id="root"></div>`)
		assert.Contains(t, body, `<meta name="robots" content="noindex">`)
		assert.Contains(t, body, `<link rel="icon" type="image/svg+xml" href="data:image/svg+xml;base64,`)
		assert.Contains(t, body, `<html lang="en" class="" data-accent="emerald">`)
		assert.NotContains(t, policy, "localhost:5173")
		assert.Contains(t, policy,
			"script-src 'self' 'nonce-"+nonce+"' https://connect.facebook.net; style-src 'self' 'unsafe-inline';",
			"the one script from elsewhere is Meta's SDK, which WhatsApp's Embedded Signup runs on")
		assert.Regexp(t, `connect-src [^;]*https://connect\.facebook\.net`, policy, "the SDK fetches its app settings")
		assert.Regexp(t, `img-src [^;]*https://\*\.facebook\.com`, policy, "the SDK reports through image beacons")
		assert.Contains(t, policy, "frame-ancestors 'none'")
		assert.Equal(t, "no-cache", res.Header.Get("Cache-Control"))
	})

	t.Run("names the error tracker to the app and lets it report there", func(t *testing.T) {
		t.Parallel()
		silent := tests.New(t, withBuild())
		tc := tests.New(t, withBuild(), tests.WithEnv(
			"DIMMI_FRONTEND__ERRORS_DSN=https://0123abcd@errors.example.com/2",
			"DIMMI_TELEMETRY__ENVIRONMENT=staging", "DIMMI_APP__RELEASE=abc123",
		))

		res := tc.Client().Send(fhttp.MethodGet, "/d", nil).AssertOK()

		body := string(res.Body)
		assert.Contains(t, body, `<meta name="dimmi-errors-dsn" content="https://0123abcd@errors.example.com/2">`)
		assert.Contains(t, body, `<meta name="dimmi-errors-environment" content="staging">`)
		assert.Contains(t, body, `<meta name="dimmi-errors-release" content="abc123">`)
		assert.Contains(t, res.Header.Get("Content-Security-Policy"), " https://errors.example.com")
		login := tc.Client().Send(fhttp.MethodGet, "/login", nil).AssertOK()
		assert.Contains(t, string(login.Body), `<meta name="dimmi-errors-dsn"`)
		assert.Contains(t, login.Header.Get("Content-Security-Policy"), " https://errors.example.com")
		quiet := silent.Client().Send(fhttp.MethodGet, "/d", nil).AssertOK()
		assert.NotContains(t, string(quiet.Body), "dimmi-errors")
		assert.NotContains(t, quiet.Header.Get("Content-Security-Policy"), "errors.example.com")
	})

	t.Run("names the session recorder to the app and lets it load and record there", func(t *testing.T) {
		t.Parallel()
		silent := tests.New(t, withBuild())
		tc := tests.New(t, withBuild(), tests.WithEnv(
			"DIMMI_FRONTEND__SESSIONS_HOST=https://sessions.example.com",
			"DIMMI_FRONTEND__SESSIONS_KEY=km_pub_0123abcd",
		))

		res := tc.Client().Send(fhttp.MethodGet, "/d", nil).AssertOK()

		body := string(res.Body)
		assert.Contains(t, body, `<meta name="dimmi-sessions-host" content="https://sessions.example.com">`)
		assert.Contains(t, body, `<meta name="dimmi-sessions-key" content="km_pub_0123abcd">`)
		policy := res.Header.Get("Content-Security-Policy")
		assert.Contains(t, policy, "script-src 'self' 'nonce-")
		assert.Regexp(t, `script-src [^;]* https://sessions\.example\.com`, policy)
		assert.Regexp(t, `connect-src [^;]* https://sessions\.example\.com`, policy)
		login := tc.Client().Send(fhttp.MethodGet, "/login", nil).AssertOK()
		assert.Contains(t, string(login.Body), `<meta name="dimmi-sessions-key"`)
		assert.Regexp(t, `script-src [^;]* https://sessions\.example\.com`, login.Header.Get("Content-Security-Policy"))
		for _, path := range []string{"/hc/acme", "/auth/github/redirect"} {
			other := tc.Client().Send(fhttp.MethodGet, path, nil).Header.Get("Content-Security-Policy")
			assert.Contains(t, other, "default-src 'self'", path)
			assert.NotContains(t, other, "sessions.example.com", path)
		}
		quiet := silent.Client().Send(fhttp.MethodGet, "/d", nil).AssertOK()
		assert.NotContains(t, string(quiet.Body), "dimmi-sessions")
		assert.NotContains(t, quiet.Header.Get("Content-Security-Policy"), "sessions.example.com")
	})

	t.Run("names the server's own messenger to the app only when one is set", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t, withBuild(),
			tests.WithEnv("DIMMI_FRONTEND__SUPPORT_MESSENGER=wgt_01m89n8mc6e64trfb4yt4xfh1p"))

		res := tc.Client().Send(fhttp.MethodGet, "/d", nil).AssertOK()
		assert.Contains(t, string(res.Body),
			`<meta name="dimmi-support-messenger" content="wgt_01m89n8mc6e64trfb4yt4xfh1p">`)

		quiet := tests.New(t, withBuild()).Client().Send(fhttp.MethodGet, "/d", nil).AssertOK()
		assert.NotContains(t, string(quiet.Body), "dimmi-support-messenger")
	})

	t.Run("serves the same page for every path of the app, with a fresh nonce each time", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t, withBuild())

		first := tc.Client().Send(fhttp.MethodGet, "/d/inbox/conversations/42", nil).AssertOK()
		second := tc.Client().Send(fhttp.MethodGet, "/d/settings", nil).AssertOK()

		assert.Contains(t, string(first.Body), `<div id="root"></div>`)
		assert.NotEqual(t, nonceOf(t, first.Header.Get("Content-Security-Policy")),
			nonceOf(t, second.Header.Get("Content-Security-Policy")))
	})

	t.Run("loads the app from the dev server while it runs, with hot updates allowed", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t, withBuild(), withDevServer(t))

		res := tc.Client().Send(fhttp.MethodGet, "/d", nil).AssertOK()

		body := string(res.Body)
		assert.Contains(t, body, `src="http://localhost:5173/@vite/client"`)
		assert.Contains(t, body, `src="http://localhost:5173/resources/js/app.tsx"`)
		assert.Contains(t, body, "@react-refresh")
		assert.NotContains(t, body, "/build/assets")
		policy := res.Header.Get("Content-Security-Policy")
		assert.Contains(t, policy, "script-src 'self' 'nonce-")
		assert.Contains(t, policy, "connect-src 'self' http://localhost:5173 ws://localhost:5173")
	})

	t.Run("trusts the captcha provider only while a captcha is on", func(t *testing.T) {
		t.Parallel()
		strict := tests.New(t, withBuild())
		captcha := tests.New(t, withBuild(), tests.WithEnv(
			"DIMMI_AUTH__CAPTCHA__DRIVER=turnstile", "DIMMI_AUTH__CAPTCHA__SITE_KEY=site",
			"DIMMI_AUTH__CAPTCHA__SECRET_KEY=secret",
		))

		policy := ownPolicy(t, strict,
			strict.Client().Send(fhttp.MethodGet, "/login", nil).AssertOK().Header.Get("Content-Security-Policy"))
		assert.NotContains(t, policy, "cloudflare")
		assert.Contains(t, policy, "frame-src 'self';")

		policy = ownPolicy(t, captcha,
			captcha.Client().Send(fhttp.MethodGet, "/login", nil).AssertOK().Header.Get("Content-Security-Policy"))
		assert.Regexp(t, `script-src 'self' 'nonce-[^']+' https://challenges\.cloudflare\.com;`, policy)
		assert.Contains(t, policy, "frame-src 'self' https://challenges.cloudflare.com;")
		assert.Contains(t, policy, "connect-src 'self';")
	})

	t.Run("fails the page of a binary built without the app", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t, tests.Before(func(a *app.App) { a.Frontend = fstest.MapFS{} }))

		tc.Client().Send(fhttp.MethodGet, "/d", nil).AssertStatus(fhttp.StatusInternalServerError)
	})

	t.Run("sends visitors of the home page to the app", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t, withBuild())

		res := tc.Client().Send(fhttp.MethodGet, "/", nil).AssertStatus(fhttp.StatusFound)

		assert.Equal(t, "/d", res.Header.Get("Location"))
	})

	t.Run("lets only the dashboard show pictures from Meta's servers, and the app Gravatar", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t, withBuild())

		policy := ownPolicy(t, tc,
			tc.Client().Send(fhttp.MethodGet, "/d/inbox", nil).AssertOK().Header.Get("Content-Security-Policy"))
		assert.Contains(t, policy, "img-src 'self' data: blob: https://gravatar.com "+metaImages+" https://*.facebook.com;")
		login := tc.Client().Send(fhttp.MethodGet, "/login", nil).Header.Get("Content-Security-Policy")
		assert.NotContains(t, login, "fbcdn")
		assert.Contains(t, login, "https://gravatar.com")
	})

	t.Run("lets no page reach GIPHY", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t, withBuild())

		for _, path := range []string{"/d/inbox", "/login"} {
			assert.NotContains(t, tc.Client().Send(fhttp.MethodGet, path, nil).Header.Get("Content-Security-Policy"),
				"giphy")
		}
	})
}

func TestFilePolicy(t *testing.T) {
	t.Parallel()

	t.Run("lets pages load and send files only to the public file host", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t, withBuild(), tests.WithEnv(
			"DIMMI_FILESYSTEMS__DISKS__LOCAL__DRIVER=local",
			"DIMMI_FILESYSTEMS__DISKS__LOCAL__ROOT="+t.TempDir(),
			"DIMMI_FILESYSTEMS__DISKS__STORE__DRIVER=s3",
			"DIMMI_FILESYSTEMS__DISKS__STORE__BUCKET=files",
			"DIMMI_FILESYSTEMS__DISKS__STORE__ENDPOINT=http://seaweedfs:8333",
			"DIMMI_FILESYSTEMS__DISKS__STORE__PUBLIC_ENDPOINT=https://files.example.test",
		))

		policy := ownPolicy(t, tc,
			tc.Client().Send(fhttp.MethodGet, "/d/inbox", nil).AssertOK().Header.Get("Content-Security-Policy"))
		assert.Contains(t, policy, "img-src 'self' data: blob: https://files.example.test")
		assert.Contains(t, policy, "media-src 'self' blob: https://files.example.test")
		assert.Contains(t, policy, "connect-src 'self' https://files.example.test")
		assert.NotContains(t, policy, "seaweedfs")
	})
}

func TestAuthPages(t *testing.T) {
	t.Parallel()

	t.Run("serves every sign-in page as the app, never stored and naming no referrer", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t, withBuild())

		for _, path := range []string{
			"/login", "/login/magic", "/signup", "/forgot-password", "/reset-password", "/verify-email", "/waiting",
		} {
			res := tc.Client().Send(fhttp.MethodGet, path, nil).AssertOK()

			assert.Contains(t, string(res.Body), `<div id="root"></div>`, path)
			assert.Equal(t, "no-store", res.Header.Get("Cache-Control"), path)
			assert.Equal(t, "no-referrer", res.Header.Get("Referrer-Policy"), path)
		}
	})
}

func TestTheme(t *testing.T) {
	t.Parallel()

	t.Run("renders the page in the theme the browser chose", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t, withBuild())

		dark := tc.Client().WithCookie(&fhttp.Cookie{Name: "dimmi_theme", Value: "dark"}).
			Send(fhttp.MethodGet, "/login", nil).AssertOK()
		light := tc.Client().WithCookie(&fhttp.Cookie{Name: "dimmi_theme", Value: "light"}).
			Send(fhttp.MethodGet, "/d", nil).AssertOK()

		assert.Contains(t, string(dark.Body), `<html lang="en" class="dark" data-accent="emerald">`)
		assert.Contains(t, string(light.Body), `<html lang="en" class="" data-accent="emerald">`)
	})

	t.Run("ignores a cookie that names no theme", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t, withBuild())

		res := tc.Client().WithCookie(&fhttp.Cookie{Name: "dimmi_theme", Value: "midnight"}).
			Send(fhttp.MethodGet, "/d", nil).AssertOK()

		assert.Contains(t, string(res.Body), `<html lang="en" class="" data-accent="emerald">`)
	})

	t.Run("follows the system theme before paint when the browser never chose", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t, withBuild())

		res := tc.Client().Send(fhttp.MethodGet, "/d", nil).AssertOK()

		nonce := nonceOf(t, res.Header.Get("Content-Security-Policy"))
		body := string(res.Body)
		assert.Contains(t, body, `<script nonce="`+nonce+`">`)
		assert.Contains(t, body, "prefers-color-scheme: dark")
		assert.Less(t, strings.Index(body, "prefers-color-scheme"), strings.Index(body, "/build/assets/app-4f2a.js"))
	})
}

func TestBuildFiles(t *testing.T) {
	t.Parallel()

	t.Run("serves built files to be cached for good", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t, withBuild())

		res := tc.Client().Send(fhttp.MethodGet, "/build/assets/app-4f2a.js", nil).AssertOK()

		assert.Equal(t, "console.log('app')", string(res.Body))
		assert.Equal(t, "public, max-age=31536000, immutable", res.Header.Get("Cache-Control"))
	})

	t.Run("answers not found for a file the build does not have", func(t *testing.T) {
		t.Parallel()
		tc := tests.New(t, withBuild())

		tc.Client().Send(fhttp.MethodGet, "/build/assets/missing.js", nil).AssertNotFound()
	})
}

/*
metaImages are the hosts the dashboard shows Meta's pictures from:
Facebook Pages' and Instagram accounts' pictures, and mentioned stories.
*/
const metaImages = "https://*.fbcdn.net https://*.cdninstagram.com https://lookaside.fbsbx.com"
