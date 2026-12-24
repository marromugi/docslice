// Package dispatch hands the work of a document, or of a tidying of several, to Claude Code panes in herdr: each job a fresh pane, started, sent its one
// line when the pane is really waiting, finished once the pane waits again and the run the line started has written
// its end in the document's WORK folder, or has waited EndWait with none, and closed a while after it finishes, or
// sooner when its document or the pane limit needs it closed.
package dispatch

import (
	"context"
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/marromugi/docslice/app/internal/herdr"
	"github.com/marromugi/docslice/app/internal/store"
)

// Herdr is what the dispatcher asks of herdr.
type Herdr interface {
	CreateWorkspace(ctx context.Context, cwd, label string) (herdr.Pane, error)
	StartAgent(ctx context.Context, paneID, name string, args []string) error
	Agents(ctx context.Context) ([]herdr.Agent, error)
	Explain(ctx context.Context, paneID string) (herdr.Explain, error)
	Prompt(ctx context.Context, paneID, text string) (herdr.Agent, error)
	ClosePane(ctx context.Context, paneID string) error
	Notify(ctx context.Context, title, body string) error
}

// Jobs is what the dispatcher keeps in the store.
type Jobs interface {
	Queue(ctx context.Context, docID int64, kind store.JobKind, at time.Time) error
	QueueTidy(ctx context.Context, id int64, at time.Time) error
	Live(ctx context.Context) ([]store.Job, error)
	Queued(ctx context.Context) ([]store.Job, error)
	Current(ctx context.Context, docID int64) (store.Job, bool, error)
	CurrentTidy(ctx context.Context, id int64) (store.Job, bool, error)
	SetJob(ctx context.Context, j store.Job) error
	Document(ctx context.Context, id int64) (store.Document, error)
	Tidy(ctx context.Context, id int64) (store.Tidy, error)
	Documents(ctx context.Context) ([]store.Document, error)
}

var (
	_ Herdr = (*herdr.Client)(nil)
	_ Jobs  = (*store.Store)(nil)
)

// Config is how the dispatcher runs its panes.
type Config struct {
	Panes      int           // the most panes open at once
	CloseAfter time.Duration // how long a finished pane stays waiting before it is closed
	Cwd        string        // the folder every pane starts in
	DB         string        // the database's path, for a tidying's line; empty for the one docslice-app opens by itself
	Args       []string      // Claude Code's command line, as the permission mode; a job adds --add-dir as args says
	// Unanswered says the comments sent on the document with WORK folder work that nothing was done about yet, and
	// counts them, as review.Work(work).Unanswered does. The same comments are said the same way.
	Unanswered func(work string) (said string, n int, err error)
	// Ended reports whether a run that started at since or later in the WORK folder work has written its end there.
	Ended func(work string, since time.Time) (bool, error)
	Now   func() time.Time
}

// EndWait is how long a prompted job's pane may wait, with no new completion and no end written by its run, before the
// job is finished anyway: a run stopped or failed before its end writes none, and its pane would hold a slot for good.
const EndWait = 10 * time.Minute

// Poll is how often the dispatcher looks at herdr's agents.
const Poll = 2 * time.Second

// SweepEvery is how often the dispatcher looks for documents with comments left unanswered and nothing at work on them.
const SweepEvery = 30 * time.Second

// AutoTries is how many times the same comments left unanswered are handed on again with nobody sending anything.
const AutoTries = 2

// A Dispatcher moves the jobs in the store through herdr's panes.
type Dispatcher struct {
	herdr Herdr
	jobs  Jobs
	cfg   Config
	wake  chan struct{}

	mu sync.Mutex // held by a Step and by BeforeSend, so only one of them moves jobs at a time
	// waitingSince is when a finished job's pane was last seen to start waiting, for one the person used after it
	// finished; a job not in it has waited since its EndedAt.
	waitingSince map[int64]time.Time
	// unread holds the calls whose answer could not be read, until their job is neither queued nor live.
	unread map[call]bool
	// quiet is, for a prompted job whose pane waits past its line with no end written, the completion it waits after
	// and since when it has waited; until the pane stops waiting or the job is no longer prompted.
	quiet map[call]quietSince
	// swept is when the last sweep ran; tries holds, by document, the comments a sweep last handed on and how many
	// times. Both start anew with the app.
	swept time.Time
	tries map[int64]tried
}

