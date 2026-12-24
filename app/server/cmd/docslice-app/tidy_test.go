package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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

// comparing stands in for docslice: it finds a page of other length wanting, in the words docslice compare uses, and puts
// joined in the document joined.
func comparing(_ context.Context, args ...string) (string, int, error) {
	if args[0] == "join" {
		return "", 0, os.WriteFile(filepath.Join(args[1], "document.md"), []byte("joined"), 0o644)
	}
	a, err := os.ReadFile(args[1])
	b, err2 := os.ReadFile(args[2])
	if err := errors.Join(err, err2); err != nil || len(a) == len(b) {
		return "# 合格\n", 0, err
	}
	return "# 不合格: 確かめる所 1\n## 前より減ったか、無くなった言葉: 1\n- 3 行: x\n## 前に無かった言葉: 0\n\n# 知らせ（合否に入らない）\n## 記号: 1\n- |\n", 1, nil
}

func runTidy(t *testing.T, dbPath string, args ...string) (shownTidy, error) {
	t.Helper()
	var out bytes.Buffer
	err := tidy(context.Background(), dbPath, comparing, args, &out)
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
	page := filepath.Join(dir, "a", "work", "p1", "document.md")
	first, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	got, err := runTidy(t, dbPath, "new", "--model", "sonnet", "帳票a", "表だけ", "見て")
	if err != nil || got.State != store.TidyWriting || got.Folder != "帳票a" || got.Wish != "表だけ 見て" || got.Model != store.Sonnet || len(got.Documents) != 1 || got.Documents[0].Work != filepath.Join(dir, "a", "work") {
		t.Fatalf("new = %+v, %v", got, err)
	}
	put(t, page, "# 題名 a\n\n書きかけ\n")
	if got, err = runTidy(t, dbPath, "new", "帳票a"); err != nil || got.Model != store.Haiku {
		t.Fatalf("new again = %+v, %v", got, err)
	}
	if now, _ := os.ReadFile(page); string(now) != string(first) {
		t.Errorf("a page of the tidying dropped = %s; want it as it was before", now)
	}
	n, a, file := jsonOf(t, got.ID), jsonOf(t, id["a"]), filepath.Join(dir, "tidy.json")
	put(t, page, "# 題名 a\n\n- 項目: x\n")
	put(t, file, `{"pages":[]}`)
	if _, err := runTidy(t, dbPath, "written", n, file); err == nil || !strings.Contains(err.Error(), "page 1 was changed, and what is not told") {
		t.Errorf("a changed page left out: %v", err)
	}
	put(t, file, `{"pages":[{"document":`+a+`,"page":1,"what":"箇条書きに","look":[{"words":["無い"],"said":"迷った"}]}]}`)
	if _, err := runTidy(t, dbPath, "written", n, file); err == nil || !strings.Contains(err.Error(), `has no "無い"`) {
		t.Errorf("words not on the page: %v", err)
	}
	put(t, file, `{"pages":[{"document":`+a+`,"page":1,"what":"箇条書きに","look":[{"words":["項目: x"],"said":"迷った"}]}]}`)
	other := filepath.Join(dir, "other.json")
	put(t, other, `{"noticed":[{"document":`+a+`,"page":1,"words":[],"said":"合わない"}]}`)
	if got, err = runTidy(t, dbPath, "written", n, file, other); err != nil || got.State != store.TidyReview || len(got.Noticed) != 1 || len(got.Pages[0].Compared) != 1 || got.Pages[0].Compared[0] != "前より減ったか、無くなった言葉: 3 行: x" {
		t.Fatalf("written = %+v, %v", got, err)
	}
	put(t, file, `{"answers":[{"n":1,"answer":"change","said":"表に"}]}`)
	if got, err = runTidy(t, dbPath, "answer", n, file); err != nil || got.State != store.TidyRedoing {
		t.Fatalf("answer = %+v, %v", got, err)
	}
	if _, err := runTidy(t, dbPath, "new", "帳票a"); err == nil || !strings.Contains(err.Error(), "tidy drop "+n) {
		t.Errorf("new while one is changed: %v; want the way to give it up", err)
	}
	put(t, page, string(first))
	if got, err = runTidy(t, dbPath, "result", n, "1", "made", "p1", "だけ"); err != nil || got.State != store.TidyFinished || got.Pages[0].Said != "p1 だけ" || len(got.Pages[0].Compared) != 0 {
		t.Fatalf("result = %+v, %v", got, err)
	}
	var out bytes.Buffer
	if err := tidy(context.Background(), dbPath, comparing, []string{"list"}, &out); err != nil || !strings.Contains(out.String(), "\n"+n+"\tfinished\t") || !strings.HasSuffix(out.String(), "\t\"帳票a\"\t\"book.xlsx\"\n") {
		t.Errorf("list = %q, %v", out.String(), err)
	}
}

