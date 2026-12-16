// Package clitest runs the docslice CLI of next/, built from its source, in the tests of what the app writes for it
// and reads from it.
package clitest

import (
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

// bookAreas are the areas BuildBook gives Book's pages.
var bookAreas = map[string]string{
	"p1": `{"areas":[{"range":"A1:A2","kind":"text"},{"range":"D1:L21","kind":"flow"},{"range":"B4:C4","kind":"figure"},{"range":"A9:A13","kind":"text"}]}`,
	"p2": `{"areas":[{"range":"A1:B2","kind":"table"}]}`,
}

// BuildBook builds Book into a WORK folder of the test's own.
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

// Copy is the same document with a copy of WORK, which can take words without changing d's.
func (d Document) Copy(t testing.TB) Document {
	t.Helper()
	to := filepath.Join(t.TempDir(), "WORK")
	if err := os.CopyFS(to, os.DirFS(d.Work)); err != nil {
		t.Fatal(err)
	}
	return Document{d.cli, d.File, to}
}

// Taken is what `docslice words --from` says it made of a file of replies: how many it refused, and the words it kept.
type Taken struct {
	Refused int
	Words   []struct{ Page, N int }
	Printed string // all it printed, with why each reply was refused
}

// TakeWords has the CLI take in the replies in file, a path. The error is the CLI refusing
// the file as a whole: no count is told then.
func (d Document) TakeWords(t testing.TB, file string) (Taken, error) {
	t.Helper()
	out, err := d.cli.Run("words", d.File, d.Work, "--from", file)
	if err != nil {
		if exit, ran := errors.AsType[*exec.ExitError](err); !ran || exit.ExitCode() != 1 { // 2 is a panic, or a command it does not know
			t.Fatalf("docslice words: %v\n%s", err, out)
		}
		return Taken{Printed: out}, err
	}
	got := Taken{Printed: out}
	first, rest, _ := strings.Cut(out, "\n")
	var on int
	if _, err := fmt.Sscanf(first, "words on pages %d | refused %d", &on, &got.Refused); err != nil {
		t.Fatalf("docslice words printed no counts (%v):\n%s", err, out)
	}
	for line := range strings.Lines(rest) {
		var page, n int
		if _, err := fmt.Sscanf(line, "p%d words %d", &page, &n); err == nil {
			got.Words = append(got.Words, struct{ Page, N int }{page, n})
		}
	}
	if len(got.Words) != on {
		t.Fatalf("docslice words told of %d pages, not the %d it counted:\n%s", len(got.Words), on, out)
	}
	return got, nil
}

// Lines is what a person wrote of some lines of page.md, as words.json keeps it.
type Lines struct {
	From int    `json:"from"`
	To   int    `json:"to"`
	Text string `json:"text"`
	Said string `json:"said"`
}

// Words is one of the words WORK/pN/words.json holds of a page.
type Words struct {
	N     int     `json:"n"`
	Said  string  `json:"said"`
	Lines []Lines `json:"lines"`
	Boxes []struct {
		Letter string     `json:"letter"`
		Box    [4]float64 `json:"box"` // left, top, width, height, in the units of PageSize
		Said   string     `json:"said"`
	} `json:"boxes"`
	Followed bool `json:"followed"`
}

// PageWords reads a page's words.json.
func (d Document) PageWords(t testing.TB, page int) []Words {
	t.Helper()
	var kept []Words
	d.ReadJSON(t, fmt.Sprintf("p%d/words.json", page), &kept)
	return kept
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
