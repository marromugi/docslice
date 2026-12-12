package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func withDocument(t *testing.T) (*Store, int64) {
	t.Helper()
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	var id int64
	err := s.db.QueryRow("INSERT INTO documents (name, work, created_at) VALUES ('a', '/w/a', '2026-12-11T10:00:00Z') RETURNING id").Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return s, id
}

func event(run string, kind Kind, second int) Event {
	return Event{Run: run, Cmd: "build", Kind: kind, At: time.Date(2026, 12, 11, 10, 0, second, 0, time.UTC), Facts: []byte("{}")}
}

func record(t *testing.T, s *Store, doc int64, was, now EventsFile, events ...Event) bool {
	t.Helper()
	ok, err := s.ReadIn(context.Background(), doc, was, now, events)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

func TestReadInWritesNothingWhenTheFileWasReadFurtherMeanwhile(t *testing.T) {
	s, doc := withDocument(t)
	first := EventsFile{ReadTo: 10, Head: "h"}
	if !record(t, s, doc, EventsFile{}, first, event("a", EventStart, 1)) {
		t.Fatal("first ReadIn refused")
	}
	if record(t, s, doc, EventsFile{}, EventsFile{ReadTo: 20, Head: "h"}, event("b", EventStart, 2)) {
		t.Error("ReadIn from a stale record went through")
	}
	if got, _ := s.EventsFile(context.Background(), doc); got != first {
		t.Errorf("record = %+v, want %+v", got, first)
	}
	if p := progressOf(t, s, doc); len(p.Runs) != 1 {
		t.Errorf("runs = %+v, want only a", p.Runs)
	}
}

func TestTheFirstLineThatEndsARunCounts(t *testing.T) {
	s, doc := withDocument(t)
	failed := event("a", EventFailed, 3)
	failed.Error = "boom"
	record(t, s, doc, EventsFile{}, EventsFile{ReadTo: 1}, event("a", EventStart, 1), event("a", EventDone, 2), failed)
	p, err := s.Progress(context.Background(), doc)
	if err != nil {
		t.Fatal(err)
	}
	r := p.Runs[0]
	if r.State != Done || r.Error != "" || !r.EndedAt.Equal(time.Date(2026, 12, 11, 10, 0, 2, 0, time.UTC)) || !r.LastAt.Equal(failed.At) {
		t.Errorf("run = %+v, want done at :02 with its last line at :03", r)
	}
}

func TestARunWithoutAStartLineStartsAtItsEarliestLine(t *testing.T) {
	s, doc := withDocument(t)
	page := event("a", EventPage, 5)
	page.Page = 2
	record(t, s, doc, EventsFile{}, EventsFile{ReadTo: 1}, page)
	record(t, s, doc, EventsFile{ReadTo: 1}, EventsFile{ReadTo: 2}, event("a", EventStart, 4))
	p := progressOf(t, s, doc)
	r := p.Runs[0]
	if !r.StartedAt.Equal(time.Date(2026, 12, 11, 10, 0, 4, 0, time.UTC)) || !r.LastAt.Equal(page.At) || r.State != Running {
		t.Errorf("run = %+v, want started :04, last :05, running", r)
	}
}

func TestProgressListsTheNewestRunsFirst(t *testing.T) {
	s, doc := withDocument(t)
	var events []Event
	for i := range RecentRuns + 5 {
		e := event(fmt.Sprintf("r%02d", i), EventStart, i)
		e.Pages = []int{1}
		p := event(e.Run, EventPage, i)
		p.Page = 1
		events = append(events, e, p, event(e.Run, EventDone, i))
	}
	record(t, s, doc, EventsFile{}, EventsFile{ReadTo: 1}, events...)
	p, err := s.Progress(context.Background(), doc)
	if err != nil {
		t.Fatal(err)
	}
	if p.Done != RecentRuns+5 || len(p.Runs) != 20 || p.Runs[0].Run != fmt.Sprintf("r%02d", RecentRuns+4) || p.Runs[RecentRuns-1].Run != "r05" {
		t.Fatalf("progress: done %d, %d runs from %s to %s", p.Done, len(p.Runs), p.Runs[0].Run, p.Runs[len(p.Runs)-1].Run)
	}
	for _, r := range p.Runs {
		if len(r.PagesDone) != 1 {
			t.Errorf("run %s pages done %v, want [1]", r.Run, r.PagesDone)
		}
	}
}

func TestRunsOfTheSameTimeListInTheOrderRead(t *testing.T) {
	s, doc := withDocument(t)
	var events []Event
	for i := range 25 {
		events = append(events, event(fmt.Sprintf("r%02d", i), EventStart, 1))
	}
	record(t, s, doc, EventsFile{}, EventsFile{ReadTo: 1}, events...)
	p := progressOf(t, s, doc)
	if len(p.Runs) != 20 || p.Runs[0].Run != "r24" || p.Runs[19].Run != "r05" {
		t.Errorf("runs from %s to %s (%d), want the last 20 read, r24 to r05", p.Runs[0].Run, p.Runs[len(p.Runs)-1].Run, len(p.Runs))
	}
}

func TestADoneLineAfterAFailedOneChangesNothing(t *testing.T) {
	s, doc := withDocument(t)
	failed := event("a", EventFailed, 2)
	failed.Error = "boom"
	record(t, s, doc, EventsFile{}, EventsFile{ReadTo: 1}, event("a", EventStart, 1), failed, event("a", EventDone, 3))
	p := progressOf(t, s, doc)
	if r := p.Runs[0]; r.State != Failed || r.Error != "boom" || !r.EndedAt.Equal(failed.At) {
		t.Errorf("run = %+v, want failed at :02 with its error", r)
	}
}

func TestProgressOfNoSuchDocument(t *testing.T) {
	s, doc := withDocument(t)
	if _, err := s.Progress(context.Background(), doc+1); !errors.Is(err, ErrNoDocument) {
		t.Errorf("Progress = %v, want ErrNoDocument", err)
	}
}

func TestRunsGoWithTheirDocument(t *testing.T) {
	s, doc := withDocument(t)
	page := event("a", EventPage, 1)
	page.Page = 1
	record(t, s, doc, EventsFile{}, EventsFile{ReadTo: 1}, page)
	if _, err := s.db.Exec("DELETE FROM documents WHERE id = ?", doc); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"runs", "run_pages", "event_files"} {
		var n int
		if err := s.db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil || n != 0 {
			t.Errorf("%s holds %d rows (%v), want none", table, n, err)
		}
	}
}

