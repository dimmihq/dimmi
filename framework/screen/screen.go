/*
|--------------------------------------------------------------------------
| A Virtual Screen
|--------------------------------------------------------------------------
|
| A film needs a screen nobody else uses. This is one virtual screen with
| one Chrome on it, both started for a single use and gone after it, so
| nothing one use signed in to is there for the next.
|
*/

package screen

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/process"
)

/*
How long the screen and Chrome may take to start, and how often that is
looked at.
*/
const (
	startWait = 20 * time.Second
	startPoll = 50 * time.Millisecond
)

/*
Programs are the names of the programs a machine runs, looked up on PATH
unless they hold a slash.
*/
type Programs struct {
	Screen  string `default:"Xvfb"     koanf:"screen"`
	Browser string `default:"chromium" koanf:"browser"`
	Film    string `default:"ffmpeg"   koanf:"film"`
}

/*
Config is what a screen is opened with: the programs, the browser's
window in CSS pixels, how many screen pixels make one of those, and an
empty directory for the browser and its films.
*/
type Config struct {
	Programs Programs
	Width    int
	Height   int
	Scale    int
	Scratch  *process.Scratch
}

/*
Screen is one virtual screen with Chrome on it. DevTools is the host and
port Chrome listens on.
*/
type Screen struct {
	Pointer  *Pointer
	DevTools string

	cfg     Config
	clock   clock.Clock
	run     *process.Process
	display string
	stop    context.CancelFunc
	ended   []func()
}

/*
Open starts the screen and the browser on it.
*/
func Open(ctx context.Context, cfg Config, c clock.Clock) (*Screen, error) {
	alive, stop := context.WithCancel(ctx)
	s := &Screen{cfg: cfg, clock: c, run: process.New(), stop: stop}

	if err := s.raise(alive); err != nil {
		s.Close()

		return nil, err
	}

	return s, nil
}

/*
raise starts the parts in their order.
*/
func (s *Screen) raise(ctx context.Context) error {
	if err := s.openScreen(ctx); err != nil {
		return err
	}

	var err error
	if s.Pointer, err = openPointer(ctx, s.clock, s.display, float64(s.cfg.Scale)); err != nil {
		return err
	}

	return s.openBrowser(ctx)
}

/*
openScreen starts a virtual screen on the first number that is free. It
says its number on its output once it takes connections.
*/
func (s *Screen) openScreen(ctx context.Context) error {
	size := fmt.Sprintf("%dx%dx24", s.cfg.Width*s.cfg.Scale, s.cfg.Height*s.cfg.Scale)

	screen, err := s.run.Start(ctx, process.Cmd{Name: s.cfg.Programs.Screen, Args: []string{
		"-displayfd", "1", "-screen", "0", size, "-nocursor", "-nolisten", "tcp",
	}})
	if err != nil {
		return fmt.Errorf("start the screen: %w", err)
	}

	s.await(screen)

	number := make([]byte, 8)

	n, err := screen.Stdout.Read(number)
	if err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("start the screen: %w", err)
	}

	display, err := strconv.Atoi(strings.TrimSpace(string(number[:n])))
	if err != nil {
		return fmt.Errorf("%w: it did not start", ErrDisplay)
	}

	s.display = displayName(display)

	return nil
}

/*
await collects a program once it ends, and has close wait for that.
*/
func (s *Screen) await(h *process.Handle) {
	done := make(chan struct{})

	go func() {
		defer close(done)

		_, _ = h.Wait()
	}()

	s.ended = append(s.ended, func() { <-done })
}

