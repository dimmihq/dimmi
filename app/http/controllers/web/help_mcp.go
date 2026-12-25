/*
|--------------------------------------------------------------------------
| Help Centers Over MCP
|--------------------------------------------------------------------------
|
| Every help center answers AI assistants at /mcp under its own address,
| so a reader can add it to Claude, ChatGPT or Cursor and ask there. The
| three tools only read, and read what anyone can: a sign-in cookie is
| ignored, so an article kept to an audience never leaves through here.
| No tool asks the AI agent, since strangers would spend the team's AI
| budget. Assistants are not people reading, so nothing is counted.
|
| Search and fetch are named and shaped as ChatGPT's deep research and
| company knowledge expect, which only use a server that has both. An
| address under a language prefix reads the help center in that language.
|
*/

package web

import (
	"context"
	"errors"
	"fmt"
	"strings"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/mcp"

	"github.com/dimmihq/dimmi/app/actions/helpcenters"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
helpMCPPath is where a help center serves MCP, under its root.
*/
const helpMCPPath = "/mcp"

/*
helpMCPResults caps the articles one search returns.
*/
const helpMCPResults = 10

/*
notShelvedError refuses an id with nothing public behind it, telling the
assistant how to find one that exists. It answers in text alone: a tool
that declares its output may only send structured content of that shape,
and clients drop an answer that breaks it, message and all.
*/
type notShelvedError string

const (
	errNoPublicArticle notShelvedError = "No public article has this id. " +
		"Use an id that search or list_collections returned."
	errNoPublicCollection notShelvedError = "No public collection has this id. " +
		"Call list_collections without a collection to see them all."
)

/*
Error returns the refusal.
*/
func (e notShelvedError) Error() string { return string(e) }

/*
ToolResult returns the refusal as the assistant reads it.
*/
func (e notShelvedError) ToolResult() (string, any) { return string(e), nil }

/*
HelpMCPController serves a help center's public articles to AI
assistants. Public reads them as anyone sees them, Addresses names the
pages the tools link to, Version is the version the server reports and
MaxBody caps one message in bytes.
*/
type HelpMCPController struct {
	Public    *helpcenters.Public
	Addresses helpcenters.Addresses
	Errors    fhttp.Errors
	Version   string
	MaxBody   int64
}

/*
Serve answers one MCP message to the help center the address names. The
server is made for the request, since its name, language and articles
are that help center's.
*/
func (c *HelpMCPController) Serve(w fhttp.ResponseWriter, r *fhttp.Request) {
	locale := readingLocale(r.Context())

	snap, err := c.Public.LoadIn(r.Context(), r.PathValue("center"), locale)
	if errors.Is(err, helpcenters.ErrNoHelpCenter) || (err == nil && !readsIn(snap.HelpCenter, locale)) {
		err = exceptions.ErrNotFound
	}

	if err != nil {
		c.Errors.Render(w, r, err)

		return
	}

	s, err := c.server(snap)
	if err != nil {
		c.Errors.Render(w, r, err)

		return
	}

	s.HTTPHandler(mcp.Options{Public: true, MaxBody: c.MaxBody}).ServeHTTP(w, r)
}

/*
readsIn reports whether an address with the language's prefix, or none,
leads anywhere in the help center.
*/
func readsIn(h models.HelpCenter, locale string) bool {
	return locale == "" || locale == h.Locale || helpcenters.OffersLocale(h, locale)
}

/*
server builds the help center's MCP server.
*/
func (c *HelpMCPController) server(snap helpcenters.Snapshot) (*mcp.Server, error) {
	h := snap.HelpCenter
	name := oneLine(h.Name)
	s := mcp.New(mcp.ServerOptions{
		Name: h.Subdomain + "-help-center", Title: name, Version: c.Version, Errors: c.Errors,
		Instructions: "The public help center of " + name + ". To answer a question about " + name +
			", search it, fetch the articles that fit, and link the article you answered from. " +
			"If no article answers, say so instead of guessing.",
	})
	shelf := helpShelf{
		site: &site{snap: snap}, public: c.Public, root: c.Addresses.Root(h) + prefixOf(h, snap.Locale),
	}

	return s, errors.Join(
		mcp.Tool(s, readTool("search", "Search articles",
			"Searches the help center of "+name+" and returns the articles that match best, best first. "+
				"Pass an id to fetch to read the whole article."), shelf.search),
		mcp.Tool(s, readTool("fetch", "Read an article",
			"Returns one article of the help center of "+name+" in full, as Markdown."), shelf.fetch),
		mcp.Tool(s, readTool("list_collections", "List collections",
			"Lists the collections the help center of "+name+" sorts its articles into, and the articles in none. "+
				"Pass a collection to list what is inside it."), shelf.collections),
	)
}

/*
readTool describes a tool that only reads.
*/
func readTool(name, title, description string) mcp.ToolDef {
	return mcp.ToolDef{Name: name, Title: title, Description: description, ReadOnly: true, Idempotent: true}
}

/*
helpShelf is a help center's public articles as the tools read them,
with the address its pages start at.
*/
type helpShelf struct {
	*site
	public *helpcenters.Public
	root   string
}

/*
searchInput is the input of search.
*/
type searchInput struct {
	Query string `json:"query" jsonschema:"What to look for, in a few words, such as reset password."`
}

/*
foundArticle is an article search found.
*/
type foundArticle struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	URL        string `json:"url"`
	Text       string `json:"text"                 jsonschema:"The passage that matched."`
	Collection string `json:"collection,omitempty"`
}

