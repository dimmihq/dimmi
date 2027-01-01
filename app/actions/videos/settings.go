/*
|--------------------------------------------------------------------------
| Video Settings
|--------------------------------------------------------------------------
|
| One set of choices for all of a workspace's videos, so they look and
| sound like they belong together: the voice and the language it speaks,
| what is behind the product, where captions go, the color things are
| pointed out in, the music, and how the workspace says its own words.
|
*/

package videos

import (
	"cmp"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/database"
	"github.com/dimmihq/dimmi/framework/fault"
	"github.com/dimmihq/dimmi/framework/ids"
	"github.com/dimmihq/dimmi/framework/tenancy"

	"github.com/dimmihq/dimmi/app/actions/helpcenters"
	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/auth/authz"
	"github.com/dimmihq/dimmi/app/integrations/film"
	"github.com/dimmihq/dimmi/app/integrations/presenter"
	"github.com/dimmihq/dimmi/app/integrations/voice"
	"github.com/dimmihq/dimmi/app/models"
)

/*
The bounds of the settings, the largest music file, the music a
workspace uploaded, and the folder that is kept in. No page serves it.
*/
const (
	maxPronunciations = 100
	maxWord           = 60
	MaxMusicBytes     = 15 << 20
	OwnMusic          = "own"
	musicDir          = "video-music"
)

/*
Settings are how a workspace's videos sound and look. Music is empty for
none, a track's key, or "own" for the workspace's file. Presenter is
empty for nobody, the key of one that comes with dimmi, or the public id
of one of the workspace's own. PresenterStyle is how they appear.
CaptionBox is the color behind the words over the product, or "none".
*/
type Settings struct { //nolint:recvcheck // The checks tidy what they read.
	Voice          string                `json:"voice"`
	Language       string                `json:"language"`
	Backdrop       string                `json:"backdrop"`
	Captions       string                `json:"captions"`
	Accent         string                `json:"accent"`
	Music          string                `json:"music"`
	MusicName      string                `json:"music_name,omitempty"`
	Pronunciations []voice.Pronunciation `json:"pronunciations"`
	Presenter      string                `json:"presenter,omitempty"`
	PresenterPlace string                `json:"presenter_place,omitempty"`
	PresenterStyle string                `json:"presenter_style,omitempty"`

	CaptionFont  string `json:"caption_font"`
	CaptionSize  string `json:"caption_size"`
	CaptionColor string `json:"caption_color"`
	CaptionBox   string `json:"caption_box"`

	/* Whether the workspace turned presenters on or off, nil when it never chose. */
	presenters *bool
	musicPath  string
}

/*
Presents refuses presenters to a workspace that turned them off, or that
never turned them on where that takes its own key.
*/
func (s Settings) Presents(needOwn bool) error {
	switch {
	case s.presenters != nil && !*s.presenters:
		return ErrPresentersOff
	case s.presenters == nil && needOwn:
		return ErrPresentersNeedKey
	default:
		return nil
	}
}

/*
Style is the part of the settings that is seen.
*/
func (s Settings) Style() film.Style {
	return film.Style{
		Backdrop: s.Backdrop, Captions: s.Captions, Accent: s.Accent, Language: s.Language, CaptionFont: s.CaptionFont,
		CaptionSize: s.CaptionSize, CaptionColor: s.CaptionColor, CaptionBox: s.CaptionBox,
	}
}

/*
Defaults are the settings of a workspace that changed none.
*/
func Defaults() Settings {
	style, _ := film.Style{}.Check()

	return Settings{
		Voice: voice.Voices()[0].Key, Language: voice.Languages()[0].Code, Backdrop: style.Backdrop,
		Captions: style.Captions, Accent: style.Accent, Pronunciations: []voice.Pronunciation{},
		PresenterPlace: presenter.Places()[0].Key, PresenterStyle: film.Stagings()[0],
		CaptionFont: style.CaptionFont, CaptionSize: style.CaptionSize, CaptionColor: style.CaptionColor,
		CaptionBox: style.CaptionBox,
	}
}

/*
Track is music that comes with dimmi, made for it.
*/
type Track struct {
	Key  string
	Name string
}

/*
Tracks are the music to pick from.
*/
func Tracks() []Track {
	return []Track{{"calm", "Calm"}, {"bright", "Bright"}, {"focus", "Focus"}, {"evening", "Evening"}}
}

//go:embed music/*.mp3
var tracks embed.FS

/*
TrackSound is a track as an MP3 file.
*/
func TrackSound(key string) ([]byte, error) {
	if !slices.ContainsFunc(Tracks(), func(t Track) bool { return t.Key == key }) {
		return nil, invalid("music", "Choose a track from the list.")
	}

	raw, err := tracks.ReadFile("music/" + key + ".mp3")
	if err != nil {
		return nil, fmt.Errorf("read a track: %w", err)
	}

	return raw, nil
}

