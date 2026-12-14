// Package events reads each document's WORK/events.jsonl, which the docslice CLI appends to, into the database: only
// the lines added since the last read, and the whole file again once it is truncated or made anew.
package events

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/marromugi/docslice/app/internal/store"
)

// File is the name of the file in a WORK folder.
const File = "events.jsonl"

// Version is the only format of a line read in, written as v; lines of any other are skipped.
const Version = 1

// atLayout is how a line writes its time, at: UTC to the millisecond.
const atLayout = "2006-01-02T15:04:05.000Z"

// Read returns the events in the whole lines of the events.jsonl at path that come after was, and how far the file is
// read once they are. The file is read from its start when it is shorter than was, or its first line is not the one
// was read from. A line is counted as skipped, and not read in, when it is not a JSON object of a known v and event,
// its at is not exactly in the CLI's form, a field its event needs is missing, null or of another type, or a start's
// pages is not a list of integers. A last line not yet ended by a newline is left for a later read. A file not there
// is read as before.
func Read(path string, was store.EventsFile) ([]store.Event, store.EventsFile, error) {
	// O_NONBLOCK: a FIFO here must not hold the reader up waiting for a writer.
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, was, nil
	}
	if err != nil {
		return nil, was, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, was, fmt.Errorf("look at %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return nil, was, fmt.Errorf("%s is not a regular file", path)
	}
	size := info.Size()

	from := was
	if was.ReadTo > 0 {
		head, err := firstLine(f, size)
		if err != nil {
			return nil, was, fmt.Errorf("read %s: %w", path, err)
		}
		if size < was.ReadTo || head != was.Head {
			from = store.EventsFile{}
		}
	}
	now := from
	var read []store.Event
	lines := bufio.NewReader(io.NewSectionReader(f, from.ReadTo, size-from.ReadTo))
	for {
		line, err := lines.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, was, fmt.Errorf("read %s: %w", path, err)
		}
		if now.ReadTo == 0 {
			now.Head = hash(line)
		}
		now.ReadTo += int64(len(line))
		if e, ok := parse(line); ok {
			read = append(read, e)
		} else {
			now.Skipped++
		}
	}
	return read, now, nil
}

// firstLine returns the hash of the file's first whole line, or "" when it has none yet.
func firstLine(f *os.File, size int64) (string, error) {
	line, err := bufio.NewReader(io.NewSectionReader(f, 0, size)).ReadBytes('\n')
	if errors.Is(err, io.EOF) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return hash(line), nil
}

func hash(line []byte) string {
	sum := sha256.Sum256(line)
	return hex.EncodeToString(sum[:])
}

// common are the fields every line carries.
var common = []string{"v", "at", "run", "cmd", "event"}

// parse reads one line, reporting false for one that is not read in.
func parse(line []byte) (store.Event, bool) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(line, &fields) != nil || fields == nil {
		return store.Event{}, false
	}
	var v int
	var at, kind string
	var e store.Event
	if !field(fields, "v", &v) || v != Version || !field(fields, "at", &at) || !field(fields, "run", &e.Run) ||
		!field(fields, "cmd", &e.Cmd) || !field(fields, "event", &kind) || e.Run == "" || e.Cmd == "" {
		return store.Event{}, false
	}
	var err error
	if e.At, err = time.Parse(atLayout, at); err != nil || e.At.Format(atLayout) != at {
		return store.Event{}, false
	}
	switch e.Kind = store.Kind(kind); e.Kind {
	case store.EventDone:
	case store.EventStart:
		var pages []*int
		if _, ok := fields["pages"]; ok && !field(fields, "pages", &pages) {
			return store.Event{}, false
		}
		for _, p := range pages {
			if p == nil {
				return store.Event{}, false
			}
			e.Pages = append(e.Pages, *p)
		}
		if pages != nil && e.Pages == nil {
			e.Pages = []int{}
		}
		delete(fields, "pages") // kept as e.Pages
	case store.EventPage:
		if !field(fields, "page", &e.Page) {
			return store.Event{}, false
		}
		delete(fields, "page") // kept as e.Page
	case store.EventFailed:
		if !field(fields, "error", &e.Error) {
			return store.Event{}, false
		}
	default:
		return store.Event{}, false
	}
	for _, name := range common {
		delete(fields, name)
	}
	facts, err := json.Marshal(fields)
	if err != nil {
		panic(fmt.Sprintf("events: fields just read from JSON could not be written back: %v", err))
	}
	e.Facts = facts
	return e, true
}

// field reads fields[name] into to, reporting whether it is there, not null, and of to's type.
func field(fields map[string]json.RawMessage, name string, to any) bool {
	raw, ok := fields[name]
	return ok && string(raw) != "null" && json.Unmarshal(raw, to) == nil
}

// Records is where a Watcher finds the documents and keeps what it reads.
type Records interface {
	Documents(ctx context.Context) ([]store.Document, error)
	EventsFile(ctx context.Context, doc int64) (store.EventsFile, error)
	ReadIn(ctx context.Context, doc int64, was, now store.EventsFile, events []store.Event) (bool, error)
}

// A Watcher reads every document's events.jsonl into its records, again and again.
type Watcher struct {
	Records Records
	Every   time.Duration // the wait between two reads of every file
	failing map[int64]string
}

// Run reads at once, then once every w.Every, until ctx ends.
func (w *Watcher) Run(ctx context.Context) {
	tick := time.NewTicker(w.Every)
	defer tick.Stop()
	for {
		w.Pass(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// Pass reads every document's events.jsonl once. What fails is logged when it first fails, and again only once it
// fails in another way; the other documents are read all the same. Passes don't run side by side.
func (w *Watcher) Pass(ctx context.Context) {
	docs, err := w.Records.Documents(ctx)
	if err != nil {
		w.report(0, fmt.Errorf("list the documents to read events for: %w", err))
		return
	}
	w.report(0, nil)
	for _, d := range docs {
		w.report(d.ID, w.readIn(ctx, d))
	}
}

func (w *Watcher) readIn(ctx context.Context, d store.Document) error {
	was, err := w.Records.EventsFile(ctx, d.ID)
	if err != nil {
		return err
	}
	read, now, err := Read(filepath.Join(d.Work, File), was)
	if err != nil || now == was {
		return err
	}
	// false: another process read the file in first; the next pass starts from where it got to.
	_, err = w.Records.ReadIn(ctx, d.ID, was, now, read)
	return err
}

// report logs err for doc (0: the document list) unless it is what was logged for it last.
func (w *Watcher) report(doc int64, err error) {
	if w.failing == nil {
		w.failing = map[int64]string{}
	}
	if err == nil || errors.Is(err, context.Canceled) {
		delete(w.failing, doc)
		return
	}
	if w.failing[doc] == err.Error() {
		return
	}
	w.failing[doc] = err.Error()
	log.Print(err)
}
