package sheetsvg

import "testing"

func TestBeyondAddsTheSizeOfEachRowPastTheEdges(t *testing.T) {
	size := func(k int) float64 { return float64(k + 1) } // row k is k+1 high
	if got := beyond([]float64{0, 1, 3}, 4, size); got != 3+3+4 {
		t.Errorf("edge 4 at %v, want 10", got)
	}
	if got := beyond([]float64{0, 1, 3}, 3, size); got != 3+3 {
		t.Errorf("edge 3 at %v, want 6", got)
	}
	if got := beyond([]float64{0, 1, 3}, 1, size); got != 1 {
		t.Errorf("edge 1 at %v, want 1", got)
	}
}
