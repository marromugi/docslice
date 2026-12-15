package doubt_test

import (
	"testing"

	"github.com/marromugi/docslice/internal/doubt"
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
		q = q || d.Ask != nil
		link = link || d.Kind() == "link"
	}
	if q && link {
		t.Errorf("a question on the line's end and a link doubt on the boxes it may reach, at once")
	}
}

func TestNoLinkDoubtOnceTheFlowIsAnsweredAll(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{shape("a", "申請", box(20, 20, 100, 40)), shape("b", "受付", box(220, 20, 100, 40)),
			shape("c", "保管", box(420, 20, 100, 40)), shape("d", "廃棄", box(420, 64, 100, 40))},
		Lines: []model.Line{arrow("l", model.Point{X: 120, Y: 40}, model.Point{X: 220, Y: 40}, [2]string{"a", "b"}),
			arrow("m", model.Point{X: 320, Y: 40}, model.Point{X: 418, Y: 62}, [2]string{"b", ""})}}
	var answers doubt.Answers
	answers.Add("flow-3", doubt.Answer{Choice: kinds.AcceptAll})
	for _, d := range doubtsOf(t, page, answers, nil, nil) {
		t.Errorf("open after all: %s", d.ID)
	}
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
