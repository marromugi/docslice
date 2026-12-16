package flow_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/flow"
	"github.com/marromugi/docslice/internal/kinds"
	"github.com/marromugi/docslice/internal/model"
)

// nestedLanesPage has lane headers in two columns left of the flow, in one group and parted by no line: 営業部 over
// 担当者 and 課長, 総務部 over 総務担当, and 経理部 alone. Each lane holds one box, and lines tie the boxes in turn.
func nestedLanesPage() *model.Page {
	var shapes []model.Shape
	for _, h := range []model.Shape{rect("h1", "営業部", 20, 20, 60, 240), rect("h2", "担当者", 85, 20, 70, 110),
		rect("h3", "課長", 85, 140, 70, 120), rect("h4", "総務部", 20, 270, 60, 130), rect("h5", "総務担当", 85, 270, 70, 130),
		rect("h6", "経理部", 20, 410, 60, 110)} {
		h.Group = "g"
		shapes = append(shapes, h)
	}
	shapes = append(shapes, rect("a", "申請", 200, 50, 100, 40), rect("b", "承認", 200, 180, 100, 40),
		rect("c", "受付", 200, 310, 100, 40), rect("d", "支払", 200, 440, 100, 40))
	tie := func(id, from, to string, y0, y1 float64) model.Line {
		ln := stroke(id, true, pt(250, y0), pt(250, y1))
		ln.Connects = [2]string{from, to}
		return ln
	}
	return &model.Page{Number: 1, Width: 960, Height: 540, Shapes: shapes,
		Lines: []model.Line{tie("l1", "a", "b", 90, 180), tie("l2", "b", "c", 220, 310), tie("l3", "c", "d", 350, 440)}}
}

func lanesQuestion(f *flow.Flow) *flow.Question {
	for i := range f.Asks {
		if f.Asks[i].Key == flow.LanesKey {
			return &f.Asks[i]
		}
	}
	return nil
}

func mermaidOf(f *flow.Flow) string { return strings.Join(f.Texts[0], "\n") }

func TestTheLanesQuestionNumbersWhatMayHeadALaneByPlace(t *testing.T) {
	q := lanesQuestion(build(t, nestedLanesPage(), nil))
	if q == nil {
		t.Fatal("not asked")
	}
	var texts []string
	for _, m := range q.Texts {
		texts = append(texts, m.Value.(string))
	}
	if want := []string{"営業部", "担当者", "課長", "総務部", "総務担当", "経理部"}; !reflect.DeepEqual(texts, want) {
		t.Errorf("texts %v, want %v", texts, want)
	}
	if len(q.Marks) != 6 || len(q.Options) != 1 || q.Options[0].Value != kinds.Accept || !strings.Contains(q.Options[0].Says, "レーンは無い") {
		t.Errorf("marks %d, options %+v", len(q.Marks), q.Options)
	}
	if !q.Box.Holds(model.Point{X: 250, Y: 460}) || !q.Box.Holds(model.Point{X: 30, Y: 30}) {
		t.Errorf("the picture %v leaves out the headers or the boxes", q.Box)
	}
}

func TestAnsweredLanesNestByTheirHeaders(t *testing.T) {
	f := build(t, nestedLanesPage(), map[string]string{flow.LanesKey: "lanes=1 2 3 4 5 6"})
	if lanesQuestion(f) != nil || !reflect.DeepEqual(f.Applied, []string{flow.LanesKey}) {
		t.Fatalf("applied %v, refused %v", f.Applied, f.Refused)
	}
	got := mermaidOf(f)
	for _, want := range []string{
		"subgraph lane1[\"営業部\"]\n    subgraph lane2[\"担当者\"]\n      n1[\"申請\"]\n    end\n    subgraph lane3[\"課長\"]\n      n2[\"承認\"]\n    end\n  end",
		"subgraph lane4[\"総務部\"]\n    subgraph lane5[\"総務担当\"]\n      n3[\"受付\"]\n    end\n  end",
		"subgraph lane6[\"経理部\"]\n    n4[\"支払\"]\n  end",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no\n%s\nin\n%s", want, got)
		}
	}
	if strings.Count(got, "営業部") != 1 {
		t.Errorf("a header is a box too:\n%s", got)
	}
}

func TestLanesAnsweredNoneLeaveTheFlowWithoutLanes(t *testing.T) {
	f := build(t, nestedLanesPage(), map[string]string{flow.LanesKey: "lanes=-"})
	if got := mermaidOf(f); strings.Contains(got, "subgraph") || lanesQuestion(f) != nil {
		t.Errorf("asked %v:\n%s", lanesQuestion(f) != nil, got)
	}
}

func TestALanesAnswerThatCannotBeUsedIsRefusedAndAskedAgain(t *testing.T) {
	for _, answer := range []string{"1 2", "lanes=", "lanes=0", "lanes=7", "lanes=a", "lanes=1"} {
		f := build(t, nestedLanesPage(), map[string]string{flow.LanesKey: answer})
		if f.Refused[flow.LanesKey] == "" || lanesQuestion(f) == nil || strings.Contains(mermaidOf(f), "subgraph") {
			t.Errorf("%q: refused %q, asked %v", answer, f.Refused[flow.LanesKey], lanesQuestion(f) != nil)
		}
	}
}

