/*
|--------------------------------------------------------------------------
| Making The Video
|--------------------------------------------------------------------------
|
| The film is read once from front to back and never written to disk in
| between: its pictures come out of ffmpeg, a few are kept while a frame
| still needs them, and the finished frames go straight into the encoder
| in their order. Frames that look the same are drawn once, which most
| are, since a product waits for its user more than it moves.
|
*/

package recorder

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/dimmihq/dimmi/framework/process"

	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
How many frames are drawn at once, and how many wait for the encoder.
*/
const (
	drawers = 4
	waiting = 12
)

/*
The files a video is made of and into.
*/
const (
	silentFile = "silent.mp4"
	videoFile  = "video.mp4"
	posterFile = "poster.jpg"
	musicFile  = "music"
	voiceFile  = "voice-"
)

/*
Script is what a video is made from besides its take: the plan, its
lines as they were spoken, and the look. Voices and Music are sound
files of any kind ffmpeg reads; Music may be empty.
*/
type Script struct {
	Plan   film.Plan   `json:"plan"`
	Lines  []film.Line `json:"lines"`
	Style  film.Style  `json:"style"`
	Voices [][]byte    `json:"voices"`
	Music  []byte      `json:"music,omitempty"`
}

/*
Result is what is known about a finished video.
*/
type Result struct {
	Seconds  float64        `json:"seconds"`
	Captions []film.Caption `json:"captions"`
}

/*
rendering is one video while it is made.
*/
type rendering struct {
	run     *process.Process
	scratch *process.Scratch
	program string
	line    film.Timeline
	brush   *film.Brush
}

/*
render makes the video of a take that is in the stage's scratch
directory, and leaves it there with its poster.
*/
func (s *stage) render(ctx context.Context, take film.Take, in Script) (Result, error) {
	style, err := in.Style.Check()
	if err == nil {
		err = in.Plan.Check(take)
	}

	if err != nil {
		return Result{}, err
	}

	if len(in.Lines) != len(in.Plan.Scenes) || len(in.Voices) != len(in.Lines) {
		return Result{}, fmt.Errorf("%w: every scene needs its voice", film.ErrPlan)
	}

	r := &rendering{run: s.run, scratch: s.scratch, program: s.programs.Film, line: film.Cut(take, in.Plan, in.Lines)}

	painted, err := paint(ctx, s, style, r.line.Captions)
	if err != nil {
		return Result{}, err
	}

	if r.brush, err = film.NewBrush(style, painted); err != nil {
		return Result{}, err
	}

	if err := r.draw(ctx); err != nil {
		return Result{}, err
	}

	if err := r.mix(ctx, in); err != nil {
		return Result{}, err
	}

	return Result{Seconds: r.line.Length, Captions: r.line.Captions}, r.poster(ctx)
}

/*
paint has the browser draw what is not the product.
*/
func paint(ctx context.Context, s *stage, style film.Style, captions []film.Caption) (film.Painted, error) {
	var out film.Painted

	page, err := s.launcher.Open(ctx, browser.Options{Width: film.Width, Height: film.Height, Scale: 1})
	if err != nil {
		return out, err
	}
	defer page.Close(ctx)

	if out.Back, err = page.Paint(ctx, style.BackPage()); err != nil {
		return out, err
	}

	if out.Pointer, err = page.Paint(ctx, film.PointerPage()); err != nil || style.Captions == film.CaptionsOff {
		return out, err
	}

	for _, c := range captions {
		png, err := page.Paint(ctx, style.CaptionPage(c.Text))
		if err != nil {
			return out, err
		}

		out.Captions = append(out.Captions, png)
	}

	return out, nil
}

/*
reel hands out the film's pictures in the order frames need them.
*/
type reel struct {
	from   io.Reader
	read   int
	last   *film.Picture
	spare  *film.Picture
	held   map[int]*film.Picture
	needed map[int]int
}

/*
newReel works out until which frame each picture is needed.
*/
func newReel(from io.Reader, moments []film.Moment) *reel {
	r := &reel{from: from, held: map[int]*film.Picture{}, needed: map[int]int{}}

	for i, m := range moments {
		r.needed[m.Picture] = i
		if m.Under >= 0 {
			r.needed[m.Under] = i
		}
	}

	return r
}

