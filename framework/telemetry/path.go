/*
|--------------------------------------------------------------------------
| Paths That Hold A Secret
|--------------------------------------------------------------------------
|
| A request's span names the path it came to. Where the path itself is
| the proof, such as a webhook ending in a token, the span must not keep
| it, since more people read traces than may use the address.
|
*/

package telemetry

import (
	"context"

	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
	"go.opentelemetry.io/otel/trace"
)

/*
MaskPath replaces the path on the request's span, such as with the
route's pattern.
*/
func MaskPath(ctx context.Context, shown string) {
	trace.SpanFromContext(ctx).SetAttributes(semconv.URLPath(shown))
}
