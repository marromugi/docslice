package sheetplace_test

import (
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/doubt"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/sheetplace"
)

// A flow asked for as both Mermaid and steps writes each once, in the order asked.
func TestAFlowAskedAsMermaidAndStepsWritesEachOnceInOrder(t *testing.T) {
	c := &model.Cells{Name: "S", Xs: []float64{0, 60, 120, 180, 240, 300}}
	for y := 0.0; y <= 200; y += 20 {
		c.Ys = append(c.Ys, y)
	}
	whole := "A1:E10"
	put := func(own, kinds []string) string {
		hint := sheetplace.Hint{Areas: []sheetplace.AreaHint{{Range: &whole, Kind: "flow", As: own}}}
		pg := &model.Page{Number: 1, Width: 300, Height: 200, Cells: c,
			Shapes: []model.Shape{{ID: "a", Box: model.Box{X: 20, Y: 80, W: 60, H: 30}, Kind: model.KindShape, Text: "申請"},
				{ID: "b", Box: model.Box{X: 200, Y: 80, W: 60, H: 30}, Kind: model.KindShape, Text: "承認"}},
			Lines: []model.Line{{ID: "l", Box: model.Box{X: 80, Y: 95, W: 120, H: 1}, Ends: [2]model.Point{{X: 80, Y: 95}, {X: 200, Y: 95}},
				Connects: [2]string{"a", "b"}, Arrow: [2]bool{false, true}}}}
		return sheetplace.Place(pg, hint, doubt.Answers{}, 0, map[string][]string{"flow": kinds}).Markdown
	}
	for _, parts := range [][]string{{"picture", "mermaid", "steps"}, {"picture", "steps", "mermaid"}} {
		md := put(nil, parts)
		chart, steps := strings.Index(md, "```mermaid"), strings.Index(md, "1. ")
		if strings.Count(md, "```mermaid") != 1 || strings.Count(md, "1. ") != 1 || (chart < steps) != (parts[1] == "mermaid") {
			t.Errorf("%v:\n%s", parts, md)
		}
	}
	if md := put([]string{"steps"}, []string{"mermaid", "steps"}); strings.Contains(md, "```mermaid") || strings.Count(md, "1. ") != 1 {
		t.Errorf("an area's own form does not hold over its kind's:\n%s", md)
	}
}
