package place_test

import (
	"reflect"
	"testing"

	"github.com/marromugi/docslice/internal/doubt"
	"github.com/marromugi/docslice/internal/draw"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/place"
)

type laid struct {
	id   string
	box  model.Box
	text string
}

// gridPage lays out a row of column headers over rows that each start with a row header, as a slide of shapes does.
func gridPage(shapes ...laid) *model.Page {
	pg := &model.Page{Number: 1, Width: 960, Height: 540}
	for _, s := range shapes {
		pg.Shapes = append(pg.Shapes, model.Shape{ID: s.id, Box: s.box, Kind: model.KindShape, Text: s.text})
		if s.text != "" {
			pg.Paragraphs = append(pg.Paragraphs, model.Paragraph{Frame: s.box, Text: s.text, Owner: s.id})
		}
	}
	return pg
}

func at(x, y, w, h float64) model.Box { return model.Box{X: x, Y: y, W: w, H: h} }

var stepGrid = []laid{
	{"h1", at(200, 40, 200, 30), "STEP 1"}, {"h2", at(450, 40, 200, 30), "STEP 2"}, {"h3", at(700, 40, 200, 30), "STEP 3"},
	{"r1", at(20, 100, 150, 100), "申請者"}, {"a1", at(200, 100, 200, 100), "書く"}, {"a2", at(450, 100, 200, 100), "そろえる"}, {"a3", at(700, 100, 200, 100), "出す"},
	{"t1", at(410, 140, 30, 20), ""}, {"t2", at(660, 140, 30, 20), ""}, // triangles between the steps, with no text
	{"r2", at(20, 250, 150, 100), "窓口"}, {"b1", at(200, 250, 200, 100), "受ける"}, {"b2", at(450, 250, 200, 100), "確かめる"}, {"b3", at(700, 250, 200, 100), "回す"},
}

func putAs(pg *model.Page, kind string) *place.Placement {
	hint := place.Hint{Cols: 12, Areas: []place.AreaHint{{From: "A1", To: "L7", Ranged: true, Kind: kind}}}
	return place.Put(pg, nil, hint, doubt.Answers{}, nil)
}

func kindsOf(its []*place.Item) []string {
	var out []string
	for _, it := range its {
		out = append(out, it.Kind)
	}
	return out
}

func TestShapesInRowsAndColumnsOfATableAreaAreOneTable(t *testing.T) {
	p := putAs(gridPage(stepGrid...), "table")
	its := p.Areas[0].Items
	if len(its) != 1 || its[0].Kind != place.Table {
		t.Fatalf("items = %v", kindsOf(its))
	}
	want := [][]string{{"", "STEP 1", "STEP 2", "STEP 3"}, {"申請者", "書く", "そろえる", "出す"}, {"窓口", "受ける", "確かめる", "回す"}}
	if !reflect.DeepEqual(its[0].Rows, want) {
		t.Errorf("rows = %q", its[0].Rows)
	}
	if got := len(its[0].From); got != 11 {
		t.Errorf("the table is written from %d paragraphs, not 11", got)
	}
	p.Close(nil)
	if p.Text.Written != 11 || p.Text.Paragraphs != 11 {
		t.Errorf("written %d of %d paragraphs, not 11 of 11", p.Text.Written, p.Text.Paragraphs)
	}
}

func TestChevronsThatOverlapANeighbourStillMakeATable(t *testing.T) {
	shapes := append([]laid(nil), stepGrid...)
	for i, s := range shapes {
		if s.id == "a2" || s.id == "b2" {
			shapes[i].box = at(300, s.box.Y, 350, s.box.H) // reaches back to the middle of the column before, and no further
		}
	}
	p := putAs(gridPage(shapes...), "table")
	if its := p.Areas[0].Items; len(its) != 1 || its[0].Kind != place.Table {
		t.Errorf("items = %v", kindsOf(its))
	}
}

