package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestCurrentPrefersTheJobAtWorkThenTheQueuedThenTheLast(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	docs := addNamed(t, s, "a.xlsx", "b.xlsx")
	ctx := context.Background()
	want := func(doc int64, id int64) {
		t.Helper()
		j, ok, err := s.Current(ctx, doc)
		if err != nil || ok != (id != 0) || j.ID != id {
			t.Errorf("Current(%d) is job %d, %v, %v, want job %d", doc, j.ID, ok, err, id)
		}
	}
	set := func(j Job, state JobState) {
		t.Helper()
		j.State = state
		if err := s.SetJob(ctx, j); err != nil {
			t.Fatalf("SetJob: %v", err)
		}
	}
	a := docs[0].ID
	want(a, 0)
	queue(t, s, a, JobSlice, jobTime)
	first := queued(t, s)[0]
	set(first, JobClosed)
	queue(t, s, a, JobSlice, jobTime)
	second := queued(t, s)[0]
	set(second, JobSkipped)
	want(a, second.ID) // the last one
	queue(t, s, a, JobSlice, jobTime)
	third := queued(t, s)[0]
	set(second, JobLost)
	want(a, third.ID) // the queued one
	set(first, JobStarting)
	want(a, first.ID) // the one at work, though older
	set(first, JobPrompted)
	want(a, first.ID)
	want(docs[1].ID, 0) // another document's jobs are its own
}
