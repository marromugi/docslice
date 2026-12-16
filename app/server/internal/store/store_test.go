package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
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

func TestOpenReadsAnUpToDateReadOnlyDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	open(t, path).Close()
	if err := os.Chmod(path, 0o444); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	s := open(t, path)
	if _, err := s.Documents(context.Background()); err != nil {
		t.Errorf("Documents on a read-only database: %v", err)
	}
}

func TestOpenSetsTheConnectionPragmas(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	for pragma, want := range map[string]int{"foreign_keys": 1, "busy_timeout": 5000} {
		var got int
		if err := s.db.QueryRow("PRAGMA " + pragma).Scan(&got); err != nil {
			t.Fatalf("read %s: %v", pragma, err)
		}
		if got != want {
			t.Errorf("PRAGMA %s = %d, want %d", pragma, got, want)
		}
	}
}

func TestOpenAtOnceFromManyConnectionsMigratesOnce(t *testing.T) {
	for round := range 20 {
		path := filepath.Join(t.TempDir(), fmt.Sprintf("app%d.db", round))
		var wg sync.WaitGroup
		errs := make(chan error, 8)
		for range 8 {
			wg.Go(func() {
				s, err := Open(context.Background(), path)
				if err != nil {
					errs <- err
					return
				}
				s.Close()
			})
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			t.Errorf("round %d: Open at once: %v", round, err)
		}
	}
}

func TestDocumentsTableKeepsItsConstraints(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	var strict int
	if err := s.db.QueryRow("SELECT strict FROM pragma_table_list WHERE name = 'documents'").Scan(&strict); err != nil {
		t.Fatalf("read table_list: %v", err)
	}
	if strict != 1 {
		t.Error("documents is not STRICT")
	}
	if _, err := s.db.Exec("INSERT INTO documents (name, work, created_at) VALUES ('a', '/w/a', '2026-12-01T00:00:00Z')"); err != nil {
		t.Fatalf("insert: %v", err)
	}
	for what, stmt := range map[string]string{
		"a second row for one WORK folder": "INSERT INTO documents (name, work, created_at) VALUES ('b', '/w/a', '2026-12-01T00:00:00Z')",
		"a row without a name":             "INSERT INTO documents (work, created_at) VALUES ('/w/b', '2026-12-01T00:00:00Z')",
		"a row without a WORK folder":      "INSERT INTO documents (name, created_at) VALUES ('b', '2026-12-01T00:00:00Z')",
		"a row without created_at":         "INSERT INTO documents (name, work) VALUES ('b', '/w/c')",
	} {
		if _, err := s.db.Exec(stmt); err == nil {
			t.Errorf("%s was accepted", what)
		}
	}
}

func TestMigrateRollsBackAFailedMigration(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	err = migrate(context.Background(), db, []string{"CREATE TABLE a (x INTEGER)", "THIS IS NOT SQL"})
	if err == nil || !strings.Contains(err.Error(), "version 2") {
		t.Fatalf("migrate with a broken second migration: err = %v, want one naming version 2", err)
	}
	var version, tables int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		t.Fatalf("read user_version: %v", err)
	}
	if err := db.QueryRow("SELECT count(*) FROM sqlite_schema WHERE name = 'a'").Scan(&tables); err != nil {
		t.Fatalf("read schema: %v", err)
	}
	if version != 0 || tables != 0 {
		t.Errorf("after a failed migration: user_version %d, table a present %d; want 0 and 0", version, tables)
	}
}

func TestMigrationsInTakesFilesInNumberOrder(t *testing.T) {
	got := migrationsIn(fstest.MapFS{
		"migrations/0002_b.sql": {Data: []byte("B")},
		"migrations/0001_a.sql": {Data: []byte("A")},
	})
	if len(got) != 2 || got[0] != "A" || got[1] != "B" {
		t.Errorf("migrationsIn = %q, want [A B]", got)
	}
}

func TestMigrationsInStopsOnAGap(t *testing.T) {
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), "out of sequence") {
			t.Errorf("migrationsIn with a gap: recovered %v, want a panic naming the sequence", r)
		}
	}()
	migrationsIn(fstest.MapFS{
		"migrations/0001_a.sql": {Data: []byte("A")},
		"migrations/0003_c.sql": {Data: []byte("C")},
	})
}

func TestOpenAnUpToDateDatabaseWhileAnotherWriterHoldsTheLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	open(t, path).Close()
	holder, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { holder.Close() })
	conn, err := holder.Conn(context.Background())
	if err != nil {
		t.Fatalf("conn: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	if _, err := conn.ExecContext(context.Background(), "BEGIN IMMEDIATE"); err != nil {
		t.Fatalf("take the write lock: %v", err)
	}
	t.Cleanup(func() { conn.ExecContext(context.Background(), "ROLLBACK") })

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	s, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("Open while another connection holds the write lock: %v", err)
	}
	s.Close()
}

