/*
|--------------------------------------------------------------------------
| Pending Installations
|--------------------------------------------------------------------------
|
| Someone can install a tool's app from the tool's own site, such as the
| Slack Marketplace, before they have an account here or while signed
| out. The install starts with no workspace, so the provider's grant
| waits as a pending installation: sealed in the cache for an hour,
| under a digest of the browser token the install cookie of the browser
| that approved it holds, never in an address. That browser signs in or
| signs up, picks the workspace, and the grant becomes the workspace's
| installation exactly as an install started inside the app would, once.
|
| A provider account another workspace already holds live is refused,
| never moved, and an Enterprise Grid organization install is refused
| before it waits at all.
|
*/

package integrations

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/cache"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/encryption"
	"github.com/dimmihq/dimmi/framework/fault"
	"github.com/dimmihq/dimmi/framework/hashing"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/log"
	"github.com/dimmihq/dimmi/framework/oauthclient"
	"github.com/dimmihq/dimmi/framework/support/str"

	"github.com/dimmihq/dimmi/app/actions/workspaces"
	appauth "github.com/dimmihq/dimmi/app/auth"
	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/integrations/oauth"
	"github.com/dimmihq/dimmi/app/models"
)

/*
PendingTTL is how long an install started from the provider's site
waits for a workspace.
*/
const PendingTTL = time.Hour

/*
browserTokenLength is how many characters a browser token has, about
256 random bits.
*/
const browserTokenLength = 43

/*
NewBrowserToken returns a fresh token naming the browser an install
from the provider's site starts in, for its install cookie.
*/
func NewBrowserToken() string {
	return str.Random(browserTokenLength)
}

/*
DirectBinding is what an install from the provider's site is bound to:
the browser token, never kept as it is.
*/
func DirectBinding(token string) string {
	return "install:" + digest(token)
}

/*
FinishPage is the page an install started from the provider's site
lands on, where the browser picks the workspace.
*/
func FinishPage(provider string) string {
	return "/" + provider + "/finish"
}

/*
pending is what waits in the cache, sealed: the provider, its grant,
who approved it and when it stops waiting.
*/
type pending struct {
	Provider  string            `json:"provider"`
	Grant     oauthclient.Grant `json:"grant"`
	Approver  oauth.Person      `json:"approver"`
	ExpiresAt time.Time         `json:"expires_at"`
}

/*
PendingView is what the browser that approved a pending installation
may read about it: the provider account, who approved it, when it stops
waiting, and the workspace that already holds the account live, ids.Nil()
for none.
*/
type PendingView struct {
	Provider    string
	Account     string
	AccountName string
	Approver    oauth.Person
	ExpiresAt   time.Time
	TakenBy     ids.UUID
}

/*
PendingInstallations keeps, shows and attaches installs started from a
provider's site.

Errors: [exceptions.ErrIntegrationPendingMissing] for a key that is
unknown, expired or used; [exceptions.ErrForbidden],
[exceptions.ErrIntegrationAccountTaken] and the install's own errors
when attaching.
*/
type PendingInstallations struct {
	*Services
	Install *CompleteCallback
	Grants  *CompleteMemberGrant
	Resolve *workspaces.ResolveWorkspace
}

