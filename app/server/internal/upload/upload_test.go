package upload

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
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
	for name, part := range map[string]string{"book.xlsx": "xl/workbook.xml", "deck.pptx": "ppt/presentation.xml", "letter.docx": "word/document.xml", "表 1.XLSX": "xl/workbook.xml"} {
		t.Run(name, func(t *testing.T) {
			u, dir, st := uploads(t)
			content := zipped(t, "[Content_Types].xml", part)
			doc, created, err := u.Add(context.Background(), "", name, bytes.NewReader(content))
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
	if _, _, err := u.Add(context.Background(), "", "book.xlsx", bytes.NewReader(content)); err != nil {
		t.Fatalf("Add: %v", err)
	}
	sum := sha256.Sum256(content)
	if got.SHA256 != hex.EncodeToString(sum[:]) {
		t.Errorf("recorded SHA256 %q, want %x", got.SHA256, sum)
	}
}

// recorder records nothing but what Add is given.
type recorder func(store.NewDocument)

func (recorder) Documents(context.Context) ([]store.Document, error) { return nil, nil }

func (recorder) Document(context.Context, int64) (store.Document, error) {
	return store.Document{}, store.ErrNoDocument
}

func (recorder) Delete(context.Context, int64) error { return store.ErrNoDocument }

func (r recorder) Add(_ context.Context, d store.NewDocument) (store.Document, bool, error) {
	r(d)
	return store.Document{Name: d.Name, File: d.File, Work: d.Work}, true, nil
}

func TestAddTakesTheNameAfterAnyFolder(t *testing.T) {
	for _, sent := range []string{"a/b/book.xlsx", "../../book.xlsx", "/etc/book.xlsx"} {
		u, dir, _ := uploads(t)
		doc, _, err := u.Add(context.Background(), "", sent, bytes.NewReader(zipped(t, "xl/workbook.xml")))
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
	doc, _, err := u.Add(context.Background(), "", `back\slash.xlsx`, bytes.NewReader(zipped(t, "xl/workbook.xml")))
	if err != nil || doc.Name != `back\slash.xlsx` || filepath.Base(doc.File) != `back\slash.xlsx` {
		t.Errorf("Add(back\\slash.xlsx) = %q at %s, %v; want the name kept whole", doc.Name, doc.File, err)
	}
}

func TestAddKeepsTheCopyPrivateInAFolderNamedForIt(t *testing.T) {
	u, dir, _ := uploads(t)
	doc, _, err := u.Add(context.Background(), "", "book.xlsx", bytes.NewReader(zipped(t, "xl/workbook.xml")))
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if want := filepath.Join(dir, at.Format("2006-01-02")+"_book"); filepath.Dir(doc.File) != want {
		t.Errorf("folder %s, want %s", filepath.Dir(doc.File), want)
	}
	if fi, err := os.Stat(filepath.Dir(doc.File)); err != nil || fi.Mode().Perm() != 0o700 {
		t.Errorf("the folder: mode %v, %v; want 0700", fi.Mode().Perm(), err)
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
	doc, _, err := u.Add(context.Background(), "", "book.xlsx", bytes.NewReader(zipped(t, "xl/workbook.xml")))
	after := time.Now()
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if doc.CreatedAt.Before(before.Truncate(time.Microsecond)) || doc.CreatedAt.After(after) {
		t.Errorf("CreatedAt = %v, want between %v and %v", doc.CreatedAt, before, after)
	}
}

func TestAddKeepsNothingOfAFileWhoseNameTheFolderHolds(t *testing.T) {
	u, dir, st := uploads(t)
	first, _, err := u.Add(context.Background(), "見積", "book.xlsx", bytes.NewReader(zipped(t, "xl/workbook.xml")))
	if err != nil || first.Folder != "見積" {
		t.Fatalf("Add = %#v, %v; want it in 見積", first, err)
	}
	again, created, err := u.Add(context.Background(), "見積", "book.xlsx", bytes.NewReader(zipped(t, "xl/workbook.xml", "other")))
	if err != nil || created || again != first {
		t.Errorf("Add the same name again = %#v, %v, %v; want %#v, false", again, created, err, first)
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
		"a Word file of old":         {"letter.doc", func(t *testing.T) []byte { return zipped(t, "word/document.xml") }},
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
			_, _, err := u.Add(context.Background(), "", c.name, bytes.NewReader(c.content(t)))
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
	if _, created, err := u.Add(context.Background(), "", "book.xlsx", io.MultiReader(strings.NewReader(pad), bytes.NewReader(content))); err != nil || !created {
		t.Fatalf("Add of exactly MaxSize bytes: %v, %v; want it taken", created, err)
	}

	u, dir, st := uploads(t)
	_, _, err := u.Add(context.Background(), "", "book.xlsx", io.MultiReader(strings.NewReader(pad+"\x00"), bytes.NewReader(content)))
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
	_, _, err := u.Add(context.Background(), "", "book.xlsx", failingReader{})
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
	if _, _, err := u.Add(context.Background(), "", "book.xlsx", bytes.NewReader(zipped(t, "xl/workbook.xml"))); err == nil {
		t.Error("Add with a failing recorder: no error")
	}
	if got := entries(t, dir); len(got) != 0 {
		t.Errorf("left %v behind", got)
	}
}

type failing struct{ doc store.Document }

func (f failing) Documents(context.Context) ([]store.Document, error) { return nil, nil }

func (f failing) Document(context.Context, int64) (store.Document, error) { return f.doc, nil }

func (failing) Delete(context.Context, int64) error { return errors.New("database is locked") }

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

func TestAddNumbersAFolderWhoseNameIsTaken(t *testing.T) {
	u, dir, _ := uploads(t)
	day := at.Format("2006-01-02")
	var got []string
	for _, in := range []string{"a", "b", "c"} {
		doc, _, err := u.Add(context.Background(), in, "book.xlsx", bytes.NewReader(zipped(t, "xl/workbook.xml")))
		if err != nil {
			t.Fatalf("Add: %v", err)
		}
		got = append(got, filepath.Base(filepath.Dir(doc.File)))
	}
	want := []string{day + "_book", day + "_book-2", day + "_book-3"}
	if !slices.Equal(got, want) {
		t.Errorf("folders = %v, want %v", got, want)
	}
	if es := entries(t, dir); len(es) != 3 {
		t.Errorf("entries of %s = %v, want 3", dir, es)
	}
}

func TestAddGivesUpAfterMaxSameNameFolders(t *testing.T) {
	u, dir, _ := uploads(t)
	name := folderName("book.xlsx", at)
	for n := 1; n <= maxSameName; n++ {
		f := name
		if n > 1 {
			f = fmt.Sprintf("%s-%d", name, n)
		}
		if err := os.MkdirAll(filepath.Join(dir, f), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := u.Add(context.Background(), "", "book.xlsx", bytes.NewReader(zipped(t, "xl/workbook.xml"))); err == nil {
		t.Error("Add with every numbered folder taken succeeded")
	}
	if es := entries(t, dir); len(es) != maxSameName {
		t.Errorf("Add left %d entries, want the %d made before", len(es), maxSameName)
	}
}

func TestFolderName(t *testing.T) {
	jst := time.Date(2026, 12, 15, 23, 30, 0, 0, time.FixedZone("JST", 9*60*60))
	long := strings.Repeat("あ", maxStemRunes)
	for _, c := range []struct{ name, want string }{
		{"見積書.xlsx", "2026-12-15_見積書"},
		{"report.v2.pptx", "2026-12-15_report.v2"},
		{`a/b\c:d*e?f"g<h>i|j.xlsx`, "2026-12-15_a_b_c_d_e_f_g_h_i_j"},
		{"  .hidden .xlsx", "2026-12-15_hidden"},
		{".xlsx", "2026-12-15_document"},
		{"...xlsx", "2026-12-15_document"},
		{long + "い.xlsx", "2026-12-15_" + long},
		{long[:len(long)-3] + " い.xlsx", "2026-12-15_" + long[:len(long)-3]},
	} {
		if got := folderName(c.name, jst); got != c.want {
			t.Errorf("folderName(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestAddTakesTheTwoWaysToWriteANameAsOne(t *testing.T) {
	u, _, _ := uploads(t)
	composed, apart := "\u30ac.xlsx", "\u30ab\u3099.xlsx"
	first, _, err := u.Add(context.Background(), "", apart, bytes.NewReader(zipped(t, "xl/workbook.xml")))
	if err != nil || first.Name != composed || filepath.Base(first.File) != composed {
		t.Fatalf("Add(%+q) = %+q at %+q, %v; want it named %+q", apart, first.Name, first.File, err, composed)
	}
	if again, created, err := u.Add(context.Background(), "", composed, bytes.NewReader(zipped(t, "xl/workbook.xml"))); err != nil || created || again != first {
		t.Errorf("Add(%+q) = %#v, %v, %v; want the first, false", composed, again, created, err)
	}
}
