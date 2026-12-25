package archive_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/archive"
	"github.com/dimmihq/dimmi/framework/clock"
)

/*
packed is a gzipped tar of the entries, in order.
*/
func packed(t *testing.T, entries ...tar.Header) *bytes.Buffer {
	t.Helper()

	var out bytes.Buffer

	zipped := gzip.NewWriter(&out)
	w := tar.NewWriter(zipped)

	for _, e := range entries {
		body := e.PAXRecords["ACME.body"]
		e.PAXRecords, e.Mode, e.Size = nil, 0o644, int64(len(body))
		require.NoError(t, w.WriteHeader(&e))
		_, err := w.Write([]byte(body))
		require.NoError(t, err)
	}

	require.NoError(t, w.Close())
	require.NoError(t, zipped.Close())

	return &out
}

/*
file is one regular file of an archive.
*/
func file(name, body string) tar.Header {
	return tar.Header{Typeflag: tar.TypeReg, Name: name, PAXRecords: map[string]string{"ACME.body": body}}
}

/*
roomy are limits no test's files reach.
*/
func roomy() archive.Limits {
	return archive.Limits{Archive: 1 << 20, File: 1 << 10, Total: 1 << 20, Files: 100}
}

func TestUnpack(t *testing.T) {
	t.Run("keeps the text files asked for, without the folder they sit under", func(t *testing.T) {
		t.Setenv("TMPDIR", t.TempDir())

		tree, err := archive.Unpack(packed(t,
			tar.Header{Typeflag: tar.TypeDir, Name: "acme-app-1a2b/"},
			file("acme-app-1a2b/src/b.ts", "two"), file("acme-app-1a2b/a.md", "one"),
			file("acme-app-1a2b/logo.png", "\x89PNG\x00"), file("acme-app-1a2b/.env", "SECRET=1"),
			file("acme-app-1a2b/large.txt", strings.Repeat("x", 2<<10)),
		), archive.Options{
			Limits: roomy(), StripRoot: true, Keep: func(name string) bool { return name != ".env" },
		})
		require.NoError(t, err)

		assert.Equal(t, []string{"a.md", "src/b.ts"}, tree.Files())
		assert.False(t, tree.Partial())

		body, ok := tree.Read("src/b.ts")
		assert.True(t, ok)
		assert.Equal(t, "two", string(body))

		_, ok = tree.Read(".env")
		assert.False(t, ok)

		require.NoError(t, tree.Close())

		left, err := os.ReadDir(os.TempDir())
		require.NoError(t, err)
		assert.Empty(t, left, "closing deletes the folder")
	})

	t.Run("never writes or reads outside its folder", func(t *testing.T) {
		outside := t.TempDir()
		t.Setenv("TMPDIR", t.TempDir())
		require.NoError(t, os.WriteFile(filepath.Join(outside, "secret"), []byte("secret"), 0o600))

		tree, err := archive.Unpack(packed(t,
			file("../../escaped", "x"), file("/etc/escaped", "x"),
			tar.Header{Typeflag: tar.TypeSymlink, Name: "link", Linkname: outside},
			file("link/secret", "mine"), file("ok", "fine"),
		), archive.Options{Limits: roomy()})
		require.NoError(t, err)
		t.Cleanup(func() { _ = tree.Close() })

		assert.Equal(t, []string{"link/secret", "ok"}, tree.Files())

		body, ok := tree.Read("link/secret")
		assert.True(t, ok)
		assert.Equal(t, "mine", string(body), "the link was not made")

		_, ok = tree.Read("../" + filepath.Base(outside) + "/secret")
		assert.False(t, ok)

		kept, err := os.ReadFile(filepath.Join(outside, "secret")) //nolint:gosec // the test's own file
		require.NoError(t, err)
		assert.Equal(t, "secret", string(kept))
	})

	t.Run("stops at the sum and the number of files, and says so", func(t *testing.T) {
		t.Setenv("TMPDIR", t.TempDir())

		for _, limits := range []archive.Limits{
			{Archive: 1 << 20, File: 100, Total: 5, Files: 100}, {Archive: 1 << 20, File: 100, Total: 100, Files: 1},
		} {
			tree, err := archive.Unpack(packed(t, file("a", "one"), file("b", "two")),
				archive.Options{Limits: limits})
			require.NoError(t, err)

			assert.Equal(t, []string{"a"}, tree.Files())
			assert.True(t, tree.Partial())
			require.NoError(t, tree.Close())
		}
	})

	t.Run("refuses an archive past its limit or not an archive, leaving nothing", func(t *testing.T) {
		t.Setenv("TMPDIR", t.TempDir())

		limits := roomy()
		limits.Archive = 20

		_, err := archive.Unpack(packed(t, file("a", "one")), archive.Options{Limits: limits})
		require.ErrorIs(t, err, archive.ErrTooLarge)

		_, err = archive.Unpack(strings.NewReader("not an archive"), archive.Options{Limits: roomy()})
		require.Error(t, err)

		left, err := os.ReadDir(os.TempDir())
		require.NoError(t, err)
		assert.Empty(t, left)
	})

	t.Run("sweeps the folders a dead process left", func(t *testing.T) {
		t.Setenv("TMPDIR", t.TempDir())

		old := filepath.Join(os.TempDir(), "source-archive-old")
		fresh := filepath.Join(os.TempDir(), "source-archive-new")
		require.NoError(t, os.Mkdir(old, 0o700))
		require.NoError(t, os.Mkdir(fresh, 0o700))

		past := clock.System().Now().Add(-3 * time.Hour)
		require.NoError(t, os.Chtimes(old, past, past))

		tree, err := archive.Unpack(packed(t, file("a", "one")), archive.Options{Limits: roomy()})
		require.NoError(t, err)
		require.NoError(t, tree.Close())

		assert.NoDirExists(t, old)
		assert.DirExists(t, fresh)
	})
}
