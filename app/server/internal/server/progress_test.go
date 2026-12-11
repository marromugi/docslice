package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/marromugi/docslice/app/internal/events"
	"github.com/marromugi/docslice/app/internal/store"
)

// withRuns opens a fresh database holding one document per events.jsonl given, reads each in, and returns the
// handler over it with the documents' ids in order.
func withRuns(t *testing.T, files ...string) (http.Handler, []int64) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "app.db")
	st, err := store.Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ids := []int64{}
	for _, lines := range files {
		work := t.TempDir()
		if err := os.WriteFile(filepath.Join(work, events.File), []byte(lines), 0o644); err != nil {
			t.Fatal(err)
		}
		var id int64
		err := db.QueryRow("INSERT INTO documents (name, work, created_at) VALUES ('book.xlsx', ?, '2026-12-11T10:00:00Z') RETURNING id", work).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	(&events.Watcher{Records: st}).Pass(context.Background())
	return New(Config{Host: host, Token: token, Documents: st, Screen: screen}), ids
}

func progressOf(t *testing.T, h http.Handler, doc int64) map[string]any {
	t.Helper()
	res := get(t, h, host, "/"+token+"/api/documents/"+strconv.FormatInt(doc, 10)+"/progress")
	b := body(t, res)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("progress of %d: status %d, %s", doc, res.StatusCode, b)
	}
	if ct := res.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(b), &got); err != nil {
		t.Fatalf("decode %s: %v", b, err)
	}
	return got
}

func want(t *testing.T, got map[string]any, wantJSON string) {
	t.Helper()
	var w map[string]any
	if err := json.Unmarshal([]byte(wantJSON), &w); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, w) {
		g, _ := json.Marshal(got)
		t.Errorf("progress =\n%s\nwant\n%s", g, wantJSON)
	}
}

const (
	gridDone = `{"v":1,"at":"2026-12-11T10:18:46.837Z","run":"160c499371f0dcfb","cmd":"grid","event":"start","pages":[1,2,3],"left_out":[]}
{"v":1,"at":"2026-12-11T10:18:48.253Z","run":"160c499371f0dcfb","cmd":"grid","event":"page","page":1,"files":["grid.png","facts.md"],"chart_only":false,"sheet":true,"name":"Data","hidden":false}
{"v":1,"at":"2026-12-11T10:18:48.936Z","run":"160c499371f0dcfb","cmd":"grid","event":"page","page":2,"files":["grid.png","facts.md"],"chart_only":false,"sheet":true,"name":"Secret","hidden":true}
{"v":1,"at":"2026-12-11T10:18:48.936Z","run":"160c499371f0dcfb","cmd":"grid","event":"page","page":3,"files":[],"chart_only":true,"sheet":false,"name":"","hidden":false}
{"v":1,"at":"2026-12-11T10:18:48.936Z","run":"160c499371f0dcfb","cmd":"grid","event":"done"}
`
	buildRunning = `{"v":1,"at":"2026-12-11T10:18:48.940Z","run":"352f63ba94d1c30e","cmd":"build","event":"start","pages":[1,2,3],"left_out":[]}
{"v":1,"at":"2026-12-11T10:18:48.941Z","run":"352f63ba94d1c30e","cmd":"build","event":"page","page":1,"chart_only":false,"chart_drawn":false,"no_areas":true,"report":null}
`
	arrangeFailed = `{"v":1,"at":"2026-12-11T10:20:00.000Z","run":"aaaaaaaaaaaaaaaa","cmd":"arrange apply","event":"start"}
{"v":1,"at":"2026-12-11T10:20:00.004Z","run":"aaaaaaaaaaaaaaaa","cmd":"arrange apply","event":"failed","error":"read outline.json: no such file"}
`
)

func TestProgressOfAFinishedRun(t *testing.T) {
	h, ids := withRuns(t, gridDone)
	want(t, progressOf(t, h, ids[0]), `{"state":"done","running":0,"done":1,"failed":0,"skippedLines":0,"runs":[
		{"run":"160c499371f0dcfb","cmd":"grid","state":"done","startedAt":"2026-12-11T10:18:46.837Z","lastAt":"2026-12-11T10:18:48.936Z",
		 "endedAt":"2026-12-11T10:18:48.936Z","error":null,"pages":[1,2,3],"pagesDone":[1,2,3]}]}`)
}