func TestLanesAcceptedAreNotAskedAgain(t *testing.T) {
	for _, answers := range []map[string]string{{flow.LanesKey: kinds.Accept}, {flow.Every: kinds.Accept}} {
		if lanesQuestion(build(t, nestedLanesPage(), answers)) != nil {
			t.Errorf("%v: asked again", answers)
		}
	}
}

func TestOneTextThatMayHeadALaneIsNotAskedAbout(t *testing.T) {
	page := nestedLanesPage()
	page.Shapes = append(page.Shapes[:1:1], page.Shapes[6:]...)
	if q := lanesQuestion(build(t, page, nil)); q != nil {
		t.Errorf("asked with texts %v", q.Texts)
	}
}

// The lines question numbers the lane headers too, so its numbers, and a lines answer, stay the same whatever the lanes
// are answered.
func TestTheLinesQuestionNumbersTheSameWhateverTheLanesAnswer(t *testing.T) {
	page := nestedLanesPage()
	page.Lines = page.Lines[:2] // 支払 is left alone, so the lines are asked about
	texts := func(q *flow.Question) []string {
		var out []string
		for _, m := range q.Texts {
			out = append(out, m.Value.(string))
		}
		return out
	}
	want := []string{"営業部", "担当者", "申請", "課長", "承認", "総務部", "総務担当", "受付", "経理部", "支払"}
	for _, answers := range []map[string]string{nil, {flow.LanesKey: "lanes=1 2 3 4 5 6"}, {flow.LanesKey: "lanes=-"}} {
		f := build(t, page, answers)
		if q := linesQuestion(f); q == nil || !reflect.DeepEqual(texts(q), want) {
			t.Errorf("%v: lines question %+v, want texts %v", answers, q, want)
		}
	}
	for _, lanes := range []string{"", "lanes=1 2 3 4 5 6"} {
		answers := map[string]string{flow.LinesKey: "lines=3>5 5>8 8>10"}
		if lanes != "" {
			answers[flow.LanesKey] = lanes
		}
		if got, _ := linesOf(t, build(t, page, answers)); !reflect.DeepEqual(got, []string{"受付>支払", "承認>受付", "申請>承認"}) {
			t.Errorf("%q: lines %v", lanes, got)
		}
	}
}

// Every text picked heads a lane, or the answer is refused: a title picked too, or a header that would be lost.
func TestALanesAnswerPickingATextThatHeadsNoLaneIsRefused(t *testing.T) {
	titled := nestedLanesPage()
	titled.Shapes = append(titled.Shapes, rect("t", "経費精算", 300, 0, 100, 15))
	short := nestedLanesPage()
	short.Shapes[0].Box.H = 238
	for name, c := range map[string]struct {
		page   *model.Page
		answer string
	}{"title": {titled, "lanes=1 2 3 4 5 6 7"}, "spans none": {short, "lanes=1 2 3 4 5 6"}} {
		f := build(t, c.page, map[string]string{flow.LanesKey: c.answer})
		if f.Refused[flow.LanesKey] == "" || lanesQuestion(f) == nil {
			t.Errorf("%s: refused %q, applied %v", name, f.Refused[flow.LanesKey], f.Applied)
		}
	}
}

// A box that may head a lane is still a box the lines question can end a line at: 開始, joined by a line the file does
// not tie, beside a note.
func TestATextThatMayHeadALaneCanEndALine(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 200,
		Shapes: []model.Shape{rect("s", "開始", 20, 100, 80, 40), rect("a", "申請", 200, 100, 80, 40), rect("b", "承認", 400, 100, 80, 40),
			rect("n", "注記", 100, 0, 80, 15)},
		Lines: []model.Line{stroke("l1", false, pt(100, 120), pt(200, 120)), stroke("l2", true, pt(280, 120), pt(400, 120))}}
	page.Lines[1].Connects = [2]string{"a", "b"}
	q := linesQuestion(build(t, page, nil))
	if q == nil {
		t.Fatal("lines not asked")
	}
	number := map[string]string{}
	for _, m := range q.Texts {
		number[m.Value.(string)] = m.Key
	}
	if number["開始"] == "" || !strings.Contains(q.Options[1].Value, number["開始"]+"-"+number["申請"]) {
		t.Errorf("numbers %v, offered %q", number, q.Options[1].Value)
	}
}

