package events

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/marromugi/docslice/app/internal/clitest"
	"github.com/marromugi/docslice/app/internal/store"
)

// The lines the docslice CLI in next/ writes are read in whole: none skipped, and each kind carrying what the
// progress shows. Needs what `docslice doctor` asks for sheets; skips without it.
func TestTheCLIsLinesAreReadIn(t *testing.T) {
	cli := clitest.Build(t)
	book, work := clitest.Book(t), filepath.Join(t.TempDir(), "WORK")
	for _, argv := range [][]string{{"grid", book, work}, {"build", book, work}, {"document", book, work}, {"arrange", "apply", book, work}} {
		if out, err := cli.Run(argv...); err != nil && argv[0] != "arrange" {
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
