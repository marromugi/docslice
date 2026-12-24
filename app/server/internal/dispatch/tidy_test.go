package dispatch

import (
	"testing"
	"time"

	"github.com/marromugi/docslice/app/internal/herdr"
	"github.com/marromugi/docslice/app/internal/store"
)

// tidy starts a tidying of docs filed in folder, and tells the dispatcher.
func (r *rig) tidy(folder string, docs ...store.Document) int64 {
	r.t.Helper()
	var ids []int64
	for _, d := range docs {
		if _, err := r.store.SetReviewed(r.ctx, d.ID, true); err != nil {
			r.t.Fatal(err)
		}
		ids = append(ids, d.ID)
	}
	t, err := r.store.StartTidy(r.ctx, folder, ids, "", store.Haiku, r.clock.Now())
	if err != nil {
		r.t.Fatalf("StartTidy: %v", err)
	}
	r.hand(t.ID)
	return t.ID
}

func (r *rig) hand(id int64) {
	r.t.Helper()
	if queued, err := r.d.Tidy(r.ctx, id); err != nil || !queued {
		r.t.Fatalf("Tidy = %v, %v; want it queued", queued, err)
	}
}

// write records one page changed.
func (r *rig) write(id int64) {
	r.t.Helper()
	if _, err := r.store.Written(r.ctx, id, []store.TidyPage{{Page: 1, What: "見出しにした"}}, nil, r.clock.Now()); err != nil {
		r.t.Fatalf("Written: %v", err)
	}
}

func (r *rig) take(id int64) {
	r.t.Helper()
	if _, err := r.store.AnswerTidy(r.ctx, id, []store.Answer{{N: 1, Answer: store.AnswerChange, Said: "直して"}}, r.clock.Now()); err != nil {
		r.t.Fatalf("AnswerTidy: %v", err)
	}
	r.hand(id)
}

func (r *rig) pane(id int64, state PaneState) {
	r.t.Helper()
	if h, err := r.d.TidyHandoff(r.ctx, id); err != nil || h.State != state {
		r.t.Errorf("TidyHandoff = %v, %v; want %s", h, err, state)
	}
}

func TestATidyingGetsAPaneForItsCleanCopyAndAnotherForWhatWasAsked(t *testing.T) {
	r := newRig(t, 3)
	a, b := r.add("a.xlsx"), r.add("b.xlsx")
	id := r.tidy("帳票", a, b)
	r.pane(id, PaneQueued)
	r.step()
	want(t, "workspaces", r.herdr.workspaces, []string{"/w|帳票（tidy）"})
	r.prompted(1)
	want(t, "prompts", r.herdr.prompts, []string{"w1:p1 /docslice:tidy --id 1"})
	r.pane(id, PaneWorking)

	r.clock.pass(time.Minute)
	r.herdr.set(t, 1, herdr.Idle, 7) // its tidiers are still writing
	r.step()
	want(t, "jobs with nothing written", r.jobs(), []string{"1 tidy prompted"})
	r.write(id)
	// answered before the dispatcher saw the first pane end: that is no reason to wait for it
	r.clock.pass(time.Second)
	r.take(id)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 tidy closed", "2 tidy starting"})
	want(t, "closed", r.herdr.closed, []string{"w1:p1"})
	r.clock.pass(time.Second)
	r.prompted(2)
	r.herdr.set(t, 2, herdr.Idle, 7)
	r.step()
	want(t, "jobs while it is being made", r.jobs(), []string{"1 tidy closed", "2 tidy prompted"})
	r.clock.pass(time.Second)
	if _, err := r.store.TidyResult(r.ctx, id, 1, "made", "", nil, r.clock.Now()); err != nil {
		t.Fatal(err)
	}
	r.step()
	want(t, "jobs once made", r.jobs(), []string{"1 tidy closed", "2 tidy finished"})
	r.pane(id, PaneEnded)
}

