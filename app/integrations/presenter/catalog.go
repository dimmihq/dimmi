package presenter

import (
	"embed"
	"errors"
	"fmt"
	"slices"
)

/*
ErrUnknown means there is no such presenter or place.
*/
var ErrUnknown = errors.New("presenter: there is no such presenter or place")

/*
Presenter is one that comes with dimmi: a person who does not exist, and
the voice that suits them.
*/
type Presenter struct {
	Key   string
	Name  string
	Voice string
}

/*
Presenters are the ones to pick from.
*/
func Presenters() []Presenter {
	return []Presenter{
		{Key: "maya", Name: "Maya", Voice: "rachel"},
		{Key: "daniel", Name: "Daniel", Voice: "caleb"},
		{Key: "ama", Name: "Ama", Voice: "sarah"},
		{Key: "ruth", Name: "Ruth", Voice: "margaret"},
		{Key: "elin", Name: "Elin", Voice: "jessica"},
	}
}

//go:embed pictures/*.jpg
var pictures embed.FS

/*
Picture is a presenter that comes with dimmi, as a JPEG file.
*/
func Picture(key string) ([]byte, error) {
	if !slices.ContainsFunc(Presenters(), func(p Presenter) bool { return p.Key == key }) {
		return nil, ErrUnknown
	}

	raw, err := pictures.ReadFile("pictures/" + key + ".jpg")
	if err != nil {
		return nil, fmt.Errorf("read a presenter: %w", err)
	}

	return raw, nil
}

/*
Place is where a presenter is. Looks is how a model is told of it, and
desk the same for somebody who sits there.
*/
type Place struct {
	Key   string
	Name  string
	looks string
	desk  string
}

/*
Places are the ones to pick from, the default first.
*/
func Places() []Place {
	return []Place{
		{
			"studio", "Studio", "a plain seamless pale warm-grey studio wall with a soft light falloff",
			"a pale oak desk in front of a plain seamless warm-grey studio wall with a soft light falloff",
		},
		{
			"office", "Office", "a bright modern office, out of focus, with plants and daylight",
			"a long oak desk in a striking modern design office, late morning. Behind them, out of focus: a " +
				"double-height loft with black steel windows, a city view, a green wall, warm pendant lamps and a " +
				"glass meeting room",
		},
		{
			"home", "Home", "a warm home office, out of focus, with a bookshelf and a warm lamp",
			"a wooden desk in a warm home office. Behind them, out of focus: a full bookshelf, a plant by the " +
				"window and a warm lamp",
		},
	}
}

/*
findPlace returns the place with a key.
*/
func findPlace(key string) (Place, error) {
	list := Places()

	i := slices.IndexFunc(list, func(p Place) bool { return p.Key == key })
	if i < 0 {
		return Place{}, ErrUnknown
	}

	return list[i], nil
}

/*
IsPlace reports whether there is a place with a key.
*/
func IsPlace(key string) bool {
	_, err := findPlace(key)

	return err == nil
}

/*
outfits are what presenters wear, in turns. Each suits anybody, and none
has fine stripes or checks, which flicker on film.
*/
func outfits() []string {
	return []string{
		"a navy blazer over a plain white t-shirt",
		"a forest green fine-knit crew-neck jumper",
		"a light denim shirt, open over a plain white t-shirt",
		"a cream open-collar knitted polo",
		"a charcoal overshirt over a pale grey t-shirt",
		"a mustard-yellow crew-neck knitted jumper",
		"a plain pale blue button-up shirt with the sleeves rolled up",
		"a burgundy cardigan over a plain white top",
	}
}

/*
Outfit is what a presenter wears in a workspace's nth video, so that two
videos in a row never show the same clothes.
*/
func Outfit(n int) string {
	list := outfits()

	return list[max(n, 0)%len(list)]
}
