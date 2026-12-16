package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestDeleteTakesTheDocumentWithAllKeptForIt(t *testing.T) {
	s, ctx := open(t, filepath.Join(t.TempDir(), "app.db")), context.Background()
	docs := addNamed(t, s, "a.xlsx", "b.pptx")
	now := time.Now()
	for _, d := range docs {
		if _, _, err := s.PutReply(ctx, d.ID, "p1 words", json.RawMessage(`{"page":1}`), now); err != nil {
			t.Fatal(err)
		}
		facts := json.RawMessage("{}")
		if _, err := s.ReadIn(ctx, d.ID, EventsFile{}, EventsFile{ReadTo: 1}, []Event{
			{Run: "r", Cmd: "grid", Kind: EventStart, At: now, Facts: facts}, {Run: "r", Cmd: "grid", Kind: EventPage, At: now, Page: 1, Facts: facts}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Delete(ctx, docs[0].ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if left, err := s.Documents(ctx); err != nil || len(left) != 1 || left[0] != docs[1] {
		t.Errorf("Documents after Delete = %#v, %v; want only %#v", left, err, docs[1])
	}
	for _, table := range []string{"runs", "run_pages", "event_files", "feedback_replies"} {
		var n int
		if err := s.db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil || n != 1 {
			t.Errorf("%s holds %d rows, %v; want only the other document's", table, n, err)
		}
	}
	if err := s.Delete(ctx, docs[0].ID); !errors.Is(err, ErrNoDocument) {
		t.Errorf("Delete again: %v, want ErrNoDocument", err)
	}
}

func TestADeletedDocumentsIDIsNotGivenAgain(t *testing.T) {
	s, ctx := open(t, filepath.Join(t.TempDir(), "app.db")), context.Background()
	docs := addNamed(t, s, "a.xlsx", "b.xlsx", "c.xlsx")
	for _, i := range []int{2, 1} {
		if err := s.Delete(ctx, docs[i].ID); err != nil {
			t.Fatal(err)
		}
	}
	added := addNamed(t, s, "c.xlsx")[0]
	if added.ID <= docs[2].ID {
		t.Errorf("a document added after deleting %d has id %d, want a later one", docs[2].ID, added.ID)
	}
	if err := s.Delete(ctx, added.ID); err != nil {
		t.Fatal(err)
	}
	registered, _, err := s.Register(ctx, "/a/d.xlsx", "/w/d", time.Now())
	if err != nil || registered.ID <= added.ID {
		t.Errorf("a document registered after deleting %d has id %d, %v; want a later one", added.ID, registered.ID, err)
	}
}

// A database from before names were one per folder opens with every document, two of one name in one folder included.
func TestOpenKeepsDocumentsThatShareAName(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	old, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if err := migrate(context.Background(), old, migrations()[:6]); err != nil {
		t.Fatal(err)
	}
	if _, err := old.Exec(`INSERT INTO documents (name, file, work, sha256, created_at) VALUES
		('a.xlsx', '/1/a.xlsx', '/1/work', 'aa', '2026-12-11T10:00:00Z'), ('a.xlsx', '/2/a.xlsx', '/2/work', 'bb', '2026-12-11T10:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	old.Close()
	s := open(t, path)
	docs, err := s.Documents(context.Background())
	if err != nil || len(docs) != 2 {
		t.Fatalf("Documents = %#v, %v; want both", docs, err)
	}
	there, created, err := s.Add(context.Background(), NewDocument{Name: "a.xlsx", File: "/3/a.xlsx", Work: "/3/work", SHA256: "cc", CreatedAt: time.Now()})
	if err != nil || created || there != docs[0] {
		t.Errorf("Add a third = %#v, %v, %v; want the last added, %#v", there, created, err, docs[0])
	}
}

func TestAddTakesAgainAFileRecordedWithoutACopy(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	if _, err := s.db.Exec("INSERT INTO documents (name, work, created_at) VALUES ('a.xlsx', '/w/a', '2026-12-01T00:00:00Z')"); err != nil {
		t.Fatal(err)
	}
	if d, created, err := s.Add(context.Background(), NewDocument{Name: "a.xlsx", File: "/1/a.xlsx", Work: "/1/work", SHA256: "aa", CreatedAt: time.Now()}); err != nil || !created {
		t.Errorf("Add = %#v, %v, %v; want a new document", d, created, err)
	}
}

func TestDeleteThatFailsChangesNothing(t *testing.T) {
	s, ctx := open(t, filepath.Join(t.TempDir(), "app.db")), context.Background()
	doc := addNamed(t, s, "a.xlsx")[0]
	if _, err := s.db.Exec("CREATE TRIGGER no BEFORE UPDATE ON deleted_documents BEGIN SELECT raise(ABORT, 'no'); END"); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, doc.ID); err == nil {
		t.Error("Delete whose id can't be kept: no error")
	}
	if err := s.Delete(ctx, doc.ID+1); !errors.Is(err, ErrNoDocument) {
		t.Errorf("Delete of no such document: %v, want ErrNoDocument", err)
	}
	// Both let go of the write lock, or this would fail once it has waited.
	addNamed(t, s, "b.xlsx")
	if got, err := s.Document(ctx, doc.ID); err != nil || got != doc {
		t.Errorf("after a failed Delete: %#v, %v; want %#v", got, err, doc)
	}
	if _, err := s.db.Exec("CREATE TRIGGER never BEFORE DELETE ON documents BEGIN SELECT raise(ABORT, 'no'); END"); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, doc.ID); err == nil || errors.Is(err, ErrNoDocument) {
		t.Errorf("Delete the database refuses: %v, want its failure", err)
	}
	s.Close()
	if err := s.Delete(ctx, doc.ID); err == nil || errors.Is(err, ErrNoDocument) {
		t.Errorf("Delete on a closed database: %v, want its failure", err)
	}
}
