/*
|--------------------------------------------------------------------------
| Routines That Run On A Merge
|--------------------------------------------------------------------------
|
| GitHub tells dimmi when a pull request merges, and the routines that
| asked for it run ten minutes later, so merges close together share one
| run. The schedule keeps going beside it and picks up any merge whose
| webhook never came.
|
| Most merges change nothing a customer sees, so a run a merge started
| looks before it spends. Ignored labels, tests, lockfiles and pull
| requests an earlier run read are dropped without asking a model. What
| is left goes to one small question on titles and file names, and only
| a sure "internal" ends the run. Whatever cannot be told, because
| GitHub or the model did not answer, is left for the run to read.
|
*/

package operator

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/ai/aidecision"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/app/support/prompts"
)

/*
The bounds of running on a merge: how long after the merge the run
starts, how long a merge waits again when the routine is still running,
how far before the last run the look at merges starts, since that run
listed its pull requests some time before it ended, how many pull
requests it looks at before it leaves them all to the run, how many
files it names of each, and the most text the question may hold, since
the model reads only the end of a longer one.
*/
const (
	mergeWait     = 10 * time.Minute
	mergeBusyWait = 5 * time.Minute
	mergeOverlap  = 20 * time.Minute
	pullsLooked   = 20
	filesNamed    = 15
	lookLength    = 7500
)

/*
Merged is a pull request that merged: the workspace and GitHub
connection it reached, its repository, the branch it merged into,
whether that is the default one, and its labels.
*/
type Merged struct {
	WorkspaceID    ids.UUID
	InstallationID ids.UUID
	Repository     string
	Branch         string
	IsDefault      bool
	Labels         []string
}

/*
WatchMerges queues the job that has a scope's repositories tell dimmi of
their merges, in the transaction that saved the routine.
*/
type WatchMerges func(ctx context.Context, tx *database.Tx, workspaceID ids.UUID, scope GitHubScope) error

/*
PullMerged has every routine that watches the repository run soon.
*/
func (e *Engine) PullMerged(ctx context.Context, m Merged) error {
	e.prepare()
	at := e.Clock.Now().Add(mergeWait)
	ctx = tenancy.With(ctx, m.WorkspaceID.String())
	return e.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		q := models.New(tx)
		rows, err := q.ListOperatorRoutinesOnMerge(ctx, models.ListOperatorRoutinesOnMergeParams{
			WorkspaceID: m.WorkspaceID, InstallationID: m.InstallationID.String(),
		})
		if err != nil {
			return fmt.Errorf("list routines on merge: %w", err)
		}
		for _, r := range rows {
			if !ScopeOf(r.Scope).GitHub.watches(m) {
				continue
			}
			if err := q.SetOperatorRoutineMergeRunOnce(ctx, models.SetOperatorRoutineMergeRunOnceParams{
				WorkspaceID: r.WorkspaceID, ID: r.ID, MergeRunAt: at,
			}); err != nil {
				return fmt.Errorf("set routine merge run: %w", err)
			}
		}
		return nil
	})
}

/*
watches reports whether a merge is one the scope runs on: one of its
repositories, its branch or the default one when it names none, and no
ignored label.
*/
func (g *GitHubScope) watches(m Merged) bool {
	if g == nil || !g.RunOnMerge || ignored(m.Labels, g.IgnoreLabels) {
		return false
	}
	if g.BaseBranch == "" && !m.IsDefault || g.BaseBranch != "" && g.BaseBranch != m.Branch {
		return false
	}
	return slices.ContainsFunc(g.Repositories, func(r string) bool { return strings.EqualFold(r, m.Repository) })
}

/*
runsOnMerge reports whether the routine still asks to run on a merge.
*/
func runsOnMerge(r models.OperatorRoutine) bool {
	g := ScopeOf(r.Scope).GitHub
	return g != nil && g.RunOnMerge
}

/*
queueMerged queues the run a merge asked for, unless the schedule came
too, whose run covers it. While the routine is still running the merge
waits instead.
*/
func (e *Engine) queueMerged(ctx context.Context, tx *database.Tx, r models.OperatorRoutine, now slot) error {
	var again *time.Time
	if now.busy && runsOnMerge(r) {
		again = new(now.at.Add(mergeBusyWait))
	}
	err := models.New(tx).SetOperatorRoutineMergeRun(ctx, models.SetOperatorRoutineMergeRunParams{
		WorkspaceID: r.WorkspaceID, ID: r.ID, MergeRunAt: again,
	})
	if err != nil {
		return fmt.Errorf("settle routine merge: %w", err)
	}
	if now.scheduled || now.busy || !runsOnMerge(r) {
		return nil
	}
	return e.queueRun(ctx, tx, now.push, models.CreateOperatorRoutineRunParams{
		WorkspaceID: r.WorkspaceID, RoutineID: r.ID, Trigger: TriggerScheduled, Status: "queued", OnMerge: true,
		Now: now.at,
	})
}

