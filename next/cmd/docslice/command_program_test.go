package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/review"
)

// A command line that cannot run says what it lacks and how that one command is written.
func TestAWrongLineTellsOfItsCommandAlone(t *testing.T) {
	for _, c := range []struct {
		argv []string
		says string
	}{
		{[]string{"inspect", "book.xlsx"}, "inspect needs FILE PAGE; it was given 1 of 2"},
		{[]string{"inspect", "--nope"}, "inspect takes no --nope"},
		{[]string{"inspect", "book.xlsx", "1", "-o"}, "inspect needs a value after -o"},
		{[]string{"screenshot", testFile(t, "book.xlsx"), "1"}, "screenshot needs -o OUT.png"},
		{[]string{"picture", testFile(t, "book.xlsx"), "1"}, "picture needs -o DIR"},
		{[]string{"render", "doc.md"}, "render needs -o DIR"},
		{[]string{"pack", "work"}, "pack needs -o OUT.zip"},
		{[]string{"check", "doc.md"}, "check needs FILE: DOC.md is in no WORK folder"},
		{[]string{"check", "book.xlsx"}, "check needs DOC.md"},
		{[]string{"check", "book.xlsx", "1"}, "check needs DOC.md, not the page 1; a page goes after --pages"},
		{[]string{"check", "book.xlsx", "p4"}, "check needs DOC.md, not the page p4"},
	} {
		r := run(t, c.argv...)
		form, _ := commandNamed(c.argv[0])
		if r.code != 1 || !strings.Contains(r.stderr, c.says) || !strings.Contains(r.stderr, form.help()) || strings.Contains(r.stderr, "docslice doctor") {
			t.Errorf("%v: %+v", c.argv, r)
		}
	}
	for _, help := range []string{"--help", "-h"} {
		c, _ := commandNamed("inspect")
		// The unknown option and the missing places come after the asking.
		if r := run(t, "inspect", help, "--nope"); r.code != 0 || r.stdout != c.help()+"\n" {
			t.Errorf("%s: %+v", help, r)
		}
	}
	if r := run(t, "--help"); r.code != 0 || !strings.Contains(r.stdout, "docslice doctor") || !strings.Contains(r.stdout, "RANGE is cells") {
		t.Errorf("the whole list: %+v", r)
	}
}

// Each command takes exactly the places its line names before the options.
func TestThePlacesACommandCannotRunWithout(t *testing.T) {
	want := map[string]int{"pages": 1, "inspect": 2, "screenshot": 2, "picture": 2, "html": 2, "extract": 2, "find": 2,
		"check": 1, "compare": 2, "format": 1, "render": 1, "join": 1, "pack": 1, "leave": 2, "ask": 3, "comments": 1, "answer": 3, "guide": 1, "rules": 0, "doctor": 0}
	for _, c := range commands {
		if len(c.places) != want[c.name] {
			t.Errorf("%s: %d places", c.name, len(c.places))
		}
	}
}

// What pages records of its file is enough for check and render to be given the document alone.
func TestCheckAndRenderTakeTheRestFromTheWorkFolder(t *testing.T) {
	if run(t, "doctor").code != 0 {
		t.Skip("docslice doctor does not find every program")
	}
	work := review.Work(filepath.Join(t.TempDir(), "work"))
	book, err := os.ReadFile(testFile(t, "book.xlsx"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(here, "book.xlsx"), string(book))
	if r := run(t, "pages", "book.xlsx", "-o", string(work)); r.code != 0 {
		t.Fatalf("%+v", r)
	}
	if file, err := work.Source(); err != nil || !filepath.IsAbs(file) || filepath.Base(file) != "book.xlsx" {
		t.Errorf("recorded %q %v", file, err)
	}
	write(t, work.Document(1), "<!-- from: p1 -->\n")
	if r := run(t, "check", work.Document(1)); !strings.Contains(r.stdout, "[1]") {
		t.Errorf("check: %+v", r)
	}
	if r := run(t, "render", work.Document(1)); r.code != 0 {
		t.Errorf("render: %+v", r)
	}
	if _, err := os.Stat(filepath.Join(work.Dir(1), "render", "page.png")); err != nil {
		t.Error(err)
	}
}

func TestOnlyTheDecidingGuideIsGivenTheForms(t *testing.T) {
	text, err := guide("writing")
	if err != nil || strings.Contains(text, "## コマンドの呼び方") {
		t.Errorf("writing: %v", err)
	}
}

func TestWhatIsAskedOfAWrongLineFirst(t *testing.T) {
	c, _ := commandNamed("inspect")
	if r := run(t, "inspect", "--help", "-o"); r.code != 0 || r.stdout != c.help()+"\n" {
		t.Errorf("help comes first: %+v", r)
	}
	for _, argv := range [][]string{{"nosuch", "--help"}, {"nosuch", "--x"}, {"nosuch", "-o"}} {
		if r := run(t, argv...); r.code != 1 || !strings.Contains(r.stderr, "unknown command nosuch") {
			t.Errorf("%v: %+v", argv, r)
		}
	}
	if c, _ := commandNamed("doctor"); c.form() != "docslice doctor" {
		t.Errorf("form %q", c.form())
	}
	book, doc := testFile(t, "book.xlsx"), filepath.Join(t.TempDir(), "document.md")
	write(t, doc, "<!-- from: p1 -->\n")
	if r := run(t, "check", book, doc, "--pages", "x"); r.code != 1 || !strings.Contains(r.stderr, "check needs page numbers after --pages") {
		t.Errorf("--pages x: %+v", r)
	}
	// A record that cannot be read is said, not taken for none.
	write(t, filepath.Join(filepath.Dir(doc), "source.json"), "{")
	if r := run(t, "check", doc); r.code != 1 || !strings.Contains(r.stderr, "source.json") {
		t.Errorf("broken record: %+v", r)
	}
}
