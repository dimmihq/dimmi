package recorder

import (
	"bytes"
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
			/* Footage has fewer pictures than the video, so one is often shown twice and drawn once. */
			if c.last == nil || !bytes.Equal(c.last.Pix, next.Pix) {
				c.last = next
			}

			c.read++
		}
	}

	if c.last == nil {
		return nil, errEmptyClip
	}

	return c.last, nil
}

/*
clips are the ones a video plays, by their file. Each is opened when its
first picture is needed.
*/
type clips struct {
	*rendering

	open map[string]*clip
}

/*
of is the picture a frame shows of a clip, nil when it shows none.
*/
func (c *clips) of(ctx context.Context, s film.Show) (*film.Picture, error) {
	return c.play(ctx, voiceFile, s.Clip, s.Frame)
}

/*
play is a picture of a numbered file, nil for a number below zero.
*/
func (c *clips) play(ctx context.Context, kind string, number, frame int) (*film.Picture, error) {
	if number < 0 {
		return nil, nil //nolint:nilnil // No picture was asked for.
	}

	file := kind + strconv.Itoa(number)
	if c.open[file] == nil {
		source, err := c.reader(ctx, decoding(c.scratch.Path(file)))
		if err != nil {
			return nil, err
		}

		c.open[file] = &clip{from: source}
	}

	return c.open[file].picture(frame)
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
