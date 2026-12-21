package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/marromugi/docslice/internal/review"
)

// packedWork is a joined work folder: p1 written with a picture and an HTML page that names one more, p2 left out, p3
// hidden and not written.
func packedWork(t *testing.T) review.Work {
	t.Helper()
	dir := t.TempDir()
	work := review.Work(filepath.Join(dir, "work"))
	if err := os.MkdirAll(string(work), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := work.Keep([]review.Page{{N: 1, Name: "表紙"}, {N: 2, Name: "メモ"}, {N: 3, Name: "裏", Hidden: true}}); err != nil {
		t.Fatal(err)
	}
	book := filepath.Join(dir, "book.xlsx")
	write(t, book, "the book")
	if err := work.KeepSource(book); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(string(work), "p1", "page.png"), "look of p1")
	write(t, filepath.Join(string(work), "p1", "images", "a.png"), "a")
	write(t, filepath.Join(string(work), "p1", "images", "b.png"), "b")
	write(t, filepath.Join(string(work), "p1", "form.html"), `<img src="images/b.png">`)
	write(t, work.Document(1), "# 表紙 <!-- from: p1 A1 -->\n\n![a](images/a.png) [様式](form.html)\n")
	if err := work.Leave(2); err != nil {
		t.Fatal(err)
	}
	if _, err := joinPages(work); err != nil {
		t.Fatal(err)
	}
	return work
}

func readZip(t *testing.T, path string) map[string]string {
	t.Helper()
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	got := map[string]string{}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		got[f.Name] = string(data)
	}
	return got
}

// The package holds the document, the files it names and the record of every page; what the agents use stays behind.
func TestAPackageHoldsTheDocumentItsFilesAndTheRecord(t *testing.T) {
	work := packedWork(t)
	write(t, filepath.Join(string(work), "p1", "doubts.json"), "{}")
	out := filepath.Join(t.TempDir(), "book.zip")
	at := time.Date(2026, 12, 21, 9, 0, 0, 0, time.FixedZone("JST", 9*3600))
	if err := pack(work, out, false, false, at); err != nil {
		t.Fatal(err)
	}
	got := readZip(t, out)
	var names []string
	for name := range got {
		names = append(names, name)
	}
	sort.Strings(names)
	if want := "book/about.md book/docslice.json book/document.md book/form.html book/images/a.png book/images/b.png"; strings.Join(names, " ") != want {
		t.Fatalf("holds %v, not %s", names, want)
	}
	var record packed
	if err := json.Unmarshal([]byte(got["book/docslice.json"]), &record); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("the book"))
	want := packed{
		Source: packedSource{Name: "book.xlsx", Size: 8, SHA256: hex.EncodeToString(sum[:])},
		Packed: "2026-12-21T00:00:00Z",
		Pages: []packedPage{{N: 1, Name: "表紙", Document: true}, {N: 2, Name: "メモ", Without: "書くことが無いとして外した"},
			{N: 3, Name: "裏", Hidden: true, Without: "非表示"}},
	}
	if !jsonEqual(record, want) {
		t.Errorf("record %+v", record)
	}
	for _, line := range []string{"| p1 | 表紙 | あり |", "| p2 | メモ | なし（書くことが無いとして外した） |", "| p3 | 裏 | なし（非表示） |", "2026-12-21T00:00:00Z"} {
		if !strings.Contains(got["book/about.md"], line) {
			t.Errorf("no %q in about.md:\n%s", line, got["book/about.md"])
		}
	}
	if !strings.Contains(got["book/document.md"], "<!-- p3 「裏」: 文書なし（非表示） -->") {
		t.Errorf("document.md: %s", got["book/document.md"])
	}
	if said, err := unwrittenPages(work); err != nil || strings.Join(said, "\n") != "p2 「メモ」: 文書なし（書くことが無いとして外した）\np3 「裏」: 文書なし（非表示）" {
		t.Errorf("unwritten pages said %q %v", said, err)
	}
}

func jsonEqual(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

// With --pictures and --source the package holds how each page looks and the file itself; without .zip it is a folder.
func TestAPackageMayHoldThePagesLooksAndTheFile(t *testing.T) {
	work := packedWork(t)
	out := filepath.Join(t.TempDir(), "book")
	if err := pack(work, out, true, true, time.Now()); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"pages/p1.png": "look of p1", "source/book.xlsx": "the book"} {
		data, err := os.ReadFile(filepath.Join(out, name))
		if err != nil || string(data) != want {
			t.Errorf("%s: %q %v", name, data, err)
		}
	}
	if err := pack(work, out, false, false, time.Now()); err == nil {
		t.Error("a folder already full is written into")
	}
}

// Nothing is packed while a comment has no answer, or while a page changed after the whole was joined.
func TestNothingIsPackedThatIsNotSettled(t *testing.T) {
	work := packedWork(t)
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(work.Document(1), later, later); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "book.zip")
	if err := pack(work, out, false, false, time.Now()); err == nil || !strings.Contains(err.Error(), "つなぎ直して") {
		t.Errorf("packed a document changed after joining: %v", err)
	}
	if _, err := review.Take(work.Document(1), "", []review.Comment{{Said: "短くして"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := work.Send(); err != nil {
		t.Fatal(err)
	}
	if err := pack(work, out, false, false, time.Now()); err == nil || !strings.Contains(err.Error(), "短くして") {
		t.Errorf("packed with a comment unanswered: %v", err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("the package was written: %v", err)
	}
}
