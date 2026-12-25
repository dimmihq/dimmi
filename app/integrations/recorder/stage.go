package recorder

import (
	"context"
	"fmt"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/process"
	"github.com/dimmihq/dimmi/framework/screen"

	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
stage is a screen with a browser dimmi can drive on it.
*/
type stage struct {
	programs screen.Programs
	clock    clock.Clock
	run      *process.Process
	scratch  *process.Scratch
	screen   *screen.Screen
	launcher *browser.Launcher
}

/*
openStage starts a screen that keeps its files in a scratch directory.
*/
func openStage(
	ctx context.Context, programs screen.Programs, c clock.Clock, scratch *process.Scratch,
) (*stage, error) {
	seen, err := screen.Open(ctx, screen.Config{
		Programs: programs, Width: film.WindowWidth, Height: film.WindowHeight, Scale: film.Scale, Scratch: scratch,
	}, c)
	if err != nil {
		return nil, fmt.Errorf("open a screen: %w", err)
	}

	client, err := httpclient.New(httpclient.Config{AllowHosts: []string{seen.DevTools}})
	if err != nil {
		seen.Close()

		return nil, fmt.Errorf("reach the browser: %w", err)
	}

	return &stage{
		programs: programs, clock: c, run: process.New(), scratch: scratch, screen: seen,
		launcher: &browser.Launcher{HTTP: client, Clock: c, URL: "http://" + seen.DevTools},
	}, nil
}
