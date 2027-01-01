package recorder_test

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient"
	"github.com/dimmihq/dimmi/framework/httpclient/httpclienttest"

	"github.com/dimmihq/dimmi/app/integrations/recorder"
)

/*
Many videos that are done together are brought back a few at a time. The
machines of the others are asked about meanwhile, or they would stop.
*/
func TestVideosComeBackAFewAtATime(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		const all, atOnce = 25, 10

		var asked, kept, holding atomic.Int32

		web, err := httpclient.New(httpclient.Config{AllowFakes: true})
		require.NoError(t, err)

		httpclienttest.New(web).Serve("https://recorder.test/*", http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet && !strings.HasSuffix(r.URL.Path, "/video") &&
					!strings.HasSuffix(r.URL.Path, "/poster") {
					asked.Add(1)
					_, _ = fmt.Fprint(w, `{"state":"made","result":{"seconds":12}}`)
				}
			}))

		client := &recorder.Client{HTTP: web, Clock: clock.System(), URL: "https://recorder.test", Token: token}

		var wg sync.WaitGroup
		for i := range all {
			wg.Go(func() {
				err := client.Make(t.Context(), fmt.Sprintf("job-%d", i), recorder.Script{}, func(recorder.Made) error {
					defer holding.Add(-1)

					assert.LessOrEqual(t, holding.Add(1), int32(atOnce))
					<-clock.System().After(time.Minute)
					kept.Add(1)

					return nil
				})
				assert.NoError(t, err)
			})
		}

		<-clock.System().After(30 * time.Second)
		assert.Equal(t, int32(atOnce), holding.Load())
		assert.Greater(t, asked.Load(), int32(2*all))

		wg.Wait()
		assert.Equal(t, int32(all), kept.Load())
	})
}
