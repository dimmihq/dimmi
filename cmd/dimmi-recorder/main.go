/*
|--------------------------------------------------------------------------
| The Recorder
|--------------------------------------------------------------------------
|
| The program of the machine that films products and makes videos of
| them. It is apart from dimmi itself because it opens other people's
| pages in a browser: it gets no database, no keys and no settings but
| the address it listens on, the secret dimmi proves itself with, and the
| names of the programs it runs.
|
*/

// Package main is the program of the machine that records videos.
package main

import (
	"context"
	"os"

	"github.com/dimmihq/dimmi/framework/screen"

	"github.com/dimmihq/dimmi/app/integrations/recorder"
)

func main() {
	err := recorder.Serve(context.Background(), setting("ADDRESS", ":8090"), setting("TOKEN", ""), screen.Programs{
		Screen: setting("SCREEN", "Xvfb"), Browser: setting("BROWSER", "chromium"), Film: setting("FILM", "ffmpeg"),
	})
	if err != nil {
		_, _ = os.Stderr.WriteString(err.Error() + "\n")

		os.Exit(1)
	}
}

/*
setting reads DIMMI_RECORDER_<name>.
*/
func setting(name, otherwise string) string {
	if value := os.Getenv("DIMMI_RECORDER_" + name); value != "" {
		return value
	}

	return otherwise
}