func TestProgressOfARunningRun(t *testing.T) {
	h, ids := withRuns(t, gridDone+buildRunning)
	want(t, progressOf(t, h, ids[0]), `{"state":"running","running":1,"done":1,"failed":0,"skippedLines":0,"runs":[
		{"run":"352f63ba94d1c30e","cmd":"build","state":"running","startedAt":"2026-12-11T10:18:48.94Z","lastAt":"2026-12-11T10:18:48.941Z",
		 "endedAt":null,"error":null,"pages":[1,2,3],"pagesDone":[1]},
		{"run":"160c499371f0dcfb","cmd":"grid","state":"done","startedAt":"2026-12-11T10:18:46.837Z","lastAt":"2026-12-11T10:18:48.936Z",
		 "endedAt":"2026-12-11T10:18:48.936Z","error":null,"pages":[1,2,3],"pagesDone":[1,2,3]}]}`)
}

func TestProgressOfAFailedRun(t *testing.T) {
	h, ids := withRuns(t, gridDone+arrangeFailed+"not a line\n")
	want(t, progressOf(t, h, ids[0]), `{"state":"failed","running":0,"done":1,"failed":1,"skippedLines":1,"runs":[
		{"run":"aaaaaaaaaaaaaaaa","cmd":"arrange apply","state":"failed","startedAt":"2026-12-11T10:20:00Z","lastAt":"2026-12-11T10:20:00.004Z",
		 "endedAt":"2026-12-11T10:20:00.004Z","error":"read outline.json: no such file","pages":null,"pagesDone":[]},
		{"run":"160c499371f0dcfb","cmd":"grid","state":"done","startedAt":"2026-12-11T10:18:46.837Z","lastAt":"2026-12-11T10:18:48.936Z",
		 "endedAt":"2026-12-11T10:18:48.936Z","error":null,"pages":[1,2,3],"pagesDone":[1,2,3]}]}`)
}

func TestProgressOfADocumentWithNoRuns(t *testing.T) {
	h, ids := withRuns(t, "")
	want(t, progressOf(t, h, ids[0]), `{"state":"none","running":0,"done":0,"failed":0,"skippedLines":0,"runs":[]}`)
}

func TestProgressIsPerDocument(t *testing.T) {
	h, ids := withRuns(t, gridDone, arrangeFailed)
	if got := progressOf(t, h, ids[0])["state"]; got != "done" {
		t.Errorf("first document's state = %v, want done", got)
	}
	if got := progressOf(t, h, ids[1])["state"]; got != "failed" {
		t.Errorf("second document's state = %v, want failed", got)
	}
}

func TestProgressOfNoSuchDocument(t *testing.T) {
	h, ids := withRuns(t, gridDone)
	for _, id := range []string{strconv.FormatInt(ids[0]+1, 10), "x", "1.0", "99999999999999999999"} {
		res := get(t, h, host, "/"+token+"/api/documents/"+id+"/progress")
		if b := body(t, res); res.StatusCode != http.StatusNotFound || b != "there is no such document\n" {
			t.Errorf("progress of %s: %d %q, want 404 there is no such document", id, res.StatusCode, b)
		}
	}
}

type failingProgress struct{ documents }

func (failingProgress) Progress(context.Context, int64) (store.Progress, error) {
	return store.Progress{}, errors.New("disk I/O error at /secret/path")
}

func TestReportsAFailedProgressWithoutItsCause(t *testing.T) {
	h := New(Config{Host: host, Token: token, Documents: failingProgress{}, Screen: screen})
	res := get(t, h, host, "/"+token+"/api/documents/1/progress")
	if b := body(t, res); res.StatusCode != http.StatusInternalServerError || strings.Contains(b, "secret") {
		t.Errorf("status %d, body %q; want 500 without the cause", res.StatusCode, b)
	}
}

func TestProgressReadsOnlyThePagesKeyOfAStart(t *testing.T) {
	h, ids := withRuns(t, `{"v":1,"at":"2026-12-11T10:18:01.000Z","run":"a","cmd":"build","event":"start","Pages":"x"}`+"\n")
	got := progressOf(t, h, ids[0])
	if runs, _ := got["runs"].([]any); len(runs) != 1 || runs[0].(map[string]any)["pages"] != nil {
		t.Errorf("progress = %v, want one run with pages null", got)
	}
}
