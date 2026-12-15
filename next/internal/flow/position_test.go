package flow_test

import (
	"encoding/json"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/flow"
	"github.com/marromugi/docslice/internal/kinds"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pyjson"
)

func rect(id, text string, x, y, w, h float64) model.Shape {
	return model.Shape{ID: id, Box: model.Box{X: x, Y: y, W: w, H: h}, Kind: model.KindShape, Text: text, Geometry: "rect"}
}

// stroke is a line through points, tied to nothing, with an arrow at its end when head is true.
func stroke(id string, head bool, pts ...model.Point) model.Line {
	var boxes []model.Box
	for _, p := range pts {
		boxes = append(boxes, model.Box{X: p.X, Y: p.Y})
	}
	return model.Line{ID: id, Box: model.Union(boxes), Ends: [2]model.Point{pts[0], pts[len(pts)-1]}, Path: pts, Arrow: [2]bool{false, head}}
}

func pt(x, y float64) model.Point { return model.Point{X: x, Y: y} }

// edges reads a page as one flow and returns its lines as "from>to", "from-to" for one with no arrow, with ":label"
// when it has one, sorted.
func edges(t *testing.T, page *model.Page) []string {
	t.Helper()
	f := flow.Build(page, model.Box{W: page.Width, H: page.Height}, []string{kinds.Mermaid}, nil, nil, nil)
	if f == nil {
		t.Fatal("read no flow")
	}
	var s struct {
		Nodes []struct{ ID, Name string } `json:"nodes"`
		Lines []struct {
			From, To, Label string
			Arrow           bool
		} `json:"lines"`
	}
	if err := json.Unmarshal([]byte(pyjson.Dump(f.Structure)), &s); err != nil {
		t.Fatal(err)
	}
	name := map[string]string{}
	for _, n := range s.Nodes {
		name[n.ID] = n.Name
	}
	var out []string
	for _, l := range s.Lines {
		e := name[l.From] + "-" + name[l.To]
		if l.Arrow {
			e = name[l.From] + ">" + name[l.To]
		}
		if l.Label != "" {
			e += ":" + l.Label
		}
		out = append(out, e)
	}
	sort.Strings(out)
	return out
}

func want(t *testing.T, got []string, want ...string) {
	t.Helper()
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("edges %q, want %q", got, want)
	}
}

func TestAFlowWithNoLineTiedIsReadByPosition(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 200,
		Shapes: []model.Shape{rect("a", "申請", 20, 20, 100, 40), rect("b", "受付", 220, 20, 100, 40)},
		Lines:  []model.Line{stroke("l", true, pt(120, 40), pt(220, 40))}}
	want(t, edges(t, page), "申請>受付")
}

func TestALooseEndGoesToTheBoxItsLineAimsAt(t *testing.T) {
	// the line stops 12 px above 受付, 6 px from the edge of 在庫 beside it
	page := &model.Page{Number: 1, Width: 600, Height: 400,
		Shapes: []model.Shape{rect("a", "依頼", 60, 20, 140, 50), rect("b", "受付", 60, 230, 140, 50), rect("n", "在庫", 196, 150, 140, 65)},
		Lines:  []model.Line{stroke("l", true, pt(190, 70), pt(190, 218))}}
	want(t, edges(t, page), "依頼>受付")
}

func TestALooseEndAimsAtABoxBeforeATextBesideIt(t *testing.T) {
	label := rect("t", "可", 230, 22, 40, 16)
	label.FrameOnly = true
	page := &model.Page{Number: 1, Width: 600, Height: 200,
		Shapes: []model.Shape{rect("a", "申請", 20, 20, 100, 40), rect("b", "受付", 300, 20, 100, 40), label},
		Lines:  []model.Line{stroke("l", true, pt(130, 40), pt(288, 40))}}
	want(t, edges(t, page), "申請>受付:可")
}

func TestAnElbowDrawnInPiecesIsOneLine(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 400,
		Shapes: []model.Shape{rect("a", "差戻し", 300, 300, 100, 40), rect("b", "受付", 20, 20, 100, 40)},
		Lines:  []model.Line{stroke("p", false, pt(300, 320), pt(70, 320)), stroke("q", true, pt(70, 320), pt(70, 60))}}
	want(t, edges(t, page), "差戻し>受付")
}

