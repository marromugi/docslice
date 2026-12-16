package server

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/marromugi/docslice/app/internal/store"
)

func newFolderApp(t *testing.T) (http.Handler, *store.Store) {
	t.Helper()
	base := t.TempDir()
	st, err := store.Open(context.Background(), filepath.Join(base, "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	for _, name := range []string{"a.xlsx", "b.pptx", "c.xlsx"} {
		if _, _, err := st.Add(context.Background(), store.NewDocument{Name: name, File: "/d/" + name, Work: filepath.Join(base, name), SHA256: name, CreatedAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	return New(Config{Host: host, Token: token, Documents: st, Folders: st, Screen: screen}), st
}

func foldersOf(t *testing.T, st *store.Store) map[string]string {
	t.Helper()
	docs, err := st.Documents(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, d := range docs {
		got[d.Name] = d.Folder
	}
	return got
}

func TestSetFolderFilesTheDocumentAndListsIt(t *testing.T) {
	h, _ := newFolderApp(t)
	got := answer(t, h, "POST", "/api/documents/1/folder", `{"folder": "  見積  "}`, http.StatusOK)
	doc, _ := got["document"].(map[string]any)
	if doc["id"] != 1.0 || doc["name"] != "a.xlsx" || doc["folder"] != "見積" {
		t.Errorf("answer = %v; want document 1 in folder 見積, its spaces trimmed", got)
	}
	list := answer(t, h, "GET", "/api/documents", "", http.StatusOK)
	docs, _ := list["documents"].([]any)
	folders := map[any]any{}
	for _, d := range docs {
		m, _ := d.(map[string]any)
		folders[m["name"]] = m["folder"]
	}
	if folders["a.xlsx"] != "見積" || folders["b.pptx"] != "" || folders["c.xlsx"] != "" {
		t.Errorf("listed folders = %v; want a.xlsx in 見積 and the rest in \"\"", folders)
	}
	got = answer(t, h, "POST", "/api/documents/1/folder", `{"folder": ""}`, http.StatusOK)
	if doc, _ := got["document"].(map[string]any); doc["folder"] != "" {
		t.Errorf("answer to taking it out = %v; want folder \"\"", got)
	}
}

func TestSetFolderRefusesWhatItCannotTake(t *testing.T) {
	h, st := newFolderApp(t)
	for _, c := range []struct {
		path, body string
		status     int
		said       string
	}{
		{"/api/documents/9/folder", `{"folder": "x"}`, http.StatusNotFound, "no such document"},
		{"/api/documents/x/folder", `{"folder": "x"}`, http.StatusNotFound, "no such document"},
		{"/api/documents/1/folder", `{}`, http.StatusBadRequest, `{"folder": "name"}`},
		{"/api/documents/1/folder", `not json`, http.StatusBadRequest, "JSON object"},
		{"/api/documents/1/folder", `{"folder": "` + strings.Repeat("あ", 101) + `"}`, http.StatusBadRequest, "at most 100"},
		{"/api/documents/1/folder", `{"folder": "a\tb"}`, http.StatusBadRequest, "control characters"},
		{"/api/documents/1/folder", `{"folder": "` + strings.Repeat("a", 5000) + `"}`, http.StatusBadRequest, "4096 bytes"},
	} {
		refused(t, h, "POST", c.path, c.body, c.status, c.said)
	}
	answer(t, h, "POST", "/api/documents/1/folder", `{"folder": "`+strings.Repeat("あ", 100)+`"}`, http.StatusOK)
	if f := foldersOf(t, st); f["b.pptx"] != "" || f["c.xlsx"] != "" {
		t.Errorf("folders = %v; want only a.xlsx filed", f)
	}
}

func TestRenameFolderMovesItsDocuments(t *testing.T) {
	h, st := newFolderApp(t)
	answer(t, h, "POST", "/api/documents/1/folder", `{"folder": "old"}`, http.StatusOK)
	answer(t, h, "POST", "/api/documents/2/folder", `{"folder": "old"}`, http.StatusOK)
	got := answer(t, h, "POST", "/api/folders/rename", `{"from": " old ", "to": " new "}`, http.StatusOK)
	if got["moved"] != 2.0 {
		t.Errorf("answer = %v; want moved 2", got)
	}
	if f := foldersOf(t, st); f["a.xlsx"] != "new" || f["b.pptx"] != "new" || f["c.xlsx"] != "" {
		t.Errorf("folders after the rename = %v", f)
	}
	for _, c := range []struct {
		body, said string
	}{
		{`{"from": "new"}`, `{"from": "old", "to": "new"}`},
		{`{"to": "new"}`, `{"from": "old", "to": "new"}`},
		{`{"from": "", "to": "x"}`, "one by one"},
		{`{"from": "  ", "to": "x"}`, "one by one"},
		{`{"from": "new", "to": "a\nb"}`, "control characters"},
		{`{"from": "a` + "\x7f" + `", "to": "x"}`, "control characters"},
	} {
		refused(t, h, "POST", "/api/folders/rename", c.body, http.StatusBadRequest, c.said)
	}
	if f := foldersOf(t, st); f["a.xlsx"] != "new" || f["c.xlsx"] != "" {
		t.Errorf("folders after refused renames = %v", f)
	}
}

// failingFolders answers every call with err.
type failingFolders struct{ err error }

func (f failingFolders) SetFolder(context.Context, int64, string) (store.Document, error) {
	return store.Document{}, f.err
}

func (f failingFolders) RenameFolder(context.Context, string, string) (int64, error) { return 0, f.err }

func TestFolderRoutesReportFailuresWithoutTheirCause(t *testing.T) {
	h := New(Config{Host: host, Token: token, Documents: documents{}, Folders: failingFolders{errors.New("disk I/O error")}, Screen: screen})
	refused(t, h, "POST", "/api/documents/1/folder", `{"folder": "x"}`, http.StatusInternalServerError, "could not be saved")
	refused(t, h, "POST", "/api/folders/rename", `{"from": "a", "to": "b"}`, http.StatusInternalServerError, "could not be renamed")
	for _, path := range []string{"/api/documents/1/folder", "/api/folders/rename"} {
		if w := call(t, h, "POST", host, "/"+token+path, `{"folder": "x", "from": "a", "to": "b"}`); strings.Contains(w.Body.String(), "disk") {
			t.Errorf("POST %s: %q tells the cause", path, w.Body)
		}
		if w := call(t, h, "GET", host, "/"+token+path, ""); w.Code < 400 {
			t.Errorf("GET %s: status %d, want it refused", path, w.Code)
		}
	}
}

func TestMovesOntoATakenNameAreRefused(t *testing.T) {
	h, st := newFolderApp(t)
	if _, _, err := st.Add(context.Background(), store.NewDocument{Name: "a.xlsx", Work: "/w/4", Folder: "見積", SHA256: "a.xlsx", CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	refused(t, h, "POST", "/api/documents/1/folder", `{"folder": "見積"}`, http.StatusConflict, "the folder 見積 already holds a file named a.xlsx")
	refused(t, h, "POST", "/api/documents/4/folder", `{"folder": ""}`, http.StatusConflict, "the documents in no folder already include a file named a.xlsx")
	answer(t, h, "POST", "/api/documents/1/folder", `{"folder": "old"}`, http.StatusOK)
	refused(t, h, "POST", "/api/folders/rename", `{"from": "old", "to": "見積"}`, http.StatusConflict, "the folder 見積 already holds a file named a.xlsx")
}
