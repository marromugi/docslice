package main

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/review"
)

func TestAWorkFolderTellsTheFileAndThePage(t *testing.T) {
	work := t.TempDir()
	file := filepath.Join(t.TempDir(), "book.xlsx")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := review.Work(work).KeepSource(file); err != nil {
		t.Fatal(err)
	}
	doc := filepath.Join(work, "p4", "document.md")
	draft := filepath.Join(work, "p4", "draft.md")
	whole := filepath.Join(work, "document.md")
	tried := filepath.Join(work, "p4", "work", "try.md")
	outside := filepath.Join(t.TempDir(), "p4", "document.md")

	for _, c := range []struct {
		name        string
		line        []string
		places      []string
		pages, outs string
	}{
		{"check", []string{doc}, []string{file, doc}, "4", ""},
		{"check", []string{draft}, []string{file, draft}, "", ""},
		{"check", []string{whole}, []string{file, whole}, "", ""},
		{"check", []string{tried}, []string{file, tried}, "", ""},
		{"check", []string{outside}, []string{outside}, "", ""},
		{"render", []string{tried}, []string{tried}, "", filepath.Join(work, "p4", "render")},
		{"render", []string{outside}, []string{outside}, "", ""},
		{"check", []string{doc, "--pages", "2"}, []string{file, doc}, "2", ""},
		{"check", []string{doc, "other.xlsx"}, []string{"other.xlsx", doc}, "", ""},
		{"render", []string{doc}, []string{doc}, "", filepath.Join(work, "p4", "render")},
		{"check", []string{doc, file}, []string{file, doc}, "", ""},
		{"check", []string{"book.MD.xlsx", doc}, []string{"book.MD.xlsx", doc}, "", ""},
		{"check", []string{doc, "other.md"}, []string{doc, "other.md"}, "", ""},
		{"check", []string{filepath.Join(work, "p4", "DOCUMENT.MD"), file}, []string{file, filepath.Join(work, "p4", "DOCUMENT.MD")}, "", ""},
		{"check", []string{filepath.Join(work, "p04", "work", "x.md")}, []string{file, filepath.Join(work, "p04", "work", "x.md")}, "", ""},
		{"render", []string{filepath.Join(work, "xp4", "a.md")}, []string{filepath.Join(work, "xp4", "a.md")}, "", ""},
		{"render", []string{filepath.Join(work, "p4x", "a.md")}, []string{filepath.Join(work, "p4x", "a.md")}, "", ""},
		{"render", []string{filepath.Join(work, "p0", "a.md")}, []string{filepath.Join(work, "p0", "a.md")}, "", ""},
		{"inspect", []string{doc}, []string{doc}, "", ""},
		{"render", []string{doc, "-o", "out"}, []string{doc}, "", "out"},
		{"render", []string{whole}, []string{whole}, "", ""},
	} {
		s := parse(c.line)
		if err := complete(c.name, &s); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(s.places, c.places) || s.values["--pages"] != c.pages || s.values["-o"] != c.outs {
			t.Errorf("%s %v: got %v --pages %q -o %q", c.name, c.line, s.places, s.values["--pages"], s.values["-o"])
		}
	}
}

func TestTheRecordOfTheFileIsReadInAContainerToo(t *testing.T) {
	work := t.TempDir()
	file := filepath.Join(work, "book.xlsx")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := review.Work(work).KeepSource(file); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"check", "render"} {
		s := parse([]string{filepath.Join(work, "p1", "document.md")})
		if err := complete(name, &s); err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(s.reads(), review.Work(work).SourceRecord()) {
			t.Errorf("%s: source.json is not mounted: %v", name, s.reads())
		}
	}
}

func TestAFileThatMovedIsNamed(t *testing.T) {
	work := t.TempDir()
	gone := filepath.Join(work, "gone.xlsx")
	if err := review.Work(work).KeepSource(gone); err != nil {
		t.Fatal(err)
	}
	s := parse([]string{filepath.Join(work, "p1", "document.md")})
	if err := complete("check", &s); err == nil || !strings.Contains(err.Error(), gone) {
		t.Errorf("want the missing file named, got %v", err)
	}
}

// The edges of finding a work folder, and the lines complete is to leave as they are.
func TestWhereAWorkFolderIsAndWhatIsLeftAlone(t *testing.T) {
	work := filepath.Join(t.TempDir(), "p2") // a WORK may itself be named as a page folder is
	file := filepath.Join(t.TempDir(), "book.xlsx")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(work, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := review.Work(work).KeepSource(file); err != nil {
		t.Fatal(err)
	}
	t.Chdir(work)
	whole := filepath.Join(work, "document.md")
	tenth := filepath.Join(work, "p10", "document.md")
	nested := filepath.Join(work, "p4", "p2", "a.md")
	for _, c := range []struct {
		name        string
		line        []string
		places      []string
		pages, outs string
	}{
		{"check", []string{whole}, []string{file, whole}, "", ""},
		{"check", []string{tenth}, []string{file, tenth}, "10", ""},
		{"check", []string{filepath.Join("p10", "document.md")}, []string{file, filepath.Join("p10", "document.md")}, "10", ""},
		{"render", []string{nested}, []string{nested}, "", filepath.Join(work, "p4", "render")},
		{"render", nil, nil, "", ""},
		{"ask", []string{whole, "4"}, []string{whole, "4"}, "", ""},
		{"check", []string{"a.xlsx", "b.xlsx"}, []string{"a.xlsx", "b.xlsx"}, "", ""},
		{"check", []string{tenth, "a.xlsx", "b"}, []string{tenth, "a.xlsx", "b"}, "", ""},
		{"check", []string{filepath.Join(work, "p4", "a.xlsx")}, []string{filepath.Join(work, "p4", "a.xlsx")}, "", ""},
	} {
		s := parse(c.line)
		if err := complete(c.name, &s); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(s.places, c.places) || s.values["--pages"] != c.pages || s.values["-o"] != c.outs {
			t.Errorf("%s %v: got %v --pages %q -o %q", c.name, c.line, s.places, s.values["--pages"], s.values["-o"])
		}
	}
	if s := parse([]string{"--filled", file}); !slices.Contains(s.reads(), file) {
		t.Errorf("a filled sheet is not mounted: %v", s.reads())
	}
}

func TestTheCommentsSentAreReadFromTheWorkFolder(t *testing.T) {
	work := review.Work(t.TempDir())
	file := filepath.Join(t.TempDir(), "book.xlsx")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := work.KeepSource(file); err != nil {
		t.Fatal(err)
	}
	if err := work.Keep([]review.Page{{N: 1}, {N: 2}}); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{1, 2} {
		if err := os.MkdirAll(work.Dir(n), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(work.Document(n), []byte("# 題 <!-- from: p1 -->\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := review.Take(work.Document(2), "", []review.Comment{{Said: "見出しを付けて"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := work.Send(); err != nil {
		t.Fatal(err)
	}
	if _, err := review.Take(work.Document(2), "", []review.Comment{{Said: "まだ送っていない"}}); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"p2 comment 1": true}
	for _, doc := range []string{work.Document(1), work.Whole(), filepath.Join(work.Dir(2), "work", "try.md")} {
		if got := sentIn(doc); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %v", doc, got)
		}
	}
	if got := sentIn(filepath.Join(t.TempDir(), "p2", "document.md")); len(got) != 0 {
		t.Errorf("outside a work folder: %v", got)
	}
}
