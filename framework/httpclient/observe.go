/*
|--------------------------------------------------------------------------
| Failed Calls, Logged
|--------------------------------------------------------------------------
|
| Every outbound call goes through this client, so this is where a
| provider's refusal is seen first and in full. A response of 400 or
| above, or a call that never got a response, is logged with the
| method, host, path, status and the start of what the provider said,
| before any caller turns it into an error of its own. The query string
| is left out, since it can carry keys, and values under secret names
| in the body are masked. A call the caller gave up on is not logged.
|
*/

package httpclient

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/dimmihq/dimmi/framework/log"
)

/*
loggedBody is how much of a failed response's body a log line keeps.
*/
const loggedBody = 4096

/*
observed is a transport that logs the calls that failed.
*/
type observed struct {
	next   http.RoundTripper
	logger log.Logger
}

/*
RoundTrip sends the request and logs it when it failed.
*/
func (o observed) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := o.next.RoundTrip(req)

	ctx := req.Context()
	if err != nil {
		if ctx.Err() == nil && !errors.Is(err, context.Canceled) {
			o.loggerFor(ctx).LogAttrs(ctx, slog.LevelError, "external call failed",
				append(where(req), slog.String("failure", Classify(err)), log.Err(err))...)
		}

		return resp, err
	}

	if resp.StatusCode < http.StatusBadRequest {
		return resp, nil
	}

	level := slog.LevelWarn
	if resp.StatusCode >= http.StatusInternalServerError {
		level = slog.LevelError
	}

	o.loggerFor(ctx).LogAttrs(ctx, level, "external call returned an error",
		append(where(req), slog.Int("status", resp.StatusCode), slog.String("body", peek(resp)))...)

	return resp, nil
}

/*
loggerFor is the client's logger, or the one the context carries.
*/
func (o observed) loggerFor(ctx context.Context) log.Logger {
	if o.logger != nil {
		return o.logger
	}

	return log.From(ctx)
}

/*
where names the call: its method, host and path, never its query.
*/
func where(req *http.Request) []slog.Attr {
	return []slog.Attr{
		slog.String("method", req.Method),
		slog.String("host", req.URL.Host),
		slog.String("path", req.URL.Path),
	}
}

/*
peekCompressed is how much of a compressed body is read to log the start
of what it says. Error bodies are small; this bounds a large one.
*/
const peekCompressed = 64 << 10

/*
peek returns the start of the response's body, decompressed when the
provider compressed it and masked, and puts what it read back untouched
so the caller still reads the whole body as it came.
*/
func peek(resp *http.Response) string {
	if resp.Body == nil {
		return ""
	}

	encoding := strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Encoding")))
	limit := int64(loggedBody)
	if encoding != "" && encoding != "identity" {
		limit = peekCompressed
	}

	head, err := io.ReadAll(io.LimitReader(resp.Body, limit))
	resp.Body = readCloser{Reader: io.MultiReader(bytes.NewReader(head), resp.Body), Closer: resp.Body}

	if err != nil && len(head) == 0 {
		return ""
	}

	text, ok := decode(encoding, head)
	if !ok {
		return "[" + encoding + " body, " + strconv.Itoa(len(head)) + " bytes]"
	}

	return mask(text)
}

/*
decode returns the start of a body in the encoding it was sent in, or
false when it is one this cannot read.
*/
func decode(encoding string, body []byte) (string, bool) {
	var reader io.Reader

	switch encoding {
	case "", "identity":
		reader = bytes.NewReader(body)
	case "gzip", "x-gzip":
		gz, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			return "", false
		}
		defer func() { _ = gz.Close() }()
		reader = gz
	case "deflate":
		reader = flate.NewReader(bytes.NewReader(body))
	default:
		return "", false
	}

	out, err := io.ReadAll(io.LimitReader(reader, loggedBody))
	if err != nil && len(out) == 0 {
		return "", false
	}

	return string(out), true
}

/*
readCloser reads from one reader and closes the original body.
*/
type readCloser struct {
	io.Reader
	io.Closer
}

/*
secretValue matches a JSON or form value under a secret name.
*/
var secretValue = regexp.MustCompile(
	`(?i)("?(?:access_token|refresh_token|id_token|client_secret|secret|password|api_key|token)"?\s*[:=]\s*"?)` +
		`[^"&,\s}]+`)

/*
mask hides the values under secret names in a body.
*/
func mask(body string) string {
	return secretValue.ReplaceAllString(body, "${1}[redacted]")
}
