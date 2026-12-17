package main

import (
	"os"
	"path/filepath"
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
