package sheetsvg

import (
	"strings"
	"testing"
)

func TestACalloutsTailLeavesTheSideThatFacesItsTip(t *testing.T) {
	for _, c := range []struct {
		what   string
		x, y   int // of the tip, from the middle, in thousandths of a percent of the box
		starts string
	}{
		{"left", -150000, 0, "M0.0,"}, {"right", 150000, 10000, "M200.0,"}, {"above", 0, -150000, ",0.0L"}, {"below", 0, 150000, ",100.0L"},
	} {
		d, _, _ := presetPath("wedgeRectCallout", 200, 100, map[string]int{"adj1": c.x, "adj2": c.y})
		if tail := d[strings.LastIndex(d, "M"):]; !strings.Contains(tail[:strings.Index(tail, "L")+1], c.starts) {
			t.Errorf("%s: the tail is %s", c.what, tail)
		}
	}
	if d, _, _ := presetPath("wedgeRectCallout", 200, 100, map[string]int{"adj1": 10000, "adj2": 10000}); strings.Count(d, "M") != 1 {
		t.Errorf("a tip in the box has a tail: %s", d)
	}
}
