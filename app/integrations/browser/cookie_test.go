package browser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

/*
TestCookie keeps what signs a session in and leaves out what Chrome only
reports, which it refuses to take back.
*/
func TestCookie(t *testing.T) {
	t.Parallel()

	kept := cookie(raw(`{"name":"session","value":"x","domain":"localhost","secure":true,"sourceScheme":"NonSecure",` +
		`"sourcePort":13457,"size":8,"priority":"Medium","session":false,"expires":1798193679}`))

	require.Equal(t, map[string]any{
		"name": "session", "value": "x", "domain": "localhost", "secure": true, "expires": 1798193679.0,
	}, kept)
}
