package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marromugi/docslice/app/internal/store"
)

func documents(t *testing.T, dbPath string) []store.Document {
	t.Helper()
	st, err := store.Open(context.Background(), dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	docs, err := st.Documents(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return docs
}

func bookIn(t *testing.T, dir string) string {
	t.Helper()
	file := filepath.Join(dir, "book.xlsx")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

func mustAdd(t *testing.T, dbPath, file, work, want string) {
	t.Helper()
	var out bytes.Buffer
	if err := add(context.Background(), dbPath, file, work, &out); err != nil {
		t.Fatalf("add %s %s: %v", file, work, err)
	}
	if out.String() != want {
		t.Errorf("add %s %s printed %q, want %q", file, work, out.String(), want)
	}
}

func TestAddRecordsAbsolutePathsAndMakesWork(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	bookIn(t, dir)
	work := filepath.Join(".docslice", "book")
	mustAdd(t, "app.db", "book.xlsx", work, "added book.xlsx\n")
	docs := documents(t, "app.db")
	if len(docs) != 1 || docs[0].File != filepath.Join(dir, "book.xlsx") || docs[0].Work != filepath.Join(dir, work) {
		t.Errorf("recorded %+v, want the absolute paths of book.xlsx and its WORK", docs)
	}
	if info, err := os.Stat(work); err != nil || !info.IsDir() {
		t.Errorf("WORK after add: %v, %v; want a folder", info, err)
	}
}

// The same WORK is one document however it is reached; the same file sliced in another WORK is another.
func TestAddKeepsOneDocumentPerWork(t *testing.T) {
	dir := t.TempDir()
	dbPath, file, work := filepath.Join(dir, "app.db"), bookIn(t, dir), filepath.Join(dir, "work")
	mustAdd(t, dbPath, file, work, "added book.xlsx\n")
	mustAdd(t, dbPath, file, work, "already added book.xlsx\n")
	link := filepath.Join(dir, "link")
	if err := os.Symlink(work, link); err != nil {
		t.Fatal(err)
	}
	mustAdd(t, dbPath, file, link, "already added book.xlsx\n")
	mustAdd(t, dbPath, file, filepath.Join(dir, "again"), "added book.xlsx\n")
	if docs := documents(t, dbPath); len(docs) != 2 {
		t.Errorf("recorded %+v, want 2 documents", docs)
	}
}

func TestAddRefusesWhatIsNoFile(t *testing.T) {
	dir := t.TempDir()
	dbPath, work := filepath.Join(dir, "app.db"), filepath.Join(dir, "work")
	for _, file := range []string{filepath.Join(dir, "missing.xlsx"), dir} {
		if err := add(context.Background(), dbPath, file, work, io.Discard); err == nil {
			t.Errorf("add %s: no error", file)
		}
	}
	if _, err := os.Stat(work); !os.IsNotExist(err) {
		t.Errorf("WORK after a refused add: %v, want none", err)
	}
}

func TestAddShowsInARunningApp(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "app.db")
	u := start(t, dbPath)
	mustAdd(t, dbPath, bookIn(t, dir), filepath.Join(dir, "work"), "added book.xlsx\n")
	res, err := http.Get(u.String() + "api/documents")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if b, _ := io.ReadAll(res.Body); !strings.Contains(string(b), `"book.xlsx"`) {
		t.Errorf("the running app lists %s, want book.xlsx in it", b)
	}
}

// A WORK uploaded on the screen is already added, and add says it was uploaded there.
func TestAddSaysADocumentWasUploadedOnTheScreen(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "app.db")
	file, work := uploadBook(t, start(t, dbPath))
	mustAdd(t, dbPath, file, work, "already added "+filepath.Base(file)+", uploaded on the screen\n")
}
