/*
|--------------------------------------------------------------------------
| Code In A Chat
|--------------------------------------------------------------------------
|
| A teammate who asks whether an article is still right needs the same
| code a routine reads. A chat may read it too, but only repositories an
| admin already picked for a routine, and only for a teammate who may
| read that routine's own runs. Nothing new is opened by asking.
|
*/

package operator

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/dimmihq/dimmi/app/models"
)

/*
routinesRead bounds the routines a chat's repositories come from.
*/
const routinesRead = 100

/*
loadRepos finds the repositories a chat may read the code of.
*/
func (e *Engine) loadRepos(ctx context.Context, q *models.Queries, s *session) error {
	if e.Services.GitHub == nil {
		return nil
	}
	rows, err := q.ListOperatorRoutines(ctx, models.ListOperatorRoutinesParams{
		WorkspaceID: s.m.Workspace.ID, RowLimit: routinesRead,
	})
	if err != nil {
		return fmt.Errorf("list routines: %w", err)
	}
	for _, r := range rows {
		scope := ScopeOf(r.Scope).GitHub
		if scope != nil && len(scope.Repositories) > 0 && RoutineReadable(s.m, r) &&
			slices.Contains(r.ToolGroups, RoutineGroupGitHub) {
			s.repos = append(s.repos, *scope)
		}
	}
	s.code = &codebase{}
	return nil
}

/*
chatRepository checks a repository is one the chat may read.
*/
func (s *session) chatRepository(name string) (*GitHubScope, string, error) {
	for i := range s.repos {
		for _, repo := range s.repos[i].Repositories {
			if strings.EqualFold(repo, name) {
				return &s.repos[i], repo, nil
			}
		}
	}
	return nil, "", fmt.Errorf("%w: %q is not a repository you may read here, which are %s", errBadArguments, name,
		strings.Join(s.repoNames(), ", "))
}

/*
repoNames are the repositories the run may read, each once.
*/
func (s *session) repoNames() []string {
	var out []string
	scopes := s.repos
	if s.routine != nil && s.routine.scope.GitHub != nil {
		scopes = []GitHubScope{*s.routine.scope.GitHub}
	}
	for _, scope := range scopes {
		for _, repo := range scope.Repositories {
			if !slices.Contains(out, repo) {
				out = append(out, repo)
			}
		}
	}
	return out
}
