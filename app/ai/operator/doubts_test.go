package operator

import (
	"testing"

	"github.com/stretchr/testify/require"
)

/*
TestNoDoubts refuses the writer's own doubts in an article, and leaves
ordinary instructions alone.
*/
func TestNoDoubts(t *testing.T) {
	for _, said := range []string{
		"The product did not confirm that this saved view can be shared.",
		"The screenshots confirm the controls for starting a task.",
		"I couldn't verify the last step.",
	} {
		require.Error(t, noDoubts("", said), said)
	}

	for _, fine := range []string{
		"If you do not see the button, ask an admin.",
		"Add a screenshot to the ticket.",
		"Click **Confirm**.",
	} {
		require.NoError(t, noDoubts("", fine), fine)
	}

	const old = "The screenshots show the old menu."
	require.NoError(t, noDoubts(old, old+" Click **Save**."), "words that were there before the edit")
	require.Error(t, noDoubts(old, old+" I could not confirm where the saved company appears."))
}