/*
Preferences reads and changes a workspace's video settings.
*/
type Preferences struct {
	DB         *database.DB
	Clock      clock.Clock
	Images     *helpcenters.Images
	Presenters *Presenters
	Keys       *PresenterKeys
}

/*
Show returns the settings for a teammate.
*/
func (p *Preferences) Show(ctx context.Context, m authz.Membership) (Settings, error) {
	if err := products.RequireRead(m); err != nil {
		return Settings{}, err
	}

	return p.Of(ctx, m.Workspace.ID)
}

/*
Of returns a workspace's settings, the defaults when it changed none. The
color of its videos is then the one of its help center.
*/
func (p *Preferences) Of(ctx context.Context, workspaceID ids.UUID) (Settings, error) {
	var (
		row   models.VideoSetting
		brand string
	)

	err := p.DB.Transaction(tenancy.With(ctx, workspaceID.String()), func(ctx context.Context, tx *database.Tx) error {
		var err error

		row, err = models.New(tx).FindVideoSettings(ctx, workspaceID)
		if errors.Is(err, database.ErrNotFound) {
			brand, err = brandColor(ctx, tx, workspaceID)
		}

		return err
	})
	if err == nil && row.Voice == "" {
		out := Defaults()
		out.Accent = cmp.Or(brand, out.Accent)

		return out, nil
	}

	if err != nil {
		return Settings{}, fmt.Errorf("read video settings: %w", err)
	}

	return settingsOf(row), nil
}

/*
brandColor is the main color of a workspace's oldest help center that has
one, empty for none.
*/
func brandColor(ctx context.Context, tx *database.Tx, workspaceID ids.UUID) (string, error) {
	color, err := models.New(tx).HelpCenterColor(ctx, workspaceID)
	if errors.Is(err, database.ErrNotFound) {
		return "", nil
	}

	if err != nil {
		return "", fmt.Errorf("read a help center's color: %w", err)
	}

	return color, nil
}

