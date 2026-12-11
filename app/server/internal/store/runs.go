package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// stored is how the database keeps a time: UTC to the millisecond, text that sorts as time does.
const stored = "2006-01-02T15:04:05.000Z07:00"

// A Kind is what happened in a run.
type Kind string

const (
	EventStart  Kind = "start"
	EventPage   Kind = "page"
	EventDone   Kind = "done"
	EventFailed Kind = "failed"
)

// An Event is one thing that happened in a run of a docslice command over a document's WORK folder.
type Event struct {
	Run   string
	Cmd   string
	Kind  Kind
	At    time.Time
	Page  int             // the page an EventPage is about
	Pages []int           // the pages an EventStart says the run is on; nil when it has no pages, [] when it names none
	Facts json.RawMessage // what else is known of it: a JSON object
	Error string          // why an EventFailed run failed
}

// EventsFile is how far a document's WORK/events.jsonl has been read in. The zero value is a file not read yet.
type EventsFile struct {
	ReadTo  int64  // bytes read in, up to the end of a whole line
	Head    string // SHA-256 of the file's first line, hex; "" until a whole line is read
	Skipped int    // lines up to ReadTo that were not read in
}

// EventsFile returns how far document doc's events.jsonl has been read in.
func (s *Store) EventsFile(ctx context.Context, doc int64) (EventsFile, error) {
	var f EventsFile
	err := s.db.QueryRowContext(ctx, "SELECT read_to, head, skipped FROM event_files WHERE document_id = ?", doc).
		Scan(&f.ReadTo, &f.Head, &f.Skipped)
	if errors.Is(err, sql.ErrNoRows) {
		return EventsFile{}, nil
	}
	if err != nil {
		return EventsFile{}, fmt.Errorf("read how far document %d's events were read: %w", doc, err)
	}
	return f, nil
}

