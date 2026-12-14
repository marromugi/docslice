package place_test

import (
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/doubt"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/place"
	"github.com/marromugi/docslice/internal/write"
)

func twoSteps() *model.Page {
	return &model.Page{Number: 1, Width: 300, Height: 200,
		Shapes: []model.Shape{{ID: "a", Box: model.Box{X: 20, Y: 80, W: 60, H: 30}, Kind: model.KindShape, Text: "申請"},
			{ID: "b", Box: model.Box{X: 200, Y: 80, W: 60, H: 30}, Kind: model.KindShape, Text: "承認"}},
		Lines: []model.Line{{ID: "l", Box: model.Box{X: 80, Y: 95, W: 120, H: 1}, Ends: [2]model.Point{{X: 80, Y: 95}, {X: 200, Y: 95}},
			Connects: [2]string{"a", "b"}, Arrow: [2]bool{false, true}}}}
}

// A flow asked for as both Mermaid and steps writes each once, in the order asked.
func TestAFlowAskedAsMermaidAndStepsWritesEachOnceInOrder(t *testing.T) {
	hint := place.Hint{Cols: 12, Areas: []place.AreaHint{{From: "A1", To: "L12", Ranged: true, Kind: "flow"}}}
	for _, parts := range [][]string{{"picture", "mermaid", "steps"}, {"picture", "steps", "mermaid"}, {"picture", "mermaid", "steps", "mermaid"}} {
		p := place.Put(twoSteps(), nil, hint, doubt.Answers{}, map[string][]string{"flow": parts})
		md := write.Markdown(p)
		chart, steps, picture := strings.Index(md, "```mermaid"), strings.Index(md, "1. "), strings.Index(md, "![")
		if strings.Count(md, "```mermaid") != 1 || strings.Count(md, "1. ") != 1 || picture < 0 || picture > min(chart, steps) || (chart < steps) != (parts[1] == "mermaid") {
			t.Errorf("%v:\n%s", parts, md)
		}
	}
}

func TestAnAreasOwnFormHoldsOverItsKinds(t *testing.T) {
	area := place.AreaHint{From: "A1", To: "L12", Ranged: true, Kind: "flow"}
	word, list := area, area
	word.As, word.AsWord = []string{"steps"}, "steps"
	list.As = []string{"picture", "steps"}
	for _, a := range []place.AreaHint{word, list} {
		md := write.Markdown(place.Put(twoSteps(), nil, place.Hint{Cols: 12, Areas: []place.AreaHint{a}}, doubt.Answers{}, map[string][]string{"flow": {"mermaid", "steps"}}))
		if strings.Contains(md, "```mermaid") || strings.Count(md, "1. ") != 1 {
			t.Errorf("%v:\n%s", a.As, md)
		}
	}
}
