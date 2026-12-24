package server

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/marromugi/docslice/app/internal/store"
)

func newTidyApp(t *testing.T) (http.Handler, *store.Store) {
	t.Helper()
	ctx := context.Background()
	base := t.TempDir()
	work := filepath.Join(base, "a")
	if err := os.MkdirAll(filepath.Join(work, "p2"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(work, "p2", "document.md"), []byte("題名"), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(ctx, filepath.Join(base, "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	d, _, err := st.Add(ctx, store.NewDocument{Name: "a.xlsx", File: "/d/a.xlsx", Work: work, SHA256: "a", CreatedAt: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetReviewed(ctx, d.ID, true); err != nil {
		t.Fatal(err)
	}
	for range 2 { // the first is dropped by the second
		if _, err := st.StartTidy(ctx, "帳票", []int64{d.ID}, "表だけ", time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	places := []store.Place{{Document: d.ID, Page: 1, Words: []string{"題名"}}, {Document: d.ID, Page: 2, Words: []string{"題名"}}}
	if _, err := st.Propose(ctx, 2, []store.Proposal{{What: "見出しにする", Why: "題名なので", Example: "## 題名", Places: places}}, []store.Noticed{{Place: places[1], Said: "値が合わない"}}, time.Now()); err != nil {
		t.Fatal(err)
	}
	return New(Config{Host: host, Token: token, Documents: st, Tidies: st, Screen: screen}), st
}

func TestATidyingIsReadAndAnswered(t *testing.T) {
	h, _ := newTidyApp(t)
	list, err := json.Marshal(answer(t, h, "GET", "/api/tidies", "", http.StatusOK))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"id":2`, `"folder":"帳票"`, `"wish":"表だけ"`, `"state":"proposed"`, `"name":"a.xlsx"`, `"options":[]`, `"said":"値が合わない"`} {
		if !strings.Contains(string(list), want) {
			t.Errorf("list = %s; want %s", list, want)
		}
	}
	if strings.Contains(string(list), `"dropped"`) {
		t.Errorf("list = %s; want none given up", list)
	}
	got := answer(t, h, "POST", "/api/tidies/2/answers", `{"answers":[{"n":1,"answer":"make","except":[2]}],"own":[{"said":"注記を下へ","places":[{"document":1,"page":2}]}]}`, http.StatusOK)
	tidy, _ := got["tidy"].(map[string]any)
	proposals, _ := tidy["proposals"].([]any)
	if tidy["state"] != "making" || len(proposals) != 2 {
		t.Fatalf("answered = %v; want it making two", tidy)
	}
	own, _ := json.Marshal(proposals[1])
	if !strings.Contains(string(own), `"own":true`) || !strings.Contains(string(own), `"words":[]`) {
		t.Errorf("the person's own = %s", own)
	}
	if again := answer(t, h, "GET", "/api/tidies/2", "", http.StatusOK); again["tidy"].(map[string]any)["state"] != "making" {
		t.Errorf("read again = %v", again)
	}
	if dropped := answer(t, h, "POST", "/api/tidies/2/drop", "", http.StatusOK); dropped["tidy"].(map[string]any)["state"] != "dropped" {
		t.Errorf("dropped = %v", dropped)
	}
}

func TestATidyingRefusesWhatItCannotTake(t *testing.T) {
	h, st := newTidyApp(t)
	for _, c := range []struct {
		method, path, body string
		status             int
		said               string
	}{
		{"GET", "/api/tidies/9", "", http.StatusNotFound, "no such tidying"},
		{"GET", "/api/tidies/x", "", http.StatusNotFound, "no such tidying"},
		{"POST", "/api/tidies/9/answers", `{}`, http.StatusNotFound, "no such tidying"},
		{"POST", "/api/tidies/2/answers", `nothing`, http.StatusBadRequest, `{"answers"`},
		{"POST", "/api/tidies/2/answers", `{"answers":[]}`, http.StatusConflict, "proposal 1 has no answer"},
		{"POST", "/api/tidies/2/answers", `{"answers":[{"n":1,"answer":"skip"}],"own":[{"said":"x","places":[{"document":1,"page":0}]}]}`, http.StatusConflict, "not there any more"},
		{"POST", "/api/tidies/1/drop", "", http.StatusConflict, "dropped already"},
	} {
		if w := call(t, h, c.method, host, "/"+token+c.path, c.body); w.Code != c.status || !strings.Contains(w.Body.String(), c.said) {
			t.Errorf("%s %s %s = %d %q; want %d and %q", c.method, c.path, c.body, w.Code, w.Body, c.status, c.said)
		}
	}
	if got, err := st.Tidy(context.Background(), 2); err != nil || got.State != store.TidyProposed {
		t.Errorf("after refusals = %+v, %v; want it still proposed", got, err)
	}
}
