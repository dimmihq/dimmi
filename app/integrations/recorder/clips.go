package recorder

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
clip hands out the pictures of a clip in their order, at the video's size
and speed. The last one stays once the clip is over.
*/
type clip struct {
	from io.Reader
	read int
	last *film.Picture
	over bool
}

/*
errEmptyClip means a clip has no picture that can be read.
*/
var errEmptyClip = errors.New("a clip has no picture")

/*
picture is a clip's picture by its number. Numbers never go back.
*/
func (c *clip) picture(number int) (*film.Picture, error) {
	for c.read <= number && !c.over {
		next := film.NewPicture(film.Width, film.Height)

		_, err := io.ReadFull(c.from, next.Pix)

		switch {
		case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
			c.over = true
		case err != nil:
			return nil, fmt.Errorf("read a clip: %w", err)
		default:
			c.last = next
			c.read++
		}
	}

	if c.last == nil {
		return nil, errEmptyClip
	}

	return c.last, nil
}

/*
clips are the ones a video plays, by their scene. Each is opened when its
first picture is needed.
*/
type clips struct {
	*rendering

	open map[int]*clip
}

/*
of is the picture a frame shows of a clip, nil when it shows none.
*/
func (c *clips) of(ctx context.Context, s film.Show) (*film.Picture, error) {
	if s.Clip < 0 {
		return nil, nil //nolint:nilnil // No picture was asked for.
	}

	if c.open[s.Clip] == nil {
		source, err := c.reader(ctx, decoding(c.voicePath(s.Clip)))
		if err != nil {
			return nil, err
		}

		c.open[s.Clip] = &clip{from: source}
	}

	return c.open[s.Clip].picture(s.Frame)
}

/*
decoding reads a clip so that it fills the video, whatever its shape.
*/
func decoding(path string) []string {
	size := strconv.Itoa(film.Width) + ":" + strconv.Itoa(film.Height)

	return []string{
		"-v", "error", "-i", path, "-an", "-vf", "fps=" + strconv.Itoa(film.Rate) +
			",scale=" + size + ":force_original_aspect_ratio=increase:flags=lanczos,crop=" + size + ",setsar=1",
		"-f", "rawvideo", "-pix_fmt", "rgb24", "-",
	}
}
