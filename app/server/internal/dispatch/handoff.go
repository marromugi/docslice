package dispatch

import (
	"context"
	"errors"

	"github.com/marromugi/docslice/app/internal/herdr"
	"github.com/marromugi/docslice/app/internal/store"
)

// A PaneState is where a document's work stands with herdr, by its job and what herdr lists now.
type PaneState string

const (
	PaneAway     PaneState = "away"     // herdr does not answer
	PaneNone     PaneState = "none"     // it never had a job
	PaneQueued   PaneState = "queued"   // waiting for a pane
	PaneStarting PaneState = "starting" // its pane is being started
	PaneWorking  PaneState = "working"
	PaneBlocked  PaneState = "blocked" // asks the person something
	PaneIdle     PaneState = "idle"    // waits, its job not finished yet
	PaneUnknown  PaneState = "unknown" // open, herdr can't tell what it does
	PaneEnded    PaneState = "ended"   // its job finished, or had nothing to do
	PaneLost     PaneState = "lost"    // its pane went away, or never started, before the job finished
)

// Busy reports whether a job is still on its way through a pane.
func (s PaneState) Busy() bool {
	switch s {
	case PaneQueued, PaneStarting, PaneWorking, PaneBlocked, PaneIdle, PaneUnknown:
		return true
	}
	return false
}

// A Handoff is the PaneState of a document or a tidying, and why when the job says.
type Handoff struct {
	State PaneState
	Note  string
}

// Handoff reads where doc's work stands with herdr. It moves no job. The job is read before the agents: one seen as
// started has its agent listed by then. A finished job whose open pane works or asks again reads as that.
func (d *Dispatcher) Handoff(ctx context.Context, doc store.Document) (Handoff, error) {
	return d.handoff(ctx, func() (store.Job, bool, error) { return d.jobs.Current(ctx, doc.ID) })
}

// TidyHandoff is Handoff for tidying id.
func (d *Dispatcher) TidyHandoff(ctx context.Context, id int64) (Handoff, error) {
	return d.handoff(ctx, func() (store.Job, bool, error) { return d.jobs.CurrentTidy(ctx, id) })
}

func (d *Dispatcher) handoff(ctx context.Context, current func() (store.Job, bool, error)) (Handoff, error) {
	j, ok, err := current()
	if err != nil {
		return Handoff{}, err
	}
	agents, err := d.herdr.Agents(ctx)
	if errors.Is(err, herdr.ErrUnavailable) {
		return Handoff{State: PaneAway}, nil
	}
	if err != nil {
		return Handoff{}, err
	}
	if !ok {
		return Handoff{State: PaneNone}, nil
	}
	switch j.State {
	case store.JobQueued:
		return Handoff{State: PaneQueued}, nil
	case store.JobLost:
		return Handoff{State: PaneLost, Note: j.Note}, nil
	case store.JobSkipped:
		return Handoff{State: PaneEnded, Note: j.Note}, nil
	}
	over := j.State == store.JobFinished || j.State == store.JobClosed
	for _, a := range agents {
		if a.Name != Name(j.ID) {
			continue
		}
		switch {
		case a.Status == herdr.Blocked:
			return Handoff{State: PaneBlocked}, nil
		case over && a.Status != herdr.Working:
			return Handoff{State: PaneEnded, Note: j.Note}, nil
		case j.State == store.JobStarting:
			return Handoff{State: PaneStarting}, nil
		case a.Status == herdr.Working:
			return Handoff{State: PaneWorking}, nil
		case a.Status == herdr.Idle || a.Status == herdr.Done:
			return Handoff{State: PaneIdle}, nil
		}
		return Handoff{State: PaneUnknown}, nil
	}
	if over {
		return Handoff{State: PaneEnded, Note: j.Note}, nil
	}
	return Handoff{State: PaneLost, Note: "herdr has no pane for its job"}, nil
}