/*
searchOutput is the output of search.
*/
type searchOutput struct {
	Results []foundArticle `json:"results"`
}

/*
search finds public articles.
*/
func (s helpShelf) search(ctx context.Context, in searchInput) (searchOutput, error) {
	out := searchOutput{Results: []foundArticle{}}

	query := strings.TrimSpace(in.Query)
	if query == "" {
		return out, nil
	}

	rows, err := s.public.Search(ctx, helpcenters.Find{
		Center: s.snap.HelpCenter, Locale: s.snap.Locale, Query: query, Limit: helpMCPResults,
	})
	if err != nil {
		return out, fmt.Errorf("search help center: %w", err)
	}

	for _, r := range rows {
		out.Results = append(out.Results, foundArticle{
			ID: r.Slug, Title: r.Title, URL: s.root + "/articles/" + r.Slug, Text: plain(r.Snippet),
			Collection: s.collectionTitle(r.CollectionID),
		})
	}

	return out, nil
}

/*
fetchInput is the input of fetch.
*/
type fetchInput struct {
	ID string `json:"id" jsonschema:"The article's id from search or list_collections, or its address."`
}

/*
fetchedArticle is the output of fetch.
*/
type fetchedArticle struct {
	ID       string            `json:"id"`
	Title    string            `json:"title"`
	Text     string            `json:"text"     jsonschema:"The whole article, as Markdown."`
	URL      string            `json:"url"`
	Metadata map[string]string `json:"metadata"`
}

/*
fetch reads one public article.
*/
func (s helpShelf) fetch(_ context.Context, in fetchInput) (fetchedArticle, error) {
	at := s.find(slugOf(in.ID))
	if at < 0 {
		return fetchedArticle{}, errNoPublicArticle
	}

	a := s.snap.Articles[at]
	out := fetchedArticle{
		ID: a.Slug, Title: a.Title, Text: strings.TrimSpace(a.BodyMarkdown), URL: s.root + "/articles/" + a.Slug,
		Metadata: map[string]string{"updated": day(a.VersionCreatedAt)},
	}

	if text := deref(a.Description); text != "" {
		out.Metadata["description"] = text
	}

	if title := s.collectionTitle(a.CollectionID); title != "" {
		out.Metadata["collection"] = title
	}

	return out, nil
}

/*
slugOf reads an article's slug from its id or from its page's address.
*/
func slugOf(id string) string {
	id = strings.TrimSpace(id)
	if _, page, ok := strings.Cut(id, "/articles/"); ok {
		id = page
	}

	if end := strings.IndexAny(id, "?#/"); end >= 0 {
		id = id[:end]
	}

	return strings.TrimSuffix(id, ".md")
}

/*
collectionsInput is the input of list_collections.
*/
type collectionsInput struct {
	Collection string `json:"collection,omitempty" jsonschema:"The id of a collection to list what is inside it."`
}

/*
listedCollection is a collection in a list.
*/
type listedCollection struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	URL         string `json:"url"`
	Articles    int    `json:"articles"              jsonschema:"How many articles it holds at any depth."`
}

/*
listedArticle is an article in a list.
*/
type listedArticle struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	URL         string `json:"url"`
}

/*
collectionsOutput is the output of list_collections: what sits directly
in the collection asked for, or at the top of the help center.
*/
type collectionsOutput struct {
	Collections []listedCollection `json:"collections"`
	Articles    []listedArticle    `json:"articles"`
}

/*
collections lists the public collections and articles directly inside a
collection, or at the top of the help center.
*/
func (s helpShelf) collections(_ context.Context, in collectionsInput) (collectionsOutput, error) {
	out := collectionsOutput{Collections: []listedCollection{}, Articles: []listedArticle{}}

	children := s.Collections()

	if slug := strings.TrimSpace(in.Collection); slug != "" {
		inside, _, ok := s.Collection(slug)
		if !ok {
			return out, errNoPublicCollection
		}

		children = inside.Children
		for _, a := range inside.Articles {
			out.Articles = append(out.Articles, s.listed(a.Slug, a.Title, a.Description))
		}
	} else {
		for _, a := range s.snap.Articles {
			if s.collectionTitle(a.CollectionID) == "" {
				out.Articles = append(out.Articles, s.listed(a.Slug, a.Title, deref(a.Description)))
			}
		}
	}

	for _, child := range children {
		out.Collections = append(out.Collections, listedCollection{
			ID: child.Slug, Title: child.Title, Description: child.Description,
			URL: s.root + "/collections/" + child.Slug, Articles: child.Count,
		})
	}

	return out, nil
}

/*
listed is an article as lists show it.
*/
func (s helpShelf) listed(slug, title, description string) listedArticle {
	return listedArticle{ID: slug, Title: title, Description: description, URL: s.root + "/articles/" + slug}
}
