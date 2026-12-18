package dispatch

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/marromugi/docslice/app/internal/herdr"
	"github.com/marromugi/docslice/app/internal/store"
)

// fakeHerdr is a herdr whose agents a test moves by hand.
type fakeHerdr struct {
	mu          sync.Mutex
	unavailable bool
	fail        map[string]error // method name to the error it answers
	closeFail   map[string]error // pane id to the error closing it answers
	goneAt      string           // the method at whose call herdr goes away
	notified    int              // notification.show calls, answered or not
	promptLost  bool             // the next line sent reaches the pane, but its answer is lost
	panes       int
	listed      int // agent.list calls answered
	agents      []herdr.Agent
	fallback    map[string]bool // pane ids whose idle herdr only guessed
	workspaces  []string        // "cwd|label" of each workspace created
	started     []string        // "name args" of each agent started
	prompts     []string        // "pane line" of each line sent
	closed      []string
	notes       []string
}

func (f *fakeHerdr) refuse(method string) error {
	if method == f.goneAt {
		f.unavailable = true
	}
	if f.unavailable {
		return fmt.Errorf("%w: dial unix: no such file", herdr.ErrUnavailable)
	}
	return f.fail[method]
}

func (f *fakeHerdr) CreateWorkspace(_ context.Context, cwd, label string) (herdr.Pane, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.refuse("CreateWorkspace"); err != nil {
		return herdr.Pane{}, err
	}
	f.panes++
	f.workspaces = append(f.workspaces, cwd+"|"+label)
	return herdr.Pane{ID: fmt.Sprintf("w%d:p1", f.panes)}, nil
}

func (f *fakeHerdr) StartAgent(_ context.Context, paneID, name string, args []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.refuse("StartAgent"); err != nil {
		return err
	}
	f.started = append(f.started, name+" "+strings.Join(args, " "))
	f.agents = append(f.agents, herdr.Agent{PaneID: paneID, Name: name, Status: herdr.Unknown})
	return nil
}

// Agents and Prompt answer a context already done with its error, as the client does before it dials.
func (f *fakeHerdr) Agents(ctx context.Context) ([]herdr.Agent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := f.refuse("Agents"); err != nil {
		return nil, err
	}
	f.listed++
	return slices.Clone(f.agents), nil
}

func (f *fakeHerdr) Explain(_ context.Context, paneID string) (herdr.Explain, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.refuse("Explain"); err != nil {
		return herdr.Explain{}, err
	}
	if f.fallback[paneID] {
		return herdr.Explain{FallbackReason: "default_known_agent_idle_fallback"}, nil
	}
	return herdr.Explain{Rule: "live_prompt_box"}, nil
}

func (f *fakeHerdr) Prompt(ctx context.Context, paneID, text string) (herdr.Agent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return herdr.Agent{}, err
	}
	if err := f.refuse("Prompt"); err != nil {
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
	f.agents[i].CompletionSeq = nil
	if f.promptLost {
		f.promptLost = false
		return herdr.Agent{}, errors.New("herdr agent.prompt: reading the answer: EOF")
	}
	return was, nil
}

func (f *fakeHerdr) ClosePane(_ context.Context, paneID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.refuse("ClosePane"); err != nil {
		return err
	}
	if err := f.closeFail[paneID]; err != nil {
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
	f.notified++
	if err := f.refuse("Notify"); err != nil {
		return err
	}
	f.notes = append(f.notes, title+": "+body)
	return nil
}

func (f *fakeHerdr) find(paneID string) int {
	return slices.IndexFunc(f.agents, func(a herdr.Agent) bool { return a.PaneID == paneID })
}

// set puts job id's agent in status, with completion as its completion_seq (0 for none).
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

// vanish takes job id's pane away, as a person closing it does.
func (f *fakeHerdr) vanish(id int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.agents = slices.DeleteFunc(f.agents, func(a herdr.Agent) bool { return a.Name == Name(id) })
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

func (f *fakeHerdr) failing(method string, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail == nil {
		f.fail = map[string]error{}
	}
	f.fail[method] = err
}

func (f *fakeHerdr) away(away bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.unavailable = away
}

func (f *fakeHerdr) seen() (prompts, closed, notes []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.prompts), slices.Clone(f.closed), slices.Clone(f.notes)
}

// failingJobs is the store, with the methods named in fail answering that error, and set called with each job it
// stores.
type failingJobs struct {
	*store.Store
	fail map[string]error
	set  func(store.Job)
}

func (f failingJobs) Queue(ctx context.Context, docID int64, kind store.JobKind, at time.Time) error {
	if err := f.fail["Queue"]; err != nil {
		return err
	}
	return f.Store.Queue(ctx, docID, kind, at)
}

func (f failingJobs) Live(ctx context.Context) ([]store.Job, error) {
	if err := f.fail["Live"]; err != nil {
		return nil, err
	}
	return f.Store.Live(ctx)
}

func (f failingJobs) Queued(ctx context.Context) ([]store.Job, error) {
	if err := f.fail["Queued"]; err != nil {
		return nil, err
	}
	return f.Store.Queued(ctx)
}

func (f failingJobs) SetJob(ctx context.Context, j store.Job) error {
	if err := f.fail["SetJob"]; err != nil {
		return err
	}
	if err := f.fail["SetJob "+string(j.State)]; err != nil {
		return err
	}
	if err := f.Store.SetJob(ctx, j); err != nil {
		return err
	}
	f.set(j)
	return nil
}

func (f failingJobs) Document(ctx context.Context, id int64) (store.Document, error) {
	if err := f.fail["Document"]; err != nil {
		return store.Document{}, err
	}
	return f.Store.Document(ctx, id)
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
	path       string
	store      *store.Store
	jobsFail   map[string]error
	herdr      *fakeHerdr
	clock      *clock
	unanswered map[string]int
	said       map[string]string // what Unanswered says of a WORK folder's comments besides their count
	// unended holds the WORK folders whose run has written no end; Ended reports every other run ended.
	unended  map[string]bool
	asked    []string // Ended's questions: "WORK since"
	unread   error    // Ended's error, when not nil
	cfg      Config
	d        *Dispatcher
	stored   map[int64]store.Job // each job as last stored
	afterSet func(store.Job)     // called after a job is stored
}

func newRig(t *testing.T, panes int) *rig {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "app.db")
	s, err := store.Open(ctx, path)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	r := &rig{t: t, ctx: ctx, path: path, store: s, jobsFail: map[string]error{}, herdr: &fakeHerdr{},
		clock: &clock{now: time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)}, unanswered: map[string]int{}, said: map[string]string{},
		unended: map[string]bool{}, stored: map[int64]store.Job{}}
	var mu sync.Mutex
	r.cfg = Config{
		Panes:      panes,
		CloseAfter: 10 * time.Minute,
		Cwd:        "/w",
		Args:       []string{"--permission-mode", "auto"},
		Unanswered: func(work string) (string, int, error) {
			mu.Lock()
			defer mu.Unlock()
			n := r.unanswered[work]
			return fmt.Sprintf("%s: %d %s", work, n, r.said[work]), n, nil
		},
		Ended: func(work string, since time.Time) (bool, error) {
			mu.Lock()
			defer mu.Unlock()
			r.asked = append(r.asked, work+" "+since.Format(time.TimeOnly))
			if r.unread != nil {
				return true, r.unread
			}
			return !r.unended[work], nil
		},
		Now: r.clock.Now,
	}
	r.restart()
	return r
}

