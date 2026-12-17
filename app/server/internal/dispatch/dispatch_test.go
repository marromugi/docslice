package dispatch

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/marromugi/docslice/app/internal/herdr"
	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/internal/review"
)

// fakeHerdr is a herdr whose agents a test moves by hand.
type fakeHerdr struct {
	mu          sync.Mutex
	unavailable bool
	panes       int
	agents      []herdr.Agent
	fallback    map[string]bool // pane ids whose idle herdr only guessed
	workspaces  []string        // "cwd label" of each workspace created
	started     []string        // "name args" of each agent started
	prompts     []string        // "pane line" of each line sent
	closed      []string
	notes       []string
}

func (f *fakeHerdr) down() error {
	if f.unavailable {
		return fmt.Errorf("%w: dial unix: no such file", herdr.ErrUnavailable)
	}
	return nil
}

func (f *fakeHerdr) CreateWorkspace(_ context.Context, cwd, label string) (herdr.Pane, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.down(); err != nil {
		return herdr.Pane{}, err
	}
	f.panes++
	f.workspaces = append(f.workspaces, cwd+" "+label)
	return herdr.Pane{ID: fmt.Sprintf("w%d:p1", f.panes)}, nil
}

func (f *fakeHerdr) StartAgent(_ context.Context, paneID, name string, args []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.down(); err != nil {
		return err
	}
	f.started = append(f.started, name+" "+strings.Join(args, " "))
	f.agents = append(f.agents, herdr.Agent{PaneID: paneID, Name: name, Status: herdr.Unknown})
	return nil
}

func (f *fakeHerdr) Agents(context.Context) ([]herdr.Agent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.down(); err != nil {
		return nil, err
	}
	return slices.Clone(f.agents), nil
}

func (f *fakeHerdr) Explain(_ context.Context, paneID string) (herdr.Explain, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.down(); err != nil {
		return herdr.Explain{}, err
	}
	if f.fallback[paneID] {
		return herdr.Explain{FallbackReason: "default_known_agent_idle_fallback"}, nil
	}
	return herdr.Explain{Rule: "live_prompt_box"}, nil
}

func (f *fakeHerdr) Prompt(_ context.Context, paneID, text string) (herdr.Agent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.down(); err != nil {
		return herdr.Agent{}, err
	}
	i := f.find(paneID)
	if i < 0 {
		return herdr.Agent{}, herdr.ErrNoAgent
	}
	f.prompts = append(f.prompts, paneID+" "+text)
	was := f.agents[i]
	f.agents[i].Status = herdr.Working
	f.agents[i].StateChangeSeq++
	return was, nil
}

func (f *fakeHerdr) ClosePane(_ context.Context, paneID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.down(); err != nil {
		return err
	}
	f.closed = append(f.closed, paneID)
	if i := f.find(paneID); i >= 0 {
		f.agents = slices.Delete(f.agents, i, i+1)
	}
	return nil
}

func (f *fakeHerdr) Notify(_ context.Context, title, body string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.down(); err != nil {
		return err
	}
	f.notes = append(f.notes, title+": "+body)
	return nil
}

func (f *fakeHerdr) find(paneID string) int {
	return slices.IndexFunc(f.agents, func(a herdr.Agent) bool { return a.PaneID == paneID })
}

// set puts job id's agent in status, with completion as its completion_seq (0 for none yet).
func (f *fakeHerdr) set(t *testing.T, id int64, status herdr.Status, completion uint64) {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	i := slices.IndexFunc(f.agents, func(a herdr.Agent) bool { return a.Name == Name(id) })
	if i < 0 {
		t.Fatalf("no agent %s", Name(id))
	}
	a := &f.agents[i]
	if a.Status != status {
		a.StateChangeSeq++
	}
	a.Status = status
	a.CompletionSeq = nil
	if completion > 0 {
		a.CompletionSeq = &completion
	}
}

func (f *fakeHerdr) guessIdle(id int64, guessed bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, a := range f.agents {
		if a.Name == Name(id) {
			if f.fallback == nil {
				f.fallback = map[string]bool{}
			}
			f.fallback[a.PaneID] = guessed
		}
	}
}

func (f *fakeHerdr) seen() (prompts, closed, notes []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.prompts), slices.Clone(f.closed), slices.Clone(f.notes)
}

