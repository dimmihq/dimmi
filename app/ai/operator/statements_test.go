package operator

import (
	"testing"

	"github.com/stretchr/testify/require"
)

/*
TestStatementsOf lists what can be checked and leaves the rest out.
*/
func TestStatementsOf(t *testing.T) {
	body := "Open **Exports** and pick a format. It is quick! Files expire after 7 days.\n\n## 3 ways to export\n\n" +
		"1. We love lists.\n2. Click **Save**.\n\n| Plan | Limit |\n| --- | --- |\n| Free | 5 files |\n\n" +
		"See [the guide](https://example.com/2024/guide).\n\n```\nlimit = 10\n```\n"

	require.Equal(t, []string{
		"Open **Exports** and pick a format.", "Files expire after 7 days.", "Click **Save**.", "| Free | 5 files |",
	}, statementsOf(body))
}

/*
TestUnbacked reads amounts in another unit, and names the number a quote
does not give.
*/
func TestUnbacked(t *testing.T) {
	require.Empty(t, unbacked("Warns 15 minutes before.", []string{"DefaultWarning = 900"}))
	require.Empty(t, unbacked("Up to 5,000 files, within 1 minute.", []string{"maxFiles = 5_000"}))
	require.Equal(t, []string{"48"}, unbacked("Fails after 48 hours.", []string{"gives up 72 hours after"}))
}
