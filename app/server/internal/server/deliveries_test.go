package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/marromugi/docslice/app/internal/dispatch"
	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/app/internal/upload"
	"github.com/marromugi/docslice/internal/review"
)

// recording is Deliveries that keeps each call made to it, with how many comments on page 1 of the document were sent
// by then, and answers each with err, and Uploaded and Sent with queued.
type recording struct {
	t      *testing.T
	err    error
	queued bool
	pane   dispatch.PaneState
	mu     sync.Mutex
	calls  []string
}

func (d *recording) Uploaded(_ context.Context, doc store.Document) (bool, error) {
	return d.queued, d.note("uploaded", doc)
}
func (d *recording) BeforeSend(_ context.Context, doc store.Document) error {
	return d.note("before", doc)
}
func (d *recording) Sent(_ context.Context, doc store.Document) (bool, error) {
	return d.queued, d.note("sent", doc)
}

func (d *recording) Handoff(context.Context, store.Document) (dispatch.Handoff, error) {
	return dispatch.Handoff{State: d.pane}, d.err
}

func (d *recording) Takes(context.Context) (bool, error) { return d.queued, d.err }

func (d *recording) Tidy(_ context.Context, id int64) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.calls = append(d.calls, fmt.Sprintf("tidy %d", id))
	return d.queued, d.err
}

func (d *recording) TidyHandoff(context.Context, int64) (dispatch.Handoff, error) {
	return dispatch.Handoff{State: d.pane}, d.err
}

func (d *recording) note(what string, doc store.Document) error {
	sent := 0
	if doc.Work != "" {
		said, err := review.Comments(review.Work(doc.Work).Document(1))
		if err != nil {
			d.t.Errorf("%s: read the comments: %v", what, err)
		}
		sent = count(said, func(c review.Comment) bool { return c.Sent })
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.calls = append(d.calls, fmt.Sprintf("%s %s sent=%d", what, doc.Name, sent))
	return d.err
}

func (d *recording) said() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.calls)
}

// answered is a status, a body with what differs from run to run and whether the work was queued taken out, and
// whether it was.
type answered struct {
	code   int
	body   string
	queued bool
}

