/*
|--------------------------------------------------------------------------
| Error Responses
|--------------------------------------------------------------------------
|
| Every failure reaches the client as one JSON shape: a message a person
| can read, a stable code a program can branch on, the broken fields of a
| rejected input, and any details the fault carries. Domain code returns
| faults and validation errors and never picks a status; the status comes
| from the fault's kind here, in one place.
|
| The message follows the locale of the request: the translator the
| context carries looks it up by code as "errors.<code>", with the
| fault's details as arguments, and keeps the original text when no
| locale has one. The code, the field keys and the details never change
| with the locale, so programs keep branching on them.
|
| Anything that is not a fault is a bug or an outage. The client gets a
| plain 500 that leaks nothing, and the error itself goes to the log and
| the error reporter, because nobody else will ever see it.
|
*/

package http

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"maps"
	"net/http"
	"strconv"
	"strings"

	"github.com/dimmihq/dimmi/framework/fault"
	"github.com/dimmihq/dimmi/framework/i18n"
	"github.com/dimmihq/dimmi/framework/log"
	"github.com/dimmihq/dimmi/framework/validation"
)

//go:embed lang
var messages embed.FS

/*
Messages returns the framework's English error messages, keyed by error
code under the "errors" group, as <locale>/<group>.json files for the
application's translator.
*/
func Messages() fs.FS {
	sub, _ := fs.Sub(messages, "lang")

	return sub
}

/*
The codes the renderer gives errors that carry none of their own.
*/
const (
	CodeValidationFailed = "validation_failed"
	CodeInternal         = "internal_error"
	CodePayloadTooLarge  = "payload_too_large"
)

/*
ResponseError is an error as the client receives it.

Status is the HTTP status. Message is safe to show a person and Code is
stable for programs. Errors maps each rejected field to its messages and
is only set for invalid input. Meta holds the fault's details, written
beside message and code at the top level of the body.
*/
type ResponseError struct {
	Status  int                 `json:"-"`
	Message string              `json:"message"`
	Code    string              `json:"code"`
	Errors  map[string][]string `json:"errors,omitempty"`
	Meta    map[string]any      `json:"-"`
}

/*
Error returns the code and message, for logs.
*/
func (e *ResponseError) Error() string {
	return e.Code + ": " + e.Message
}

/*
GetStatus returns the HTTP status, which lets the API layer send the
error as it is.
*/
func (e *ResponseError) GetStatus() int {
	return e.Status
}

/*
GetHeaders returns the headers the response carries beside its body: a
Retry-After in whole seconds when the error says when to try again,
through a retry_after detail, so clients and proxies need not read the
body to back off.
*/
func (e *ResponseError) GetHeaders() http.Header {
	header := http.Header{}

	if seconds, ok := e.Meta["retry_after"].(int); ok && seconds > 0 {
		header.Set("Retry-After", strconv.Itoa(seconds))
	}

	return header
}

/*
MarshalJSON writes the body with the details beside message and code.
The message, code and field errors always win over a detail of the same
name.
*/
func (e *ResponseError) MarshalJSON() ([]byte, error) {
	body := make(map[string]any, len(e.Meta)+3)
	maps.Copy(body, e.Meta)
	body["message"] = e.Message
	body["code"] = e.Code

	if len(e.Errors) > 0 {
		body["errors"] = e.Errors
	}

	return json.Marshal(body)
}

/*
Errors turns errors into responses.

Report receives every error that is not a fault, after it is logged,
so it can reach an error tracker; it may be nil. Statuses overrides the
status for fault codes whose kind maps to the wrong one, such as a
malformed header that deserves 400 rather than 422.
*/
type Errors struct {
	Report   func(ctx context.Context, err error)
	Statuses map[string]int
}

/*
Render writes the error as the JSON envelope.
*/
func (e Errors) Render(w ResponseWriter, r *Request, err error) {
	res := e.Resolve(r.Context(), err)

	maps.Copy(w.Header(), res.GetHeaders())

	WriteJSON(w, res.Status, res)
}

/*
Resolve returns the response for the error, its message in the locale
of the context. Errors that are not faults are logged and reported here
and come back as a bare 500.
*/
func (e Errors) Resolve(ctx context.Context, err error) *ResponseError {
	if res, ok := errors.AsType[*ResponseError](err); ok {
		return localize(ctx, res)
	}

	if invalid, ok := errors.AsType[*validation.Error](err); ok {
		return &ResponseError{
			Status:  http.StatusUnprocessableEntity,
			Message: summarize(ctx, invalid),
			Code:    CodeValidationFailed,
			Errors:  invalid.Messages(),
		}
	}

	if f, ok := errors.AsType[*fault.Error](err); ok {
		e.note(ctx, f, err)
		res := &ResponseError{Status: e.status(f), Message: f.Message(), Code: f.Code(), Meta: f.Meta()}

		return blame(localize(ctx, res), f.Field())
	}

	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return localize(ctx, StatusError(http.StatusRequestEntityTooLarge))
	}

	e.fail(ctx, err)

	return localize(ctx, StatusError(http.StatusInternalServerError))
}

/*
RenderBug logs and reports an error that can only be a bug, such as a
panic with its stack, and answers with a bare 500. The error itself
never reaches the response.
*/
func (e Errors) RenderBug(w ResponseWriter, r *Request, err error) {
	e.fail(r.Context(), err)
	e.Render(w, r, StatusError(http.StatusInternalServerError))
}