func TestAForkAndAMergeDrawnThroughOneBarAreALineEach(t *testing.T) {
	page := &model.Page{Number: 1, Width: 800, Height: 400,
		Shapes: []model.Shape{rect("k", "区分", 20, 160, 100, 40), rect("x", "個人", 300, 60, 100, 40), rect("y", "法人", 300, 260, 100, 40),
			rect("q", "確認", 600, 160, 100, 40)},
		Lines: []model.Line{stroke("s", false, pt(120, 180), pt(200, 180)), stroke("bar", false, pt(200, 80), pt(200, 280)),
			stroke("sx", true, pt(200, 80), pt(300, 80)), stroke("sy", true, pt(200, 280), pt(300, 280)),
			stroke("tx", false, pt(400, 80), pt(500, 80)), stroke("ty", false, pt(400, 280), pt(500, 280)), stroke("bar2", false, pt(500, 80), pt(500, 280)),
			stroke("to", true, pt(500, 180), pt(600, 180))}}
	want(t, edges(t, page), "区分>個人", "区分>法人", "個人>確認", "法人>確認")
}

func TestAnArrowheadDrawnAsATriangleHeadsTheLine(t *testing.T) {
	head := model.Shape{ID: "h", Box: model.Box{X: 208, Y: 34, W: 12, H: 12}, Kind: model.KindShape, Geometry: "triangle"}
	page := &model.Page{Number: 1, Width: 600, Height: 200,
		Shapes: []model.Shape{rect("a", "申請", 20, 20, 100, 40), rect("b", "受付", 220, 20, 100, 40), head},
		Lines:  []model.Line{stroke("l", false, pt(120, 40), pt(220, 40))}}
	want(t, edges(t, page), "申請>受付")
}

func TestAShapeThatDrawsAStrokeIsALine(t *testing.T) {
	stroke := stroke("r", true, pt(215, 40), pt(125, 40))
	block := model.Shape{ID: "r", Box: model.Box{X: 125, Y: 32, W: 90, H: 16}, Kind: model.KindShape, Geometry: "leftArrow", Stroke: &stroke}
	page := &model.Page{Number: 1, Width: 600, Height: 200,
		Shapes: []model.Shape{rect("a", "申請", 20, 20, 100, 40), rect("b", "受付", 220, 20, 100, 40), block}}
	want(t, edges(t, page), "受付>申請")
}

func TestLinesDrawnInPiecesAcrossEachOtherAreNotJoinedAtTheCrossing(t *testing.T) {
	boxes := []model.Shape{rect("a", "A", 20, 120, 60, 40), rect("b", "B", 320, 120, 60, 40), rect("c", "C", 170, 0, 60, 40), rect("d", "D", 170, 240, 60, 40)}
	v, h1, h2 := stroke("v", true, pt(200, 40), pt(200, 240)), stroke("h1", false, pt(80, 140), pt(200, 140)), stroke("h2", true, pt(200, 140), pt(320, 140))
	for _, lines := range [][]model.Line{{v, h1, h2}, {h1, h2, v}} {
		page := &model.Page{Number: 1, Width: 400, Height: 300, Shapes: boxes, Lines: lines}
		want(t, edges(t, page), "A>B", "C>D")
	}
}

func TestALineJoinedFromPiecesKeepsTheBendsOfEach(t *testing.T) {
	page := &model.Page{Number: 1, Width: 700, Height: 300,
		Shapes: []model.Shape{rect("s", "差戻し", 520, 20, 100, 40), rect("r", "受付", 340, 200, 20, 40)},
		Lines:  []model.Line{stroke("p", false, pt(520, 40), pt(500, 40)), stroke("q", true, pt(500, 40), pt(500, 100), pt(350, 100), pt(350, 188))}}
	want(t, edges(t, page), "差戻し>受付")
}

func TestATriangleWhereTwoLinesMeetHeadsTheLineItLiesAlong(t *testing.T) {
	head := model.Shape{ID: "h", Box: model.Box{X: 208, Y: 34, W: 12, H: 12}, Kind: model.KindShape, Geometry: "triangle"}
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{rect("a", "申請", 20, 20, 100, 40), rect("b", "受付", 220, 20, 100, 40), rect("c", "C", 240, 120, 60, 40), head},
		Lines:  []model.Line{stroke("l", false, pt(120, 40), pt(220, 40)), stroke("m", false, pt(220, 40), pt(270, 120))}}
	got := edges(t, page)
	for _, e := range got {
		if e == "申請>受付" {
			return
		}
	}
	t.Errorf("got %v, want 申請>受付 among them", got)
}

