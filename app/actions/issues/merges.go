/*
|--------------------------------------------------------------------------
| Watching For Merges
|--------------------------------------------------------------------------
|
| A routine that runs when code merges needs its repositories to tell
| dimmi of their pull requests. Each gets the webhook linked issues use,
| or has pull requests added to the one it has. GitHub lets only an
| admin of a repository do that, so a refusal is remembered on the
| installation, where the routine's page reads it, and tried again on the
| routine's next scheduled run or when it is saved.
|
*/

package issues

import (
	"context"
	"errors"
	"fmt"

	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/log"

	"github.com/dimmihq/dimmi/app/integrations/trackers"
)

/*
WatchMerges has the repositories of a GitHub installation deliver their
pull requests. It returns an error only for a failure worth trying
again: a repository that refuses the webhook is remembered instead.
*/
func (s *Issues) WatchMerges(ctx context.Context, ws, installation ids.UUID, repos []string) error {
	tl, err := s.toolFor(ctx, ws, installation)
	if errors.Is(err, ErrInstallation) {
		return nil
	}

	if err != nil {
		return err
	}

	github, ok := tl.tracker.(*trackers.GitHub)
	if !ok {
		return nil
	}

	facts := map[string]any{}

	var failed []error

	for _, repo := range repos {
		key := trackers.MergeHookKey(repo)
		if done, _ := tl.call.Meta[key].(bool); done {
			continue
		}

		err := s.hookMerges(ctx, tl, github, repo)
		facts[key] = err == nil

		if err == nil {
			continue
		}

		log.From(ctx).WarnContext(ctx, "watch github merges", log.String("repository", repo), log.Err(err))

		if !refused(err) {
			failed = append(failed, err)
		}
	}

	if len(facts) > 0 {
		s.remember(ctx, tl.row, facts)
	}

	return errors.Join(failed...)
}

/*
errNoSecret says the install has no secret to sign a webhook with.
*/
var errNoSecret = errors.New("issues: no GitHub webhook secret is set")

/*
hookMerges adds the webhook to one repository.
*/
func (s *Issues) hookMerges(ctx context.Context, tl tool, github *trackers.GitHub, repo string) error {
	secret := s.Services.Trackers.GitHubWebhookSecret
	if secret == "" {
		return errNoSecret
	}

	err := github.Subscribe(ctx, tl.call, trackers.Hook{
		Repository: repo, URL: s.WebhookURL(tl.row), Secret: secret, Pulls: true,
	})
	if err != nil {
		return fmt.Errorf("watch merges of %s: %w", repo, err)
	}

	return nil
}

/*
refused reports a failure trying again will not mend: no secret, or
GitHub saying the account may not touch the repository's webhooks,
which it words as the repository not being there.
*/
func refused(err error) bool {
	return errors.Is(err, errNoSecret) || errors.Is(err, trackers.ErrAuth) || errors.Is(err, trackers.ErrNotFound)
}