// restart puts a new Dispatcher on the same store and herdr, as the server starting again does.
func (r *rig) restart() {
	r.t.Helper()
	d, err := New(r.herdr, failingJobs{r.store, r.jobsFail, func(j store.Job) {
		r.stored[j.ID] = j
		if r.afterSet != nil {
			r.afterSet(j)
		}
	}}, r.cfg)
	if err != nil {
		r.t.Fatalf("New: %v", err)
	}
	r.d = d
}

// add adds a document the app keeps a copy of.
func (r *rig) add(name string) store.Document {
	r.t.Helper()
	doc, _, err := r.store.Add(r.ctx, store.NewDocument{Name: name, File: "/d/" + name, Work: "/w/" + name, SHA256: name, CreatedAt: r.clock.Now()})
	if err != nil {
		r.t.Fatalf("Add %s: %v", name, err)
	}
	return doc
}

// upload adds a document the app keeps a copy of, and tells the dispatcher.
func (r *rig) upload(name string) store.Document {
	r.t.Helper()
	doc := r.add(name)
	if _, err := r.d.Uploaded(r.ctx, doc); err != nil {
		r.t.Fatalf("Uploaded %s: %v", name, err)
	}
	return doc
}

// send tells the dispatcher of n comments sent on doc, as the server does around writing them.
func (r *rig) send(doc store.Document, n int) {
	r.t.Helper()
	if err := r.d.BeforeSend(r.ctx, doc); err != nil {
		r.t.Fatalf("BeforeSend: %v", err)
	}
	r.unanswered[doc.Work] = n
	if _, err := r.d.Sent(r.ctx, doc); err != nil {
		r.t.Fatalf("Sent: %v", err)
	}
}

func (r *rig) step() {
	r.t.Helper()
	if err := r.d.Step(r.ctx); err != nil {
		r.t.Fatalf("Step: %v", err)
	}
}