/*
park keeps the grant of an install started from the provider's site
for the browser the token names. A grant the provider's rules refuse is
given back instead.
*/
func (s *Services) park(ctx context.Context, provider, token string, grant oauthclient.Grant) error {
	if token == "" {
		return exceptions.ErrIntegrationState
	}

	p, err := s.provider(provider)
	if err != nil {
		return err
	}

	if grant.Account == "" && p.Identify != nil && grant.Access != nil {
		if health, err := p.Identify(ctx, grant.Access.Value); err == nil {
			grant.Account, grant.AccountName = health.Account, health.AccountName
		}
	}

	if err := validate(p, grant); err != nil {
		s.revokeQuietly(ctx, provider, value(grant.Access))
		s.revokeQuietly(ctx, provider, value(grant.UserAccess))

		return err
	}

	var person oauth.Person
	if p.Approver != nil {
		if person, err = p.Approver(ctx, grant); err != nil {
			log.From(ctx).WarnContext(ctx, "name the approver of a pending installation", log.Err(err))
		}
	}

	record := pending{Provider: provider, Grant: grant, Approver: person, ExpiresAt: s.Clock.Now().Add(PendingTTL)}
	slot := encryption.Slot{Scope: encryption.Scope{Kind: "system"}, AAD: pendingAAD(token)}

	sealed, err := encryption.Seal(ctx, s.Keys, slot, record)
	if err != nil {
		return fmt.Errorf("seal pending installation: %w", err)
	}

	if err := s.Cache.Set(ctx, pendingCacheKey(token), sealed, PendingTTL); err != nil {
		return fmt.Errorf("keep pending installation: %w", err)
	}

	return nil
}

/*
Show returns the pending installation of the provider for the browser
the token names.
*/
func (a *PendingInstallations) Show(ctx context.Context, provider, token string) (PendingView, error) {
	record, err := a.load(ctx, provider, token)
	if err != nil {
		return PendingView{}, err
	}

	taken, err := a.takenBy(ctx, record)
	if err != nil {
		return PendingView{}, err
	}

	return PendingView{
		Provider: record.Provider, Account: record.Grant.Account, AccountName: record.Grant.AccountName,
		Approver: record.Approver, ExpiresAt: record.ExpiresAt, TakenBy: taken,
	}, nil
}

/*
Targets returns the workspaces the user could attach the pending
installation to: those where they manage integrations, or, when a
workspace already holds the account live, that one alone if they manage
integrations there.
*/
func (a *PendingInstallations) Targets(ctx context.Context, principal *appauth.Principal, provider, token string,
) ([]models.Workspace, error) {
	view, err := a.Show(ctx, provider, token)
	if err != nil {
		return nil, err
	}

	rows, err := models.New(a.DB).ListUserWorkspaces(ctx, principal.User.ID)
	if err != nil {
		return nil, fmt.Errorf("list workspaces of user: %w", err)
	}

	var out []models.Workspace

	for _, row := range rows {
		if view.TakenBy != ids.Nil() && row.WorkspaceID != view.TakenBy {
			continue
		}

		m, err := a.Resolve.Handle(ctx, workspaces.ResolveWorkspaceInput{
			Principal: principal, Named: models.PublicID(models.PrefixWorkspace, row.WorkspaceID), Writes: true,
		})
		if fault.CodeOf(err) != "" {
			continue
		}

		if err != nil {
			return nil, err
		}

		if m.Can(ManagePermission) {
			out = append(out, m.Workspace)
		}
	}

	return out, nil
}

/*
Attach makes the pending installation the workspace's installation,
announced to every feature as an install started inside the app would
be, and returns it. The approver's own token, when the provider issued
one, becomes the member's grant on it only when the member's verified
email is the approver's. It attaches once: a failed attach leaves the
grant waiting, or, refused for good, gives it back to the provider.
*/
func (a *PendingInstallations) Attach(ctx context.Context, m authz.Membership, provider, token string,
) (ids.UUID, error) {
	if err := requireManage(m); err != nil {
		return ids.Nil(), err
	}

	record, err := a.load(ctx, provider, token)
	if err != nil {
		return ids.Nil(), err
	}

	taken, err := a.takenBy(ctx, record)
	if err != nil {
		return ids.Nil(), err
	}

	if taken != ids.Nil() && taken != m.Workspace.ID {
		return ids.Nil(), exceptions.ErrIntegrationAccountTaken
	}

	if err := a.lock(ctx, token); err != nil {
		return ids.Nil(), err
	}

	id, err := a.Install.install(ctx, m, attempt{
		provider: provider, grant: record.Grant,
		payload: oauthclient.Payload{"features": strings.Join(a.Registry.FeatureNames(provider, nil), ",")},
	})
	if err != nil {
		a.failed(ctx, token, record, err)

		return ids.Nil(), err
	}

	a.link(ctx, m, id, record)
	a.spend(ctx, token)

	return id, nil
}

