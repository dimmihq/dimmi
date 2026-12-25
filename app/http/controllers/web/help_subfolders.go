/*
|--------------------------------------------------------------------------
| Help Centers In A Folder Of The Team's Site
|--------------------------------------------------------------------------
|
| A team's site may forward a folder, such as acme.com/help, to its help
| center with the path kept, so acme.com/help/articles/x arrives as
| /help/articles/x on the help center's own address. The folder is read
| off the path and every link, cookie and form of the page starts at it
| again, on the team's site, whatever host the request named on the way.
|
| The site passes on only its folder, so the app's built files and the
| pictures in articles, which pages load from the root elsewhere, are
| loaded under the folder too.
|
*/

package web

import (
	"context"
	"io"
	"net/netip"
	"net/url"
	"slices"
	"strings"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/view"

	"github.com/dimmihq/dimmi/app/actions/helpcenters"
	"github.com/dimmihq/dimmi/app/actions/videos"
)

/*
Subfolders finds the folder of a team's site a help center answers in;
helpcenters.Subfolders is one.
*/
type Subfolders interface {
	/*
		Site returns the folder of the help center on the subdomain, and
		false when it has none.
	*/
	Site(ctx context.Context, subdomain string) (helpcenters.FolderSite, bool)

	/*
		Answer returns what the help center on the subdomain answers a
		check of its folder with, and false for a path that is not its
		check.
	*/
	Answer(ctx context.Context, subdomain, path string) (string, bool)
}

/*
folderKey marks a request that arrived in a folder of a team's site.
*/
type folderKey struct{}

/*
arrival is the folder a request arrived in, and the address of the
team's site that passed it on, empty when unknown.
*/
type arrival struct {
	helpcenters.FolderSite
	proxy string
}

/*
folderOf returns the folder the request arrived in, and false when it
came straight to the help center.
*/
func folderOf(ctx context.Context) (arrival, bool) {
	at, ok := ctx.Value(folderKey{}).(arrival)
	return at, ok
}

/*
stripSubfolder reads the folder off a help center path, leaving the path
every page is routed by. It answers the check of the folder itself.
*/
func stripSubfolder(folders Subfolders, next fhttp.Handler) fhttp.Handler {
	return fhttp.HandlerFunc(func(w fhttp.ResponseWriter, r *fhttp.Request) {
		center, path, ok := centerPath(r.URL.Path)
		if !ok || folders == nil {
			next.ServeHTTP(w, r)
			return
		}
		if strings.Contains(path, helpcenters.SubfolderProbePath) {
			if answer, ours := folders.Answer(r.Context(), center, path); ours {
				w.Header().Set("X-Content-Type-Options", "nosniff")
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
				w.Header().Set("Cache-Control", "no-store")
				_, _ = io.WriteString(w, answer)
				return
			}
		}
		site, found := folders.Site(r.Context(), center)
		rest, inside := strings.CutPrefix(path, site.Path)
		if !found || !inside || (rest != "" && rest[0] != '/') {
			next.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, inFolder(r, site, "/hc/"+center, rest))
	})
}

/*
centerPath splits a help center path into the help center and the path
under it.
*/
func centerPath(path string) (center, rest string, ok bool) {
	after, ok := strings.CutPrefix(path, "/hc/")
	center, rest, _ = strings.Cut(after, "/")
	return center, "/" + rest, ok && center != "" && rest != ""
}

/*
inFolder is the request as the pages read it: routed by the path under
the folder, and coming from the reader rather than the team's site once
that site is known to forward here.
*/
func inFolder(r *fhttp.Request, site helpcenters.FolderSite, center, rest string) *fhttp.Request {
	at := arrival{FolderSite: site}
	ctx := r.Context()
	if reader := forwardedFor(r); site.Verified && reader != "" {
		at.proxy = fhttp.ClientIP(r)
		ctx = fhttp.WithClientIP(ctx, reader)
	}
	in := r.Clone(context.WithValue(ctx, folderKey{}, at))
	in.URL.Path = strings.TrimSuffix(center+rest, "/")
	if keepsPath(rest) {
		in.URL.Path = rest
	}
	in.URL.RawPath = ""
	return in
}

