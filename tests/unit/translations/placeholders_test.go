package translations_test

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/lang"
)

/*
singleBrace finds a placeholder written {name} instead of {{.name}},
which the translator never fills, so readers see the braces.
*/
var singleBrace = regexp.MustCompile(`(^|[^{])\{[a-z_]+\}`)

func TestPlaceholders(t *testing.T) {
	t.Parallel()

	files := lang.Files()

	err := fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".json") {
			return err
		}

		body, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}

		for i, line := range strings.Split(string(body), "\n") {
			assert.Falsef(t, singleBrace.MatchString(line),
				"%s:%d writes a placeholder as {name}; use {{.name}}: %s", path, i+1, strings.TrimSpace(line))
		}

		return nil
	})
	require.NoError(t, err)
}
