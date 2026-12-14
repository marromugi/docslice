package flow_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/marromugi/docslice/internal/flow"
	"github.com/marromugi/docslice/internal/kinds"
	"github.com/marromugi/docslice/internal/model"
)

func TestOnlyTheFormsAskedAreWrittenInTheOrderAsked(t *testing.T) {
	for _, c := range load(t) {
		build := func(forms ...string) *flow.Flow {
			return flow.Build(c.Page.model(), bx(c.Box), forms, c.Answers, set(c.Others), set(c.Hidden))
		}
		if build() == nil {
			continue
		}
		alone := map[string]*flow.Flow{kinds.Mermaid: build(kinds.Mermaid), kinds.Steps: build(kinds.Steps)}
		for _, forms := range [][]string{{kinds.Mermaid, kinds.Steps}, {kinds.Steps, kinds.Mermaid}} {
			both, first, second := build(forms...), alone[forms[0]], alone[forms[1]]
			if len(first.Texts) != 1 || len(both.Texts) != 2 || !slices.Equal(both.Texts[0], first.Texts[0]) {
				t.Fatalf("%s, %v: texts %q, alone %q", c.Name, forms, both.Texts, first.Texts)
			}
			if both.Texts[1][0] != second.Texts[0][0] {
				t.Errorf("%s, %v: the second begins %q, alone %q", c.Name, forms, both.Texts[1][0], second.Texts[0][0])
			}
			if both.ByPosition != first.ByPosition || both.Unsettled != first.Unsettled || both.OtherUnsettled != first.OtherUnsettled {
				t.Errorf("%s, %v: the counts are not those of the first form", c.Name, forms)
			}
		}
	}
}

func box(id, text string, x, y float64) model.Shape {
	return model.Shape{ID: id, Box: model.Box{X: x, Y: y, W: 60, H: 30}, Kind: model.KindShape, Text: text}
}

func line(id, from, to string, a, b model.Point, arrow bool) model.Line {
	return model.Line{ID: id, Box: model.Box{X: min(a.X, b.X), Y: min(a.Y, b.Y), W: max(a.X, b.X) - min(a.X, b.X), H: max(a.Y, b.Y) - min(a.Y, b.Y)},
		Ends: [2]model.Point{a, b}, Connects: [2]string{from, to}, Arrow: [2]bool{false, arrow}}
}

// A text in no box is beside the first form, as often as the file has it, and not again beside the second.
func TestATextInNoBoxIsWrittenBesideOneFormOnly(t *testing.T) {
	note := func(id string, x float64) model.Shape {
		return model.Shape{ID: id, Box: model.Box{X: x, Y: 300, W: 60, H: 20}, Kind: model.KindShape, FrameOnly: true, Text: "注意書き"}
	}
	page := &model.Page{Number: 1, Width: 900, Height: 400,
		Shapes: []model.Shape{box("a", "申請", 20, 80), box("b", "承認", 200, 80), note("n", 500), note("m", 700)},
		Lines:  []model.Line{line("l", "a", "b", model.Point{X: 80, Y: 95}, model.Point{X: 200, Y: 95}, true)}}
	for _, forms := range [][]string{{kinds.Mermaid, kinds.Steps}, {kinds.Steps, kinds.Mermaid}} {
		f := flow.Build(page, model.Box{W: 900, H: 400}, forms, nil, nil, nil)
		for i, want := range []int{2, 0} {
			if text := strings.Join(f.Texts[i], "\n"); strings.Count(text, "注意書き") != want {
				t.Errorf("%v: text %d has the note not %d times:\n%s", forms, i+1, want, text)
			}
		}
	}
}

// A line to nowhere is in neither form. Its label is beside the first form, though its place was settled by position.
func TestALabelOfALineNotWrittenIsBesideTheFirstFormOnly(t *testing.T) {
	label := box("n", "差戻し", 150, 105)
	label.Box, label.FrameOnly = model.Box{X: 150, Y: 105, W: 40, H: 20}, true
	page := &model.Page{Number: 1, Width: 900, Height: 400, Shapes: []model.Shape{box("a", "申請", 20, 100), box("b", "承認", 300, 20), label},
		Lines: []model.Line{line("l", "a", "b", model.Point{X: 80, Y: 100}, model.Point{X: 300, Y: 35}, true),
			line("u", "a", "", model.Point{X: 80, Y: 110}, model.Point{X: 270, Y: 101}, true),
			line("w", "a", "", model.Point{X: 80, Y: 120}, model.Point{X: 270, Y: 129}, true)}}
	for _, forms := range [][]string{{kinds.Mermaid}, {kinds.Steps}, {kinds.Mermaid, kinds.Steps}, {kinds.Steps, kinds.Mermaid}} {
		f := flow.Build(page, model.Box{W: 900, H: 400}, forms, nil, nil, nil)
		for i, text := range f.Texts {
			if got := strings.Contains(strings.Join(text, "\n"), "差戻し"); got != (i == 0) {
				t.Errorf("%v: text %d has the label: %v\n%s", forms, i+1, got, strings.Join(text, "\n"))
			}
		}
	}
}

// The steps follow every route through the lines between boxes that are no step, too many to write here.
func TestAChartAloneDoesNotWaitForTheSteps(t *testing.T) {
	page := &model.Page{Number: 1, Width: 900, Height: 900, Shapes: []model.Shape{box("s", "開始", 20, 20), box("g", "終了", 20, 820)},
		Lines: []model.Line{line("arrow", "s", "g", model.Point{X: 50, Y: 50}, model.Point{X: 50, Y: 820}, true)}}
	at := func(r, c int) (string, model.Point) {
		return fmt.Sprintf("%d-%d", r, c), model.Point{X: 150 + 120*float64(c), Y: 50 + 120*float64(r)}
	}
	join := func(a string, p model.Point, b string, q model.Point) {
		page.Lines = append(page.Lines, line(a+"/"+b, a, b, p, q, false))
	}
	for r := range 6 {
		for c := range 6 {
			id, p := at(r, c)
			page.Shapes = append(page.Shapes, box(id, id, p.X-30, p.Y-15))
			if c > 0 {
				left, q := at(r, c-1)
				join(left, q, id, p)
			}
			if r > 0 {
				up, q := at(r-1, c)
				join(up, q, id, p)
			}
		}
	}
	first, p := at(0, 0)
	join("s", model.Point{X: 50, Y: 35}, first, p)
	done := make(chan bool)
	go func() { flow.Build(page, model.Box{W: 900, H: 900}, nil, nil, nil, nil); close(done) }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("the chart was not written in 10 seconds")
	}
}