func TestATidyingAndAJobOnOneOfItsDocumentsWaitForEachOther(t *testing.T) {
	r := newRig(t, 5)
	a, b, c := r.upload("a.xlsx"), r.add("b.xlsx"), r.upload("c.xlsx")
	r.step()
	id := r.tidy("帳票", a, b)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice starting", "2 slice starting", "3 tidy queued"})
	r.prompted(1)
	r.finished(1)
	want(t, "once a is sliced", r.jobs(), []string{"1 slice finished", "2 slice starting", "3 tidy starting"})

	r.send(b, 1)
	r.send(c, 1) // not in the tidying: waits only for its own slicing
	r.prompted(3)
	r.prompted(2)
	r.herdr.set(t, 2, herdr.Done, 7)
	r.step()
	want(t, "with comments on b and c", r.jobs(), []string{"1 slice finished", "2 slice closed", "3 tidy prompted", "4 replies queued", "5 replies starting"})
	r.clock.pass(time.Second)
	r.write(id)
	r.finished(3)
	want(t, "once the proposals are made", r.jobs(), []string{"1 slice finished", "2 slice closed", "3 tidy finished", "4 replies starting", "5 replies starting"})
}

func TestAFinishedTidyPaneThePersonPutToWorkIsWaitedFor(t *testing.T) {
	for _, status := range []herdr.Status{herdr.Working, herdr.Blocked} {
		t.Run(string(status), func(t *testing.T) { waitsForFinishedTidyPane(t, status) })
	}
}

func waitsForFinishedTidyPane(t *testing.T, status herdr.Status) {
	r := newRig(t, 5)
	a := r.add("a.xlsx")
	id := r.tidy("", a)
	r.step()
	want(t, "workspaces", r.herdr.workspaces, []string{"/w|a.xlsx（tidy）"})
	r.prompted(1)
	r.write(id)
	r.finished(1)
	r.herdr.set(t, 1, status, 0)
	r.send(a, 1)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 tidy finished", "2 replies queued"})
	r.herdr.set(t, 1, herdr.Idle, 9)
	r.step()
	want(t, "jobs once it waits", r.jobs(), []string{"1 tidy finished", "2 replies starting"})
}

func TestATidyingWithNothingLeftToDoIsSkipped(t *testing.T) {
	r := newRig(t, 5)
	a, b := r.add("a.xlsx"), r.add("b.xlsx")
	dropped := r.tidy("", a)
	if err := r.store.DropTidy(r.ctx, dropped, r.clock.Now()); err != nil {
		t.Fatal(err)
	}
	r.tidy("", b)
	if err := r.store.Delete(r.ctx, b.ID); err != nil {
		t.Fatal(err)
	}
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 tidy skipped", "2 tidy skipped"})
	want(t, "workspaces", r.herdr.workspaces, nil)
}

func TestALostTidyingIsToldOfByItsFolder(t *testing.T) {
	r := newRig(t, 5)
	id := r.tidy("帳票", r.add("a.xlsx"))
	r.step()
	r.prompted(1)
	r.herdr.vanish(1)
	r.step()
	r.pane(id, PaneLost)
	want(t, "notes", r.herdr.notes, []string{"docslice lost a pane: The Claude Code pane docslice-1 working on 帳票 went away before it finished. It is not started again."})
}

func TestATidyingsPaneMayWriteInEveryWorkFolder(t *testing.T) {
	r := newRig(t, 5)
	r.cfg.Cwd = "/w/a.xlsx"
	r.restart()
	r.tidy("帳票", r.add("a.xlsx"), r.add("b.xlsx"), r.add("c.xlsx"))
	r.step()
	want(t, "started", r.herdr.started, []string{"docslice-1 --permission-mode auto --add-dir /w/b.xlsx --add-dir /w/c.xlsx"})
}

func TestNoTidyingIsQueuedWhileHerdrIsAway(t *testing.T) {
	r := newRig(t, 5)
	r.herdr.away(true)
	if takes, err := r.d.Takes(r.ctx); takes || err != nil {
		t.Errorf("Takes = %v, %v; want false", takes, err)
	}
	if queued, err := r.d.Tidy(r.ctx, 1); queued || err != nil {
		t.Errorf("Tidy = %v, %v; want nothing queued", queued, err)
	}
	want(t, "jobs", r.jobs(), []string{})
}

func TestAPaneWhoseTidyingWasGivenUpClosesSoTheNextStarts(t *testing.T) {
	r := newRig(t, 5)
	a := r.add("a.xlsx")
	r.tidy("", a)
	r.step()
	r.tidy("", a) // started again while the first one's pane starts
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 tidy closed", "2 tidy starting"})
	r.prompted(2)
	if err := r.store.DropTidy(r.ctx, 2, r.clock.Now()); err != nil { // given up while it works
		t.Fatal(err)
	}
	r.send(a, 1)
	r.step()
	want(t, "jobs once given up", r.jobs(), []string{"1 tidy closed", "2 tidy closed", "3 replies starting"})
	want(t, "closed", r.herdr.closed, []string{"w1:p1", "w2:p1"})
	want(t, "prompts", r.herdr.prompts, []string{"w2:p1 /docslice:tidy --id 2"})
}

