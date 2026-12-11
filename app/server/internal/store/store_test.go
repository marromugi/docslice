package store

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func open(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("Open(%s): %v", path, err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func userVersion(t *testing.T, s *Store) int {
	t.Helper()
	var v int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		t.Fatalf("read user_version: %v", err)
	}
	return v
}

func TestOpenMigratesAFreshDatabase(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	if got, want := userVersion(t, s), len(migrations()); got != want {
		t.Errorf("user_version = %d, want %d", got, want)
	}
	docs, err := s.Documents(context.Background())
	if err != nil {
		t.Fatalf("Documents on a fresh database: %v", err)
	}
	if docs == nil || len(docs) != 0 {
		t.Errorf("Documents on a fresh database = %#v, want an empty, non-nil list", docs)
	}
}

func TestOpenKeepsWhatAnEarlierOpenWrote(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	first := open(t, path)
	if _, err := first.db.Exec("INSERT INTO documents (name, work, created_at) VALUES ('a.pptx', '/w/a', '2026-12-01T00:00:00Z')"); err != nil {
		t.Fatalf("insert: %v", err)
	}
	first.Close()

	second := open(t, path)
	docs, err := second.Documents(context.Background())
	if err != nil {
		t.Fatalf("Documents: %v", err)
	}
	if len(docs) != 1 || docs[0].Name != "a.pptx" {
		t.Errorf("Documents after reopening = %#v, want the one row written before", docs)
	}
	if got, want := userVersion(t, second), len(migrations()); got != want {
		t.Errorf("user_version after reopening = %d, want %d", got, want)
	}
}

func TestOpenRefusesANewerSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	s := open(t, path)
	if _, err := s.db.Exec(fmt.Sprintf("PRAGMA user_version = %d", len(migrations())+1)); err != nil {
		t.Fatalf("set user_version: %v", err)
	}
	s.Close()

	_, err := Open(context.Background(), path)
	if err == nil || !strings.Contains(err.Error(), "newer than this program knows") {
		t.Errorf("Open on a newer schema: err = %v, want one saying the schema is newer", err)
	}
}

func TestDocumentsListsTheLastAddedFirst(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	for _, row := range []struct{ name, work, created string }{
		{"old.xlsx", "/w/old", "2026-12-02T09:30:00.5Z"},
		{"new.pptx", "/w/new", "2026-12-01T00:00:00Z"},
	} {
		if _, err := s.db.Exec("INSERT INTO documents (name, work, created_at) VALUES (?, ?, ?)", row.name, row.work, row.created); err != nil {
			t.Fatalf("insert %s: %v", row.name, err)
		}
	}
	docs, err := s.Documents(context.Background())
	if err != nil {
		t.Fatalf("Documents: %v", err)
	}
	if len(docs) != 2 || docs[0].Name != "new.pptx" || docs[1].Name != "old.xlsx" {
		t.Fatalf("Documents = %#v, want new.pptx then old.xlsx", docs)
	}
	want := time.Date(2026, 12, 2, 9, 30, 0, 500_000_000, time.UTC)
	if !docs[1].CreatedAt.Equal(want) {
		t.Errorf("Documents[1].CreatedAt = %v, want %v", docs[1].CreatedAt, want)
	}
	if docs[0].Work != "/w/new" {
		t.Errorf("Documents[0].Work = %q, want /w/new", docs[0].Work)
	}
}

func TestDocumentsReportsAMalformedCreatedAt(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	if _, err := s.db.Exec("INSERT INTO documents (name, work, created_at) VALUES ('a', '/w/a', 'yesterday')"); err != nil {
		t.Fatalf("insert: %v", err)
	}
	if _, err := s.Documents(context.Background()); err == nil || !strings.Contains(err.Error(), "malformed created_at") {
		t.Errorf("Documents with a malformed created_at: err = %v, want one naming created_at", err)
	}
}
