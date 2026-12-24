package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

// What the dispatcher takes from the store.
var _ interface {
	Queue(ctx context.Context, docID int64, kind JobKind, at time.Time) error
	Live(ctx context.Context) ([]Job, error)
	Queued(ctx context.Context) ([]Job, error)
	SetJob(ctx context.Context, j Job) error
} = (*Store)(nil)

var jobTime = time.Date(2026, 12, 17, 9, 0, 0, 123456789, time.UTC)

func queue(t *testing.T, s *Store, docID int64, kind JobKind, at time.Time) {
	t.Helper()
	if err := s.Queue(context.Background(), docID, kind, at); err != nil {
		t.Fatalf("Queue(%d, %s): %v", docID, kind, err)
	}
}

func queued(t *testing.T, s *Store) []Job {
	t.Helper()
	jobs, err := s.Queued(context.Background())
	if err != nil {
		t.Fatalf("Queued: %v", err)
	}
	return jobs
}

func live(t *testing.T, s *Store) []Job {
	t.Helper()
	jobs, err := s.Live(context.Background())
	if err != nil {
		t.Fatalf("Live: %v", err)
	}
	return jobs
}

func kinds(jobs []Job) []string {
	out := []string{}
	for _, j := range jobs {
		out = append(out, fmt.Sprintf("%s of %d", j.Kind, j.DocumentID))
	}
	return out
}

func TestRepliesQueuedAgainFoldIntoOneJob(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	docs := addNamed(t, s, "a.xlsx", "b.xlsx")
	queue(t, s, docs[0].ID, JobReplies, jobTime)
	queue(t, s, docs[0].ID, JobSlice, jobTime.Add(time.Second))
	queue(t, s, docs[0].ID, JobReplies, jobTime.Add(2*time.Second))
	queue(t, s, docs[1].ID, JobReplies, jobTime.Add(3*time.Second))
	got := queued(t, s)
	if len(got) != 3 || got[0].DocumentID != docs[0].ID || got[0].Kind != JobReplies || got[1].Kind != JobSlice || got[2].DocumentID != docs[1].ID {
		t.Fatalf("Queued = %v, want a's replies, a's slice, b's replies", kinds(got))
	}
	if !got[0].QueuedAt.Equal(jobTime) || got[0].State != JobQueued {
		t.Errorf("the folded job = %#v, want queued at the first time, %v", got[0], jobTime)
	}

	// Once it has left the queue, comments sent again queue a job of their own.
	got[0].State = JobStarting
	if err := s.SetJob(context.Background(), got[0]); err != nil {
		t.Fatal(err)
	}
	queue(t, s, docs[0].ID, JobReplies, jobTime.Add(4*time.Second))
	if again := queued(t, s); len(again) != 3 || again[2].DocumentID != docs[0].ID || again[2].Kind != JobReplies {
		t.Errorf("Queued after a's replies started = %v, want a's slice, b's replies, a's replies", kinds(again))
	}
}

func TestOneJobAtWorkPerDocument(t *testing.T) {
	s, ctx := open(t, filepath.Join(t.TempDir(), "app.db")), context.Background()
	docs := addNamed(t, s, "a.xlsx", "b.xlsx")
	queue(t, s, docs[0].ID, JobSlice, jobTime)
	queue(t, s, docs[0].ID, JobReplies, jobTime)
	queue(t, s, docs[1].ID, JobSlice, jobTime)
	jobs := queued(t, s)
	aSlice, aReplies, bSlice := jobs[0], jobs[1], jobs[2]

	aSlice.State = JobStarting
	if err := s.SetJob(ctx, aSlice); err != nil {
		t.Fatalf("start a's slice: %v", err)
	}
	for _, st := range []JobState{JobStarting, JobPrompted} {
		j := aReplies
		j.State = st
		if err := s.SetJob(ctx, j); err == nil {
			t.Errorf("a's replies set %s while a's slice is starting: accepted", st)
		}
	}
	bSlice.State = JobPrompted
	if err := s.SetJob(ctx, bSlice); err != nil {
		t.Errorf("b's slice prompted while a's is starting: %v", err)
	}

	aSlice.State = JobFinished
	if err := s.SetJob(ctx, aSlice); err != nil {
		t.Fatal(err)
	}
	aReplies.State = JobStarting
	if err := s.SetJob(ctx, aReplies); err != nil {
		t.Errorf("a's replies started once a's slice finished: %v", err)
	}
	if got := live(t, s); len(got) != 3 || got[0].ID != aSlice.ID || got[1].ID != aReplies.ID || got[2].ID != bSlice.ID {
		t.Errorf("Live = %#v, want a's slice, a's replies, b's slice", got)
	}
	if got := queued(t, s); len(got) != 0 {
		t.Errorf("Queued = %#v, want none", got)
	}

	for _, st := range []JobState{JobClosed, JobLost, JobSkipped} {
		aSlice.State = st
		if err := s.SetJob(ctx, aSlice); err != nil {
			t.Fatal(err)
		}
		if got := live(t, s); len(got) != 2 {
			t.Errorf("Live with a's slice %s = %#v, want it left out", st, got)
		}
	}
}

