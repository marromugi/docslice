package sheetplace_test

import (
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/marromugi/docslice/internal/doubt"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/sheetplace"
)

func TestEveryCellIsWrittenHiddenLooseOrOmittedOnce(t *testing.T) {
	for _, c := range load(t, "testdata/placements.json") {
		pg, _, p := c.place(t)
		tl := p.Text
		if tl.Cells != pg.Cells.Text.Len() {
			t.Errorf("%s: %d cells counted of %d", c.Name, tl.Cells, pg.Cells.Text.Len())
		}
		if got := tl.Written + tl.HiddenUnderMerged + tl.InNoArea + tl.Omitted; got != tl.Cells {
			t.Errorf("%s: written %d + hidden %d + in no area %d + omitted %d = %d, not the %d cells", c.Name, tl.Written, tl.HiddenUnderMerged, tl.InNoArea, tl.Omitted, got, tl.Cells)
		}
		held := map[model.Cell]int{}
		for _, a := range p.Areas {
			for _, k := range a.Cells.Keys() {
				held[k]++
			}
		}
		for k, n := range held {
			if n > 1 {
				t.Errorf("%s: cell %v is in %d areas", c.Name, k, n)
			}
		}
		parts := map[string]int{}
		for _, a := range p.Areas {
			for _, q := range a.Parts {
				if q.Shape != nil {
					parts["s"+q.Shape.ID]++
				} else {
					parts["l"+q.Line.ID]++
				}
			}
		}
		for id, n := range parts {
			if n > 1 {
				t.Errorf("%s: %s lands in %d areas", c.Name, id, n)
			}
		}
	}
}

func TestEveryAnswerIsSettledUsedOrNotApplied(t *testing.T) {
	for _, c := range load(t, "testdata/placements.json") {
		_, answers, p := c.place(t)
		open := map[string]bool{}
		for _, d := range p.Doubts {
			if open[d.ID] {
				t.Errorf("%s: doubt %s is listed twice", c.Name, d.ID)
			}
			open[d.ID] = true
		}
		for _, id := range p.Settled {
			if _, ok := answers.Get(id); !ok || open[id] {
				t.Errorf("%s: %s is settled, answered %v, open %v", c.Name, id, ok, open[id])
			}
		}
		for _, id := range answers.Keys {
			settled, stale := slices.Contains(p.Settled, id), slices.Contains(p.AnswersNotApplied, id)
			if settled && stale {
				t.Errorf("%s: %s is settled and not applied", c.Name, id)
			}
			if answers.Accepted(id) && !settled && !stale {
				t.Errorf("%s: accepted %s is neither settled nor not applied", c.Name, id)
			}
		}
		var texts []string
		for _, b := range p.Blocks {
			texts = append(texts, b.Markdown)
		}
		if want := strings.TrimRightFunc(strings.Join(texts, "\n\n"), unicode.IsSpace) + "\n"; p.Markdown != want {
			t.Errorf("%s: markdown %q is not its blocks %q", c.Name, p.Markdown, want)
		}
	}
}

func TestAFlowAreaHoldingOnlyPartOfATiedLineHasNoFlow(t *testing.T) {
	for _, c := range load(t, "testdata/line_tied_outside.json") {
		_, _, p := c.place(t)
		if p.Areas[0].Kind != "flow" || p.Areas[0].Flow != nil {
			t.Errorf("area 1 is a %s with the flow %+v; want a flow area with none", p.Areas[0].Kind, p.Areas[0].Flow)
		}
		said := false
		for _, d := range p.Doubts {
			said = said || d.ID == "kind-1"
		}
		if !said {
			t.Errorf("no doubt says area 1 does not hold what its kind says: %+v", p.Doubts)
		}
	}
}

func sheet() *model.Page {
	c := &model.Cells{Name: "S", Xs: []float64{0, 64, 128}, Ys: []float64{0, 20, 40, 60}}
	c.Text.Set(model.Cell{Row: 0, Col: 0}, "一")
	c.Text.Set(model.Cell{Row: 2, Col: 1}, "三")
	return &model.Page{Number: 1, Width: 128, Height: 60, Cells: c}
}

func hint(ranges ...string) sheetplace.Hint {
	var h sheetplace.Hint
	for _, r := range ranges {
		h.Areas = append(h.Areas, sheetplace.AreaHint{Range: &r, Kind: "text"})
	}
	return h
}

// docslice#9: the first implementation reads row 0 as the row before the first. Here a range that names row 0 is
// written wrongly, and the cells it would have held are loose.
func TestARangeOnRowZeroIsWrittenWrongly(t *testing.T) {
	for _, r := range []string{"A0", "A0:B3", "A1:B0"} {
		p := sheetplace.Place(sheet(), hint(r), doubt.Answers{}, 0, nil)
		if len(p.Areas) != 0 || len(p.Doubts) != 2 || p.Doubts[0].ID != "range-1" || p.Doubts[0].What != "範囲の書き方が違う（A3:N85 の形で書く）" || p.Doubts[1].ID != "loose" {
			t.Errorf("%s: areas %d, doubts %v", r, len(p.Areas), p.Doubts)
		}
		if p.Text.InNoArea != 2 {
			t.Errorf("%s: tally %+v", r, p.Text)
		}
	}
	if p := sheetplace.Place(sheet(), hint("A1:B3"), doubt.Answers{}, 0, nil); len(p.Areas) != 1 || p.Areas[0].Cells.Len() != 2 {
		t.Errorf("A1:B3 holds %v", p.Areas)
	}
}

