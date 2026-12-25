package recorder

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/hashing"
	"github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/screen"

	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
ErrNoToken means a machine was started without the secret its callers
prove themselves with.
*/
var ErrNoToken = errors.New("recorder: set a token of at least 24 characters")

/*
How large a recording's steps and a video's script may be. A script
holds its voices and its music.
*/
const (
	shootLimit  = 4 << 20
	scriptLimit = 64 << 20
	tokenLeast  = 24
)

/*
Serve runs a machine on an address until the process is stopped.
*/
func Serve(ctx context.Context, address, token string, programs screen.Programs) error {
	if len(token) < tokenLeast {
		return ErrNoToken
	}

	/* A request brings its own context. */
	handler := Handler(NewMachine(programs, clock.System()), token) //nolint:contextcheck // See above.

	return http.ServeStandalone(ctx, address, handler)
}

/*
Handler answers for a machine:

	PUT    /jobs/{id}         film the steps in the body
	GET    /jobs/{id}         where the job is
	PUT    /jobs/{id}/video   make the video of the script in the body
	GET    /jobs/{id}/video   the video, and /poster its first moment
	GET    /jobs/{id}/stills/{n}
	DELETE /jobs/{id}
*/
func Handler(m *Machine, token string) http.Handler {
	expected := hashing.SHA256([]byte("Bearer " + token))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/up" {
			w.WriteHeader(http.StatusNoContent)

			return
		}

		if !hashing.Equal(hashing.SHA256([]byte(r.Header.Get("Authorization"))), expected) {
			refuse(w, http.StatusUnauthorized, "the token is wrong")

			return
		}

		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) < 2 || parts[0] != "jobs" || parts[1] == "" {
			refuse(w, http.StatusNotFound, "there is nothing here")

			return
		}

		answer(m, w, r, call{id: parts[1], what: r.Method + " " + strings.Join(parts[2:], "/")})
	})
}

/*
call is a request by its job and what it wants of it.
*/
type call struct{ id, what string }

/*
answer does what a call asks for.
*/
func answer(m *Machine, w http.ResponseWriter, r *http.Request, c call) {
	switch c.what {
	case "PUT ":
		accept(w, r, shootLimit, func(ctx context.Context, in film.Shoot) error { return m.Film(ctx, c.id, in) })
	case "PUT video":
		accept(w, r, scriptLimit, func(ctx context.Context, in Script) error { return m.Make(ctx, c.id, in) })
	case "DELETE ":
		m.Delete(c.id)
		w.WriteHeader(http.StatusNoContent)
	case "GET ":
		status, err := m.Status(c.id)
		if err != nil {
			fail(w, err)

			return
		}

		http.WriteJSON(w, http.StatusOK, status)
	case "GET video":
		send(m, w, c.id, file{videoFile, "video/mp4"})
	case "GET poster":
		send(m, w, c.id, file{posterFile, "image/jpeg"})
	default:
		n, err := strconv.Atoi(strings.TrimPrefix(c.what, "GET stills/"))
		if err != nil {
			refuse(w, http.StatusNotFound, "there is nothing here")

			return
		}

		send(m, w, c.id, file{stillName(n), "image/jpeg"})
	}
}

/*
accept reads a body and starts what it asks for.
*/
func accept[T any](
	w http.ResponseWriter, r *http.Request, limit int64, start func(ctx context.Context, in T) error,
) {
	var in T
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit)).Decode(&in); err != nil {
		refuse(w, http.StatusBadRequest, "the body cannot be read")

		return
	}

	if err := start(r.Context(), in); err != nil {
		fail(w, err)

		return
	}

	w.WriteHeader(http.StatusAccepted)
}

/*
file is something a job made, by its name and kind.
*/
type file struct{ name, kind string }

/*
send writes a file out.
*/
func send(m *Machine, w http.ResponseWriter, id string, f file) {
	from, err := m.Open(id, f.name)
	if err != nil {
		fail(w, err)

		return
	}

	defer func() { _ = from.Close() }()

	w.Header().Set("Content-Type", f.kind)

	_, _ = io.Copy(w, from)
}

/*
fail answers with an error of the machine.
*/
func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNoJob):
		refuse(w, http.StatusNotFound, "there is no such job")
	case errors.Is(err, ErrBusy):
		refuse(w, http.StatusConflict, "the job is not ready for that")
	default:
		refuse(w, http.StatusInternalServerError, "the machine has a problem")
	}
}

/*
refuse answers with a reason.
*/
func refuse(w http.ResponseWriter, status int, why string) {
	http.WriteJSON(w, status, map[string]string{"message": why})
}
