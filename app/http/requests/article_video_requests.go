package requests

/*
VideoSettingsRequest reads the video settings.
*/
type VideoSettingsRequest struct{}

/*
ArticleVideosRequest asks for the videos behind the addresses an article
shows.
*/
type ArticleVideosRequest struct {
	Paths []string `query:"paths" validate:"max=100"`
}

/*
ArticleVideoRequest names a video in the path.
*/
type ArticleVideoRequest struct {
	Video string `path:"video"`
}