func TestTimesInAnotherZoneSortAsTime(t *testing.T) {
	s, doc := withDocument(t)
	later := event("later", EventStart, 5)
	earlier := event("earlier", EventStart, 4)
	earlier.At = earlier.At.In(time.FixedZone("JST", 9*60*60))
	record(t, s, doc, EventsFile{}, EventsFile{ReadTo: 1}, later, earlier)
	p, err := s.Progress(context.Background(), doc)
	if err != nil {
		t.Fatal(err)
	}
	if p.Runs[0].Run != "later" || !p.Runs[1].StartedAt.Equal(earlier.At) {
		t.Errorf("runs = %+v, want later first and earlier at %v", p.Runs, earlier.At)
	}
}

func progressOf(t *testing.T, s *Store, doc int64) Progress {
	t.Helper()
	p, err := s.Progress(context.Background(), doc)
	if err != nil {
		t.Fatalf("Progress: %v", err)
	}
	return p
}

func TestTheFirstStartsPagesCount(t *testing.T) {
	s, doc := withDocument(t)
	first, second, none := event("a", EventStart, 1), event("a", EventStart, 2), event("b", EventStart, 3)
	first.Pages, second.Pages = []int{1, 2}, []int{9}
	record(t, s, doc, EventsFile{}, EventsFile{ReadTo: 1}, first, second, none)
	p := progressOf(t, s, doc)
	if !slices.Equal(p.Runs[1].Pages, []int{1, 2}) || p.Runs[0].Pages != nil {
		t.Errorf("pages = %v and %v, want [1 2] for a and none for b", p.Runs[1].Pages, p.Runs[0].Pages)
	}
}

func TestAStartWithoutPagesKeepsALaterStartsPagesOut(t *testing.T) {
	s, doc := withDocument(t)
	later := event("a", EventStart, 2)
	later.Pages = []int{1}
	record(t, s, doc, EventsFile{}, EventsFile{ReadTo: 1}, event("a", EventStart, 1))
	record(t, s, doc, EventsFile{ReadTo: 1}, EventsFile{ReadTo: 2}, later)
	if p := progressOf(t, s, doc); p.Runs[0].Pages != nil {
		t.Errorf("pages = %v, want none: the first start had none", p.Runs[0].Pages)
	}
}

func TestOpenMigratesADatabaseOfTheFirstTwoVersions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	old, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if err := migrate(context.Background(), old, migrations()[:2]); err != nil {
		t.Fatalf("the first two migrations on their own: %v", err)
	}
	var doc int64
	err = old.QueryRow("INSERT INTO documents (name, work, created_at, file, sha256) VALUES ('a', '/w/a', '2026-12-11T10:00:00Z', '/f/a', 'x') RETURNING id").Scan(&doc)
	old.Close()
	if err != nil {
		t.Fatal(err)
	}
	s := open(t, path)
	if got := userVersion(t, s); got != len(migrations()) {
		t.Errorf("user_version = %d, want %d", got, len(migrations()))
	}
	record(t, s, doc, EventsFile{}, EventsFile{ReadTo: 1}, event("a", EventStart, 1))
	if p := progressOf(t, s, doc); len(p.Runs) != 1 {
		t.Errorf("runs = %+v, want the one read in", p.Runs)
	}
}