// A note whose tail ends on a cell with text marks that cell with its footnote, as a line from it would; one whose
// tail ends on an empty cell with no text running over it is a doubt.
func TestACalloutsTailMarksTheCellItEndsOn(t *testing.T) {
	pg := sheet()
	pg.Shapes = []model.Shape{
		{ID: "4", Box: model.Box{X: 70, Y: 0, W: 50, H: 15}, Kind: model.KindShape, Text: "注", Geometry: "wedgeRectCallout", Tip: &model.Point{X: 80, Y: 50}},
		{ID: "5", Box: model.Box{X: 70, Y: 20, W: 50, H: 15}, Kind: model.KindShape, Text: "空", Geometry: "wedgeRectCallout", Tip: &model.Point{X: 10, Y: 30}},
	}
	p := sheetplace.Place(pg, hint("A1:B3"), doubt.Answers{}, 0, nil)
	for _, want := range []string{"三[^1-1]", "[^1-1]: 注", "> 空"} {
		if !strings.Contains(p.Markdown, want) {
			t.Errorf("no %q in\n%s", want, p.Markdown)
		}
	}
	if len(p.Doubts) != 1 || p.Doubts[0].ID != "pointer-5" || p.Doubts[0].What != "吹き出しの先に文字のあるセルがない" ||
		p.Doubts[0].Boxes[0] != (model.Box{X: 10, Y: 20, W: 110, H: 15}) || len(p.Doubts[0].More) != 1 || p.Doubts[0].More[0].Value != "空" {
		t.Errorf("doubts %+v", p.Doubts)
	}
}

// A tail that ends on a picture or a shape with text points at that, even over a cell with text: the note stays a
// quote and is no doubt. A shape with nothing in it, such as a ring round the cell, and a shape that holds the note
// as well, such as a frame round the table, are not what it points at.
func TestACalloutsTailOnAShapePointsAtTheShape(t *testing.T) {
	note := model.Shape{ID: "4", Box: model.Box{X: 70, Y: 0, W: 50, H: 15}, Kind: model.KindShape, Text: "注", Geometry: "wedgeRectCallout", Tip: &model.Point{X: 80, Y: 50}}
	stamp := model.Shape{ID: "6", Box: model.Box{X: 84, Y: 42, W: 30, H: 15}, Kind: model.KindShape, Text: "再交付", Geometry: "rect"}
	picture := model.Shape{ID: "9", Box: model.Box{X: 84, Y: 42, W: 30, H: 15}, Kind: model.KindPicture}
	ring := model.Shape{ID: "8", Box: model.Box{X: 66, Y: 42, W: 60, H: 16}, Kind: model.KindShape, Text: "\n", Geometry: "rect"} // two empty paragraphs
	frame := model.Shape{ID: "7", Box: model.Box{X: 0, Y: 0, W: 128, H: 60}, Kind: model.KindShape, Text: "表1", Geometry: "rect"}
	for _, c := range []struct {
		name   string
		shapes []model.Shape
		area   string // a picture in an area makes the area a picture, so the picture's case keeps it out of one
		want   string
	}{
		{"on a stamp over a cell with text", []model.Shape{note, stamp}, "A1:B3", "> 注"},
		{"on a picture", []model.Shape{note, picture}, "A1:A3", "> 注"},
		{"in a frame", []model.Shape{note, frame}, "A1:B3", "三[^1-1]"},
		{"in a ring round the cell", []model.Shape{note, ring}, "A1:B3", "三[^1-1]"},
	} {
		pg := sheet()
		pg.Shapes = c.shapes
		p := sheetplace.Place(pg, hint(c.area), doubt.Answers{}, 0, nil)
		pointer := slices.ContainsFunc(p.Doubts, func(d doubt.Doubt) bool { return strings.HasPrefix(d.ID, "pointer-") })
		if !strings.Contains(p.Markdown, c.want) || pointer {
			t.Errorf("%s: no %q, or doubts %+v, in\n%s", c.name, c.want, p.Doubts, p.Markdown)
		}
	}
}

// Lines are read before tails: a cell a line from one note and the tail of another both point at carries the line's
// mark first.
func TestALinesMarkComesBeforeATailsOnOneCell(t *testing.T) {
	pg := sheet()
	pg.Shapes = []model.Shape{
		{ID: "4", Box: model.Box{X: 70, Y: 0, W: 50, H: 10}, Kind: model.KindShape, Text: "線", Geometry: "rect"},
		{ID: "5", Box: model.Box{X: 70, Y: 20, W: 50, H: 10}, Kind: model.KindShape, Text: "尾", Geometry: "wedgeRectCallout", Tip: &model.Point{X: 80, Y: 50}},
	}
	pg.Lines = []model.Line{{ID: "6", Box: model.Box{X: 80, Y: 10, W: 10, H: 40}, Ends: [2]model.Point{{X: 90, Y: 10}, {X: 80, Y: 52}}}}
	p := sheetplace.Place(pg, hint("A1:B3"), doubt.Answers{}, 0, nil)
	if !strings.Contains(p.Markdown, "三[^1-1][^1-2]") || !strings.Contains(p.Markdown, "[^1-1]: 線") || !strings.Contains(p.Markdown, "[^1-2]: 尾") {
		t.Errorf("marks in\n%s", p.Markdown)
	}
}
