package place

import (
	"encoding/json"
	"testing"

	"github.com/marromugi/docslice/internal/doubt"
	"github.com/marromugi/docslice/internal/draw"
	"github.com/marromugi/docslice/internal/model"
)

func TestAParagraphIsMatchedByItsTextAsDrawn(t *testing.T) {
	at := model.Box{X: 10, Y: 10, W: 200, H: 16}
	lines := []line{{0, draw.TextLine{Box: at, Text: "総則 .......... 3"}}}
	para := model.Paragraph{Frame: at, Text: "総則\t3"}
	if out, left := matchParagraphs([]model.Paragraph{para}, lines); len(out) != 0 || len(left) != 1 {
		t.Errorf("by its text alone: matched %+v, left %+v", out, left)
	}
	para.Drawn = "総則..........3"
	if out, left := matchParagraphs([]model.Paragraph{para}, lines); len(out) != 1 || len(left) != 0 {
		t.Errorf("as drawn: matched %+v, left %+v", out, left)
	}
}

func TestADottedLineIsNotWrittenAgainBesideItsParagraph(t *testing.T) {
	frame := model.Box{X: 10, Y: 10, W: 200, H: 16}
	page := &model.Page{Number: 1, Width: 600, Height: 800, Document: true, Paragraphs: []model.Paragraph{{Frame: frame, Text: "総則\t3", Drawn: "総則..........3"}}}
	drawn := []draw.TextLine{{Box: model.Box{X: 10, Y: 10, W: 150, H: 16}, Text: "総則........"}}
	p := Put(page, drawn, whole(t), doubt.Answers{}, nil)
	if n := len(p.Areas[0].Items); n != 1 {
		t.Errorf("%d items, want the paragraph alone", n)
	}
}

func TestATableOfWhichThePlaceIsGuessedIsADoubt(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 800, Document: true}
	for guessed, want := range map[bool]int{false: 0, true: 1} {
		page.Tables = []model.Table{{ID: "t", Box: model.Box{X: 10, Y: 10, W: 200, H: 40}, Rows: [][]string{{"項目", "説明"}}, Guessed: guessed}}
		p := Put(page, nil, whole(t), doubt.Answers{}, nil)
		if len(p.Doubts) != want {
			t.Errorf("guessed %v: doubts %+v", guessed, p.Doubts)
		}
	}
}

func whole(t *testing.T) (h Hint) {
	t.Helper()
	if err := json.Unmarshal([]byte(`{"cols":12,"areas":[{"from":"A1","to":"L16","kind":"本文"}]}`), &h); err != nil {
		t.Fatal(err)
	}
	return h
}
