// Package upload takes in a source file the person gives the app: it puts a copy of it in a folder of its own, named
// for the day it was added and the file, beside an empty WORK folder, and records the document; and it deletes a
// document with that folder.
package upload

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/marromugi/docslice/app/internal/store"
)

// MaxSize is the largest source file taken, in bytes.
const MaxSize = 100 << 20

var (
	// ErrUnsupported is returned for a file that is not an .xlsx or .pptx document.
	ErrUnsupported = errors.New("only .xlsx and .pptx files can be added")
	// ErrTooLarge is returned for a file past MaxSize.
	ErrTooLarge = fmt.Errorf("the file is larger than %d MiB", MaxSize>>20)
	// ErrElsewhere is returned for a document whose files are recorded outside the Uploads' folder.
	ErrElsewhere = errors.New("the document's files are not in the app's folder for documents")
)

// An InUseError is returned for a document whose folder another document's file or WORK is in.
type InUseError struct{ By string } // the other document's name

func (e *InUseError) Error() string {
	return fmt.Sprintf("the document's folder also holds the file or WORK of %s", e.By)
}

// partOf names, for each extension taken, the part every such file holds.
var partOf = map[string]string{
	".xlsx": "xl/workbook.xml",
	".pptx": "ppt/presentation.xml",
}

// Recorder is where documents are recorded.
type Recorder interface {
	Add(ctx context.Context, d store.NewDocument) (store.Document, bool, error)
	Documents(ctx context.Context) ([]store.Document, error)
	Document(ctx context.Context, id int64) (store.Document, error)
	Delete(ctx context.Context, id int64) error
}

// Uploads puts each source file in a folder of its own under one folder.
type Uploads struct {
	dir  string
	docs Recorder
	now  func() time.Time
	// deleting is held from looking a document up to its record gone: a second delete of it would otherwise remove the
	// folder by a path a new upload may have taken since.
	deleting sync.Mutex
}

// New returns Uploads that keep their folders under dir, an absolute path, and record documents in docs.
func New(dir string, docs Recorder) *Uploads {
	if !filepath.IsAbs(dir) {
		panic(fmt.Sprintf("upload: New needs an absolute folder, so the paths it records hold anywhere; got %q", dir))
	}
	return &Uploads{dir: dir, docs: docs, now: time.Now}
}

// Add copies content, a file named name, into a new folder under the Uploads' folder, makes an empty WORK folder
// beside it, and records the document, filed in the screen's folder in, returning it with true. A file of a name that
// folder already holds is not kept: Add returns the document there and false. A name is kept in NFC, so the two ways a
// system may write ガ are one name. A file that isn't an .xlsx or .pptx gives ErrUnsupported,
// and one past MaxSize ErrTooLarge; neither leaves anything behind.
func (u *Uploads) Add(ctx context.Context, in, name string, content io.Reader) (store.Document, bool, error) {
	name = norm.NFC.String(baseName(name))
	part, ok := partOf[strings.ToLower(filepath.Ext(name))]
	if !ok || strings.ContainsFunc(name, unicode.IsControl) {
		return store.Document{}, false, ErrUnsupported
	}
	if err := os.MkdirAll(u.dir, 0o700); err != nil {
		return store.Document{}, false, fmt.Errorf("make the folder for documents: %w", err)
	}
	now := u.now()
	taken, err := u.recordedFolders(ctx)
	if err != nil {
		return store.Document{}, false, err
	}
	folder, err := newFolder(u.dir, folderName(name, now), taken)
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
	doc, created, err := u.docs.Add(ctx, store.NewDocument{Name: name, File: file, Work: work, Folder: in, SHA256: sum, CreatedAt: now})
	if err != nil {
		return store.Document{}, false, err
	}
	keep = created
	return doc, created, nil
}

// Delete takes document id out of the records. The folder the app keeps its copy of the file and its WORK in goes with
// it; a file and WORK of the person's own stay where they are. It gives store.ErrNoDocument when there is none, and
// deleting nothing, ErrElsewhere when the copy isn't under the Uploads' folder, and an *InUseError when another document
// was registered with the copy or a WORK beside it. When it fails partway the document
// stays recorded, to be deleted again.
func (u *Uploads) Delete(ctx context.Context, id int64) error {
	u.deleting.Lock()
	defer u.deleting.Unlock()
	doc, err := u.docs.Document(ctx, id)
	if err != nil {
		return err
	}
	if doc.Kept {
		folder := filepath.Dir(doc.Work)
		if err := u.unused(ctx, folder, id); err != nil {
			return err
		}
		if err := u.removeFolder(folder); err != nil {
			return err
		}
	}
	// Files gone and the record left would show a document that can't be read, so a request that breaks off now
	// doesn't stop this.
	return u.docs.Delete(context.WithoutCancel(ctx), id)
}

