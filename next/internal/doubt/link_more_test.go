package doubt_test

import (
	"reflect"
	"testing"

	"github.com/marromugi/docslice/internal/doubt"
	"github.com/marromugi/docslice/internal/flow"
	"github.com/marromugi/docslice/internal/kinds"
	"github.com/marromugi/docslice/internal/model"
)

func doubtsOf(t *testing.T, page *model.Page, answers doubt.Answers, others, hidden map[string]bool) []doubt.Doubt {
	t.Helper()
	f, doubts := doubt.ReadFlow(page, 3, box(0, 0, page.Width, page.Height), []string{kinds.Mermaid}, answers, others, hidden,
		map[string]bool{}, map[string]string{})
	if f == nil {
		t.Fatal("read no flow")
	}
	return doubts
}

func TestNoLinkDoubtForATextAnotherAreaHolds(t *testing.T) {
	label := shape("t", "可", box(400, 30, 30, 20))
	label.FrameOnly = true
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{shape("a", "申請", box(20, 20, 100, 40)), shape("b", "受付", box(220, 20, 100, 40)), label},
		Lines: []model.Line{arrow("l", model.Point{X: 120, Y: 40}, model.Point{X: 220, Y: 40}, [2]string{"a", "b"}),
			arrow("m", model.Point{X: 320, Y: 40}, model.Point{X: 395, Y: 40}, [2]string{"b", ""})}}
	for _, d := range doubtsOf(t, page, doubt.Answers{}, map[string]bool{"t": true}, map[string]bool{}) {
		if d.Kind() == "link" {
			t.Errorf("link doubt for a text another area holds: %v", d.Boxes)
		}
	}
}

func TestNoLinkDoubtForAHiddenText(t *testing.T) {
	label := shape("t", "可", box(400, 30, 30, 20))
	label.FrameOnly = true
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{shape("a", "申請", box(20, 20, 100, 40)), shape("b", "受付", box(220, 20, 100, 40)), label},
		Lines: []model.Line{arrow("l", model.Point{X: 120, Y: 40}, model.Point{X: 220, Y: 40}, [2]string{"a", "b"}),
			arrow("m", model.Point{X: 320, Y: 40}, model.Point{X: 395, Y: 40}, [2]string{"b", ""})}}
	for _, d := range doubtsOf(t, page, doubt.Answers{}, map[string]bool{}, map[string]bool{"t": true}) {
		if d.Kind() == "link" {
			t.Errorf("link doubt for a hidden text: %v", d.Boxes)
		}
	}
}

func TestNoLinkDoubtForTheBoxesAQuestionAsksAbout(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{shape("a", "申請", box(20, 20, 100, 40)), shape("b", "受付", box(220, 20, 100, 40)),
			shape("c", "保管", box(420, 20, 100, 40)), shape("d", "廃棄", box(420, 64, 100, 40))},
		Lines: []model.Line{arrow("l", model.Point{X: 120, Y: 40}, model.Point{X: 220, Y: 40}, [2]string{"a", "b"}),
			arrow("m", model.Point{X: 320, Y: 40}, model.Point{X: 418, Y: 62}, [2]string{"b", ""})}}
	var q, link bool
	for _, d := range doubtsOf(t, page, doubt.Answers{}, nil, nil) {
		q = q || d.Ask != nil && d.Ask.Key != flow.LinesKey
		link = link || d.Kind() == "link"
	}
	if q && link {
		t.Errorf("a question on the line's end and a link doubt on the boxes it may reach, at once")
	}
}

func TestAllOnTheFlowLeavesTheLinkDoubt(t *testing.T) {
	page := &model.Page{Number: 1, Width: 800, Height: 300,
		Shapes: []model.Shape{shape("a", "申請", box(20, 20, 100, 40)), shape("b", "受付", box(220, 20, 100, 40)),
			shape("c", "保管", box(420, 20, 100, 40)), shape("d", "廃棄", box(420, 64, 100, 40)), shape("e", "確認", box(420, 110, 100, 40)),
			shape("x", "差戻し", box(650, 240, 100, 40))},
		Lines: []model.Line{arrow("l", model.Point{X: 120, Y: 40}, model.Point{X: 220, Y: 40}, [2]string{"a", "b"}),
			arrow("m", model.Point{X: 320, Y: 40}, model.Point{X: 418, Y: 62}, [2]string{"b", ""})}}
	var answers doubt.Answers
	answers.Add("flow-3", doubt.Answer{Choice: kinds.AcceptAll})
	for _, d := range doubtsOf(t, page, answers, nil, nil) {
		if d.Kind() == "link" {
			for _, b := range d.Boxes {
				if b == box(650, 240, 100, 40) {
					return
				}
			}
		}
	}
	t.Errorf("差戻し, which no line reaches and no question asks about, is said nowhere after all")
}