// jobs lists every job, read from the database itself: "id kind state".
func (r *rig) jobs() []string {
	r.t.Helper()
	db, err := sql.Open("sqlite", r.path)
	if err != nil {
		r.t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query("SELECT id, kind, state FROM jobs ORDER BY id")
	if err != nil {
		r.t.Fatal(err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id int64
		var kind, state string
		if err := rows.Scan(&id, &kind, &state); err != nil {
			r.t.Fatal(err)
		}
		out = append(out, fmt.Sprintf("%d %s %s", id, kind, state))
	}
	if err := rows.Err(); err != nil {
		r.t.Fatal(err)
	}
	return out
}

func (r *rig) job(id int64) store.Job {
	r.t.Helper()
	all, err := r.store.Live(r.ctx)
	if err != nil {
		r.t.Fatalf("Live: %v", err)
	}
	queued, err := r.store.Queued(r.ctx)
	if err != nil {
		r.t.Fatalf("Queued: %v", err)
	}
	all = append(all, queued...)
	i := slices.IndexFunc(all, func(j store.Job) bool { return j.ID == id })
	if i < 0 {
		r.t.Fatalf("job %d is neither queued nor holds a pane; jobs: %v", id, r.jobs())
	}
	return all[i]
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

	want(t, "workspaces", r.herdr.workspaces, []string{"/w|a.xlsx", "/w|b b.xlsx"})
	want(t, "agents started", r.herdr.started, []string{"docslice-1 --permission-mode auto", "docslice-2 --permission-mode auto"})
	want(t, "jobs", r.jobs(), []string{"1 slice starting", "2 slice starting"})
	if j := r.job(1); j.QueuedAt != r.clock.Now() {
		t.Errorf("job 1 was queued at %v, want the clock's %v", j.QueuedAt, r.clock.Now())
	}
	r.herdr.set(t, 1, herdr.Working, 0)
	r.step()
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

func TestAWorkspaceIsLabelledWithItsDocumentAndKind(t *testing.T) {
	r := newRig(t, 10)
	doc := r.upload("売上 表.xlsx")
	r.step()
	r.prompted(1)
	r.finished(1)
	r.send(doc, 1)
	r.step()
	want(t, "workspaces", r.herdr.workspaces, []string{"/w|売上 表.xlsx", "/w|売上 表.xlsx（指摘）"})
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
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice starting", "2 slice queued"})
	r.prompted(1)
	want(t, "jobs", r.jobs(), []string{"1 slice prompted", "2 slice queued"})

	r.herdr.set(t, 1, herdr.Done, 7)
	r.step() // finishes it and closes it early, the limit reached, to make room
	_, closed, _ := r.herdr.seen()
	want(t, "panes closed", closed, []string{"w1:p1"})
	want(t, "jobs", r.jobs(), []string{"1 slice closed", "2 slice starting"})
}

func TestAtTheLimitTheOldestFinishedPaneClosesFirst(t *testing.T) {
	r := newRig(t, 3)
	r.upload("a.xlsx")
	r.upload("b.xlsx")
	r.upload("c.xlsx")
	r.step()
	for id := int64(1); id <= 3; id++ {
		r.prompted(id)
	}
	r.finished(2)
	r.clock.pass(time.Minute)
	r.finished(1)
	r.upload("d.xlsx")
	r.step()
	_, closed, _ := r.herdr.seen()
	want(t, "panes closed", closed, []string{"w2:p1"})
	want(t, "jobs", r.jobs(), []string{"1 slice finished", "2 slice closed", "3 slice prompted", "4 slice starting"})

	r.upload("e.xlsx")
	r.step()
	_, closed, _ = r.herdr.seen()
	want(t, "panes closed", closed, []string{"w2:p1", "w1:p1"})
	want(t, "jobs", r.jobs(), []string{"1 slice closed", "2 slice closed", "3 slice prompted", "4 slice starting", "5 slice starting"})
}

func TestPanesClosedToMakeRoomAreCountedOnce(t *testing.T) {
	r := newRig(t, 2)
	r.upload("a.xlsx")
	r.upload("b.xlsx")
	r.step()
	r.prompted(1)
	r.prompted(2)
	r.finished(2)
	r.upload("c.xlsx")
	r.upload("d.xlsx")
	r.step()
	_, closed, _ := r.herdr.seen()
	want(t, "panes closed", closed, []string{"w2:p1"})
	want(t, "jobs", r.jobs(), []string{"1 slice prompted", "2 slice closed", "3 slice starting", "4 slice queued"})
}

func TestAReplyDuringARunWaitsAndThenRuns(t *testing.T) {
	r := newRig(t, 10)
	doc := r.upload("a.xlsx")
	r.step()
	r.prompted(1)

	r.send(doc, 1)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice prompted", "2 replies queued"})

	r.herdr.set(t, 1, herdr.Done, 7)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice closed", "2 replies starting"})
	r.prompted(2)
	p, closed, _ := r.herdr.seen()
	want(t, "lines sent", p, []string{"w1:p1 /docslice:slice /d/a.xlsx /w/a.xlsx", "w2:p1 /docslice:slice /d/a.xlsx /w/a.xlsx"})
	want(t, "panes closed", closed, []string{"w1:p1"})
	if agents, _ := r.herdr.Agents(r.ctx); len(agents) != 1 || agents[0].PaneID != "w2:p1" {
		t.Errorf("agents = %+v, want only the replies job's pane", agents)
	}
}

func TestAReplyDuringAReplyClosesTheFirstReplysPane(t *testing.T) {
	r := newRig(t, 10)
	doc := r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	r.send(doc, 1)
	r.herdr.set(t, 1, herdr.Done, 7)
	r.step()
	r.prompted(2)
	r.send(doc, 1)
	r.herdr.set(t, 2, herdr.Done, 7)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice closed", "2 replies closed", "3 replies starting"})
	_, closed, _ := r.herdr.seen()
	want(t, "panes closed", closed, []string{"w1:p1", "w2:p1"})
}

func TestAReplySkippedAfterARunLeavesTheRunsPaneOpen(t *testing.T) {
	r := newRig(t, 10)
	doc := r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	r.send(doc, 1)
	r.unanswered[doc.Work] = 0 // answered by the slicing, which waits for comments
	r.finished(1)
	want(t, "jobs", r.jobs(), []string{"1 slice finished", "2 replies skipped"})
	if _, closed, _ := r.herdr.seen(); len(closed) != 0 {
		t.Errorf("panes closed = %q, want none", closed)
	}
}

func TestADocumentsOwnFinishedPaneMakesRoomBeforeTheOldestFinished(t *testing.T) {
	r := newRig(t, 3)
	r.upload("a.xlsx")
	b := r.upload("b.xlsx")
	r.upload("c.xlsx")
	r.step()
	for id := int64(1); id <= 3; id++ {
		r.prompted(id)
	}
	r.finished(1)
	r.send(b, 1)
	r.clock.pass(time.Minute)
	r.herdr.set(t, 2, herdr.Done, 7)
	r.step()
	_, closed, _ := r.herdr.seen()
	want(t, "panes closed", closed, []string{"w2:p1"})
	want(t, "jobs", r.jobs(), []string{"1 slice finished", "2 slice closed", "3 slice prompted", "4 replies starting"})
}

func TestARefusedCloseOfADocumentsOwnPaneKeepsItsNextJobQueued(t *testing.T) {
	r := newRig(t, 10)
	a := r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	r.send(a, 1)
	r.upload("b.xlsx")
	closeRefused := &herdr.Error{Method: "pane.close", Code: "internal"}
	r.herdr.closeFail = map[string]error{"w1:p1": closeRefused}
	r.herdr.set(t, 1, herdr.Done, 7)
	if err := r.d.Step(r.ctx); !errors.Is(err, closeRefused) {
		t.Errorf("Step = %v, want the close's refusal", err)
	}
	want(t, "jobs", r.jobs(), []string{"1 slice finished", "2 replies queued", "3 slice starting"})

	r.herdr.closeFail = nil
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice closed", "2 replies starting", "3 slice starting"})
}

func TestAReplyWithNothingUnansweredIsSkipped(t *testing.T) {
	r := newRig(t, 10)
	doc := r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	r.finished(1)
	r.send(doc, 0)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice closed", "2 replies skipped"})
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
	if got := r.job(1).BlockedAt; got != r.clock.Now() {
		t.Errorf("the job records it was found blocked at %v, want %v", got, r.clock.Now())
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
	r.upload("c.xlsx")
	r.step()
	r.prompted(2)
	r.prompted(3)
	r.finished(3)
	for id := int64(1); id <= 3; id++ {
		r.herdr.vanish(id)
	}
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice lost", "2 slice lost", "3 slice closed"})
	_, _, notes := r.herdr.seen()
	if len(notes) != 2 || !strings.Contains(notes[0], "docslice-1 working on a.xlsx") || !strings.Contains(notes[1], "docslice-2 working on b.xlsx") {
		t.Fatalf("notifications = %q, want one for each job at work naming its pane and document, none for the finished one", notes)
	}
	now := r.clock.Now()
	if j := r.stored[1]; j.EndedAt != now {
		t.Errorf("the lost job ended at %v, want %v", j.EndedAt, now)
	}
	if j := r.stored[3]; j.ClosedAt != now {
		t.Errorf("the finished job closed at %v, want %v", j.ClosedAt, now)
	}
	r.step()
	if got := len(r.herdr.started); got != 3 {
		t.Errorf("%d agents started, want the lost jobs not started again", got)
	}
}

func TestALostPaneIsToldOfOnceHerdrAnswersAgain(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	r.herdr.vanish(1)
	r.herdr.failing("Notify", fmt.Errorf("%w: refused", herdr.ErrUnavailable))
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice prompted"})
	r.herdr.failing("Notify", nil)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice lost"})
	if _, _, notes := r.herdr.seen(); len(notes) != 1 {
		t.Errorf("notifications = %q, want one", notes)
	}
}

func TestARefusedLostNoticeIsNotAskedAgainAndTheJobGoesOn(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	r.herdr.vanish(1)
	refusal := &herdr.Error{Method: "notification.show", Code: "invalid_params"}
	r.herdr.failing("Notify", refusal)
	if err := r.d.Step(r.ctx); !errors.Is(err, refusal) {
		t.Errorf("Step = %v, want the refusal", err)
	}
	want(t, "jobs", r.jobs(), []string{"1 slice lost"})
	r.step()
	if got := r.herdr.notified; got != 1 {
		t.Errorf("%d notices asked, want one", got)
	}
}

var unreadNotice = errors.New(`herdr notification.show: the result is "x", not "notification_show"`)

func TestALostNoticeWithNoAnswerReadTwiceIsGivenUp(t *testing.T) {
	r := newRig(t, 1)
	r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	r.herdr.vanish(1)
	r.herdr.failing("Notify", unreadNotice)
	r.upload("b.xlsx")
	r.d.Step(r.ctx)
	want(t, "jobs", r.jobs(), []string{"1 slice prompted", "2 slice queued"})
	r.d.Step(r.ctx)
	want(t, "jobs", r.jobs(), []string{"1 slice lost", "2 slice starting"})
}

func TestARefusedStartWhoseNoticeIsNotReadTwiceLosesItsJob(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.herdr.failing("StartAgent", &herdr.Error{Method: "agent.start", Code: "invalid_params"})
	r.herdr.failing("Notify", unreadNotice)
	for range 3 {
		r.d.Step(r.ctx)
	}
	want(t, "jobs", r.jobs(), []string{"1 slice lost"})
	if n := len(r.herdr.workspaces); n != 2 {
		t.Errorf("%d workspaces opened, want two", n)
	}
	if j := r.stored[1]; !strings.Contains(j.Note, "(invalid_params)") || j.EndedAt != r.clock.Now() {
		t.Errorf("the lost job's note %q, ended %v; want herdr's code, and now", j.Note, j.EndedAt)
	}
}

func TestALostNoticeWithNoAnswerReadIsAskedAgain(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	r.herdr.vanish(1)
	eof := errors.New("herdr notification.show: reading the answer: EOF")
	r.herdr.failing("Notify", eof)
	if err := r.d.Step(r.ctx); !errors.Is(err, eof) {
		t.Errorf("Step = %v, want the EOF", err)
	}
	want(t, "jobs", r.jobs(), []string{"1 slice prompted"})
	r.herdr.failing("Notify", nil)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice lost"})
	if _, _, notes := r.herdr.seen(); len(notes) != 1 {
		t.Errorf("notifications = %q, want one", notes)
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
	if got := r.job(1).EndedAt; got != r.clock.Now() {
		t.Errorf("job 1 ended at %v, want %v", got, r.clock.Now())
	}
}

func TestAJobStaysPromptedUntilItsRunWritesItsEnd(t *testing.T) {
	r := newRig(t, 10)
	doc := r.upload("a.xlsx")
	r.step()
	r.clock.pass(time.Minute)
	r.prompted(1)
	if got := r.job(1).PromptedAt; !got.Equal(r.clock.Now()) {
		t.Errorf("job 1 was prompted at %v, want %v", got, r.clock.Now())
	}
	r.unended[doc.Work] = true // its reviewers and join still run in the background

	r.herdr.set(t, 1, herdr.Done, 7)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice prompted"})
	want(t, "Ended asked", r.asked, []string{"/w/a.xlsx 09:01:00"})

	r.send(doc, 1)
	r.step()
	r.clock.pass(EndWait - time.Second)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice prompted", "2 replies queued"})
	if _, closed, _ := r.herdr.seen(); len(closed) != 0 {
		t.Errorf("panes closed = %q, want none while its run has not ended", closed)
	}

	r.unended[doc.Work] = false
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice closed", "2 replies starting"})
	if j := r.stored[1]; !j.EndedAt.Equal(r.clock.Now()) || j.Note != "" {
		t.Errorf("job 1 ended at %v with note %q, want now and no note", j.EndedAt, j.Note)
	}
}

func TestAPaneAtTheLimitIsNotClosedBeforeItsRunWritesItsEnd(t *testing.T) {
	r := newRig(t, 1)
	a := r.upload("a.xlsx")
	r.upload("b.xlsx")
	r.step()
	r.prompted(1)
	r.unended[a.Work] = true
	r.herdr.set(t, 1, herdr.Idle, 7)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice prompted", "2 slice queued"})
	if _, closed, _ := r.herdr.seen(); len(closed) != 0 {
		t.Errorf("panes closed = %q, want none while its run has not ended", closed)
	}

	r.unended[a.Work] = false
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice closed", "2 slice starting"})
}

func TestARunThatWritesNoEndFinishesAfterItsPaneWaitsEndWait(t *testing.T) {
	r := newRig(t, 10)
	doc := r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	r.unended[doc.Work] = true

	r.herdr.set(t, 1, herdr.Idle, 7)
	r.step()
	r.clock.pass(EndWait / 2)
	r.herdr.set(t, 1, herdr.Done, 8) // a background reviewer ended, and the pane took it up
	r.step()
	r.clock.pass(EndWait / 2)
	r.herdr.set(t, 1, herdr.Working, 8) // the pane took up the next one, and has not completed it yet
	r.step()
	r.herdr.set(t, 1, herdr.Idle, 8)
	r.step()
	r.clock.pass(EndWait - time.Second)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice prompted"})

	r.clock.pass(time.Second)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice finished"})
	j := r.job(1)
	if !j.EndedAt.Equal(r.clock.Now()) || j.Note != "its run wrote no end; finished after its pane waited 10m0s" {
		t.Errorf("job 1 ended at %v with note %q, want now and a note that its run wrote no end", j.EndedAt, j.Note)
	}
}

func TestAnEndThatCannotBeReadIsNoneAndIsPassedOn(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	r.unread = errors.New("permission denied")
	r.herdr.set(t, 1, herdr.Done, 7)
	for _, wait := range []time.Duration{0, EndWait - time.Second, time.Second} {
		r.clock.pass(wait)
		if err := r.d.Step(r.ctx); !errors.Is(err, r.unread) {
			t.Errorf("Step = %v, want Ended's error", err)
		}
		if wait != time.Second {
			want(t, "jobs", r.jobs(), []string{"1 slice prompted"})
		}
	}
	want(t, "jobs", r.jobs(), []string{"1 slice finished"})
}

func TestANewCompletionAloneStartsTheWaitForAnEndAgain(t *testing.T) {
	r := newRig(t, 10)
	doc := r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	r.unended[doc.Work] = true
	r.herdr.set(t, 1, herdr.Idle, 7)
	r.step()
	r.clock.pass(EndWait / 2)
	r.herdr.set(t, 1, herdr.Done, 8) // a turn went by between two looks
	r.step()
	r.clock.pass(EndWait / 2)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice prompted"})
}

func TestAStoreErrorWhileFinishingAsksNoEnd(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	r.asked = nil
	failed := errors.New("database is locked")
	r.jobsFail["Document"] = failed
	r.herdr.set(t, 1, herdr.Done, 7)
	if err := r.d.Step(r.ctx); !errors.Is(err, failed) {
		t.Errorf("Step = %v, want the store's error", err)
	}
	want(t, "Ended asked", r.asked, nil)
	want(t, "jobs", r.jobs(), []string{"1 slice prompted"})
}

func TestAFinishedPaneClosesAfterWaitingCloseAfter(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	r.finished(1)
	r.clock.pass(9 * time.Minute)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice finished"})
	r.clock.pass(time.Minute)
	r.step()
	_, closed, _ := r.herdr.seen()
	want(t, "panes closed", closed, []string{"w1:p1"})
	want(t, "jobs", r.jobs(), []string{"1 slice closed"})
}

func TestAFinishedPaneThePersonUsesWaitsCloseAfterFromItsLastUse(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	r.finished(1)

	r.clock.pass(9 * time.Minute)
	r.step()
	r.herdr.set(t, 1, herdr.Working, 7)
	r.step()
	r.clock.pass(2 * time.Minute)
	r.step()
	r.herdr.set(t, 1, herdr.Idle, 8)
	r.step()
	r.clock.pass(9 * time.Minute)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice finished"})

	r.clock.pass(time.Minute)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice closed"})
}

func TestARestartCarriesOnWithAPromptedJob(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.step()
	r.prompted(1)

	r.restart()
	r.herdr.set(t, 1, herdr.Done, 2)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice finished"})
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
	want(t, "jobs", r.jobs(), []string{"1 slice closed", "2 slice finished"})

	r.herdr.away(true)
	b, err := r.store.Document(r.ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.d.BeforeSend(r.ctx, b); err != nil {
		t.Errorf("BeforeSend with herdr away: %v", err)
	}
	want(t, "jobs", r.jobs(), []string{"1 slice closed", "2 slice finished"})
}

func TestUploadedAndSentSayWhetherTheyQueued(t *testing.T) {
	r := newRig(t, 10)
	kept := r.add("a.xlsx")
	mine, _, err := r.store.Register(r.ctx, "/mine/b.xlsx", "/mine/work", r.clock.Now())
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	for _, c := range []struct {
		what string
		doc  store.Document
		away bool
		want bool
	}{
		{"a document kept, herdr answering", kept, false, true},
		{"a document kept, herdr away", kept, true, false},
		{"a document not kept", mine, false, false},
	} {
		r.herdr.away(c.away)
		for name, tell := range map[string]func(context.Context, store.Document) (bool, error){"Uploaded": r.d.Uploaded, "Sent": r.d.Sent} {
			queued, err := tell(r.ctx, c.doc)
			if err != nil {
				t.Errorf("%s, %s: %v", c.what, name, err)
			}
			if queued != c.want {
				t.Errorf("%s, %s: queued %v, want %v", c.what, name, queued, c.want)
			}
		}
	}
}

func TestNothingIsQueuedOrMovedWhileHerdrIsAway(t *testing.T) {
	r := newRig(t, 10)
	r.herdr.away(true)
	doc := r.upload("a.xlsx")
	r.send(doc, 1)
	r.step()
	want(t, "jobs", r.jobs(), []string{})
}

func TestADocumentTheAppKeepsNoCopyOfIsNotQueued(t *testing.T) {
	r := newRig(t, 10)
	doc, _, err := r.store.Register(r.ctx, "/mine/a.xlsx", "/mine/work", r.clock.Now())
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if _, err := r.d.Uploaded(r.ctx, doc); err != nil {
		t.Fatalf("Uploaded: %v", err)
	}
	r.send(doc, 1)
	r.step()
	want(t, "jobs", r.jobs(), []string{})
}

func TestAPaneNoJobHoldsIsClosed(t *testing.T) {
	r := newRig(t, 10)
	a := r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	if err := r.store.Delete(r.ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	r.herdr.mu.Lock()
	r.herdr.agents = append(r.herdr.agents, herdr.Agent{PaneID: "w8:p1", Name: "mine", Status: herdr.Idle})
	r.herdr.mu.Unlock()
	r.upload("b.xlsx") // its job takes number 1 again
	r.step()
	_, closed, _ := r.herdr.seen()
	want(t, "panes closed", closed, []string{"w1:p1"})
	want(t, "jobs", r.jobs(), []string{"1 slice starting"})
	if j := r.job(1); j.Pane != "w2:p1" {
		t.Errorf("b's job is in pane %s, want a new one, w2:p1", j.Pane)
	}
}

func TestALineThatMayHaveReachedThePaneIsNotSentAgain(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.step()
	r.herdr.promptLost = true
	r.herdr.set(t, 1, herdr.Idle, 0)
	if err := r.d.Step(r.ctx); err == nil {
		t.Error("Step = nil, want the lost answer")
	}
	r.herdr.set(t, 1, herdr.Done, 3)
	r.step()
	p, _, _ := r.herdr.seen()
	want(t, "lines sent", p, []string{"w1:p1 /docslice:slice /d/a.xlsx /w/a.xlsx"})
	want(t, "jobs", r.jobs(), []string{"1 slice finished"})
}

func TestALineNotRecordedAsSentIsNotSent(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.step()
	r.jobsFail["SetJob prompted"] = errors.New("disk I/O error")
	r.herdr.set(t, 1, herdr.Idle, 0)
	if err := r.d.Step(r.ctx); err == nil {
		t.Error("Step = nil, want the store's error")
	}
	if p, _, _ := r.herdr.seen(); len(p) != 0 {
		t.Fatalf("lines sent = %q, want none", p)
	}
	delete(r.jobsFail, "SetJob prompted")
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice prompted"})
}

func TestALineHerdrRefusedIsSentNextStep(t *testing.T) {
	for _, refusal := range []error{
		fmt.Errorf("%w: dial", herdr.ErrUnavailable),
		fmt.Errorf("herdr agent.prompt: %w", herdr.ErrNoAgent),
		&herdr.Error{Method: "agent.prompt", Code: "pane_not_found"},
	} {
		r := newRig(t, 10)
		r.upload("a.xlsx")
		r.step()
		r.herdr.set(t, 1, herdr.Idle, 0)
		r.herdr.failing("Prompt", refusal)
		r.d.Step(r.ctx)
		want(t, fmt.Sprintf("jobs after %v", refusal), r.jobs(), []string{"1 slice starting"})
		r.herdr.failing("Prompt", nil)
		r.step()
		p, _, _ := r.herdr.seen()
		want(t, "lines sent", p, []string{"w1:p1 /docslice:slice /d/a.xlsx /w/a.xlsx"})
	}
}

func TestAnAgentHerdrWillNotStartLosesItsJobOnce(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.herdr.failing("StartAgent", &herdr.Error{Method: "agent.start", Code: "invalid_params", Message: "bad args"})
	if err := r.d.Step(r.ctx); err == nil {
		t.Error("Step = nil, want herdr's refusal")
	}
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice lost"})
	_, closed, notes := r.herdr.seen()
	want(t, "panes closed", closed, []string{"w1:p1"})
	if len(notes) != 1 || !strings.Contains(notes[0], "a.xlsx") || !strings.Contains(notes[0], "bad args") || strings.Contains(notes[0], "invalid_params") {
		t.Errorf("notifications = %q, want one naming the document and herdr's message", notes)
	}

	r.upload("b.xlsx")
	r.herdr.failing("StartAgent", fmt.Errorf("%w: dial", herdr.ErrUnavailable))
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice lost", "2 slice queued"})
}

func TestARefusedStartWhoseNoticeIsRefusedLosesItsJobOnce(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.herdr.failing("StartAgent", &herdr.Error{Method: "agent.start", Code: "invalid_params", Message: "bad args"})
	notice := &herdr.Error{Method: "notification.show", Code: "invalid_params", Message: "no"}
	r.herdr.failing("Notify", notice)
	if err := r.d.Step(r.ctx); !errors.Is(err, notice) {
		t.Errorf("Step = %v, want the notice's refusal with it", err)
	}
	r.d.Step(r.ctx)
	want(t, "jobs", r.jobs(), []string{"1 slice lost"})
	if got := len(r.herdr.workspaces); got != 1 {
		t.Errorf("%d workspaces opened, want one", got)
	}
}

var unreadStart = errors.New("herdr agent.start: reading the answer: EOF")

func TestAStartWithNoAnswerReadIsTriedAgain(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.herdr.failing("StartAgent", unreadStart)
	if err := r.d.Step(r.ctx); !errors.Is(err, unreadStart) {
		t.Errorf("Step = %v, want the EOF", err)
	}
	want(t, "jobs", r.jobs(), []string{"1 slice queued"})
	_, closed, notes := r.herdr.seen()
	want(t, "panes closed", closed, []string{"w1:p1"})
	if len(notes) != 0 {
		t.Errorf("notifications = %q, want none", notes)
	}
	r.herdr.failing("StartAgent", nil)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice starting"})

	// Once started, a later failure counts afresh.
	r.upload("b.xlsx")
	r.herdr.failing("StartAgent", unreadStart)
	r.d.Step(r.ctx)
	want(t, "jobs", r.jobs(), []string{"1 slice starting", "2 slice queued"})
}

func TestAStartWithNoAnswerReadTwiceLosesItsJob(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.herdr.failing("StartAgent", unreadStart)
	r.d.Step(r.ctx)
	r.d.Step(r.ctx)
	r.d.Step(r.ctx)
	want(t, "jobs", r.jobs(), []string{"1 slice lost"})
	if got := len(r.herdr.workspaces); got != 2 {
		t.Errorf("%d workspaces opened, want two", got)
	}
	if _, _, notes := r.herdr.seen(); len(notes) != 1 || !strings.Contains(notes[0], "a.xlsx") || !strings.Contains(notes[0], "herdr is running") || strings.Contains(notes[0], "EOF") {
		t.Errorf("notifications = %q, want one naming the document in words for a person", notes)
	}
	if j := r.stored[1]; j.EndedAt != r.clock.Now() || !strings.Contains(j.Note, "herdr is running") {
		t.Errorf("the lost job ended at %v with note %q, want %v and the reason", j.EndedAt, j.Note, r.clock.Now())
	}
}

func TestAStartFailingWhileHerdrIsAwayOrTheStepStopsIsNotCounted(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.herdr.failing("StartAgent", unreadStart)
	r.d.Step(r.ctx)
	r.herdr.failing("StartAgent", fmt.Errorf("%w: dial", herdr.ErrUnavailable))
	r.d.Step(r.ctx)
	r.herdr.failing("StartAgent", nil)
	ctx, cancel := context.WithCancel(r.ctx)
	r.d.herdr = &cancelOnStart{fakeHerdr: r.herdr, cancel: cancel}
	r.d.Step(ctx)
	r.d.herdr = r.herdr
	want(t, "jobs", r.jobs(), []string{"1 slice queued"})
	if _, _, notes := r.herdr.seen(); len(notes) != 0 {
		t.Errorf("notifications = %q, want none yet", notes)
	}
	r.herdr.failing("StartAgent", unreadStart)
	r.d.Step(r.ctx)
	want(t, "jobs", r.jobs(), []string{"1 slice lost"})
}

func TestAnUnreadNoticeOfAJobDoesNotCountForItsOtherNotice(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.herdr.failing("StartAgent", unreadStart)
	r.d.Step(r.ctx)
	r.herdr.failing("Notify", unreadNotice)
	r.d.Step(r.ctx) // the start given up; its notice unread once, so the job stays queued
	want(t, "jobs", r.jobs(), []string{"1 slice queued"})
	r.herdr.failing("StartAgent", nil)
	r.herdr.failing("Notify", nil)
	r.step()
	r.prompted(1)
	r.herdr.vanish(1)
	r.herdr.failing("Notify", unreadNotice)
	r.d.Step(r.ctx)
	want(t, "jobs", r.jobs(), []string{"1 slice prompted"})
}

// cancelOnStart cancels the step as agent.start is asked, which then answers the context's error.
type cancelOnStart struct {
	*fakeHerdr
	cancel context.CancelFunc
}

func (c *cancelOnStart) StartAgent(ctx context.Context, paneID, name string, args []string) error {
	c.cancel()
	return ctx.Err()
}

func TestAStartFailureOfADeletedJobIsNotCountedForTheJobTakingItsNumber(t *testing.T) {
	r := newRig(t, 10)
	a := r.upload("a.xlsx")
	r.herdr.failing("StartAgent", unreadStart)
	r.d.Step(r.ctx)
	if err := r.store.Delete(r.ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	r.clock.pass(time.Second)
	r.upload("b.xlsx") // its job takes number 1 again, before any step
	r.d.Step(r.ctx)
	want(t, "jobs", r.jobs(), []string{"1 slice queued"})
}

func TestAStartFailurePassesOnTheFailedClose(t *testing.T) {
	closeRefused := &herdr.Error{Method: "pane.close", Code: "internal"}
	for _, startErr := range []error{unreadStart, &herdr.Error{Method: "agent.start", Code: "invalid_params", Message: "bad args"}} {
		r := newRig(t, 10)
		r.upload("a.xlsx")
		r.herdr.failing("StartAgent", startErr)
		r.herdr.closeFail = map[string]error{"w1:p1": closeRefused}
		if err := r.d.Step(r.ctx); !errors.Is(err, closeRefused) {
			t.Errorf("after %v: Step = %v, want the close's refusal with it", startErr, err)
		}
	}
}

func TestARefusedStartWhoseNoticeFindsHerdrAwayIsToldLater(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.herdr.failing("StartAgent", &herdr.Error{Method: "agent.start", Code: "invalid_params", Message: "bad args"})
	r.herdr.goneAt = "Notify"
	if err := r.d.Step(r.ctx); err != nil {
		t.Errorf("Step = %v, want nil once herdr went away", err)
	}
	want(t, "jobs", r.jobs(), []string{"1 slice queued"})
	r.herdr.goneAt = ""
	r.herdr.away(false)
	r.d.Step(r.ctx)
	want(t, "jobs", r.jobs(), []string{"1 slice lost"})
}

func TestALineIsNotSentOnceTheStepIsCancelled(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.step()
	ctx, cancel := context.WithCancel(r.ctx)
	defer cancel()
	r.afterSet = func(j store.Job) {
		if j.State == store.JobPrompted {
			cancel() // the server stops right after the line is recorded
		}
	}
	r.herdr.set(t, 1, herdr.Idle, 0)
	if err := r.d.Step(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("Step = %v, want the context's error", err)
	}
	r.afterSet = nil
	want(t, "jobs", r.jobs(), []string{"1 slice starting"})
	r.step()
	p, _, _ := r.herdr.seen()
	want(t, "lines sent", p, []string{"w1:p1 /docslice:slice /d/a.xlsx /w/a.xlsx"})
	want(t, "jobs", r.jobs(), []string{"1 slice prompted"})
}

// cancelOnPrompt cancels the step as the line is sent, which herdr then answers with err.
type cancelOnPrompt struct {
	*fakeHerdr
	cancel context.CancelFunc
	err    error
}

func (c *cancelOnPrompt) Prompt(ctx context.Context, paneID, text string) (herdr.Agent, error) {
	c.cancel()
	return herdr.Agent{}, c.err
}

func TestALineHerdrRefusedAsTheStepIsCancelledIsSentLater(t *testing.T) {
	for _, refusal := range []error{
		&herdr.Error{Method: "agent.prompt", Code: "busy"},
		fmt.Errorf("%w: dial", herdr.ErrUnavailable),
	} {
		r := newRig(t, 10)
		r.upload("a.xlsx")
		r.step()
		r.herdr.set(t, 1, herdr.Idle, 0)
		ctx, cancel := context.WithCancel(r.ctx)
		r.d.herdr = &cancelOnPrompt{r.herdr, cancel, refusal}
		r.d.Step(ctx)
		r.d.herdr = r.herdr
		want(t, fmt.Sprintf("jobs after %v", refusal), r.jobs(), []string{"1 slice starting"})
	}
}

func TestOnlyPanesNamedAsAJobsAreClosedWhenNoJobHoldsThem(t *testing.T) {
	r := newRig(t, 10)
	r.herdr.mu.Lock()
	for i, name := range []string{"docslice-notes", "docslice-", "docslice-01", "my-docslice-3", "docslice-7-notes",
		"docslice-12x", "docslice-99999999999999999999", "docslice-+5", "docslice--5", "docslice-0", "docslice-7", "docslice-3000000000"} {
		r.herdr.agents = append(r.herdr.agents, herdr.Agent{PaneID: fmt.Sprintf("w%d:p1", 10+i), Name: name, Status: herdr.Idle})
	}
	r.herdr.mu.Unlock()
	r.step()
	_, closed, _ := r.herdr.seen()
	want(t, "panes closed", closed, []string{"w20:p1", "w21:p1"})
}

func TestAPaneNoJobHoldsIsClosedAfterOneThatCouldNotBe(t *testing.T) {
	r := newRig(t, 10)
	r.herdr.agents = append(r.herdr.agents,
		herdr.Agent{PaneID: "w8:p1", Name: "docslice-8", Status: herdr.Idle},
		herdr.Agent{PaneID: "w9:p1", Name: "docslice-9", Status: herdr.Idle})
	r.herdr.closeFail = map[string]error{"w8:p1": &herdr.Error{Method: "pane.close", Code: "internal"}}
	r.d.Step(r.ctx)
	_, closed, _ := r.herdr.seen()
	want(t, "panes closed", closed, []string{"w9:p1"})
}

func TestAJobWaitsWhileAnAgentStillHasItsName(t *testing.T) {
	r := newRig(t, 10)
	a := r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	if err := r.store.Delete(r.ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	r.upload("b.xlsx") // its job takes number 1 again
	r.upload("c.xlsx")
	refusal := &herdr.Error{Method: "pane.close", Code: "internal"}
	r.herdr.failing("ClosePane", refusal)
	if err := r.d.Step(r.ctx); !errors.Is(err, refusal) {
		t.Errorf("Step = %v, want the refusal", err)
	}
	want(t, "jobs", r.jobs(), []string{"1 slice queued", "2 slice starting"})
	r.herdr.failing("ClosePane", nil)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice starting", "2 slice starting"})
	want(t, "agents started", r.herdr.started, []string{"docslice-1 --permission-mode auto", "docslice-2 --permission-mode auto", "docslice-1 --permission-mode auto"})
	if n := len(r.herdr.agents); n != 2 {
		t.Errorf("%d agents, want b's and c's", n)
	}
}

// Once herdr goes away, the step moves nothing more: a replies job with nothing unanswered, queued behind, stays queued.
func TestHerdrGoingAwayEndsTheStep(t *testing.T) {
	for _, c := range []struct {
		call  string
		setup func(r *rig)
	}{
		{"Explain", func(r *rig) { r.upload("a.xlsx"); r.step(); r.herdr.set(r.t, 1, herdr.Idle, 0) }},
		{"CreateWorkspace", func(r *rig) { r.upload("a.xlsx") }},
		{"StartAgent", func(r *rig) { r.upload("a.xlsx") }},
		{"ClosePane", func(r *rig) {
			r.herdr.agents = append(r.herdr.agents, herdr.Agent{PaneID: "w9:p1", Name: "docslice-9", Status: herdr.Idle})
		}},
	} {
		r := newRig(t, 10)
		c.setup(r)
		r.send(r.add("w.xlsx"), 0)
		r.herdr.goneAt = c.call
		if err := r.d.Step(r.ctx); err != nil {
			t.Errorf("herdr gone at %s: Step = %v, want nil", c.call, err)
		}
		if q, err := r.store.Queued(r.ctx); err != nil || len(q) == 0 || q[len(q)-1].Kind != store.JobReplies {
			t.Errorf("herdr gone at %s: queued = %v, %v; want the replies job still queued", c.call, q, err)
		}
	}
}

func TestAReplyWithNothingUnansweredClosesNoPaneToMakeRoom(t *testing.T) {
	r := newRig(t, 1)
	r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	r.finished(1)
	r.send(r.add("b.xlsx"), 0)
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice finished", "2 replies skipped"})
}

func TestAtTheLimitTheFirstOpenPaneClosesWhenItFinishedFirst(t *testing.T) {
	r := newRig(t, 2)
	r.upload("a.xlsx")
	r.upload("b.xlsx")
	r.step()
	r.prompted(1)
	r.prompted(2)
	r.finished(1)
	r.clock.pass(time.Minute)
	r.finished(2)
	r.upload("c.xlsx")
	r.step()
	_, closed, _ := r.herdr.seen()
	want(t, "panes closed", closed, []string{"w1:p1"})
}

// A job number taken again after its document was deleted starts waiting afresh, however the job before it waited.
func TestAJobNumberTakenAgainWaitsCloseAfterAfresh(t *testing.T) {
	for _, closedBy := range []string{"CloseAfter", "the person"} {
		r := newRig(t, 10)
		a := r.upload("a.xlsx")
		r.step()
		r.prompted(1)
		r.finished(1)
		r.herdr.set(t, 1, herdr.Working, 7) // the person uses it
		r.step()
		r.herdr.set(t, 1, herdr.Idle, 8)
		r.step()
		if closedBy == "the person" {
			r.herdr.vanish(1)
		} else {
			r.clock.pass(10 * time.Minute)
		}
		r.step()
		want(t, "jobs after "+closedBy, r.jobs(), []string{"1 slice closed"})
		if err := r.store.Delete(r.ctx, a.ID); err != nil {
			t.Fatal(err)
		}
		r.clock.pass(time.Hour)
		r.upload("b.xlsx") // its job takes number 1 again
		r.step()
		r.prompted(1)
		r.finished(1)
		r.clock.pass(time.Minute)
		r.step()
		want(t, "jobs after "+closedBy, r.jobs(), []string{"1 slice finished"})
	}
}

func TestBeforeSendPassesOnARefusedClose(t *testing.T) {
	r := newRig(t, 10)
	a := r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	r.finished(1)
	refusal := &herdr.Error{Method: "pane.close", Code: "internal"}
	r.herdr.failing("ClosePane", refusal)
	if err := r.d.BeforeSend(r.ctx, a); !errors.Is(err, refusal) {
		t.Errorf("BeforeSend = %v, want the refusal", err)
	}
}

func TestANoticeNamesTheDocumentByNumberWhenTheStoreCannotSay(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.step()
	r.herdr.set(t, 1, herdr.Blocked, 0)
	r.jobsFail["Document"] = errors.New("database is locked")
	r.step()
	if _, _, notes := r.herdr.seen(); len(notes) != 1 || !strings.Contains(notes[0], "working on document 1") {
		t.Errorf("notifications = %q, want one naming document 1", notes)
	}
}

func TestRunLogsNothingOnceStopped(t *testing.T) {
	r := newRig(t, 10)
	var logged strings.Builder
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	ctx, stop := context.WithCancel(r.ctx)
	stop()
	r.d.Run(ctx)
	if logged.Len() != 0 {
		t.Errorf("logged %q once stopped", logged.String())
	}
}

// Each call that fails comes back from Step.
func TestStepPassesOnEachError(t *testing.T) {
	broken := errors.New("broken")
	for _, c := range []struct {
		call  string
		store bool
		setup func(r *rig) // brings the jobs to where the call is made
	}{
		{"Agents", false, func(r *rig) {}},
		{"Live", true, func(r *rig) {}},
		{"Queued", true, func(r *rig) {}},
		{"Document", true, func(r *rig) {}},
		{"CreateWorkspace", false, func(r *rig) {}},
		{"StartAgent", false, func(r *rig) {}},
		{"SetJob", true, func(r *rig) {}},
		{"Explain", false, func(r *rig) { r.step(); r.herdr.set(r.t, 1, herdr.Idle, 0) }},
		{"Prompt", false, func(r *rig) { r.step(); r.herdr.set(r.t, 1, herdr.Idle, 0) }},
		{"Notify", false, func(r *rig) { r.step(); r.herdr.set(r.t, 1, herdr.Blocked, 0) }},
		{"ClosePane", false, func(r *rig) { r.step(); r.prompted(1); r.finished(1); r.clock.pass(time.Hour) }},
	} {
		r := newRig(t, 10)
		r.upload("a.xlsx")
		c.setup(r)
		if c.store {
			r.jobsFail[c.call] = broken
		} else {
			r.herdr.failing(c.call, broken)
		}
		if err := r.d.Step(r.ctx); !errors.Is(err, broken) {
			t.Errorf("Step with %s broken = %v, want %v", c.call, err, broken)
		}
	}
}

func TestAnExplainForAnAgentGoneWaits(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.step()
	r.herdr.set(t, 1, herdr.Idle, 0)
	r.herdr.failing("Explain", fmt.Errorf("herdr agent.explain: %w", herdr.ErrNoAgent))
	r.step()
	want(t, "jobs", r.jobs(), []string{"1 slice starting"})
}

func TestHerdrGoingAwayMidStepKeepsTheErrorsBefore(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	r.upload("b.xlsx")
	r.step()
	r.herdr.set(t, 1, herdr.Blocked, 0)
	r.herdr.set(t, 2, herdr.Idle, 0)
	r.jobsFail["SetJob"] = errors.New("database is locked")
	r.herdr.failing("Explain", fmt.Errorf("%w: dial", herdr.ErrUnavailable))
	err := r.d.Step(r.ctx)
	if err == nil || !strings.Contains(err.Error(), "database is locked") || errors.Is(err, herdr.ErrUnavailable) {
		t.Errorf("Step = %v, want job 1's store error alone", err)
	}
}

func TestNewTakesAZeroCloseAfterAndRefusesAConfigWithNoRoom(t *testing.T) {
	r := newRig(t, 10)
	ok := r.cfg
	ok.CloseAfter = 0
	if _, err := New(r.herdr, r.store, ok); err != nil {
		t.Errorf("New with CloseAfter 0: %v", err)
	}
	for _, c := range []Config{
		{Panes: 0, Unanswered: r.cfg.Unanswered, Ended: r.cfg.Ended, Now: r.cfg.Now},
		{Panes: 1, CloseAfter: -time.Second, Unanswered: r.cfg.Unanswered, Ended: r.cfg.Ended, Now: r.cfg.Now},
		{Panes: 1, Ended: r.cfg.Ended, Now: r.cfg.Now},
		{Panes: 1, Unanswered: r.cfg.Unanswered, Now: r.cfg.Now},
		{Panes: 1, Unanswered: r.cfg.Unanswered, Ended: r.cfg.Ended},
	} {
		if _, err := New(r.herdr, r.store, c); err == nil {
			t.Errorf("New(%+v) took it", c)
		}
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
	waitFor := func(what string, done func() bool) {
		t.Helper()
		deadline := time.Now().Add(Poll / 2)
		for !done() {
			if time.Now().After(deadline) {
				t.Fatalf("%s not within %v", what, Poll/2)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	waitFor("the first step", func() bool {
		r.herdr.mu.Lock()
		defer r.herdr.mu.Unlock()
		return r.herdr.listed > 0
	})
	r.d.mu.Lock() // the first step is over
	r.d.mu.Unlock()
	r.upload("a.xlsx")
	waitFor("a pane started", func() bool {
		r.herdr.mu.Lock()
		defer r.herdr.mu.Unlock()
		return len(r.herdr.started) == 1
	})
	stop()
	<-ran
}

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

// A job on a document whose WORK is outside Cwd gives Claude Code that folder with --add-dir; one inside Cwd, or in a
// folder whose name only starts like Cwd's, is told as it is.
func TestAJobAddsWorkOutsideCwd(t *testing.T) {
	r := newRig(t, 10)
	r.upload("a.xlsx")
	for i, work := range []string{"/elsewhere/b/work", "/w-other/c/work"} {
		name := fmt.Sprintf("%c.xlsx", 'b'+i)
		doc, _, err := r.store.Add(r.ctx, store.NewDocument{Name: name, File: "/d/" + name, Work: work, SHA256: name, CreatedAt: r.clock.Now()})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.d.Uploaded(r.ctx, doc); err != nil {
			t.Fatal(err)
		}
	}
	r.step()
	want(t, "agents started", r.herdr.started, []string{
		"docslice-1 --permission-mode auto",
		"docslice-2 --permission-mode auto --add-dir /elsewhere/b/work",
		"docslice-3 --permission-mode auto --add-dir /w-other/c/work",
	})
	if !slices.Equal(r.cfg.Args, []string{"--permission-mode", "auto"}) {
		t.Errorf("Config.Args became %q", r.cfg.Args)
	}
}

// leftAfterReplies runs a slicing and a replies job on a document to their end with n comments still unanswered, and
// leaves the replies job's pane open.
func (r *rig) leftAfterReplies(n int) store.Document {
	r.t.Helper()
	doc := r.upload("a.xlsx")
	r.step()
	r.prompted(1)
	r.finished(1)
	r.send(doc, n)
	r.step()
	r.prompted(2)
	r.finished(2)
	return doc
}

func TestCommentsLeftAreHandedOnOnceTheirPaneIsClosed(t *testing.T) {
	r := newRig(t, 10)
	r.leftAfterReplies(2)
	r.clock.pass(SweepEvery)
	r.step()
	want(t, "jobs while the pane is open", r.jobs(), []string{"1 slice closed", "2 replies finished"})
	r.clock.pass(10 * time.Minute)
	r.step()
	want(t, "jobs once the pane closed", r.jobs(), []string{"1 slice closed", "2 replies closed"})
	r.clock.pass(SweepEvery)
	r.step()
	want(t, "jobs a sweep later", r.jobs(), []string{"1 slice closed", "2 replies closed", "3 replies starting"})
}

func TestASendHerdrDidNotTakeIsHandedOnOnceHerdrAnswers(t *testing.T) {
	r := newRig(t, 10)
	doc := r.add("a.xlsx")
	r.herdr.away(true)
	r.send(doc, 1)
	r.step()
	want(t, "jobs while herdr is away", r.jobs(), []string{})
	r.herdr.away(false)
	r.step()
	want(t, "jobs once herdr answers", r.jobs(), []string{"1 replies starting"})
}

func TestTheSameCommentsAreHandedOnAutoTriesTimesUntilOthersAreSent(t *testing.T) {
	r := newRig(t, 10)
	doc := r.add("a.xlsx")
	r.unanswered[doc.Work] = 1
	end := func(id int64) {
		r.t.Helper()
		r.prompted(id)
		r.finished(id)
		r.clock.pass(10 * time.Minute)
		r.step() // closes its pane
		r.clock.pass(SweepEvery)
	}
	r.step()
	for id := int64(1); id <= AutoTries; id++ {
		end(id)
		r.step()
	}
	want(t, "jobs after the tries", r.jobs(), []string{"1 replies closed", "2 replies closed"})
	r.clock.pass(SweepEvery)
	r.step()
	want(t, "jobs a sweep after the tries", r.jobs(), []string{"1 replies closed", "2 replies closed"})
	r.said[doc.Work] = "a reply"
	r.clock.pass(SweepEvery)
	r.step()
	want(t, "jobs once a reply is sent", r.jobs(), []string{"1 replies closed", "2 replies closed", "3 replies starting"})
}

func TestASweepLeavesDocumentsWithNothingLeftOrNoCopyAndWaitsSweepEvery(t *testing.T) {
	r := newRig(t, 10)
	none := r.add("a.xlsx")
	mine, _, err := r.store.Register(r.ctx, "/mine/b.xlsx", "/mine/work", r.clock.Now())
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	r.unanswered[mine.Work] = 1
	r.step()
	want(t, "jobs", r.jobs(), []string{})
	r.unanswered[none.Work] = 1
	r.clock.pass(SweepEvery - time.Second)
	r.step()
	want(t, "jobs before SweepEvery", r.jobs(), []string{})
	r.clock.pass(time.Second)
	r.step()
	want(t, "jobs at SweepEvery", r.jobs(), []string{"1 replies starting"})
}