/*
readerHeaders are the headers a team's site names the reader's address
in: ours, which the setup we show sends, then those hosts send on their
own. X-Forwarded-For is no use alone, since a server in front of the app
that trusts no proxy writes it anew.
*/
func readerHeaders() []string {
	return []string{"X-Reader-Ip", "X-Real-Ip", "X-Nf-Client-Connection-Ip"}
}

/*
forwardedFor is the address the team's site says the reader has, empty
when it names none. Anyone can write such a header, so it only tells the
readers of one site apart.
*/
func forwardedFor(r *fhttp.Request) string {
	for _, name := range readerHeaders() {
		if ip, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get(name))); err == nil {
			return ip.String()
		}
	}
	hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for _, hop := range slices.Backward(hops) {
		ip, err := netip.ParseAddr(strings.TrimSpace(hop))
		if err != nil {
			return ""
		}
		if ip.String() != fhttp.ClientIP(r) {
			return ip.String()
		}
	}
	return ""
}

/*
baseOf is where the help center's pages start on the address the request
came to: the folder of the team's site, nothing on the help center's own
host, and its /hc path on the app's.
*/
func baseOf(r *fhttp.Request) string {
	if at, ok := folderOf(r.Context()); ok {
		return at.Path
	}
	if hostedHere(r.Context()) {
		return ""
	}
	return "/hc/" + r.PathValue("center")
}

/*
pathHere is the path the reader's browser shows for the request, its
folder and language included.
*/
func pathHere(r *fhttp.Request) string {
	path := baseOf(r) + strings.TrimPrefix(arrivedPath(r), "/hc/"+r.PathValue("center"))
	if path == "" {
		return "/"
	}
	return path
}

/*
hostHere is the host the reader's browser shows.
*/
func hostHere(r *fhttp.Request) string {
	if at, ok := folderOf(r.Context()); ok {
		if u, err := url.Parse(at.Origin); err == nil {
			return u.Host
		}
	}
	return r.Host
}

/*
secureHere reports whether the reader's browser is on https.
*/
func secureHere(r *fhttp.Request) bool {
	_, folder := folderOf(r.Context())
	return folder || r.TLS != nil
}

/*
underFolder has a page load the files it names at the root from under
the folder the request arrived in.
*/
func underFolder(r *fhttp.Request, page view.Component) view.Component {
	at, ok := folderOf(r.Context())
	if !ok {
		return page
	}
	return view.Func(func(ctx context.Context, w io.Writer) error {
		html, err := view.HTML(ctx, page)
		if err != nil {
			return err
		}
		_, err = io.WriteString(w, htmlUnder(at.Path, html))
		return err
	})
}

/*
bodyHere is a body's HTML with its pictures under the folder the request
arrived in.
*/
func bodyHere(r *fhttp.Request, html string) string {
	if at, ok := folderOf(r.Context()); ok {
		return htmlUnder(at.Path, html)
	}
	return html
}

/*
htmlUnder moves the addresses of built files, pictures and videos in
HTML under the folder.
*/
func htmlUnder(folder, html string) string {
	images, films := "/"+helpcenters.ImageDir+"/", "/"+videos.Dir+"/"
	return strings.NewReplacer(`="/build/`, `="`+folder+`/build/`, `="`+images, `="`+folder+images,
		`="`+films, `="`+folder+films).Replace(html)
}

/*
markdownHere moves the addresses of pictures and videos in Markdown under
the folder the request arrived in.
*/
func markdownHere(r *fhttp.Request, source string) string {
	at, ok := folderOf(r.Context())
	if !ok {
		return source
	}
	images, films, here := "/"+helpcenters.ImageDir+"/", "/"+videos.Dir+"/", at.Origin+at.Path
	return strings.NewReplacer("("+images, "("+here+images, `src="`+films, `src="`+here+films).Replace(source)
}
