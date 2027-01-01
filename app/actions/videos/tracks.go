/*
|--------------------------------------------------------------------------
| Music Tracks
|--------------------------------------------------------------------------
|
| The music that comes with dimmi, to play under a workspace's videos.
|
*/

package videos

import (
	"embed"
	"fmt"
	"slices"
)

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