func TestProgressReportsMalformedPages(t *testing.T) {
	s, doc := withDocument(t)
	record(t, s, doc, EventsFile{}, EventsFile{ReadTo: 1}, event("a", EventStart, 1))
	for _, pages := range []string{`"x"`, `null`, `[1.5]`} {
		if _, err := s.db.Exec("UPDATE runs SET pages = ?", pages); err != nil {
			t.Fatal(err)
		}
		_, err := s.Progress(context.Background(), doc)
		var notJSON *json.UnmarshalTypeError
		if pages == `null` {
			if err == nil || !strings.HasSuffix(err.Error(), "not a list") {
				t.Errorf("Progress with pages null = %v, want it said not to be a list", err)
			}
		} else if !errors.As(err, &notJSON) || !strings.Contains(err.Error(), "malformed pages") {
			t.Errorf("Progress with pages %s = %v, want malformed pages with the JSON error as its cause", pages, err)
		}
	}
}

func gridLine(run string, second, page int, facts string) Event {
	e := event(run, EventPage, second)
	e.Cmd, e.Page, e.Facts = "grid", page, []byte(facts)
	return e
}

func TestGridPagesTakesEachPagesLineFromTheGridRunStartedLast(t *testing.T) {
	s, doc := withDocument(t)
	build := event("b", EventPage, 9)
	build.Page, build.Facts = 1, []byte(`{"chart_only":true}`)
	record(t, s, doc, EventsFile{}, EventsFile{ReadTo: 1},
		gridLine("old", 1, 1, `{"files":[],"chart_only":false,"sheet":true,"name":"Old","hidden":false}`),
		gridLine("old", 2, 3, `{"files":[],"chart_only":true,"sheet":false,"name":"","hidden":false}`),
		gridLine("new", 5, 2, `{"files":[],"chart_only":false,"sheet":true,"name":"Secret","hidden":true}`),
		gridLine("new", 6, 1, `{"files":[],"chart_only":false,"sheet":true,"name":"Data","hidden":false}`),
		build,
		// written late, by a run that started first: the newer run's line counts
		gridLine("first", 0, 2, `{"files":[],"chart_only":false,"sheet":true,"name":"Stale","hidden":false}`),
	)
	got, err := s.GridPages(context.Background(), doc)
	if err != nil {
		t.Fatal(err)
	}
	want := []GridPage{{Page: 1, Name: "Data"}, {Page: 2, Name: "Secret", Hidden: true}, {Page: 3, ChartOnly: true}}
	if !slices.Equal(got, want) {
		t.Errorf("GridPages = %+v, want %+v", got, want)
	}
}

func TestGridPagesOfRunsStartedAtOnceTakesTheOneReadLast(t *testing.T) {
	s, doc := withDocument(t)
	record(t, s, doc, EventsFile{}, EventsFile{ReadTo: 1},
		gridLine("a", 1, 1, `{"chart_only":false,"name":"A","hidden":false}`),
		gridLine("b", 1, 1, `{"chart_only":false,"name":"B","hidden":false}`))
	if got, err := s.GridPages(context.Background(), doc); err != nil || len(got) != 1 || got[0].Name != "B" {
		t.Errorf("GridPages = %+v, %v; want page 1 named B", got, err)
	}
}

func TestGridPagesTakesOnlyTheDocumentsOwnRuns(t *testing.T) {
	s, doc := withDocument(t)
	var other int64
	if err := s.db.QueryRow("INSERT INTO documents (name, work, created_at) VALUES ('b', '/w/b', '2026-12-11T10:00:00Z') RETURNING id").Scan(&other); err != nil {
		t.Fatal(err)
	}
	record(t, s, other, EventsFile{}, EventsFile{ReadTo: 1}, gridLine("x", 1, 1, `{"chart_only":false,"name":"Other","hidden":false}`))
	if got, err := s.GridPages(context.Background(), doc); err != nil || len(got) != 0 {
		t.Errorf("GridPages = %+v, %v; want none", got, err)
	}
}

func TestGridPagesOfADocumentWithoutRunsIsEmpty(t *testing.T) {
	s, doc := withDocument(t)
	if got, err := s.GridPages(context.Background(), doc); err != nil || got == nil || len(got) != 0 {
		t.Errorf("GridPages = %#v, %v; want an empty list", got, err)
	}
}

func TestGridPagesOfNoSuchDocument(t *testing.T) {
	s, doc := withDocument(t)
	if _, err := s.GridPages(context.Background(), doc+1); !errors.Is(err, ErrNoDocument) {
		t.Errorf("GridPages = %v, want ErrNoDocument", err)
	}
}

func TestGridPagesReportsALineWithoutItsFacts(t *testing.T) {
	for _, facts := range []string{`{}`, `{"name":"a","chart_only":false}`, `{"name":"a","hidden":false}`, `{"name":1,"hidden":false,"chart_only":false}`, `{"name":null,"hidden":false,"chart_only":false}`} {
		s, doc := withDocument(t)
		record(t, s, doc, EventsFile{}, EventsFile{ReadTo: 1}, gridLine("a", 1, 1, facts))
		if _, err := s.GridPages(context.Background(), doc); err == nil {
			t.Errorf("GridPages with facts %s succeeded, want an error", facts)
		}
	}
}
