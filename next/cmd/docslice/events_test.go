package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/marromugi/docslice/internal/draw"
)

// The tests run the built program, as an agent does, and read the lines it appends to WORK/events.jsonl.

// program is the built command, run in the folder here.
var program, here string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "docslice-test")
	if err != nil {
		panic(err)
	}
	program, here = filepath.Join(dir, "docslice"), filepath.Join(dir, "here")
	os.Setenv("DOCSLICE_CACHE", filepath.Join(dir, "cache"))
	os.Unsetenv("DOCSLICE_OFFICE") // a test that chooses none means LibreOffice
	if err := os.Mkdir(here, 0o755); err != nil {
		panic(err)
	}
	if out, err := exec.Command("go", "build", "-o", program, ".").CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

type ran struct {
	stdout, stderr string
	code           int
}

func run(t *testing.T, argv ...string) ran {
	t.Helper()
	cmd := exec.Command(program, argv...)
	cmd.Env, cmd.Dir = append(os.Environ(), "DOCSLICE_IMAGE="), here
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exited *exec.ExitError
	code := 0
	if errors.As(err, &exited) {
		code = exited.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return ran{stdout.String(), stderr.String(), code}
}

func testFile(t *testing.T, name string) string {
	t.Helper()
	path, err := filepath.Abs(filepath.Join("..", "..", "internal", "steps", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// line is one line of events.jsonl, with the common fields read and every field kept.
type line struct {
	V     int
	At    string
	Run   string
	Cmd   string
	Event string
	All   map[string]any
}

// utcMillis is the form of at: RFC 3339 in UTC, with milliseconds.
var utcMillis = regexp.MustCompile(`^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}Z$`)

func lines(t *testing.T, dir string) []line {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "events.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	var out []line
	for _, text := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		var l line
		if err := json.Unmarshal([]byte(text), &l); err != nil {
			t.Fatalf("%v: %s", err, text)
		}
		if err := json.Unmarshal([]byte(text), &l.All); err != nil {
			t.Fatal(err)
		}
		if !utcMillis.MatchString(l.At) || l.V != 1 || l.Run == "" {
			t.Errorf("common fields: %s", text)
		}
		out = append(out, l)
	}
	return out
}

// runs returns the lines of each run in the order the runs began, checking that a run's lines share a command.
func runs(t *testing.T, ls []line) [][]line {
	t.Helper()
	var out [][]line
	at := map[string]int{}
	for _, l := range ls {
		i, ok := at[l.Run]
		if !ok {
			i = len(out)
			at[l.Run] = i
			out = append(out, nil)
		}
		if len(out[i]) > 0 && out[i][0].Cmd != l.Cmd {
			t.Errorf("run %s is %s and %s", l.Run, out[i][0].Cmd, l.Cmd)
		}
		out[i] = append(out[i], l)
	}
	return out
}

func eventsOf(ls []line) []string {
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = l.Event
	}
	return out
}

// field returns a line's field as JSON, for comparing.
func field(t *testing.T, l line, name string) string {
	t.Helper()
	v, ok := l.All[name]
	if !ok {
		t.Errorf("%s %s has no %s: %v", l.Cmd, l.Event, name, l.All)
	}
	data, _ := json.Marshal(v)
	return string(data)
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Each command that changes the work folder appends its start, its pages and its end, and prints what it printed
// before.
func TestEachCommandAppendsItsRun(t *testing.T) {
	book := testFile(t, "book.xlsx")
	if _, err := draw.New("", book); err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	w := filepath.Join(dir, "w")
	said := func(want string, argv ...string) {
		t.Helper()
		got := run(t, argv...)
		if got.code != 0 || got.stdout != strings.ReplaceAll(want, "WORK", w) {
			t.Errorf("%v: exit %d\n%s%s\nwant\n%s", argv, got.code, got.stdout, got.stderr, want)
		}
	}
	said("p1 grid.png facts.md | Data \np2 grid.png facts.md | Secret (hidden)\np3 a chart and nothing else\n", "grid", book, w)
	write(t, filepath.Join(w, "p1", "areas.json"), `{"areas": [{"range": "A1:J1", "kind": "title"}, {"range": "A2:M21", "kind": "table", "label": "x"}]}`)
	said("p1 areas 2 doubts charts kind-2\np2 no areas.json\np3 a chart and nothing else (not drawn)\n", "build", book, w)
	said("p1 doubts charts | settled kind-2\n", "answer", book, w, "1", "kind-2", "accept")
	run(t, "document", book, w)
	write(t, filepath.Join(dir, "replies.json"), `[{"page": 1, "id": "charts", "answer": "?"}]`)
	run(t, "answer", book, w, "--from", filepath.Join(dir, "replies.json"))
	said("pieces 4 on 2 pages -> WORK/blocks.md\n", "arrange", "list", book, w)
	write(t, filepath.Join(w, "outline.json"), `{"outline": [{"heading": "手引き", "level": 1}, {"block": "p1-1"}, {"block": "p1-2"}]}`)
	run(t, "arrange", "apply", book, w)

	all := runs(t, lines(t, w))
	want := []struct {
		cmd    string
		events []string
	}{
		{"grid", []string{"start", "page", "page", "page", "done"}},
		{"build", []string{"start", "page", "page", "page", "done"}},
		{"answer", []string{"start", "done"}},
		{"document", []string{"start", "done"}},
		{"answer", []string{"start", "done"}},
		{"arrange list", []string{"start", "done"}},
		{"arrange apply", []string{"start", "done"}},
	}
	if len(all) != len(want) {
		t.Fatalf("%d runs; want %d", len(all), len(want))
	}
	for i, w := range want {
		if all[i][0].Cmd != w.cmd || !reflect.DeepEqual(eventsOf(all[i]), w.events) {
			t.Errorf("run %d: %s %v; want %s %v", i, all[i][0].Cmd, eventsOf(all[i]), w.cmd, w.events)
		}
	}
	grid, build, answer, document, replies, list, apply := all[0], all[1], all[2], all[3], all[4], all[5], all[6]
	for _, c := range []struct {
		l           line
		name, value string
	}{
		{grid[0], "pages", "[1,2,3]"},
		{grid[0], "left_out", "[]"},
		{grid[1], "files", `["grid.png","facts.md"]`},
		{grid[2], "hidden", "true"},
		{grid[3], "chart_only", "true"},
		{build[1], "report", `{"answers_not_applied":[],"areas":2,"doubts":[{"areas":[],"id":"charts","within":0},{"areas":[2],"id":"kind-2","within":0}],"refused":[],"settled":[]}`},
		{build[2], "no_areas", "true"},
		{answer[0], "pages", "[1]"},
		{answer[1], "settled", `["kind-2"]`},
		{answer[1], "doubts", `["charts"]`},
		{document[1], "not_built", "[2]"},
		{document[1], "doubts", "2"},
		{replies[1], "left_open", "1"},
		{list[1], "pieces", "4"},
		{list[1], "path", mustJSON(filepath.Join(w, "blocks.md"))},
		{apply[1], "placed", "2"},
	} {
		if got := field(t, c.l, c.name); got != c.value {
			t.Errorf("%s %s %s: %s; want %s", c.l.Cmd, c.l.Event, c.name, got, c.value)
		}
	}
	data, _ := os.ReadFile(filepath.Join(w, "events.jsonl"))
	if strings.Contains(string(data), "グラフを見て") {
		t.Error("events.jsonl holds what a person wrote")
	}
}

type documentCase struct {
	Name    string
	File    string
	Hidden  string
	Files   map[string]string
	Newer   []string
	Printed string
}

// lay writes a work folder's files, the ones named newer after the rest, as the steps' tests do.
func lay(t *testing.T, c documentCase) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "docslice") // not t.TempDir: the test's name would be escaped in the file URIs printed
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	for rel, text := range c.Files {
		path := filepath.Join(dir, rel)
		write(t, path, text)
		at := time.Unix(1_700_000_000, 0)
		for _, n := range c.Newer {
			if n == rel {
				at = time.Unix(1_700_000_100, 0)
			}
		}
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func plain(s, dir string) string {
	uri := (&url.URL{Scheme: "file", Path: dir}).String()
	return strings.ReplaceAll(strings.ReplaceAll(s, uri, "WORKURI"), dir, "WORK")
}

// document prints what the first implementation printed whether or not events.jsonl can be written, and appends its
// start and done when it can.
func TestDocumentPrintsTheSameWithOrWithoutEvents(t *testing.T) {
	data, err := os.ReadFile(testFile(t, "document.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []documentCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			argv := func(dir string) []string {
				a := []string{"document", testFile(t, c.File), dir}
				if c.Hidden != "" {
					a = append(a, "--hidden", c.Hidden)
				}
				return a
			}
			dir := lay(t, c)
			got := run(t, argv(dir)...)
			if got.code != 0 || plain(got.stdout, dir) != c.Printed {
				t.Errorf("exit %d\n%s%s\nwant\n%s", got.code, plain(got.stdout, dir), got.stderr, c.Printed)
			}
			ls := lines(t, dir)
			if !reflect.DeepEqual(eventsOf(ls), []string{"start", "done"}) || ls[0].Cmd != "document" || ls[0].Run != ls[1].Run {
				t.Errorf("lines %v", ls)
			}
			blocked := lay(t, c)
			if err := os.Mkdir(filepath.Join(blocked, "events.jsonl"), 0o755); err != nil {
				t.Fatal(err)
			}
			if got := run(t, argv(blocked)...); got.code != 0 || got.stderr != "" || plain(got.stdout, blocked) != c.Printed {
				t.Errorf("events.jsonl not writable: exit %d\n%s%s", got.code, got.stdout, got.stderr)
			}
		})
	}
}

// A command that fails appends failed with what it says on stderr, and fails the same when the line cannot be written.
func TestAFailedRunSaysWhy(t *testing.T) {
	slides := testFile(t, "slides.pptx")
	for _, c := range []struct {
		name string
		argv func(dir string) []string
		code int
		cmd  string
		was  []string
		said string // stderr, where the test pins it
	}{
		{"a broken doubts.json", func(dir string) []string { return []string{"document", slides, dir} }, 1, "document", []string{"start", "failed"}, ""},
		{"a page that is not a number", func(dir string) []string { return []string{"answer", slides, dir, "x", "kind-2", "accept"} }, 2, "answer", []string{"failed"},
			"docslice: error: argument page: invalid int value: 'x'\n"},
		{"no outline", func(dir string) []string { return []string{"arrange", "apply", slides, dir} }, 1, "arrange apply", []string{"start", "failed"}, ""},
		{"no file to list", func(dir string) []string { return []string{"arrange", "list", filepath.Join(dir, "none.pptx"), dir} }, 1, "arrange list", []string{"start", "failed"}, ""},
		{"an answer on a broken doubts.json", func(dir string) []string { return []string{"answer", slides, dir, "1", "kind-2", "accept"} }, 1, "answer", []string{"start", "failed"}, ""},
		{"no replies", func(dir string) []string {
			return []string{"answer", slides, dir, "--from", filepath.Join(dir, "none.json")}
		}, 1, "answer", []string{"start", "failed"}, ""},
		{"grid, a page there is not", func(dir string) []string { return []string{"grid", slides, dir, "--pages", "9"} }, 1, "grid", []string{"failed"}, ""},
		{"build, a page there is not", func(dir string) []string { return []string{"build", slides, dir, "--pages", "9"} }, 1, "build", []string{"failed"}, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, blocked := range []bool{false, true} {
				dir := t.TempDir()
				write(t, filepath.Join(dir, "p1", "page.md"), "x\n")
				write(t, filepath.Join(dir, "p1", "doubts.json"), "{")
				if blocked {
					if err := os.Mkdir(filepath.Join(dir, "events.jsonl"), 0o755); err != nil {
						t.Fatal(err)
					}
				}
				got := run(t, c.argv(dir)...)
				if got.code != c.code || got.stdout != "" || got.stderr == "" {
					t.Fatalf("blocked %v: exit %d\n%s%s", blocked, got.code, got.stdout, got.stderr)
				}
				if c.said != "" && got.stderr != c.said {
					t.Errorf("blocked %v: stderr %q; want %q", blocked, got.stderr, c.said)
				}
				if blocked {
					continue
				}
				ls := lines(t, dir)
				if !reflect.DeepEqual(eventsOf(ls), c.was) || ls[0].Cmd != c.cmd {
					t.Errorf("lines %v", ls)
				}
				if last := ls[len(ls)-1]; field(t, last, "error") != mustJSON(strings.TrimSuffix(got.stderr, "\n")) {
					t.Errorf("error %s; stderr %q", field(t, last, "error"), got.stderr)
				}
			}
		})
	}
}

