package steps

import (
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

// A box the screen puts on an area as it is, in the area's own kind, is a note on the area and asks for no kind; any
// other kind there, or the same kind elsewhere, was chosen.
func TestABoxOnAnAreaInItsOwnKindAsksForNoKind(t *testing.T) {
	table := builtArea{n: 1, kind: "table", box: &model.Box{X: 10, Y: 20, W: 300, H: 100}}
	left := builtArea{n: 2, kind: "text", box: &model.Box{X: 10, Y: 200, W: 300, H: 40}, omitted: true}
	areas := []builtArea{table, left}
	for _, c := range []struct {
		does string
		box  model.Box
		kind string
		asks bool
	}{
		{"a note on the table", model.Box{X: 10.4, Y: 19.6, W: 300.5, H: 99.8}, "table", false},
		{"the table given another kind", model.Box{X: 10, Y: 20, W: 300, H: 100}, "figure", true},
		{"a table drawn elsewhere", model.Box{X: 10, Y: 20, W: 150, H: 100}, "table", true},
		{"a note on the omitted area", model.Box{X: 10, Y: 200, W: 300, H: 40}, "omit", false},
		{"the omitted area asked back in its built kind", model.Box{X: 10, Y: 200, W: 300, H: 40}, "text", true},
	} {
		b := Box{Kind: c.kind, OwnKind: onAreaAsItIs(c.box, c.kind, areas)}
		_, asks := b.asked().Get("kind")
		if asks != c.asks {
			t.Errorf("%s: asks for a kind %t, want %t", c.does, asks, c.asks)
		}
	}
}
