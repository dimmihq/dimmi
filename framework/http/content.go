package http

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"
)

/*
ServeContent answers with a file that players may ask for in parts, as
browsers do to jump around in a video. A file that cannot be read from
any place, such as one that arrives over the network, is read whole
first. The caller sets the content type.
*/
func ServeContent(w ResponseWriter, r *Request, from io.Reader) error {
	seeker, ok := from.(io.ReadSeeker)
	if !ok {
		whole, err := io.ReadAll(from)
		if err != nil {
			return fmt.Errorf("read a file to serve: %w", err)
		}

		seeker = bytes.NewReader(whole)
	}

	http.ServeContent(w, r, "", time.Time{}, seeker)

	return nil
}