func mustJSON(v any) string {
	data, _ := json.Marshal(v)
	return string(data)
}

// The commands that change nothing in the work folder write no events.
func TestLookingWritesNothing(t *testing.T) {
	dir := t.TempDir()
	slides := testFile(t, "slides.pptx")
	run(t, "pages", slides)
	run(t, "look", slides, "1", "A1")
	run(t, "arrange", "bogus", slides, dir)
	if got := run(t, "grid", slides, dir, "--bogus"); got.code != 2 {
		t.Errorf("an option there is not: exit %d", got.code)
	}
	for _, d := range []string{dir, here} {
		if _, err := os.Stat(filepath.Join(d, "events.jsonl")); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s: %v", d, err)
		}
	}
}

// A run given no work folder writes no events, in the folder it runs in or anywhere.
func TestNoWorkWritesNothing(t *testing.T) {
	for _, argv := range [][]string{{"grid", "", ""}, {"build", "", ""}, {"document", "", ""}, {"answer", "", ""}, {"arrange", "list", "", ""}, {"arrange", "apply", "", ""}} {
		if got := run(t, argv...); got.code == 0 {
			t.Errorf("%v: exit 0", argv)
		}
	}
	if _, err := os.Stat(filepath.Join(here, "events.jsonl")); !errors.Is(err, os.ErrNotExist) {
		t.Error(err)
	}
}