func TestPagesGoBackWhenTheReviewSaysSoOrItIsGivenUp(t *testing.T) {
	for _, how := range []string{"answer", "drop"} {
		dbPath, dir, id := tidyFixture(t)
		work := filepath.Join(dir, "a", "work")
		page, file := filepath.Join(work, "p1", "document.md"), filepath.Join(dir, "tidy.json")
		first, _ := os.ReadFile(page)
		started, err := runTidy(t, dbPath, "new", "帳票a")
		if err != nil {
			t.Fatal(err)
		}
		put(t, page, "# 題名 a\n")
		// a page that had no document is written, with an earlier version made up for it
		put(t, filepath.Join(work, "pages.json"), `[{"n":1},{"n":2}]`)
		if err := os.MkdirAll(filepath.Join(work, "p2", "work"), 0o755); err != nil {
			t.Fatal(err)
		}
		put(t, filepath.Join(work, "p2", "document.md"), "作った")
		put(t, filepath.Join(work, "p2", "work", "before-"+jsonOf(t, started.ID)+".md"), "作り話")
		n := jsonOf(t, started.ID)
		put(t, file, `{"pages":[{"document":`+jsonOf(t, id["a"])+`,"page":1,"what":"x"}]}`)
		if got, err := runTidy(t, dbPath, "written", n, file); err != nil || len(got.Pages) != 1 {
			t.Fatalf("written = %+v, %v; want page 1 alone", got, err)
		}
		if aside, _ := os.ReadFile(filepath.Join(work, "p2", "work", "added-"+n+".md")); string(aside) != "作った" {
			t.Errorf("the page added = %q; want it set aside", aside)
		}
		if _, err := os.Stat(filepath.Join(work, "p2", "document.md")); !os.IsNotExist(err) {
			t.Errorf("the page added is still there: %v", err)
		}
		put(t, file, `{"answers":[{"n":1,"answer":"back"}]}`)
		args := map[string][]string{"answer": {"answer", n, file}, "drop": {"drop", n}}[how]
		if _, err := runTidy(t, dbPath, args...); err != nil {
			t.Errorf("%s: %v", how, err)
		}
		if now, _ := os.ReadFile(page); string(now) != string(first) {
			t.Errorf("after %s the page = %s", how, now)
		}
		if joined, _ := os.ReadFile(filepath.Join(work, "document.md")); string(joined) != "joined" {
			t.Errorf("after %s the documents were not joined anew", how)
		}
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

func TestTidyAsACommand(t *testing.T) {
	dbPath, _, _ := tidyFixture(t)
	ctx, stop := context.WithTimeout(context.Background(), 20*time.Second) // were tidy not known, the server would start and stay
	defer stop()
	cmd := exec.CommandContext(ctx, os.Args[0], "-db", dbPath, "tidy", "new", "帳票a")
	cmd.Env = append(os.Environ(), asProgram+"=1")
	out, err := cmd.Output()
	var got shownTidy
	if err != nil || json.Unmarshal(out, &got) != nil || got.State != store.TidyWriting {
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