type tried struct {
	said  string
	count int
}

type quietSince struct {
	completion int64
	since      time.Time
}

func quietOf(j store.Job) call { return call{j.ID, j.QueuedAt, "finish"} }

// A call is one kind of request made for one job. A job is known by its number and when it was queued, as a number
// is taken again once its document is deleted.
type call struct {
	id     int64
	queued time.Time
	method string
}

// New returns a Dispatcher for cfg, which needs Panes of 1 or more and Unanswered, Ended and Now set.
func New(h Herdr, jobs Jobs, cfg Config) (*Dispatcher, error) {
	switch {
	case cfg.Panes < 1:
		return nil, fmt.Errorf("dispatch: %d panes leaves no room for a job", cfg.Panes)
	case cfg.CloseAfter < 0:
		return nil, fmt.Errorf("dispatch: a finished pane can't close %v before it finished", -cfg.CloseAfter)
	case cfg.Unanswered == nil || cfg.Ended == nil || cfg.Now == nil:
		return nil, errors.New("dispatch: Config needs Unanswered, Ended and Now")
	}
	return &Dispatcher{herdr: h, jobs: jobs, cfg: cfg, wake: make(chan struct{}, 1), waitingSince: map[int64]time.Time{},
		unread: map[call]bool{}, quiet: map[call]quietSince{}, tries: map[int64]tried{}}, nil
}

// Name is the agent name of job id's pane, which ties the two together.
func Name(id int64) string {
	return "docslice-" + strconv.FormatInt(id, 10)
}

// jobName reports whether name is one Name gives.
func jobName(name string) bool {
	rest, ok := strings.CutPrefix(name, "docslice-")
	if !ok {
		return false
	}
	id, err := strconv.ParseInt(rest, 10, 64)
	return err == nil && id > 0 && Name(id) == name
}

// Label is the label of a job's workspace, which tells a person in herdr which document it works on and how.
func Label(doc store.Document, kind store.JobKind) string {
	if kind == store.JobReplies {
		return doc.Name + "（指摘）"
	}
	return doc.Name
}

// TidyLine is the line that starts tidying target, a folder of the screen or a document's WORK, with what the person
// asks of this time alone and the model when it is not Haiku; TidyOnLine the one that carries tidying id on. db is the database's path, empty for the one
// docslice-app opens when none is named.
func TidyLine(db, target, wish, model string) string {
	line := tidyWith(db)
	if model != store.Haiku {
		line += " --model " + model
	}
	line += " " + quote(target)
	if wish = strings.TrimSpace(wish); wish != "" {
		line += " " + quote(wish)
	}
	return line
}

func TidyOnLine(db string, id int64) string {
	return tidyWith(db) + " --id " + strconv.FormatInt(id, 10)
}

func tidyWith(db string) string {
	if db == "" {
		return "/docslice:tidy"
	}
	return "/docslice:tidy --db " + quote(db)
}

// subject is what a job works on: what a person calls it, its workspace's label, the line that starts the work, and the
// documents it may change.
type subject struct {
	name, label, line string
	docs              []store.Document
	tidy              store.Tidy // the tidying, of a job that has one
}

func (d *Dispatcher) subjectOf(ctx context.Context, j store.Job) (subject, error) {
	if j.TidyID == 0 {
		doc, err := d.jobs.Document(ctx, j.DocumentID)
		return subject{name: doc.Name, label: Label(doc, j.Kind), line: Line(doc.File, doc.Work), docs: []store.Document{doc}}, err
	}
	t, err := d.jobs.Tidy(ctx, j.TidyID)
	if err != nil {
		return subject{}, err
	}
	name := t.Folder
	if name == "" && len(t.Documents) > 0 {
		name = t.Documents[0].Name
	}
	return subject{name: name, label: name + "（tidy）", line: TidyOnLine(d.cfg.DB, t.ID), docs: t.Documents, tidy: t}, nil
}