func TestAJoinedLineIsCountedAsReadByPositionThoughItsEndsAreTied(t *testing.T) {
	c1 := stroke("c1", false, pt(120, 40), pt(300, 40))
	c1.Connects = [2]string{"a", ""}
	c2 := stroke("c2", true, pt(300, 160), pt(300, 40), pt(420, 40))
	c2.Connects = [2]string{"c", "b"}
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{rect("a", "A", 20, 20, 100, 40), rect("b", "B", 420, 20, 100, 40), rect("c", "C", 250, 160, 100, 40)},
		Lines:  []model.Line{c1, c2}}
	f := flow.Build(page, model.Box{W: page.Width, H: page.Height}, []string{kinds.Steps}, nil, nil, nil)
	if f == nil || f.ByPosition == 0 {
		t.Errorf("a line joined by where it is drawn is counted as from the file: %+v", f)
	}
}

func TestBoxesOfOneGroupThatLinesReachByPositionAreBoxesOfTheirOwn(t *testing.T) {
	a, b := rect("a", "申請", 20, 20, 100, 40), rect("b", "受付", 220, 20, 100, 40)
	a.Group, b.Group = "g", "g"
	page := &model.Page{Number: 1, Width: 600, Height: 200, Shapes: []model.Shape{a, b},
		Lines: []model.Line{stroke("l", true, pt(120, 40), pt(220, 40))}}
	want(t, edges(t, page), "申請>受付")
}

func TestALineOfNoLengthIsNoFlow(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 200,
		Shapes: []model.Shape{rect("a", "申請", 20, 20, 100, 40), rect("b", "受付", 220, 20, 100, 40)},
		Lines:  []model.Line{stroke("l", true, pt(170, 40), pt(170, 40))}}
	if f := flow.Build(page, model.Box{W: page.Width, H: page.Height}, []string{kinds.Mermaid}, nil, nil, nil); f != nil {
		t.Errorf("read a flow from a line of no length: %v", f.Texts)
	}
}

func TestAFlowWithNoLineTiedFindsTheLanesDrawnOnThePage(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 200,
		Shapes: []model.Shape{rect("ha", "部署A", 0, 0, 60, 100), rect("hb", "部署B", 0, 100, 60, 100),
			rect("a", "申請", 100, 30, 100, 40), rect("b", "受付", 300, 30, 100, 40), rect("c", "承認", 300, 130, 100, 40)},
		Lines: []model.Line{stroke("lane", false, pt(0, 100), pt(600, 100)),
			stroke("l", true, pt(200, 50), pt(300, 50)), stroke("m", true, pt(350, 70), pt(350, 130))}}
	want(t, edges(t, page), "受付>承認", "申請>受付")
	f := flow.Build(page, model.Box{W: page.Width, H: page.Height}, []string{kinds.Mermaid}, nil, nil, nil)
	if text := strings.Join(f.Texts[0], "\n"); !strings.Contains(text, "subgraph") || !strings.Contains(text, "部署B") {
		t.Errorf("no lanes:\n%s", text)
	}
}

func TestAnEndAimedAtTwoBoxesAtOnceGoesToNeither(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{rect("a", "申請", 20, 30, 100, 40), rect("b", "受付", 220, 10, 60, 40), rect("c", "承認", 220, 50, 60, 40)},
		Lines:  []model.Line{stroke("l", true, pt(120, 50), pt(200, 50))}}
	for _, e := range edges(t, page) {
		if e == "申請>受付" || e == "申請>承認" {
			t.Errorf("an end aimed at two boxes at once went to one: %v", edges(t, page))
		}
	}
}

func TestAnEndAimsPastABoxThatHoldsBothEndsOfItsLine(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{rect("all", "全体", 0, 0, 340, 200), rect("a", "申請", 20, 30, 100, 40), rect("b", "受付", 360, 30, 100, 40)},
		Lines:  []model.Line{stroke("l", true, pt(120, 50), pt(335, 50))}}
	want(t, edges(t, page), "申請>受付")
}

