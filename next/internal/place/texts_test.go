package place

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/marromugi/docslice/internal/doubt"
	"github.com/marromugi/docslice/internal/model"
)

// Texts gives every text of an area whatever the area is written as: paragraphs and drawn rows with where they
// start, a table's cells with where they stand, and for a table of shapes the paragraphs it is written from.
func TestTextsAreEveryTextOfTheArea(t *testing.T) {
	at := model.Box{X: 1, Y: 2, W: 3, H: 4}
	a := &Area{Items: []*Item{
		{Kind: Paragraph, Text: "段落　一", Box: at},
		{Kind: Table, Rows: [][]string{{"A", ""}, {"C", "D"}}},
		{Kind: Table, Rows: [][]string{{"甲乙"}}, From: []*Item{{Kind: Paragraph, Text: "甲", Box: at}, {Kind: Paragraph, Text: "乙"}}},
		{Kind: Row, Text: "描かれた行"},
	}}
	want := []Text{{Text: "段落　一", Box: at}, {Text: "A", Row: 1, Col: 1}, {Text: "", Row: 1, Col: 2}, {Text: "C", Row: 2, Col: 1}, {Text: "D", Row: 2, Col: 2},
		{Text: "甲", Box: at}, {Text: "乙"}, {Text: "描かれた行"}}
	if got := a.Texts(); !reflect.DeepEqual(got, want) {
		t.Errorf("%+v\nwant\n%+v", got, want)
	}
}

// The comment of areas.json is kept on the area and changes nothing of where things are placed or what kind it is.
func TestTheCommentIsKeptAndPlacesNothing(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 800, Paragraphs: []model.Paragraph{{Frame: model.Box{X: 10, Y: 10, W: 200, H: 16}, Text: "総則"}}}
	put := func(areas string) *Placement {
		var h Hint
		if err := json.Unmarshal([]byte(areas), &h); err != nil {
			t.Fatal(err)
		}
		return Put(page, nil, h, doubt.Answers{}, nil)
	}
	with := put(`{"areas":[{"from":"A1","to":"L16","kind":"figure","label":"図","reshape":"左から順に"}]}`)
	without := put(`{"areas":[{"from":"A1","to":"L16","kind":"figure","label":"図"}]}`)
	if with.Areas[0].Reshape != "左から順に" || without.Areas[0].Reshape != "" {
		t.Errorf("comments %q and %q", with.Areas[0].Reshape, without.Areas[0].Reshape)
	}
	with.Areas[0].Reshape = ""
	if !reflect.DeepEqual(with.Areas, without.Areas) || !reflect.DeepEqual(with.Doubts, without.Doubts) || with.Text != without.Text {
		t.Errorf("the comment changed the placement:\n%+v\n%+v", with.Areas[0], without.Areas[0])
	}
	var h Hint
	if err := json.Unmarshal([]byte(`{"areas":[{"kind":"figure","reshape":3}]}`), &h); err == nil {
		t.Error("a comment that is no words was read")
	}
}