func TestJobsGoWithTheirDocument(t *testing.T) {
	s, ctx := open(t, filepath.Join(t.TempDir(), "app.db")), context.Background()
	docs := addNamed(t, s, "a.xlsx", "b.xlsx")
	for _, d := range docs {
		queue(t, s, d.ID, JobSlice, jobTime)
		queue(t, s, d.ID, JobReplies, jobTime)
	}
	jobs := queued(t, s)
	jobs[0].State = JobPrompted
	if err := s.SetJob(ctx, jobs[0]); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, docs[0].ID); err != nil {
		t.Fatal(err)
	}
	if got := live(t, s); len(got) != 0 {
		t.Errorf("Live after deleting a = %#v, want none", got)
	}
	if got := queued(t, s); len(got) != 2 || got[0].DocumentID != docs[1].ID || got[1].DocumentID != docs[1].ID {
		t.Errorf("Queued after deleting a = %v, want only b's", kinds(got))
	}
	if err := s.Queue(ctx, docs[0].ID, JobSlice, jobTime); err == nil {
		t.Error("Queue for a deleted document: accepted")
	}
}

func TestJobsSurviveReopening(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	first := open(t, path)
	doc := addNamed(t, first, "a.xlsx")[0]
	queue(t, first, doc.ID, JobSlice, jobTime)
	queue(t, first, doc.ID, JobReplies, jobTime.Add(time.Minute))
	j := queued(t, first)[0]
	j.State, j.Pane, j.Line, j.PromptSeq, j.Note = JobFinished, "p_3", "/docslice:slice /a.xlsx /w", 7, "seen blocked once"
	j.PromptedAt, j.BlockedAt = jobTime.Add(time.Second/2), jobTime.Add(time.Second)
	j.EndedAt, j.ClosedAt = jobTime.Add(2*time.Second), jobTime.Add(3*time.Second)
	if err := first.SetJob(context.Background(), j); err != nil {
		t.Fatal(err)
	}
	first.Close()

	second := open(t, path)
	if got := live(t, second); len(got) != 1 || got[0] != j {
		t.Errorf("Live after reopening = %#v, want %#v", got, j)
	}
	want := Job{ID: j.ID + 1, DocumentID: doc.ID, Kind: JobReplies, State: JobQueued, QueuedAt: jobTime.Add(time.Minute)}
	if got := queued(t, second); len(got) != 1 || got[0] != want {
		t.Errorf("Queued after reopening = %#v, want %#v", got, want)
	}
}

func TestSetJobClearsWhatIsEmpty(t *testing.T) {
	s, ctx := open(t, filepath.Join(t.TempDir(), "app.db")), context.Background()
	doc := addNamed(t, s, "a.xlsx")[0]
	queue(t, s, doc.ID, JobSlice, jobTime)
	j := queued(t, s)[0]
	j.State, j.Pane, j.PromptSeq, j.PromptedAt, j.BlockedAt = JobStarting, "p_1", 4, jobTime, jobTime
	if err := s.SetJob(ctx, j); err != nil {
		t.Fatal(err)
	}
	j.Pane, j.PromptSeq, j.PromptedAt, j.BlockedAt = "", 0, time.Time{}, time.Time{}
	if err := s.SetJob(ctx, j); err != nil {
		t.Fatal(err)
	}
	var nulls int
	if err := s.db.QueryRow("SELECT (pane IS NULL) + (prompt_seq IS NULL) + (prompted_at IS NULL) + (blocked_at IS NULL) FROM jobs WHERE id = ?", j.ID).Scan(&nulls); err != nil || nulls != 4 {
		t.Errorf("pane, prompt_seq, prompted_at, blocked_at: %d of 4 NULL, %v", nulls, err)
	}
	if got := live(t, s); len(got) != 1 || got[0] != j {
		t.Errorf("Live = %#v, want %#v", got, j)
	}
}

