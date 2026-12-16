package work

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/marromugi/docslice/app/internal/clitest"
)

func TestEditPageKeepsTheMarkOfWhatBuildWrote(t *testing.T) {
	for name, mark := range map[string]string{"a page with a mark": PageMark("built\n") + "\n", "a page built before the marks": ""} {
		dir := t.TempDir()
		files := map[string][]byte{"p1/page.md": []byte("built\n")}
		if mark != "" {
			files["p1/"+PageMarkFile] = []byte(mark)
		}
		write(t, dir, files)
		f := open(t, dir)
		if p, err := f.Page(1); err != nil || p.HandEdited {
			t.Errorf("%s: before the edit: %v %v", name, p.HandEdited, err)
		}
		if err := f.EditPage(1, PageMark("built\n"), "by hand\n"); err != nil {
			t.Fatal(err)
		}
		if p, err := f.Page(1); err != nil || !p.HandEdited || *p.Markdown != "by hand\n" {
			t.Errorf("%s: after the edit: %+v %v", name, p, err)
		}
		if err := f.EditPage(1, PageMark("by hand\n"), "built\n"); err != nil {
			t.Fatal(err)
		}
		if p, err := f.Page(1); err != nil || p.HandEdited {
			t.Errorf("%s: put back as built: %v %v", name, p.HandEdited, err)
		}
	}
}

func TestEditPageWritesThroughNoLink(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string][]byte{"p1/other.md": []byte("x\n")})
	if err := os.Symlink("other.md", filepath.Join(dir, "p1", PageFile)); err != nil {
		t.Fatal(err)
	}
	if err := open(t, dir).EditPage(1, PageMark("x\n"), "y\n"); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "p1", "other.md")); err != nil || string(got) != "x\n" {
		t.Errorf("the file linked to holds %q, %v", got, err)
	}
}

func TestEditPageRefusesAPageThatChanged(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string][]byte{"p1/page.md": []byte("new\n"), "p2/grid.png": nil})
	f := open(t, dir)
	for _, n := range []int{1, 2} {
		if err := f.EditPage(n, PageMark("old\n"), "mine\n"); !errors.Is(err, ErrPageChanged) {
			t.Errorf("p%d: %v, want ErrPageChanged", n, err)
		}
	}
	if err := f.EditPage(3, "", ""); !errors.Is(err, ErrNoPage) {
		t.Errorf("no such page: %v", err)
	}
}

// The CLI marks the page.md it writes as PageMark does, and takes an edited page for one changed by hand.
func TestTheCLILeavesAnEditedPage(t *testing.T) {
	cli := clitest.Build(t)
	doc := cli.BuildBook(t)
	f := open(t, doc.Work)
	p, err := f.Page(1)
	if err != nil || p.Markdown == nil || p.HandEdited {
		t.Fatalf("a built page: %+v %v", p, err)
	}
	if mark, err := f.pageMark(1); err != nil || mark != PageMark(*p.Markdown) {
		t.Errorf("build's mark is %q, %v; want %q", mark, err, PageMark(*p.Markdown))
	}
	if err := f.EditPage(1, PageMark(*p.Markdown), "by hand\n"); err != nil {
		t.Fatal(err)
	}
	if out, err := cli.Run("build", doc.File, doc.Work, "--pages", "1"); err == nil {
		t.Errorf("build wrote over an edited page: %s", out)
	}
	if p, err := f.Page(1); err != nil || *p.Markdown != "by hand\n" {
		t.Errorf("after a refused build: %+v %v", p, err)
	}
	if p, err := f.Page(1); err != nil || p.Check != nil {
		t.Errorf("a page that was not checked: %+v %v", p.Check, err)
	}
	if err := f.EditPage(1, PageMark("by hand\n"), *p.Markdown); err != nil {
		t.Fatal(err)
	}
	// The CLI puts a draft that follows what a person wrote in the place of page.md, and says what the page lost by it.
	sent, err := f.WriteSent(1, []json.RawMessage{json.RawMessage(`{"page":1,"said":"短くまとめる","lines":[],"boxes":[]}`)})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := doc.TakeWords(t, filepath.Join(doc.Work, filepath.FromSlash(sent))); err != nil || len(got.Words) != 1 {
		t.Fatalf("docslice words: %v\n%s", err, got.Printed)
	}
	write(t, doc.Work, map[string][]byte{"p1/page.draft.md": []byte("短くまとめる\n")})
	if out, err := cli.Run("check", doc.File, doc.Work, "1", "--followed", "1"); err != nil {
		t.Fatalf("docslice check: %v\n%s", err, out)
	}
	edited, err := f.Page(1)
	if err != nil || edited.Check == nil || !edited.Check.Current || len(edited.Check.Missing) == 0 || edited.Check.Missing[0].Text == "" || edited.Check.Missing[0].Built == 0 {
		t.Fatalf("what check found of a page that lost its texts: %+v %v", edited.Check, err)
	}
	if err := f.EditPage(1, PageMark("短くまとめる\n"), "again\n"); err != nil {
		t.Fatal(err)
	}
	if p, err := f.Page(1); err != nil || p.Check == nil || p.Check.Current {
		t.Errorf("what check found, after another edit: %+v %v", p.Check, err)
	}
}