func TestALinkDoubtMarksAFreeformRunningOverABox(t *testing.T) {
	ff := model.Shape{ID: "f", Box: box(70, 60, 400, 120), Kind: model.KindShape, Geometry: "custom"}
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{shape("a", "申請", box(20, 20, 100, 40)), shape("b", "受付", box(220, 20, 100, 40)),
			shape("m", "審査", box(220, 130, 100, 40)), shape("c", "保管", box(420, 240, 100, 40)), ff},
		Lines: []model.Line{arrow("l", model.Point{X: 120, Y: 40}, model.Point{X: 220, Y: 40}, [2]string{"a", "b"})}}
	if !marked(doubtsOf(t, page, doubt.Answers{}, nil, nil), ff.Box) {
		t.Errorf("the freeform line is in no link doubt")
	}
}

func TestALinkDoubtMarksAPictureOverTheWholeFlow(t *testing.T) {
	pic := model.Shape{ID: "p", Box: box(10, 10, 580, 280), Kind: model.KindPicture}
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{pic, shape("a", "申請", box(20, 20, 100, 40)), shape("b", "受付", box(220, 20, 100, 40)),
			shape("c", "保管", box(420, 200, 100, 40))},
		Lines: []model.Line{arrow("l", model.Point{X: 120, Y: 40}, model.Point{X: 220, Y: 40}, [2]string{"a", "b"})}}
	if !marked(doubtsOf(t, page, doubt.Answers{}, nil, nil), pic.Box) {
		t.Errorf("the picture over the flow is in no link doubt")
	}
}

// marked reports whether a link doubt marks the box.
func marked(doubts []doubt.Doubt, b model.Box) bool {
	for _, d := range doubts {
		if d.Kind() == "link" {
			for _, m := range d.Boxes {
				if m == b {
					return true
				}
			}
		}
	}
	return false
}

func TestNoLinkDoubtForANamelessPanelBehindTheFlow(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{shape("p", "", box(5, 5, 590, 290)), shape("a", "申請", box(20, 20, 100, 40)), shape("b", "受付", box(220, 20, 100, 40))},
		Lines:  []model.Line{arrow("l", model.Point{X: 120, Y: 40}, model.Point{X: 220, Y: 40}, [2]string{"a", "b"})}}
	for _, d := range doubtsOf(t, page, doubt.Answers{}, nil, nil) {
		if d.Kind() == "link" {
			t.Errorf("link doubt for a flow whose every box a line reaches, over a panel: %v", d.Boxes)
		}
	}
}

func TestNoLinkDoubtForAShapeAnotherAreaHoldsOrHidden(t *testing.T) {
	for _, c := range []struct {
		name           string
		others, hidden map[string]bool
	}{{"another area's nameless shape", map[string]bool{"n": true}, nil}, {"a hidden named box", nil, map[string]bool{"n": true}}} {
		page := &model.Page{Number: 1, Width: 600, Height: 300,
			Shapes: []model.Shape{shape("a", "申請", box(20, 20, 100, 40)), shape("b", "受付", box(220, 20, 100, 40)), shape("n", "", box(420, 200, 100, 40))},
			Lines:  []model.Line{arrow("l", model.Point{X: 120, Y: 40}, model.Point{X: 220, Y: 40}, [2]string{"a", "b"})}}
		if c.hidden != nil {
			page.Shapes[2].Text = "保管"
		}
		if marked(doubtsOf(t, page, doubt.Answers{}, c.others, c.hidden), box(420, 200, 100, 40)) {
			t.Errorf("%s: marked", c.name)
		}
	}
}

func TestNoLinkDoubtForABoxNamedByAnotherArea(t *testing.T) {
	text := shape("t", "保管", box(420, 200, 100, 40))
	text.Geometry = "" // a text laid exactly over the box "r", named from another area
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{shape("a", "申請", box(20, 20, 100, 40)), shape("b", "受付", box(220, 20, 100, 40)), shape("r", "", box(420, 200, 100, 40)), text},
		Lines:  []model.Line{arrow("l", model.Point{X: 120, Y: 40}, model.Point{X: 220, Y: 40}, [2]string{"a", "b"})}}
	if marked(doubtsOf(t, page, doubt.Answers{}, map[string]bool{"t": true}, nil), box(420, 200, 100, 40)) {
		t.Errorf("a box whose name another area holds is marked")
	}
}

