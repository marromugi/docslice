package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/app/internal/tidying"
)

// tidyFixture records a, b and c in the folder 帳票 and d in none, each with a document of page 1; a and d are reviewed.
func tidyFixture(t *testing.T) (dbPath, dir string, id map[string]int64) {
	t.Helper()
	ctx := context.Background()
	dir = t.TempDir()
	dbPath = filepath.Join(dir, "app.db")
	for _, name := range []string{"a", "b", "c", "d"} {
		if err := os.MkdirAll(filepath.Join(dir, name, "work", "p1"), 0o755); err != nil {
			t.Fatal(err)
		}
		mustAdd(t, dbPath, bookIn(t, filepath.Join(dir, name)), filepath.Join(dir, name, "work"), "added book.xlsx\n")
		put(t, filepath.Join(dir, name, "work", "pages.json"), `[{"n":1,"width":10,"height":10}]`)
		put(t, filepath.Join(dir, name, "work", "p1", "document.md"), "# 題名 "+name+"\n\n| 項目 | 値 |\n|---|---|\n| x | 1 |\n")
	}
	st, err := store.Open(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	docs, err := st.Documents(ctx)
	if err != nil {
		t.Fatal(err)
	}
	id = map[string]int64{}
	for _, d := range docs {
		name := filepath.Base(filepath.Dir(d.Work))
		id[name] = d.ID
		if name != "d" {
			if _, err := st.SetFolder(ctx, d.ID, "帳票"+name); err != nil { // one name each: a folder holds one book.xlsx
				t.Fatal(err)
			}
		}
		if name == "a" || name == "d" {
			if _, err := st.SetReviewed(ctx, d.ID, true); err != nil {
				t.Fatal(err)
			}
		}
	}
	return dbPath, dir, id
}

func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runTidy(t *testing.T, dbPath string, args ...string) (shownTidy, error) {
	t.Helper()
	var out bytes.Buffer
	err := tidy(context.Background(), dbPath, args, &out)
	var got shownTidy
	if err != nil {
		if out.Len() > 0 {
			t.Errorf("tidy %v failed and printed %s", args, out.String())
		}
		return got, err
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("tidy %v printed no JSON: %v\n%s", args, err, out.String())
	}
	return got, nil
}

func TestTidyFromStartToFinish(t *testing.T) {
	dbPath, dir, id := tidyFixture(t)
	got, err := runTidy(t, dbPath, "new", "帳票a", "表だけ", "見て")
	if err != nil || got.State != store.TidyLooking || got.Folder != "帳票a" || got.Wish != "表だけ 見て" || len(got.Documents) != 1 || got.Documents[0].Document != id["a"] || got.Documents[0].Work != filepath.Join(dir, "a", "work") || !got.Documents[0].Reviewed {
		t.Fatalf("new = %+v, %v", got, err)
	}
	file := filepath.Join(dir, "tidy.json")
	places := `[{"document":` + jsonOf(t, id["a"]) + `,"page":1,"words":["| 項目 |  値 |","題名\na"]}]`
	put(t, file, `{"proposals":[{"what":"見出しに","why":"w","places":`+places+`}],"noticed":[]}`)
	n := jsonOf(t, got.ID)
	if got, err = runTidy(t, dbPath, "propose", n, file); err != nil || got.State != store.TidyProposed || got.Proposals[0].N != 1 {
		t.Fatalf("propose = %+v, %v", got, err)
	}
	put(t, file, `{"answers":[{"n":1,"answer":"make"}]}`)
	if got, err = runTidy(t, dbPath, "answer", n, file); err != nil || got.State != store.TidyMaking {
		t.Fatalf("answer = %+v, %v", got, err)
	}
	if _, err := runTidy(t, dbPath, "new", "帳票a"); err == nil || !strings.Contains(err.Error(), "tidy drop "+n) {
		t.Errorf("new while one is made: %v; want the way to give it up", err)
	}
	if got, err = runTidy(t, dbPath, "result", n, "1", "made", "p1", "だけ"); err != nil || got.State != store.TidyFinished || got.Proposals[0].Said != "p1 だけ" {
		t.Fatalf("result = %+v, %v", got, err)
	}
	var out bytes.Buffer
	if err := tidy(context.Background(), dbPath, []string{"list"}, &out); err != nil || !strings.Contains(out.String(), "\n"+n+"\tfinished\t") || !strings.HasSuffix(out.String(), "\t\"帳票a\"\t\"book.xlsx\"\n") {
		t.Errorf("list = %q, %v", out.String(), err)
	}
	if got, err = runTidy(t, dbPath, "show", n); err != nil || got.State != store.TidyFinished {
		t.Errorf("show = %+v, %v", got, err)
	}
}

func jsonOf(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestTidyTakesOnlyWhatAPersonIsDoneWith(t *testing.T) {
	dbPath, dir, id := tidyFixture(t)
	ctx := context.Background()
	st, err := store.Open(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	// c is reviewed too, with a comment nothing was done about.
	if _, err := st.SetReviewed(ctx, id["c"], true); err != nil {
		t.Fatal(err)
	}
	st.Close()
	put(t, filepath.Join(dir, "c", "work", "p1", "document.comments.json"), `[{"id":1,"from":1,"to":1,"said":"直して","sent":true}]`)
	for target, why := range map[string]string{
		"帳票b":                           "book.xlsx: not marked reviewed",
		"帳票c":                           "book.xlsx: 1 comments have no answer yet",
		"無い":                            "is no folder on the screen",
		"":                              "is no folder on the screen",
		filepath.Join(dir, "b", "work"): "book.xlsx: not marked reviewed",
	} {
		if _, err := runTidy(t, dbPath, "new", target); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("new %q: %v; want %q", target, err, why)
		}
	}
	if got, err := runTidy(t, dbPath, "new", filepath.Join(dir, "d", "work")); err != nil || got.Folder != "" || got.Documents[0].Document != id["d"] {
		t.Errorf("new of one WORK = %+v, %v", got, err)
	}
	if err := os.Rename(filepath.Join(dir, "d", "work"), filepath.Join(dir, "d", "moved")); err != nil {
		t.Fatal(err)
	}
	if _, err := runTidy(t, dbPath, "new", filepath.Join(dir, "d", "work")); err == nil || !strings.Contains(err.Error(), "its WORK folder is gone") {
		t.Errorf("new of one whose WORK is gone: %v", err)
	}
	// In a folder of several, the rest are tidied and those left out are told of.
	other := filepath.Join(dir, "e.pptx")
	put(t, other, "e")
	mustAdd(t, dbPath, other, filepath.Join(dir, "e"), "added e.pptx\n")
	if st, err = store.Open(ctx, dbPath); err != nil {
		t.Fatal(err)
	}
	docs, err := st.Documents(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetFolder(ctx, docs[0].ID, "帳票a"); err != nil {
		t.Fatal(err)
	}
	st.Close()
	if got, err := runTidy(t, dbPath, "new", "帳票a"); err != nil || len(got.Documents) != 1 || len(got.LeftOut) != 1 || got.LeftOut[0] != (tidying.LeftOut{Name: "e.pptx", Why: "not marked reviewed"}) {
		t.Errorf("new of a folder half reviewed = %+v, %v", got, err)
	}
}

func TestProposalsThatDoNotMatchThePagesAreToldOfAtOnce(t *testing.T) {
	dbPath, dir, id := tidyFixture(t)
	started, err := runTidy(t, dbPath, "new", "帳票a")
	if err != nil {
		t.Fatal(err)
	}
	file, n, a, b := filepath.Join(dir, "tidy.json"), jsonOf(t, started.ID), jsonOf(t, id["a"]), jsonOf(t, id["b"])
	put(t, file, `{"proposals":[
		{"what":"","why":"w","places":[{"document":`+a+`,"page":1,"words":["無い言葉",""]}]},
		{"what":"x","why":"w","options":[{"name":"A"}],"places":[{"document":`+a+`,"page":2,"words":["x"]},{"document":`+b+`,"page":1,"words":["x"]}]},
		{"what":"x","why":"w","options":[{"name":"A"},{"name":""}],"places":[]},
		{"what":"x","why":"w","places":[{"document":`+a+`,"page":1,"words":[]}]}],
		"noticed":[{"document":`+a+`,"page":1,"words":["題名"],"said":""},{"document":`+a+`,"page":1,"words":[],"said":"x"}]}`)
	_, err = runTidy(t, dbPath, "propose", n, file)
	if err == nil {
		t.Fatal("proposals that do not match were taken")
	}
	for _, want := range []string{
		"proposal 1: what and why", `proposal 1: book.xlsx page 1 has no "無い言葉"`, `proposal 1: book.xlsx page 1 has no ""`,
		"proposal 2: one option is no choice", "proposal 2: book.xlsx has no document of page 2", "proposal 2: document " + b + " is not in",
		"proposal 3: an option has no name", "proposal 3: no place", "proposal 4: no words", "noticed 1: said is empty", "noticed 2: no words",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error lacks %q:\n%v", want, err)
		}
	}
	for text, want := range map[string]string{`{"proposal":[]}`: "unknown field", `{"proposals":[]} {}`: "something follows", `{}`: "has no proposals", `null`: "has no proposals"} {
		put(t, file, text)
		if _, err := runTidy(t, dbPath, "propose", n, file); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("propose %s: %v; want %q", text, err, want)
		}
	}
	if got, err := runTidy(t, dbPath, "show", n); err != nil || got.State != store.TidyLooking || len(got.Proposals) != 0 {
		t.Errorf("after refused proposals = %+v, %v", got, err)
	}
	if got, err := runTidy(t, dbPath, "drop", n); err != nil || got.State != store.TidyDropped {
		t.Errorf("drop = %+v, %v", got, err)
	}
}

func TestAChangeOfThePersonsOwnHasToBeOnAPage(t *testing.T) {
	dbPath, dir, id := tidyFixture(t)
	started, err := runTidy(t, dbPath, "new", "帳票a")
	if err != nil {
		t.Fatal(err)
	}
	file, n, a := filepath.Join(dir, "tidy.json"), jsonOf(t, started.ID), jsonOf(t, id["a"])
	put(t, file, `{"proposals":[{"what":"x","why":"w","places":[{"document":`+a+`,"page":1,"words":["題名"]}]}]}`)
	if _, err := runTidy(t, dbPath, "propose", n, file); err != nil {
		t.Fatal(err)
	}
	own := func(page, words string) string {
		return `{"answers":[{"n":1,"answer":"skip"}],"own":[{"said":"直して","places":[{"document":` + a + `,"page":` + page + `,"words":[` + words + `]}]}]}`
	}
	for text, want := range map[string]string{own("99", ""): "no document of page 99", own("1", `"無い"`): `has no "無い"`} {
		put(t, file, text)
		if _, err := runTidy(t, dbPath, "answer", n, file); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("answer %s: %v; want %q", text, err, want)
		}
	}
	put(t, file, own("1", ""))
	if got, err := runTidy(t, dbPath, "answer", n, file); err != nil || got.State != store.TidyMaking {
		t.Errorf("answer with a whole page = %+v, %v", got, err)
	}
}

