package sheetplace_test

import (
	"reflect"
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
		model.Conditional{Range: "A3:A1048576", Rule: "newKind"}, model.Conditional{Range: "C1", Rule: "iconSet"}, model.Conditional{Range: "B4", Rule: "dataBar"}, model.Conditional{Range: "B:B", Rule: "expression"},
		model.Conditional{Range: "ZZZZZZZZZZZZZZZZZZZZ1", Rule: "expression"})
	if !ok {
		t.Fatal("no doubt")
	}
	// the last four lie outside the picture, or name no cells docslice reads
	if want := []model.Box{{X: 64, Y: 0, W: 64, H: 40}, {X: 0, Y: 40, W: 64, H: 20}}; !reflect.DeepEqual(d.Boxes, want) {
		t.Errorf("boxes %v, want %v", d.Boxes, want)
	}
	rule := func(rng, name string) pyjson.Object {
		return pyjson.Object{{Key: "range", Value: rng}, {Key: "rule", Value: name}}
	}
	if want := (pyjson.Object{{Key: "rules", Value: []any{rule("B1:B2", "カラー スケール"), rule("B1:B2", "上位または下位"), rule("A3:A1048576", "newKind"),
		rule("C1", "アイコン セット"), rule("B4", "データ バー"), rule("B:B", "数式"), rule("ZZZZZZZZZZZZZZZZZZZZ1", "数式")}}, {Key: "count", Value: 7}}); !reflect.DeepEqual(d.More, want) {
		t.Errorf("more %v, want %v", d.More, want)
	}
	if want := "描いていない条件付き書式がある（色やアイコンなどが、絵にも文書にも出ていない）"; d.What != want {
		t.Errorf("what %q, want %q", d.What, want)
	}
	if got := d.Choices(); !reflect.DeepEqual(got, []string{"accept"}) {
		t.Errorf("choices %v", got)
	}
}

func TestManyConditionalFormatsAreListedInPartAndCountedInFull(t *testing.T) {
	var many []model.Conditional
	many = append(many, model.Conditional{Range: "A1", Rule: "expression"})
	for range 39 {
		many = append(many, model.Conditional{Range: "A1", Rule: "expression"})
	}
	many = append(many, model.Conditional{Range: "B3", Rule: "expression"})
	d, _ := conditionalDoubt(t, many...)
	if len(d.More) != 2 || len(d.More[0].Value.([]any)) != 40 || d.More[1].Value != 41 {
		t.Errorf("more %v", d.More)
	}
	if want := []model.Box{{X: 0, Y: 0, W: 64, H: 20}, {X: 64, Y: 40, W: 64, H: 20}}; !reflect.DeepEqual(d.Boxes, want) {
		t.Errorf("boxes %v, want %v: one not listed is framed too", d.Boxes, want)
	}
}

func TestConditionalFormatsOutsideThePictureAreStillADoubt(t *testing.T) {
	if d, ok := conditionalDoubt(t, model.Conditional{Range: "A900:A1048576", Rule: "dataBar"}); !ok || len(d.Boxes) != 0 {
		t.Errorf("doubt %v, boxes %v", ok, d.Boxes)
	}
}

func TestConditionalFormatsLeaveTheOtherDoubts(t *testing.T) {
	pg := sheet()
	pg.Shapes = []model.Shape{{ID: "4", Geometry: "chart", Box: model.Box{W: 10, H: 10}}}
	pg.Cells.Conditional = []model.Conditional{{Range: "A1", Rule: "dataBar"}}
	ids := map[string]bool{}
	for _, d := range sheetplace.Place(pg, hint("A1:B3"), doubt.Answers{}, 1, nil).Doubts {
		ids[d.ID] = true
	}
	if !ids["charts"] || !ids["conditional"] {
		t.Errorf("doubts %v", ids)
	}
}

func TestEachKindOfConditionalFormatIsNamed(t *testing.T) {
	for rule, want := range map[string]string{"aboveAverage": "平均より上または下", "duplicateValues": "重複する値", "uniqueValues": "一意の値", "cellIs": "セルの値",
		"containsText": "特定の文字を含む", "notContainsText": "特定の文字を含まない", "beginsWith": "特定の文字で始まる", "endsWith": "特定の文字で終わる",
		"timePeriod": "日付", "containsBlanks": "空白", "notContainsBlanks": "空白以外", "containsErrors": "エラー", "notContainsErrors": "エラー以外"} {
		d, _ := conditionalDoubt(t, model.Conditional{Range: "A1", Rule: rule})
		if got := (pyjson.Object{{Key: "range", Value: "A1"}, {Key: "rule", Value: want}}); !reflect.DeepEqual(d.More[0].Value, []any{got}) {
			t.Errorf("%s: %v, want %v", rule, d.More[0].Value, got)
		}
	}
}
