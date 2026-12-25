/*
|--------------------------------------------------------------------------
| Help Centers In A Folder Of The Team's Site
|--------------------------------------------------------------------------
|
| A help center may answer in a folder of the site the team already has,
| such as acme.com/help, so its pages count toward that site in search.
| The team's site forwards the folder to the help center's own address,
| path and all: acme.com/help/articles/x arrives as /help/articles/x.
| The folder in the path is what tells such a request apart, so nothing
| depends on headers a host may not let the team set.
|
| The help center serves the folder as soon as it is added, so the team
| can look before switching. Links, sitemaps and mails name the folder
| only once a background check opened it through the team's site.
|
*/

package helpcenters

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/customdomain"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/fault"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/memo"
	"github.com/dimmihq/dimmi/framework/support/str"

	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
Failures of managing a help center's folder.
*/
var (
	ErrSubfolderInvalid = fault.New(fault.Invalid, "subfolder_invalid",
		"Use an address on your own site with a folder, such as https://example.com/help.").OnField("url")
	ErrSubfolderPath = fault.New(fault.Invalid, "subfolder_path_invalid",
		"Use a folder of up to 3 parts in lowercase letters, digits and dashes, such as /help.").OnField("url")
	ErrSubfolderReserved = fault.New(fault.Invalid, "subfolder_reserved",
		"The help center has its own pages at that path. Use another folder, such as /help.").OnField("url")
	ErrSubfolderHost = fault.New(fault.Invalid, "subfolder_host_reserved",
		"That site belongs to dimmi itself; use one you own.").OnField("url")
	ErrSubfolderExists = fault.New(fault.Conflict, "subfolder_exists",
		"This help center already has a folder. Remove it first.").OnField("url")
	ErrSubfolderNotFound = fault.New(fault.NotFound, "subfolder_not_found",
		"This help center has no folder on your site.")
)

/*
SubfolderProbePath is where a help center answers the check of its
folder, under the folder. It names no dot path, which hosts such as
Vercel and many nginx setups never forward.
*/
const SubfolderProbePath = "/dimmi-check/"

/*
maxSubfolderPath bounds a folder's path.
*/
const maxSubfolderPath = 100

/*
subfolderPath is a folder of one to three parts.
*/
var subfolderPath = regexp.MustCompile(`^(/[a-z0-9][a-z0-9_-]*){1,3}$`)

/*
ownPages are the first parts of the paths a help center serves itself,
which a folder of the same name would hide.
*/
func ownPages() []string {
	return []string{
		"articles", "assets", "build", "changelog", "collections", "conversations", "feedback", ImageDir, "mcp",
		"messenger-identity", "search", "sign-in", "sign-out", "sso", "theme-assets", "tickets",
	}
}

/*
Subfolders manages the folders of teams' sites help centers answer in,
and finds the one a request arrived in. Reserved and ReservedZones are
the install's own hosts, as for Domains. Client opens the folder through
the team's site, and Probe signs the answer that proves it arrived.
*/
type Subfolders struct {
	DB            *database.DB
	Clock         clock.Clock
	Client        *httpclient.Client
	Probe         customdomain.Probe
	Addresses     Addresses
	Reserved      []string
	ReservedZones []string
	Schedule      customdomain.Schedule
	known         *memo.Cache[string, FolderSite]
}

/*
NewSubfolders returns the manager, remembering up to ten thousand help
centers' folders for thirty seconds.
*/
func NewSubfolders(s Subfolders) *Subfolders {
	s.known = memo.New[string, FolderSite](memo.Options{Size: 10000, TTL: 30 * time.Second})
	return &s
}

/*
Subfolder is a help center's folder with the address the team's site
forwards it to.
*/
type Subfolder struct {
	models.HelpCenterSubfolder
	URL       string
	ForwardTo string
}

/*
FolderSite is the folder a help center answers in, as requests read it:
the site's origin, the folder's path, and whether the site was seen
forwarding it.
*/
type FolderSite struct {
	Origin   string
	Path     string
	Verified bool
}