/*
Logo is the workspace's logo as a PNG file, nil when it has none. It goes
on the presenter's laptop.
*/
func (p *Preferences) Logo(ctx context.Context, workspaceID ids.UUID) ([]byte, error) {
	var path *string

	err := p.DB.Transaction(tenancy.With(ctx, workspaceID.String()), func(ctx context.Context, tx *database.Tx) error {
		var err error

		path, err = models.New(tx).HelpCenterLogo(ctx, workspaceID)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("find the logo: %w", err)
	}

	if path == nil {
		return nil, nil
	}

	disk, err := p.Images.Disks.Default()
	if err != nil {
		return nil, fmt.Errorf("logo disk: %w", err)
	}

	raw, err := disk.Get(ctx, *path)
	if err != nil {
		return nil, fmt.Errorf("read the logo: %w", err)
	}

	return raw, nil
}

/*
settingsOf reads stored settings.
*/
func settingsOf(row models.VideoSetting) Settings {
	out := Settings{
		Voice: row.Voice, Language: row.Language, Backdrop: row.Backdrop, Captions: row.Captions, Accent: row.Accent,
		Music: row.Music, Pronunciations: []voice.Pronunciation{}, Presenter: row.Presenter,
		PresenterPlace: row.PresenterPlace, PresenterStyle: row.PresenterStyle, presenters: row.PresentersEnabled,
		CaptionFont: row.CaptionFont,
		CaptionSize: row.CaptionSize, CaptionColor: row.CaptionColor, CaptionBox: row.CaptionBox,
	}
	if row.MusicPath != nil {
		out.musicPath = *row.MusicPath
	}

	if row.MusicName != nil {
		out.MusicName = *row.MusicName
	}

	_ = json.Unmarshal(row.Pronunciations, &out.Pronunciations)

	return out
}

/*
Change is a teammate's change of the settings: nil leaves one as it is.
*/
type Change struct {
	Voice          *string
	Language       *string
	Backdrop       *string
	Captions       *string
	Accent         *string
	Music          *string
	Pronunciations *[]voice.Pronunciation
	Presenter      *string
	PresenterPlace *string
	PresenterStyle *string
	CaptionFont    *string
	CaptionSize    *string
	CaptionColor   *string
	CaptionBox     *string
	Presenters     *bool
}

/*
Update changes the settings. Presenters are turned on only with a key for
their clips that passed its check.
*/
func (p *Preferences) Update(ctx context.Context, m authz.Membership, in Change) (Settings, error) {
	if err := products.RequireManage(m); err != nil {
		return Settings{}, err
	}

	next, err := p.Of(ctx, m.Workspace.ID)
	if err != nil {
		return next, err
	}

	for _, f := range []struct{ to, from *string }{
		{&next.Voice, in.Voice},
		{&next.Language, in.Language},
		{&next.Backdrop, in.Backdrop},
		{&next.Captions, in.Captions},
		{&next.Accent, in.Accent},
		{&next.Music, in.Music},
		{&next.Presenter, in.Presenter},
		{&next.PresenterPlace, in.PresenterPlace},
		{&next.PresenterStyle, in.PresenterStyle},
		{&next.CaptionFont, in.CaptionFont},
		{&next.CaptionSize, in.CaptionSize},
		{&next.CaptionColor, in.CaptionColor},
		{&next.CaptionBox, in.CaptionBox},
	} {
		if f.from != nil {
			*f.to = strings.TrimSpace(*f.from)
		}
	}

	if in.Pronunciations != nil {
		next.Pronunciations = *in.Pronunciations
	}

	if err := next.check(); err != nil {
		return next, err
	}

	if in.Presenters != nil {
		if *in.Presenters {
			if err := p.Keys.Ready(ctx, m.Workspace.ID); err != nil {
				return next, err
			}
		}

		next.presenters = in.Presenters
	}

	if in.Presenter != nil {
		if err := p.Presenters.check(ctx, m.Workspace.ID, next.Presenter); err != nil {
			return next, err
		}
	}

	return p.save(ctx, m, next)
}

/*
check refuses settings that name something there is not.
*/
func (s *Settings) check() error {
	if _, err := voice.Find(s.Voice); err != nil {
		return invalid("voice", "Choose a voice from the list.")
	}

	if _, err := voice.FindLanguage(s.Language); err != nil {
		return invalid("language", "Choose a language from the list.")
	}

	if !slices.Contains(film.Backdrops(), s.Backdrop) {
		return invalid("backdrop", "Choose a background from the list.")
	}

	if !slices.Contains(film.CaptionPlaces(), s.Captions) {
		return invalid("captions", "Choose where captions go.")
	}

	if err := s.checkCaptions(); err != nil {
		return err
	}

	if _, err := s.Style().Check(); err != nil {
		return invalid("accent", "Enter a color such as #2563eb.")
	}

	if !presenter.IsPlace(s.PresenterPlace) {
		return invalid("presenter_place", "Choose where the presenter stands.")
	}

	if !slices.Contains(PresenterStyleKeys(), s.PresenterStyle) {
		return invalid("presenter_style", "Choose how the presenter appears.")
	}

	if s.Music == OwnMusic && s.musicPath == "" {
		return invalid("music", "Upload a music file first.")
	}

	if s.Music != "" && s.Music != OwnMusic {
		if _, err := TrackSound(s.Music); err != nil {
			return err
		}
	}

	return s.checkWords()
}

/*
checkCaptions refuses a look of captions that names something there is
not. The colors are checked as an accent is.
*/
func (s *Settings) checkCaptions() error {
	if !slices.ContainsFunc(film.CaptionFonts(), func(f film.CaptionFont) bool { return f.Key == s.CaptionFont }) {
		return invalid("caption_font", "Choose a font from the list.")
	}

	if !slices.Contains(film.CaptionSizes(), s.CaptionSize) {
		return invalid("caption_size", "Choose a size from the list.")
	}

	if _, err := (film.Style{Accent: s.CaptionColor}).Check(); err != nil || s.CaptionColor == "" {
		return invalid("caption_color", "Enter a color such as #ffffff.")
	}

	if _, err := (film.Style{CaptionBox: s.CaptionBox}).Check(); err != nil || s.CaptionBox == "" {
		return invalid("caption_box", "Enter a color such as #0a0e18, or none for no box.")
	}

	return nil
}

/*
checkWords tidies the pronunciations and refuses ones that say nothing.
*/
func (s *Settings) checkWords() error {
	if len(s.Pronunciations) > maxPronunciations {
		return invalid("pronunciations", fmt.Sprintf("Add %d words at most.", maxPronunciations))
	}

	out := make([]voice.Pronunciation, 0, len(s.Pronunciations))

	for _, w := range s.Pronunciations {
		w.Word, w.Say = strings.TrimSpace(w.Word), strings.TrimSpace(w.Say)
		if w.Word == "" || w.Say == "" {
			return invalid("pronunciations", "Fill in both the word and how to say it.")
		}

		if strings.ContainsAny(w.Word, " \t\n") {
			return invalid("pronunciations", "Enter one word at a time.")
		}

		if utf8.RuneCountInString(w.Word) > maxWord || utf8.RuneCountInString(w.Say) > maxWord ||
			strings.ContainsAny(w.Say, "<|>[]\n") {
			return invalid("pronunciations", "Write the word and how to say it in plain letters.")
		}

		out = append(out, w)
	}

	s.Pronunciations = out

	return nil
}

/*
save stores the settings.
*/
func (p *Preferences) save(ctx context.Context, m authz.Membership, s Settings) (Settings, error) {
	err := p.DB.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		_, err := models.New(tx).SaveVideoSettings(ctx, models.SaveVideoSettingsParams{
			WorkspaceID: m.Workspace.ID, Voice: s.Voice, Language: s.Language, Backdrop: s.Backdrop,
			Captions: s.Captions, Accent: s.Accent, Music: s.Music, MusicPath: nilable(s.musicPath),
			MusicName: nilable(s.MusicName), Pronunciations: encode(s.Pronunciations),
			Presenter: s.Presenter, PresenterPlace: s.PresenterPlace, PresenterStyle: s.PresenterStyle,
			CaptionFont: s.CaptionFont, CaptionSize: s.CaptionSize, CaptionColor: s.CaptionColor,
			CaptionBox: s.CaptionBox, PresentersEnabled: s.presenters, UpdatedByMemberID: &m.Member.ID,
			Now: p.Clock.Now(),
		})

		return err
	})
	if err != nil {
		return s, fmt.Errorf("save video settings: %w", err)
	}

	return s, nil
}

