package steps

import (
	"testing"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pyjson"
)

// A box the screen puts on an area as it is, in the area's own kind, is a note on the area and asks for no kind; any
// other kind there, or the same kind elsewhere, was chosen.
func TestABoxOnAnAreaInItsOwnKindAsksForNoKind(t *testing.T) {
	table := builtArea{n: 1, kind: "table", box: &model.Box{X: 10, Y: 20, W: 300, H: 100}}
	left := builtArea{n: 2, kind: "text", box: &model.Box{X: 10, Y: 200, W: 300, H: 40}, omitted: true}
	past := builtArea{n: 3, kind: "figure", box: &model.Box{X: -5, Y: 300, W: 700, H: 50}} // past the page's left and right edges
	low := builtArea{n: 4, kind: "image", box: &model.Box{X: 0, Y: 100, W: 50, H: 450}}    // past the page's bottom edge
	areas := []builtArea{table, left, past, low}
	for _, c := range []struct {
		does string
		box  model.Box
		kind string
		asks bool
	}{
		{"a note on the table", model.Box{X: 10.4, Y: 19.6, W: 300.5, H: 99.8}, "table", false},
		{"the table given another kind", model.Box{X: 10, Y: 20, W: 300, H: 100}, "figure", true},
		{"a table drawn narrower", model.Box{X: 10, Y: 20, W: 150, H: 100}, "table", true},
		{"a table drawn wider", model.Box{X: 10, Y: 20, W: 400, H: 100}, "table", true},
		{"a table drawn to the left", model.Box{X: 0, Y: 20, W: 300, H: 100}, "table", true},
		{"a note on the omitted area", model.Box{X: 10, Y: 200, W: 300, H: 40}, "omit", false},
		{"the omitted area asked back in its built kind", model.Box{X: 10, Y: 200, W: 300, H: 40}, "text", true},
		{"a note on an area past the page's edges, kept within the page as the screen keeps it", model.Box{X: 0, Y: 300, W: 600, H: 50}, "figure", false},
		{"a note on an area past the page's bottom edge, its height kept within the page's", model.Box{X: 0, Y: 100, W: 50, H: 400}, "image", false},
	} {
		b := Box{Kind: c.kind, OwnKind: onAreaAsItIs(c.box, c.kind, areas, 600, 400)}
		_, asks := b.asked().Get("kind")
		if asks != c.asks {
			t.Errorf("%s: asks for a kind %t, want %t", c.does, asks, c.asks)
		}
	}
}

// An area doubts.json says is omitted is read as omitted, so a note on it in omit asks for no kind; one it says
// nothing of is not.
func TestReadAreasTellsWhichAreOmitted(t *testing.T) {
	parsed, err := pyjson.Parse([]byte(`[{"n": 1, "kind": "text", "box": [0, 0, 10, 10], "omitted": true},
		{"n": 2, "kind": "text", "box": [0, 10, 10, 10]}]`))
	if err != nil {
		t.Fatal(err)
	}
	areas := readAreas(parsed.([]any), map[int]bool{2: true})
	if len(areas) != 2 || !areas[0].omitted || areas[1].omitted || areas[0].doubtful || !areas[1].doubtful || areas[0].ownKind() != "omit" || areas[1].ownKind() != "text" {
		t.Errorf("areas = %+v, want area 1 omitted and area 2 doubted", areas)
	}
}
