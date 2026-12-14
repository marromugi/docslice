package flow_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/flow"
	"github.com/marromugi/docslice/internal/model"
)

func TestADocumentsHeaderIsNoLaneOfAFlow(t *testing.T) {
	at := func(x, y float64) model.Box { return model.Box{X: x, Y: y, W: 120, H: 40} }
	page := &model.Page{Number: 1, Width: 600, Height: 800,
		Shapes:        []model.Shape{{ID: "a", Box: at(50, 200), Kind: model.KindShape, Geometry: "rect", Text: "受付"}, {ID: "b", Box: at(400, 200), Kind: model.KindShape, Geometry: "rect", Text: "審査"}},
		Lines:         []model.Line{{ID: "l", Box: model.Box{X: 170, Y: 220, W: 230}, Ends: [2]model.Point{{X: 170, Y: 220}, {X: 400, Y: 220}}, Connects: [2]string{"a", "b"}, Arrow: [2]bool{false, true}}},
		BackdropTexts: []model.BoxText{{Box: model.Box{X: 50, Y: 20, W: 120, H: 16}, Text: "第1章 総則"}, {Box: model.Box{X: 400, Y: 20, W: 120, H: 16}, Text: "社内規程集"}}}
	for document, want := range map[bool]bool{false: true, true: false} {
		page.Document = document
		f := flow.Build(page, model.Box{W: 600, H: 800}, nil, nil, nil, nil)
		if got := strings.Contains(fmt.Sprintf("%+v", *f), "社内規程集"); got != want {
			t.Errorf("document %v: the header is a lane: %v, want %v", document, got, want)
		}
	}
}
