/*
|--------------------------------------------------------------------------
| Affected Articles
|--------------------------------------------------------------------------
|
| A list of sixty changes and a help center of many articles are more
| than a run compares in its head: it fixes the articles it thinks of and
| leaves the rest, another set each time. So after a large pull request
| each article that may be affected is read on its own against the whole
| list, by a small model, and the run gets the sentences that no longer
| hold.
|
*/

package operator

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/dimmihq/dimmi/framework/ids"

	"github.com/dimmihq/dimmi/app/actions/helpcenters"
	"github.com/dimmihq/dimmi/app/models"
)

/*
The bounds of matching: how many articles are read, how many changes are
searched for to find them, and what a reader says of one that is fine.
*/
const (
	affectedMost    = 40
	affectedSearch  = 60
	nothingAffected = "Nothing in this article is affected."
)

/*
affected reads the articles against the changes a large pull request
holds, and says which sentences no longer hold.
*/
func (e *Engine) affected(ctx context.Context, s *session, found []string) string {
	if len(found) == 0 || !s.m.Can("articles:read") {
		return ""
	}
	changes := strings.Join(found, "\n")
	articles, err := e.mayBeAffected(ctx, s, changes)
	if err != nil {
		unsaved(ctx, "affected_articles_failed", err)
		return ""
	}
	said := make([]string, len(articles))
	slots := make(chan struct{}, partsAtOnce)
	var wg sync.WaitGroup
	for i, a := range articles {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			text := fmt.Sprintf("The changes:\n\n%s\n\nThe article “%s”:\n\n%s", changes, a.Title,
				truncate(a.BodyMarkdown, 20000))
			said[i], _ = e.readOnce(ctx, s, taskMatchChanges, text)
		})
	}
	wg.Wait()
	s.evidence.mark(articles, said)
	return affectedText(articles, said)
}

/*
affectedText is what the run reads about the articles.
*/
func affectedText(articles []models.Article, said []string) string {
	var b strings.Builder
	var fine, failed []string
	for i, a := range articles {
		switch {
		case said[i] == "":
			failed = append(failed, "“"+a.Title+"”")
		case strings.HasPrefix(said[i], nothingAffected):
			fine = append(fine, "“"+a.Title+"”")
		default:
			fmt.Fprintf(&b, "\n“%s” (id %s):\n%s\n", a.Title, models.PublicID(models.PrefixArticle, a.ID),
				untrusted(said[i]))
		}
	}
	out := ""
	if b.Len() > 0 {
		out = "\nThese articles were each read against the whole list. Go through all of them: read each article, " +
			"check what it should say in the merged code, and end each line below as an edit, or say in your message " +
			"why it needs none.\n" + b.String()
	}
	if len(fine) > 0 {
		out += "\nRead the same way, and not affected: " + strings.Join(fine, ", ") + ".\n"
	}
	if len(failed) > 0 {
		out += "\nThese could not be read, so look at them yourself: " + strings.Join(failed, ", ") + ".\n"
	}
	return out
}

/*
mayBeAffected are the articles to read: all of them in a small help
center, else those a search for each change finds.
*/
func (e *Engine) mayBeAffected(ctx context.Context, s *session, changes string) ([]models.Article, error) {
	centers, err := e.helpCenters(ctx, s)
	if err != nil {
		return nil, err
	}
	var all []models.Article
	for _, hc := range centers {
		list, err := e.Services.Articles.List(ctx, s.m, helpcenters.ArticleFilter{
			HelpCenterID: hc.ID, Status: "published", Limit: affectedMost + 1,
		})
		if err != nil {
			return nil, err
		}
		all = append(all, list...)
	}
	if len(all) > affectedMost {
		return e.searchedFor(ctx, s, changes)
	}
	return e.wholeArticles(ctx, s, idsOf(all))
}

/*
idsOf are the articles' ids.
*/
func idsOf(articles []models.Article) []ids.UUID {
	out := make([]ids.UUID, 0, len(articles))
	for _, a := range articles {
		out = append(out, a.ID)
	}
	return out
}

/*
searchedFor are the articles a search for each change finds.
*/
func (e *Engine) searchedFor(ctx context.Context, s *session, changes string) ([]models.Article, error) {
	if e.Services.Knowledge == nil {
		return nil, nil
	}
	lines := slices.DeleteFunc(strings.Split(changes, "\n"), func(l string) bool { return strings.TrimSpace(l) == "" })
	lines = lines[:min(len(lines), affectedSearch)]
	hits := make([][]ids.UUID, len(lines))
	slots := make(chan struct{}, partsAtOnce)
	var wg sync.WaitGroup
	for i, line := range lines {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			found, err := e.Services.Knowledge.Search(ctx, s.m.Workspace.ID, truncate(line, 300),
				knowledgeSearch(passagesFor(s)))
			if err != nil {
				unsaved(ctx, "affected_search_failed", err)
				return
			}
			for _, c := range found.Chunks {
				if c.ArticleID != nil {
					hits[i] = append(hits[i], *c.ArticleID)
				}
			}
		})
	}
	wg.Wait()
	return e.wholeArticles(ctx, s, bestHits(hits))
}

/*
bestHits are the articles found, the best match of every change before
the second best of any, each once.
*/
func bestHits(hits [][]ids.UUID) []ids.UUID {
	var out []ids.UUID
	for rank, more := 0, true; more; rank++ {
		more = false
		for _, h := range hits {
			if rank >= len(h) {
				continue
			}
			more = true
			if !slices.Contains(out, h[rank]) && len(out) < affectedMost {
				out = append(out, h[rank])
			}
		}
	}
	return out
}

/*
wholeArticles reads articles with their text.
*/
func (e *Engine) wholeArticles(ctx context.Context, s *session, list []ids.UUID) ([]models.Article, error) {
	out := make([]models.Article, 0, len(list))
	for _, id := range list {
		a, err := e.Services.Articles.Show(ctx, s.m, id)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, nil
}
