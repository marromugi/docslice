package sheetplace_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/doubt"
	"github.com/marromugi/docslice/internal/kinds"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pyjson"
	"github.com/marromugi/docslice/internal/sheetplace"
)

// saidSheet is a sheet of 64×20 cells, A1:D5, with 一 in A1, 二 in C1 and 三 in B3.
func saidSheet(shapes ...model.Shape) *model.Page {
	c := &model.Cells{Name: "S", Xs: []float64{0, 64, 128, 192, 256}, Ys: []float64{0, 20, 40, 60, 80, 100}}
	c.Text.Set(model.Cell{Row: 0, Col: 0}, "一")
	c.Text.Set(model.Cell{Row: 0, Col: 2}, "二")
	c.Text.Set(model.Cell{Row: 2, Col: 1}, "三")
	return &model.Page{Number: 1, Width: 256, Height: 100, Cells: c, Shapes: shapes}
}

func placeSaid(t *testing.T, pg *model.Page, areas string) *sheetplace.Placement {
	t.Helper()
	var h sheetplace.Hint
	if err := json.Unmarshal([]byte(areas), &h); err != nil {
		t.Fatal(err)
	}
	return sheetplace.Place(pg, h, doubt.Answers{}, 0, nil)
}

func has(t *testing.T, p *sheetplace.Placement, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(p.Markdown, w) {
			t.Errorf("no %q in\n%s", w, p.Markdown)
		}
	}
}

func hasNot(t *testing.T, p *sheetplace.Placement, not ...string) {
	t.Helper()
	for _, w := range not {
		if strings.Contains(p.Markdown, w) {
			t.Errorf("%q in\n%s", w, p.Markdown)
		}
	}
}

func ids(p *sheetplace.Placement) []string {
	var out []string
	for _, d := range p.Doubts {
		out = append(out, d.ID)
	}
	return out
}

// over is a note over C4:D4, whose tail, if given one, ends on 三 in B3.
func over(tail bool) model.Shape {
	s := model.Shape{ID: "4", Box: model.Box{X: 130, Y: 62, W: 120, H: 16}, Kind: model.KindShape, Text: "注", Geometry: "wedgeRectCallout"}
	if tail {
		s.Tip = &model.Point{X: 80, Y: 50}
	}
	return s
}

const whole = `{"areas": [{"range": "A1:D5", "kind": "other"}], "notes": `

func TestANoteSaidIsTheCellsFootnote(t *testing.T) {
	p := placeSaid(t, saidSheet(over(false)), whole+`[{"range": "C4:D4", "on": "A1"}]}`)
	has(t, p, "一[^1-1]", "[^1-1]: 注")
	if len(p.Doubts) != 0 {
		t.Errorf("doubts %+v", p.Doubts)
	}
}

// What areas.json says takes the place of what the file draws: the tail's cell, and a line's, carry no mark, and a
// tail that ends on nothing is no doubt.
func TestANoteSaidTakesThePlaceOfItsTailAndLines(t *testing.T) {
	p := placeSaid(t, saidSheet(over(true)), whole+`[{"range": "C4:D4", "on": "A1"}]}`)
	has(t, p, "一[^1-1]")
	hasNot(t, p, "三[^")

	pg := saidSheet(over(false))
	pg.Lines = []model.Line{{ID: "6", Box: model.Box{X: 80, Y: 50, W: 50, H: 20}, Ends: [2]model.Point{{X: 130, Y: 70}, {X: 80, Y: 50}}}}
	p = placeSaid(t, pg, whole+`[{"range": "C4:D4", "on": "A1"}]}`)
	has(t, p, "一[^1-1]")
	hasNot(t, p, "三[^")

	lost := over(true)
	lost.Tip = &model.Point{X: 10, Y: 90}
	if p = placeSaid(t, saidSheet(lost), whole+`[{"range": "C4:D4", "on": "A1"}]}`); len(p.Doubts) != 0 {
		t.Errorf("doubts %v", ids(p))
	}
}