/*
Upload keeps a workspace's own music and plays it from now on.
*/
func (p *Preferences) Upload(ctx context.Context, m authz.Membership, name string, from io.Reader) (Settings, error) {
	if err := products.RequireManage(m); err != nil {
		return Settings{}, err
	}

	raw, err := io.ReadAll(io.LimitReader(from, MaxMusicBytes+1))
	if err != nil {
		return Settings{}, fmt.Errorf("read music: %w", err)
	}

	if len(raw) > MaxMusicBytes {
		return Settings{}, invalid("music", "The file must be 15 MB or smaller.")
	}

	kind := musicKind(raw)
	if kind == "" {
		return Settings{}, invalid("music", "Choose an MP3, M4A, WAV or OGG file.")
	}

	next, err := p.Of(ctx, m.Workspace.ID)
	if err != nil {
		return next, err
	}

	path := musicDir + "/" + ids.New().String()
	file := helpcenters.File{Path: path, ContentType: kind, Contents: raw}

	if err := p.Images.KeepFile(ctx, m.Workspace.ID, file); err != nil {
		return next, err
	}

	next.Music, next.musicPath, next.MusicName = OwnMusic, path, shortened(name)

	return p.save(ctx, m, next)
}

/*
ErrNoMusic refuses an upload without a file.
*/
var ErrNoMusic = invalid("music", "Choose a sound file.")

/*
SoundKind tells a sound file by its first bytes, empty for anything else.
*/
func SoundKind(raw []byte) string { return musicKind(raw) }

/*
musicKind tells a sound file by its first bytes, empty for anything else.
*/
func musicKind(raw []byte) string {
	is := func(at int, mark string) bool { return len(raw) > at+len(mark) && string(raw[at:at+len(mark)]) == mark }

	switch {
	case is(0, "ID3"), len(raw) > 2 && raw[0] == 0xff && raw[1]&0xe6 == 0xe2:
		return "audio/mpeg"
	case is(4, "ftyp"):
		return "audio/mp4"
	case is(0, "RIFF") && is(8, "WAVE"):
		return "audio/wav"
	case is(0, "OggS"):
		return "audio/ogg"
	default:
		return ""
	}
}

/*
shortened is a file's name as the settings page shows it.
*/
func shortened(name string) string {
	name = strings.TrimSpace(name)
	if r := []rune(name); len(r) > maxWord {
		return string(r[:maxWord-1]) + "…"
	}

	return name
}

/*
Music is the sound under the videos, nil for none.
*/
func (p *Preferences) Music(ctx context.Context, s Settings) ([]byte, error) {
	if s.Music == "" {
		return nil, nil
	}

	if s.Music != OwnMusic {
		return TrackSound(s.Music)
	}

	disk, err := p.Images.Disks.Default()
	if err != nil {
		return nil, fmt.Errorf("music disk: %w", err)
	}

	raw, err := disk.Get(ctx, s.musicPath)
	if err != nil {
		return nil, fmt.Errorf("read music: %w", err)
	}

	return raw, nil
}

/*
nilable is nil for an empty text.
*/
func nilable(text string) *string {
	if text == "" {
		return nil
	}

	return &text
}

/*
invalid refuses a field, saying what to do.
*/
func invalid(field, message string) error {
	return fault.New(fault.Invalid, "invalid_"+field, message).OnField(field)
}
