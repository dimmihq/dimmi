package mcpserver

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

/*
pass lets that much of the test's own time go by, or the context end.
*/
func pass(ctx context.Context, d time.Duration) {
	wait, stop := context.WithTimeout(ctx, d)
	defer stop()

	<-wait.Done()
}

func TestPatiently(t *testing.T) {
	t.Parallel()

	after := func(d time.Duration, ended *error) func(context.Context) (any, error) {
		return func(ctx context.Context) (any, error) {
			pass(ctx, d)
			*ended = ctx.Err()

			return "answer", nil
		}
	}
	still := working("Read it later.", map[string]any{"thread": "opt_1", "body": "Hi"})

	t.Run("returns an answer that comes in time", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			var ended error
			got, err := patiently(t.Context(), still, after(patience-time.Second, &ended))
			require.NoError(t, err)
			assert.Equal(t, "answer", got)
		})
	})

	t.Run("says the work goes on, and lets it", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			ended := context.Canceled
			got, err := patiently(t.Context(), still, after(5*time.Minute, &ended))
			require.NoError(t, err)

			out, ok := got.(Output)
			require.True(t, ok)
			assert.Contains(t, out.text, "opt_1")
			assert.Equal(t, map[string]any{
				"status": "working", "message": "Read it later.", "thread": "opt_1",
			}, out.data)

			pass(t.Context(), 10*time.Minute)
			synctest.Wait()
			assert.NoError(t, ended)
		})
	})

	t.Run("goes on when the assistant gives up", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()

			ended := context.Canceled
			_, err := patiently(ctx, still, after(time.Minute, &ended))
			require.ErrorIs(t, err, context.DeadlineExceeded)

			pass(t.Context(), 2*time.Minute)
			synctest.Wait()
			assert.NoError(t, ended)
		})
	})
}
