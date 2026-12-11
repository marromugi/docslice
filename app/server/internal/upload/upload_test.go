package upload

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/marromugi/docslice/app/internal/store"
)

// zipped returns a zip archive holding one empty file per name.
func zipped(t *testing.T, names ...string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, n := range names {
		if _, err := z.Create(n); err != nil {
			t.Fatalf("zip %s: %v", n, err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatalf("zip: %v", err)
	}
	return b.Bytes()
}

var (
	at = time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC)
)

func uploads(t *testing.T) (*Uploads, string, *store.Store) {
	t.Helper()
	base := t.TempDir()
	st, err := store.Open(context.Background(), filepath.Join(base, "app.db"))
	if err != nil {
		t.Fatalf("open the store: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	dir := filepath.Join(base, "documents")
	u := New(dir, st)
	u.now = func() time.Time { return at }
	return u, dir, st
}

func entries(t *testing.T, dir string) []string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("read %s: %v", dir, err)
	}
	names := []string{}
	for _, e := range es {
		names = append(names, e.Name())
	}
	return names
}

func TestAddKeepsTheFileBesideAnEmptyWorkFolder(t *testing.T) {
	for name, part := range map[string]string{"book.xlsx": "xl/workbook.xml", "deck.pptx": "ppt/presentation.xml", "表 1.XLSX": "xl/workbook.xml"} {
		t.Run(name, func(t *testing.T) {
			u, dir, st := uploads(t)
			content := zipped(t, "[Content_Types].xml", part)
			doc, created, err := u.Add(context.Background(), name, bytes.NewReader(content))
			if err != nil || !created {
				t.Fatalf("Add(%s) = %v, %v; want a new document", name, created, err)
			}
			folder := filepath.Dir(doc.File)
			if filepath.Dir(folder) != dir || doc.Name != name || doc.File != filepath.Join(folder, name) || doc.Work != filepath.Join(folder, "work") || !doc.CreatedAt.Equal(at) {
				t.Errorf("Add(%s) = %#v; want %s and work in one folder under %s", name, doc, name, dir)
			}
			if got, err := os.ReadFile(doc.File); err != nil || !bytes.Equal(got, content) {
				t.Errorf("the copy at %s differs from what was sent (err %v)", doc.File, err)
			}
			if got := entries(t, doc.Work); len(got) != 0 {
				t.Errorf("WORK folder holds %v, want nothing", got)
			}
			for _, p := range []string{dir, folder, doc.Work} {
				if fi, err := os.Stat(p); err != nil || fi.Mode().Perm() != 0o700 {
					t.Errorf("%s: mode %v, %v; want 0700", p, fi.Mode().Perm(), err)
				}
			}
			docs, err := st.Documents(context.Background())
			if err != nil || len(docs) != 1 || docs[0] != doc {
				t.Errorf("recorded %#v, %v; want [%#v]", docs, err, doc)
			}
		})
	}
}

func TestAddRecordsTheFilesSHA256(t *testing.T) {
	var got store.NewDocument
	u := New(t.TempDir(), recorder(func(d store.NewDocument) { got = d }))
	content := zipped(t, "xl/workbook.xml")
	if _, _, err := u.Add(context.Background(), "book.xlsx", bytes.NewReader(content)); err != nil {
		t.Fatalf("Add: %v", err)
	}
	sum := sha256.Sum256(content)
	if got.SHA256 != hex.EncodeToString(sum[:]) {
		t.Errorf("recorded SHA256 %q, want %x", got.SHA256, sum)
	}
}

type recorder func(store.NewDocument)

func (r recorder) Add(_ context.Context, d store.NewDocument) (store.Document, bool, error) {
	r(d)
	return store.Document{Name: d.Name, File: d.File, Work: d.Work}, true, nil
}

func TestAddTakesTheNameAfterAnyFolder(t *testing.T) {
	for _, sent := range []string{"a/b/book.xlsx", "../../book.xlsx", "/etc/book.xlsx"} {
		u, dir, _ := uploads(t)
		doc, _, err := u.Add(context.Background(), sent, bytes.NewReader(zipped(t, "xl/workbook.xml")))
		if err != nil {
			t.Fatalf("Add(%q): %v", sent, err)
		}
		if doc.Name != "book.xlsx" || filepath.Dir(filepath.Dir(doc.File)) != dir {
			t.Errorf("Add(%q) = name %q at %s; want book.xlsx under %s", sent, doc.Name, doc.File, dir)
		}
	}
}

func TestAddKeepsABackslashInTheName(t *testing.T) {
	u, _, _ := uploads(t)
	doc, _, err := u.Add(context.Background(), `back\slash.xlsx`, bytes.NewReader(zipped(t, "xl/workbook.xml")))
	if err != nil || doc.Name != `back\slash.xlsx` || filepath.Base(doc.File) != `back\slash.xlsx` {
		t.Errorf("Add(back\\slash.xlsx) = %q at %s, %v; want the name kept whole", doc.Name, doc.File, err)
	}
}

func TestAddKeepsTheCopyPrivateInADocFolder(t *testing.T) {
	u, dir, _ := uploads(t)
	doc, _, err := u.Add(context.Background(), "book.xlsx", bytes.NewReader(zipped(t, "xl/workbook.xml")))
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	folder := filepath.Base(filepath.Dir(doc.File))
	if !strings.HasPrefix(folder, "doc-") || filepath.Dir(filepath.Dir(doc.File)) != dir {
		t.Errorf("folder %s, want doc-<random> under %s", folder, dir)
	}
	if fi, err := os.Stat(doc.File); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("the copy: mode %v, %v; want 0600", fi.Mode().Perm(), err)
	}
}

