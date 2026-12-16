package work

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"strings"
)

// ErrPageChanged is returned for an edit of a page.md that is no longer the one the edit began from.
var ErrPageChanged = errors.New("page.md is not the one that was edited")

// PageMark tells one page.md from another, as the CLI marks the one build wrote (next/internal/work).
func PageMark(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// pageMark returns the mark of the page.md build last wrote for page n, "" when it kept none.
func (f *Folder) pageMark(n int) (string, error) {
	data, err := fs.ReadFile(f.root.FS(), pageDir(n)+"/"+PageMarkFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("read page %d's %s in %s: %w", n, PageMarkFile, f.root.Name(), err)
	}
	return strings.TrimSpace(string(data)), nil
}

// EditPage puts text in place of page n's page.md, when that is still the one whose PageMark is was; otherwise it
// returns ErrPageChanged. The mark of the page.md build wrote stays, so build knows the page was changed by hand; a
// page built before build kept marks is given the mark of the page.md it has.
func (f *Folder) EditPage(n int, was, text string) error {
	if err := f.hasPage(n); err != nil {
		return err
	}
	name := pageDir(n) + "/" + PageFile
	now, err := fs.ReadFile(f.root.FS(), name)
	if errors.Is(err, fs.ErrNotExist) {
		return ErrPageChanged
	}
	if err != nil {
		return fmt.Errorf("read page %d's %s in %s: %w", n, PageFile, f.root.Name(), err)
	}
	if PageMark(string(now)) != was {
		return ErrPageChanged
	}
	mark, err := f.pageMark(n)
	if err != nil {
		return err
	}
	if mark == "" {
		if err := f.replace(pageDir(n)+"/"+PageMarkFile, []byte(was+"\n"), 0o644); err != nil {
			return err
		}
	}
	return f.replace(name, []byte(text), 0o644)
}