type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) pass(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

type rig struct {
	t          *testing.T
	ctx        context.Context
	store      *store.Store
	herdr      *fakeHerdr
	clock      *clock
	unanswered map[string]int
	cfg        Config
	d          *Dispatcher
}

func newRig(t *testing.T, panes int) *rig {
	t.Helper()
	ctx := context.Background()
	s, err := store.Open(ctx, filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	r := &rig{t: t, ctx: ctx, store: s, herdr: &fakeHerdr{}, clock: &clock{now: time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)},
		unanswered: map[string]int{}}
	var mu sync.Mutex
	r.cfg = Config{
		Panes:      panes,
		CloseAfter: 10 * time.Minute,
		Cwd:        "/home/me/.docslice",
		Args:       []string{"--permission-mode", "auto"},
		Unanswered: func(work string) (int, error) {
			mu.Lock()
			defer mu.Unlock()
			return r.unanswered[work], nil
		},
		Now: r.clock.Now,
	}
	r.restart()
	return r
}

// restart puts a new Dispatcher on the same store and herdr, as the server starting again does.
func (r *rig) restart() {
	r.t.Helper()
	d, err := New(r.herdr, r.store, r.cfg)
	if err != nil {
		r.t.Fatalf("New: %v", err)
	}
	r.d = d
}

// upload adds a document the app keeps a copy of, and tells the dispatcher.
func (r *rig) upload(name string) store.Document {
	r.t.Helper()
	doc, _, err := r.store.Add(r.ctx, store.NewDocument{Name: name, File: "/d/" + name, Work: "/w/" + name, SHA256: name, CreatedAt: r.clock.Now()})
	if err != nil {
		r.t.Fatalf("Add %s: %v", name, err)
	}
	if err := r.d.Uploaded(r.ctx, doc); err != nil {
		r.t.Fatalf("Uploaded %s: %v", name, err)
	}
	return doc
}

func (r *rig) step() {
	r.t.Helper()
	if err := r.d.Step(r.ctx); err != nil {
		r.t.Fatalf("Step: %v", err)
	}
}

// jobs lists every job not queued or in a pane too, by how the test sees them: "kind of document: state".
func (r *rig) jobs() []string {
	r.t.Helper()
	live, err := r.store.Live(r.ctx)
	if err != nil {
		r.t.Fatalf("Live: %v", err)
	}
	queued, err := r.store.Queued(r.ctx)
	if err != nil {
		r.t.Fatalf("Queued: %v", err)
	}
	out := []string{}
	for _, j := range slices.Concat(live, queued) {
		out = append(out, fmt.Sprintf("%d %s %s", j.ID, j.Kind, j.State))
	}
	slices.Sort(out)
	return out
}

func (r *rig) job(id int64) store.Job {
	r.t.Helper()
	live, err := r.store.Live(r.ctx)
	if err != nil {
		r.t.Fatalf("Live: %v", err)
	}
	i := slices.IndexFunc(live, func(j store.Job) bool { return j.ID == id })
	if i < 0 {
		r.t.Fatalf("job %d holds no pane; jobs: %v", id, r.jobs())
	}
	return live[i]
}

func want(t *testing.T, what string, got, wanted []string) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(wanted) {
		t.Errorf("%s = %q, want %q", what, got, wanted)
	}
}

// prompted takes job id from started to prompted: its pane comes up waiting at a prompt box.
func (r *rig) prompted(id int64) {
	r.t.Helper()
	r.herdr.set(r.t, id, herdr.Idle, 0)
	r.step()
	if j := r.job(id); j.State != store.JobPrompted {
		r.t.Fatalf("job %d is %s, want prompted", id, j.State)
	}
}

// finished takes a prompted job id to finished: its pane completes and waits again.
func (r *rig) finished(id int64) {
	r.t.Helper()
	r.herdr.set(r.t, id, herdr.Done, 7)
	r.step()
	if j := r.job(id); j.State != store.JobFinished {
		r.t.Fatalf("job %d is %s, want finished", id, j.State)
	}
}

func TestTwoUploadsStartTwoPanesAndAreSentTheirLineOnlyWhenReallyWaiting(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.upload("b b.xlsx")
	r.step()

	want(t, "workspaces", r.herdr.workspaces, []string{"/home/me/.docslice a.xlsx", "/home/me/.docslice b b.xlsx"})
	want(t, "agents started", r.herdr.started, []string{"docslice-1 --permission-mode auto", "docslice-2 --permission-mode auto"})
	want(t, "jobs", r.jobs(), []string{"1 slice starting", "2 slice starting"})
	if p, _, _ := r.herdr.seen(); len(p) != 0 {
		t.Fatalf("lines sent before any pane waited: %q", p)
	}

	r.herdr.set(t, 1, herdr.Idle, 0)
	r.herdr.set(t, 2, herdr.Done, 0)
	r.step()
	p, _, _ := r.herdr.seen()
	want(t, "lines sent", p, []string{"w1:p1 /docslice:slice /d/a.xlsx /w/a.xlsx", "w2:p1 /docslice:slice '/d/b b.xlsx' '/w/b b.xlsx'"})
	want(t, "jobs", r.jobs(), []string{"1 slice prompted", "2 slice prompted"})
}

