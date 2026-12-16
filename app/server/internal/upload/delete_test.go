package upload

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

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
	// Moved away, with another folder where it was.
	old := t.TempDir()
	c := addBook(t, New(old, st), "c")
	if err := os.RemoveAll(filepath.Dir(c.File)); err != nil {
		t.Fatal(err)
	}
	if err := u.Delete(context.Background(), c.ID); err != nil {
		t.Errorf("Delete with its folder gone from another place: %v", err)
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

// breaksOff cancels the request once the list is read, right before the files go, as a page closed then does.
type breaksOff struct {
	*store.Store
	cancel context.CancelFunc
}

func (b breaksOff) Documents(ctx context.Context) ([]store.Document, error) {
	defer b.cancel()
	return b.Store.Documents(ctx)
}

func TestDeleteFinishesWhenTheRequestBreaksOff(t *testing.T) {
	u, dir, st := uploads(t)
	doc := addBook(t, u, "")
	ctx, cancel := context.WithCancel(context.Background())
	if err := New(dir, breaksOff{st, cancel}).Delete(ctx, doc.ID); err != nil || recorded(t, st) != 0 {
		t.Errorf("Delete = %v, %d recorded; want the record gone with the files", err, recorded(t, st))
	}
}

func TestDeleteRefusesAFolderAnotherDocumentUses(t *testing.T) {
	for what, place := range map[string]func(doc store.Document, own string) (file, work string){
		"its copy": func(doc store.Document, own string) (string, string) { return doc.File, filepath.Join(own, "work") },
		"a WORK beside it": func(doc store.Document, own string) (string, string) {
			return filepath.Join(own, "b.xlsx"), filepath.Join(filepath.Dir(doc.Work), "work2")
		},
	} {
		t.Run(what, func(t *testing.T) {
			u, dir, st := uploads(t)
			doc := addBook(t, u, "")
			// The other document reaches the folder through a link, as /tmp does /private/tmp.
			link := filepath.Join(t.TempDir(), "link")
			if err := os.Symlink(dir, link); err != nil {
				t.Fatal(err)
			}
			through := doc
			through.File = filepath.Join(link, filepath.Base(filepath.Dir(doc.File)), "book.xlsx")
			through.Work = filepath.Join(filepath.Dir(through.File), "work")
			file, work := place(through, t.TempDir())
			other, _, err := st.Register(context.Background(), file, work, at)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := st.Register(context.Background(), "/elsewhere/newer.xlsx", "/elsewhere/work", at); err != nil {
				t.Fatal(err)
			}
			var used *InUseError
			if err := u.Delete(context.Background(), doc.ID); !errors.As(err, &used) || used.By != other {
				t.Errorf("Delete: %v, want an InUseError naming %s", err, other.Name)
			}
			if _, err := os.Stat(doc.File); err != nil || recorded(t, st) != 3 {
				t.Errorf("after the refusal: the copy %v, %d recorded; want both kept", err, recorded(t, st))
			}
			if err := u.Delete(context.Background(), other.ID); err != nil {
				t.Fatalf("Delete the other: %v", err)
			}
			if err := u.Delete(context.Background(), doc.ID); err != nil || len(entries(t, dir)) != 0 {
				t.Errorf("Delete once unused: %v, left %v", err, entries(t, dir))
			}
		})
	}
}

func TestAFolderStillRecordedIsNotUsedAgain(t *testing.T) {
	for _, names := range [][2]string{{"book.xlsx", "book.xlsx"}, {"book.xlsx", "Book.xlsx"}, {"Book.xlsx", "book.xlsx"}, {"a:b.xlsx", "a*b.xlsx"}, {"straße.xlsx", "STRASSE.xlsx"}} {
		u, _, st := uploads(t)
		add := func(in, name string) store.Document {
			t.Helper()
			doc, created, err := u.Add(context.Background(), in, name, bytes.NewReader(zipped(t, "xl/workbook.xml")))
			if err != nil || !created {
				t.Fatalf("Add(%q): %v, %v", name, created, err)
			}
			return doc
		}
		gone := add("a", names[0])
		if err := os.RemoveAll(filepath.Dir(gone.File)); err != nil {
			t.Fatal(err)
		}
		stays := add("b", names[1])
		if err := u.Delete(context.Background(), gone.ID); err != nil {
			t.Errorf("Delete %q, its files gone: %v", names[0], err)
		}
		if _, err := os.Stat(stays.File); err != nil || recorded(t, st) != 1 {
			t.Errorf("%q after deleting %q: %v, %d recorded; want it whole", names[1], names[0], err, recorded(t, st))
		}
	}
}

// lookedUp calls after each time a document is looked up.
type lookedUp struct {
	*store.Store
	after func()
}

func (l lookedUp) Document(ctx context.Context, id int64) (store.Document, error) {
	d, err := l.Store.Document(ctx, id)
	l.after()
	return d, err
}

func TestDeletesRunOneAtATime(t *testing.T) {
	_, dir, st := uploads(t)
	var lookups atomic.Int32
	arrived, release := make(chan struct{}, 2), make(chan struct{})
	u := New(dir, lookedUp{st, func() { lookups.Add(1); arrived <- struct{}{}; <-release }})
	doc := addBook(t, u, "")
	errs := make(chan error, 2)
	for range 2 {
		go func() { errs <- u.Delete(context.Background(), doc.ID) }()
	}
	<-arrived
	time.Sleep(50 * time.Millisecond) // time for the second to look the document up too, were it let
	if n := lookups.Load(); n != 1 {
		t.Errorf("%d deletes looked the document up at once, want 1", n)
	}
	close(release)
	a, b := <-errs, <-errs
	if a != nil || !errors.Is(b, store.ErrNoDocument) {
		t.Errorf("two deletes = %v, %v; want the first done and the second ErrNoDocument", a, b)
	}
}

func TestDeleteKeepsTheRecordWhenTheFolderCannotBeLookedAt(t *testing.T) {
	_, _, st := uploads(t)
	outer := t.TempDir()
	u := New(filepath.Join(outer, "documents"), st)
	doc := addBook(t, u, "")
	if err := os.Chmod(outer, 0); err != nil {
		t.Fatal(err)
	}
	err := u.Delete(context.Background(), doc.ID)
	if cerr := os.Chmod(outer, 0o700); cerr != nil {
		t.Fatal(cerr)
	}
	if err == nil || recorded(t, st) != 1 {
		t.Errorf("Delete = %v, %d recorded; want an error and the document kept", err, recorded(t, st))
	}
}

// unread fails to look any document up.
type unread struct{ *store.Store }

func (unread) Document(context.Context, int64) (store.Document, error) {
	return store.Document{}, errors.New("database is locked")
}

func TestDeleteStopsWhenTheDocumentCannotBeLookedUp(t *testing.T) {
	u, dir, st := uploads(t)
	doc := addBook(t, u, "")
	if err := New(dir, unread{st}).Delete(context.Background(), doc.ID); err == nil || recorded(t, st) != 1 {
		t.Errorf("Delete = %v, %d recorded; want an error and the document kept", err, recorded(t, st))
	}
}

// unlisted fails to list the documents.
type unlisted struct{ *store.Store }

func (unlisted) Documents(context.Context) ([]store.Document, error) {
	return nil, errors.New("database is locked")
}

func TestNothingIsMadeOrRemovedWhenTheDocumentsCannotBeListed(t *testing.T) {
	u, dir, st := uploads(t)
	doc := addBook(t, u, "")
	blind := New(dir, unlisted{st})
	if err := blind.Delete(context.Background(), doc.ID); err == nil {
		t.Error("Delete: no error")
	}
	if _, _, err := blind.Add(context.Background(), "x", "other.xlsx", bytes.NewReader(zipped(t, "xl/workbook.xml"))); err == nil {
		t.Error("Add: no error")
	}
	if _, err := os.Stat(doc.File); err != nil || recorded(t, st) != 1 || len(entries(t, dir)) != 1 {
		t.Errorf("the copy %v, %d recorded, %v on disk; want only the first document", err, recorded(t, st), entries(t, dir))
	}
}

func TestDeleteIsNotHeldByAFolderOfTheSameNameElsewhere(t *testing.T) {
	u, dir, st := uploads(t)
	doc := addBook(t, u, "")
	own := filepath.Join(t.TempDir(), filepath.Base(filepath.Dir(doc.File)))
	if err := os.Mkdir(own, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.Register(context.Background(), filepath.Join(own, "b.xlsx"), filepath.Join(own, "work"), at); err != nil {
		t.Fatal(err)
	}
	if err := u.Delete(context.Background(), doc.ID); err != nil || len(entries(t, dir)) != 0 {
		t.Errorf("Delete = %v, left %v; want it gone", err, entries(t, dir))
	}
}