func TestAddRecordsTheTimeOfTheUpload(t *testing.T) {
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatalf("open the store: %v", err)
	}
	defer st.Close()
	u := New(filepath.Join(t.TempDir(), "documents"), st)
	before := time.Now()
	doc, _, err := u.Add(context.Background(), "book.xlsx", bytes.NewReader(zipped(t, "xl/workbook.xml")))
	after := time.Now()
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if doc.CreatedAt.Before(before.Truncate(time.Microsecond)) || doc.CreatedAt.After(after) {
		t.Errorf("CreatedAt = %v, want between %v and %v", doc.CreatedAt, before, after)
	}
}

func TestAddReturnsTheDocumentAlreadyRecordedForTheSameContent(t *testing.T) {
	u, dir, st := uploads(t)
	content := zipped(t, "xl/workbook.xml")
	first, _, err := u.Add(context.Background(), "book.xlsx", bytes.NewReader(content))
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	again, created, err := u.Add(context.Background(), "renamed.xlsx", bytes.NewReader(content))
	if err != nil || created || again != first {
		t.Errorf("Add the same content again = %#v, %v, %v; want %#v, false", again, created, err, first)
	}
	if got := entries(t, dir); len(got) != 1 {
		t.Errorf("documents folder holds %v, want only the first upload's folder", got)
	}
	if docs, _ := st.Documents(context.Background()); len(docs) != 1 {
		t.Errorf("recorded %d documents, want 1", len(docs))
	}
}