// toDo reports whether Claude has something to do for t: its clean copy to write, or what the person asked for to make.
func toDo(t store.Tidy) bool { return t.State == store.TidyWriting || t.State == store.TidyRedoing }

// sameSubject reports whether a and b are for one document or one tidying.
func sameSubject(a, b store.Job) bool { return a.DocumentID == b.DocumentID && a.TidyID == b.TidyID }

var plainPath = regexp.MustCompile(`^[\w./-]+$`)

// Line is the line that slices file into work, `/docslice:slice FILE WORK`, quoted as the screen's sliceCommand quotes it.
func Line(file, work string) string {
	return "/docslice:slice " + quote(file) + " " + quote(work)
}

// quote quotes a path the way a shell would read it back, leaving one that needs no quoting as it is.
func quote(path string) string {
	if plainPath.MatchString(path) {
		return path
	}
	return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
}

// Uploaded queues the slicing of a document just uploaded, and reports whether it did. Nothing is queued for a
// document the app keeps no copy of, or while herdr does not answer.
func (d *Dispatcher) Uploaded(ctx context.Context, doc store.Document) (bool, error) {
	return d.queue(ctx, doc, store.JobSlice)
}

// Sent queues the answering of the comments just sent on a document, as Uploaded queues.
func (d *Dispatcher) Sent(ctx context.Context, doc store.Document) (bool, error) {
	return d.queue(ctx, doc, store.JobReplies)
}

func (d *Dispatcher) queue(ctx context.Context, doc store.Document, kind store.JobKind) (bool, error) {
	if !doc.Kept {
		return false, nil
	}
	return d.hand(ctx, func() error { return d.jobs.Queue(ctx, doc.ID, kind, d.cfg.Now()) })
}

// Takes reports whether herdr answers, so that work can be handed to it.
func (d *Dispatcher) Takes(ctx context.Context) (bool, error) {
	_, err := d.herdr.Agents(ctx)
	if errors.Is(err, herdr.ErrUnavailable) {
		return false, nil
	}
	return err == nil, err
}

// Tidy queues what there is to do for tidying id, writing its clean copy or making what the person asked for, and reports whether
// it did: not while herdr does not answer.
func (d *Dispatcher) Tidy(ctx context.Context, id int64) (bool, error) {
	return d.hand(ctx, func() error { return d.jobs.QueueTidy(ctx, id, d.cfg.Now()) })
}

// hand queues a job with queue while herdr answers, and has it looked at right away.
func (d *Dispatcher) hand(ctx context.Context, queue func() error) (bool, error) {
	if ok, err := d.Takes(ctx); !ok {
		return false, err
	}
	if err := queue(); err != nil {
		return false, err
	}
	select {
	case d.wake <- struct{}{}:
	default:
	}
	return true, nil
}