func TestShapesThatAreNoGridAreLeftAsParagraphs(t *testing.T) {
	across := append([]laid(nil), stepGrid...)
	across = append(across, laid{"wide", at(200, 400, 450, 60), "二つの列にまたがる"})
	twoInACell := append([]laid(nil), stepGrid...)
	twoInACell = append(twoInACell, laid{"also", at(220, 120, 160, 40), "同じマス"})
	tall := append([]laid(nil), stepGrid...)
	tall = append(tall, laid{"tall", at(920, 100, 30, 250), "縦"})
	oneRow := []laid{{"x", at(100, 100, 100, 50), "一"}, {"y", at(300, 100, 100, 50), "二"}}
	oneColumn := []laid{{"x", at(100, 100, 100, 50), "一"}, {"y", at(100, 300, 100, 50), "二"}}
	stairs := []laid{{"x", at(100, 100, 100, 50), "一"}, {"y", at(300, 250, 100, 50), "二"}, {"z", at(500, 400, 100, 50), "三"}}
	sameID := append([]laid(nil), stepGrid...)
	for i := range sameID {
		if sameID[i].id == "b3" {
			sameID[i].id = "a1"
		}
	}
	for name, shapes := range map[string][]laid{"across two columns": across, "two in a cell": twoInACell, "across two rows": tall, "one row": oneRow,
		"one column": oneColumn, "stairs": stairs, "two shapes of one id": sameID} {
		p := putAs(gridPage(shapes...), "table")
		for _, it := range p.Areas[0].Items {
			if it.Kind != place.Paragraph {
				t.Errorf("%s: items = %v", name, kindsOf(p.Areas[0].Items))
				break
			}
		}
	}
}

func TestOnlyATableAreaWithNoTableOfTheFileIsMadeATable(t *testing.T) {
	for _, kind := range []string{"text", "figure", "flow"} {
		p := putAs(gridPage(stepGrid...), kind)
		for _, it := range p.Areas[0].Items {
			if it.Kind == place.Table {
				t.Errorf("%s: made a table", kind)
			}
		}
	}
	omitted := place.Hint{Cols: 12, Areas: []place.AreaHint{{From: "A1", To: "L7", Ranged: true, Kind: "table", Omit: true}}}
	picture := place.Hint{Cols: 12, Areas: []place.AreaHint{{From: "A1", To: "L7", Ranged: true, Kind: "table", As: []string{"picture"}}}}
	for name, hint := range map[string]place.Hint{"omitted": omitted, "a picture only": picture} {
		p := place.Put(gridPage(stepGrid...), nil, hint, doubt.Answers{}, nil)
		for _, it := range p.Areas[0].Items {
			if it.Kind == place.Table {
				t.Errorf("%s: made a table", name)
			}
		}
	}
	pg := gridPage(stepGrid...)
	pg.Tables = []model.Table{{ID: "tb", Box: at(200, 420, 300, 60), Rows: [][]string{{"表", "の"}, {"中", "身"}}}}
	p := putAs(pg, "table")
	tables := 0
	for _, it := range p.Areas[0].Items {
		if it.Kind == place.Table {
			tables++
			if it.Rows[0][0] != "表" {
				t.Errorf("rows = %q", it.Rows)
			}
		}
	}
	if tables != 1 {
		t.Errorf("items = %v", kindsOf(p.Areas[0].Items))
	}
}

// A paragraph the picture spells is placed before one it does not, whatever their order in the file.
func TestACellIsItsShapesParagraphsInTheFilesOrder(t *testing.T) {
	pg := gridPage(stepGrid...)
	for i, para := range pg.Paragraphs {
		if para.Owner == "a1" {
			pg.Paragraphs = append(pg.Paragraphs[:i+1], append([]model.Paragraph{{Frame: para.Frame, Text: "下の段", Owner: "a1"}}, pg.Paragraphs[i+1:]...)...)
			break
		}
	}
	drawn := []draw.TextLine{{Box: at(210, 150, 60, 16), Text: "下の段"}}
	hint := place.Hint{Cols: 12, Areas: []place.AreaHint{{From: "A1", To: "L7", Ranged: true, Kind: "table"}}}
	p := place.Put(pg, drawn, hint, doubt.Answers{}, nil)
	its := p.Areas[0].Items
	if len(its) != 1 || its[0].Kind != place.Table {
		t.Fatalf("items = %v", kindsOf(its))
	}
	if got := its[0].Rows[1][1]; got != "書く\n下の段" {
		t.Errorf("cell = %q", got)
	}
}

func TestTwoRowsOfTwoAreATable(t *testing.T) {
	p := putAs(gridPage(laid{"x", at(100, 100, 100, 50), "一"}, laid{"y", at(300, 100, 100, 50), "二"},
		laid{"z", at(100, 300, 100, 50), "三"}, laid{"w", at(300, 300, 100, 50), "四"}), "table")
	its := p.Areas[0].Items
	if len(its) != 1 || its[0].Kind != place.Table || !reflect.DeepEqual(its[0].Rows, [][]string{{"一", "二"}, {"三", "四"}}) {
		t.Errorf("items = %v", kindsOf(its))
	}
}

