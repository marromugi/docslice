package slidefacts_test

import (
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pyjson"
	"github.com/marromugi/docslice/internal/slidefacts"
)

func TestADocumentsPageSaysItsStylesAndTheGuessedPlaces(t *testing.T) {
	at := func(x, y float64) model.Box { return model.Box{X: x, Y: y, W: 90, H: 90} }
	pg := &model.Page{Number: 1, Width: 400, Height: 400, Document: true,
		Paragraphs: []model.Paragraph{
			{Frame: at(5, 5), Text: "総則", Style: "heading 1"},
			{Frame: at(105, 5), Text: "本文だ", Guessed: true},
			{Frame: at(5, 105), Text: "箱の字", Owner: "1", Style: "Caption"},
		},
		Tables: []model.Table{{ID: "t", Box: at(205, 105), Rows: [][]string{{"欄"}}, Guessed: true}},
		Shapes: []model.Shape{
			{ID: "1", Box: at(5, 105), Kind: model.KindShape, Geometry: "rect", Text: "箱の字"},
			{ID: "2", Box: at(105, 205), Kind: model.KindShape, Geometry: "ellipse", Guessed: true},
		},
		Lines: []model.Line{{ID: "3", Ends: [2]model.Point{{X: 5, Y: 305}, {X: 95, Y: 305}}, Guessed: true}},
	}
	facts := `{"cols": 4, "rows": 4, "parts": [{"n": 1, "type": "図形", "squares": "A2-A2", "starts": "箱の字", "paragraphs": 1, "styles": ["Caption"]}, ` +
		`{"n": 2, "type": "表", "squares": "C2-C2", "starts": "欄", "guessed": true, "rows": 1, "columns": 1}], "shapes_without_a_number": 1, ` +
		`"lines": {"count": 1, "tied_at_both_ends": 0}, "page_number_frames": [], "guessed_without_a_number": 2, ` +
		`"body": [{"squares": "A1-A1", "starts": "総則", "style": "heading 1"}, {"squares": "B1-B1", "starts": "本文だ", "guessed": true}]}`
	if got := pyjson.Dump(slidefacts.Facts(pg, 4)); got != facts {
		t.Errorf("facts\n  %s\nwant\n  %s", got, facts)
	}
	list := "# A1-D4 にあるもの（マスは 4 列）\n- 部品 1 図形 A2-A2 「箱の字」\n- 部品 2 表 1 行 C2-C2（位置は推定） 「欄」\n" +
		"- 段落（スタイル heading 1） A1-A1 「総則」\n- 段落 B1-B1（位置は推定） 「本文だ」\n- 番号のない図形（ellipse） B3-B3（位置は推定）\n" +
		"- 線、矢印なし: 結ばれていない端 A4-A4 から 結ばれていない端 A4-A4 へ（位置は推定）\n"
	if got, err := slidefacts.Look(pg, "A1-D4", 4); err != nil || got != list {
		t.Errorf("look\n%s%v\nwant\n%s", got, err, list)
	}
}

func TestGuessedNumberedPartsAndTheStylesOfAShape(t *testing.T) {
	at := func(x, y float64) model.Box { return model.Box{X: x, Y: y, W: 90, H: 90} }
	pg := &model.Page{Number: 1, Width: 400, Height: 400, Document: true,
		Paragraphs: []model.Paragraph{
			{Frame: at(5, 5), Text: "箱の一", Owner: "1", Style: "Caption"}, {Frame: at(5, 5), Text: "箱の二", Owner: "1", Style: "Caption"},
			{Frame: at(5, 5), Text: "箱の三", Owner: "1", Style: "List"}, {Frame: at(5, 305), Text: "本文だ"},
		},
		Tables: []model.Table{{ID: "t", Box: at(105, 105), Rows: [][]string{{"表一"}}}, {ID: "u", Box: at(205, 105), Rows: [][]string{{"表二"}}, Guessed: true}},
		Shapes: []model.Shape{{ID: "1", Box: at(5, 5), Kind: model.KindShape, Geometry: "rect", Text: "箱の一\n箱の二\n箱の三", Guessed: true}},
	}
	got := pyjson.Dump(slidefacts.Facts(pg, 4))
	for _, want := range []string{
		`"starts": "箱の一", "paragraphs": 3, "styles": ["Caption", "List"], "guessed": true`,
		`"starts": "表一", "rows"`, `"starts": "表二", "guessed": true`, `"body": [{"squares": "A4-A4", "starts": "本文だ"}]`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in\n%s", want, got)
		}
	}
	if look, err := slidefacts.Look(pg, "B2-C2", 4); err != nil || look != "# B2-C2 にあるもの（マスは 4 列）\n- 部品 2 表 1 行 B2-B2 「表一」\n- 部品 3 表 1 行 C2-C2（位置は推定） 「表二」\n" {
		t.Errorf("look\n%s%v", look, err)
	}
}

// A text in any cell of a document's table finds the table.
func TestFindReadsEveryCellOfADocumentsTable(t *testing.T) {
	box := model.Box{X: 10, Y: 10, W: 300, H: 100}
	pg := &model.Page{Number: 1, Width: 400, Height: 400, Document: true,
		Tables: []model.Table{{ID: "t1", Box: box, Rows: [][]string{{"書類", "部数"}, {"財産目録", "2"}, {"", "事業に関する書類"}}}}}
	for word, there := range map[string]bool{"部数": true, "財産目録": true, "事業に関する": true, "目録2": false, "規則": false} {
		if got := slidefacts.Find(pg, word, 12); strings.Contains(got, "部品 1 表 3 行") != there {
			t.Errorf("find %q: %q", word, got)
		}
	}
}