// Tying one note leaves every other as the file draws it: a tied note's line is not taken for one of a note beside it,
// a line that ends by a tied picture still marks its cell, and the lines and tails of the rest are read.
func TestTyingANoteLeavesTheOthers(t *testing.T) {
	note := func(id, text string, x, y float64) model.Shape {
		return model.Shape{ID: id, Box: model.Box{X: x, Y: y, W: 60, H: 18}, Kind: model.KindShape, Text: text, Geometry: "rect"}
	}
	line := func(id, from string, a, b model.Point) model.Line {
		return model.Line{ID: id, Box: model.Box{X: min(a.X, b.X), Y: min(a.Y, b.Y), W: max(a.X-b.X, b.X-a.X), H: max(a.Y-b.Y, b.Y-a.Y)}, Ends: [2]model.Point{a, b}, Connects: [2]string{from}}
	}
	shape := note("2", "甲", 130, 61)
	under := note("3", "乙", 130, 80)
	tailed := note("5", "丙", 194, 61)
	tailed.Tip = &model.Point{X: 150, Y: 10} // 二 in C1
	pg := saidSheet(shape, under, tailed)
	pg.Lines = []model.Line{line("7", "2", model.Point{X: 140, Y: 79}, model.Point{X: 80, Y: 50}), // 甲 to 三 in B3
		line("8", "3", model.Point{X: 131, Y: 95}, model.Point{X: 80, Y: 50})} // 乙 to 三
	p := placeSaid(t, pg, whole+`[{"range": "C4", "on": "A1"}]}`)
	has(t, p, "一[^1-1]", "[^1-1]: 甲", "三[^1-3]", "[^1-3]: 乙", "二[^1-2]", "[^1-2]: 丙")

	pg.Lines = pg.Lines[:1] // nothing of 乙 points anywhere
	p = placeSaid(t, pg, whole+`[{"range": "C4", "on": "A1"}]}`)
	has(t, p, "一[^1-1]", "[^1-1]: 甲", "> 乙")
	hasNot(t, p, "三[^")

	pic := model.Shape{ID: "9", Box: model.Box{X: 4, Y: 44, W: 73, H: 12}, Kind: model.KindPicture, Image: "a.png"} // 3 px from the line's end
	pg = saidSheet(shape, pic)
	pg.Lines = []model.Line{line("7", "2", model.Point{X: 140, Y: 61}, model.Point{X: 80, Y: 50})}
	has(t, placeSaid(t, pg, whole+`[{"range": "A3", "on": "A1"}]}`), "一[^1-1]", "[^1-1]: ![注釈](note_1.png)", "三[^1-2]", "[^1-2]: 甲")
}

// A note whose centre is on a corner four cells share is in the one below it and to its right, and in no other.
func TestANoteCentredOnACorner(t *testing.T) {
	s := over(false)
	s.Box = model.Box{X: 64, Y: 40, W: 128, H: 40} // B3:C4
	for at, in := range map[string]bool{"C4": true, "B3": false, "B4": false, "C3": false} {
		p := placeSaid(t, saidSheet(s), whole+`[{"range": "`+at+`", "on": "A1"}]}`)
		if got := strings.Contains(p.Markdown, "一[^1-1]"); got != in {
			t.Errorf("%s takes it: %v, want %v", at, got, in)
		}
	}
}

// A picture said to be a note is its cell's footnote as a picture, and does not make the area it lies in one.
func TestAPictureSaidIsAFootnote(t *testing.T) {
	pic := model.Shape{ID: "9", Box: model.Box{X: 130, Y: 62, W: 120, H: 16}, Kind: model.KindPicture, Image: "a.png"}
	if p := placeSaid(t, saidSheet(pic), whole+`[]}`); !p.Areas[0].Pictured {
		t.Error("the picture does not make its area one when nothing is said of it")
	}
	first := model.Shape{ID: "8", Box: model.Box{X: 130, Y: 42, W: 60, H: 16}, Kind: model.KindShape, Text: "先"}
	p := placeSaid(t, saidSheet(pic, first), whole+`[{"range": "C4:D4", "on": "B3"}]}`)
	has(t, p, "三[^1-1]", "[^1-1]: ![注釈](note_2.png)", "> 先")
	if p.Areas[0].Pictured {
		t.Error("the area is shown as a picture")
	}
	if want := []sheetplace.NotePicture{{Name: "note_2.png", Box: pic.Box}}; !reflect.DeepEqual(p.NotePictures, want) {
		t.Errorf("pictures %+v, want %+v", p.NotePictures, want)
	}
}