// uploads uploads book.xlsx twice and another.xlsx once to an app told of them by deliveries, and returns the answers.
func uploads(t *testing.T, deliveries Deliveries) []answered {
	t.Helper()
	base := t.TempDir()
	st, err := store.Open(context.Background(), filepath.Join(base, "app.db"))
	if err != nil {
		t.Fatalf("open the store: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	h := New(Config{Host: host, Token: token, Documents: st, Uploads: upload.New(filepath.Join(base, "documents"), st), Deliveries: deliveries, Screen: screen})
	var out []answered
	for _, sent := range []struct{ name, marker string }{{"book.xlsx", "one"}, {"book.xlsx", "two"}, {"another.xlsx", "three"}} {
		ct, body := form(t, "file", sent.name, workbook(t, sent.marker))
		w := post(t, h, host, "/"+token+"/api/documents", ct, body)
		var a struct {
			Document map[string]any `json:"document"`
			Queued   *bool          `json:"queued"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &a); err != nil || a.Queued == nil {
			t.Fatalf("answer %q has no queued: %v", w.Body.String(), err)
		}
		d := a.Document
		out = append(out, answered{w.Code, fmt.Sprint(d["id"], d["name"], d["folder"], d["kept"], d["reviewed"]), *a.Queued})
	}
	return out
}

// sends sends no comments, then one comment, on a document of its own, through an app told of it by deliveries, and
// returns the answers.
func sends(t *testing.T, deliveries Deliveries) []answered {
	t.Helper()
	_, w := withWork(t)
	h := New(Config{Host: host, Token: token, Documents: documents{docs: []store.Document{{ID: 7, Name: "book.xlsx", Work: string(w)}}}, Deliveries: deliveries, Screen: screen})
	var out []answered
	send := func() {
		r := call(t, h, http.MethodPost, host, "/"+token+"/api/documents/7/send", "")
		var a struct {
			Sent   *int  `json:"sent"`
			Queued *bool `json:"queued"`
		}
		if err := json.Unmarshal(r.Body.Bytes(), &a); err != nil || a.Sent == nil || a.Queued == nil {
			t.Fatalf("answer %q has no sent or queued: %v", r.Body.String(), err)
		}
		out = append(out, answered{r.Code, fmt.Sprint("sent ", *a.Sent), *a.Queued})
	}
	send()
	var page struct{ View *review.View }
	if code := ask(t, h, "GET", "/api/documents/7/pages/1", "", &page); code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	said := fmt.Sprintf(`{"mark":%q,"comments":[{"from":3,"to":3,"quote":"申込書","said":"日付も"}]}`, page.View.Mark)
	if code := ask(t, h, "PUT", "/api/documents/7/pages/1/comments", said, nil); code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	send()
	return out
}

func TestOnlyADocumentUploadedAnewIsHandedOn(t *testing.T) {
	d := &recording{t: t}
	uploads(t, d)
	if got, want := d.said(), []string{"uploaded book.xlsx sent=0", "uploaded another.xlsx sent=0"}; !slices.Equal(got, want) {
		t.Errorf("calls %q, want %q", got, want)
	}
}

func TestCommentsAreHandedOnAroundTheirSending(t *testing.T) {
	d := &recording{t: t}
	sends(t, d)
	want := []string{"before book.xlsx sent=0", "before book.xlsx sent=0", "sent book.xlsx sent=1"}
	if got := d.said(); !slices.Equal(got, want) {
		t.Errorf("calls %q, want %q", got, want)
	}
}

// queuedOnly is answers with queued set wherever Deliveries were told, as a Deliveries that queues every call answers.
func queuedOnly(none []answered, told []bool) []answered {
	out := slices.Clone(none)
	for i := range out {
		out[i].queued = told[i]
	}
	return out
}

func TestTheAnswerSaysWhetherTheWorkWasQueued(t *testing.T) {
	var logged bytes.Buffer
	was := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(was) })
	failing := &recording{t: t, err: errors.New("herdr is down"), queued: true}
	for name, c := range map[string]struct {
		run  func(*testing.T, Deliveries) []answered
		told []bool // which answers follow a call that queues
	}{
		"upload": {uploads, []bool{true, false, true}},
		"send":   {sends, []bool{false, true}},
	} {
		none := c.run(t, nil)
		for _, a := range none {
			if a.queued {
				t.Errorf("%s: answers %v without deliveries, want nothing queued", name, none)
			}
		}
		if got := c.run(t, &recording{t: t}); !slices.Equal(got, none) {
			t.Errorf("%s: answers %v with deliveries that queue nothing, %v without", name, got, none)
		}
		if got, want := c.run(t, &recording{t: t, queued: true}), queuedOnly(none, c.told); !slices.Equal(got, want) {
			t.Errorf("%s: answers %v with deliveries that queue, want %v", name, got, want)
		}
		if got := c.run(t, failing); !slices.Equal(got, none) {
			t.Errorf("%s: answers %v with failing deliveries, %v without", name, got, none)
		}
	}
	if n := strings.Count(logged.String(), "herdr is down"); n != len(failing.said()) {
		t.Errorf("logged %d failures of %d calls:\n%s", n, len(failing.said()), logged.String())
	}
}

// stuckReviews can't take a reviewed mark off.
type stuckReviews struct{}

func (stuckReviews) SetReviewed(context.Context, int64, bool) (store.Document, error) {
	return store.Document{}, errors.New("the disk is full")
}

func TestCommentsSentAreHandedOnWhenTheReviewedMarkStays(t *testing.T) {
	_, w := withWork(t)
	d := &recording{t: t}
	h := New(Config{Host: host, Token: token, Documents: documents{docs: []store.Document{{ID: 7, Name: "book.xlsx", Work: string(w), Reviewed: true}}}, Reviews: stuckReviews{}, Deliveries: d, Screen: screen})
	var page struct{ View *review.View }
	if code := ask(t, h, "GET", "/api/documents/7/pages/1", "", &page); code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	said := fmt.Sprintf(`{"mark":%q,"comments":[{"from":3,"to":3,"quote":"申込書","said":"日付も"}]}`, page.View.Mark)
	if code := ask(t, h, "PUT", "/api/documents/7/pages/1/comments", said, nil); code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	if code := ask(t, h, "POST", "/api/documents/7/send", "", nil); code != http.StatusInternalServerError {
		t.Errorf("send: status %d, want 500 for the mark left on", code)
	}
	if got, want := d.said(), []string{"before book.xlsx sent=0", "sent book.xlsx sent=1"}; !slices.Equal(got, want) {
		t.Errorf("calls %q, want %q", got, want)
	}
}

func TestProgressSaysWhetherTheSlicingIsHanded(t *testing.T) {
	_, w := withWork(t)
	h := handler(documents{docs: []store.Document{{ID: 7, Name: "book.xlsx", Work: string(w), Handed: true}, {ID: 8, Name: "other.xlsx", Work: string(w)}}})
	for _, c := range []struct {
		id   string
		want bool
	}{{"7", true}, {"8", false}} {
		var p struct{ Handed *bool }
		if code := ask(t, h, "GET", "/api/documents/"+c.id+"/progress", "", &p); code != http.StatusOK || p.Handed == nil || *p.Handed != c.want {
			t.Errorf("progress of %s: status %d, handed %v; want 200, %v", c.id, code, p.Handed, c.want)
		}
		var one struct{ Progress struct{ Handed *bool } }
		if code := ask(t, h, "GET", "/api/documents/"+c.id, "", &one); code != http.StatusOK || one.Progress.Handed == nil || *one.Progress.Handed != c.want {
			t.Errorf("document %s: status %d, progress handed %v; want 200, %v", c.id, code, one.Progress.Handed, c.want)
		}
	}
}
