package operator

import (
	"testing"

	"github.com/stretchr/testify/require"
)

/*
TestPassagesKeepTablesWhole refuses to leave a table's heading behind
without its rows.
*/
func TestPassagesKeepTablesWhole(t *testing.T) {
	const heading = "| Trigger | Opens |\n| --- | --- |\n"
	const rows = "| **Never** | Nothing |\n| **Always** | Every message |"
	body := "## Triggers\n\n" + heading + rows + "\n\nMore."

	_, _, err := applyPassages(body, []passageEdit{{Find: rows, Replace: "The choices are gone."}})
	require.ErrorContains(t, err, "leave a table without rows")

	out, _, err := applyPassages(body, []passageEdit{{Find: heading + rows, Replace: "The choices are gone."}})
	require.NoError(t, err)
	require.Equal(t, "## Triggers\n\nThe choices are gone.\n\nMore.", out)

	_, _, err = applyPassages(body, []passageEdit{{Find: "| **Never** | Nothing |", Replace: ""}})
	require.NoError(t, err)
}
