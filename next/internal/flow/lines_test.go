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

// linesPage has 申請 and 受付 with a line between them that the file does not tie, and the text 戻す by itself.
func linesPage() *model.Page {
	return &model.Page{Number: 1, Width: 600, Height: 200,
		Shapes: []model.Shape{rect("a", "申請", 20, 20, 100, 40), rect("b", "受付", 220, 20, 100, 40),
			{ID: "t", Box: model.Box{X: 150, Y: 120, W: 40, H: 20}, Kind: model.KindShape, Text: "戻す", FrameOnly: true}},
		Lines: []model.Line{stroke("l", true, pt(120, 40), pt(220, 40))}}
}

func build(t *testing.T, page *model.Page, answers map[string]string) *flow.Flow {
	t.Helper()
	f := flow.Build(page, model.Box{W: page.Width, H: page.Height}, []string{kinds.Mermaid}, answers, nil, nil)
	if f == nil {
		t.Fatal("read no flow")
	}
	return f
}

// linesOf returns a flow's lines as "from>to:label", sorted, and the free texts.
func linesOf(t *testing.T, f *flow.Flow) ([]string, []string) {
	t.Helper()
	var s struct {
		Nodes []struct{ ID, Name string } `json:"nodes"`
		Lines []struct {
			From, To, Label string
			Arrow           bool
		} `json:"lines"`
		Texts []struct{ Text string } `json:"texts"`
	}
	if err := json.Unmarshal([]byte(pyjson.Dump(f.Structure)), &s); err != nil {
		t.Fatal(err)
	}
	name := map[string]string{}
	for _, n := range s.Nodes {
		name[n.ID] = n.Name
	}
	lines, texts := []string{}, []string{}
	for _, l := range s.Lines {
		e := name[l.From] + "-" + name[l.To]
		if l.Arrow {
			e = name[l.From] + ">" + name[l.To]
		}
		if l.Label != "" {
			e += ":" + l.Label
		}
		lines = append(lines, e)
	}
	for _, x := range s.Texts {
		texts = append(texts, x.Text)
	}
	sort.Strings(lines)
	return lines, texts
}

func linesQuestion(f *flow.Flow) *flow.Question {
	for i := range f.Asks {
		if f.Asks[i].Key == flow.LinesKey {
			return &f.Asks[i]
		}
	}
	return nil
}

func TestTheLinesQuestionNumbersBoxesAndTextsByPlaceAndOffersTheLinesAsRead(t *testing.T) {
	q := linesQuestion(build(t, linesPage(), nil))
	if q == nil {
		t.Fatal("no lines question for a line read by position")
	}
	var names []string
	for _, m := range q.Texts {
		names = append(names, m.Key+"="+m.Value.(string))
	}
	if want := []string{"1=申請", "2=受付", "3=戻す"}; !reflect.DeepEqual(names, want) {
		t.Errorf("numbered %v, want %v", names, want)
	}
	if len(q.Options) != 2 || q.Options[0].Value != kinds.Accept || q.Options[1].Value != "lines=1>2" {
		t.Errorf("options %v, want accept, then the lines as read: lines=1>2", q.Options)
	}
	if len(q.Marks) != 3 || q.Marks[2].Name != "3" || q.Marks[2].Box == nil || *q.Marks[2].Box != (model.Box{X: 150, Y: 120, W: 40, H: 20}) {
		t.Errorf("marks %+v, want one per number on its box", q.Marks)
	}
	if want := (model.Box{X: 20, Y: 20, W: 300, H: 120}); q.Box != want {
		t.Errorf("picture %v, want %v: every box, text and line", q.Box, want)
	}
}

func TestNoLinesQuestionWhenTheFileTiesEveryLineAndEveryBoxIsReached(t *testing.T) {
	page := linesPage()
	page.Shapes = page.Shapes[:2]
	page.Lines[0].Connects = [2]string{"a", "b"}
	if q := linesQuestion(build(t, page, nil)); q != nil {
		t.Errorf("asked %v", q.Question)
	}
}

