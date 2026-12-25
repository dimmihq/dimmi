package process

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

/*
Scratch is a directory of its own for the files a program reads and
writes. Whoever makes one removes it.
*/
type Scratch struct{ dir string }

/*
NewScratch makes an empty directory only this user can read.
*/
func NewScratch() (*Scratch, error) {
	dir, err := os.MkdirTemp("", "scratch-")
	if err != nil {
		return nil, fmt.Errorf("make a scratch directory: %w", err)
	}

	return &Scratch{dir: dir}, nil
}

/*
Path is where a file is, for a program's arguments. Nothing but the last
part of the name counts, so no name leads out of the directory.
*/
func (s *Scratch) Path(name string) string { return filepath.Join(s.dir, filepath.Base(name)) }

/*
Write puts a file into the directory.
*/
func (s *Scratch) Write(name string, contents []byte) error {
	if err := os.WriteFile(s.Path(name), contents, 0o600); err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}

	return nil
}

/*
Read returns a whole file.
*/
func (s *Scratch) Read(name string) ([]byte, error) {
	raw, err := os.ReadFile(s.Path(name))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}

	return raw, nil
}

/*
Open returns a file to read from any place in it.
*/
func (s *Scratch) Open(name string) (io.ReadSeekCloser, error) {
	f, err := os.Open(s.Path(name))
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", name, err)
	}

	return f, nil
}

/*
Delete takes one file out of the directory.
*/
func (s *Scratch) Delete(name string) error {
	if err := os.RemoveAll(s.Path(name)); err != nil {
		return fmt.Errorf("delete %s: %w", name, err)
	}

	return nil
}

/*
Remove deletes the directory and everything in it.
*/
func (s *Scratch) Remove() error {
	if err := os.RemoveAll(s.dir); err != nil {
		return fmt.Errorf("remove a scratch directory: %w", err)
	}

	return nil
}