/*
Site returns the folder the help center on the subdomain answers in, and
false when it has none.
*/
func (s *Subfolders) Site(ctx context.Context, subdomain string) (FolderSite, bool) {
	subdomain = strings.ToLower(subdomain)
	if site, ok := s.known.Get(subdomain); ok {
		return site, site.Path != ""
	}
	row, err := models.New(s.DB).ResolveHelpCenterSubfolder(ctx, subdomain)
	if err != nil && !errors.Is(err, database.ErrNotFound) {
		return FolderSite{}, false
	}
	site := FolderSite{}
	if err == nil {
		site = FolderSite{Origin: "https://" + row.Hostname, Path: row.Path, Verified: row.Status == DomainVerified}
	}
	s.known.Set(subdomain, site)
	return site, site.Path != ""
}

/*
Answer is what the help center on the subdomain answers a check of its
folder with: the signature of its own token, and nothing for any other
path or token. A site forwarding to one help center so never verifies
the folder for another.
*/
func (s *Subfolders) Answer(ctx context.Context, subdomain, path string) (string, bool) {
	row, err := models.New(s.DB).ResolveHelpCenterSubfolder(ctx, subdomain)
	if err != nil || path != row.Path+SubfolderProbePath+row.VerificationToken {
		return "", false
	}
	return s.Probe.Answer(row.VerificationToken), true
}

/*
dress adds the folder's addresses to a stored one.
*/
func (s *Subfolders) dress(h models.HelpCenter, row models.HelpCenterSubfolder) Subfolder {
	return Subfolder{HelpCenterSubfolder: row, URL: folderURL(row), ForwardTo: s.Addresses.Own(h) + row.Path}
}

func folderURL(row models.HelpCenterSubfolder) string {
	return "https://" + row.Hostname + row.Path
}

/*
Show returns the help center's folder, and false when it has none.
*/
func (s *Subfolders) Show(ctx context.Context, m authz.Membership, helpCenter ids.UUID) (Subfolder, bool, error) {
	if !m.Can("articles:read") && !m.Can("help_centers:read_settings") {
		return Subfolder{}, false, exceptions.ErrForbidden
	}
	out, err := s.change(ctx, m, helpCenter, func(_ context.Context, _ *models.Queries, row models.HelpCenterSubfolder,
	) (models.HelpCenterSubfolder, error) {
		return row, nil
	})
	if errors.Is(err, ErrSubfolderNotFound) {
		return Subfolder{}, false, nil
	}
	return out, err == nil, err
}

/*
Attach has the help center answer in the folder at the address and makes
it due a check at once.
*/
func (s *Subfolders) Attach(ctx context.Context, m authz.Membership, helpCenter ids.UUID, address string,
) (Subfolder, error) {
	if !m.Can("help_centers:manage") {
		return Subfolder{}, exceptions.ErrForbidden
	}
	host, path, err := s.checkAddress(address)
	if err != nil {
		return Subfolder{}, err
	}
	var out Subfolder
	err = s.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)
		h, err := findHelpCenter(ctx, q, m.Workspace.ID, helpCenter)
		if err != nil {
			return err
		}
		_, err = q.FindHelpCenterSubfolder(ctx, models.FindHelpCenterSubfolderParams{
			WorkspaceID: m.Workspace.ID, HelpCenterID: helpCenter,
		})
		if err == nil {
			return ErrSubfolderExists
		}
		if !errors.Is(err, database.ErrNotFound) {
			return fmt.Errorf("find help center subfolder: %w", err)
		}
		now := s.Clock.Now()
		row, err := q.CreateHelpCenterSubfolder(ctx, models.CreateHelpCenterSubfolderParams{
			ID: ids.NewV7At(now), WorkspaceID: m.Workspace.ID, HelpCenterID: helpCenter, Hostname: host, Path: path,
			VerificationToken: strings.ToLower(str.Random(32)), Now: now,
		})
		if err != nil {
			return fmt.Errorf("create help center subfolder: %w", err)
		}
		out = s.dress(h, row)
		s.known.Delete(strings.ToLower(h.Subdomain))
		return nil
	})
	return out, err
}