func TestAddRecordsADocument(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	at := time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC)
	doc, created, err := s.Add(context.Background(), NewDocument{Name: "book.xlsx", File: "/d/1/book.xlsx", Work: "/d/1/work", SHA256: "aa", CreatedAt: at})
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	want := Document{ID: doc.ID, Name: "book.xlsx", File: "/d/1/book.xlsx", Work: "/d/1/work", Kept: true, CreatedAt: at}
	if !created || doc != want {
		t.Errorf("Add = %#v, %v; want %#v, true", doc, created, want)
	}
	docs, err := s.Documents(context.Background())
	if err != nil || len(docs) != 1 || docs[0] != want {
		t.Errorf("Documents after Add = %#v, %v; want [%#v]", docs, err, want)
	}
}

func TestAddStoresTheTimeInUTCToTheNanosecond(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	at := time.Date(2026, 12, 11, 17, 0, 0, 123456789, time.FixedZone("JST", 9*60*60))
	if _, _, err := s.Add(context.Background(), NewDocument{Name: "a.xlsx", File: "/d/1/a.xlsx", Work: "/d/1/work", SHA256: "aa", CreatedAt: at}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	var stored string
	if err := s.db.QueryRow("SELECT created_at FROM documents").Scan(&stored); err != nil {
		t.Fatalf("read created_at: %v", err)
	}
	if stored != "2026-12-11T08:00:00.123456789Z" {
		t.Errorf("created_at = %q, want 2026-12-11T08:00:00.123456789Z", stored)
	}
}

func TestAddKeepsOneDocumentPerNameInAFolder(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	at := time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC)
	add := func(n, folder, name, sum string) (Document, bool) {
		t.Helper()
		d, created, err := s.Add(context.Background(), NewDocument{Name: name, File: "/d/" + n + "/" + name, Work: "/d/" + n + "/work", Folder: folder, SHA256: sum, CreatedAt: at})
		if err != nil {
			t.Fatalf("Add %s to %q: %v", name, folder, err)
		}
		return d, created
	}
	top, _ := add("1", "", "book.xlsx", "aa")
	filed, created := add("2", "見積", "book.xlsx", "aa")
	if !created || filed.Folder != "見積" || filed.ID == top.ID {
		t.Errorf("Add the same file to another folder = %#v, %v; want a new document in 見積", filed, created)
	}
	if again, created := add("3", "見積", "book.xlsx", "bb"); created || again != filed {
		t.Errorf("Add a file of a name 見積 holds = %#v, %v; want %#v, false", again, created, filed)
	}
	if again, created := add("3", "", "book.xlsx", "bb"); created || again != top {
		t.Errorf("Add a file of a name held in no folder = %#v, %v; want %#v, false", again, created, top)
	}
	if other, created := add("3", "見積", "copy.xlsx", "aa"); !created {
		t.Errorf("Add the same content under another name = %#v, %v; want a new document", other, created)
	}
	if docs, _ := s.Documents(context.Background()); len(docs) != 3 {
		t.Errorf("Documents = %d rows, want 3", len(docs))
	}
}

func TestAddRefusesASecondDocumentForOneWorkFolder(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	at := time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC)
	if _, _, err := s.Add(context.Background(), NewDocument{Name: "a.xlsx", File: "/d/1/a.xlsx", Work: "/d/1/work", SHA256: "aa", CreatedAt: at}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if _, _, err := s.Add(context.Background(), NewDocument{Name: "b.xlsx", File: "/d/1/b.xlsx", Work: "/d/1/work", SHA256: "bb", CreatedAt: at}); err == nil {
		t.Error("Add with a WORK folder already recorded was accepted")
	}
}

func TestDocumentsReadsARowWithoutAFileAsEmpty(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	if _, err := s.db.Exec("INSERT INTO documents (name, work, created_at) VALUES ('a.pptx', '/w/a', '2026-12-01T00:00:00Z')"); err != nil {
		t.Fatalf("insert: %v", err)
	}
	docs, err := s.Documents(context.Background())
	if err != nil || len(docs) != 1 || docs[0].File != "" {
		t.Errorf("Documents = %#v, %v; want one row with an empty File", docs, err)
	}
}

func TestDocumentReturnsTheOneAsked(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	at := time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC)
	var added []Document
	for _, name := range []string{"a.xlsx", "b.pptx"} {
		d, _, err := s.Add(context.Background(), NewDocument{Name: name, File: "/d/" + name, Work: "/w/" + name, SHA256: name, CreatedAt: at})
		if err != nil {
			t.Fatal(err)
		}
		added = append(added, d)
	}
	for _, want := range added {
		if got, err := s.Document(context.Background(), want.ID); err != nil || got != want {
			t.Errorf("Document(%d) = %#v, %v; want %#v", want.ID, got, err, want)
		}
	}
	if _, err := s.Document(context.Background(), added[1].ID+1); !errors.Is(err, ErrNoDocument) {
		t.Errorf("Document of no such id: %v, want ErrNoDocument", err)
	}
}