// unused returns an *InUseError when a document other than id has its file or WORK in folder.
func (u *Uploads) unused(ctx context.Context, folder string, id int64) error {
	info, err := os.Stat(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find %s: %w", folder, err)
	}
	docs, err := u.docs.Documents(ctx)
	if err != nil {
		return err
	}
	for _, d := range docs {
		if d.ID != id && (within(d.File, info) || within(d.Work, info)) {
			return &InUseError{By: d.Name}
		}
	}
	return nil
}

// within reports whether path lies in folder, whichever way its own path reaches there.
func within(path string, folder fs.FileInfo) bool {
	for path != "" {
		if info, err := os.Stat(path); err == nil && os.SameFile(info, folder) {
			return true
		}
		up := filepath.Dir(path)
		if up == path {
			return false
		}
		path = up
	}
	return false
}

// removeFolder removes folder and all it holds, provided it sits right under the Uploads' folder. One whose parent is
// gone is gone too.
func (u *Uploads) removeFolder(folder string) error {
	parent, err := os.Stat(filepath.Dir(folder))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find the folder of %s: %w", folder, err)
	}
	dir, err := os.Stat(u.dir)
	if errors.Is(err, fs.ErrNotExist) || err == nil && !os.SameFile(parent, dir) {
		return fmt.Errorf("%w: %s", ErrElsewhere, folder)
	}
	if err != nil {
		return fmt.Errorf("find the folder for documents: %w", err)
	}
	if err := os.RemoveAll(folder); err != nil {
		return fmt.Errorf("remove %s: %w", folder, err)
	}
	return nil
}

// maxStemRunes is the most of the file's name, less its extension, a folder's name takes.
const maxStemRunes = 60

// folderName returns the name of the folder a file named name, added at, is kept in: the date it was added and the
// name less its extension, such as 2026-12-15_見積書. Characters that some systems refuse in a file name become '_'.
func folderName(name string, at time.Time) string {
	stem := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, r) || unicode.IsControl(r) {
			return '_'
		}
		return r
	}, strings.TrimSuffix(name, filepath.Ext(name)))
	if runes := []rune(stem); len(runes) > maxStemRunes {
		stem = string(runes[:maxStemRunes])
	}
	stem = strings.Trim(stem, " .")
	if stem == "" {
		stem = "document"
	}
	return at.Format("2006-01-02") + "_" + stem
}

// maxSameName is how many folders of one name newFolder tries: name, then name-2 up to name-maxSameName.
const maxSameName = 1000

// recordedFolders returns the sameFolder of every folder a kept document is recorded in, there on disk or not.
func (u *Uploads) recordedFolders(ctx context.Context) (map[string]bool, error) {
	docs, err := u.docs.Documents(ctx)
	if err != nil {
		return nil, err
	}
	folders := map[string]bool{}
	for _, d := range docs {
		if d.Kept {
			folders[sameFolder(filepath.Base(filepath.Dir(d.Work)))] = true
		}
	}
	return folders, nil
}

// sameFolder returns one string for all the names a disk may take as one, whatever their case and Unicode form.
func sameFolder(name string) string {
	return strings.ToLower(norm.NFC.String(name))
}

// newFolder makes a new folder named name in dir, or name-2, name-3 and on when that is there or its sameFolder is in
// taken, and returns its path.
func newFolder(dir, name string, taken map[string]bool) (string, error) {
	for n := 1; n <= maxSameName; n++ {
		try := name
		if n > 1 {
			try = fmt.Sprintf("%s-%d", name, n)
		}
		if taken[sameFolder(try)] {
			continue
		}
		path := filepath.Join(dir, try)
		err := os.Mkdir(path, 0o700)
		if err == nil {
			return path, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return "", err
		}
	}
	return "", fmt.Errorf("%d folders named %s are there already", maxSameName, name)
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
