// Package upload takes in a source file the person gives the app: it puts a copy of it in a folder of its own, beside
// an empty WORK folder, and records the document.
package upload

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/marromugi/docslice/app/internal/store"
)

// MaxSize is the largest source file taken, in bytes.
const MaxSize = 100 << 20

var (
	// ErrUnsupported is returned for a file that is not an .xlsx or .pptx document.
	ErrUnsupported = errors.New("only .xlsx and .pptx files can be added")
	// ErrTooLarge is returned for a file past MaxSize.
	ErrTooLarge = fmt.Errorf("the file is larger than %d MiB", MaxSize>>20)
)

// partOf names, for each extension taken, the part every such file holds.
var partOf = map[string]string{
	".xlsx": "xl/workbook.xml",
	".pptx": "ppt/presentation.xml",
}

// Recorder is where documents are recorded.
type Recorder interface {
	Add(ctx context.Context, d store.NewDocument) (store.Document, bool, error)
}

// Uploads puts each source file in a folder of its own under one folder.
type Uploads struct {
	dir  string
	docs Recorder
	now  func() time.Time
}

// New returns Uploads that keep their folders under dir, an absolute path, and record documents in docs.
func New(dir string, docs Recorder) *Uploads {
	if !filepath.IsAbs(dir) {
		panic(fmt.Sprintf("upload: New needs an absolute folder, so the paths it records hold anywhere; got %q", dir))
	}
	return &Uploads{dir: dir, docs: docs, now: time.Now}
}

// Add copies content, a file named name, into a new folder under the Uploads' folder, makes an empty WORK folder
// beside it, and records the document, returning it with true. A file whose content is already recorded is not
// kept again: Add returns the document recorded and false. A file that isn't an .xlsx or .pptx gives ErrUnsupported,
// and one past MaxSize ErrTooLarge; neither leaves anything behind.
func (u *Uploads) Add(ctx context.Context, name string, content io.Reader) (store.Document, bool, error) {
	name = baseName(name)
	part, ok := partOf[strings.ToLower(filepath.Ext(name))]
	if !ok || strings.ContainsFunc(name, unicode.IsControl) {
		return store.Document{}, false, ErrUnsupported
	}
	if err := os.MkdirAll(u.dir, 0o700); err != nil {
		return store.Document{}, false, fmt.Errorf("make the folder for documents: %w", err)
	}
	folder, err := os.MkdirTemp(u.dir, "doc-")
	if err != nil {
		return store.Document{}, false, fmt.Errorf("make a folder for %s: %w", name, err)
	}
	keep := false
	defer func() {
		if keep {
			return
		}
		if err := os.RemoveAll(folder); err != nil {
			log.Printf("remove %s, left by an upload not kept: %v", folder, err)
		}
	}()

	file := filepath.Join(folder, name)
	sum, err := copyFile(file, content)
	if err != nil {
		return store.Document{}, false, err
	}
	if err := holds(file, part); err != nil {
		return store.Document{}, false, err
	}
	work := filepath.Join(folder, "work")
	if err := os.Mkdir(work, 0o700); err != nil {
		return store.Document{}, false, fmt.Errorf("make the WORK folder for %s: %w", name, err)
	}
	doc, created, err := u.docs.Add(ctx, store.NewDocument{Name: name, File: file, Work: work, SHA256: sum, CreatedAt: u.now()})
	if err != nil {
		return store.Document{}, false, err
	}
	keep = created
	return doc, created, nil
}

// baseName returns what follows the last path separator in name, as a client may send a path. Only this system's
// separators count: '\' is an ordinary character in a macOS file name.
func baseName(name string) string {
	return name[strings.LastIndexAny(name, "/"+string(os.PathSeparator))+1:]
}

// copyFile writes content to a new file at path and returns the hex of its SHA-256.
func copyFile(path string, content io.Reader) (string, error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", fmt.Errorf("save the file: %w", err)
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(content, MaxSize+1))
	if cerr := f.Close(); err == nil && cerr != nil {
		err = cerr
	}
	if err != nil {
		return "", fmt.Errorf("save the file: %w", err)
	}
	if n > MaxSize {
		return "", ErrTooLarge
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// holds reports ErrUnsupported unless the file at path is a zip archive holding part.
func holds(path, part string) error {
	z, err := zip.OpenReader(path)
	if errors.Is(err, zip.ErrFormat) {
		return ErrUnsupported
	}
	if err != nil {
		return fmt.Errorf("read the saved file: %w", err)
	}
	defer z.Close()
	for _, f := range z.File {
		if f.Name == part {
			return nil
		}
	}
	return ErrUnsupported
}