/*
picture returns one picture, nil for none. A picture that looks like the
one before it is that one.
*/
func (r *reel) picture(number int) (*film.Picture, error) {
	if number < 0 {
		return nil, nil //nolint:nilnil // No picture was asked for.
	}

	for r.read <= number {
		if r.spare == nil {
			r.spare = film.NewPicture(film.WindowWidth*film.Scale, film.FilmedHeight*film.Scale)
		}

		if _, err := io.ReadFull(r.from, r.spare.Pix); err != nil {
			return nil, fmt.Errorf("read the film: %w", err)
		}

		if r.last == nil || !bytes.Equal(r.last.Pix, r.spare.Pix) {
			r.last, r.spare = r.spare, nil
		}

		if _, ok := r.needed[r.read]; ok {
			r.held[r.read] = r.last
		}

		r.read++
	}

	return r.held[number], nil
}

/*
forget lets go of what no later frame needs.
*/
func (r *reel) forget(frame int) {
	for number := range r.held {
		if r.needed[number] <= frame {
			delete(r.held, number)
		}
	}
}

/*
look is a frame by what is on it, to tell two that are the same.
*/
type look struct {
	moment         film.Moment
	picture, under *film.Picture
}

/*
sheet is a frame that is being drawn.
*/
type sheet struct {
	ready chan struct{}
	out   *film.Picture
}

/*
draw makes the silent video.
*/
func (r *rendering) draw(ctx context.Context) error {
	ctx, stop := context.WithCancel(ctx)
	defer stop()

	source, err := r.run.Start(ctx, process.Cmd{Name: r.program, Args: []string{
		"-v", "error", "-i", r.scratch.Path(filmed), "-fps_mode", "passthrough",
		"-f", "rawvideo", "-pix_fmt", "rgb24", "-",
	}})
	if err != nil {
		return fmt.Errorf("read the film: %w", err)
	}

	frames, sink := io.Pipe()

	encoder, err := r.run.Start(ctx, process.Cmd{
		Name: r.program, Stdin: frames, Args: encoding(r.scratch.Path(silentFile)),
	})
	if err != nil {
		return fmt.Errorf("start the encoder: %w", err)
	}

	ended := make(chan error, 1)

	go func() {
		_, err := encoder.Wait()
		_ = frames.CloseWithError(fmt.Errorf("the encoder stopped: %w", io.ErrClosedPipe))
		ended <- err
	}()

	drawn := r.frames(ctx, source.Stdout, sink)
	_ = sink.CloseWithError(drawn)

	encoded := <-ended

	/* The rest of the film is not needed, so its reader is stopped. */
	stop()

	_, _ = source.Wait()

	if encoded != nil {
		return fmt.Errorf("encode the video: %w", encoded)
	}

	return drawn
}

/*
encoding is how the picture is stored: no loss that shows on text, and
colors every player reads the same.
*/
func encoding(path string) []string {
	return []string{
		"-y", "-v", "error", "-f", "rawvideo", "-pix_fmt", "rgb24",
		"-s", fmt.Sprintf("%dx%d", film.Width, film.Height), "-r", strconv.Itoa(film.Rate), "-i", "-",
		"-vf", "scale=out_color_matrix=bt709:out_range=tv,format=yuv420p", "-c:v", "libx264", "-preset", "medium",
		"-crf", "17", "-colorspace", "bt709", "-color_primaries", "bt709", "-color_trc", "bt709", path,
	}
}

/*
frames draws every frame and writes them in their order.
*/
func (r *rendering) frames(ctx context.Context, from io.Reader, to io.Writer) error {
	moments := make([]film.Moment, r.line.Frames())
	for i := range moments {
		moments[i] = r.line.Moment(i)
	}

	queue, wrote := make(chan *sheet, waiting), make(chan error, 1)

	go func() { wrote <- write(queue, to) }()

	err := r.order(ctx, newReel(from, moments), moments, queue)
	close(queue)

	if failed := <-wrote; failed != nil {
		return failed
	}

	return err
}