/*
failed settles an attach that did not go through. The account held
elsewhere and a passing fault leave the grant waiting for another try;
the grant is the provider's to keep then, since the provider hands the
same app token to every install of the account. Any other refusal is
final: the grant goes back to the provider and stops waiting.
*/
func (a *PendingInstallations) failed(ctx context.Context, token string, record pending, err error) {
	if fault.CodeOf(err) == "" || errors.Is(err, exceptions.ErrIntegrationAccountTaken) {
		a.unlock(ctx, token)

		return
	}

	a.revokeQuietly(ctx, record.Provider, value(record.Grant.Access))
	a.revokeQuietly(ctx, record.Provider, value(record.Grant.UserAccess))
	a.spend(ctx, token)
}

/*
errNotApprover is the member attaching not being, by verified email,
the person who approved the install at the provider.
*/
var errNotApprover = errors.New("member is not the approver")

/*
link keeps the approver's own token as the member's grant on the
installation, when the provider issued one and the member's verified
email is the approver's. Otherwise the token goes back to the provider.
The installation stands either way.
*/
func (a *PendingInstallations) link(ctx context.Context, m authz.Membership, id ids.UUID, record pending) {
	grant := record.Grant
	if grant.UserAccess == nil {
		return
	}

	err := a.inWorkspace(ctx, m.Workspace.ID, func(ctx context.Context, q *models.Queries, _ *database.Tx) error {
		if err := approvedBy(ctx, q, m, record); err != nil {
			return err
		}

		row, err := findInstallation(ctx, q, m.Workspace.ID, id)
		if err != nil {
			return err
		}

		if err := checkGrant(row, grant); err != nil {
			return err
		}

		return a.Grants.store(ctx, q, row, proof{member: m.Member.ID, grant: grant})
	})
	if err == nil {
		return
	}

	if !errors.Is(err, errNotApprover) {
		log.From(ctx).WarnContext(ctx, "link the approver of a pending installation", log.Err(err))
	}

	if a.linked(ctx, m.Workspace.ID, id, grant.UserID) {
		return
	}

	a.revokeQuietly(ctx, record.Provider, value(grant.UserAccess))
}

/*
linked reports whether the provider user already has a working grant
on the installation. A provider such as Slack hands the same token back
when that person approves again, so giving it back would cut the grant
they already have.
*/
func (a *PendingInstallations) linked(ctx context.Context, workspaceID, id ids.UUID, user string) bool {
	if user == "" {
		return false
	}

	found := false

	err := a.inWorkspace(ctx, workspaceID, func(ctx context.Context, q *models.Queries, _ *database.Tx) error {
		row, err := findInstallation(ctx, q, workspaceID, id)
		if err != nil {
			return err
		}

		grants, err := activeGrants(ctx, q, row, []string{user})
		found = len(grants) > 0

		return err
	})
	if err != nil {
		log.From(ctx).WarnContext(ctx, "check the approver's grant", log.Err(err))

		return true
	}

	return found
}

/*
approvedBy checks the member's verified email is the one of the person
who approved the install at the provider, [errNotApprover] otherwise.
*/
func approvedBy(ctx context.Context, q *models.Queries, m authz.Membership, record pending) error {
	if record.Grant.UserID == "" || record.Approver.Email == "" {
		return errNotApprover
	}

	approver, err := q.FindActiveMemberByVerifiedEmail(ctx, models.FindActiveMemberByVerifiedEmailParams{
		WorkspaceID: m.Workspace.ID, Email: record.Approver.Email,
	})
	if errors.Is(err, database.ErrNotFound) || (err == nil && approver.ID != m.Member.ID) {
		return errNotApprover
	}

	if err != nil {
		return fmt.Errorf("find approver: %w", err)
	}

	return nil
}

