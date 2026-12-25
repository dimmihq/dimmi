/*
|--------------------------------------------------------------------------
| GitHub Deliveries
|--------------------------------------------------------------------------
|
| A repository's webhook delivers issue changes, new comments,
| deployment statuses and pull requests, each told apart by its shape:
| a deployment status names its environment and whether it succeeded, a
| comment carries its issue, an issue change the issue itself, and a
| pull request the branch it merges into. Only a pull request that
| merged says anything, and comments on pull requests are left out.
|
*/

package trackers

import (
	"encoding/json"
	"strings"
)

/*
MergeHookKey is the key of an installation's metadata that says whether
a repository tells dimmi of its merges: true once its webhook does,
false when GitHub refused it.
*/
func MergeHookKey(repo string) string {
	return "github_merge_hook_" + strings.ToLower(repo)
}

/*
Unwatched lists the repositories GitHub refused a webhook on, so none of
their merges reach dimmi, as an installation's metadata remembers it.
*/
func Unwatched(metadata json.RawMessage, repos []string) []string {
	var facts map[string]any

	_ = json.Unmarshal(metadata, &facts)

	var out []string

	for _, repo := range repos {
		if there, known := facts[MergeHookKey(repo)].(bool); known && !there {
			out = append(out, repo)
		}
	}

	return out
}

/*
githubDelivery is a GitHub webhook payload.
*/
type githubDelivery struct {
	Action     string       `json:"action"`
	Issue      *githubIssue `json:"issue"`
	Repository struct {
		FullName      string `json:"full_name"`
		DefaultBranch string `json:"default_branch"`
	} `json:"repository"`
	PullRequest *struct {
		Merged bool `json:"merged"`
		Base   struct {
			Ref string `json:"ref"`
		} `json:"base"`
		Labels []struct {
			Name string `json:"name"`
		} `json:"labels"`
	} `json:"pull_request"`
	Comment *struct {
		Body string `json:"body"`
		User struct {
			Login string `json:"login"`
		} `json:"user"`
	} `json:"comment"`
	Status *struct {
		State       string `json:"state"`
		Environment string `json:"environment"`
	} `json:"deployment_status"`
}

/*
merged is the merge a pull request's delivery tells of, none for one
opened, changed or closed without merging.
*/
func (d githubDelivery) merged() []Event {
	pull := d.PullRequest
	if d.Action != "closed" || !pull.Merged {
		return nil
	}

	m := &Merge{Branch: pull.Base.Ref, IsDefault: pull.Base.Ref == d.Repository.DefaultBranch}
	for _, l := range pull.Labels {
		m.Labels = append(m.Labels, l.Name)
	}

	return []Event{{Kind: EventMerge, Repository: d.Repository.FullName, Merge: m}}
}

/*
Parse reads a GitHub delivery.
*/
func (*GitHub) Parse(body []byte) ([]Event, error) {
	var d githubDelivery
	if err := decode(body, &d); err != nil {
		return nil, err
	}

	repo := d.Repository.FullName

	switch {
	case d.Status != nil:
		return []Event{{
			Kind: EventDeployment, Repository: repo, Environment: d.Status.Environment,
			Succeeded: d.Status.State == "success",
		}}, nil
	case d.PullRequest != nil:
		return d.merged(), nil
	case d.Issue == nil || d.Issue.PullRequest != nil:
		return nil, nil
	case d.Comment != nil:
		if d.Action != "created" || stringsHasMarker(d.Comment.Body) {
			return nil, nil
		}

		is := d.Issue.issue(repo)

		return []Event{{
			Kind: EventComment, ExternalID: is.ExternalID, Body: d.Comment.Body, Author: d.Comment.User.Login,
		}}, nil
	default:
		is := d.Issue.issue(repo)

		return []Event{{Kind: EventIssue, ExternalID: is.ExternalID, Issue: &is}}, nil
	}
}

/*
stringsHasMarker reports dimmi's own impact comment, which never comes
back as a note.
*/
func stringsHasMarker(body string) bool {
	return len(body) >= len(impactMarker) && body[:len(impactMarker)] == impactMarker
}