// A picture said that lies in no area is not also asked about as left over.
func TestAPictureSaidInNoAreaIsNotLeftOver(t *testing.T) {
	pic := model.Shape{ID: "9", Box: model.Box{X: 130, Y: 62, W: 120, H: 16}, Kind: model.KindPicture, Image: "a.png"}
	areas := `{"areas": [{"range": "A1:D3", "kind": "other"}], "notes": `
	if got := ids(placeSaid(t, saidSheet(pic), areas+`[]}`)); !reflect.DeepEqual(got, []string{"loose"}) {
		t.Fatalf("doubts %v when nothing is said", got)
	}
	p := placeSaid(t, saidSheet(pic), areas+`[{"range": "C4:D4", "on": "A1"}]}`)
	has(t, p, "一[^1-1]", "[^1-1]: ![注釈](note_1.png)")
	if len(p.Doubts) != 0 {
		t.Errorf("doubts %v", ids(p))
	}
}

// A note said is written wherever it lies: in an area shown as a picture, in one left out, and in none.
func TestANoteSaidIsWrittenWhereverItLies(t *testing.T) {
	for name, area := range map[string]string{"picture": `, {"range": "C4:D5", "kind": "figure"}`, "left out": `, {"range": "C4:D5", "kind": "note", "omit": true}`, "none": ""} {
		p := placeSaid(t, saidSheet(over(false)), `{"areas": [{"range": "A1:C3", "kind": "other"}`+area+`], "notes": [{"range": "C4:D4", "on": "A1"}]}`)
		if !strings.Contains(p.Markdown, "一[^1-1]") || strings.Count(p.Markdown, "注") != 1 || !strings.Contains(p.Markdown, "[^1-1]: 注") {
			t.Errorf("%s: not one footnote in\n%s", name, p.Markdown)
		}
		hasNot(t, p, "area_2.png") // nothing but the note was in it
	}
}

// The note goes on the first cell with text in "on", row by row; a merged cell is met by any of its cells. A note
// said twice goes on both cells, and a range takes every note whose centre it holds, and no other.
func TestWhichCellsAndWhichNotes(t *testing.T) {
	for range 20 { // the cells are looked through in no order of their own
		p := placeSaid(t, saidSheet(over(false)), whole+`[{"range": "C4:D4", "on": "B1:C3"}]}`)
		has(t, p, "二[^1-1]")
		hasNot(t, p, "三[^", "一[^")
	}

	pg := saidSheet(over(false))
	pg.Cells.Merged.Set(model.Cell{Row: 2, Col: 1}, model.Cell{Row: 2, Col: 2}) // B3:C3
	has(t, placeSaid(t, pg, whole+`[{"range": "C4:D4", "on": "C3"}]}`), "三[^1-1]")

	p := placeSaid(t, saidSheet(over(false)), whole+`[{"range": "C4:D4", "on": "A1"}, {"range": "C4:D4", "on": "B3"}]}`)
	has(t, p, "一[^1-1]", "三[^1-1]")
	if n := strings.Count(p.Markdown, "[^1-1]: 注"); n != 1 {
		t.Errorf("the footnote is written %d times in\n%s", n, p.Markdown)
	}

	blank := model.Shape{ID: "5", Box: model.Box{X: 130, Y: 60, W: 120, H: 20}, Kind: model.KindShape, Geometry: "rect"} // the frame the text lies in
	p = placeSaid(t, saidSheet(blank, over(false)), whole+`[{"range": "C4:D4", "on": "A1"}]}`)
	has(t, p, "一[^1-1]", "[^1-1]: 注")
	hasNot(t, p, "[^1-2]")

	beside := model.Shape{ID: "5", Box: model.Box{X: 130, Y: 78, W: 120, H: 20}, Kind: model.KindShape, Text: "隣"} // meets row 4, centre in row 5
	p = placeSaid(t, saidSheet(over(false), beside), whole+`[{"range": "C4:D4", "on": "A1"}]}`)
	has(t, p, "[^1-1]: 注", "> 隣")
	p = placeSaid(t, saidSheet(over(false), beside), whole+`[{"range": "C4:D5", "on": "A1"}]}`)
	has(t, p, "一[^1-1][^1-2]", "[^1-1]: 注", "[^1-2]: 隣")
}