func TestTidyAsACommand(t *testing.T) {
	dbPath, _, _ := tidyFixture(t)
	ctx, stop := context.WithTimeout(context.Background(), 20*time.Second) // were tidy not known, the server would start and stay
	defer stop()
	cmd := exec.CommandContext(ctx, os.Args[0], "-db", dbPath, "tidy", "new", "帳票a")
	cmd.Env = append(os.Environ(), asProgram+"=1")
	out, err := cmd.Output()
	var got shownTidy
	if err != nil || json.Unmarshal(out, &got) != nil || got.State != store.TidyLooking {
		t.Errorf("tidy new as a command: %v\n%s", err, out)
	}
}

func TestTidyTellsHowItIsWritten(t *testing.T) {
	dbPath, _, _ := tidyFixture(t)
	for _, args := range [][]string{{}, {"new"}, {"show"}, {"show", "x"}, {"show", "1", "2"}, {"result", "1", "x", "made"}, {"redo", "1"}} {
		if _, err := runTidy(t, dbPath, args...); err == nil || !strings.Contains(err.Error(), "usage:") {
			t.Errorf("tidy %v: %v; want how it is written", args, err)
		}
	}
}

func TestTidyShowSaysWhetherAPaneHasIt(t *testing.T) {
	dbPath, _, _ := tidyFixture(t)
	st, err := store.Open(context.Background(), dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	started, err := runTidy(t, dbPath, "new", "帳票a")
	if err != nil || started.Handed {
		t.Fatalf("new = %+v, %v; want it with no pane", started, err)
	}
	if err := st.QueueTidy(context.Background(), started.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	if got, err := runTidy(t, dbPath, "show", "1"); err != nil || !got.Handed {
		t.Errorf("show = %+v, %v; want it handed", got, err)
	}
}

// The lines Claude Code tidies by name the database -db named: with another's, they would be of that one's tidying.
func TestTheLinesOfATidyingNameTheAppsDatabase(t *testing.T) {
	dbPath, _, id := tidyFixture(t)
	h := newHerdrAt(t, "s")
	ask := func(t *testing.T, u *url.URL, method, path, body string, into any) {
		t.Helper()
		req, err := http.NewRequest(method, u.String()+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", "http://"+u.Host)
		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if err := json.NewDecoder(res.Body).Decode(into); err != nil || res.StatusCode != http.StatusOK {
			t.Fatalf("%s %s: status %d, %v", method, path, res.StatusCode, err)
		}
	}
	body := fmt.Sprintf(`{"document":%d}`, id["a"])

	away := defaults(t)
	away.herdrSession = "none"
	u, stop := startRunWith(t, dbPath, away)
	var pasted struct{ Command string }
	ask(t, u, "POST", "api/tidies", body, &pasted)
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	if want := "/docslice:tidy --db " + dbPath + " "; !strings.HasPrefix(pasted.Command, want) {
		t.Errorf("with herdr away, the line is %q, want it to start with %q", pasted.Command, want)
	}

	o := defaults(t)
	o.herdrSession = "s"
	u, stop = startRunWith(t, dbPath, o)
	defer stop()
	var started struct{ Tidy struct{ ID int64 } }
	ask(t, u, "POST", "api/tidies", body, &started)
	want := fmt.Sprintf("/docslice:tidy --db %s --id %d", dbPath, started.Tidy.ID)
	var handoff struct{ Command string }
	ask(t, u, "GET", fmt.Sprintf("api/tidies/%d/handoff", started.Tidy.ID), "", &handoff)
	if handoff.Command != want {
		t.Errorf("the tidying's line is %q, want %q", handoff.Command, want)
	}
	h.params(t, "agent.start")
	st := openTestStore(t, dbPath)
	var j store.Job
	for range 100 { // the job is recorded as started after herdr answers
		var err error
		if j, _, err = st.CurrentTidy(context.Background(), started.Tidy.ID); err != nil {
			t.Fatal(err)
		}
		if j.Line != "" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if j.Line != want {
		t.Errorf("the pane's line is %q, want %q", j.Line, want)
	}
}
