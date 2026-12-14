// Package clitest runs the docslice CLI of next/, built from its source, in the tests of what the app writes for it
// and reads from it.
package clitest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// CLI is the docslice CLI, with a cache of pictures of its own.
type CLI struct{ path, cache string }

// Build builds the CLI. It skips the test where the CLI can't draw sheets, as `docslice doctor` says.
func Build(t testing.TB) CLI {
	t.Helper()
	next := nextDir(t)
	sourceIsAnInput(t, next)
	dir := t.TempDir()
	c := CLI{filepath.Join(dir, "docslice"), filepath.Join(dir, "cache")}
	build := exec.Command("go", "build", "-o", c.path, "./cmd/docslice")
	build.Dir = next
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build the CLI: %v\n%s", err, out)
	}
	if out, _ := c.Run("doctor"); !strings.Contains(out, "sheets (.xlsx): ready") {
		t.Skipf("the CLI can't read sheets here:\n%s", out)
	}
	return c
}

func nextDir(t testing.TB) string {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("where clitest's source is can't be told")
	}
	// Not cleaned: sourceIsAnInput needs the path to start in this module.
	return filepath.Dir(filepath.Dir(filepath.Dir(here))) + "/../../next"
}

// sourceIsAnInput makes the CLI's source an input of the test that runs: without it `go test` answers "(cached)" after
// a change to the CLI alone. go test counts the files a test looks at whose path, as given, starts in the test's module.
func sourceIsAnInput(t testing.TB, next string) {
	t.Helper()
	err := filepath.WalkDir(filepath.Clean(next), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		_, err = os.Stat(next + strings.TrimPrefix(path, filepath.Clean(next)))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Run runs the CLI and returns what it printed, on both outputs.
func (c CLI) Run(args ...string) (string, error) {
	cmd := exec.Command(c.path, args...)
	cmd.Env = append(os.Environ(), "DOCSLICE_CACHE="+c.cache)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// Book is a document of three sheets in the CLI's own tests: cells and drawings, a hidden sheet, a chart and nothing else.
func Book(t testing.TB) string {
	t.Helper()
	return filepath.Join(filepath.Clean(nextDir(t)), "internal", "steps", "testdata", "book.xlsx")
}

// Document is a document and the WORK folder the CLI built of it.
type Document struct {
	cli        CLI
	File, Work string
}

// bookAreas are the areas BuildBook gives Book's pages. With them page 1 has the areas 1 to 4, a flow read in area 2, and
// the open doubts charts, flow-2-e8b (options 1 and 2), kind-3 and loose; page 2 has area 1 and no doubt.
var bookAreas = map[string]string{
	"p1": `{"areas":[{"range":"A1:A2","kind":"text"},{"range":"D1:L21","kind":"flow"},{"range":"B4:C4","kind":"figure"},{"range":"A9:A13","kind":"text"}]}`,
	"p2": `{"areas":[{"range":"A1:B2","kind":"table"}]}`,
}

// BuildBook builds Book into a WORK folder of the test's own, its doubts open and nothing answered.
func (c CLI) BuildBook(t testing.TB) Document {
	t.Helper()
	d := Document{c, Book(t), filepath.Join(t.TempDir(), "WORK")}
	for page, areas := range bookAreas {
		if err := os.MkdirAll(filepath.Join(d.Work, page), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d.Work, page, "areas.json"), []byte(areas), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := c.Run("build", d.File, d.Work); err != nil {
		t.Fatalf("docslice build: %v\n%s", err, out)
	}
	return d
}

// Copy is the same document with a copy of WORK, which can be answered without changing d's.
func (d Document) Copy(t testing.TB) Document {
	t.Helper()
	to := filepath.Join(t.TempDir(), "WORK")
	if err := os.CopyFS(to, os.DirFS(d.Work)); err != nil {
		t.Fatal(err)
	}
	return Document{d.cli, d.File, to}
}

// Taken is what `docslice answer --from` made of a file of replies: how many it held, and how many of them went each way.
type Taken struct {
	Replies  int `json:"replies"`
	Answers  int `json:"answers"`
	LeftOpen int `json:"left_open"`
	Refused  int `json:"refused"`
	Noted    []struct {
		Page  int    `json:"page"`
		Doubt string `json:"doubt"`
	} `json:"noted"`
	OnFlows []struct {
		Page int `json:"page"`
		Area int `json:"area"`
	} `json:"on_flows"`
	OnAreas []struct {
		Page int `json:"page"`
	} `json:"on_areas"`
	Printed string `json:"-"` // all it printed, with why each reply was refused
}

// Answer has the CLI take in the replies in file, a path. The error is the CLI stopping: no count is told then.
func (d Document) Answer(t testing.TB, file string) (Taken, error) {
	t.Helper()
	out, err := d.cli.Run("answer", d.File, d.Work, "--from", file)
	if err != nil {
		return Taken{Printed: out}, err
	}
	log, err := os.ReadFile(filepath.Join(d.Work, "events.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.Split(bytes.TrimSpace(log), []byte("\n"))
	last := struct {
		Cmd, Event string
		Taken
	}{Taken: Taken{Printed: out}}
	if err := json.Unmarshal(lines[len(lines)-1], &last); err != nil || last.Cmd != "answer" || last.Event != "done" {
		t.Fatalf("the CLI's last event is not a done answer (%v): %s", err, lines[len(lines)-1])
	}
	return last.Taken, nil
}

// OverAreas is what WORK/area_feedback.json holds of a page.
type OverAreas struct {
	Page    int    `json:"page"`
	Said    string `json:"said"`
	Ordered bool   `json:"ordered"`
	Boxes   []struct {
		Letter string          `json:"letter"`
		Kind   string          `json:"kind"`
		Said   string          `json:"said"`
		Box    [4]float64      `json:"box"` // x, y, width, height, in the units of PageSize
		Over   []int           `json:"over"`
		As     string          `json:"as"`
		To     json.RawMessage `json:"to"` // a box's letter or an area's number
	} `json:"boxes"`
}

// AreaFeedback reads WORK/area_feedback.json.
func (d Document) AreaFeedback(t testing.TB) []OverAreas {
	t.Helper()
	var all []OverAreas
	d.ReadJSON(t, "area_feedback.json", &all)
	return all
}

// PageSize is the width and height of a page's picture, in the units boxes are kept in.
func (d Document) PageSize(t testing.TB, page int) [2]float64 {
	t.Helper()
	var report struct {
		Size [2]float64 `json:"size"`
	}
	d.ReadJSON(t, fmt.Sprintf("p%d/doubts.json", page), &report)
	return report.Size
}

// ReadJSON reads a file of WORK, named relative to it, into v.
func (d Document) ReadJSON(t testing.TB, name string, v any) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(d.Work, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("%s: %v\n%s", name, err, data)
	}
}
