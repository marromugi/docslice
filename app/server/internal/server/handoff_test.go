package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/marromugi/docslice/app/internal/dispatch"
	"github.com/marromugi/docslice/app/internal/store"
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