func TestAWrittenAnswerPutsItsLinesInPlaceOfThoseOfThePage(t *testing.T) {
	for _, c := range []struct {
		answer    string
		lines     []string
		freeTexts []string
	}{
		{"lines=2>1", []string{"受付>申請"}, []string{"戻す"}},
		{"lines=1>2 2>1:戻す", []string{"受付>申請:戻す", "申請>受付"}, []string{}},
		{"lines=1-3", []string{"申請-戻す"}, []string{}},
		{"lines=-", []string{}, []string{"戻す"}},
	} {
		f := build(t, linesPage(), map[string]string{flow.LinesKey: c.answer})
		lines, texts := linesOf(t, f)
		if !reflect.DeepEqual(lines, c.lines) || !reflect.DeepEqual(texts, c.freeTexts) {
			t.Errorf("%s: lines %v, texts %v; want %v, %v", c.answer, lines, texts, c.lines, c.freeTexts)
		}
		if linesQuestion(f) != nil || !reflect.DeepEqual(f.Applied, []string{flow.LinesKey}) {
			t.Errorf("%s: asked again, or applied %v", c.answer, f.Applied)
		}
	}
}

func TestAnAnswerTheLinesQuestionCannotReadIsRefusedAndTheLinesStay(t *testing.T) {
	for _, answer := range []string{"1>2", "lines=1>4", "lines=4>1", "lines=0>1", "lines=1>0", "lines=a>b", "lines=", "lines=1>2>3"} {
		f := build(t, linesPage(), map[string]string{flow.LinesKey: answer})
		if lines, _ := linesOf(t, f); !reflect.DeepEqual(lines, []string{"申請>受付"}) {
			t.Errorf("%s: lines %v, want them as read", answer, lines)
		}
		if f.Refused[flow.LinesKey] == "" || linesQuestion(f) == nil {
			t.Errorf("%s: not refused (%v), or not asked again", answer, f.Refused)
		}
	}
}

func TestAcceptingTheLinesQuestionKeepsTheLinesAndAsksNoMore(t *testing.T) {
	for _, answers := range []map[string]string{{flow.LinesKey: kinds.Accept}, {flow.Every: kinds.Accept}} {
		f := build(t, linesPage(), answers)
		if lines, _ := linesOf(t, f); !reflect.DeepEqual(lines, []string{"申請>受付"}) || linesQuestion(f) != nil {
			t.Errorf("%v: lines %v, asked %v", answers, lines, linesQuestion(f) != nil)
		}
	}
}

func TestTheLinesQuestionIsAskedForALineDoubtOnly(t *testing.T) {
	tied := func() *model.Page {
		page := linesPage()
		page.Shapes = page.Shapes[:2]
		page.Lines[0].Connects = [2]string{"a", "b"}
		return page
	}
	alone := tied()
	alone.Shapes = append(alone.Shapes, rect("c", "保管", 420, 20, 100, 40))
	guessed := tied()
	guessed.Shapes = append(guessed.Shapes, model.Shape{ID: "t", Box: model.Box{X: 450, Y: 30, W: 40, H: 20}, Kind: model.KindShape, Text: "完了", FrameOnly: true})
	guessed.Lines = append(guessed.Lines, stroke("m", true, pt(320, 40), pt(448, 40)))
	open := tied()
	open.Lines = append(open.Lines, stroke("m", true, pt(320, 40), pt(400, 150)))
	named := tied()
	named.Shapes[1].Text = ""
	named.Shapes = append(named.Shapes, model.Shape{ID: "t1", Box: model.Box{X: 250, Y: 0, W: 40, H: 16}, Kind: model.KindShape, Text: "確認", FrameOnly: true},
		model.Shape{ID: "t2", Box: model.Box{X: 250, Y: 64, W: 40, H: 16}, Kind: model.KindShape, Text: "担当", FrameOnly: true})
	for _, c := range []struct {
		name string
		page *model.Page
		ask  bool
	}{{"a box no line reaches", alone, true}, {"a text made a box", guessed, true}, {"an open end", open, true}, {"a name in doubt only", named, false}} {
		if q := linesQuestion(build(t, c.page, nil)); (q != nil) != c.ask {
			t.Errorf("%s: asked %v, want %v", c.name, q != nil, c.ask)
		}
	}
}

