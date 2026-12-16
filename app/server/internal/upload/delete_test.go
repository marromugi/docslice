package upload

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/marromugi/docslice/app/internal/store"
)

func addBook(t *testing.T, u *Uploads, in string) store.Document {
	t.Helper()
	doc, created, err := u.Add(context.Background(), in, "book.xlsx", bytes.NewReader(zipped(t, "xl/workbook.xml")))
	if err != nil || !created {
		t.Fatalf("Add: %v, %v", created, err)
	}
	if err := os.WriteFile(filepath.Join(doc.Work, "events.jsonl"), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return doc
}

func recorded(t *testing.T, st *store.Store) int {
	t.Helper()
	docs, err := st.Documents(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return len(docs)
}

func TestDeleteRemovesOnlyThatDocumentsFolder(t *testing.T) {
	u, dir, st := uploads(t)
	gone, stays := addBook(t, u, "a"), addBook(t, u, "b")
	if err := u.Delete(context.Background(), gone.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if got := entries(t, dir); len(got) != 1 || got[0] != filepath.Base(filepath.Dir(stays.File)) {
		t.Errorf("documents folder holds %v, want only the other document's", got)
	}
	if docs, err := st.Documents(context.Background()); err != nil || len(docs) != 1 || docs[0] != stays {
		t.Errorf("recorded %#v, %v; want only %#v", docs, err, stays)
	}
	if err := u.Delete(context.Background(), gone.ID); !errors.Is(err, store.ErrNoDocument) {
		t.Errorf("Delete again: %v, want ErrNoDocument", err)
	}
}

func TestDeleteLeavesAPersonsOwnFileAndWORK(t *testing.T) {
	u, _, st := uploads(t)
	own := t.TempDir()
	file, work := filepath.Join(own, "book.xlsx"), filepath.Join(own, "work")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(work, 0o700); err != nil {
		t.Fatal(err)
	}
	doc, _, err := st.Register(context.Background(), file, work, at)
	if err != nil {
		t.Fatal(err)
	}
	if err := u.Delete(context.Background(), doc.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if got := entries(t, own); len(got) != 2 {
		t.Errorf("the person's folder holds %v, want book.xlsx and work", got)
	}
	if n := recorded(t, st); n != 0 {
		t.Errorf("recorded %d documents, want none", n)
	}
}

func TestDeleteTakesTheRecordOfFilesGoneAlready(t *testing.T) {
	u, dir, st := uploads(t)
	a, b := addBook(t, u, "a"), addBook(t, u, "b")
	if err := os.RemoveAll(filepath.Dir(a.File)); err != nil {
		t.Fatal(err)
	}
	if err := u.Delete(context.Background(), a.ID); err != nil {
		t.Errorf("Delete with its folder gone: %v", err)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := u.Delete(context.Background(), b.ID); err != nil {
		t.Errorf("Delete with the folder for documents gone: %v", err)
	}
	if n := recorded(t, st); n != 0 {
		t.Errorf("recorded %d documents, want none", n)
	}
}

func TestDeleteRefusesACopyOutsideTheFolderForDocuments(t *testing.T) {
	_, dir, st := uploads(t)
	elsewhere := t.TempDir()
	doc := addBook(t, New(elsewhere, st), "")
	for what, u := range map[string]*Uploads{"a folder not there": New(dir, st), "a folder there": New(t.TempDir(), st)} {
		if err := u.Delete(context.Background(), doc.ID); !errors.Is(err, ErrElsewhere) {
			t.Errorf("Delete from %s: %v, want ErrElsewhere", what, err)
		}
	}
	if _, err := os.Stat(doc.File); err != nil {
		t.Errorf("the copy: %v, want it left", err)
	}
	if n := recorded(t, st); n != 1 {
		t.Errorf("recorded %d documents, want it left", n)
	}
}

func TestDeleteKeepsTheRecordWhenTheFilesStay(t *testing.T) {
	u, dir, st := uploads(t)
	doc := addBook(t, u, "")
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	err := u.Delete(context.Background(), doc.ID)
	if cerr := os.Chmod(dir, 0o700); cerr != nil {
		t.Fatal(cerr)
	}
	if err == nil || recorded(t, st) != 1 {
		t.Errorf("Delete when the folder can't be removed: err %v, %d recorded; want an error and the document kept", err, recorded(t, st))
	}
	if err := u.Delete(context.Background(), doc.ID); err != nil || recorded(t, st) != 0 || len(entries(t, dir)) != 0 {
		t.Errorf("Delete again = %v, %d recorded, %v left; want it gone", err, recorded(t, st), entries(t, dir))
	}
}

// breaksOff cancels the request once the document is looked up, as a page closed then does.
type breaksOff struct {
	*store.Store
	cancel context.CancelFunc
}

func (b breaksOff) Document(ctx context.Context, id int64) (store.Document, error) {
	defer b.cancel()
	return b.Store.Document(ctx, id)
}

func TestDeleteFinishesWhenTheRequestBreaksOff(t *testing.T) {
	u, dir, st := uploads(t)
	doc := addBook(t, u, "")
	ctx, cancel := context.WithCancel(context.Background())
	if err := New(dir, breaksOff{st, cancel}).Delete(ctx, doc.ID); err != nil || recorded(t, st) != 0 {
		t.Errorf("Delete = %v, %d recorded; want the record gone with the files", err, recorded(t, st))
	}
}
