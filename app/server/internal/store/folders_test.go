package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

// addNamed adds one document per name, each with its own content and WORK folder, and returns them in order.
func addNamed(t *testing.T, s *Store, names ...string) []Document {
	t.Helper()
	at := time.Date(2026, 12, 15, 8, 0, 0, 0, time.UTC)
	docs := make([]Document, len(names))
	for i, name := range names {
		d, _, err := s.Add(context.Background(), NewDocument{Name: name, File: "/d/" + name, Work: "/w/" + name, SHA256: name, CreatedAt: at})
		if err != nil {
			t.Fatalf("Add %s: %v", name, err)
		}
		docs[i] = d
	}
	return docs
}

func folders(t *testing.T, s *Store) map[string]string {
	t.Helper()
	docs, err := s.Documents(context.Background())
	if err != nil {
		t.Fatalf("Documents: %v", err)
	}
	got := map[string]string{}
	for _, d := range docs {
		got[d.Name] = d.Folder
	}
	return got
}

func TestAddLeavesADocumentOutOfAnyFolder(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	if d := addNamed(t, s, "a.xlsx")[0]; d.Folder != "" {
		t.Errorf("Folder of a document just added = %q, want empty", d.Folder)
	}
}

func TestSetFolderFilesOneDocument(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	docs := addNamed(t, s, "a.xlsx", "b.pptx")
	got, err := s.SetFolder(context.Background(), docs[0].ID, "見積")
	want := docs[0]
	want.Folder = "見積"
	if err != nil || got != want {
		t.Errorf("SetFolder = %#v, %v; want %#v", got, err, want)
	}
	if f := folders(t, s); f["a.xlsx"] != "見積" || f["b.pptx"] != "" {
		t.Errorf("folders after SetFolder = %v; want a.xlsx in 見積 and b.pptx in none", f)
	}
	if got, err := s.SetFolder(context.Background(), docs[0].ID, ""); err != nil || got.Folder != "" {
		t.Errorf("SetFolder to none = %#v, %v; want it out of any folder", got, err)
	}
}

func TestSetFolderOfNoSuchDocument(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	docs := addNamed(t, s, "a.xlsx")
	if _, err := s.SetFolder(context.Background(), docs[0].ID+1, "x"); !errors.Is(err, ErrNoDocument) {
		t.Errorf("SetFolder of no such document: %v, want ErrNoDocument", err)
	}
}

func TestRenameFolderMovesOnlyThatFoldersDocuments(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	docs := addNamed(t, s, "a.xlsx", "b.pptx", "c.xlsx", "d.pptx")
	for i, f := range []string{"old", "old", "other", ""} {
		if _, err := s.SetFolder(context.Background(), docs[i].ID, f); err != nil {
			t.Fatal(err)
		}
	}
	n, err := s.RenameFolder(context.Background(), "old", "other")
	if err != nil || n != 2 {
		t.Errorf("RenameFolder = %d, %v; want 2 moved", n, err)
	}
	want := map[string]string{"a.xlsx": "other", "b.pptx": "other", "c.xlsx": "other", "d.pptx": ""}
	got := folders(t, s)
	for name, f := range want {
		if got[name] != f {
			t.Errorf("after RenameFolder, %s is in %q, want %q", name, got[name], f)
		}
	}
	if n, err := s.RenameFolder(context.Background(), "none such", "x"); err != nil || n != 0 {
		t.Errorf("RenameFolder of a folder holding nothing = %d, %v; want 0", n, err)
	}
}