func TestAPaneIsNotSentATidyingThatWaitsForThePerson(t *testing.T) {
	r := newRig(t, 5)
	id := r.tidy("", r.add("a.xlsx"))
	r.step()
	r.write(id) // by hand, while the pane starts
	r.herdr.set(t, 1, herdr.Idle, 0)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 tidy closed"})
	want(t, "prompts", r.herdr.prompts, nil)
	r.take(id)
	r.step()
	want(t, "jobs once taken", r.jobs(), []string{"1 tidy closed", "2 tidy starting"})
}

func TestALaterJobDoesNotOvertakeATidyingThatWaits(t *testing.T) {
	r := newRig(t, 5)
	a, b := r.add("a.xlsx"), r.upload("b.xlsx")
	r.step()
	r.tidy("帳票", a, b)
	r.send(a, 1)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice starting", "2 tidy queued", "3 replies queued"})
	r.prompted(1)
	r.finished(1)
	want(t, "jobs once b is sliced", r.jobs(), []string{"1 slice finished", "2 tidy starting", "3 replies queued"})
}

func TestAPaneThePersonPutToWorkIsNotClosedToMakeRoom(t *testing.T) {
	for _, status := range []herdr.Status{herdr.Working, herdr.Blocked} {
		r := newRig(t, 1)
		a := r.add("a.xlsx")
		id := r.tidy("", a)
		r.step()
		r.prompted(1)
		r.write(id)
		r.finished(1)
		r.herdr.set(t, 1, status, 0)
		r.upload("b.xlsx")
		r.send(a, 1)
		r.step()
		want(t, "jobs", r.jobs(), []string{"1 tidy finished", "2 slice queued", "3 replies queued"})
	}
}

func TestATidyingsLinesNameTheDatabaseThatHoldsIt(t *testing.T) {
	for _, c := range []struct{ got, want string }{
		{TidyLine("", "帳票 A", " ", store.Haiku), "/docslice:tidy '帳票 A'"},
		{TidyLine("/d/my app.db", "/w/a", "it's", store.Sonnet), `/docslice:tidy --db '/d/my app.db' --model sonnet /w/a 'it'\''s'`},
		{TidyOnLine("", 4), "/docslice:tidy --id 4"},
		{TidyOnLine("/d/app.db", 4), "/docslice:tidy --db /d/app.db --id 4"},
	} {
		if c.got != c.want {
			t.Errorf("the line is %s, want %s", c.got, c.want)
		}
	}
}

func TestAPaneWhoseShellIsNotUpYetIsTriedOnceMore(t *testing.T) {
	r := newRig(t, 5)
	r.herdr.failing("StartAgent", &herdr.Error{Code: "agent_pane_busy", Message: "not an available shell"})
	r.tidy("", r.add("a.xlsx"))
	if err := r.d.Step(r.ctx); err == nil {
		t.Error("Step: no error; want the refusal passed on")
	}
	want(t, "jobs", r.jobs(), []string{"1 tidy queued"})
	r.herdr.failing("StartAgent", nil)
	r.step()
	want(t, "jobs once it is up", r.jobs(), []string{"1 tidy starting"})
}

func TestATidyingAnsweredInItsOwnPaneIsWaitedForThoughThePaneIsIdle(t *testing.T) {
	r := newRig(t, 5)
	a := r.add("a.xlsx")
	id := r.tidy("", a)
	r.step()
	r.prompted(1)
	r.write(id)
	r.finished(1)
	if _, err := r.store.AnswerTidy(r.ctx, id, []store.Answer{{N: 1, Answer: store.AnswerChange, Said: "直して"}}, r.clock.Now()); err != nil {
		t.Fatalf("AnswerTidy: %v", err)
	}
	r.send(a, 1)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 tidy finished", "2 replies queued"})
	r.hand(id) // handed on after all: the replies, queued first, go first
	r.step()
	want(t, "jobs once handed on", r.jobs(), []string{"1 tidy finished", "2 replies starting", "3 tidy queued"})
}
