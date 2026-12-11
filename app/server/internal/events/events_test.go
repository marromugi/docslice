package events

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/marromugi/docslice/app/internal/store"
)

// line is a line as the CLI writes it, for run r at second s of a fixed minute.
func line(r, cmd, event string, s int, facts string) string {
	l := fmt.Sprintf(`{"v":1,"at":"2026-12-11T10:18:%02d.120Z","run":%q,"cmd":%q,"event":%q`, s, r, cmd, event)
	if facts != "" {
		l += "," + facts
	}
	return l + "}\n"
}

func write(t *testing.T, path string, lines ...string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(strings.Join(lines, "")), 0o644); err != nil {
		t.Fatal(err)
	}
}

func appendTo(t *testing.T, path string, lines ...string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(strings.Join(lines, "")); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string, was store.EventsFile) ([]store.Event, store.EventsFile) {
	t.Helper()
	events, now, err := Read(path, was)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	return events, now
}

// runs returns "run event" for each event, in order.
func runs(events []store.Event) []string {
	out := []string{}
	for _, e := range events {
		out = append(out, e.Run+" "+string(e.Kind))
	}
	return out
}

func size(t *testing.T, path string) int64 {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Size()
}

func TestReadReadsEachLineOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), File)
	write(t, path, line("a", "grid", "start", 1, `"pages":[1,2],"left_out":[]`), line("a", "grid", "page", 2, `"page":1`), line("a", "grid", "done", 3, ""))

	events, now := read(t, path, store.EventsFile{})
	if got, want := runs(events), []string{"a start", "a page", "a done"}; !slices.Equal(got, want) {
		t.Errorf("first read = %v, want %v", got, want)
	}
	if now.ReadTo != size(t, path) || now.Head == "" || now.Skipped != 0 {
		t.Errorf("after the first read: %+v, want read to %d, a head, nothing skipped", now, size(t, path))
	}
	again, then := read(t, path, now)
	if len(again) != 0 || then != now {
		t.Errorf("second read = %v, %+v; want nothing new and %+v", runs(again), then, now)
	}
}

func TestReadReadsOnlyTheLinesAddedSince(t *testing.T) {
	path := filepath.Join(t.TempDir(), File)
	first, second := line("a", "build", "start", 1, `"pages":[1]`), line("a", "build", "page", 2, `"page":1`)
	write(t, path, first, second)
	_, was := read(t, path, store.EventsFile{})

	// The second line is overwritten in place with another of the same length: a reader that went over the read
	// lines again would read it.
	other := line("b", "build", "page", 2, `"page":9`)
	if len(other) != len(second) {
		t.Fatalf("test lines differ in length: %d, %d", len(other), len(second))
	}
	write(t, path, first, other)
	appendTo(t, path, line("a", "build", "done", 3, ""))

	events, now := read(t, path, was)
	if got, want := runs(events), []string{"a done"}; !slices.Equal(got, want) {
		t.Errorf("read = %v, want only the added line %v", got, want)
	}
	if now.ReadTo != size(t, path) || now.Head != was.Head {
		t.Errorf("after: %+v, want read to %d with the head kept", now, size(t, path))
	}
}

func TestReadLeavesALineNotYetEnded(t *testing.T) {
	path := filepath.Join(t.TempDir(), File)
	start := line("a", "document", "start", 1, "")
	done := line("a", "document", "done", 2, `"pages":3`)
	write(t, path, start, done[:20])

	events, now := read(t, path, store.EventsFile{})
	if got, want := runs(events), []string{"a start"}; !slices.Equal(got, want) || now.ReadTo != int64(len(start)) || now.Skipped != 0 {
		t.Errorf("read = %v, %+v; want only the ended line, read to %d", got, now, len(start))
	}
	appendTo(t, path, done[20:])
	events, now = read(t, path, now)
	if got, want := runs(events), []string{"a done"}; !slices.Equal(got, want) || now.ReadTo != size(t, path) {
		t.Errorf("once ended: %v, %+v; want %v, read to %d", got, now, want, size(t, path))
	}
}

func TestReadReadsATruncatedFileFromTheStart(t *testing.T) {
	path := filepath.Join(t.TempDir(), File)
	first := line("a", "grid", "start", 1, `"pages":[1]`)
	write(t, path, first, "broken\n", line("a", "grid", "done", 2, ""))
	_, was := read(t, path, store.EventsFile{})

	// Shorter than was read, its first line the same.
	write(t, path, first)
	events, now := read(t, path, was)
	if got, want := runs(events), []string{"a start"}; !slices.Equal(got, want) {
		t.Errorf("read = %v, want %v", got, want)
	}
	if want := (store.EventsFile{ReadTo: int64(len(first)), Head: was.Head}); now != want {
		t.Errorf("after: %+v, want %+v (the skipped count starts again too)", now, want)
	}
}

