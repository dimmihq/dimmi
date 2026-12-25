/*
|--------------------------------------------------------------------------
| Search And Sharing Tags
|--------------------------------------------------------------------------
|
| What an article's page tells link previews and search engines beyond
| its title: the picture to show, and what the page is in schema.org's
| terms, an article by its author and publisher and the trail to it.
|
*/

package helpcenter

import (
	"encoding/json"
	"html"
	"strconv"
	"strings"
	"time"
)

/*
Image is a picture by its full address, with its size in pixels when
known.
*/
type Image struct {
	URL    string
	Width  int
	Height int
}

/*
previewTags are what a link preview shows of an article: its picture,
its kind and its address. Pages about no article have none.
*/
func (c Center) previewTags(p PageVars, m Meta) string {
	if m.Article == nil {
		return ""
	}
	var b strings.Builder
	property := func(name, value string) {
		b.WriteString(`<meta property="` + name + `" content="` + html.EscapeString(value) + `">`)
	}
	property("og:type", "article")
	if c.Canonical != "" {
		property("og:url", c.Canonical)
	}
	if p.ImageURL == "" {
		return b.String()
	}
	property("og:image", p.ImageURL)
	if m.Image.Width > 0 {
		property("og:image:width", strconv.Itoa(m.Image.Width))
		property("og:image:height", strconv.Itoa(m.Image.Height))
	}
	property("og:image:alt", m.Article.Title)
	b.WriteString(`<meta name="twitter:card" content="summary_large_image">`)

	return b.String()
}

/*
schemaThing is a person, an organization or a picture in schema.org's
terms.
*/
type schemaThing struct {
	Type string `json:"@type"`
	Name string `json:"name,omitempty"`
	Logo string `json:"logo,omitempty"`
}

/*
schemaArticle is an article in schema.org's terms.
*/
type schemaArticle struct {
	Type        string       `json:"@type"`
	Headline    string       `json:"headline"`
	Description string       `json:"description,omitempty"`
	Image       string       `json:"image,omitempty"`
	URL         string       `json:"url"`
	Language    string       `json:"inLanguage,omitempty"`    //nolint:tagliatelle // schema.org names it so
	Published   string       `json:"datePublished,omitempty"` //nolint:tagliatelle // schema.org names it so
	Modified    string       `json:"dateModified,omitempty"`  //nolint:tagliatelle // schema.org names it so
	Author      *schemaThing `json:"author,omitempty"`
	Publisher   schemaThing  `json:"publisher"`
}

/*
schemaTrail is the trail to a page in schema.org's terms.
*/
type schemaTrail struct {
	Type  string       `json:"@type"`
	Items []schemaStep `json:"itemListElement"` //nolint:tagliatelle // schema.org names it so
}

/*
schemaStep is a step of a trail, counted from 1.
*/
type schemaStep struct {
	Type     string `json:"@type"`
	Position int    `json:"position"`
	Name     string `json:"name"`
	Item     string `json:"item"`
}

/*
articleSchema describes the article and the trail to it for search
engines, nothing for a page without a canonical address. The JSON
escapes <, > and &, so no title can end the script. It is data, which no
browser runs, so it needs no nonce.
*/
func (c Center) articleSchema(p PageVars, a Article) string {
	root, ok := strings.CutSuffix(c.Canonical, "/articles/"+a.Slug)
	if !ok {
		return ""
	}
	about := schemaArticle{
		Type: "Article", Headline: a.Title, Description: a.Description, Image: p.ImageURL, URL: c.Canonical,
		Language: c.Locale, Modified: moment(a.Updated),
		Publisher: schemaThing{Type: "Organization", Name: c.Name, Logo: c.Mark},
	}
	if a.Published != nil {
		about.Published = moment(*a.Published)
	}
	if a.Author.Name != "" {
		about.Author = &schemaThing{Type: "Person", Name: a.Author.Name}
	}
	trail := schemaTrail{Type: "BreadcrumbList"}
	step := func(name, address string) {
		trail.Items = append(trail.Items, schemaStep{
			Type: "ListItem", Position: len(trail.Items) + 1, Name: name, Item: address,
		})
	}
	step(c.Name, root+"/")
	for _, t := range a.Trail {
		step(t.Title, root+t.Path)
	}
	step(a.Title, c.Canonical)

	out, err := json.Marshal(map[string]any{"@context": "https://schema.org", "@graph": []any{about, trail}})
	if err != nil {
		return ""
	}

	return `<script type="application/ld+json">` + string(out) + `</script>`
}

/*
moment writes a time as schema.org reads it, empty for none.
*/
func moment(t time.Time) string {
	if t.IsZero() {
		return ""
	}

	return t.UTC().Format(time.RFC3339)
}