func TestTheLinesAsReadNumberABoxALineMadeFromAText(t *testing.T) {
	page := linesPage()
	page.Shapes = page.Shapes[:2]
	page.Lines[0].Connects = [2]string{"a", "b"}
	page.Shapes = append(page.Shapes, model.Shape{ID: "t", Box: model.Box{X: 450, Y: 30, W: 40, H: 20}, Kind: model.KindShape, Text: "完了", FrameOnly: true})
	page.Lines = append(page.Lines, stroke("m", true, pt(320, 40), pt(448, 40)))
	q := linesQuestion(build(t, page, nil))
	if q == nil || q.Options[1].Value != "lines=1>2 2>3" {
		t.Errorf("%+v, want lines=1>2 2>3", q)
	}
}

func TestAWrittenAnswerTakesLabelsInQuotesAndNamesTextsOnce(t *testing.T) {
	f := build(t, linesPage(), map[string]string{flow.LinesKey: `lines=1>3:"OK 後で" 3>2 1-3`})
	lines, _ := linesOf(t, f)
	if want := []string{"戻す>受付", "申請-戻す", "申請>戻す:OK 後で"}; !reflect.DeepEqual(lines, want) {
		t.Errorf("lines %v, want %v", lines, want)
	}
	var s struct{ Nodes []struct{ Name string } }
	json.Unmarshal([]byte(pyjson.Dump(f.Structure)), &s)
	if len(s.Nodes) != 3 {
		t.Errorf("%d boxes, want 3: a text named twice is one box", len(s.Nodes))
	}
	if !strings.Contains(strings.Join(f.Texts[0], "\n"), "OK 後で") || f.NotInFile != 1 {
		t.Errorf("label not written, or not counted as not in the file (%d): %v", f.NotInFile, f.Texts[0])
	}
	if f := build(t, linesPage(), map[string]string{flow.LinesKey: `lines=1>2:"OK`}); f.Refused[flow.LinesKey] == "" {
		t.Errorf("an unclosed quote is not refused")
	}
}

func TestAWrittenAnswerLeavesNothingAloneOrGuessed(t *testing.T) {
	page := linesPage()
	page.Shapes = append(page.Shapes, rect("c", "保管", 420, 20, 100, 40))
	if f := build(t, page, nil); len(f.Alone) == 0 {
		t.Fatalf("保管 not alone before the answer")
	}
	if f := build(t, page, map[string]string{flow.LinesKey: "lines=1>2"}); len(f.Alone)+len(f.Guessed) != 0 {
		t.Errorf("alone %v, guessed %v after a written answer", f.Alone, f.Guessed)
	}
}

func TestAWrittenAnswerMayHaveBlanksAroundItAndALabelWrittenWithoutTheTextsBlanks(t *testing.T) {
	page := linesPage()
	page.Shapes[2].Text = "戻 す"
	f := build(t, page, map[string]string{flow.LinesKey: "  lines=1>2:戻す  "})
	lines, texts := linesOf(t, f)
	if !reflect.DeepEqual(lines, []string{"申請>受付:戻す"}) || len(texts) != 0 {
		t.Errorf("lines %v, texts %v; want the label to use up the text 戻 す", lines, texts)
	}
}

func TestAWrittenAnswerTakesALineBackToItsBoxDashesAndOneLineForTwoTheSame(t *testing.T) {
	f := build(t, linesPage(), map[string]string{flow.LinesKey: "lines=1>2 1>2 2>2:再試行 1~>2:戻す 2~1"})
	lines, _ := linesOf(t, f)
	if want := []string{"受付-申請", "受付>受付:再試行", "申請>受付", "申請>受付:戻す"}; !reflect.DeepEqual(lines, want) {
		t.Errorf("lines %v, want %v", lines, want)
	}
	if body := strings.Join(f.Texts[0], "\n"); strings.Count(body, "-.->") != 1 || strings.Count(body, "-.-") != 2 {
		t.Errorf("dashed lines not drawn dashed:\n%s", body)
	}
}

func TestTheLinesAsReadWriteDashesAndAreTakenBack(t *testing.T) {
	page := linesPage()
	page.Lines[0].Dashed = true
	page.Lines = append(page.Lines, stroke("loop", true, pt(320, 30), pt(360, 30), pt(360, 50), pt(320, 50)))
	page.Lines[1].Connects = [2]string{"b", "b"}
	q := linesQuestion(build(t, page, nil))
	if q == nil {
		t.Fatal("no lines question")
	}
	value := q.Options[1].Value
	if !strings.Contains(value, "1~>2") || !strings.Contains(value, "2>2") {
		t.Errorf("option %s, want 1~>2 and 2>2", value)
	}
	if f := build(t, page, map[string]string{flow.LinesKey: value}); f.Refused[flow.LinesKey] != "" {
		t.Errorf("the option given back is refused: %s", f.Refused[flow.LinesKey])
	}
}