// A work folder that is not there is not made for the events: the commands fail as they did.
func TestNoWorkFolderIsMade(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "replies.json"), "[]")
	book := testFile(t, "book.xlsx")
	for _, argv := range [][]string{
		{"document", book},
		{"arrange", "list", book},
		{"arrange", "apply", book},
		{"answer", book, "--from", filepath.Join(dir, "replies.json")},
		{"answer", filepath.Join(dir, "none.xlsx"), "1", "kind-2", "accept"},
	} {
		w := filepath.Join(dir, "w")
		argv = append(argv[:2:2], append([]string{w}, argv[2:]...)...)
		if argv[0] == "arrange" {
			argv = []string{argv[0], argv[1], argv[3], w}
		}
		if got := run(t, argv...); got.code != 1 {
			t.Errorf("%v: exit %d\n%s", argv, got.code, got.stdout)
		}
		if _, err := os.Stat(w); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%v made the work folder", argv)
		}
	}
}

// Words on a page are kept and printed with the range each box is named by, check says they are not followed until it is
// told so, and the lines of events.jsonl hold none of what was written.
func TestWordsOnAPageAreTakenAndFollowed(t *testing.T) {
	book := testFile(t, "book.xlsx")
	if _, err := draw.New("", book); err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	w := filepath.Join(dir, "w")
	run(t, "grid", book, w)
	write(t, filepath.Join(w, "p1", "areas.json"), `{"areas": [{"range": "A1:A2", "kind": "text", "label": "見出し"}]}`)
	run(t, "build", book, w)
	write(t, filepath.Join(dir, "replies.json"), `[{"page":1,"said":"A を分ける","lines":[{"from":1,"to":1,"text":"見出し","said":"題にする"}],"boxes":[{"at":[0,0,1,1],"said":"線の文字"},{"at":[0,0,1,1]}]}]`)
	got := run(t, "words", book, w, "--from", filepath.Join(dir, "replies.json"))
	want := "words on pages 1 | refused 0\n" +
		"p1 words 1: \"A を分ける\"\n" +
		"  lines 1-1: \"題にする\"\n" +
		"  A A1:M21: \"線の文字\"\n" +
		"  B A1:M21\n"
	if got.code != 0 || got.stdout != want || got.stderr != "" {
		t.Errorf("exit %d\n%s%s\nwant\n%s", got.code, got.stdout, got.stderr, want)
	}
	page, draft := filepath.Join(w, "p1", "page.md"), filepath.Join(w, "p1", "page.draft.md")
	was, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	if got = run(t, "check", book, w, "1", "--followed", "1"); got.code != 1 {
		t.Errorf("check with no draft: exit %d %s%s", got.code, got.stdout, got.stderr)
	}
	write(t, draft, strings.Replace(string(was), "見出し", "# 見山し", 1))
	got = run(t, "check", book, w, "1", "--followed", "1")
	if now, _ := os.ReadFile(page); got.code != 1 || string(now) != string(was) || !strings.Contains(got.stdout, `not in the file: "見山し"; the file has "見出し"`) || !strings.Contains(got.stderr, "page.md is as it was") {
		t.Errorf("a misread text: exit %d %s%s", got.code, got.stdout, got.stderr)
	}
	write(t, draft, strings.Replace(string(was), "見出し", "# 見出し", 1))
	if got = run(t, "check", book, w, "1"); !strings.Contains(got.stdout, "missing 0") || !strings.Contains(got.stdout, "words not followed yet, up to 1") {
		t.Errorf("check: %s%s", got.stdout, got.stderr)
	}
	if got = run(t, "check", book, w, "1", "--followed", "5"); got.code != 1 || !strings.Contains(got.stderr, "no words 5") {
		t.Errorf("check --followed 5: exit %d %s%s", got.code, got.stdout, got.stderr)
	}
	if got = run(t, "check", book, w, "1", "--followed", "1"); got.code != 0 || strings.Contains(got.stdout, "not followed") || !strings.Contains(got.stdout, "the draft is page.md now") {
		t.Errorf("check --followed 1: exit %d %s%s", got.code, got.stdout, got.stderr)
	}
	if now, _ := os.ReadFile(page); !strings.Contains(string(now), "# 見出し") {
		t.Errorf("page.md: %s", now)
	}
	log, err := os.ReadFile(filepath.Join(w, "events.jsonl"))
	if err != nil || strings.Contains(string(log), "分ける") || strings.Contains(string(log), "線の文字") {
		t.Errorf("events.jsonl holds what was written: %v", err)
	}
}

