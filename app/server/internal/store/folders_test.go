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

func TestAMoveOntoATakenNameIsRefused(t *testing.T) {
	s, ctx := open(t, filepath.Join(t.TempDir(), "app.db")), context.Background()
	var docs []Document
	for i, d := range []NewDocument{{Name: "a.xlsx", Folder: "old"}, {Name: "b.xlsx", Folder: "old"}, {Name: "b.xlsx", Folder: "new"}, {Name: "b.xlsx"}} {
		d.Work, d.SHA256, d.CreatedAt = "/w/"+string(rune('0'+i)), "aa", time.Now()
		doc, created, err := s.Add(ctx, d)
		if err != nil || !created {
			t.Fatalf("Add: %v, %v", created, err)
		}
		docs = append(docs, doc)
	}
	same := func(what string) {
		t.Helper()
		for _, d := range docs {
			if got, err := s.Document(ctx, d.ID); err != nil || got.Folder != d.Folder {
				t.Errorf("after %s, document %d is in %q (%v), want %q", what, d.ID, got.Folder, err, d.Folder)
			}
		}
	}
	for _, to := range []string{"new", ""} {
		var taken *NameTakenError
		if _, err := s.SetFolder(ctx, docs[1].ID, to); !errors.As(err, &taken) || *taken != (NameTakenError{Name: "b.xlsx", Folder: to}) {
			t.Errorf("SetFolder onto the same name in %q: %v, want a NameTakenError naming both", to, err)
		}
		if n, err := s.RenameFolder(ctx, "old", to); n != 0 || !errors.As(err, &taken) || *taken != (NameTakenError{Name: "b.xlsx", Folder: to}) {
			t.Errorf("RenameFolder onto the same name in %q: %d, %v, want a NameTakenError naming both", to, n, err)
		}
		same("a refused move")
	}
	if got, err := s.SetFolder(ctx, docs[1].ID, "old"); err != nil || got != docs[1] {
		t.Errorf("SetFolder to the folder it is in = %#v, %v; want it unchanged", got, err)
	}
	if n, err := s.RenameFolder(ctx, "old", "old"); err != nil || n != 2 {
		t.Errorf("RenameFolder to its own name = %d, %v; want its 2 documents", n, err)
	}
	same("a move to where it is")
}

func TestTheTwoWaysToWriteANameAreOneInAFolder(t *testing.T) {
	s, ctx := open(t, filepath.Join(t.TempDir(), "app.db")), context.Background()
	composed, apart := "\u30ac.xlsx", "\u30ab\u3099.xlsx"
	docs := addNamed(t, s, apart)
	if got, created, err := s.Add(ctx, NewDocument{Name: composed, File: "/d/2", Work: "/w/2", SHA256: "bb", CreatedAt: time.Now()}); err != nil || created || got != docs[0] {
		t.Errorf("Add the name written the other way = %#v, %v, %v; want the document there", got, created, err)
	}
	other, _, err := s.Add(ctx, NewDocument{Name: composed, File: "/d/2", Work: "/w/2", Folder: "x", SHA256: "bb", CreatedAt: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	var taken *NameTakenError
	if _, err := s.SetFolder(ctx, other.ID, ""); !errors.As(err, &taken) {
		t.Errorf("SetFolder onto it: %v, want a NameTakenError", err)
	}
	if _, err := s.RenameFolder(ctx, "x", ""); !errors.As(err, &taken) {
		t.Errorf("RenameFolder onto it: %v, want a NameTakenError", err)
	}
	// And the decomposed one onto the composed.
	if _, err := s.SetFolder(ctx, docs[0].ID, "x"); !errors.As(err, &taken) {
		t.Errorf("SetFolder of the decomposed name: %v, want a NameTakenError", err)
	}
	if _, err := s.SetFolder(ctx, docs[0].ID, "y"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenameFolder(ctx, "y", "x"); !errors.As(err, &taken) {
		t.Errorf("RenameFolder of the decomposed name: %v, want a NameTakenError", err)
	}
}
