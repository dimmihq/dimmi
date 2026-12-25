package resources

import (
	"slices"
	"time"

	"github.com/dimmihq/dimmi/app/models"
)

/*
VideoPresenter is one of the workspace's own presenters. Pictures is how
many there are to choose from, and Picture the chosen one.
*/
type VideoPresenter struct {
	ID          string    `json:"id"`
	Object      string    `json:"object"`
	Status      string    `json:"status"`
	Failure     *string   `json:"failure"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Pictures    int       `json:"pictures"`
	Picture     *int      `json:"picture"`
	CreatedAt   time.Time `json:"created_at"`
}

/*
VideoPresenterChoice is a presenter that comes with dimmi, with the voice
that suits them.
*/
type VideoPresenterChoice struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Voice string `json:"voice"`
}

/*
NewVideoPresenter shapes a presenter for the dashboard.
*/
func NewVideoPresenter(p models.VideoPresenter) VideoPresenter {
	out := VideoPresenter{
		ID: models.PublicID(models.PrefixVideoPresenter, p.ID), Object: "video_presenter", Status: p.Status,
		Failure: p.Failure, Name: p.Name, Description: p.Description, Pictures: len(p.Options), CreatedAt: p.CreatedAt,
	}
	if p.Picture != nil {
		if at := slices.Index(p.Options, *p.Picture); at >= 0 {
			out.Picture = &at
		}
	}
	return out
}

/*
NewVideoPresenters shapes a list of presenters.
*/
func NewVideoPresenters(rows []models.VideoPresenter) []VideoPresenter {
	out := make([]VideoPresenter, len(rows))
	for i, p := range rows {
		out[i] = NewVideoPresenter(p)
	}
	return out
}
