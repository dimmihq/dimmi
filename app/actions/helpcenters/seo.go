/*
|--------------------------------------------------------------------------
| Search And Sharing
|--------------------------------------------------------------------------
|
| What an article tells search engines and link previews: a title of its
| own for search results, whether search engines skip it, and the picture
| shown when its link is shared. These are part of the working copy, so
| they go live when the article is published and come back when a version
| is restored. A translation follows its source, apart from the search
| title, which is written in the source's language.
|
*/

package helpcenters

import (
	"encoding/json"
	"net/url"
	"regexp"
	"strings"

	"github.com/dimmihq/dimmi/framework/fault"
)

/*
The longest search title, in characters, and picture address, in bytes.
*/
const (
	maxSearchTitle = 150
	maxImageURL    = 2048
)

/*
Failures of an article's search and sharing settings.
*/
var (
	ErrSearchTitleTooLong = fault.New(fault.Invalid, "seo_title_too_long",
		"Search titles are at most 150 characters.").OnField("seo.title")
	ErrSocialImageInvalid = fault.New(fault.Invalid, "seo_image_invalid",
		"Use an https address, or a picture uploaded to this help center.").OnField("seo.image_url")
)

/*
keptImage is the path of a picture uploaded to a help center.
*/
var keptImage = regexp.MustCompile(`^/` + ImageDir +
	`/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\.(png|jpg|gif)$`)

/*
SEO is an article's search and sharing settings as they are stored.
Title is empty to use the article's own, and ImageURL to draw a picture
from it.
*/
type SEO struct {
	Title    string `json:"title,omitempty"`
	NoIndex  bool   `json:"noindex,omitempty"`
	ImageURL string `json:"image_url,omitempty"`
}

/*
SEOChange is a change to them; nil leaves a setting as it is, and an
empty text clears it.
*/
type SEOChange struct {
	Title    *string
	NoIndex  *bool
	ImageURL *string
}

/*
SEOOf reads stored settings.
*/
func SEOOf(raw json.RawMessage) SEO {
	var out SEO
	_ = json.Unmarshal(raw, &out)

	return out
}

/*
raw writes the settings as they are stored.
*/
func (s SEO) raw() json.RawMessage {
	out, err := json.Marshal(s)
	if err != nil {
		return json.RawMessage(`{}`)
	}

	return out
}

/*
over writes the change over the settings, refusing a title too long and
a picture that is neither an https address nor one uploaded here.
*/
func (c SEOChange) over(s SEO) (SEO, error) {
	keep(&s.NoIndex, c.NoIndex)
	if c.Title != nil {
		s.Title = strings.TrimSpace(*c.Title)
		if len([]rune(s.Title)) > maxSearchTitle {
			return s, ErrSearchTitleTooLong
		}
	}
	if c.ImageURL != nil {
		s.ImageURL = strings.TrimSpace(*c.ImageURL)
		if s.ImageURL != "" && !keptImage.MatchString(s.ImageURL) && !webImage(s.ImageURL) {
			return s, ErrSocialImageInvalid
		}
	}

	return s, nil
}

/*
webImage reports whether the text is a full https address.
*/
func webImage(raw string) bool {
	u, err := url.Parse(raw)

	return err == nil && len(raw) <= maxImageURL && u.Scheme == "https" && u.Host != "" && u.User == nil
}

/*
seoInTranslation is what a translation takes from its source: all but
the search title.
*/
func seoInTranslation(raw json.RawMessage) json.RawMessage {
	s := SEOOf(raw)
	s.Title = ""

	return s.raw()
}