func TestSetJobOfNoSuchJob(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	if err := s.SetJob(context.Background(), Job{ID: 1, State: JobClosed}); !errors.Is(err, ErrNoJob) {
		t.Errorf("SetJob of no such job: %v, want ErrNoJob", err)
	}
}

func TestJobsTableKeepsItsConstraints(t *testing.T) {
	s, ctx := open(t, filepath.Join(t.TempDir(), "app.db")), context.Background()
	doc := addNamed(t, s, "a.xlsx")[0]
	if err := s.Queue(ctx, doc.ID, "draw", jobTime); err == nil {
		t.Error("Queue of an unknown kind: accepted")
	}
	queue(t, s, doc.ID, JobSlice, jobTime)
	j := queued(t, s)[0]
	j.State = "done"
	if err := s.SetJob(ctx, j); err == nil || errors.Is(err, ErrNoJob) {
		t.Errorf("SetJob to an unknown state: %v, want the database's refusal", err)
	}
}

func TestADocumentIsHandedWhileASliceJobOfItIsQueuedStartingOrPrompted(t *testing.T) {
	ctx := context.Background()
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	for _, c := range []struct {
		state JobState
		want  bool
	}{
		{JobQueued, true}, {JobStarting, true}, {JobPrompted, true},
		{JobFinished, false}, {JobClosed, false}, {JobLost, false}, {JobSkipped, false},
	} {
		doc := addNamed(t, s, string(c.state)+".xlsx")[0]
		queue(t, s, doc.ID, JobSlice, jobTime)
		var job Job
		for _, j := range queued(t, s) {
			if j.DocumentID == doc.ID {
				job = j
			}
		}
		job.State = c.state
		if err := s.SetJob(ctx, job); err != nil {
			t.Fatalf("SetJob %s: %v", c.state, err)
		}
		one, err := s.Document(ctx, doc.ID)
		if err != nil {
			t.Fatal(err)
		}
		all, err := s.Documents(ctx)
		if err != nil {
			t.Fatal(err)
		}
		listed := false
		for _, d := range all {
			if d.ID == doc.ID {
				listed = d.Handed
			}
		}
		marked, err := s.SetReviewed(ctx, doc.ID, false)
		if err != nil {
			t.Fatal(err)
		}
		if one.Handed != c.want || listed != c.want || marked.Handed != c.want {
			t.Errorf("a job %s: Handed %v by Document, %v by Documents, %v by SetReviewed; want %v", c.state, one.Handed, listed, marked.Handed, c.want)
		}
	}
	if doc := addNamed(t, s, "none.xlsx")[0]; doc.Handed {
		t.Errorf("a document with no job is handed")
	}
	replies := addNamed(t, s, "replies.xlsx")[0]
	queue(t, s, replies.ID, JobReplies, jobTime)
	if d, err := s.Document(ctx, replies.ID); err != nil || d.Handed {
		t.Errorf("a document with only a replies job queued: Handed %v, %v; want false", d.Handed, err)
	}
}

func TestJobsAreKeptWhenTheyMayBeATidyings(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "app.db")+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := migrate(ctx, db, migrations()[:11]); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO documents (id, name, file, work, created_at) VALUES (7, 'a', '/a', '/w', '2026-12-24T00:00:00Z');
		INSERT INTO jobs (id, document_id, kind, state, queued_at, pane, line, prompt_seq, prompted_at, blocked_at, ended_at, closed_at, note)
		VALUES (3, 7, 'replies', 'closed', '2026-12-24T01:00:00Z', 'p', 'l', 5, '2026-12-24T02:00:00Z', '2026-12-24T03:00:00Z', '2026-12-24T04:00:00Z', '2026-12-24T05:00:00Z', 'n')`); err != nil {
		t.Fatal(err)
	}
	if err := migrate(ctx, db, migrations()); err != nil {
		t.Fatal(err)
	}
	at := func(hour int) time.Time { return time.Date(2026, 12, 24, hour, 0, 0, 0, time.UTC) }
	want := Job{ID: 3, DocumentID: 7, Kind: JobReplies, State: JobClosed, QueuedAt: at(1), Pane: "p", Line: "l", PromptSeq: 5, PromptedAt: at(2), BlockedAt: at(3), EndedAt: at(4), ClosedAt: at(5), Note: "n"}
	if got, ok, err := (&Store{db: db}).Current(ctx, 7); err != nil || !ok || got != want {
		t.Errorf("the job is %+v, %v, %v; want %+v", got, ok, err, want)
	}
}
