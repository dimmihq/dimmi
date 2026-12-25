/*
|--------------------------------------------------------------------------
| Unpacked Archives
|--------------------------------------------------------------------------
|
| A gzipped tar, such as a repository's snapshot, is unpacked into a
| folder of its own under the system's temporary directory. The archive
| is somebody else's, so nothing in it is trusted: every file is written
| through an os.Root, which no path or link leads out of, only regular
| text files are kept, and the archive, each file, their sum and their
| number are bounded. What goes past a file's bound is left out; what
| goes past the sum or the number ends the unpacking and marks the tree
| partial.
|
| Close deletes the folder. A process that died before closing leaves
| its folder behind, so opening a tree also sweeps the old ones.
|
*/

package archive

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/clock"
)

/*
ErrTooLarge means the archive itself is larger than the limit.
*/
var ErrTooLarge = errors.New("archive: larger than allowed")

/*
folderPrefix starts the name of every tree's folder, and staleAfter is
the age past which a folder is one a dead process left.
*/
const (
	folderPrefix = "source-archive-"
	staleAfter   = 2 * time.Hour
)

/*
inflation is how many times its size an archive may unzip to. Code
shrinks to about a fifth; far past that is an archive made to burn time.
*/
const inflation = 20

/*
Limits bound an unpacking, in bytes and files. Every one is needed:
a zero keeps nothing.
*/
type Limits struct {
	Archive int64
	File    int64
	Total   int64
	Files   int
}

/*
Options say how an archive is unpacked: its limits, which files to
keep by their path, all of them when Keep is nil, and whether to drop
the single folder everything in it sits under.
*/
type Options struct {
	Limits    Limits
	Keep      func(name string) bool
	StripRoot bool
}

/*
Tree is an unpacked archive. It is safe for concurrent use until it is
closed.
*/
type Tree struct {
	root    *os.Root
	dir     string
	files   []string
	size    int64
	partial bool
}

/*
Unpack unpacks a gzipped tar. It ends early only when the reader does,
so a download is bounded by its request's context.
*/
func Unpack(r io.Reader, o Options) (*Tree, error) {
	sweep()

	dir, err := os.MkdirTemp("", folderPrefix)
	if err != nil {
		return nil, fmt.Errorf("make archive folder: %w", err)
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("open archive folder: %w", err), os.RemoveAll(dir))
	}

	t := &Tree{root: root, dir: dir}

	if err := t.fill(r, o); err != nil {
		return nil, errors.Join(err, t.Close())
	}

	slices.Sort(t.files)
	t.files = slices.Compact(t.files)

	return t, nil
}

/*
fill writes the files the options keep.
*/
func (t *Tree) fill(r io.Reader, o Options) error {
	unzipped, err := gzip.NewReader(&capped{next: r, left: o.Limits.Archive})
	if err != nil {
		return fmt.Errorf("read archive: %w", err)
	}

	defer func() { _ = unzipped.Close() }()

	entries := tar.NewReader(&capped{next: unzipped, left: o.Limits.Archive * inflation})

	for !t.partial {
		head, err := entries.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("unpack archive: %w", err)
		}

		name, ok := nameOf(head, o)
		if !ok || head.Size > o.Limits.File {
			continue
		}

		if len(t.files) >= o.Limits.Files || t.size+head.Size > o.Limits.Total {
			t.partial = true

			continue
		}

		if err := t.keep(name, entries); err != nil {
			return err
		}
	}

	return nil
}

/*
keep stores an entry when it is text. A path the folder cannot hold,
such as one longer than a file name may be, is one file lost and never
the rest.
*/
func (t *Tree) keep(name string, entry io.Reader) error {
	body, err := io.ReadAll(entry)
	if err != nil {
		return fmt.Errorf("unpack archive: %w", err)
	}

	if isText(body) && t.write(name, body) == nil {
		t.size += int64(len(body))
		t.files = append(t.files, name)
	}

	return nil
}

/*
nameOf is the path an entry is kept under, false when it is not kept.
*/
func nameOf(head *tar.Header, o Options) (string, bool) {
	if head.Typeflag != tar.TypeReg {
		return "", false
	}

	name := head.Name

	if o.StripRoot {
		_, rest, ok := strings.Cut(name, "/")
		if !ok {
			return "", false
		}

		name = rest
	}

	name = path.Clean(name)
	if !filepath.IsLocal(name) || name == "." || strings.ContainsAny(name, "\\\n\r\x00") {
		return "", false
	}

	return name, o.Keep == nil || o.Keep(name)
}

/*
write stores one file.
*/
func (t *Tree) write(name string, body []byte) error {
	if dir := path.Dir(name); dir != "." {
		if err := t.root.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("make folder: %w", err)
		}
	}

	if err := t.root.WriteFile(name, body, 0o600); err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	return nil
}

/*
isText reports whether the start of a file reads as text: git's own
test, no zero byte in the first 8,000.
*/
func isText(body []byte) bool {
	return bytes.IndexByte(body[:min(len(body), 8000)], 0) < 0
}

/*
Files lists the paths of the files kept, in order.
*/
func (t *Tree) Files() []string { return t.files }

/*
Partial reports whether files were left out because the archive went
past the sum or the number of files allowed.
*/
func (t *Tree) Partial() bool { return t.partial }

/*
Read returns a file that was kept, false for any other path.
*/
func (t *Tree) Read(name string) ([]byte, bool) {
	if _, kept := slices.BinarySearch(t.files, name); !kept {
		return nil, false
	}

	body, err := t.root.ReadFile(name)

	return body, err == nil
}

/*
Close deletes the folder.
*/
func (t *Tree) Close() error {
	return errors.Join(t.root.Close(), os.RemoveAll(t.dir))
}

/*
sweep deletes the folders dead processes left, best effort.
*/
func sweep() {
	left, err := filepath.Glob(filepath.Join(os.TempDir(), folderPrefix+"*"))
	if err != nil {
		return
	}

	for _, dir := range left {
		if at, err := os.Stat(dir); err == nil && at.IsDir() && clock.System().Now().Sub(at.ModTime()) > staleAfter {
			_ = os.RemoveAll(dir)
		}
	}
}

/*
capped fails a read past the bytes left, so an archive too large is
refused rather than read as one cut short.
*/
type capped struct {
	next io.Reader
	left int64
}

/*
Read reads up to the bytes left and one more, which tells an archive
that fits exactly from one that does not.
*/
func (c *capped) Read(p []byte) (int, error) {
	if c.left < 0 {
		return 0, ErrTooLarge
	}

	if int64(len(p)) > c.left+1 {
		p = p[:c.left+1]
	}

	n, err := c.next.Read(p)
	c.left -= int64(n)

	if c.left < 0 {
		return 0, ErrTooLarge
	}

	return n, err //nolint:wrapcheck // a reader passes io.EOF on as is
}
