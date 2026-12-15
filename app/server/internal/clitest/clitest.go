// Package clitest runs the docslice CLI of next/, built from its source, in the tests of what the app writes for it
// and reads from it.
package clitest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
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
	out, err := c.Run("doctor")
	switch {
	case strings.Contains(out, "sheets (.xlsx): not ready"):
		t.Skipf("the CLI can't draw sheets here:\n%s", out)
	case !strings.Contains(out, "sheets (.xlsx): ready"):
		t.Fatalf("docslice doctor does not say whether sheets are ready: %v\n%s", err, out)
	}
	return c
}

func nextDir(t testing.TB) string {
	t.Helper()
	module, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(module, "go.mod")); err == nil {
			// Not cleaned: sourceIsAnInput needs the path to start in this module.
			return module + "/../../next"
		}
		up := filepath.Dir(module)
		if up == module {
			t.Fatal("the test runs outside app/server")
		}
		module = up
	}
}

// sourceIsAnInput makes the CLI's source an input of the test that runs: without it `go test` answers "(cached)" after
// a change to the CLI alone. go test counts the files and folders a test looks at whose path, as given, starts in the
// test's module. A folder counts for the files added to it.
func sourceIsAnInput(t testing.TB, next string) {
	t.Helper()
	err := filepath.WalkDir(filepath.Clean(next), func(path string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		_, err = os.Lstat(next + strings.TrimPrefix(path, filepath.Clean(next)))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Run runs the CLI, with the drawer it takes by itself, and returns what it printed, on both outputs.
func (c CLI) Run(args ...string) (string, error) {
	cmd := exec.Command(c.path, args...)
	cmd.Env = append(os.Environ(), "DOCSLICE_CACHE="+c.cache, "DOCSLICE_DRAW=", "DOCSLICE_OFFICE=")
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
	d.Cut(t, bookAreas)
	return d
}

// Cut gives pages ("p1") these areas, as their areas.json holds them, and builds the document again.
func (d Document) Cut(t testing.TB, areas map[string]string) {
	t.Helper()
	for page, areas := range areas {
		if err := os.MkdirAll(filepath.Join(d.Work, page), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d.Work, page, "areas.json"), []byte(areas), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := d.cli.Run("build", d.File, d.Work); err != nil {
		t.Fatalf("docslice build: %v\n%s", err, out)
	}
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

// Answer has the CLI take in the replies in file, a path. The error is the CLI refusing
// the file as a whole: no count is told then.
func (d Document) Answer(t testing.TB, file string) (Taken, error) {
	t.Helper()
	out, err := d.cli.Run("answer", d.File, d.Work, "--from", file)
	if err != nil {
		if exit, ran := errors.AsType[*exec.ExitError](err); !ran || exit.ExitCode() != 1 { // 2 is a panic, or a command it does not know
			t.Fatalf("docslice answer: %v\n%s", err, out)
		}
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

// OverAreas is a page's boxes as the screen sends them, and as AreaFeedback gives what WORK/area_feedback.json holds
// of a page.
type OverAreas struct {
	Page    int       `json:"page"`
	Said    string    `json:"said"`
	Ordered bool      `json:"ordered"`
	Boxes   []OverBox `json:"boxes"`
}

// OverBox is one of OverAreas' boxes.
type OverBox struct {
	Letter  string          `json:"letter"`
	Kind    string          `json:"kind"`
	Said    string          `json:"said"`
	Reshape string          `json:"reshape"`
	Box     [4]float64      `json:"box"` // x, y, width, height, in the units of PageSize
	Over    []int           `json:"over"`
	As      string          `json:"as"`
	To      json.RawMessage `json:"to"` // a box's letter or an area's number
}

// keptAreas is what WORK/area_feedback.json holds of a page: what was chosen (asked) apart from what was written (said).
type keptAreas struct {
	Page  int    `json:"page"`
	Said  string `json:"said"`
	Asked struct {
		Ordered bool `json:"ordered"`
	} `json:"asked"`
	Boxes []struct {
		Letter string     `json:"letter"`
		Said   string     `json:"said"`
		Box    [4]float64 `json:"box"`
		Over   []int      `json:"over"`
		Asked  struct {
			Kind    *string         `json:"kind"` // absent when no kind was chosen
			Reshape string          `json:"reshape"`
			As      string          `json:"as"`
			To      json.RawMessage `json:"to"`
		} `json:"asked"`
	} `json:"boxes"`
}

// AreaFeedback reads WORK/area_feedback.json, in the shape the screen sends: a box no kind was chosen for is "?".
func (d Document) AreaFeedback(t testing.TB) []OverAreas {
	t.Helper()
	var kept []keptAreas
	d.ReadJSON(t, "area_feedback.json", &kept)
	all := make([]OverAreas, len(kept))
	for i, k := range kept {
		all[i] = OverAreas{Page: k.Page, Said: k.Said, Ordered: k.Asked.Ordered}
		all[i].Boxes = make([]OverBox, len(k.Boxes))
		for j, b := range k.Boxes {
			one := &all[i].Boxes[j]
			one.Letter, one.Said, one.Box, one.Over = b.Letter, b.Said, b.Box, b.Over
			one.Kind, one.Reshape, one.As, one.To = "?", b.Asked.Reshape, b.Asked.As, b.Asked.To
			if b.Asked.Kind != nil {
				one.Kind = *b.Asked.Kind
			}
		}
	}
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