func TestAnswersAboutTheEndsOfThePagesLinesAreRefusedOnceTheLinesAreWritten(t *testing.T) {
	page := linesPage()
	page.Lines = append(page.Lines, stroke("m", true, pt(320, 40), pt(400, 150)))
	f := build(t, page, map[string]string{"ema": "A=1", flow.LinesKey: "lines=1>2"})
	if f.Refused["ema"] == "" {
		t.Errorf("an end answer is not refused after the lines are written: applied %v, refused %v", f.Applied, f.Refused)
	}
}

func TestALabelSaidByATextTheAnswerMakesABoxIsInTheFile(t *testing.T) {
	if f := build(t, linesPage(), map[string]string{flow.LinesKey: "lines=1>3:戻す"}); f.NotInFile != 0 {
		t.Errorf("not in the file %d, want 0: the page says 戻す", f.NotInFile)
	}
}

func TestAWrittenAnswerStillNamesTheBoxesFromTheirTexts(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 200,
		Shapes: []model.Shape{rect("a", "申請", 20, 20, 100, 40), rect("b", "", 260, 20, 100, 40),
			{ID: "t1", Box: model.Box{X: 290, Y: 30, W: 40, H: 20}, Kind: model.KindShape, Text: "受付", FrameOnly: true},
			{ID: "t2", Box: model.Box{X: 30, Y: 38, W: 30, H: 14}, Kind: model.KindShape, Text: "急ぎ", FrameOnly: true},
			{ID: "t3", Box: model.Box{X: 224, Y: 33, W: 30, H: 14}, Kind: model.KindShape, Text: "はい", FrameOnly: true}},
		Lines: []model.Line{stroke("l", true, pt(120, 40), pt(250, 40))}}
	q := linesQuestion(build(t, page, nil))
	if q == nil {
		t.Fatal("no lines question")
	}
	var shown []string
	for _, m := range q.Texts {
		shown = append(shown, m.Key+"="+m.Value.(string))
	}
	if want := []string{"1=申請 急ぎ", "2=受付", "4=はい"}; !reflect.DeepEqual(shown, want) {
		t.Errorf("numbered %v, want %v: a text that names a box is not numbered on its own", shown, want)
	}
	f := build(t, page, map[string]string{flow.LinesKey: "lines=1>2"})
	var s struct{ Nodes []struct{ Name string } }
	json.Unmarshal([]byte(pyjson.Dump(f.Structure)), &s)
	var names []string
	for _, n := range s.Nodes {
		names = append(names, n.Name)
	}
	sort.Strings(names)
	if want := []string{"受付", "申請 急ぎ"}; !reflect.DeepEqual(names, want) {
		t.Errorf("boxes %v, want %v: the nameless box takes the text over it, a box the text inside it, and a text on a line is no name", names, want)
	}
}

func TestAWrittenAnswerTakesNoTextOnAPagesLineAsABoxsName(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 200,
		Shapes: []model.Shape{rect("a", "申請", 20, 20, 100, 40), rect("b", "", 260, 20, 100, 40),
			{ID: "t3", Box: model.Box{X: 224, Y: 33, W: 30, H: 14}, Kind: model.KindShape, Text: "はい", FrameOnly: true}},
		Lines: []model.Line{stroke("l", true, pt(120, 40), pt(250, 40))}}
	f := build(t, page, map[string]string{flow.LinesKey: "lines=1>2"})
	if lines, texts := linesOf(t, f); !reflect.DeepEqual(texts, []string{"はい"}) {
		t.Errorf("lines %v, texts %v: はい lies on a line of the page, so it is no box's name", lines, texts)
	}
}

func TestTheLinesAsReadOfAFlowOfBoxesAloneAreNone(t *testing.T) {
	page := linesPage()
	page.Shapes, page.Lines = page.Shapes[:2], nil
	q := linesQuestion(build(t, page, nil))
	if q == nil || q.Options[1].Value != "lines=-" {
		t.Errorf("%+v, want the option lines=-", q)
	}
}
