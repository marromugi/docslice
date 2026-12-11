package read

import (
	"slices"
	"testing"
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

func TestReachKeepsTheHiddenColumnsThroughTheOneAShapeIsAnchoredIn(t *testing.T) {
	width := func(i int) float64 { // columns from D on are hidden
		if i < 3 {
			return 64
		}
		return 0
	}
	if got, want := reach([]float64{0, 64}, 1000, 5, width, 10), []float64{0, 64, 128, 192, 192, 192, 192}; !slices.Equal(got, want) {
		t.Errorf("edges %v, want %v", got, want)
	}
}
