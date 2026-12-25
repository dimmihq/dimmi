package operator

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/integrations/film"
	"github.com/dimmihq/dimmi/app/models"
)

func on(do, name string) products.Step {
	return products.Step{Do: do, Target: &browser.Target{Role: "link", Name: name}, Label: name}
}

func TestATourIsSentBackUntilItShowsEverything(t *testing.T) {
	t.Parallel()

	tour := rehearsal{row: models.ArticleVideo{Kind: videos.KindWalkthrough, Request: "The board and its filters."}}
	board, filters := shownAt{What: "the board", Step: 1}, shownAt{What: "the filters", Step: -1}
	wandering := []products.Step{on(film.DoClick, "Kanban"), on(film.DoClick, "List"), on(film.DoClick, "Kanban")}

	err := tour.lookOver(wandering, []shownAt{board, filters})
	assert.ErrorContains(t, err, `no step shows "the filters"`)
	assert.ErrorContains(t, err, "more than once")
	assert.ErrorContains(t, err, "The board and its filters.")

	straightOn := []products.Step{on(film.DoClick, "Kanban"), on(film.DoClick, "Filters")}
	assert.ErrorContains(t, tour.lookOver(straightOn, nil), "list in shows")
	filters.Step = 2
	assert.NoError(t, tour.lookOver(straightOn, []shownAt{board, filters}))

	assert.Error(t, tour.lookOver(wandering, nil))
	assert.NoError(t, tour.lookOver(wandering, nil), "it is filmed as it is after three times")

	task := rehearsal{row: models.ArticleVideo{Kind: videos.KindGuide}}
	assert.NoError(t, task.lookOver(wandering, nil))
}

func TestATourListsEverySentenceOfItsRequest(t *testing.T) {
	t.Parallel()

	tour := rehearsal{row: models.ArticleVideo{
		Kind:    videos.KindWalkthrough,
		Request: "Choose Kanban on app.example.com. Add a task, and press Enter. Show it.",
	}}
	board := []products.Step{on(film.DoClick, "Kanban")}

	err := tour.lookOver(board, []shownAt{{What: "the board", Step: 1}})
	assert.ErrorContains(t, err, "shows lists 1 of what the video must show, and that has 3 sentences")
}

func TestAVideosLineIsWhole(t *testing.T) {
	t.Parallel()

	right := `::embed[New \[free\]]{src="video:avid_01mapr"}`
	for _, line := range []string{
		right, `::embed[New \[free\]]{src="video:avid_01mapr}`, `::embed[New \[free\]]{src=video:avid_01mapr}`,
		`  ::embed[New \[free\]](video:avid_01mapr)`, `::embed[New \[free\]]{src="video:avid_01mapr"`,
	} {
		assert.Equal(t, "Before.\n\n"+right+"\n\nAfter.", wholeVideoLines("Before.\n\n"+line+"\n\nAfter."))
	}

	other := `::embed[Tour]{src="https://youtu.be/x"}`
	assert.Equal(t, other, wholeVideoLines(other))
}

func TestTheMouseDoesNotRestOnWhatItClicksNext(t *testing.T) {
	t.Parallel()

	got := straight([]products.Step{
		on(film.DoPoint, "Gantt"), on(film.DoClick, "Gantt"), on(film.DoPoint, "Today"), on(film.DoClick, "Filters"),
	})

	assert.Equal(t, []products.Step{
		on(film.DoClick, "Gantt"), on(film.DoPoint, "Today"), on(film.DoClick, "Filters"),
	}, got)
}
