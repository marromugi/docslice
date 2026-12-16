package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

func withNotes() *view {
	v := sheetWithBoxes()
	p := *v.page
	p.Shapes = []model.Shape{
		{ID: "1", Box: model.Box{X: 5, Y: 5, W: 40, H: 20}, Geometry: "foldedCorner", Text: "直す", Look: &model.Look{Fill: "#FFF2CC", Line: "#BF9000"}},
		{ID: "2", Box: model.Box{X: 5, Y: 9, W: 40, H: 20}, Geometry: "comment", Text: "任意のまま"},
	}
	p.Lines = []model.Line{{ID: "3", Box: model.Box{X: 1, Y: 1, W: 9, H: 1}, Ends: [2]model.Point{{X: 1, Y: 1}, {X: 10, Y: 1}}, Arrow: [2]bool{false, true}}}
	return newView(&p)
}

func TestThePageHoldsWhatIsDrawnOverTheCells(t *testing.T) {
	page := withNotes().formPage()
	for _, want := range []string{`id="p1s1"`, "直す", "#FFF2CC", `id="p1L1"`, "marker-end", `data-at="A1`, "data-to-at"} {
		if !strings.Contains(page, want) {
			t.Errorf("%s is lost:\n%s", want, page)
		}
	}
	if strings.Contains(page, "任意のまま") || !strings.Contains(withNotes().undrawn(), "p1s2") {
		t.Error("a comment is written among the cells, or not told of")
	}
}

func TestWhatIsLeftOutIsInNoForm(t *testing.T) {
	v := withNotes()
	if err := v.leave("p1s1,L1,A1"); err != nil {
		t.Fatal(err)
	}
	for name, out := range map[string]string{"page": v.formPage(), "table": v.inDocument(shape{whole: true}), "md": v.markdown()} {
		if strings.Contains(out, "直す") || strings.Contains(out, "<polyline") || strings.Contains(out, "申請書") {
			t.Errorf("%s holds what was left out:\n%s", name, out)
		}
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "p1.html"), []byte(v.formPage()), 0o644); err != nil {
		t.Fatal(err)
	}
	page := withNotes().page
	held, changed := forms(filepath.Join(dir, "document.md"), "[申請書](p1.html)", book{1, func(int) *model.Page { return page }})
	if len(changed) != 0 || held == "" || strings.Contains(held, "直す") {
		t.Errorf("the page is not taken as written, or holds what was left out: %q\n%s", changed, held)
	}
	if withNotes().leave("s9") == nil {
		t.Error("a shape that is not there is left out")
	}
}

func TestHoldingTakesEveryShapeNamed(t *testing.T) {
	v := newView(&model.Page{Width: 100, Height: 100, Shapes: []model.Shape{{ID: "1", Box: model.Box{X: 10, Y: 10, W: 20, H: 20}}, {ID: "2", Box: model.Box{X: 40, Y: 50, W: 10, H: 10}}}})
	if !v.holding("s1,p1s2") || *v.box != (model.Box{X: 10, Y: 10, W: 40, H: 50}) {
		t.Errorf("got %v", v.box)
	}
	if v.holding("s1,s9") || v.holding("B2:D4") {
		t.Error("a shape that is not there, or a range, is taken as shapes")
	}
}