/*
Recheck starts the folder's checks over, due at once, for a team that
just fixed its site.
*/
func (s *Subfolders) Recheck(ctx context.Context, m authz.Membership, helpCenter ids.UUID) (Subfolder, error) {
	if !m.Can("help_centers:manage") {
		return Subfolder{}, exceptions.ErrForbidden
	}
	return s.change(ctx, m, helpCenter, func(ctx context.Context, q *models.Queries, row models.HelpCenterSubfolder,
	) (models.HelpCenterSubfolder, error) {
		row, err := q.RestartHelpCenterSubfolderChecks(ctx, models.RestartHelpCenterSubfolderChecksParams{
			Now: s.Clock.Now(), WorkspaceID: m.Workspace.ID, ID: row.ID,
		})
		if err != nil {
			return row, fmt.Errorf("restart subfolder checks: %w", err)
		}
		return row, nil
	})
}

/*
Remove forgets the folder; links name the help center's other address
again.
*/
func (s *Subfolders) Remove(ctx context.Context, m authz.Membership, helpCenter ids.UUID) error {
	if !m.Can("help_centers:manage") {
		return exceptions.ErrForbidden
	}
	_, err := s.change(ctx, m, helpCenter, func(ctx context.Context, q *models.Queries, row models.HelpCenterSubfolder,
	) (models.HelpCenterSubfolder, error) {
		return row, forgetSubfolder(ctx, q, models.SetHelpCenterSubfolderURLParams{
			Now: s.Clock.Now(), WorkspaceID: m.Workspace.ID, ID: helpCenter,
		})
	})
	return err
}

/*
change runs fn on the help center's folder and returns it as fn left it.
*/
func (s *Subfolders) change(ctx context.Context, m authz.Membership, helpCenter ids.UUID,
	fn func(context.Context, *models.Queries, models.HelpCenterSubfolder) (models.HelpCenterSubfolder, error),
) (Subfolder, error) {
	var out Subfolder
	err := s.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)
		h, err := findHelpCenter(ctx, q, m.Workspace.ID, helpCenter)
		if err != nil {
			return err
		}
		row, err := q.FindHelpCenterSubfolder(ctx, models.FindHelpCenterSubfolderParams{
			WorkspaceID: m.Workspace.ID, HelpCenterID: helpCenter,
		})
		if errors.Is(err, database.ErrNotFound) {
			return ErrSubfolderNotFound
		}
		if err != nil {
			return fmt.Errorf("find help center subfolder: %w", err)
		}
		row, err = fn(ctx, q, row)
		out = s.dress(h, row)
		return err
	})
	return out, err
}

/*
checkAddress reads the site and folder out of an address, pasted with
its scheme or not, and refuses a malformed one, a host of the install
itself, and a folder that would hide the help center's own pages.
*/
func (s *Subfolders) checkAddress(raw string) (host, path string, err error) {
	raw = strings.TrimSpace(raw)
	if _, rest, found := strings.Cut(raw, "://"); found {
		raw = rest
	}
	name, folder, _ := strings.Cut(raw, "/")
	host, err = customdomain.Normalize(name)
	path = "/" + strings.TrimRight(folder, "/")
	if err != nil || path == "/" {
		return "", "", ErrSubfolderInvalid
	}
	if len(path) > maxSubfolderPath || !subfolderPath.MatchString(path) {
		return "", "", ErrSubfolderPath
	}
	first, _, _ := strings.Cut(path[1:], "/")
	if _, language := LocaleOfSegment(first); language || slices.Contains(ownPages(), first) {
		return "", "", ErrSubfolderReserved
	}
	if slices.Contains(s.Reserved, host) {
		return "", "", ErrSubfolderHost
	}
	for _, zone := range s.ReservedZones {
		if zone != "" && (host == zone || strings.HasSuffix(host, "."+zone)) {
			return "", "", ErrSubfolderHost
		}
	}
	return host, path, nil
}

/*
forgetSubfolder deletes the folder of the help center the parameters name
and stops links naming it.
*/
func forgetSubfolder(ctx context.Context, q *models.Queries, h models.SetHelpCenterSubfolderURLParams) error {
	if err := q.DeleteHelpCenterSubfolder(ctx, models.DeleteHelpCenterSubfolderParams{
		WorkspaceID: h.WorkspaceID, HelpCenterID: h.ID,
	}); err != nil {
		return fmt.Errorf("delete help center subfolder: %w", err)
	}
	h.SubfolderUrl = nil
	if err := q.SetHelpCenterSubfolderURL(ctx, h); err != nil {
		return fmt.Errorf("clear help center subfolder: %w", err)
	}
	return nil
}