func TestReadReadsARecreatedFileFromTheStart(t *testing.T) {
	path := filepath.Join(t.TempDir(), File)
	write(t, path, line("a", "grid", "start", 1, `"pages":[1]`))
	_, was := read(t, path, store.EventsFile{})

	// Made anew and already longer than was read.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	write(t, path, line("b", "build", "start", 5, `"pages":[1]`), line("b", "build", "done", 6, ""))
	events, now := read(t, path, was)
	if got, want := runs(events), []string{"b start", "b done"}; !slices.Equal(got, want) {
		t.Errorf("read = %v, want %v", got, want)
	}
	if now.ReadTo != size(t, path) || now.Head == was.Head {
		t.Errorf("after: %+v, want read to %d with the new file's head", now, size(t, path))
	}
}

func TestReadStartsAgainWhenTheFirstLineIsNotYetEnded(t *testing.T) {
	path := filepath.Join(t.TempDir(), File)
	write(t, path, line("a", "grid", "start", 1, ""), line("a", "grid", "done", 2, ""))
	_, was := read(t, path, store.EventsFile{})

	// Made anew, longer than was read, its first line not yet ended.
	write(t, path, `{"v":1,"at":"2026-12-11T10:18:05.120Z","run":"c","cmd":"grid","event":"start","pages":[1,2,3,4,5,6,7,8,9,10,11,12,13]`)
	events, now := read(t, path, was)
	if len(events) != 0 || now != (store.EventsFile{}) {
		t.Errorf("read = %v, %+v; want nothing read and the record back at the start", runs(events), now)
	}
}

func TestReadSkipsLinesItCannotReadAndGoesOn(t *testing.T) {
	path := filepath.Join(t.TempDir(), File)
	skipped := []string{
		strings.Replace(line("x", "grid", "start", 1, ""), `"v":1`, `"v":2`, 1),
		strings.Replace(line("x", "grid", "start", 1, ""), `"v":1`, `"v":"1"`, 1),
		strings.Replace(line("x", "grid", "start", 1, ""), `"v":1,`, ``, 1),
		"not json\n",
		"\n",
		"[1,2]\n",
		"null\n",
		`{"v":1,"at":"2026-12-11T10:18:01.120Z","run":"x","cmd":"grid","event":"start"` + "\n",
		strings.Replace(line("x", "grid", "start", 1, ""), `"run":"x",`, ``, 1),
		strings.Replace(line("x", "grid", "start", 1, ""), `"run":"x"`, `"run":""`, 1),
		strings.Replace(line("x", "grid", "start", 1, ""), `"cmd":"grid",`, ``, 1),
		strings.Replace(line("x", "grid", "start", 1, ""), `2026-12-11T10:18:01.120Z`, `yesterday`, 1),
		strings.Replace(line("x", "grid", "start", 1, ""), `"cmd":"grid"`, `"cmd":""`, 1),
		strings.Replace(line("x", "grid", "start", 1, ""), `10:18:01.120Z`, `10:18:01Z`, 1),
		strings.Replace(line("x", "grid", "start", 1, ""), `10:18:01.120Z`, `10:18:01.120000Z`, 1),
		strings.Replace(line("x", "grid", "start", 1, ""), `10:18:01.120Z`, `19:18:01.120+09:00`, 1),
		line("x", "grid", "start", 1, `"pages":"all"`),
		line("x", "grid", "start", 1, `"pages":[1.5]`),
		line("x", "grid", "start", 1, `"pages":[99999999999999999999]`),
		line("x", "grid", "start", 1, `"pages":null,"pages":{"a":1}`),
		line("x", "grid", "paused", 1, ""),
		line("x", "grid", "page", 1, ""),
		line("x", "grid", "page", 1, `"page":"1"`),
		line("x", "grid", "failed", 1, ""),
	}
	lines := append([]string{line("a", "grid", "start", 1, `"pages":[1]`)}, skipped...)
	lines = append(lines, line("a", "grid", "failed", 2, `"error":"open book.xlsx: no such file"`))
	write(t, path, lines...)

	events, now := read(t, path, store.EventsFile{})
	if got, want := runs(events), []string{"a start", "a failed"}; !slices.Equal(got, want) {
		t.Errorf("read = %v, want %v", got, want)
	}
	if now.Skipped != len(skipped) || now.ReadTo != size(t, path) {
		t.Errorf("after: %+v, want %d skipped and read to the end (%d)", now, len(skipped), size(t, path))
	}
	if len(events) == 2 && events[1].Error != "open book.xlsx: no such file" {
		t.Errorf("failed line's error = %q", events[1].Error)
	}
}

func TestReadKeepsALinesOwnFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), File)
	write(t, path, line("a", "build", "page", 7, `"page":2,"chart_only":false,"report":{"areas":3,"doubts":[]}`))
	events, _ := read(t, path, store.EventsFile{})
	if len(events) != 1 {
		t.Fatalf("read %d events, want 1", len(events))
	}
	e := events[0]
	at := time.Date(2026, 12, 11, 10, 18, 7, 120e6, time.UTC)
	if e.Run != "a" || e.Cmd != "build" || e.Kind != store.EventPage || e.Page != 2 || !e.At.Equal(at) {
		t.Errorf("event = %+v", e)
	}
	var facts map[string]any
	if err := json.Unmarshal(e.Facts, &facts); err != nil {
		t.Fatalf("facts %s: %v", e.Facts, err)
	}
	for _, name := range common {
		if _, ok := facts[name]; ok {
			t.Errorf("facts hold the common field %q: %s", name, e.Facts)
		}
	}
	if string(e.Facts) != `{"chart_only":false,"page":2,"report":{"areas":3,"doubts":[]}}` {
		t.Errorf("facts = %s", e.Facts)
	}
}

func TestReadOfAFileNotThereReadsNothing(t *testing.T) {
	was := store.EventsFile{ReadTo: 10, Head: "h", Skipped: 1}
	events, now, err := Read(filepath.Join(t.TempDir(), File), was)
	if err != nil || len(events) != 0 || now != was {
		t.Errorf("Read = %v, %+v, %v; want nothing, %+v, no error", events, now, err, was)
	}
}

func TestReadRefusesWhatIsNotARegularFile(t *testing.T) {
	dir := t.TempDir()
	fifo := filepath.Join(dir, "fifo")
	if err := syscall.Mkfifo(fifo, 0o644); err != nil {
		t.Skipf("no FIFO here: %v", err)
	}
	folder := filepath.Join(dir, "folder")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{fifo, folder} {
		done := make(chan error, 1)
		go func() { _, _, err := Read(path, store.EventsFile{}); done <- err }()
		select {
		case err := <-done:
			if err == nil || !strings.Contains(err.Error(), "not a regular file") {
				t.Errorf("Read(%s) = %v, want it refused as not a regular file", path, err)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("Read(%s) is still waiting", path)
		}
	}
}

// records opens a fresh database holding one document whose WORK folder is work.
func records(t *testing.T, work string) (*store.Store, int64) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "app.db")
	st, err := store.Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var id int64
	err = db.QueryRow("INSERT INTO documents (name, work, created_at) VALUES ('book.xlsx', ?, '2026-12-11T10:00:00Z') RETURNING id", work).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return st, id
}

func progress(t *testing.T, st *store.Store, doc int64) store.Progress {
	t.Helper()
	p, err := st.Progress(context.Background(), doc)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAPassReadsEachLineInOnce(t *testing.T) {
	work := t.TempDir()
	st, doc := records(t, work)
	path := filepath.Join(work, File)
	start, page := line("a", "build", "start", 1, `"pages":[1,2]`), line("a", "build", "page", 2, `"page":1`)
	write(t, path, start, page)
	w := &Watcher{Records: st}
	w.Pass(context.Background())
	w.Pass(context.Background())
	if p := progress(t, st, doc); p.Running != 1 || len(p.Runs) != 1 || !slices.Equal(p.Runs[0].PagesDone, []int{1}) {
		t.Fatalf("after two passes: %+v, want one running run with page 1 done", p)
	}

	// Made anew with the same lines after a new first one: read from the start, nothing doubles.
	write(t, path, line("b", "document", "start", 9, ""), start, page, line("a", "build", "page", 3, `"page":2`), line("a", "build", "done", 4, ""))
	w.Pass(context.Background())
	p := progress(t, st, doc)
	if p.Running != 1 || p.Done != 1 || len(p.Runs) != 2 {
		t.Fatalf("after the file was made anew: %+v, want runs a (done) and b (running)", p)
	}
	a := p.Runs[1]
	if a.Run != "a" || a.State != store.Done || !slices.Equal(a.PagesDone, []int{1, 2}) || !slices.Equal(a.Pages, []int{1, 2}) {
		t.Errorf("run a = %+v, want done with pages 1 and 2", a)
	}
	if was, _ := st.EventsFile(context.Background(), doc); was.ReadTo != size(t, path) {
		t.Errorf("read to %d, want %d", was.ReadTo, size(t, path))
	}
}

func TestAPassGoesOnPastADocumentItCannotRead(t *testing.T) {
	broken, work := t.TempDir(), t.TempDir()
	st, doc := records(t, work)
	if err := os.Mkdir(filepath.Join(broken, File), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(work, File), line("a", "grid", "start", 1, ""))
	(&Watcher{Records: twoDocuments{st, broken}}).Pass(context.Background())
	if p := progress(t, st, doc); p.Running != 1 {
		t.Errorf("progress = %+v, want the readable document's run read in", p)
	}
}

// twoDocuments lists, before the store's own documents, one at work that the store does not hold.
type twoDocuments struct {
	*store.Store
	work string
}

func (d twoDocuments) Documents(ctx context.Context) ([]store.Document, error) {
	docs, err := d.Store.Documents(ctx)
	return append([]store.Document{{ID: 999, Name: "broken", Work: d.work}}, docs...), err
}