// ReadIn records events read from document doc's events.jsonl, and that the file is now read to now, provided it was
// still read to was. It reports false, writing nothing, when another reader moved the file's record first. An event
// already read in changes nothing: a run is known by its id, an EventPage by its run and page, the first EventStart of
// a run counts, and so does the first EventDone or EventFailed.
func (s *Store) ReadIn(ctx context.Context, doc int64, was, now EventsFile, events []Event) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("start reading in document %d's events: %w", doc, err)
	}
	defer tx.Rollback()
	current := EventsFile{}
	err = tx.QueryRowContext(ctx, "SELECT read_to, head, skipped FROM event_files WHERE document_id = ?", doc).
		Scan(&current.ReadTo, &current.Head, &current.Skipped)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, fmt.Errorf("read how far document %d's events were read: %w", doc, err)
	}
	if current != was {
		return false, nil
	}
	for _, e := range events {
		if err := readIn(ctx, tx, doc, e); err != nil {
			return false, fmt.Errorf("read in run %s of document %d: %w", e.Run, doc, err)
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO event_files (document_id, read_to, head, skipped) VALUES (?, ?, ?, ?)
		ON CONFLICT (document_id) DO UPDATE SET read_to = excluded.read_to, head = excluded.head, skipped = excluded.skipped`,
		doc, now.ReadTo, now.Head, now.Skipped)
	if err != nil {
		return false, fmt.Errorf("record how far document %d's events were read: %w", doc, err)
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit document %d's events: %w", doc, err)
	}
	return true, nil
}

func readIn(ctx context.Context, tx *sql.Tx, doc int64, e Event) error {
	at := e.At.UTC().Format(stored)
	var run int64
	err := tx.QueryRowContext(ctx, `INSERT INTO runs (document_id, run, cmd, first_at, last_at) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (document_id, run) DO UPDATE SET first_at = min(first_at, excluded.first_at), last_at = max(last_at, excluded.last_at)
		RETURNING id`, doc, e.Run, e.Cmd, at, at).Scan(&run)
	if err != nil {
		return err
	}
	switch e.Kind {
	case EventStart:
		var pages any
		if e.Pages != nil {
			b, err := json.Marshal(e.Pages)
			if err != nil {
				panic(fmt.Sprintf("store: a list of ints could not be written as JSON: %v", err))
			}
			pages = string(b)
		}
		_, err = tx.ExecContext(ctx, "UPDATE runs SET pages = CASE WHEN start IS NULL THEN ? ELSE pages END, start = coalesce(start, ?) WHERE id = ?",
			pages, string(e.Facts), run)
	case EventPage:
		_, err = tx.ExecContext(ctx, "INSERT INTO run_pages (run_id, page, at, facts) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING",
			run, e.Page, at, string(e.Facts))
	case EventDone:
		_, err = tx.ExecContext(ctx, "UPDATE runs SET outcome = 'done', ended_at = ?, done = ? WHERE id = ? AND outcome IS NULL",
			at, string(e.Facts), run)
	case EventFailed:
		_, err = tx.ExecContext(ctx, "UPDATE runs SET outcome = 'failed', ended_at = ?, error = ? WHERE id = ? AND outcome IS NULL",
			at, e.Error, run)
	default:
		panic(fmt.Sprintf("store: an event of kind %q was given; ReadIn takes only the four Kinds", e.Kind))
	}
	return err
}

// A State is where a run, or a document's runs, stand.
type State string

const (
	None    State = "none" // a document no run was read for
	Running State = "running"
	Done    State = "done"
	Failed  State = "failed"
)

// A Run is one run of a docslice command over a document's WORK folder, as far as its lines were read in.
type Run struct {
	Run       string
	Cmd       string
	State     State     // Running, Done or Failed
	StartedAt time.Time // the time of its earliest line read
	LastAt    time.Time // the time of its latest line read
	EndedAt   time.Time // zero while running
	Error     string    // what a failed run printed on stderr
	Pages     []int     // the pages its first EventStart said it is on; nil when that had no pages
	PagesDone []int     // the pages of its EventPages, in order
}

// Progress is where a document's runs stand.
type Progress struct {
	State   State // the newest run's, or None
	Running int
	Done    int
	Failed  int
	Skipped int   // lines of its events.jsonl that were not read in
	Runs    []Run // the newest RecentRuns, newest first
}

// RecentRuns is how many runs Progress lists.
const RecentRuns = 20

// ErrNoDocument is returned for a document the database doesn't hold.
var ErrNoDocument = errors.New("no such document")

// Progress returns where document doc's runs stand, or ErrNoDocument.
func (s *Store) Progress(ctx context.Context, doc int64) (Progress, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Progress{}, fmt.Errorf("start reading document %d's progress: %w", doc, err)
	}
	defer tx.Rollback()
	p := Progress{State: None, Runs: []Run{}}
	var known bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM documents WHERE id = ?)", doc).Scan(&known); err != nil {
		return Progress{}, fmt.Errorf("look up document %d: %w", doc, err)
	}
	if !known {
		return Progress{}, ErrNoDocument
	}
	err = tx.QueryRowContext(ctx, `SELECT coalesce(sum(outcome IS NULL), 0), coalesce(sum(outcome = 'done'), 0),
		coalesce(sum(outcome = 'failed'), 0), (SELECT coalesce(max(skipped), 0) FROM event_files WHERE document_id = ?)
		FROM runs WHERE document_id = ?`, doc, doc).Scan(&p.Running, &p.Done, &p.Failed, &p.Skipped)
	if err != nil {
		return Progress{}, fmt.Errorf("count document %d's runs: %w", doc, err)
	}

	const recent = "SELECT id FROM runs WHERE document_id = ? ORDER BY first_at DESC, id DESC LIMIT ?"
	rows, err := tx.QueryContext(ctx, `SELECT id, run, cmd, first_at, last_at, pages, outcome, ended_at, error FROM runs
		WHERE id IN (`+recent+`) ORDER BY first_at DESC, id DESC`, doc, RecentRuns)
	if err != nil {
		return Progress{}, fmt.Errorf("list document %d's runs: %w", doc, err)
	}
	defer rows.Close()
	ids := map[int64]int{}
	for rows.Next() {
		var id int64
		var r Run
		var first, last string
		var pages, outcome, ended, failure sql.NullString
		if err := rows.Scan(&id, &r.Run, &r.Cmd, &first, &last, &pages, &outcome, &ended, &failure); err != nil {
			return Progress{}, fmt.Errorf("read a run of document %d: %w", doc, err)
		}
		if r.StartedAt, err = time.Parse(stored, first); err != nil {
			return Progress{}, fmt.Errorf("run %s has a malformed first_at %q: %w", r.Run, first, err)
		}
		if r.LastAt, err = time.Parse(stored, last); err != nil {
			return Progress{}, fmt.Errorf("run %s has a malformed last_at %q: %w", r.Run, last, err)
		}
		switch outcome.String {
		case "":
			r.State = Running
		case "done":
			r.State = Done
		case "failed":
			r.State = Failed
			r.Error = failure.String
		default:
			return Progress{}, fmt.Errorf("run %s has an unknown outcome %q", r.Run, outcome.String)
		}
		if ended.Valid {
			if r.EndedAt, err = time.Parse(stored, ended.String); err != nil {
				return Progress{}, fmt.Errorf("run %s has a malformed ended_at %q: %w", r.Run, ended.String, err)
			}
		}
		if pages.Valid {
			if err := json.Unmarshal([]byte(pages.String), &r.Pages); err != nil {
				return Progress{}, fmt.Errorf("run %s has malformed pages %q: %w", r.Run, pages.String, err)
			}
			if r.Pages == nil {
				return Progress{}, fmt.Errorf("run %s has malformed pages %q: not a list", r.Run, pages.String)
			}
		}
		r.PagesDone = []int{}
		ids[id] = len(p.Runs)
		p.Runs = append(p.Runs, r)
	}
	if err := rows.Err(); err != nil {
		return Progress{}, fmt.Errorf("list document %d's runs: %w", doc, err)
	}
	rows.Close()

	pages, err := tx.QueryContext(ctx, "SELECT run_id, page FROM run_pages WHERE run_id IN ("+recent+") ORDER BY page", doc, RecentRuns)
	if err != nil {
		return Progress{}, fmt.Errorf("list the pages of document %d's runs: %w", doc, err)
	}
	defer pages.Close()
	for pages.Next() {
		var id int64
		var page int
		if err := pages.Scan(&id, &page); err != nil {
			return Progress{}, fmt.Errorf("read a page of document %d's runs: %w", doc, err)
		}
		r := &p.Runs[ids[id]]
		r.PagesDone = append(r.PagesDone, page)
	}
	if err := pages.Err(); err != nil {
		return Progress{}, fmt.Errorf("list the pages of document %d's runs: %w", doc, err)
	}
	if len(p.Runs) > 0 {
		p.State = p.Runs[0].State
	}
	return p, nil
}