func TestAnEndAimsAtABoxNoFartherThanThirtyPixels(t *testing.T) {
	for _, c := range []struct {
		gap  float64
		want []string
	}{{30, []string{"申請>受付"}}, {31, []string{"申請>"}}} {
		page := &model.Page{Number: 1, Width: 600, Height: 300,
			Shapes: []model.Shape{rect("a", "申請", 20, 30, 100, 40), rect("b", "受付", 300, 30, 100, 40)},
			Lines:  []model.Line{stroke("l", true, pt(120, 50), pt(300-c.gap, 50))}}
		if got := edges(t, page); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%vpx short: %v, want %v", c.gap, got, c.want)
		}
	}
}

func TestPiecesWithNoArrowAndTwoFreeEndsAreOneLine(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{rect("a", "A", 20, 20, 100, 40), rect("b", "B", 300, 120, 100, 40)},
		Lines:  []model.Line{stroke("p", false, pt(120, 40), pt(200, 40)), stroke("q", false, pt(200, 40), pt(200, 140), pt(300, 140))}}
	want(t, edges(t, page), "A-B")
}

func TestALineJoinedFromPiecesIsDashedWhenAPieceIs(t *testing.T) {
	p, q := stroke("p", false, pt(120, 40), pt(200, 40)), stroke("q", true, pt(200, 40), pt(200, 140), pt(300, 140))
	q.Dashed = true
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{rect("a", "A", 20, 20, 100, 40), rect("b", "B", 300, 120, 100, 40)}, Lines: []model.Line{p, q}}
	f := flow.Build(page, model.Box{W: page.Width, H: page.Height}, []string{kinds.Mermaid}, nil, nil, nil)
	if f == nil || !strings.Contains(strings.Join(f.Texts[0], "\n"), "-.->") {
		t.Errorf("the joined line is not dashed: %v", f)
	}
}

func TestOnlyASmallTriangleWithNoTextIsAnArrowhead(t *testing.T) {
	for _, c := range []struct {
		head  model.Shape
		arrow bool
	}{
		{model.Shape{ID: "h", Box: model.Box{X: 208, Y: 34, W: 12, H: 12}, Kind: model.KindShape, Geometry: "triangle"}, true},
		{model.Shape{ID: "h", Box: model.Box{X: 210, Y: 30, W: 10, H: 20}, Kind: model.KindShape, Geometry: "triangle"}, false},
		{model.Shape{ID: "h", Box: model.Box{X: 208, Y: 34, W: 12, H: 12}, Kind: model.KindShape, Geometry: "triangle", Text: "!"}, false},
		{model.Shape{ID: "h", Box: model.Box{X: 208, Y: 34, W: 12, H: 12}, Kind: model.KindShape, Geometry: "ellipse"}, false},
	} {
		page := &model.Page{Number: 1, Width: 600, Height: 200,
			Shapes: []model.Shape{rect("a", "申請", 20, 20, 100, 40), rect("b", "受付", 220, 20, 100, 40), c.head},
			Lines:  []model.Line{stroke("l", false, pt(120, 40), pt(220, 40))}}
		arrow := false
		for _, e := range edges(t, page) {
			arrow = arrow || strings.Contains(e, ">")
		}
		if arrow != c.arrow {
			t.Errorf("%+v: %v, want an arrow %v", c.head, edges(t, page), c.arrow)
		}
	}
}

func TestLinesThatMeetAtABoxAreNotJoined(t *testing.T) {
	boxes := []model.Shape{rect("a", "A", 20, 20, 100, 40), rect("b", "B", 250, 100, 100, 40), rect("c", "C", 480, 20, 100, 40)}
	touching := &model.Page{Number: 1, Width: 600, Height: 300, Shapes: boxes,
		Lines: []model.Line{stroke("p", false, pt(120, 40), pt(300, 40), pt(300, 100)), stroke("q", false, pt(480, 40), pt(300, 40), pt(300, 100))}}
	want(t, edges(t, touching), "A-B", "C-B")
	p, q := stroke("p", false, pt(120, 40), pt(300, 40), pt(300, 80)), stroke("q", false, pt(480, 40), pt(300, 40), pt(300, 80))
	p.Connects, q.Connects = [2]string{"a", "b"}, [2]string{"c", "b"}
	p.Path, q.Path = []model.Point{pt(120, 40), pt(300, 40)}, []model.Point{pt(480, 40), pt(300, 40)}
	p.Ends[1], q.Ends[1] = pt(300, 40), pt(300, 40)
	tied := &model.Page{Number: 1, Width: 600, Height: 300, Shapes: boxes, Lines: []model.Line{p, q}}
	want(t, edges(t, tied), "A-B", "C-B")
}

