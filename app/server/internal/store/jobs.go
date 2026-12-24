package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// A JobKind is the work a job hands to a Claude Code pane.
type JobKind string

const (
	JobSlice   JobKind = "slice"   // slice a document just added
	JobReplies JobKind = "replies" // answer the comments sent on a document
	JobTidy    JobKind = "tidy"    // make a tidying's proposals, or what was taken of them
)

// A JobState is where a job is on its way through herdr.
type JobState string

const (
	JobQueued   JobState = "queued"
	JobStarting JobState = "starting" // its pane is being started
	JobPrompted JobState = "prompted" // its line was sent to the pane
	JobFinished JobState = "finished" // the pane is done; still open
	JobClosed   JobState = "closed"
	JobLost     JobState = "lost"    // its pane went away before it finished
	JobSkipped  JobState = "skipped" // nothing was left to do when its turn came
)

// A Job is one piece of work for a document, or for a tidying, handed to a pane of its own. The other one's ID is 0. The text fields are empty, PromptSeq 0, and
// the times zero until set.
type Job struct {
	ID         int64
	DocumentID int64
	TidyID     int64
	Kind       JobKind
	State      JobState
	QueuedAt   time.Time
	Pane       string
	Line       string
	PromptSeq  int64
	PromptedAt time.Time
	BlockedAt  time.Time
	EndedAt    time.Time
	ClosedAt   time.Time
	Note       string
}

// ErrNoJob is returned for a job the database doesn't hold.
var ErrNoJob = errors.New("no such job")

const jobColumns = "id, coalesce(document_id, 0), coalesce(tidy_id, 0), kind, state, queued_at, coalesce(pane, ''), coalesce(line, ''), coalesce(prompt_seq, 0), " +
	"coalesce(prompted_at, ''), coalesce(blocked_at, ''), coalesce(ended_at, ''), coalesce(closed_at, ''), coalesce(note, '')"

// Queue queues a job of kind for document docID, unless one of that kind is queued for it already.
func (s *Store) Queue(ctx context.Context, docID int64, kind JobKind, at time.Time) error {
	if _, err := s.db.ExecContext(ctx,
		"INSERT INTO jobs (document_id, kind, state, queued_at) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING",
		docID, kind, JobQueued, formatTime(at)); err != nil {
		return fmt.Errorf("queue a %s job for document %d: %w", kind, docID, err)
	}
	return nil
}

// QueueTidy queues a job for tidying id, unless one is queued for it already.
func (s *Store) QueueTidy(ctx context.Context, id int64, at time.Time) error {
	if _, err := s.db.ExecContext(ctx,
		"INSERT INTO jobs (tidy_id, kind, state, queued_at) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING",
		id, JobTidy, JobQueued, formatTime(at)); err != nil {
		return fmt.Errorf("queue a job for tidying %d: %w", id, err)
	}
	return nil
}

// Live lists the jobs that have a pane, starting, prompted, or finished, the oldest first.
func (s *Store) Live(ctx context.Context) ([]Job, error) {
	return s.jobs(ctx, "live", JobStarting, JobPrompted, JobFinished)
}

// Queued lists the queued jobs, the oldest first.
func (s *Store) Queued(ctx context.Context) ([]Job, error) {
	return s.jobs(ctx, "queued", JobQueued)
}

// Current is the job that says where document docID stands with herdr: the one starting or prompted, else the queued
// one, else the last one queued. ok is false when the document never had a job.
func (s *Store) Current(ctx context.Context, docID int64) (j Job, ok bool, err error) {
	return s.current(ctx, "document", docID)
}

// CurrentTidy is Current for tidying id.
func (s *Store) CurrentTidy(ctx context.Context, id int64) (j Job, ok bool, err error) {
	return s.current(ctx, "tidy", id)
}

// current is Current for the document or the tidy with id, as of says.
func (s *Store) current(ctx context.Context, of string, id int64) (j Job, ok bool, err error) {
	j, err = scanJob(s.db.QueryRowContext(ctx, "SELECT "+jobColumns+" FROM jobs WHERE "+of+`_id = ?
		ORDER BY CASE WHEN state IN (?, ?) THEN 0 WHEN state = ? THEN 1 ELSE 2 END, id DESC LIMIT 1`,
		id, JobStarting, JobPrompted, JobQueued))
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, false, nil
	}
	if err != nil {
		return Job{}, false, fmt.Errorf("find the job of %s %d: %w", of, id, err)
	}
	return j, true, nil
}

func (s *Store) jobs(ctx context.Context, what string, states ...JobState) ([]Job, error) {
	args := make([]any, len(states))
	for i, st := range states {
		args[i] = st
	}
	marks := strings.TrimSuffix(strings.Repeat("?, ", len(states)), ", ")
	rows, err := s.db.QueryContext(ctx, "SELECT "+jobColumns+" FROM jobs WHERE state IN ("+marks+") ORDER BY id", args...)
	if err != nil {
		return nil, fmt.Errorf("list %s jobs: %w", what, err)
	}
	defer rows.Close()
	jobs := []Job{}
	for rows.Next() {
		j, err := scanJob(rows)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list %s jobs: %w", what, err)
	}
	return jobs, nil
}

// SetJob writes j's state and what goes with it over job j.ID; its document, kind, and QueuedAt stay as queued.
// ErrNoJob when there is none. A second job starting or prompted for one document is refused.
func (s *Store) SetJob(ctx context.Context, j Job) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE jobs SET state = ?, pane = nullif(?, ''), line = nullif(?, ''), prompt_seq = nullif(?, 0),
		prompted_at = nullif(?, ''), blocked_at = nullif(?, ''), ended_at = nullif(?, ''), closed_at = nullif(?, ''), note = nullif(?, '') WHERE id = ?`,
		j.State, j.Pane, j.Line, j.PromptSeq, optionalTime(j.PromptedAt), optionalTime(j.BlockedAt), optionalTime(j.EndedAt), optionalTime(j.ClosedAt), j.Note, j.ID)
	if err != nil {
		return fmt.Errorf("set job %d %s: %w", j.ID, j.State, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("set job %d %s: %w", j.ID, j.State, err)
	}
	if n == 0 {
		return ErrNoJob
	}
	return nil
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

// optionalTime is "" for the zero time, which the database holds as NULL.
func optionalTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return formatTime(t)
}

func scanJob(row interface{ Scan(...any) error }) (Job, error) {
	var j Job
	var queued, prompted, blocked, ended, closed string
	if err := row.Scan(&j.ID, &j.DocumentID, &j.TidyID, &j.Kind, &j.State, &queued, &j.Pane, &j.Line, &j.PromptSeq,
		&prompted, &blocked, &ended, &closed, &j.Note); err != nil {
		return Job{}, fmt.Errorf("read a job row: %w", err)
	}
	var err error
	if j.QueuedAt, err = time.Parse(time.RFC3339Nano, queued); err != nil {
		return Job{}, fmt.Errorf("job %d has a malformed queued_at %q: %w", j.ID, queued, err)
	}
	for _, f := range []struct {
		name string
		text string
		to   *time.Time
	}{{"prompted_at", prompted, &j.PromptedAt}, {"blocked_at", blocked, &j.BlockedAt}, {"ended_at", ended, &j.EndedAt}, {"closed_at", closed, &j.ClosedAt}} {
		if f.text == "" {
			continue
		}
		t, err := time.Parse(time.RFC3339Nano, f.text)
		if err != nil {
			return Job{}, fmt.Errorf("job %d has a malformed %s %q: %w", j.ID, f.name, f.text, err)
		}
		*f.to = t
	}
	return j, nil
}