/*
note logs a fault that carries a cause behind it, such as a provider's
refusal, which the response alone would hide. A fault saying something
the request depended on failed or is unavailable is also handed to
Report, since a person needs to look at it; any other is logged only.
*/
func (e Errors) note(ctx context.Context, f *fault.Error, err error) {
	dependency := f.Kind() == fault.FailedDependency || f.Kind() == fault.Unavailable

	if err.Error() == f.Error() && !dependency {
		return
	}

	attrs := []log.Attr{log.String("code", f.Code()), log.String("kind", string(f.Kind())), log.Err(err)}
	if !dependency {
		log.From(ctx).LogAttrs(ctx, slog.LevelWarn, "request refused", attrs...)

		return
	}

	log.From(ctx).LogAttrs(ctx, slog.LevelError, "request failed on a dependency", attrs...)

	if e.Report != nil {
		e.Report(ctx, err)
	}
}

/*
fail logs an error that is not a fault and hands it to Report.
*/
func (e Errors) fail(ctx context.Context, err error) {
	log.From(ctx).ErrorContext(ctx, "request failed", log.Err(err))

	if e.Report != nil {
		e.Report(ctx, err)
	}
}

/*
localize returns the response with the message its code has in the
locale of the context, or the response as it is when the context
carries no translator, no locale has a message for the code, or the
response lists rejected fields, whose message summarizes them.
*/
func localize(ctx context.Context, res *ResponseError) *ResponseError {
	t := i18n.From(ctx)
	if t == nil || len(res.Errors) > 0 {
		return res
	}

	message, ok := t.Lookup(ctx, "errors."+res.Code, i18n.Args(res.Meta))
	if !ok {
		return res
	}

	localized := *res
	localized.Message = message

	return &localized
}

/*
blame lists the response's message under the field a fault blames, the
way a rejected field is reported, keeping the fault's own code.
*/
func blame(res *ResponseError, field string) *ResponseError {
	if field == "" {
		return res
	}

	blamed := *res
	blamed.Errors = map[string][]string{field: {res.Message}}

	return &blamed
}

/*
summarize returns the first message of a failed validation followed by
how many more there are, in the locale of the context.
*/
func summarize(ctx context.Context, invalid *validation.Error) string {
	t := i18n.From(ctx)
	if t == nil || len(invalid.Violations) < 2 {
		return invalid.Message()
	}

	args := i18n.Args{"message": invalid.Violations[0].Message, "count": len(invalid.Violations) - 1}
	if message, ok := t.Lookup(ctx, "validation.summary", args); ok {
		return message
	}

	return invalid.Message()
}

func (e Errors) status(f *fault.Error) int {
	if status, ok := e.Statuses[f.Code()]; ok {
		return status
	}

	if status, ok := queryCodeStatuses()[f.Code()]; ok {
		return status
	}

	return kindStatuses()[f.Kind()]
}

/*
StatusError returns the plain error response for a status, with the
standard code and message for it, as used for unknown routes and
refused methods.
*/
func StatusError(status int) *ResponseError {
	code, ok := statusCodes()[status]
	if !ok {
		code = strings.ReplaceAll(strings.ToLower(http.StatusText(status)), " ", "_")
	}

	message := http.StatusText(status) + "."
	if status == http.StatusInternalServerError {
		message = "Server Error."
	}

	return &ResponseError{Status: status, Message: message, Code: code}
}

/*
WriteJSON writes the value as a JSON response with the status. A value
that cannot be encoded is a programming error, so the client gets an
empty 500 instead of a broken body.
*/
func WriteJSON(w ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(append(body, '\n'))
}

/*
kindStatuses maps every fault kind to its status.
*/
func kindStatuses() map[fault.Kind]int {
	return map[fault.Kind]int{
		fault.NotFound:         http.StatusNotFound,
		fault.Conflict:         http.StatusConflict,
		fault.Forbidden:        http.StatusForbidden,
		fault.Unauthenticated:  http.StatusUnauthorized,
		fault.Invalid:          http.StatusUnprocessableEntity,
		fault.Gone:             http.StatusGone,
		fault.Locked:           http.StatusLocked,
		fault.TooLarge:         http.StatusRequestEntityTooLarge,
		fault.RateLimited:      http.StatusTooManyRequests,
		fault.FailedDependency: http.StatusFailedDependency,
		fault.Unavailable:      http.StatusServiceUnavailable,
		fault.PaymentRequired:  http.StatusPaymentRequired,
		fault.Internal:         http.StatusInternalServerError,
	}
}

/*
queryCodeStatuses lists the faults about a malformed list query, which
are bad requests rather than invalid input.
*/
func queryCodeStatuses() map[string]int {
	return map[string]int{
		"invalid_cursor":    http.StatusBadRequest,
		"invalid_filter":    http.StatusBadRequest,
		"invalid_sort":      http.StatusBadRequest,
		"invalid_include":   http.StatusBadRequest,
		"invalid_limit":     http.StatusBadRequest,
		"invalid_parameter": http.StatusBadRequest,
	}
}

/*
statusCodes names the statuses whose code is not their text in snake
case.
*/
func statusCodes() map[int]string {
	return map[int]string{
		http.StatusUnauthorized:          "unauthenticated",
		http.StatusRequestEntityTooLarge: CodePayloadTooLarge,
		http.StatusUnprocessableEntity:   CodeValidationFailed,
		http.StatusInternalServerError:   CodeInternal,
	}
}
