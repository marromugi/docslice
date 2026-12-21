package main

import (
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

// Two headed boxes of cells with a line between them that the file ties to nothing.
func boxesOfCells() *view {
	c := &model.Cells{Name: "連絡", Used: model.Cell{Row: 3, Col: 4}, Xs: []float64{0, 100, 200, 300, 400}, Ys: []float64{0, 20, 40, 60}}
	c.Text.Set(model.Cell{Row: 0, Col: 0}, "発見者")
	c.Text.Set(model.Cell{Row: 0, Col: 3}, "消防署")
	c.Text.Set(model.Cell{Row: 1, Col: 3}, "電話")
	return newView(&model.Page{Number: 1, Width: 400, Height: 60, Cells: c, Lines: []model.Line{
		{Arrow: [2]bool{false, true}, Ends: [2]model.Point{{X: 100, Y: 10}, {X: 300, Y: 10}}}}})
}

func TestACellCanEndALine(t *testing.T) {
	v := boxesOfCells()
	if sheet := v.sheetToAsk(); !strings.Contains(sheet, "p1D1「消防署」") {
		t.Errorf("the cells by an open end are not told:\n%s", sheet)
	}
	if _, _, _, wrong := v.answers("L1 p1A1 -> p1B1"); len(wrong) == 0 {
		t.Error("an empty cell is taken as an end")
	}
	ties, texts, unsure, wrong := v.answers("L1 p1A1 -> p1D1")
	if len(wrong) > 0 {
		t.Fatal(wrong)
	}
	if got := v.extract(ties, texts, unsure); !strings.Contains(got, "L1: p1A1「発見者」 -> p1D1「消防署」") {
		t.Errorf("the extraction:\n%s", got)
	}
	for chart, want := range map[string]string{
		`p1A1["発見者"] --> p1D1["消防署"]`: "",
		`p1D1["消防署"] --> p1A1["発見者"]`: "逆向き",
	} {
		off, undrawn := v.against("```mermaid\nflowchart TD\n"+chart+"\n```\n", ties, texts)
		if got := strings.Join(append(off, undrawn...), "|"); (want == "") != (got == "") || !strings.Contains(got, want) {
			t.Errorf("%s: got %q, want %q", chart, got, want)
		}
	}
}

func TestACellOfAChartKeepsItsText(t *testing.T) {
	b := book{1, func(int) *model.Page { return boxesOfCells().page }}
	for says, wrong := range map[string]int{"消防署": 0, "消防署 / 電話": 0, "電話": 1} {
		doc := "```mermaid\nflowchart TD\np1A1[\"発見者\"] --> p1D1[\"" + says + "\"]\n```\n"
		if r := judge(doc, doc, b, []int{1}, []int{1}, nil); len(r.copied) != wrong || len(r.places) > 0 {
			t.Errorf("%s: %q %q", says, r.copied, r.places)
		}
	}
}

// What the sheet says is what the file records: each cell apart, its lines by side, its look and link, and no name for what it may be for.
func TestASheetIsToldAsRecorded(t *testing.T) {
	c := &model.Cells{Name: "表", Used: model.Cell{Row: 6, Col: 4}, Xs: []float64{0, 20, 40, 60, 80}, Ys: []float64{0, 20, 40, 60, 80, 100, 120}}
	all := model.Sides{Left: "thin", Right: "thin", Top: "thin", Bottom: "thin"}
	for i, s := range []string{"男", "女"} {
		c.Text.Set(model.Cell{Row: 0, Col: i}, s)
		c.Border.Set(model.Cell{Row: 0, Col: i}, all)
	}
	for k := 0; k < 4; k++ {
		c.Border.Set(model.Cell{Row: 1, Col: k}, model.Sides{Bottom: "medium"})
		for r := 3; r < 6; r++ {
			c.Border.Set(model.Cell{Row: r, Col: k}, all)
		}
	}
	c.Text.Set(model.Cell{Row: 2, Col: 0}, "様式")
	c.Merged.Set(model.Cell{Row: 2, Col: 0}, model.Cell{Row: 2, Col: 1})
	c.Looks.Set(model.Cell{Row: 2, Col: 0}, model.Look{Fill: "#FFFF00", Color: "#FF0000", Bold: true, Links: []model.Piece{{Says: "https://example.com/"}}})
	v := newView(&model.Page{Number: 1, Width: 80, Height: 120, Cells: c})
	got := strings.Join(v.cellFacts(false), "\n")
	want := `行1 | A1〔□〕 男 | B1〔□〕 女
行2 | A2…B2〔上 下太〕
行3 | A3:B3〔下 上太 塗#FFFF00 字#FF0000 太字 リンクhttps://example.com/〕 様式 | C3…D3〔下 上太〕
行4 | A4…D4〔□〕
行5…6 は、どの行も行4 と同じ形（文字は無い）`

	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// Each shape is told alone, with what its box lies in; that a group or a frame is one thing is for the reader to see.
func TestShapesAreToldAsRecorded(t *testing.T) {
	v := newView(&model.Page{Number: 1, Width: 1200, Height: 800, Shapes: []model.Shape{
		{ID: "a", Box: model.Box{X: 100, Y: 100, W: 400, H: 300}, Geometry: "rect", Group: "g"},
		{ID: "b", Box: model.Box{X: 110, Y: 110, W: 100, H: 20}, FrameOnly: true, Text: "受付", Group: "g", Look: &model.Look{Color: "#FF0000"}},
		{ID: "c", Box: model.Box{X: 110, Y: 110, W: 100, H: 20}, FrameOnly: true, Text: "受付"},
	}})
	got := v.markup()
	for _, want := range []string{
		`<shape id="1" at="B2:E4" x="100" y="100" w="400" h="300" type="rect" group="g"/>`,
		`<text id="2" at="B2:C2" x="110" y="110" w="100" h="20" group="g" in="1" color="#FF0000">受付</text>`,
		`<text id="3" at="B2:C2" x="110" y="110" w="100" h="20" in="1">受付</text>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in\n%s", want, got)
		}
	}
}

func TestALinesCircleIsToldApartFromItsArrowhead(t *testing.T) {
	v := newView(&model.Page{Number: 1, Width: 400, Height: 60, Lines: []model.Line{{Box: model.Box{X: 100, Y: 10, W: 200},
		Arrow: [2]bool{false, true}, Marks: [2]string{"oval", ""}, Ends: [2]model.Point{{X: 100, Y: 10}, {X: 300, Y: 10}}}}})
	if said := v.markup(); !strings.Contains(said, `arrow="to" from-mark="oval"`) {
		t.Errorf("the circle is not told:\n%s", said)
	}
}
