/*
|--------------------------------------------------------------------------
| Video Preferences
|--------------------------------------------------------------------------
|
| How the workspace wants each kind of video, as teammates told Operator.
| They are said in a chat; here they are seen, reworded and forgotten.
|
*/

package v1

import (
	"context"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/http/pagination"

	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/http/requests"
	"github.com/dimmihq/dimmi/app/http/resources"
)

/*
VideoPreferencesController serves the preferences.
*/
type VideoPreferencesController struct {
	Preferences *videos.Preferences
}

/*
VideoPreferencesOutput is every preference that is kept.
*/
type VideoPreferencesOutput struct {
	Body fhttp.Collection[resources.VideoPreference]
}

/*
VideoPreferenceOutput is one preference.
*/
type VideoPreferenceOutput struct {
	Body fhttp.Resource[resources.VideoPreference]
}

/*
Index answers what is kept, by kind.
*/
func (c *VideoPreferencesController) Index(ctx context.Context, _ *requests.VideoPreferencesRequest,
) (*VideoPreferencesOutput, error) {
	saved, err := c.Preferences.Presets(ctx, membership(ctx))
	if err != nil {
		return nil, err
	}
	items := make([]resources.VideoPreference, len(saved))
	for i, p := range saved {
		items[i] = resources.NewVideoPreference(p)
	}
	return &VideoPreferencesOutput{Body: fhttp.NewCollection(pagination.Page[resources.VideoPreference]{
		Items: items, Limit: 100,
	})}, nil
}

/*
Update changes the words that are kept for a kind.
*/
func (c *VideoPreferencesController) Update(ctx context.Context, in *requests.UpdateVideoPreferenceRequest,
) (*VideoPreferenceOutput, error) {
	saved, err := c.Preferences.Reword(ctx, membership(ctx), in.Kind, in.Body.Wishes)
	if err != nil {
		return nil, err
	}
	return &VideoPreferenceOutput{Body: fhttp.NewResource(resources.NewVideoPreference(saved))}, nil
}

/*
Destroy forgets what is kept for a kind.
*/
func (c *VideoPreferencesController) Destroy(ctx context.Context, in *requests.VideoPreferenceRequest,
) (*EmptyOutput, error) {
	_, err := c.Preferences.SavePreset(ctx, membership(ctx), videos.Preset{Kind: in.Kind})
	return &EmptyOutput{}, err
}
