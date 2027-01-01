package providers

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/httpclient"
)

func TestHostPortIsAlwaysAnAddressTheClientAllows(t *testing.T) {
	t.Parallel()

	for address, want := range map[string]string{
		"https://dimmi-recorder.example.workers.dev":     "dimmi-recorder.example.workers.dev:443",
		"https://dimmi-recorder.example.workers.dev:443": "dimmi-recorder.example.workers.dev:443",
		"wss://chrome.example.com":                       "chrome.example.com:443",
		"http://recorder":                                "recorder:80",
		"http://recorder:8090":                           "recorder:8090",
		"http://[::1]:9222":                              "[::1]:9222",
		"http://[::1]":                                   "[::1]:80",
	} {
		u, err := url.Parse(address)
		require.NoError(t, err)
		assert.Equal(t, want, hostPort(u), address)

		_, err = httpclient.New(httpclient.Config{AllowHosts: []string{hostPort(u)}})
		assert.NoError(t, err, address)
	}
}