/*
The options of the question whether customers would see a merge.
*/
const (
	mergeVisible  = "visible"
	mergeInternal = "internal"
)

/*
nothingToSee says why a run a merge started has nothing to do, empty
when it has, when it cannot be told, and for every other run.
*/
func (e *Engine) nothingToSee(ctx context.Context, s *session) string {
	if !s.routine.run.OnMerge || s.routine.scope.GitHub == nil || e.Services.GitHub == nil {
		return ""
	}
	pulls, ok := e.newPulls(ctx, s)
	switch {
	case !ok:
		return ""
	case len(pulls) == 0:
		return "The merged pull requests changed only tests, tooling or what an earlier run already read."
	}
	listed := strings.Join(pulls, "\n")
	if e.Services.Decisions == nil || len(listed) > lookLength {
		return ""
	}
	chosen, err := e.Services.Decisions.Choose(ctx, aidecision.Choice{
		Subject:      aidecision.Subject{WorkspaceID: s.m.Workspace.ID, Context: listed},
		Instructions: prompts.Task(taskMergeLook, nil),
		Options: []aidecision.Option{
			{ID: mergeVisible, Label: "Customers may notice", Description: "At least one pull request may change " +
				"what a customer sees, does, pays or can call through an API, or it is unclear."},
			{ID: mergeInternal, Label: "Internal only", Description: "Every pull request is internal work, such " +
				"as a refactor, tests, tooling or a dependency update."},
		},
	})
	if err != nil || chosen.OptionID != mergeInternal ||
		!aidecision.SureEnough(chosen.Confidence, aidecision.ConfidenceHigh) {
		return ""
	}
	return "The merged pull requests change nothing customers would notice."
}

/*
newPulls describes the merged pull requests no run has read yet that
touch more than tests and tooling, one line each. False means they could
not all be looked at.
*/
func (e *Engine) newPulls(ctx context.Context, s *session) ([]string, bool) {
	scope := s.routine.scope.GitHub
	since, _, _ := e.window(s)
	read := readPulls(s.routine.row.State)
	var out []string
	for _, repo := range scope.Repositories {
		pulls, err := e.Services.GitHub.MergedPulls(ctx, PullQuery{
			Installation: scope.InstallationID, Repo: repo, Branch: scope.BaseBranch,
			Since: since.Add(-mergeOverlap), Limit: pullsLooked + 1,
		})
		if err != nil || len(pulls) > pullsLooked {
			return nil, false
		}
		pulls = slices.DeleteFunc(pulls, func(p Pull) bool {
			return ignored(p.Labels, scope.IgnoreLabels) || slices.Contains(read[strings.ToLower(repo)], p.Number)
		})
		for _, p := range pulls {
			line, ok := e.lookAtPull(ctx, scope, repo, p.Number)
			if !ok {
				return nil, false
			}
			if line != "" {
				out = append(out, line)
			}
		}
	}
	return out, true
}

/*
lookAtPull describes one pull request, empty when it touches only tests and
tooling. False means it could not be read.
*/
func (e *Engine) lookAtPull(ctx context.Context, scope *GitHubScope, repo string, number int) (string, bool) {
	detail, err := e.Services.GitHub.PullDetail(ctx, scope.InstallationID, repo, number)
	if err != nil {
		return "", false
	}
	if internalPull(detail.Files) {
		return "", true
	}
	return pullLine(repo, detail), true
}

/*
readPulls are the numbers of the pull requests earlier runs read, by
repository in lower case, as the skill has them saved in the routine's
state. A state of another shape names none.
*/
func readPulls(state json.RawMessage) map[string][]int {
	var saved struct {
		Repos map[string]struct {
			Processed []int `json:"processed_prs"`
		} `json:"repos"`
	}
	if json.Unmarshal(state, &saved) != nil {
		return nil
	}
	out := make(map[string][]int, len(saved.Repos))
	for repo, r := range saved.Repos {
		out[strings.ToLower(repo)] = r.Processed
	}
	return out
}

/*
pullFilesRead is how many changed files GitHub returns at once; a pull
request with that many may have more.
*/
const pullFilesRead = 100

/*
internalPull reports whether every file a pull request changed is one no
customer meets.
*/
func internalPull(files []PullFile) bool {
	if len(files) == 0 || len(files) >= pullFilesRead {
		return false
	}
	return !slices.ContainsFunc(files, func(f PullFile) bool { return !internalFile(f.Name) })
}

/*
pullLine is a pull request in one line: its title and the files it
changed that count.
*/
func pullLine(repo string, p PullDetail) string {
	var names []string
	for _, f := range p.Files {
		if !internalFile(f.Name) {
			names = append(names, f.Name)
		}
	}
	line := fmt.Sprintf("- %s#%d %s | files: ", repo, p.Number, truncate(p.Title, 200))
	if more := len(names) - filesNamed; more > 0 {
		return line + strings.Join(names[:filesNamed], ", ") + fmt.Sprintf(" and %d more", more)
	}
	return line + strings.Join(names, ", ")
}