func TestAnIdleHerdrOnlyGuessedIsNotSentTheLine(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.step()
	r.herdr.set(t, 1, herdr.Idle, 0)
	r.herdr.guessIdle(1, true)
	r.step()
	r.step()
	if p, _, _ := r.herdr.seen(); len(p) != 0 {
		t.Fatalf("line sent to a pane herdr guessed idle: %q", p)
	}
	r.herdr.guessIdle(1, false)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice prompted"})
}

func TestOnePaneMakesTheSecondWaitAndClosesTheFirstOnceFinished(t *testing.T) {
	r := newRig(t, 1)
	r.upload("a.xlsx")
	r.upload("b.xlsx")
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice starting", "2 slice queued"})
	r.prompted(1)
	want(t, "jobs", r.jobs(), []string{"1 slice prompted", "2 slice queued"})

	r.herdr.set(t, 1, herdr.Done, 7)
	r.step() // finishes it and closes it early, the limit reached, to make room
	_, closed, _ := r.herdr.seen()
	want(t, "panes closed", closed, []string{"w1:p1"})
	want(t, "jobs", r.jobs(), []string{"2 slice starting"})
}

func TestAReplyDuringARunWaitsAndThenRuns(t *testing.T) {
	r := newRig(t, 10)
	doc := r.upload("a.xlsx")
	r.step()
	r.prompted(1)

	r.unanswered[doc.Work] = 2
	if err := r.d.BeforeSend(r.ctx, doc); err != nil {
		t.Fatalf("BeforeSend: %v", err)
	}
	if err := r.d.Sent(r.ctx, doc); err != nil {
		t.Fatalf("Sent: %v", err)
	}
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice prompted", "2 replies queued"})

	r.herdr.set(t, 1, herdr.Done, 7)
	r.step() // finishes it, and the reply takes the document's place in a pane of its own
	_, closed, _ := r.herdr.seen()
	want(t, "panes closed", closed, []string{"w1:p1"})
	want(t, "jobs", r.jobs(), []string{"2 replies starting"})
	r.prompted(2)
	p, _, _ := r.herdr.seen()
	want(t, "lines sent", p, []string{"w1:p1 /docslice:slice /d/a.xlsx /w/a.xlsx", "w2:p1 /docslice:slice /d/a.xlsx /w/a.xlsx"})
}

func TestAReplyWithNothingUnansweredIsSkipped(t *testing.T) {
	r := newRig(t, 10)
	doc := r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	r.finished(1)
	if err := r.d.Sent(r.ctx, doc); err != nil {
		t.Fatalf("Sent: %v", err)
	}
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice finished"})
	if got := len(r.herdr.started); got != 1 {
		t.Errorf("%d agents started, want only the slicing's", got)
	}
}

func TestABlockedPaneIsToldOnceAndIsNotFinished(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.step()
	r.herdr.set(t, 1, herdr.Blocked, 0) // as Claude asks whether to trust the folder
	r.step()
	r.step()
	p, _, notes := r.herdr.seen()
	if len(p) != 0 {
		t.Errorf("lines sent to a blocked pane: %q", p)
	}
	if len(notes) != 1 || !strings.Contains(notes[0], "docslice-1") || !strings.Contains(notes[0], "a.xlsx") {
		t.Fatalf("notifications = %q, want one naming the pane and the document", notes)
	}
	if r.job(1).BlockedAt.IsZero() {
		t.Error("the job does not record when it was found blocked")
	}

	r.prompted(1)
	r.herdr.set(t, 1, herdr.Blocked, 7) // a completion beyond the prompt, but asking again
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice prompted"})
	if _, _, notes := r.herdr.seen(); len(notes) != 1 {
		t.Errorf("notifications = %q, want still the one", notes)
	}
}

func TestAVanishedPaneMakesItsJobLost(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.upload("b.xlsx")
	r.step()
	r.prompted(1)
	r.prompted(2)
	r.finished(2)
	r.herdr.ClosePane(r.ctx, "w1:p1")
	r.herdr.ClosePane(r.ctx, "w2:p1")
	r.step()
	want(t, "jobs", r.jobs(), []string{})
	_, _, notes := r.herdr.seen()
	if len(notes) != 1 || !strings.Contains(notes[0], "docslice-1") {
		t.Fatalf("notifications = %q, want one for the job at work, none for the finished one", notes)
	}
	if got := len(r.herdr.started); got != 2 {
		t.Errorf("%d agents started, want the lost job not started again", got)
	}
}