// A cell in no area takes a note as it is written with the rest of them, and none once they are left out.
func TestANoteSaidOnACellInNoArea(t *testing.T) {
	var h sheetplace.Hint
	if err := json.Unmarshal([]byte(`{"areas": [{"range": "A2:D5", "kind": "other"}], "notes": [{"range": "C4:D4", "on": "A1"}]}`), &h); err != nil {
		t.Fatal(err)
	}
	has(t, sheetplace.Place(saidSheet(over(false)), h, doubt.Answers{}, 0, nil), "一[^1-1]", "[^1-1]: 注")

	var omit doubt.Answers
	omit.Add("loose", doubt.Answer{Choice: kinds.Omit})
	p := sheetplace.Place(saidSheet(over(false)), h, omit, 0, nil)
	has(t, p, "> 注")
	if got := ids(p); !reflect.DeepEqual(got, []string{"note-1"}) {
		t.Errorf("doubts %v", got)
	}
}

// What areas.json says and cannot be done is a doubt, and the note stays as the file has it.
func TestANoteSaidThatCannotBeTiedIsADoubt(t *testing.T) {
	for _, c := range []struct{ name, areas, what string }{
		{"range written wrongly", whole + `[{"range": "C4-D4", "on": "A1"}]}`, "注釈の範囲か付け先の書き方が違う（H4:J6 や D6 の形で書く）"},
		{"cell written wrongly", whole + `[{"range": "C4:D4"}]}`, "注釈の範囲か付け先の書き方が違う（H4:J6 や D6 の形で書く）"},
		{"range off the sheet, down", whole + `[{"range": "C6:D6", "on": "A1"}]}`, "注釈の範囲か付け先がシートの外にある（このシートにその行や列はない）"},
		{"range off the sheet, across", whole + `[{"range": "E4", "on": "A1"}]}`, "注釈の範囲か付け先がシートの外にある（このシートにその行や列はない）"},
		{"cell off the sheet, down", whole + `[{"range": "C4:D4", "on": "A6"}]}`, "注釈の範囲か付け先がシートの外にある（このシートにその行や列はない）"},
		{"cell off the sheet, across", whole + `[{"range": "C4:D4", "on": "E1"}]}`, "注釈の範囲か付け先がシートの外にある（このシートにその行や列はない）"},
		{"a column past any sheet's", whole + `[{"range": "C4:D4", "on": "ZZZZZZZZZZZZZZ1"}]}`, "注釈の範囲か付け先がシートの外にある（このシートにその行や列はない）"},
		{"a range past any sheet's columns", whole + `[{"range": "ZZZZZZZZZZZZZZ1", "on": "A1"}]}`, "注釈の範囲か付け先がシートの外にある（このシートにその行や列はない）"},
		{"no note there", whole + `[{"range": "A4:B5", "on": "A1"}]}`, "注釈の範囲に、文字のある図形も絵もない"},
		{"no text there", whole + `[{"range": "C4:D4", "on": "A5"}]}`, "注釈の付け先に、文書に書かれる文字のあるセルがない"},
		{"the text is left out", `{"areas": [{"range": "A2:D5", "kind": "other"}, {"range": "A1:D1", "kind": "note", "omit": true}], "notes": [{"range": "C4:D4", "on": "A1"}]}`,
			"注釈の付け先に、文書に書かれる文字のあるセルがない"},
	} {
		p := placeSaid(t, saidSheet(over(true)), c.areas)
		has(t, p, "三[^1-1]", "[^1-1]: 注") // its tail's cell
		if len(p.Doubts) != 1 || p.Doubts[0].ID != "note-1" || p.Doubts[0].What != c.what || !reflect.DeepEqual(p.Doubts[0].Choices(), []string{"accept"}) {
			t.Errorf("%s: doubts %+v", c.name, p.Doubts)
		}
	}
	p := placeSaid(t, saidSheet(over(false)), whole+`[{"range": "C4:D4", "on": "A1"}, {"range": "A4", "on": "B3"}]}`)
	if want := (pyjson.Object{{Key: "range", Value: "A4"}, {Key: "on", Value: "B3"}}); len(p.Doubts) != 1 || p.Doubts[0].ID != "note-2" || !reflect.DeepEqual(p.Doubts[0].More, want) {
		t.Errorf("doubts %+v, want note-2 with %v", p.Doubts, want)
	}
	if want := []model.Box{{X: 0, Y: 60, W: 64, H: 20}, {X: 64, Y: 40, W: 64, H: 20}}; !reflect.DeepEqual(p.Doubts[0].Boxes, want) {
		t.Errorf("boxes %v, want %v", p.Doubts[0].Boxes, want)
	}
	for _, bad := range []string{`"range": "x", "on": "A1"`, `"range": "Z99", "on": "A1"`, `"range": "A4", "on": "A1"`, `"range": "C4:D4", "on": "A5"`} {
		p = placeSaid(t, saidSheet(over(false)), whole+`[{"range": "C4:D4", "on": "B3"}, {`+bad+`}, {"range": "C4:D4", "on": "A1"}]}`)
		has(t, p, "三[^1-1]", "一[^1-1]")
		hasNot(t, p, "> 注")
	}
	p = placeSaid(t, saidSheet(over(false)), whole+`[{"range": "C4:Z99", "on": "A5:Z99"}]}`) // ends past the sheet
	if want := []model.Box{{X: 128, Y: 60, W: 128, H: 40}, {X: 0, Y: 80, W: 256, H: 20}}; len(p.Doubts) != 1 || !reflect.DeepEqual(p.Doubts[0].Boxes, want) {
		t.Errorf("doubts %+v, want boxes %v", p.Doubts, want)
	}
}

