package read

import (
	"slices"
	"strconv"
	"testing"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/ooxml"
)

func TestReachAddsHiddenRowsAtNoSize(t *testing.T) {
	height := func(i int) float64 { // row 2 is hidden
		if i == 1 {
			return 0
		}
		return 18
	}
	if got, want := reach([]float64{0, 18}, 40, 0, height, 100), []float64{0, 18, 18, 36, 54}; !slices.Equal(got, want) {
		t.Errorf("edges %v, want %v", got, want)
	}
}

func TestReachStopsAtTheEndOfTheSheetWithoutTheHiddenColumnsBeforeIt(t *testing.T) {
	width := func(i int) float64 { // columns from D on are hidden
		if i < 3 {
			return 64
		}
		return 0
	}
	if got, want := reach([]float64{0, 64}, 1000, 0, width, 10), []float64{0, 64, 128, 192}; !slices.Equal(got, want) {
		t.Errorf("edges %v, want %v", got, want)
	}
}

func TestReachKeepsTheHiddenColumnsUpToTheEdgeAShapeIsAnchoredBy(t *testing.T) {
	width := func(i int) float64 { // columns from D on are hidden
		if i < 3 {
			return 64
		}
		return 0
	}
	if got, want := reach([]float64{0, 64}, 1000, 5, width, 10), []float64{0, 64, 128, 192, 192, 192}; !slices.Equal(got, want) {
		t.Errorf("edges %v, want %v", got, want)
	}
}

func TestStretchStopsAtTheLastRowAndColumnOfTheSheet(t *testing.T) {
	c := &model.Cells{Xs: []float64{0}, Ys: []float64{0}, RowHeights: map[int]float64{}, ColWidth: 1, RowHeight: 1}
	far := model.Box{W: 1e9, H: 1e9}
	stretch(c, &model.Page{Shapes: []model.Shape{{Box: far}}}, model.Cell{})
	if len(c.Xs) != model.SheetColumns+1 || len(c.Ys) != model.SheetRows+1 {
		t.Errorf("%d column and %d row edges, want %d and %d", len(c.Xs), len(c.Ys), model.SheetColumns+1, model.SheetRows+1)
	}
}

func TestReachAddsNoShownColumnForTheEdgeAShapeIsAnchoredBy(t *testing.T) {
	width := func(int) float64 { return 64 }
	if got, want := reach([]float64{0, 64}, 64, 5, width, 10), []float64{0, 64}; !slices.Equal(got, want) {
		t.Errorf("edges %v, want %v", got, want)
	}
}

func TestReachAddsTheHiddenColumnsUpToTheAnchoredEdgeOnceTheShapesAreReached(t *testing.T) {
	width := func(i int) float64 { // columns from B on are hidden
		if i == 0 {
			return 64
		}
		return 0
	}
	if got, want := reach([]float64{0, 64}, 64, 3, width, 10), []float64{0, 64, 64, 64}; !slices.Equal(got, want) {
		t.Errorf("edges %v, want %v", got, want)
	}
}

// anchorOf is a two-cell anchor from cell from to cell to.
func anchorOf(from, to model.Cell) *ooxml.Node {
	corner := func(tag string, c model.Cell) *ooxml.Node {
		return &ooxml.Node{Local: tag, Children: []*ooxml.Node{{Local: "col", Text: strconv.Itoa(c.Col)}, {Local: "row", Text: strconv.Itoa(c.Row)}}}
	}
	return &ooxml.Node{Local: "twoCellAnchor", Children: []*ooxml.Node{corner("from", from), corner("to", to)}}
}

func TestFarCellTakesTheRowsFromRowsAndTheColumnsFromColumns(t *testing.T) {
	an := anchorOf(model.Cell{Row: 8, Col: 1}, model.Cell{Row: 12, Col: 6})
	for _, c := range []struct{ far, want model.Cell }{
		{model.Cell{}, model.Cell{Row: 12, Col: 6}},
		{model.Cell{Row: 3, Col: 30}, model.Cell{Row: 12, Col: 30}},
		{model.Cell{Row: 40, Col: 2}, model.Cell{Row: 40, Col: 6}},
	} {
		if got := farCell(c.far, an); got != c.want {
			t.Errorf("from %v: %v, want %v", c.far, got, c.want)
		}
	}
}

func TestStretchTakesTheEdgeOfEachSideFromItsOwnSide(t *testing.T) {
	c := &model.Cells{Xs: []float64{0}, Ys: []float64{0}, ColWidth: 64, RowHeight: 18, // the first 9 rows and columns hidden
		ColWidths: []model.ColWidth{{First: 0, Last: 8}}, RowHeights: map[int]float64{0: 0, 1: 0, 2: 0, 3: 0, 4: 0, 5: 0, 6: 0, 7: 0, 8: 0}}
	stretch(c, &model.Page{}, model.Cell{Row: 5, Col: 2})
	if len(c.Xs) != 3 || len(c.Ys) != 6 {
		t.Errorf("%d column and %d row edges, want 3 and 6", len(c.Xs), len(c.Ys))
	}
}

func TestStretchAddsNoHiddenRowOrColumnWhereTheDefaultIsHidden(t *testing.T) {
	c := &model.Cells{Xs: []float64{0}, Ys: []float64{0}, RowHeights: map[int]float64{}}
	stretch(c, &model.Page{}, model.Cell{Row: 1000000, Col: 16000})
	if len(c.Xs) != 1 || len(c.Ys) != 1 {
		t.Errorf("%d column and %d row edges, want 1 and 1", len(c.Xs), len(c.Ys))
	}
}