func TestAJobFinishesOnlyOnACompletionAfterItsLine(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.upload("b.xlsx")
	r.step()
	r.prompted(1) // completion_seq still null when the line went
	r.herdr.set(t, 2, herdr.Done, 3)
	r.step() // the line went after completion 3
	if got := r.job(2).PromptSeq; got != 3 {
		t.Fatalf("job 2's PromptSeq = %d, want the completion it was sent after, 3", got)
	}

	r.herdr.set(t, 1, herdr.Idle, 0)
	r.herdr.set(t, 2, herdr.Idle, 3)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice prompted", "2 slice prompted"})

	r.herdr.set(t, 1, herdr.Idle, 1)
	r.herdr.set(t, 2, herdr.Done, 4)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice finished", "2 slice finished"})
}

func TestAFinishedPaneClosesAfterWaitingCloseAfter(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	r.finished(1)

	r.clock.pass(9 * time.Minute)
	r.step()
	r.herdr.set(t, 1, herdr.Working, 7) // the person used the pane: its wait starts again
	r.step()
	r.herdr.set(t, 1, herdr.Idle, 8)
	r.step()
	r.clock.pass(9 * time.Minute)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice finished"})

	r.clock.pass(time.Minute)
	r.step()
	_, closed, _ := r.herdr.seen()
	want(t, "panes closed", closed, []string{"w1:p1"})
	want(t, "jobs", r.jobs(), []string{})
}

func TestARestartCarriesOnWithAPromptedJob(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.step()
	r.prompted(1)

	r.restart()
	r.herdr.mu.Lock()
	r.herdr.agents[0].PaneID = "w9:p1" // herdr numbers its panes again when it restarts
	r.herdr.mu.Unlock()
	r.herdr.set(t, 1, herdr.Done, 2)
	r.step()
	j := r.job(1)
	if j.State != store.JobFinished || j.Pane != "w9:p1" {
		t.Fatalf("job 1 is %s in %s, want finished in w9:p1", j.State, j.Pane)
	}
	if got := len(r.herdr.started); got != 1 {
		t.Errorf("%d agents started, want the one", got)
	}
}

func TestBeforeSendClosesThatDocumentsFinishedPane(t *testing.T) {
	r := newRig(t, 10)
	a := r.upload("a.xlsx")
	r.upload("b.xlsx")
	r.step()
	r.prompted(1)
	r.prompted(2)
	r.finished(1)
	r.finished(2)
	if err := r.d.BeforeSend(r.ctx, a); err != nil {
		t.Fatalf("BeforeSend: %v", err)
	}
	_, closed, _ := r.herdr.seen()
	want(t, "panes closed", closed, []string{"w1:p1"})
	want(t, "jobs", r.jobs(), []string{"2 slice finished"})
}

func TestNothingIsQueuedOrMovedWhileHerdrIsAway(t *testing.T) {
	r := newRig(t, 10)
	r.herdr.unavailable = true
	doc := r.upload("a.xlsx")
	if err := r.d.Sent(r.ctx, doc); err != nil {
		t.Fatalf("Sent: %v", err)
	}
	if err := r.d.BeforeSend(r.ctx, doc); err != nil {
		t.Fatalf("BeforeSend: %v", err)
	}
	r.step()
	want(t, "jobs", r.jobs(), []string{})
}

func TestADocumentTheAppKeepsNoCopyOfIsNotQueued(t *testing.T) {
	r := newRig(t, 10)
	doc, _, err := r.store.Register(r.ctx, "/mine/a.xlsx", "/mine/work", r.clock.Now())
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := r.d.Uploaded(r.ctx, doc); err != nil {
		t.Fatalf("Uploaded: %v", err)
	}
	r.unanswered[doc.Work] = 1
	if err := r.d.Sent(r.ctx, doc); err != nil {
		t.Fatalf("Sent: %v", err)
	}
	r.step()
	want(t, "jobs", r.jobs(), []string{})
}

func TestAPaneStartedButNotRecordedIsTakenUp(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.herdr.CreateWorkspace(r.ctx, "/home/me/.docslice", "a.xlsx")
	r.herdr.StartAgent(r.ctx, "w1:p1", Name(1), nil)
	r.step()
	j := r.job(1)
	if j.State != store.JobStarting || j.Pane != "w1:p1" || r.herdr.panes != 1 {
		t.Fatalf("job 1 is %s in %q with %d panes made, want starting in the pane already there", j.State, j.Pane, r.herdr.panes)
	}
}