/*
openBrowser starts Chrome on the screen and waits for its DevTools
address.
*/
func (s *Screen) openBrowser(ctx context.Context) error {
	profile := s.cfg.Scratch.Path("profile")
	if err := os.MkdirAll(filepath.Join(profile, "Default"), 0o700); err != nil {
		return fmt.Errorf("make the browser's profile: %w", err)
	}

	quiet := `{"credentials_enable_service":false,"profile":{"password_manager_enabled":false}}`
	if err := os.WriteFile(filepath.Join(profile, "Default", "Preferences"), []byte(quiet), 0o600); err != nil {
		return fmt.Errorf("make the browser's profile: %w", err)
	}

	chrome, err := s.run.Start(ctx, process.Cmd{
		Name: s.cfg.Programs.Browser, Args: s.browserArgs(profile),
		Env: []string{"DISPLAY=" + s.display, "HOME=" + s.cfg.Scratch.Path(".")},
	})
	if err != nil {
		return fmt.Errorf("start the browser: %w", err)
	}

	s.await(chrome)

	s.DevTools, err = s.debugger(ctx, filepath.Join(profile, "DevToolsActivePort"))

	return err
}

/*
browserArgs are what Chrome is started with: two screen pixels for each
of its own, nothing on the page that is not the product's, and no calls
home. A container gives Chrome no sandbox of its own, so the machine it
runs on has to be one that holds nothing else.
*/
func (s *Screen) browserArgs(profile string) []string {
	return []string{
		"--user-data-dir=" + profile, "--remote-debugging-port=0", "--no-sandbox", "--no-first-run",
		"--no-default-browser-check", "--test-type", "--hide-scrollbars", "--password-store=basic",
		"--force-device-scale-factor=" + strconv.Itoa(s.cfg.Scale), "--window-position=0,0",
		fmt.Sprintf("--window-size=%d,%d", s.cfg.Width, s.cfg.Height), "--kiosk",
		"--disable-component-update", "--disable-background-networking", "--disable-sync",
		"--disable-dev-shm-usage",
		"--disable-infobars",
		"--disable-features=Translate,MediaRouter,OptimizationHints", "--disable-gpu", "--app=about:blank",
	}
}

/*
debugger waits for Chrome to write down the port it listens on.
*/
func (s *Screen) debugger(ctx context.Context, file string) (string, error) {
	for deadline := s.clock.Now().Add(startWait); s.clock.Now().Before(deadline); {
		raw, err := os.ReadFile(file) //nolint:gosec // The path is this screen's own.
		if port, _, ok := strings.Cut(string(raw), "\n"); err == nil && ok {
			return "127.0.0.1:" + port, nil
		}

		select {
		case <-ctx.Done():
			return "", fmt.Errorf("start the browser: %w", ctx.Err())
		case <-s.clock.After(startPoll):
		}
	}

	return "", fmt.Errorf("%w: the browser did not start", ErrDisplay)
}

/*
Close ends the browser and the screen, waits until both are gone and
deletes what the browser kept, sign-ins included.
*/
func (s *Screen) Close() {
	if s.Pointer != nil {
		s.Pointer.close()
	}

	s.stop()

	for _, wait := range s.ended {
		wait()
	}

	_ = s.cfg.Scratch.Delete("profile")
}

/*
Film starts the camera on the top of the screen, as high as asked, in
CSS pixels. What it returns stops it. Each picture carries the time it
was taken, in seconds since 1970.
*/
func (s *Screen) Film(ctx context.Context, height, rate int, name string) (func() error, error) {
	hear, say := io.Pipe()

	camera, err := s.run.Start(ctx, process.Cmd{Name: s.cfg.Programs.Film, Stdin: hear, Args: []string{
		"-y", "-v", "error", "-copyts", "-f", "x11grab", "-draw_mouse", "0", "-framerate", strconv.Itoa(rate),
		"-video_size", fmt.Sprintf("%dx%d", s.cfg.Width*s.cfg.Scale, height*s.cfg.Scale), "-i", s.display,
		"-c:v", "libx264", "-preset", "ultrafast", "-qp", "6", "-pix_fmt", "yuv444p", s.cfg.Scratch.Path(name),
	}})
	if err != nil {
		return nil, fmt.Errorf("start the camera: %w", err)
	}

	return func() error {
		_, _ = say.Write([]byte("q"))
		_ = say.Close()

		if _, err := camera.Wait(); err != nil {
			return fmt.Errorf("stop the camera: %w", err)
		}

		return nil
	}, nil
}
