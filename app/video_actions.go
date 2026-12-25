package app

import (
	"github.com/dimmihq/dimmi/app/actions/videos"
	"github.com/dimmihq/dimmi/app/integrations/recorder"
	"github.com/dimmihq/dimmi/app/integrations/voice"
)

/*
VideoActions groups the narrated videos of customers' own products, the
workspace's settings for them, and the machine and the voice they are
made with.
*/
type VideoActions struct {
	Videos      *videos.Videos
	Preferences *videos.Preferences
	Recorder    *recorder.Client
	Voice       *voice.Client
}