/*
Waiting reports whether the browser the token names has a pending
installation of the provider still waiting.
*/
func (s *Services) Waiting(ctx context.Context, provider, token string) bool {
	_, err := s.load(ctx, provider, token)

	return err == nil
}

/*
load opens the pending installation of the provider for the browser the
token names.
*/
func (s *Services) load(ctx context.Context, provider, token string) (pending, error) {
	if token == "" {
		return pending{}, exceptions.ErrIntegrationPendingMissing
	}

	sealed, err := s.Cache.Get(ctx, pendingCacheKey(token))
	if errors.Is(err, cache.ErrMiss) {
		return pending{}, exceptions.ErrIntegrationPendingMissing
	}

	if err != nil {
		return pending{}, fmt.Errorf("load pending installation: %w", err)
	}

	record, err := encryption.Open[pending](ctx, s.Keys, sealed, pendingAAD(token))
	if err != nil {
		return pending{}, fmt.Errorf("open pending installation: %w", err)
	}

	if record.Provider != provider || !s.Clock.Now().Before(record.ExpiresAt) {
		return pending{}, exceptions.ErrIntegrationPendingMissing
	}

	return record, nil
}

/*
attachLockTTL is how long one attach holds the pending installation
before another may try, should the first never finish.
*/
const attachLockTTL = time.Minute

/*
lock holds the pending installation for one attach, so only one of two
racing attaches goes through. The grant keeps waiting until the attach
spends it.
*/
func (a *PendingInstallations) lock(ctx context.Context, token string) error {
	locked, err := a.Cache.Add(ctx, pendingClaimKey(token), []byte{1}, attachLockTTL)
	if err != nil {
		return fmt.Errorf("lock pending installation: %w", err)
	}

	if !locked {
		return exceptions.ErrIntegrationPendingMissing
	}

	return nil
}

/*
unlock lets the next attach try the pending installation.
*/
func (a *PendingInstallations) unlock(ctx context.Context, token string) {
	if err := a.Cache.Delete(context.WithoutCancel(ctx), pendingClaimKey(token)); err != nil {
		log.From(ctx).WarnContext(ctx, "unlock pending installation", log.Err(err))
	}
}

/*
spend ends the pending installation: the lock stays for as long as the
grant could have waited, then the grant is forgotten.
*/
func (a *PendingInstallations) spend(ctx context.Context, token string) {
	ctx = context.WithoutCancel(ctx)

	if err := a.Cache.Set(ctx, pendingClaimKey(token), []byte{1}, PendingTTL); err != nil {
		log.From(ctx).WarnContext(ctx, "keep pending installation spent", log.Err(err))
	}

	if err := a.Cache.Delete(ctx, pendingCacheKey(token)); err != nil {
		log.From(ctx).WarnContext(ctx, "forget pending installation", log.Err(err))
	}
}

/*
takenBy returns the workspace that holds the pending installation's
account live through the same app, ids.Nil() for none.
*/
func (a *PendingInstallations) takenBy(ctx context.Context, record pending) (ids.UUID, error) {
	found, err := models.New(a.DB).RouteIntegrationInstallation(ctx, models.RouteIntegrationInstallationParams{
		Provider: record.Provider, AppID: record.Grant.App, AccountID: record.Grant.Account,
	})
	if errors.Is(err, database.ErrNotFound) {
		return ids.Nil(), nil
	}

	if err != nil {
		return ids.Nil(), fmt.Errorf("route pending installation: %w", err)
	}

	return found.WorkspaceID, nil
}

func pendingCacheKey(token string) string {
	return "integrations:pending:" + digest(token)
}

func pendingClaimKey(token string) string {
	return "integrations:pending-claimed:" + digest(token)
}

func pendingAAD(token string) []byte {
	return []byte("integrations.pending_installation:" + digest(token))
}

/*
digest is the SHA-256 of a browser token, hex encoded.
*/
func digest(token string) string {
	return hashing.SHA256Hex([]byte(token))
}
