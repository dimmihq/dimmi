/*
|--------------------------------------------------------------------------
| Article Extra Requests
|--------------------------------------------------------------------------
|
| The inputs of restoring a kept version of an article, of keeping a
| picture to place in one, and what an article tells search engines.
|
*/

package requests

import fhttp "github.com/dimmihq/dimmi/framework/http"

/*
RestoreArticleRequest is the input of POST
/articles/{article}/restorations: the version to put back.
*/
type RestoreArticleRequest struct {
	Article string `path:"article"`
	Body    struct {
		VersionID string `json:"version_id" maxLength:"64" minLength:"1"`
	}
}

/*
StoreHelpImageRequest is the input of POST /help-images: a multipart
form with the picture in the image field.
*/
type StoreHelpImageRequest struct {
	RawBody fhttp.MultipartForm
}

/*
ArticleSEOBody is what an article tells search engines and link
previews. A field left out stays as it is, and an empty text clears one.
*/
type ArticleSEOBody struct {
	Title    *string `json:"title,omitempty"     maxLength:"150"`
	NoIndex  *bool   `json:"noindex,omitempty"`
	ImageURL *string `json:"image_url,omitempty" maxLength:"2048"`
}