func TestAddRefusesAnythingElse(t *testing.T) {
	for what, c := range map[string]struct {
		name    string
		content func(t *testing.T) []byte
	}{
		"another extension":          {"notes.txt", func(t *testing.T) []byte { return zipped(t, "xl/workbook.xml") }},
		"an old Excel file":          {"book.xls", func(t *testing.T) []byte { return zipped(t, "xl/workbook.xml") }},
		"a macro workbook":           {"book.xlsm", func(t *testing.T) []byte { return zipped(t, "xl/workbook.xml") }},
		"a Word file":                {"letter.docx", func(t *testing.T) []byte { return zipped(t, "word/document.xml") }},
		"no extension":               {"book", func(t *testing.T) []byte { return zipped(t, "xl/workbook.xml") }},
		"no name":                    {"", func(t *testing.T) []byte { return zipped(t, "xl/workbook.xml") }},
		"a folder for a name":        {"docs/", func(t *testing.T) []byte { return zipped(t, "xl/workbook.xml") }},
		"a control character":        {"bo\nok.xlsx", func(t *testing.T) []byte { return zipped(t, "xl/workbook.xml") }},
		"text named .xlsx":           {"book.xlsx", func(*testing.T) []byte { return []byte("name,age\nA,1\n") }},
		"an empty file":              {"book.xlsx", func(*testing.T) []byte { return nil }},
		"a zip without a workbook":   {"book.xlsx", func(t *testing.T) []byte { return zipped(t, "a.txt") }},
		"a presentation named .xlsx": {"deck.xlsx", func(t *testing.T) []byte { return zipped(t, "ppt/presentation.xml") }},
		"a workbook named .pptx":     {"book.pptx", func(t *testing.T) []byte { return zipped(t, "xl/workbook.xml") }},
	} {
		t.Run(what, func(t *testing.T) {
			u, dir, st := uploads(t)
			_, _, err := u.Add(context.Background(), c.name, bytes.NewReader(c.content(t)))
			if !errors.Is(err, ErrUnsupported) {
				t.Errorf("Add(%q): err %v, want ErrUnsupported", c.name, err)
			}
			if got := entries(t, dir); len(got) != 0 {
				t.Errorf("left %v behind", got)
			}
			if docs, _ := st.Documents(context.Background()); len(docs) != 0 {
				t.Errorf("recorded %d documents, want none", len(docs))
			}
		})
	}
}

func TestAddTakesAFileOfMaxSizeAndRefusesOneByteMore(t *testing.T) {
	// A zip whose end lies MaxSize bytes in: padding first, as zip readers find the directory from the end.
	content := zipped(t, "xl/workbook.xml")
	pad := strings.Repeat("\x00", MaxSize-len(content))
	u, _, _ := uploads(t)
	if _, created, err := u.Add(context.Background(), "book.xlsx", io.MultiReader(strings.NewReader(pad), bytes.NewReader(content))); err != nil || !created {
		t.Fatalf("Add of exactly MaxSize bytes: %v, %v; want it taken", created, err)
	}

	u, dir, st := uploads(t)
	_, _, err := u.Add(context.Background(), "book.xlsx", io.MultiReader(strings.NewReader(pad+"\x00"), bytes.NewReader(content)))
	if !errors.Is(err, ErrTooLarge) {
		t.Errorf("Add of MaxSize+1 bytes: err %v, want ErrTooLarge", err)
	}
	if got := entries(t, dir); len(got) != 0 {
		t.Errorf("left %v behind", got)
	}
	if docs, _ := st.Documents(context.Background()); len(docs) != 0 {
		t.Errorf("recorded %d documents, want none", len(docs))
	}
}

func TestMaxSizeIs100MiB(t *testing.T) {
	if MaxSize != 100*1024*1024 {
		t.Errorf("MaxSize = %d, want 100 MiB", MaxSize)
	}
	if got := ErrTooLarge.Error(); got != "the file is larger than 100 MiB" {
		t.Errorf("ErrTooLarge says %q", got)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("connection reset") }

func TestAddLeavesNothingWhenTheUploadBreaksOff(t *testing.T) {
	u, dir, _ := uploads(t)
	_, _, err := u.Add(context.Background(), "book.xlsx", failingReader{})
	if err == nil || !strings.Contains(err.Error(), "connection reset") {
		t.Errorf("Add from a broken reader: err %v, want the read error", err)
	}
	if got := entries(t, dir); len(got) != 0 {
		t.Errorf("left %v behind", got)
	}
}

func TestAddLeavesNothingWhenRecordingFails(t *testing.T) {
	dir := t.TempDir()
	u := New(dir, failing{})
	if _, _, err := u.Add(context.Background(), "book.xlsx", bytes.NewReader(zipped(t, "xl/workbook.xml"))); err == nil {
		t.Error("Add with a failing recorder: no error")
	}
	if got := entries(t, dir); len(got) != 0 {
		t.Errorf("left %v behind", got)
	}
}

type failing struct{}

func (failing) Add(context.Context, store.NewDocument) (store.Document, bool, error) {
	return store.Document{}, false, errors.New("database is locked")
}

func TestNewRefusesARelativeFolder(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("New with a relative folder did not panic")
		}
	}()
	New("documents", failing{})
}