// A box whose centre lies on the end of a band joins it.
func TestACentreOnTheEndOfARowJoinsIt(t *testing.T) {
	p := putAs(gridPage(laid{"a", at(0, 100, 100, 100), "上"}, laid{"b", at(200, 150, 100, 100), "ずれた"},
		laid{"c", at(0, 400, 100, 50), "下"}, laid{"d", at(200, 400, 100, 50), "下の右"}), "table")
	its := p.Areas[0].Items
	if len(its) != 1 || its[0].Kind != place.Table || !reflect.DeepEqual(its[0].Rows, [][]string{{"上", "ずれた"}, {"下", "下の右"}}) {
		t.Errorf("items = %v", kindsOf(its))
	}
}

// A band narrows to what all its boxes span: a box whose centre lies past that starts the next band.
func TestARowIsWhatAllItsBoxesSpan(t *testing.T) {
	p := putAs(gridPage(laid{"a", at(0, 100, 100, 100), "高い"}, laid{"b", at(200, 148, 100, 4), "細い"},
		laid{"c", at(0, 170, 100, 60), "下"}, laid{"d", at(200, 175, 100, 50), "下の右"}), "table")
	its := p.Areas[0].Items
	if len(its) != 1 || its[0].Kind != place.Table || !reflect.DeepEqual(its[0].Rows, [][]string{{"高い", "細い"}, {"下", "下の右"}}) {
		t.Errorf("items = %v", kindsOf(its))
	}
}

func undrawnDoubt(p *place.Placement) *doubt.Doubt {
	for i, d := range p.Doubts {
		if d.ID == "undrawn" {
			return &p.Doubts[i]
		}
	}
	return nil
}

// Each cell the picture does not spell is asked about where it lies, as a paragraph outside a table is.
func TestACellThePictureDoesNotSpellIsAskedAbout(t *testing.T) {
	var drawn []draw.TextLine
	for _, s := range stepGrid {
		if s.text != "" && s.id != "b3" {
			drawn = append(drawn, draw.TextLine{Box: at(s.box.X+5, s.box.Y+5, 60, 16), Text: s.text})
		}
	}
	hint := place.Hint{Cols: 12, Areas: []place.AreaHint{{From: "A1", To: "L7", Ranged: true, Kind: "table"}}}
	p := place.Put(gridPage(stepGrid...), drawn, hint, doubt.Answers{}, nil)
	if its := p.Areas[0].Items; len(its) != 1 || its[0].Kind != place.Table {
		t.Fatalf("items = %v", kindsOf(its))
	}
	d := undrawnDoubt(p)
	if d == nil || len(d.Boxes) != 1 || d.Boxes[0] != at(700, 250, 200, 100) {
		t.Errorf("undrawn doubt = %+v", d)
	}
	if d := undrawnDoubt(putAs(gridPage(stepGrid...), "table")); d == nil || len(d.Boxes) != 11 {
		t.Errorf("with nothing drawn, undrawn doubt = %+v", d)
	}
}

func TestACellKeepsTheNumberDrawnBeforeItsText(t *testing.T) {
	var drawn []draw.TextLine
	for _, s := range stepGrid {
		if s.text != "" {
			text := s.text
			if s.id == "a1" {
				text = "1. " + text
			}
			drawn = append(drawn, draw.TextLine{Box: at(s.box.X+5, s.box.Y+5, 60, 16), Text: text})
		}
	}
	hint := place.Hint{Cols: 12, Areas: []place.AreaHint{{From: "A1", To: "L7", Ranged: true, Kind: "table"}}}
	p := place.Put(gridPage(stepGrid...), drawn, hint, doubt.Answers{}, nil)
	its := p.Areas[0].Items
	if len(its) != 1 || its[0].Kind != place.Table {
		t.Fatalf("items = %v", kindsOf(its))
	}
	if got := its[0].Rows[1][1]; got != "1. 書く" {
		t.Errorf("cell = %q", got)
	}
}

// Drawn text no paragraph accounts for stays beside the table, in reading order.
func TestTextBesideTheTableStaysInReadingOrder(t *testing.T) {
	drawn := []draw.TextLine{{Box: at(200, 5, 100, 16), Text: "ぬけ"}}
	hint := place.Hint{Cols: 12, Areas: []place.AreaHint{{From: "A1", To: "L7", Ranged: true, Kind: "table"}}}
	p := place.Put(gridPage(stepGrid...), drawn, hint, doubt.Answers{}, nil)
	if got := kindsOf(p.Areas[0].Items); !reflect.DeepEqual(got, []string{place.Row, place.Table}) {
		t.Errorf("items = %v", got)
	}
}
