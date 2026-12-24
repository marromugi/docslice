package server

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/marromugi/docslice/app/internal/dispatch"
	"github.com/marromugi/docslice/app/internal/store"
)

func newTidyApp(t *testing.T) (http.Handler, *store.Store) { return newTidyAppWith(t, nil) }

// newTidyAppWith is newTidyApp handing work to deliveries.
func newTidyAppWith(t *testing.T, deliveries Deliveries) (http.Handler, *store.Store) {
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
		if _, err := st.StartTidy(ctx, "帳票", []int64{d.ID}, "表だけ", store.Haiku, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	for name, text := range map[string]string{"pages.json": `[{"n":1},{"n":2}]`, "tidy-2.pages": "2", "p2/work/before-2.md": "前の題名[^1]\n\n[^1]: 注\n"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(work, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(work, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	page := store.TidyPage{Document: d.ID, Page: 2, What: "見出しにした", Look: []store.Look{{Said: "迷った"}}}
	if _, err := st.Written(ctx, 2, []store.TidyPage{page}, []store.Noticed{{Place: store.Place{Document: d.ID, Page: 2}, Said: "値が合わない"}}, time.Now()); err != nil {
		t.Fatal(err)
	}
	cli := func(context.Context, ...string) (string, int, error) { return "", 0, nil }
	return New(Config{Host: host, Token: token, Documents: st, Tidies: st, CLI: cli, Deliveries: deliveries, Screen: screen}), st
}

func TestATidyingIsReadAndAnswered(t *testing.T) {
	h, st := newTidyApp(t)
	list, err := json.Marshal(answer(t, h, "GET", "/api/tidies", "", http.StatusOK))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"id":2`, `"folder":"帳票"`, `"wish":"表だけ"`, `"model":"haiku"`, `"state":"review"`, `"name":"a.xlsx"`, `"words":[]`, `"compared":[]`, `"said":"値が合わない"`} {
		if !strings.Contains(string(list), want) {
			t.Errorf("list = %s; want %s", list, want)
		}
	}
	if strings.Contains(string(list), `"dropped"`) {
		t.Errorf("list = %s; want none given up", list)
	}
	before, _ := json.Marshal(answer(t, h, "GET", "/api/documents/1/pages/2/before/2", "", http.StatusOK))
	if !strings.Contains(string(before), "前の題名") || !strings.Contains(string(before), `"text":"注"`) {
		t.Errorf("before = %s", before)
	}
	refused(t, h, "GET", "/api/documents/1/pages/2/before/1", "", http.StatusNotFound, "not kept")
	if got := answer(t, h, "POST", "/api/tidies/2/answers", `{"answers":[{"n":1,"answer":"back"}]}`, http.StatusOK)["tidy"].(map[string]any); got["state"] != "finished" {
		t.Errorf("answered = %v", got)
	}
	now, err := os.ReadFile(filepath.Join(workOf(t, st), "p2", "document.md"))
	if err != nil || !strings.Contains(string(now), "前の題名") {
		t.Errorf("the page put back = %s, %v", now, err)
	}
}

func workOf(t *testing.T, st *store.Store) string {
	t.Helper()
	d, err := st.Document(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	return d.Work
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
		{"POST", "/api/tidies/2/answers", `{"answers":[]}`, http.StatusConflict, "1 has no answer"},
		{"POST", "/api/tidies/1/drop", "", http.StatusConflict, "dropped already"},
	} {
		if w := call(t, h, c.method, host, "/"+token+c.path, c.body); w.Code != c.status || !strings.Contains(w.Body.String(), c.said) {
			t.Errorf("%s %s %s = %d %q; want %d and %q", c.method, c.path, c.body, w.Code, w.Body, c.status, c.said)
		}
	}
	if got, err := st.Tidy(context.Background(), 2); err != nil || got.State != store.TidyReview {
		t.Errorf("after refusals = %+v, %v; want it still to review", got, err)
	}
}

func TestATidyingStartedOnTheScreenIsHandedOn(t *testing.T) {
	d := &recording{t: t, queued: true, pane: dispatch.PaneNone}
	h, st := newTidyAppWith(t, d)
	if _, err := st.SetFolder(context.Background(), 1, "帳票"); err != nil {
		t.Fatal(err)
	}
	got := answer(t, h, "POST", "/api/tidies", `{"folder":"帳票","wish":" 表だけ ","model":"sonnet"}`, http.StatusOK)["tidy"].(map[string]any)
	if got["id"] != 3.0 || got["state"] != "writing" || got["folder"] != "帳票" || got["wish"] != "表だけ" || got["model"] != "sonnet" {
		t.Errorf("started %v", got)
	}
	got = answer(t, h, "POST", "/api/tidies", `{"document":1,"wish":""}`, http.StatusOK)["tidy"].(map[string]any)
	if got["id"] != 4.0 || got["folder"] != "" {
		t.Errorf("started %v; want one of the document alone", got)
	}
	if got := answer(t, h, "GET", "/api/tidies/4/handoff", "", http.StatusOK); got["left"] != true || got["again"] != true {
		t.Errorf("handoff = %v; want it can be handed on again", got)
	}
	answer(t, h, "POST", "/api/tidies/4/handoff", "", http.StatusOK)
	if got, want := d.said(), []string{"tidy 3", "tidy 4", "tidy 4"}; !slices.Equal(got, want) {
		t.Errorf("told %q, want %q", got, want)
	}
}

func TestATidyingIsNotStartedWhenItCantBe(t *testing.T) {
	taking := func() *recording { return &recording{t: t, queued: true, pane: dispatch.PaneWorking} }
	for _, c := range []struct {
		name, body string
		d          *recording
		reviewed   bool
		code       int
	}{
		{"herdr takes no work", `{"document":1}`, &recording{t: t}, true, http.StatusOK},
		{"no such model", `{"document":1,"model":"opus"}`, taking(), true, http.StatusBadRequest},
		{"nothing is named", `{"wish":"x"}`, taking(), true, http.StatusBadRequest},
		{"both are named", `{"folder":"a","document":1}`, taking(), true, http.StatusBadRequest},
		{"no such folder", `{"folder":"無い"}`, taking(), true, http.StatusNotFound},
		{"not reviewed", `{"document":1}`, taking(), false, http.StatusConflict},
	} {
		h, st := newTidyAppWith(t, c.d)
		if _, err := st.SetReviewed(context.Background(), 1, c.reviewed); err != nil {
			t.Fatal(err)
		}
		if w := call(t, h, "POST", host, "/"+token+"/api/tidies", c.body); w.Code != c.code {
			t.Errorf("%s: answers %d %s, want %d", c.name, w.Code, w.Body, c.code)
		}
		if all, err := st.Tidies(context.Background()); err != nil || len(all) != 2 || all[0].State != store.TidyReview {
			t.Errorf("%s: the tidyings are %v, %v; want the review still waiting", c.name, all, err)
		}
		if got := c.d.said(); len(got) != 0 {
			t.Errorf("%s: told %q", c.name, got)
		}
	}
}

func TestWhatWasAskedIsHandedOnOnceAndNothingWhenAllWasKept(t *testing.T) {
	for _, c := range []struct {
		answers string
		want    []string
	}{{`{"answers":[{"n":1,"answer":"change","said":"直して"}]}`, []string{"tidy 2"}}, {`{"answers":[{"n":1,"answer":"keep"}]}`, nil}} {
		d := &recording{t: t, queued: true, pane: dispatch.PaneWorking}
		h, _ := newTidyAppWith(t, d)
		answer(t, h, "POST", "/api/tidies/2/answers", c.answers, http.StatusOK)
		refused(t, h, "POST", "/api/tidies/2/answers", c.answers, http.StatusConflict, "already")
		refused(t, h, "POST", "/api/tidies/2/handoff", "", http.StatusConflict, "nothing to hand") // a pane is at it, or nothing is left
		if got := d.said(); !slices.Equal(got, c.want) {
			t.Errorf("after %s told %q, want %q", c.answers, got, c.want)
		}
	}
}

func TestTheLineToPasteIsGivenWhenHerdrTakesNoWork(t *testing.T) {
	h, _ := newTidyApp(t)
	if got := answer(t, h, "POST", "/api/tidies", `{"document":1,"wish":"表だけ"}`, http.StatusOK); got["tidy"] != nil || !strings.HasSuffix(got["command"].(string), "/a '表だけ'") {
		t.Errorf("answered %v", got)
	}
	if got := answer(t, h, "GET", "/api/tidies/2/handoff", "", http.StatusOK); got["state"] != "off" || got["left"] != false || got["command"] != "/docslice:tidy --id 2" {
		t.Errorf("handoff = %v; want nothing left while the person has to answer", got)
	}
}