func TestLinesThatMeetWhereTheyAimAtABoxAreNotJoined(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 300,
		Shapes: []model.Shape{rect("a", "A", 20, 20, 100, 40), rect("b", "B", 250, 100, 100, 40), rect("c", "C", 480, 20, 100, 40)},
		Lines:  []model.Line{stroke("p", false, pt(120, 40), pt(300, 40), pt(300, 80)), stroke("q", false, pt(480, 40), pt(300, 40), pt(300, 80))}}
	want(t, edges(t, page), "A-B", "C-B")
}

func TestPiecesJoinWhenTheirEndsAreNoMoreThanFourPixelsApart(t *testing.T) {
	for _, c := range []struct {
		gap  float64
		want []string
	}{{4, []string{"A>B"}}, {5, nil}} {
		page := &model.Page{Number: 1, Width: 600, Height: 300,
			Shapes: []model.Shape{rect("a", "A", 20, 20, 100, 40), rect("b", "B", 300, 120, 100, 40)},
			Lines:  []model.Line{stroke("p", false, pt(120, 40), pt(200, 40)), stroke("q", true, pt(200, 40+c.gap), pt(200, 140), pt(300, 140))}}
		got := edges(t, page)
		if joined := reflect.DeepEqual(got, []string{"A>B"}); joined != (c.want != nil) {
			t.Errorf("%vpx apart: %v", c.gap, got)
		}
	}
}

func TestATriangleAtTheEndOfALineThatStopsAtItsBaseHeadsIt(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 200,
		Shapes: []model.Shape{rect("a", "申請", 20, 20, 100, 40), rect("b", "受付", 220, 20, 100, 40),
			{ID: "h", Box: model.Box{X: 208, Y: 34, W: 12, H: 12}, Kind: model.KindShape, Geometry: "triangle"}},
		Lines: []model.Line{stroke("l", false, pt(120, 40), pt(208, 40))}}
	want(t, edges(t, page), "申請>受付")
}

func TestLinesCountsWhatAFlowReads(t *testing.T) {
	arrow := model.Shape{ID: "r", Box: model.Box{X: 150, Y: 30, W: 40, H: 20}, Kind: model.KindShape, Geometry: "rightArrow",
		Stroke: &model.Line{ID: "r", Ends: [2]model.Point{pt(150, 40), pt(190, 40)}, Path: []model.Point{pt(150, 40), pt(190, 40)}, Arrow: [2]bool{false, true}}}
	said := arrow
	said.ID, said.Text = "s", "次へ"
	page := &model.Page{Number: 1, Width: 600, Height: 300, Shapes: []model.Shape{arrow, said},
		Lines: []model.Line{stroke("in", true, pt(100, 100), pt(500, 100)), stroke("half", true, pt(250, 150), pt(500, 150)),
			stroke("dot", false, pt(100, 200), pt(100, 200)), stroke("out", false, pt(400, 250), pt(500, 250))}}
	if got := flow.Lines(page, model.Box{W: 300, H: 300}); got != 3 {
		t.Errorf("%d lines, want 3: one inside, one with an end inside, and the stroke of the arrow with no text", got)
	}
}

func TestAForkWhoseTrunkIsDrawnTwiceIsALineEach(t *testing.T) {
	for _, gap := range []float64{0, 4} {
		page := &model.Page{Number: 1, Width: 800, Height: 400,
			Shapes: []model.Shape{rect("k", "区分", 20, 160, 100, 40), rect("x", "個人", 300, 60, 100, 40), rect("y", "法人", 300, 260, 100, 40)},
			Lines: []model.Line{stroke("s1", false, pt(120, 180), pt(200, 180)), stroke("sx", true, pt(200, 180), pt(200, 80), pt(300, 80)),
				stroke("s2", false, pt(120, 180+gap), pt(200, 180+gap)), stroke("sy", true, pt(200, 180+gap), pt(200, 280), pt(300, 280))}}
		if got := edges(t, page); !reflect.DeepEqual(got, []string{"区分>個人", "区分>法人"}) {
			t.Errorf("trunks %vpx apart: %v", gap, got)
		}
	}
}