func TestALinkDoubtListsTheShapesNoLineReachesThenTheTexts(t *testing.T) {
	label := func(id, text string, b model.Box) model.Shape {
		s := shape(id, text, b)
		s.FrameOnly = true
		return s
	}
	page := &model.Page{Number: 1, Width: 800, Height: 300,
		Shapes: []model.Shape{shape("a", "申請", box(20, 20, 100, 40)), shape("b", "受付", box(220, 20, 100, 40)), shape("c", "保管", box(20, 240, 100, 40)),
			label("t", "可", box(400, 30, 30, 20)), label("u", "否", box(250, 180, 30, 20))},
		Lines: []model.Line{arrow("l", model.Point{X: 120, Y: 40}, model.Point{X: 220, Y: 40}, [2]string{"a", "b"}),
			arrow("k", model.Point{X: 265, Y: 60}, model.Point{X: 265, Y: 176}, [2]string{"b", ""}),
			arrow("m", model.Point{X: 320, Y: 40}, model.Point{X: 395, Y: 40}, [2]string{"b", ""})}}
	for _, d := range doubtsOf(t, page, doubt.Answers{}, nil, nil) {
		if d.Kind() == "link" {
			if want := []model.Box{box(20, 240, 100, 40), box(400, 30, 30, 20), box(250, 180, 30, 20)}; !reflect.DeepEqual(d.Boxes, want) {
				t.Errorf("boxes %v, want %v", d.Boxes, want)
			}
			return
		}
	}
	t.Errorf("no link doubt")
}

func TestALinkDoubtMarksANamelessArrowShapeBehindEveryBox(t *testing.T) {
	arrowShape := shape("c", "", box(10, 10, 580, 280))
	arrowShape.Geometry = "circularArrow"
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{arrowShape, shape("a", "計画", box(20, 20, 100, 40)), shape("b", "実行", box(220, 20, 100, 40)), shape("e", "評価", box(420, 200, 100, 40))},
		Lines:  []model.Line{arrow("l", model.Point{X: 120, Y: 40}, model.Point{X: 220, Y: 40}, [2]string{"a", "b"})}}
	if !marked(doubtsOf(t, page, doubt.Answers{}, nil, nil), arrowShape.Box) {
		t.Errorf("the circular arrow behind the boxes is in no link doubt")
	}
}

// panelPage is a linked flow of two boxes over a shape p round both of them.
func panelPage(p model.Shape, more ...model.Shape) *model.Page {
	return &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: append([]model.Shape{p, shape("a", "申請", box(20, 20, 100, 40)), shape("b", "受付", box(220, 20, 100, 40))}, more...),
		Lines:  []model.Line{arrow("l", model.Point{X: 120, Y: 40}, model.Point{X: 220, Y: 40}, [2]string{"a", "b"})}}
}

func TestWhatIsAPanelBehindTheFlow(t *testing.T) {
	round := shape("p", "", box(5, 5, 590, 290))
	round.Geometry = "roundRect"
	picture := model.Shape{ID: "x", Box: box(400, 200, 60, 40), Kind: model.KindPicture}
	star := shape("y", "", box(480, 200, 30, 30))
	star.Geometry = "star5"
	named := shape("p", "全体", box(5, 5, 590, 290))
	for _, c := range []struct {
		name  string
		page  *model.Page
		panel bool
	}{
		{"a nameless rounded rectangle", panelPage(round), true},
		{"a nameless rectangle, with a picture and a star elsewhere on the page", panelPage(shape("p", "", box(5, 5, 590, 290)), picture, star), true},
		{"a named rectangle", panelPage(named), false},
	} {
		if marked(doubtsOf(t, c.page, doubt.Answers{}, nil, nil), box(5, 5, 590, 290)) == c.panel {
			t.Errorf("%s: taken as a panel %v, want %v", c.name, !c.panel, c.panel)
		}
	}
}

func TestANamelessRectangleBehindTheOnlyOtherBoxIsAPanel(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{shape("p", "", box(5, 5, 590, 290)), shape("a", "申請", box(20, 20, 100, 40))},
		Lines:  []model.Line{arrow("l", model.Point{X: 120, Y: 30}, model.Point{X: 120, Y: 50}, [2]string{"a", "a"})}}
	f, doubts := doubt.ReadFlow(page, 3, box(0, 0, 600, 300), []string{kinds.Mermaid}, doubt.Answers{}, nil, nil, map[string]bool{}, map[string]string{})
	if f != nil && marked(doubts, box(5, 5, 590, 290)) {
		t.Error("the panel behind a flow of one box is marked")
	}
}
