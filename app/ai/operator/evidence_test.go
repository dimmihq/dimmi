package operator

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

/*
TestUnsupported covers which edits of a routine's run are refused: a
figure nothing says, and a blank left for somebody to fill.
*/
func TestUnsupported(t *testing.T) {
	const current = "Upload up to 10,000 contacts. See [limits](https://acme.test/v/2024) or [1]."

	for name, tc := range map[string]struct {
		read, body, wrong string
	}{
		"a figure read in the code":      {"large: 50_000,", "Upload up to 50,000 contacts.", ""},
		"a figure of the article itself": {"", "Upload 10000 contacts.", ""},
		"seconds read, hours written":    {"ttl = 86400", "The link works for 24 hours.", ""},
		"bytes read, megabytes written":  {"max: 26214400", "Files up to 25 MB.", ""},
		"a lone digit":                   {"", "Do these 3 things.", ""},
		"a list and a picture's address": {"", "10. Save.\n11. Done.\n\n![A](/help-images/99-88.png)", ""},
		"a link and a kept reference":    {"", "See [our limits](/limits) or [1].", ""},
		"an invented figure":             {"sizes.large", "Upload up to 100,000 contacts.", "100000"},
		"a blank":                        {"sizes.large", "Upload up to [new contact limit] contacts.", "blank"},
	} {
		t.Run(name, func(t *testing.T) {
			s := &session{evidence: &evidence{strict: true}}
			s.evidence.saw(tc.read)
			err := s.unsupported(current, tc.body)
			if tc.wrong == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, errBadArguments)
			assert.Contains(t, err.Error(), tc.wrong)

			nothing := []byte(`{"reason":"Could not find it."}`)
			s.routine = &routineRun{}
			_, err = (&Engine{}).markNoop(t.Context(), s, nothing)
			require.ErrorIs(t, err, errBadArguments)
			_, err = (&Engine{}).markNoop(t.Context(), s, nothing)
			require.NoError(t, err)
			assert.False(t, s.routine.noop)
		})
	}
	t.Run("a chat is not checked", func(t *testing.T) {
		require.NoError(t, (&session{}).unsupported(current, "Up to 99,999."))
	})
}
