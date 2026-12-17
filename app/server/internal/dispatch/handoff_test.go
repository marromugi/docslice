package dispatch

import (
	"context"
	"testing"

	"github.com/marromugi/docslice/app/internal/herdr"
)

func TestHandoffSaysWhereADocumentStands(t *testing.T) {
	r := newRig(t, 1)
	doc := r.add("a.xlsx")
	want := func(state PaneState) {
		t.Helper()
		got, err := r.d.Handoff(r.ctx, doc)
		if err != nil {
			t.Fatalf("Handoff: %v", err)
		}
		if got.State != state {
			t.Errorf("Handoff is %q (%s), want %q", got.State, got.Note, state)
		}
	}
	want(PaneNone)
	if _, err := r.d.Uploaded(r.ctx, doc); err != nil {
		t.Fatalf("Uploaded: %v", err)
	}
	want(PaneQueued)
	r.step()
	want(PaneStarting)
	r.herdr.set(t, 1, herdr.Blocked, 0)
	want(PaneBlocked)
	r.herdr.set(t, 1, herdr.Idle, 0)
	r.step() // sends the line
	want(PaneWorking)
	r.herdr.set(t, 1, herdr.Idle, 0)
	want(PaneIdle)
	r.herdr.set(t, 1, herdr.Working, 0)
	want(PaneWorking)
	r.herdr.set(t, 1, herdr.Unknown, 0)
	want(PaneUnknown)
	r.herdr.away(true)
	want(PaneAway)
	r.herdr.away(false)
	r.herdr.vanish(1)
	want(PaneLost) // before the dispatcher marks it
	r.step()
	want(PaneLost)
}

func TestHandoffOfAFinishedJobIsEnded(t *testing.T) {
	r := newRig(t, 1)
	doc := r.upload("a.xlsx")
	r.step()
	r.herdr.set(t, 1, herdr.Idle, 0)
	r.step()
	r.herdr.set(t, 1, herdr.Working, 0)
	r.herdr.set(t, 1, herdr.Done, 9)
	r.step()
	got, err := r.d.Handoff(r.ctx, doc)
	if err != nil || got.State != PaneEnded {
		t.Errorf("Handoff is %q, %v, want %q", got.State, err, PaneEnded)
	}
	for status, want := range map[herdr.Status]PaneState{herdr.Working: PaneWorking, herdr.Blocked: PaneBlocked} {
		r.herdr.set(t, 1, status, 9)
		if got, err := r.d.Handoff(r.ctx, doc); err != nil || got.State != want {
			t.Errorf("with its pane %s again, Handoff is %q, %v, want %q", status, got.State, err, want)
		}
	}
}

// stepsBetween runs a Step right after the agents are listed, as the dispatcher's own loop may.
type stepsBetween struct {
	Herdr
	after func()
}

func (s *stepsBetween) Agents(ctx context.Context) ([]herdr.Agent, error) {
	agents, err := s.Herdr.Agents(ctx)
	if after := s.after; after != nil {
		s.after = nil
		after()
	}
	return agents, err
}

func TestHandoffOfAJobStartedWhileReadIsNotLost(t *testing.T) {
	r := newRig(t, 1)
	doc := r.upload("a.xlsx")
	h := &stepsBetween{Herdr: r.herdr}
	d, err := New(h, r.store, r.cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	h.after = r.step
	if got, err := d.Handoff(r.ctx, doc); err != nil || got.State != PaneQueued {
		t.Errorf("Handoff is %q, %v, want %q", got.State, err, PaneQueued)
	}
}

func TestOnlyAJobOnItsWayIsBusy(t *testing.T) {
	for state, want := range map[PaneState]bool{
		PaneQueued: true, PaneStarting: true, PaneWorking: true, PaneBlocked: true, PaneIdle: true, PaneUnknown: true,
		PaneAway: false, PaneNone: false, PaneEnded: false, PaneLost: false,
	} {
		if got := state.Busy(); got != want {
			t.Errorf("%q.Busy() is %v, want %v", state, got, want)
		}
	}
}
