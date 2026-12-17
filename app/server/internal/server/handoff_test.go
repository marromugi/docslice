package server

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/marromugi/docslice/app/internal/dispatch"
	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/internal/review"
)

// withPane is an app whose one document, not written yet, is handed on through d, and asks it method on its handoff.
func withPane(t *testing.T, d Deliveries, method string) (int, string) {
	t.Helper()
	docs := documents{docs: []store.Document{{ID: 7, Name: "book.xlsx", Work: t.TempDir(), Kept: true}}}
	h := New(Config{Host: host, Token: token, Documents: docs, Deliveries: d, Screen: screen})
	r := httptest.NewRequest(method, "/"+token+"/api/documents/7/handoff", nil)
	r.Host = host
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code, strings.TrimSpace(w.Body.String())
}

func TestADocumentsPaneIsReadAndHandedOnAgain(t *testing.T) {
	lost := &recording{t: t, pane: dispatch.PaneLost, queued: true}
	code, body := withPane(t, lost, http.MethodGet)
	if want := `{"state":"lost","note":"","left":true,"again":true}`; code != http.StatusOK || body != want {
		t.Errorf("GET answers %d %s, want 200 %s", code, body, want)
	}
	code, body = withPane(t, lost, http.MethodPost)
	if want := `{"queued":true}`; code != http.StatusOK || body != want {
		t.Errorf("POST answers %d %s, want 200 %s", code, body, want)
	}
	if got, want := lost.said(), []string{"uploaded book.xlsx sent=0"}; !slices.Equal(got, want) {
		t.Errorf("told %q, want %q", got, want)
	}
}

func TestADocumentIsNotHandedOnAgainWhenItCantBe(t *testing.T) {
	for _, c := range []struct {
		name string
		d    Deliveries
		code int
	}{
		{"a job is on its way", &recording{t: t, pane: dispatch.PaneWorking, queued: true}, http.StatusConflict},
		{"herdr is away", &recording{t: t, pane: dispatch.PaneAway, queued: true}, http.StatusConflict},
		{"nothing is handed to herdr", noDeliveries{}, http.StatusConflict},
		{"herdr did not take it", &recording{t: t, pane: dispatch.PaneNone}, http.StatusConflict},
		{"herdr can't be asked", &recording{t: t, err: errors.New("refused")}, http.StatusBadGateway},
	} {
		if code, body := withPane(t, c.d, http.MethodPost); code != c.code {
			t.Errorf("%s: answers %d %s, want %d", c.name, code, body, c.code)
		}
	}
}

// askHandoff asks method of the handoff of document 7, which is doc with its WORK folder as h holds it.
func askHandoff(t *testing.T, doc store.Document, d Deliveries, method string) (int, string) {
	t.Helper()
	doc.ID, doc.Name = 7, "book.xlsx"
	h := New(Config{Host: host, Token: token, Documents: documents{docs: []store.Document{doc}}, Deliveries: d, Screen: screen})
	r := httptest.NewRequest(method, "/"+token+"/api/documents/7/handoff", nil)
	r.Host = host
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code, strings.TrimSpace(w.Body.String())
}

func TestAWaitingCommentIsHandedOnAsSentOnesAre(t *testing.T) {
	_, work := withWork(t)
	h := handler(documents{docs: []store.Document{{ID: 7, Name: "book.xlsx", Work: string(work)}}})
	var page struct{ View *review.View }
	if code := ask(t, h, "GET", "/api/documents/7/pages/1", "", &page); code != http.StatusOK {
		t.Fatalf("GET answers %d", code)
	}
	body := fmt.Sprintf(`{"mark":%q,"comments":[{"from":3,"to":3,"quote":"申込書","said":"日付も"}]}`, page.View.Mark)
	if code := ask(t, h, "PUT", "/api/documents/7/pages/1/comments", body, nil); code != http.StatusOK {
		t.Fatalf("PUT answers %d", code)
	}
	if code := ask(t, h, "POST", "/api/documents/7/send", "", nil); code != http.StatusOK {
		t.Fatalf("send answers %d", code)
	}
	d := &recording{t: t, pane: dispatch.PaneEnded, queued: true}
	if code, body := askHandoff(t, store.Document{Work: string(work), Kept: true}, d, http.MethodPost); code != http.StatusOK {
		t.Fatalf("POST answers %d %s", code, body)
	}
	if got, want := d.said(), []string{"before book.xlsx sent=1", "sent book.xlsx sent=1"}; !slices.Equal(got, want) {
		t.Errorf("told %q, want %q", got, want)
	}
}

func TestTheAnswerSaysWhyNothingCanBeHandedOn(t *testing.T) {
	for _, c := range []struct {
		name string
		kept bool
		d    Deliveries
		want string
	}{
		{"no copy of the file", false, &recording{t: t, pane: dispatch.PaneEnded}, `{"state":"ended","note":"","left":true,"again":false}`},
		{"nothing handed to herdr", true, noDeliveries{}, `{"state":"off","note":"","left":true,"again":false}`},
	} {
		if code, body := askHandoff(t, store.Document{Work: t.TempDir(), Kept: c.kept}, c.d, http.MethodGet); code != http.StatusOK || body != c.want {
			t.Errorf("%s: answers %d %s, want 200 %s", c.name, code, body, c.want)
		}
	}
}
