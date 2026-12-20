package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/review"
)

// The tests that run the whole program run it in an empty folder, with a cache and a home of their own.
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
	os.Setenv("HOME", filepath.Join(dir, "home")) // no config file of the machine's reaches a test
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
	path, err := filepath.Abs(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return path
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

// pages with -o keeps what the screen finds a place with, and a picture of each page.
func TestPagesAreKeptInAWorkFolder(t *testing.T) {
	if run(t, "doctor").code != 0 {
		t.Skip("docslice doctor does not find every program")
	}
	for file, marks := range map[string][]string{"maze.pptx": {"p1s1", "p1 A1:B2"}, "floating.xlsx": {"p1 A1:B2", "p3s1"}} {
		work := review.Work(filepath.Join(t.TempDir(), "work"))
		if r := run(t, "pages", testFile(t, file), "-o", string(work)); r.code != 0 || !strings.Contains(r.stdout, "p1") {
			t.Fatalf("%s: %+v", file, r)
		}
		pages, err := work.Pages()
		if err != nil || len(pages) == 0 {
			t.Fatalf("%s: %v %v", file, pages, err)
		}
		for _, p := range pages {
			if _, err := os.Stat(work.Picture(p.N)); err != nil {
				t.Error(err)
			}
		}
		for _, m := range marks {
			if s, ok := review.SpotOf(pages, m); !ok || s.W <= 0 || s.H <= 0 {
				t.Errorf("%s: %s lies at %v %v", file, m, s, ok)
			}
		}
	}
}

// pages with -o tells the comments that wait, so that a document they are about is not written anew.
func TestPagesTellsTheCommentsThatWait(t *testing.T) {
	if run(t, "doctor").code != 0 {
		t.Skip("docslice doctor does not find every program")
	}
	work := review.Work(t.TempDir())
	again := func() ran { return run(t, "pages", testFile(t, "book.xlsx"), "-o", string(work)) }
	if r := again(); r.code != 0 || strings.Contains(r.stdout, "コメント") {
		t.Fatalf("with none: %+v", r)
	}
	write(t, work.Document(1), "# 受付\n")
	if _, err := review.Take(work.Document(1), "", []review.Comment{{Said: "短くして"}}); err != nil {
		t.Fatal(err)
	}
	if r := again(); strings.Contains(r.stdout, "短くして") {
		t.Errorf("one not sent is told: %s", r.stdout)
	}
	if _, err := work.Send(); err != nil {
		t.Fatal(err)
	}
	if r := again(); !strings.Contains(r.stdout, "短くして") {
		t.Errorf("one sent is not told: %s", r.stdout)
	}
}
