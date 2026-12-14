package events

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/marromugi/docslice/app/internal/store"
)

// The lines the docslice CLI in next/ writes are read in whole: none skipped, and each kind carrying what the
// progress shows. Needs Go to build the CLI, and what `docslice doctor` asks for sheets; skips without them.
func TestTheCLIsLinesAreReadIn(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	next, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "next"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	cli := filepath.Join(dir, "docslice")
	build := exec.Command("go", "build", "-o", cli, "./cmd/docslice")
	build.Dir = next
	if out, err := build.CombinedOutput(); err != nil {
		t.Skipf("the CLI can't be built here: %v\n%s", err, out)
	}
	if out, _ := exec.Command(cli, "doctor").CombinedOutput(); !strings.Contains(string(out), "sheets (.xlsx): ready") {
		t.Skipf("the CLI can't read sheets here:\n%s", out)
	}
	book, work := filepath.Join(next, "internal", "steps", "testdata", "book.xlsx"), filepath.Join(dir, "WORK")
	for _, argv := range [][]string{{"grid", book, work}, {"build", book, work}, {"document", book, work}, {"arrange", "apply", book, work}} {
		if out, err := exec.Command(cli, argv...).CombinedOutput(); err != nil && argv[0] != "arrange" {
			t.Fatalf("docslice %v: %v\n%s", argv, err, out)
		}
	}

	read, now := read(t, filepath.Join(work, File), store.EventsFile{})
	if now.Skipped != 0 {
		t.Errorf("%d of the CLI's lines skipped", now.Skipped)
	}
	got := map[string]int{}
	pages := map[string][]int{}
	for _, e := range read {
		got[e.Cmd+" "+string(e.Kind)]++
		if e.Kind == store.EventPage {
			pages[e.Cmd] = append(pages[e.Cmd], e.Page)
		}
		if e.Kind == store.EventStart && (e.Cmd == "grid" || e.Cmd == "build") && !slices.Equal(e.Pages, []int{1, 2, 3}) {
			t.Errorf("%s start pages %v, want [1 2 3]", e.Cmd, e.Pages)
		}
		if e.Kind == store.EventFailed && e.Error == "" {
			t.Errorf("%s failed with no error", e.Cmd)
		}
	}
	want := map[string]int{"grid start": 1, "grid page": 3, "grid done": 1, "build start": 1, "build page": 3, "build done": 1,
		"document start": 1, "document done": 1, "arrange apply start": 1, "arrange apply failed": 1}
	for k, n := range want {
		if got[k] != n {
			t.Errorf("%s: %d lines read in, want %d (all read: %v)", k, got[k], n, got)
		}
	}
	for _, cmd := range []string{"grid", "build"} {
		if p := pages[cmd]; len(p) != 3 || p[0] != 1 || p[2] != 3 {
			t.Errorf("%s page lines' pages = %v, want 1, 2, 3", cmd, p)
		}
	}
}
