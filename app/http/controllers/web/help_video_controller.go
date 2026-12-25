/*
|--------------------------------------------------------------------------
| Help Video Controller
|--------------------------------------------------------------------------
|
| Videos placed in articles, with their first moment and their captions,
| served the way pictures are: from the application's own origin on every
| host a help center answers on, under a random name that never changes
| what it stands for. Players ask for a video in parts.
|
*/

package web

import (
	"errors"
	"regexp"
	"strings"

	"github.com/dimmihq/dimmi/framework/filesystem"
	fhttp "github.com/dimmihq/dimmi/framework/http"
)

/*
helpVideoName is the shape of the name of every file of a video.
*/
var helpVideoName = regexp.MustCompile(
	`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\.(mp4|jpg|vtt)$`)

/*
HelpVideoController serves article videos.
*/
type HelpVideoController struct {
	Disks AvatarDisks
	Dir   string
}

/*
Show writes the file the path names, or the part of it that was asked
for, or answers not found.
*/
func (c *HelpVideoController) Show(w fhttp.ResponseWriter, r *fhttp.Request) {
	name := r.PathValue("file")
	if !helpVideoName.MatchString(name) {
		w.WriteHeader(fhttp.StatusNotFound)
		return
	}

	disk, err := c.Disks.Default()
	if err != nil {
		w.WriteHeader(fhttp.StatusInternalServerError)
		return
	}

	file, err := disk.Open(r.Context(), c.Dir+"/"+name)
	if errors.Is(err, filesystem.ErrNotFound) {
		w.WriteHeader(fhttp.StatusNotFound)
		return
	}

	if err != nil {
		w.WriteHeader(fhttp.StatusInternalServerError)
		return
	}

	defer func() { _ = file.Close() }()

	w.Header().Set("Content-Type", videoFileType(name))
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	/* The messenger plays it, captions included, on sites of other addresses. */
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if err := fhttp.ServeContent(w, r, file); err != nil {
		w.WriteHeader(fhttp.StatusInternalServerError)
	}
}

/*
videoFileType is the media type the name of a video's file stands for.
*/
func videoFileType(name string) string {
	types := map[string]string{"mp4": "video/mp4", "jpg": "image/jpeg", "vtt": "text/vtt; charset=utf-8"}

	return types[name[strings.LastIndexByte(name, '.')+1:]]
}
