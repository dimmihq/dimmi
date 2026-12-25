/*
|--------------------------------------------------------------------------
| Social Images
|--------------------------------------------------------------------------
|
| The picture a shared link to an article shows: the one the team chose,
| or a card with the article's title, the help center's logo and its
| brand color. Cards are drawn when first asked for and kept in memory,
| so articles published before cards existed have one too, and a new
| logo, color or title shows at once: the picture's address names what is
| on it. Only what anyone may read has a card, so an article kept to an
| audience never shows its title in one.
|
*/

package web

import (
	"context"
	stdimage "image"
	"strconv"
	"strings"
	"sync"
	"time"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/image"
	"github.com/dimmihq/dimmi/framework/memo"

	"github.com/dimmihq/dimmi/app/actions/helpcenters"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/app/support/socialcard"
	"github.com/dimmihq/dimmi/resources/views/helpcenter"
)

/*
SocialImageFile is the name of an article's card under its address.
*/
const SocialImageFile = "social.png"

/*
The most a logo may weigh and measure to be drawn on a card.
*/
const (
	maxLogoBytes  = 2 << 20
	maxLogoPixels = 4096 * 4096
)

/*
SocialCards draws cards and keeps the last few hundred. One is drawn at
a time, so a burst of new links never takes more than one processor.
*/
type SocialCards struct {
	disks   AvatarDisks
	kept    *memo.Cache[string, []byte]
	drawing sync.Mutex
}

/*
NewSocialCards returns the cards of help centers whose logos are on the
disks.
*/
func NewSocialCards(disks AvatarDisks) *SocialCards {
	return &SocialCards{
		disks: disks, kept: memo.New[string, []byte](memo.Options{Size: 300, TTL: 24 * time.Hour}),
	}
}

/*
png is the card's picture.
*/
func (s *SocialCards) png(ctx context.Context, card socialcard.Card) ([]byte, error) {
	key := card.Version()
	if kept, ok := s.kept.Get(key); ok {
		return kept, nil
	}
	logo := s.logo(ctx, card.Logo)

	s.drawing.Lock()
	defer s.drawing.Unlock()
	if kept, ok := s.kept.Get(key); ok {
		return kept, nil
	}
	out, err := card.Draw(logo)
	if err == nil {
		s.kept.Set(key, out)
	}

	return out, err
}

/*
logo reads the logo's picture, nil when there is none or it cannot be
read: a card without a logo beats no card.
*/
func (s *SocialCards) logo(ctx context.Context, path string) stdimage.Image {
	if path == "" {
		return nil
	}
	disk, err := s.disks.Default()
	if err != nil {
		return nil
	}
	file, err := disk.Open(ctx, path)
	if err != nil {
		return nil
	}
	defer func() { _ = file.Close() }()

	picture, _, err := image.Decode(file, image.Limits{MaxBytes: maxLogoBytes, MaxPixels: maxLogoPixels})
	if err != nil {
		return nil
	}

	return picture
}

/*
SocialImage serves an article's card.
*/
func (c *HelpCenterController) SocialImage(w fhttp.ResponseWriter, r *fhttp.Request) {
	snap, _, ok := c.discoverable(w, r)
	if !ok {
		return
	}
	s := &site{snap: snap}
	at := s.find(r.PathValue("slug"))
	if at < 0 {
		w.WriteHeader(fhttp.StatusNotFound)
		return
	}
	picture, err := c.Cards.png(r.Context(), s.card(snap.Articles[at]))
	if err != nil {
		c.Errors.Render(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Length", strconv.Itoa(len(picture)))
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(fhttp.StatusOK)
	_, _ = w.Write(picture)
}

/*
card is what an article's card shows.
*/
func (s *site) card(a models.ListPublishedArticlesRow) socialcard.Card {
	h := s.snap.HelpCenter

	return socialcard.Card{
		Title: a.Title, Name: h.Name, Brand: brandOf(helpcenters.SettingsOf(h)), Logo: s.snap.Logo,
	}
}

/*
socialImage is the picture a link to the article shows, on the help
center's canonical address: the team's own, or the article's card.
*/
func (s *site) socialImage(a models.ListPublishedArticlesRow, seo helpcenters.SEO) helpcenter.Image {
	switch {
	case strings.HasPrefix(seo.ImageURL, "/"):
		return helpcenter.Image{URL: s.at.root + seo.ImageURL}
	case seo.ImageURL != "":
		return helpcenter.Image{URL: seo.ImageURL}
	}
	address := s.at.root + prefixOf(s.snap.HelpCenter, s.snap.Locale) + "/articles/" + a.Slug + "/" + SocialImageFile

	return helpcenter.Image{
		URL: address + "?v=" + s.card(a).Version(), Width: socialcard.Width, Height: socialcard.Height,
	}
}