// A note said that lies in a flow is not drawn as one of its boxes.
func TestANoteSaidIsNoPieceOfAFlow(t *testing.T) {
	box := func(id, text string, x float64) model.Shape {
		return model.Shape{ID: id, Box: model.Box{X: x, Y: 62, W: 40, H: 16}, Kind: model.KindShape, Text: text, Geometry: "rect"}
	}
	flow := func(notes string) *sheetplace.Placement {
		pg := saidSheet(box("1", "申請", 4), box("2", "受付", 84), box("3", "注", 200))
		pg.Lines = []model.Line{{ID: "7", Box: model.Box{X: 44, Y: 70, W: 40}, Ends: [2]model.Point{{X: 44, Y: 70}, {X: 84, Y: 70}},
			Path: []model.Point{{X: 44, Y: 70}, {X: 84, Y: 70}}, Connects: [2]string{"1", "2"}, Arrow: [2]bool{false, true}}}
		return placeSaid(t, pg, `{"areas": [{"range": "A1:D3", "kind": "other"}, {"range": "A4:D5", "kind": "flow"}], "notes": `+notes+`}`)
	}
	has(t, flow(`[]`), `["注"]`)
	p := flow(`[{"range": "D4", "on": "A1"}]`)
	has(t, p, "一[^1-1]", "[^1-1]: 注")
	has(t, p, `["申請"]`)
	hasNot(t, p, `["注"]`)
}
