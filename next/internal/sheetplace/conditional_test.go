package sheetplace_test

import (
	"reflect"
	"strconv"
	"testing"

	"github.com/marromugi/docslice/internal/doubt"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pyjson"
	"github.com/marromugi/docslice/internal/sheetplace"
)

// conditionalDoubt returns the doubt about a sheet's conditional formats, and whether there is one.
func conditionalDoubt(t *testing.T, formats ...model.Conditional) (doubt.Doubt, bool) {
	t.Helper()
	pg := sheet()
	pg.Cells.Conditional = formats
	for _, d := range sheetplace.Place(pg, hint("A1:B3"), doubt.Answers{}, 0, nil).Doubts {
		if d.ID == "conditional" {
			return d, true
		}
	}
	return doubt.Doubt{}, false
}

func TestConditionalFormatsAreADoubtThatSaysTheirRanges(t *testing.T) {
	if d, ok := conditionalDoubt(t); ok {
		t.Errorf("a sheet without any has %+v", d)
	}
	d, ok := conditionalDoubt(t, model.Conditional{Range: "B1:B2", Rule: "colorScale"}, model.Conditional{Range: "B1:B2", Rule: "top10"},
		model.Conditional{Range: "A3:A1048576", Rule: "newKind"}, model.Conditional{Range: "C1", Rule: "iconSet"}, model.Conditional{Range: "A4", Rule: "dataBar"}, model.Conditional{Range: "B:B", Rule: "expression"})
	if !ok {
		t.Fatal("no doubt")
	}
	// the last three lie outside the picture, or name no cells docslice reads
	if want := []model.Box{{X: 64, Y: 0, W: 64, H: 40}, {X: 0, Y: 40, W: 64, H: 20}}; !reflect.DeepEqual(d.Boxes, want) {
		t.Errorf("boxes %v, want %v", d.Boxes, want)
	}
	rule := func(rng, name string) pyjson.Object {
		return pyjson.Object{{Key: "range", Value: rng}, {Key: "rule", Value: name}}
	}
	if want := (pyjson.Object{{Key: "rules", Value: []any{rule("B1:B2", "カラー スケール"), rule("B1:B2", "上位または下位"), rule("A3:A1048576", "newKind"),
		rule("C1", "アイコン セット"), rule("A4", "データ バー"), rule("B:B", "数式")}}, {Key: "count", Value: 6}}); !reflect.DeepEqual(d.More, want) {
		t.Errorf("more %v, want %v", d.More, want)
	}
	if got := d.Choices(); !reflect.DeepEqual(got, []string{"accept"}) {
		t.Errorf("choices %v", got)
	}
}

func TestManyConditionalFormatsAreListedInPartAndCountedInFull(t *testing.T) {
	var many []model.Conditional
	for i := range 41 {
		many = append(many, model.Conditional{Range: "A" + strconv.Itoa(i+1), Rule: "expression"})
	}
	d, _ := conditionalDoubt(t, many...)
	if len(d.More) != 2 || len(d.More[0].Value.([]any)) != 40 || d.More[1].Value != 41 {
		t.Errorf("more %v", d.More)
	}
}
