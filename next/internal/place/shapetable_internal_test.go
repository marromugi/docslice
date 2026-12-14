package place

import (
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

func gridOfFour() (*model.Page, []*Item) {
	boxes := map[string]model.Box{"x": {X: 100, Y: 100, W: 100, H: 50}, "y": {X: 300, Y: 100, W: 100, H: 50},
		"z": {X: 100, Y: 300, W: 100, H: 50}, "w": {X: 300, Y: 300, W: 100, H: 50}}
	pg := &model.Page{Width: 960, Height: 540}
	var its []*Item
	for k, id := range []string{"x", "y", "z", "w"} {
		pg.Shapes = append(pg.Shapes, model.Shape{ID: id, Box: boxes[id], Kind: model.KindShape, Text: id})
		its = append(its, &Item{Kind: Paragraph, Box: boxes[id], Text: id, Drawn: true, Source: &Source{id, k}})
	}
	return pg, its
}

func shaped(pg *model.Page, its []*Item) *Area {
	a := &Area{N: 1, Kind: "table", Items: its}
	p := &placing{page: pg, areas: []*Area{a}}
	p.tableOfShapes()
	return a
}

func TestATableOfTheFileAnywhereInTheAreaKeepsItsShapesAsTheyAre(t *testing.T) {
	pg, its := gridOfFour()
	file := &Item{Kind: Table, Rows: [][]string{{"表"}}}
	a := shaped(pg, append([]*Item{file}, its...))
	if len(a.Items) != 5 {
		t.Errorf("%d items, not the 5 as they were", len(a.Items))
	}
}

func TestTheTableStandsWhereItsFirstNamedPartDoes(t *testing.T) {
	pg, its := gridOfFour()
	its[0].Seq, its[1].Seq, its[2].Seq, its[3].Seq = &[2]int{3, 0}, &[2]int{1, 2}, &[2]int{1, 1}, &[2]int{2, 0}
	a := shaped(pg, its)
	tb := a.Items[0]
	if tb.Kind != Table || tb.Seq == nil || *tb.Seq != [2]int{1, 1} {
		t.Errorf("first item %s, seq %v", tb.Kind, tb.Seq)
	}
	if want := (model.Box{X: 100, Y: 100, W: 300, H: 250}); tb.Box != want {
		t.Errorf("box = %v, not %v", tb.Box, want)
	}
}

// A paragraph of no shape on the page, and drawn text of no paragraph, stay beside the table.
func TestWhatNoShapeOfTheGridHoldsStaysBesideTheTable(t *testing.T) {
	pg, its := gridOfFour()
	ghost := &Item{Kind: Paragraph, Text: "枠なし", Source: &Source{"ghost", 9}}
	row := &Item{Kind: Row, Text: "絵だけ"}
	a := shaped(pg, append(its, ghost, row))
	if len(a.Items) != 3 || a.Items[0].Kind != Table || a.Items[1] != ghost || a.Items[2] != row {
		t.Errorf("items = %v", a.Items)
	}
	if len(a.Items[0].From) != 4 {
		t.Errorf("the table is written from %d paragraphs, not 4", len(a.Items[0].From))
	}
}

func TestNamedItemsComeFirstInTheOrderTheyAreNamed(t *testing.T) {
	late := &Item{Kind: Paragraph, Box: model.Box{Y: 10}, Seq: &[2]int{2, 0}}
	early := &Item{Kind: Paragraph, Box: model.Box{Y: 300}, Seq: &[2]int{1, 0}}
	free := &Item{Kind: Paragraph, Box: model.Box{Y: 0}}
	if got := inOrder([]*Item{free, late, early}); got[0] != early || got[1] != late || got[2] != free {
		t.Errorf("order = %v", got)
	}
}
