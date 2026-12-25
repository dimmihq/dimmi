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

/*
TestPassagesWriteAnEmptyArticle is that an article without a text takes
its first one, whatever the edits ask to find.
*/
func TestPassagesWriteAnEmptyArticle(t *testing.T) {
	t.Parallel()

	op := Operation{}
	left := startText(&op, " \n", []passageEdit{
		{Replace: "Open **Share**.\n"}, {Find: "x", Replace: "Click **Copy**."},
	})
	require.Empty(t, left)
	require.Equal(t, "Open **Share**.\n\nClick **Copy**.", *op.Body)

	op = Operation{}
	left = startText(&op, "Text.", []passageEdit{{Replace: "More."}})
	require.Nil(t, op.Body)
	require.ErrorContains(t, editBody(&op, "Text.", left), "nothing to find")
}