// BeforeSend closes the document's finished pane, if one is open, before comments are written for it: the slicing
// left in it would otherwise take them up beside the job Sent queues.
func (d *Dispatcher) BeforeSend(ctx context.Context, doc store.Document) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	live, err := d.jobs.Live(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, j := range live {
		if j.DocumentID == doc.ID && j.State == store.JobFinished {
			if err := d.close(ctx, j); err != nil && !errors.Is(err, herdr.ErrUnavailable) {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}

// Run takes a Step every Poll, and right after a job is queued, until ctx is done. A Step's error is logged.
func (d *Dispatcher) Run(ctx context.Context) {
	tick := time.NewTicker(Poll)
	defer tick.Stop()
	for {
		if err := d.Step(ctx); err != nil && ctx.Err() == nil {
			log.Printf("dispatch: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-d.wake:
		}
	}
}

// Step looks at herdr's agents once and moves every job as far as it goes: a live job by what its pane shows, then
// the queued ones, oldest first, into panes while there is room. It does nothing more once herdr does not answer.
// One job's error does not stop the others; they come back joined.
func (d *Dispatcher) Step(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	var errs []error
	if err := d.step(ctx, &errs); err != nil && !errors.Is(err, herdr.ErrUnavailable) {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// step is Step's work. A job's error goes in errs; the error it returns ended the step.
func (d *Dispatcher) step(ctx context.Context, errs *[]error) error {
	agents, err := d.herdr.Agents(ctx)
	if err != nil {
		return err
	}
	byName := map[string]herdr.Agent{}
	for _, a := range agents {
		byName[a.Name] = a
	}
	keep := func(id int64, err error) error {
		if errors.Is(err, herdr.ErrUnavailable) {
			return err
		}
		if err != nil {
			*errs = append(*errs, fmt.Errorf("job %d: %w", id, err))
		}
		return nil
	}

	live, err := d.jobs.Live(ctx)
	if err != nil {
		return err
	}
	open := []store.Job{}
	held := map[string]bool{}
	for _, j := range live {
		held[Name(j.ID)] = true
		j, err := d.follow(ctx, j, byName)
		if err := keep(j.ID, err); err != nil {
			return err
		}
		if j.State == store.JobStarting || j.State == store.JobPrompted || j.State == store.JobFinished {
			open = append(open, j)
		}
	}

	// A pane named for a job that holds none was left by a document deleted under it, or by a start cut short before
	// it was recorded. It is closed before a job that may take its name again starts.
	for _, a := range agents {
		if jobName(a.Name) && !held[a.Name] {
			if err := d.herdr.ClosePane(ctx, a.PaneID); err != nil {
				if errors.Is(err, herdr.ErrUnavailable) {
					return err
				}
				*errs = append(*errs, fmt.Errorf("close the pane of %s, which no job holds: %w", a.Name, err))
				continue
			}
			delete(byName, a.Name)
		}
	}

	queued, err := d.jobs.Queued(ctx)
	if err != nil {
		return err
	}
	if now := d.cfg.Now(); now.Sub(d.swept) >= SweepEvery {
		d.swept = now
		more, err := d.sweep(ctx, slices.Concat(live, queued))
		if err != nil {
			*errs = append(*errs, err)
		}
		queued = append(queued, more...)
	}
	for c := range d.unread {
		if !slices.ContainsFunc(slices.Concat(live, queued), func(j store.Job) bool { return c.id == j.ID && c.queued.Equal(j.QueuedAt) }) {
			delete(d.unread, c)
		}
	}
	for c := range d.quiet {
		if !slices.ContainsFunc(open, func(j store.Job) bool {
			return c.id == j.ID && c.queued.Equal(j.QueuedAt) && j.State == store.JobPrompted
		}) {
			delete(d.quiet, c)
		}
	}
	var ahead []store.Job // those that wait for other work on their documents: a later job on one of these waits too
	for _, j := range queued {
		var full bool
		open, full, err = d.begin(ctx, j, open, &ahead, byName)
		if err := keep(j.ID, err); err != nil {
			return err
		}
		if full {
			break
		}
	}
	return nil
}

// follow moves a live job by what its pane shows, and returns it as it now stands.
func (d *Dispatcher) follow(ctx context.Context, j store.Job, byName map[string]herdr.Agent) (store.Job, error) {
	a, ok := byName[Name(j.ID)]
	if !ok {
		return d.gone(ctx, j)
	}
	if j.TidyID != 0 && j.State != store.JobFinished {
		if t, err := d.jobs.Tidy(ctx, j.TidyID); err != nil {
			return j, err
		} else if t.State == store.TidyDropped || j.State == store.JobStarting && !toDo(t) {
			// what it has started in the background would go on writing beside the next job, so its pane closes
			j.EndedAt, j.Note = d.cfg.Now(), "nothing was left to do for the tidying"
			if err := d.close(ctx, j); err != nil {
				return j, err
			}
			j.State = store.JobClosed
			return j, nil
		}
	}
	waiting := a.Status == herdr.Idle || a.Status == herdr.Done

	switch j.State {
	case store.JobStarting, store.JobPrompted:
		if !waiting {
			delete(d.quiet, quietOf(j))
			if a.Status == herdr.Blocked {
				return d.blocked(ctx, j)
			}
			return j, nil
		}
		if j.State == store.JobPrompted && (a.CompletionSeq == nil || int64(*a.CompletionSeq) <= j.PromptSeq) {
			return j, nil
		}
		real, err := d.real(ctx, j.Pane)
		if err != nil || !real {
			return j, err
		}
		if j.State == store.JobStarting {
			return d.prompt(ctx, j, a)
		}
		return d.finish(ctx, j, a)

	case store.JobFinished:
		now := d.cfg.Now()
		if !waiting {
			d.waitingSince[j.ID] = time.Time{}
			return j, nil
		}
		since, ok := d.waitingSince[j.ID]
		if !ok {
			since = j.EndedAt
		} else if since.IsZero() {
			d.waitingSince[j.ID] = now
			return j, nil
		}
		if now.Sub(since) < d.cfg.CloseAfter {
			return j, nil
		}
		return j, d.close(ctx, j)
	}
	return j, nil
}

// finish finishes a prompted job whose agent a waits past its line, once the run the line started has written its end,
// or once a has waited EndWait after the same completion and no end came. An end that can't be read is none.
func (d *Dispatcher) finish(ctx context.Context, j store.Job, a herdr.Agent) (store.Job, error) {
	s, err := d.subjectOf(ctx, j)
	if err != nil {
		return j, err
	}
	var ended bool
	var unread error
	if j.TidyID != 0 {
		ended = !toDo(s.tidy) || !s.tidy.StoppedAt.Before(j.PromptedAt)
	} else if ended, unread = d.cfg.Ended(s.docs[0].Work, j.PromptedAt); unread != nil {
		ended, unread = false, fmt.Errorf("read whether the run in %s ended: %w", s.docs[0].Work, unread)
	}
	now := d.cfg.Now()
	if !ended {
		c, completion := quietOf(j), int64(*a.CompletionSeq)
		q, ok := d.quiet[c]
		if !ok || q.completion != completion {
			d.quiet[c] = quietSince{completion, now}
			return j, unread
		}
		if now.Sub(q.since) < EndWait {
			return j, unread
		}
		j.Note = fmt.Sprintf("its run wrote no end; finished after its pane waited %v", EndWait)
	}
	j.State, j.EndedAt = store.JobFinished, now
	return j, errors.Join(unread, d.jobs.SetJob(ctx, j))
}

// real reports whether herdr read the pane's status off a prompt box on its screen, and not by a fallback that may
// call a pane with a dialog open idle.
func (d *Dispatcher) real(ctx context.Context, pane string) (bool, error) {
	e, err := d.herdr.Explain(ctx, pane)
	if errors.Is(err, herdr.ErrNoAgent) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return e.Real(), nil
}

// prompt sends a starting job's line to its agent a, recording first that it went and the completion it has to go
// past to be finished. A line that may have reached the pane is never sent again: the job stays prompted unless
// herdr says it did not.
func (d *Dispatcher) prompt(ctx context.Context, j store.Job, a herdr.Agent) (store.Job, error) {
	starting := j
	j.State, j.PromptSeq, j.PromptedAt = store.JobPrompted, 0, d.cfg.Now()
	if a.CompletionSeq != nil {
		j.PromptSeq = int64(*a.CompletionSeq)
	}
	if err := d.jobs.SetJob(ctx, j); err != nil {
		return starting, err
	}
	if err := ctx.Err(); err != nil {
		return starting, errors.Join(err, d.jobs.SetJob(context.WithoutCancel(ctx), starting))
	}
	_, err := d.herdr.Prompt(ctx, j.Pane, j.Line)
	var refused *herdr.Error
	if errors.Is(err, herdr.ErrUnavailable) || errors.Is(err, herdr.ErrNoAgent) || errors.As(err, &refused) {
		return starting, errors.Join(err, d.jobs.SetJob(context.WithoutCancel(ctx), starting))
	}
	return j, err
}

// paneBusy is herdr's refusal to start an agent in a pane whose shell is not up yet, as in a session just started.
const paneBusy = "agent_pane_busy"

// final reports whether err, a failed answer to method asked for job j, is final; err is not nil. herdr away or the
// step stopping is not. A refusal is, but for paneBusy, which counts as an answer not read. That is final the second time
// for that job and method: the request may have gone through, and asking again for good would hold the job for good.
func (d *Dispatcher) final(ctx context.Context, j store.Job, method string, err error) bool {
	c := call{j.ID, j.QueuedAt, method}
	var refusal *herdr.Error
	switch {
	case errors.Is(err, herdr.ErrUnavailable) || ctx.Err() != nil:
		return false
	case errors.As(err, &refusal) && refusal.Code != paneBusy || d.unread[c]:
		return true
	}
	d.unread[c] = true
	return false
}

// tell notifies the person of job j, with title, which tells one notice of the job from another. A notice whose
// failure is final, as final says, comes back as refused, and the caller goes on; any other comes back as stop, and
// the caller asks again next step.
func (d *Dispatcher) tell(ctx context.Context, j store.Job, title, body string) (refused, stop error) {
	err := d.herdr.Notify(ctx, title, body)
	if err == nil {
		return nil, nil
	}
	if d.final(ctx, j, "notification.show "+title, err) {
		return err, nil
	}
	return nil, err
}

// blocked tells the person, once for the job, that its pane waits on them. Nothing is answered for them: the
// question may be whether to trust the folder.
func (d *Dispatcher) blocked(ctx context.Context, j store.Job) (store.Job, error) {
	if !j.BlockedAt.IsZero() {
		return j, nil
	}
	name := d.nameOf(ctx, j)
	if err := d.herdr.Notify(ctx, "docslice is waiting on you",
		fmt.Sprintf("The Claude Code pane %s working on %s is asking something. Answer it in herdr.", Name(j.ID), name)); err != nil {
		return j, err
	}
	j.BlockedAt = d.cfg.Now()
	return j, d.jobs.SetJob(ctx, j)
}

// gone settles a live job whose pane went away. A job at work is lost, once the person is told; it is not started
// again, as it may have done part of its work. A finished one is closed.
func (d *Dispatcher) gone(ctx context.Context, j store.Job) (store.Job, error) {
	delete(d.waitingSince, j.ID)
	if j.State == store.JobFinished {
		j.State, j.ClosedAt = store.JobClosed, d.cfg.Now()
		return j, d.jobs.SetJob(ctx, j)
	}
	name := d.nameOf(ctx, j)
	refused, stop := d.tell(ctx, j, "docslice lost a pane",
		fmt.Sprintf("The Claude Code pane %s working on %s went away before it finished. It is not started again.", Name(j.ID), name))
	if stop != nil {
		return j, stop
	}
	j.State, j.EndedAt, j.Note = store.JobLost, d.cfg.Now(), "its pane went away before it finished"
	return j, errors.Join(refused, d.jobs.SetJob(ctx, j))
}

// close closes a finished job's pane.
func (d *Dispatcher) close(ctx context.Context, j store.Job) error {
	if err := d.herdr.ClosePane(ctx, j.Pane); err != nil {
		return err
	}
	delete(d.waitingSince, j.ID)
	j.State, j.ClosedAt = store.JobClosed, d.cfg.Now()
	return d.jobs.SetJob(ctx, j)
}

// begin starts a queued job in a pane of its own, after closing the finished pane of its document or tidying, unless a
// job is at work on that or on one of the same documents, or an agent still has its name, or skips it when it has
// nothing to do. One that waits for work on the same documents, or for one of ahead that does, joins ahead. open is the jobs holding a
// pane; it comes back with the job added when it started. byName is the agents listed, but for those closed since.
// full is true when no pane is free and none finished could be closed for it.
func (d *Dispatcher) begin(ctx context.Context, j store.Job, open []store.Job, ahead *[]store.Job, byName map[string]herdr.Agent) ([]store.Job, bool, error) {
	for _, o := range open {
		if sameSubject(o, j) && o.State != store.JobFinished {
			return open, false, nil
		}
	}
	if _, ok := byName[Name(j.ID)]; ok {
		return open, false, nil
	}
	s, err := d.subjectOf(ctx, j)
	if err != nil {
		return open, false, err
	}
	if j.TidyID != 0 && (len(s.docs) == 0 || !toDo(s.tidy)) {
		j.State, j.EndedAt, j.Note = store.JobSkipped, d.cfg.Now(), "nothing was left to do for the tidying"
		return open, false, d.jobs.SetJob(ctx, j)
	}
	for _, o := range slices.Concat(open, *ahead) {
		// two jobs on one document, one of them a tidying's, would write its pages at once
		if sameSubject(o, j) || o.TidyID == 0 && j.TidyID == 0 {
			continue
		}
		a := byName[Name(o.ID)]
		resting := o.State == store.JobFinished && a.Status != herdr.Working && a.Status != herdr.Blocked
		if resting && o.TidyID == 0 {
			continue
		}
		other, err := d.subjectOf(ctx, o)
		if err != nil {
			return open, false, err
		}
		if resting {
			// answered in the pane that wrote it, a tidying is carried on there, by agents that may leave the pane idle
			last, _, err := d.jobs.CurrentTidy(ctx, o.TidyID)
			if err != nil {
				return open, false, err
			}
			if other.tidy.State != store.TidyRedoing || last.ID != o.ID {
				continue
			}
		}
		if slices.ContainsFunc(other.docs, func(a store.Document) bool {
			return slices.ContainsFunc(s.docs, func(b store.Document) bool { return a.ID == b.ID })
		}) {
			*ahead = append(*ahead, j)
			return open, false, nil
		}
	}
	if j.Kind == store.JobReplies {
		_, n, err := d.cfg.Unanswered(s.docs[0].Work)
		if err != nil {
			return open, false, err
		}
		if n == 0 {
			j.State, j.EndedAt, j.Note = store.JobSkipped, d.cfg.Now(), "no comment was left unanswered"
			return open, false, d.jobs.SetJob(ctx, j)
		}
	}

	// One pane per document (#238), and per tidying: its own finished pane closes before its next job starts, as in BeforeSend.
	same := func(o store.Job) bool { return sameSubject(o, j) }
	for i := slices.IndexFunc(open, same); i >= 0; i = slices.IndexFunc(open, same) {
		if err := d.close(ctx, open[i]); err != nil {
			return open, false, err
		}
		open = slices.Delete(slices.Clone(open), i, i+1)
	}

	for len(open) >= d.cfg.Panes {
		i := oldestFinished(open, byName)
		if i < 0 {
			return open, true, nil
		}
		if err := d.close(ctx, open[i]); err != nil {
			return open, false, err
		}
		open = slices.Delete(slices.Clone(open), i, i+1)
	}

	pane, err := d.herdr.CreateWorkspace(ctx, d.cfg.Cwd, s.label)
	if err != nil {
		return open, false, err
	}
	if err := d.herdr.StartAgent(ctx, pane.ID, Name(j.ID), d.args(s.docs)); err != nil {
		closeErr := d.herdr.ClosePane(ctx, pane.ID)
		if !d.final(ctx, j, "agent.start", err) {
			return open, false, errors.Join(err, closeErr)
		}
		why := startFailure(err)
		refused, stop := d.tell(ctx, j, "docslice could not start Claude Code",
			fmt.Sprintf("Claude Code could not be started for %s, so it is not worked on: %s.", s.name, why))
		if stop != nil {
			return open, false, errors.Join(err, closeErr, stop)
		}
		j.State, j.EndedAt, j.Note = store.JobLost, d.cfg.Now(), "Claude Code could not be started: "+why
		return open, false, errors.Join(err, closeErr, refused, d.jobs.SetJob(ctx, j))
	}
	j.State, j.Pane, j.Line = store.JobStarting, pane.ID, s.line
	if err := d.jobs.SetJob(ctx, j); err != nil {
		return open, false, err
	}
	return append(open, j), false, nil
}

// sweep queues the answering of the comments left unanswered on each document the app keeps a copy of that has no job
// queued or holding a pane, those of jobs: a run cut short leaves them, as does a send herdr did not take. The same
// comments are handed on AutoTries times at most; after that they wait for the person, who can hand them on again. It
// returns the jobs queued.
func (d *Dispatcher) sweep(ctx context.Context, jobs []store.Job) ([]store.Job, error) {
	docs, err := d.jobs.Documents(ctx)
	if err != nil {
		return nil, err
	}
	var errs []error
	for _, doc := range docs {
		if !doc.Kept || slices.ContainsFunc(jobs, func(j store.Job) bool { return j.DocumentID == doc.ID }) {
			continue
		}
		said, n, err := d.cfg.Unanswered(doc.Work)
		if err != nil {
			errs = append(errs, fmt.Errorf("document %d: read its comments: %w", doc.ID, err))
			continue
		}
		t := d.tries[doc.ID]
		switch {
		case n == 0:
			delete(d.tries, doc.ID)
			continue
		case t.said != said:
			t = tried{said, 0}
		case t.count >= AutoTries:
			continue
		}
		if err := d.jobs.Queue(ctx, doc.ID, store.JobReplies, d.cfg.Now()); err != nil {
			errs = append(errs, err)
			continue
		}
		t.count++
		d.tries[doc.ID] = t
		log.Printf("dispatch: %s has %d comments unanswered and nothing at work on it; handed on again (%d of %d)", doc.Name, n, t.count, AutoTries)
	}
	queued, err := d.jobs.Queued(ctx)
	return slices.DeleteFunc(queued, func(j store.Job) bool {
		return slices.ContainsFunc(jobs, func(o store.Job) bool { return o.ID == j.ID })
	}), errors.Join(append(errs, err)...)
}

// startFailure says for the person why agent.start failed for good.
func startFailure(err error) string {
	var refusal *herdr.Error
	if !errors.As(err, &refusal) {
		return "herdr's answer could not be read, twice; check that herdr is running and up to date"
	}
	if refusal.Message == "" {
		return "herdr refused it (" + refusal.Code + ")"
	}
	return "herdr refused it: " + refusal.Message
}

// oldestFinished is the index in open of the job that finished first, or -1 when none has. One whose pane the person put
// to work again is passed over.
func oldestFinished(open []store.Job, byName map[string]herdr.Agent) int {
	at := -1
	for i, o := range open {
		if status := byName[Name(o.ID)].Status; status == herdr.Working || status == herdr.Blocked {
			continue
		}
		if o.State == store.JobFinished && (at < 0 || o.EndedAt.Before(open[at].EndedAt)) {
			at = i
		}
	}
	return at
}

// args is Claude Code's command line for a job on docs: Args, and --add-dir WORK for each whose WORK is outside Cwd.
func (d *Dispatcher) args(docs []store.Document) []string {
	args := slices.Clone(d.cfg.Args)
	for _, doc := range docs {
		if rel, err := filepath.Rel(d.cfg.Cwd, doc.Work); err != nil || !filepath.IsLocal(rel) {
			args = append(args, "--add-dir", doc.Work)
		}
	}
	return args
}

// nameOf is what j works on for a message, or its number when the store cannot say.
func (d *Dispatcher) nameOf(ctx context.Context, j store.Job) string {
	s, err := d.subjectOf(ctx, j)
	switch {
	case err == nil:
		return s.name
	case j.TidyID != 0:
		return fmt.Sprintf("tidying %d", j.TidyID)
	}
	return fmt.Sprintf("document %d", j.DocumentID)
}
