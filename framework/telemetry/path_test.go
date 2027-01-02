package telemetry_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/dimmihq/dimmi/framework/telemetry"
)

func TestMaskPath(t *testing.T) {
	t.Parallel()

	t.Run("keeps a secret path off the request's span", func(t *testing.T) {
		t.Parallel()
		spans := tracetest.NewSpanRecorder()
		provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans))
		handler := otelhttp.NewHandler(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			telemetry.MaskPath(r.Context(), "/hooks/{token}")
		}), "test", otelhttp.WithTracerProvider(provider))

		request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/hooks/s3cret", http.NoBody)
		handler.ServeHTTP(httptest.NewRecorder(), request)

		require.Len(t, spans.Ended(), 1)
		for _, a := range spans.Ended()[0].Attributes() {
			assert.NotContains(t, a.Value.String(), "s3cret", string(a.Key))
		}
	})
}