/*
order hands the frames to the ones that draw.
*/
func (r *rendering) order(ctx context.Context, from *reel, moments []film.Moment, queue chan<- *sheet) error {
	var (
		before look
		same   *sheet
	)

	slots := make(chan struct{}, drawers)

	for i, m := range moments {
		picture, err := from.picture(m.Picture)
		if err != nil {
			return err
		}

		under, err := from.picture(m.Under)
		if err != nil {
			return err
		}

		from.forget(i)

		now := look{moment: m, picture: picture, under: under}
		now.moment.Picture, now.moment.Under = 0, 0

		if same == nil || now != before {
			before, same = now, &sheet{ready: make(chan struct{})}
			slots <- struct{}{}

			go func(s *sheet) {
				defer func() { <-slots }()
				defer close(s.ready)

				s.out = r.brush.Draw(m, picture, under)
			}(same)
		}

		select {
		case queue <- same:
		case <-ctx.Done():
			return fmt.Errorf("draw the video: %w", ctx.Err())
		}
	}

	return nil
}

/*
write passes finished frames on. After a failure it only empties the
queue, so nobody waits on it.
*/
func write(queue <-chan *sheet, to io.Writer) error {
	var failed error

	for s := range queue {
		<-s.ready

		if failed == nil {
			_, failed = to.Write(s.out.Pix)
		}
	}

	if failed != nil {
		return fmt.Errorf("write the video: %w", failed)
	}

	return nil
}

/*
mix lays the voice, and the music under it, onto the silent video. Both
are brought to the loudness people expect, and the music makes way for
the voice.
*/
func (r *rendering) mix(ctx context.Context, in Script) error {
	var (
		args  = []string{"-y", "-v", "error", "-i", r.scratch.Path(silentFile)}
		graph strings.Builder
	)

	for i, voice := range in.Voices {
		name := voiceFile + strconv.Itoa(i)
		if err := r.scratch.Write(name, voice); err != nil {
			return err
		}

		args = append(args, "-i", r.scratch.Path(name))
		fmt.Fprintf(&graph, "[%d]aresample=48000,aformat=channel_layouts=stereo,adelay=%d:all=1[v%d];",
			i+1, int(r.line.Said[i]*1000), i)
	}

	for i := range in.Voices {
		fmt.Fprintf(&graph, "[v%d]", i)
	}

	fmt.Fprintf(&graph, "amix=%d:normalize=0,loudnorm=I=-16:TP=-1.5,aresample=48000,apad,atrim=0:%.3f",
		len(in.Voices), r.line.Length)

	if len(in.Music) > 0 {
		if err := r.scratch.Write(musicFile, in.Music); err != nil {
			return err
		}

		args = append(args, "-stream_loop", "-1", "-i", r.scratch.Path(musicFile))
		fmt.Fprintf(&graph, ",asplit[voice][key];[%d]aresample=48000,aformat=channel_layouts=stereo,atrim=0:%.3f,"+
			"loudnorm=I=-30:TP=-6,aresample=48000,afade=t=in:d=0.8,afade=t=out:st=%.3f:d=1.6[music];"+
			"[music][key]sidechaincompress=threshold=0.02:ratio=3:attack=60:release=700[low];"+
			"[voice][low]amix=2:normalize=0", len(in.Voices)+1, r.line.Length, max(r.line.Length-1.6, 0))
	}

	graph.WriteString("[out]")

	args = append(args, "-filter_complex", graph.String(), "-map", "0:v", "-map", "[out]", "-c:v", "copy",
		"-c:a", "aac", "-b:a", "192k", "-t", fmt.Sprintf("%.3f", r.line.Length), "-movflags", "+faststart",
		r.scratch.Path(videoFile))

	if _, err := r.run.Run(ctx, process.Cmd{Name: r.program, Args: args}); err != nil {
		return fmt.Errorf("mix the sound: %w", err)
	}

	return nil
}

/*
poster keeps the video's first moment, which is what a page shows before
anyone plays it.
*/
func (r *rendering) poster(ctx context.Context) error {
	_, err := r.run.Run(ctx, process.Cmd{Name: r.program, Args: []string{
		"-y", "-v", "error", "-ss", "0.3", "-i", r.scratch.Path(videoFile), "-frames:v", "1", "-q:v", "3",
		r.scratch.Path(posterFile),
	}})
	if err != nil {
		return fmt.Errorf("make the poster: %w", err)
	}

	return nil
}
