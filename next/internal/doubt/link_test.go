package doubt_test

import (
	"reflect"
	"testing"

	"github.com/marromugi/docslice/internal/doubt"
	"github.com/marromugi/docslice/internal/kinds"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pyjson"
)

func box(x, y, w, h float64) model.Box { return model.Box{X: x, Y: y, W: w, H: h} }

func shape(id, text string, b model.Box) model.Shape {
	return model.Shape{ID: id, Box: b, Kind: model.KindShape, Text: text, Geometry: "rect"}
}

func arrow(id string, from, to model.Point, tied [2]string) model.Line {
	return model.Line{ID: id, Box: box(min(from.X, to.X), min(from.Y, to.Y), max(from.X, to.X)-min(from.X, to.X), max(from.Y, to.Y)-min(from.Y, to.Y)),
		Ends: [2]model.Point{from, to}, Connects: tied, Arrow: [2]bool{false, true}}
}

// links returns the link doubts ReadFlow raises for area 3 of a page.
func links(t *testing.T, page *model.Page, others map[string]bool) []doubt.Doubt {
	t.Helper()
	f, doubts := doubt.ReadFlow(page, 3, box(0, 0, page.Width, page.Height), []string{kinds.Mermaid}, doubt.Answers{}, others, map[string]bool{},
		map[string]bool{}, map[string]string{})
	if f == nil {
		t.Fatal("read no flow")
	}
	var out []doubt.Doubt
	for _, d := range doubts {
		if d.Kind() == "link" {
			out = append(out, d)
		}
	}
	return out
}

func TestALinkDoubtMarksTheBoxesNoLineReaches(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{shape("a", "申請", box(20, 20, 100, 40)), shape("b", "受付", box(220, 20, 100, 40)),
			shape("c", "保管", box(420, 200, 100, 40)), shape("n", "", box(220, 200, 100, 10)), shape("x", "凡例", box(20, 200, 100, 40))},
		Lines: []model.Line{arrow("l", model.Point{X: 120, Y: 40}, model.Point{X: 220, Y: 40}, [2]string{"a", "b"})}}
	got := links(t, page, map[string]bool{"x": true})
	if len(got) != 1 {
		t.Fatalf("link doubts %+v, want one", got)
	}
	d := got[0]
	if d.ID != "link-3" || !reflect.DeepEqual(d.Areas, []int{3}) || d.Choices() == nil {
		t.Errorf("doubt %+v", d)
	}
	if want := []model.Box{box(220, 200, 100, 10), box(420, 200, 100, 40)}; !reflect.DeepEqual(d.Boxes, want) {
		t.Errorf("boxes %v, want %v: the named box and the nameless one, not the one another area names", d.Boxes, want)
	}
	if want := (pyjson.Object{{Key: "alone", Value: 2}, {Key: "guessed", Value: 0}}); !reflect.DeepEqual(d.More, want) {
		t.Errorf("more %v, want %v", d.More, want)
	}
}

func TestALinkDoubtMarksATextALinesEndWasPutAt(t *testing.T) {
	label := shape("t", "可", box(400, 30, 30, 20))
	label.FrameOnly = true
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{shape("a", "申請", box(20, 20, 100, 40)), shape("b", "受付", box(220, 20, 100, 40)), label},
		Lines: []model.Line{arrow("l", model.Point{X: 120, Y: 40}, model.Point{X: 220, Y: 40}, [2]string{"a", "b"}),
			arrow("m", model.Point{X: 320, Y: 40}, model.Point{X: 395, Y: 40}, [2]string{"b", ""})}}
	got := links(t, page, nil)
	if len(got) != 1 {
		t.Fatalf("link doubts %+v, want one", got)
	}
	if want := []model.Box{label.Box}; !reflect.DeepEqual(got[0].Boxes, want) {
		t.Errorf("boxes %v, want %v", got[0].Boxes, want)
	}
	if want := (pyjson.Object{{Key: "alone", Value: 0}, {Key: "guessed", Value: 1}}); !reflect.DeepEqual(got[0].More, want) {
		t.Errorf("more %v, want %v", got[0].More, want)
	}
}

func TestNoLinkDoubtWhenALineReachesEveryBox(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{shape("a", "申請", box(20, 20, 100, 40)), shape("b", "受付", box(220, 20, 100, 40))},
		Lines:  []model.Line{arrow("l", model.Point{X: 120, Y: 40}, model.Point{X: 220, Y: 40}, [2]string{"a", "b"})}}
	if got := links(t, page, nil); len(got) != 0 {
		t.Errorf("link doubts %+v, want none", got)
	}
}

func TestALinkDoubtIsAnsweredByAcceptOnly(t *testing.T) {
	if c := (doubt.Doubt{ID: "link-2"}).Choices(); !reflect.DeepEqual(c, []string{kinds.Accept}) {
		t.Errorf("choices %v", c)
	}
}
