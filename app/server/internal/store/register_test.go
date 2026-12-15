package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestRegisterAgainFollowsAMovedFile(t *testing.T) {
	s, ctx := open(t, filepath.Join(t.TempDir(), "app.db")), context.Background()
	at := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	first, added, err := s.Register(ctx, "/a/old.xlsx", "/w", at)
	if err != nil || !added {
		t.Fatalf("Register: %v, %v; want a new document", added, err)
	}
	again, added, err := s.Register(ctx, "/b/new.xlsx", "/w", at.Add(time.Hour))
	if err != nil || added {
		t.Fatalf("Register the same WORK: %v, %v; want the document there was", added, err)
	}
	if want := (Document{ID: first.ID, Name: "new.xlsx", File: "/b/new.xlsx", Work: "/w", CreatedAt: at}); again != want {
		t.Errorf("registered again: %+v, want %+v", again, want)
	}
}

func TestRegisterLeavesAnUploadAsItIs(t *testing.T) {
	s, ctx := open(t, filepath.Join(t.TempDir(), "app.db")), context.Background()
	at := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	uploaded, _, err := s.Add(ctx, NewDocument{Name: "a.xlsx", File: "/docs/a.xlsx", Work: "/docs/work", SHA256: "aa", CreatedAt: at})
	if err != nil {
		t.Fatal(err)
	}
	got, added, err := s.Register(ctx, "/elsewhere/b.xlsx", "/docs/work", at)
	if err != nil || added || got != uploaded {
		t.Errorf("Register an upload's WORK: %+v, %v, %v; want %+v unchanged", got, added, err, uploaded)
	}
}