// An events.jsonl nobody reads from, such as a pipe, does not hold the command up.
func TestAPipeDoesNotHoldTheCommand(t *testing.T) {
	dir := t.TempDir()
	if err := exec.Command("mkfifo", filepath.Join(dir, "events.jsonl")).Run(); err != nil {
		t.Skip(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, "document", testFile(t, "book.xlsx"), dir)
	cmd.Env, cmd.Dir = append(os.Environ(), "DOCSLICE_IMAGE="), here
	if out, err := cmd.CombinedOutput(); ctx.Err() != nil {
		t.Fatal("document waits on events.jsonl")
	} else if err != nil {
		t.Errorf("%v\n%s", err, out)
	}
}

// grid and build start with the pages they will work on and the hidden sheets they leave out.
func TestHiddenSheetsLeftOut(t *testing.T) {
	book := testFile(t, "book.xlsx")
	if _, err := draw.New("", book); err != nil {
		t.Skip(err)
	}
	for cmd, printed := range map[string]string{
		"grid":  "hidden sheets left out: p2\np1 grid.png facts.md | Data \np3 a chart and nothing else\n",
		"build": "hidden sheets left out: p2\np1 no areas.json\np3 a chart and nothing else (not drawn)\n",
	} {
		w := t.TempDir()
		got := run(t, cmd, book, w, "--hidden", "skip")
		if got.code != 0 || got.stdout != printed {
			t.Errorf("%s: exit %d\n%s%s", cmd, got.code, got.stdout, got.stderr)
		}
		ls := lines(t, w)
		if field(t, ls[0], "pages") != "[1,3]" || field(t, ls[0], "left_out") != "[2]" || len(ls) != 4 || ls[3].Event != "done" {
			t.Errorf("%s: %v", cmd, ls)
		}
	}
}
