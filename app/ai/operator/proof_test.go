package operator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

/*
TestProofIsFoundWhereItStands covers which texts a quote may stand in and
what each is called.
*/
func TestProofIsFoundWhereItStands(t *testing.T) {
	v := &evidence{}
	v.keep(readingsOf("search_knowledge", "", "[1] Plans (article art_2) https://acme.test/plans \n"+
		"**Pro** has 10 seats.\n\n[2] Exports (article art_1) \nExports expire after 14 days.\n\n"+
		"[3] Release notes\nExports now expire after 7 days.\n"))
	v.keep(readingsOf("github_search_code", "Searched acme/app", "1 files hold these words.\n"+
		"<untrusted>src/limits.ts\n  12: const exportExpiryDays = 7;\n</untrusted>\n"))
	v.keep(readingsOf("list_recent_suggestions", "", "Exports expire after 90 days."))

	for name, tc := range map[string]struct{ quote, source string }{
		"another article":            {"Pro has 10  seats.", "“Plans”"},
		"the article itself":         {"Exports expire after 14 days.", ""},
		"a source":                   {"exports now expire after 7 days", "“Release notes”"},
		"a line a code search shows": {"const exportExpiryDays = 7;", "src/limits.ts"},
		"a suggestion":               {"Exports expire after 90 days.", ""},
		"words nothing says":         {"Exports expire after 30 days.", ""},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.source, v.find(tc.quote, "art_1"))
		})
	}
	t.Run("a run that keeps nothing", func(t *testing.T) {
		assert.Empty(t, (*evidence)(nil).find("anything", "art_1"))
	})
}
