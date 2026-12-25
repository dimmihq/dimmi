package requests

import "github.com/dimmihq/dimmi/app/support/markup"

/*
ArticleCapturesRequest asks which pictures of an article are
screenshots, by the addresses the article shows them at.
*/
type ArticleCapturesRequest struct {
	Paths []string `query:"paths" validate:"max=100"`
}

/*
ArticleCaptureRequest names a screenshot in the path.
*/
type ArticleCaptureRequest struct {
	Capture string `path:"capture"`
}

/*
UpdateArticleCaptureRequest is the input of PATCH
/article-captures/{capture}: every mark on the picture and its crop.
*/
type UpdateArticleCaptureRequest struct {
	Capture string `path:"capture"`
	Body    struct {
		Marks []markup.Mark `json:"marks" validate:"max=20"`
		Crop  *markup.Crop  `json:"crop,omitempty"`
	}
}
