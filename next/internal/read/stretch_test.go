package read

import (
	"slices"
	"testing"

	"github.com/marromugi/docslice/internal/model"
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