func TestNewRefusesAConfigWithNoRoom(t *testing.T) {
	r := newRig(t, 10)
	for _, c := range []Config{
		{Panes: 0, Unanswered: r.cfg.Unanswered, Now: r.cfg.Now},
		{Panes: 1, CloseAfter: -time.Second, Unanswered: r.cfg.Unanswered, Now: r.cfg.Now},
		{Panes: 1, Now: r.cfg.Now},
		{Panes: 1, Unanswered: r.cfg.Unanswered},
	} {
		if _, err := New(r.herdr, r.store, c); err == nil {
			t.Errorf("New(%+v) took it", c)
		}
	}
}

func TestStepPassesOnAnErrorFromHerdr(t *testing.T) {
	r := newRig(t, 10)
	broken := errors.New("herdr agent.list: reading the answer: EOF")
	d, err := New(failingAgents{r.herdr, broken}, r.store, r.cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := d.Step(r.ctx); !errors.Is(err, broken) {
		t.Errorf("Step = %v, want %v", err, broken)
	}
}

type failingAgents struct {
	*fakeHerdr
	err error
}

func (f failingAgents) Agents(context.Context) ([]herdr.Agent, error) { return nil, f.err }

// The cases of the screen's sliceCommand test, app/screen/src/lib/documents/sliceCommand/sliceCommand.test.ts.
func TestLineQuotesAsTheScreensSliceCommand(t *testing.T) {
	if got := Line("/d/doc-1/book.xlsx", "/d/doc-1/work"); got != "/docslice:slice /d/doc-1/book.xlsx /d/doc-1/work" {
		t.Errorf("paths that need no quoting: %s", got)
	}
	for _, c := range []struct{ what, path, quoted string }{
		{"a space", "/Users/me/Library/Application Support/docslice/documents/doc-1/book.xlsx", "'/Users/me/Library/Application Support/docslice/documents/doc-1/book.xlsx'"},
		{"letters past ASCII", "/d/doc-1/売上 表.xlsx", "'/d/doc-1/売上 表.xlsx'"},
		{"a single quote", "/d/doc-1/it's.xlsx", `'/d/doc-1/it'\''s.xlsx'`},
		{"a dollar sign", "/d/doc-1/$HOME.xlsx", "'/d/doc-1/$HOME.xlsx'"},
	} {
		if got, w := Line(c.path, "/d/doc-1/work"), "/docslice:slice "+c.quoted+" /d/doc-1/work"; got != w {
			t.Errorf("a path with %s: %s, want %s", c.what, got, w)
		}
	}
}

func TestUnansweredCountsTheCommentsSentAndNotAnswered(t *testing.T) {
	w := review.Work(t.TempDir())
	if n, err := Unanswered(string(w)); err != nil || n != 0 {
		t.Fatalf("a WORK folder not opened yet: %d %v, want 0", n, err)
	}
	if err := w.Keep([]review.Page{{N: 1, Width: 200, Height: 100}}); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(w.Dir(1), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(w.Document(1), []byte("# 題\n\n- 増やす\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	v, err := w.View(1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := review.Take(w.Document(1), v.Mark, []review.Comment{{Said: "日付が無い"}, {Said: "題が短い"}}); err != nil {
		t.Fatal(err)
	}
	if n, err := Unanswered(string(w)); err != nil || n != 0 {
		t.Fatalf("drafts only: %d %v, want 0", n, err)
	}
	if _, err := w.Send(); err != nil {
		t.Fatal(err)
	}
	if n, err := Unanswered(string(w)); err != nil || n != 2 {
		t.Errorf("two sent: %d %v, want 2", n, err)
	}
}

func TestRunStartsAJobRightAfterItIsQueued(t *testing.T) {
	r := newRig(t, 10)
	ctx, stop := context.WithCancel(r.ctx)
	ran := make(chan struct{})
	go func() {
		r.d.Run(ctx)
		close(ran)
	}()
	r.upload("a.xlsx")
	deadline := time.Now().Add(Poll / 2)
	for {
		r.herdr.mu.Lock()
		started := len(r.herdr.started)
		r.herdr.mu.Unlock()
		if started == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("no pane started within %v of the upload", Poll/2)
		}
		time.Sleep(10 * time.Millisecond)
	}
	stop()
	<-ran
}