// A header drawn as a frame with no text and a text box laid exactly over it is one header: the lines question numbers
// it once, whatever the lanes are answered.
func TestAHeaderLaidOverAFrameIsNumberedOnce(t *testing.T) {
	page := nestedLanesPage()
	page.Lines = page.Lines[:2]
	var shapes []model.Shape
	for _, s := range page.Shapes {
		if s.Group == "g" {
			frame := s
			frame.ID, frame.Text = s.ID+"f", ""
			shapes = append(shapes, frame)
		}
		shapes = append(shapes, s)
	}
	page.Shapes = shapes
	count := func(answers map[string]string) (int, string) {
		q := linesQuestion(build(t, page, answers))
		if q == nil {
			t.Fatalf("%v: lines not asked", answers)
		}
		return len(q.Texts), q.Options[1].Value
	}
	n, offered := count(nil)
	for _, lanes := range []string{"lanes=1 2 3 4 5 6", "lanes=-"} {
		if m, o := count(map[string]string{flow.LanesKey: lanes}); m != n || o != offered {
			t.Errorf("%s: %d numbered offering %q, want %d offering %q", lanes, m, o, n, offered)
		}
	}
	if got := mermaidOf(build(t, page, map[string]string{flow.LanesKey: "lanes=1 2 3 4 5 6"})); strings.Contains(got, `[" "]`) {
		t.Errorf("a frame under a header is an empty box:\n%s", got)
	}
}

func TestALinesAnswerEndingAtALaneHeaderIsRefused(t *testing.T) {
	page := nestedLanesPage()
	f := build(t, page, map[string]string{flow.LanesKey: "lanes=1 2 3 4 5 6", flow.LinesKey: "lines=1>3 3>5"})
	if f.Refused[flow.LinesKey] == "" || slices.Contains(f.Applied, flow.LinesKey) {
		t.Errorf("refused %q, applied %v", f.Refused[flow.LinesKey], f.Applied)
	}
}

// layoutLanesPage has its lanes' headers, 申請者 and 承認者, in the slide's layout, and a title of its own, 経費精算
// and 手順, side by side above the flow.
func layoutLanesPage() *model.Page {
	p := &model.Page{Number: 1, Width: 960, Height: 540,
		Shapes: []model.Shape{rect("t1", "経費精算", 20, 10, 200, 30), rect("t2", "手順", 230, 10, 200, 30),
			rect("a", "申請", 200, 80, 100, 40), rect("b", "承認", 200, 300, 100, 40)},
		BackdropTexts: []model.BoxText{{Box: model.Box{X: 20, Y: 60, W: 60, H: 200}, Text: "申請者"},
			{Box: model.Box{X: 20, Y: 270, W: 60, H: 200}, Text: "承認者"}}}
	ln := stroke("l1", true, pt(250, 120), pt(250, 300))
	ln.Connects = [2]string{"a", "b"}
	p.Lines = []model.Line{ln}
	return p
}

func TestTheLanesQuestionNumbersTheLayoutsTextsToo(t *testing.T) {
	f := build(t, layoutLanesPage(), nil)
	q := lanesQuestion(f)
	if q == nil {
		t.Fatal("not asked")
	}
	var texts []string
	for _, m := range q.Texts {
		texts = append(texts, m.Value.(string))
	}
	if want := []string{"経費精算", "手順", "申請者", "承認者"}; !reflect.DeepEqual(texts, want) {
		t.Errorf("texts %v, want %v", texts, want)
	}
	if !strings.Contains(q.Options[0].Says, "見出しは 3 4") {
		t.Errorf("options %+v", q.Options)
	}
	if got := mermaidOf(f); !strings.Contains(got, `subgraph lane1["申請者"]`) || !strings.Contains(got, `subgraph lane2["承認者"]`) {
		t.Errorf("unanswered, the layout's lanes are lost:\n%s", got)
	}
}

func TestALanesAnswerDecidesTheLayoutsLanesToo(t *testing.T) {
	for answer, want := range map[string][]string{
		"lanes=3 4": {"申請者", "承認者"},
		"lanes=1 2": {"手順"}, // 経費精算 holds no box
		"lanes=-":   nil,
	} {
		f := build(t, layoutLanesPage(), map[string]string{flow.LanesKey: answer})
		if !reflect.DeepEqual(f.Applied, []string{flow.LanesKey}) {
			t.Fatalf("%s: applied %v, refused %v", answer, f.Applied, f.Refused)
		}
		var got []string
		for _, line := range strings.Split(mermaidOf(f), "\n") {
			if _, name, ok := strings.Cut(line, `subgraph lane`); ok {
				got = append(got, strings.Trim(name[strings.Index(name, "[")+1:], `"]`))
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: lanes %v, want %v", answer, got, want)
		}
	}
}

func TestTheLanesAsTheyStandAreTheLanesMadeWithoutAnAnswer(t *testing.T) {
	p := layoutLanesPage()
	p.Shapes = append(p.Shapes[2:], rect("c", "メモ", 40, 480, 60, 30)) // reached by no line, further left than the boxes
	f := build(t, p, nil)
	q := lanesQuestion(f)
	if q == nil {
		t.Fatal("not asked")
	}
	if got := mermaidOf(f); strings.Contains(got, "subgraph") {
		t.Fatalf("lanes made:\n%s", got)
	}
	if !strings.Contains(q.Options[0].Says, "レーンは無い") {
		t.Errorf("the first option says %q, but no lane is made", q.Options[0].Says)
	}
}
