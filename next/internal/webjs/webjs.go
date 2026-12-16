// Package webjs holds the scripts a browser draws a document with, of the versions the app's screen uses:
// Mermaid 12.4.1 and marked 16.4.2. update.sh takes them anew from app/screen/node_modules.
package webjs

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
)

//go:embed mermaid.min.js.gz
var mermaid []byte

//go:embed marked.umd.js.gz
var marked []byte

// Names of the files Write puts in a folder.
const (
	Mermaid = "mermaid.js"
	Marked  = "marked.js"
)

// Read returns a script by its name, and whether there is one of that name.
func Read(name string) ([]byte, bool, error) {
	packed, ok := map[string][]byte{Mermaid: mermaid, Marked: marked}[name]
	if !ok {
		return nil, false, nil
	}
	r, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return nil, true, err
	}
	data, err := io.ReadAll(r)
	return data, true, err
}

// Folder puts the scripts in a folder of their own under root, where a page opened from a file can load them, and
// returns it. The folder is named by what the scripts are, so those of another version are never taken for them.
func Folder(root string) (string, error) {
	dir := filepath.Join(root, fmt.Sprintf("webjs-%x", sha256.Sum256(slices.Concat(mermaid, marked)))[:18])
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	for _, name := range []string{Mermaid, Marked} {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); err == nil {
			continue
		}
		data, _, err := Read(name)
		if err != nil {
			return "", err
		}
		if err := whole(path, data); err != nil {
			return "", err
		}
	}
	return dir, nil
}

// whole writes a file so that another run never sees half of it.
func whole(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), "half-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
