package main

import (
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pytext"
	"github.com/marromugi/docslice/internal/read"
)

// made opens a page of a workbook of testdata.
func made(t *testing.T, name string, page int) *view {
	t.Helper()
	was := pytext.Emphasis
	pytext.Emphasis = true
	t.Cleanup(func() { pytext.Emphasis = was })
	r, err := read.Open("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	p, err := r.Page(page)
	if err != nil {
		t.Fatal(err)
	}
	return newView(p)
}

func TestAnImagePlacedInACellIsAPicture(t *testing.T) {
	v := made(t, "floating.xlsx", 2)
	if n := len(v.page.Cells.Text.Keys()); n != 0 {
		t.Errorf("%d cells with text: the error an older Excel shows is not text of the sheet", n)
	}
	last := v.shapes[len(v.shapes)-1]
	if last.Kind != model.KindPicture || last.Image != "image1.png" || v.at(last.Box) != "M4" {
		t.Errorf("%s %q at %s", last.Kind, last.Image, v.at(last.Box))
	}
}

func TestAPictureThatFillsAShapeIsWrittenOut(t *testing.T) {
	lines, err := made(t, "floating.xlsx", 1).pictures("testdata/floating.xlsx", t.TempDir()+"/images", nil)
	if err != nil || len(lines) != 2 {
		t.Errorf("%v %q", err, lines)
	}
}

func TestACommentNamesItsCell(t *testing.T) {
	v := made(t, "floating.xlsx", 3)
	if got := v.markup(); !strings.Contains(got, `at="H14:Z16" x="147" y="312" w="399" h="72" type="comment">500 文字で足りるか、店舗に確認する。`) {
		t.Error(got)
	}
	if got := v.sheetToAsk(); !strings.Contains(got, "B11 に付いたコメント") {
		t.Error(got)
	}
}

func TestALineNamesTheCellsItsEndsLieIn(t *testing.T) {
	if got := made(t, "floating.xlsx", 3).markup(); !strings.Contains(got, `to-at="O5:T5, U5"`) {
		t.Error(got)
	}
}

func TestASheetReachesAsFarAsItsTextRuns(t *testing.T) {
	v := made(t, "screens.xlsx", 1)
	if c := v.page.Cells; v.page.Width < c.Reach || c.Reach < c.Xs[38]+300 {
		t.Errorf("the sheet is %.0f wide, its text runs to %.0f", v.page.Width, c.Reach)
	}
}
