package requests

/*
VideoPresentersRequest lists the workspace's own presenters.
*/
type VideoPresentersRequest struct{}

/*
VideoPresenterRequest names a presenter in the path.
*/
type VideoPresenterRequest struct {
	Presenter string `path:"presenter"`
}

/*
StoreVideoPresenterRequest is the input of POST /video-presenters: what
the person to draw looks like.
*/
type StoreVideoPresenterRequest struct {
	Body struct {
		Description string `json:"description" validate:"required,max=600"`
	}
}

/*
UpdateVideoPresenterRequest is the input of PATCH
/video-presenters/{presenter}: the picture to keep, counted from zero,
and the presenter's name.
*/
type UpdateVideoPresenterRequest struct {
	Presenter string `path:"presenter"`
	Body      struct {
		Picture int    `json:"picture" validate:"min=0,max=9"`
		Name    string `json:"name"    validate:"required,max=40"`
	}
}

/*
VideoPresenterPictureRequest names a presenter and one of their pictures.
*/
type VideoPresenterPictureRequest struct {
	Presenter string `path:"presenter"`
	Picture   int    `path:"picture"`
}
