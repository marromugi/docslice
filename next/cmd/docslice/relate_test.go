package main

import (
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

// branch is a diamond tied to one box, near another, with a word by each line and its name beside it.
func branch() *view {
	return newView(&model.Page{Number: 1, Width: 1200, Height: 800,
		Shapes: []model.Shape{
			{ID: "d", Box: model.Box{X: 100, Y: 100, W: 50, H: 50}, Geometry: "diamond"},
			{ID: "a", Box: model.Box{X: 300, Y: 101, W: 100, H: 50}, Geometry: "rect", Text: "受理"},
			{ID: "b", Box: model.Box{X: 100, Y: 300, W: 100, H: 50}, Geometry: "rect", Text: "返却"},
			{ID: "y", Box: model.Box{X: 200, Y: 102, W: 20, H: 10}, Text: "Yes"},
			{ID: "n", Box: model.Box{X: 130, Y: 200, W: 20, H: 10}, Text: "No"},
			{ID: "q", Box: model.Box{X: 60, Y: 160, W: 50, H: 10}, Text: "印影は適合"},
		},
		Lines: []model.Line{
			{Connects: [2]string{"d", "a"}, Arrow: [2]bool{false, true}, Ends: [2]model.Point{{X: 150, Y: 125}, {X: 300, Y: 125}}},
			{Connects: [2]string{"d", ""}, Arrow: [2]bool{false, true}, Ends: [2]model.Point{{X: 125, Y: 150}, {X: 125, Y: 300}}},
		},
	})
}

// The shapes are numbered down the page: the diamond 1, 受理 2, Yes 3, 印影は適合 4, No 5, 返却 6.
const filled = "L1 p1s1 -> p1s2\nL2 p1s1 -> p1s6\np1s3「Yes」 = 条件 L1\np1s4「印影は適合」 = 名前 p1s1\np1s5「No」 = 条件 L2 不確か  # near\np1s6「返却」 = 箱\n"

func TestAnswers(t *testing.T) {
	if sheet := branch().sheetToAsk(); !strings.Contains(sheet, "L1 p1s1 -> p1s2\n") || !strings.Contains(sheet, "L2 p1s1 -> ?  #") {
		t.Errorf("the sheet does not ask what the file leaves open:\n%s", sheet)
	}
	for _, c := range []struct{ name, text, want string }{
		{"filled", filled, ""},
		{"left open", strings.Replace(filled, "-> p1s6", "-> ?", 1), "決まっていない"},
		{"against the file", strings.Replace(filled, "-> p1s2", "-> p1s6", 1), "ファイルの記録"},
		{"no such shape", strings.Replace(filled, "-> p1s6", "-> p1s9", 1), "無い番号 p1s9"},
		{"a word for a line given a shape", strings.Replace(filled, "条件 L1", "条件 p1s1", 1), "種類に合わない"},
		{"what is dropped still pointed at", strings.Replace(strings.Replace(filled, "条件 L1", "落とす", 1), "名前 p1s1", "名前 p1s3", 1), "落とすとした図形 p1s3"},
		{"a line of the sheet dropped", strings.Replace(filled, "p1s3「Yes」 = 条件 L1\n", "", 1), "行が無い"},
	} {
		_, _, unsure, wrong := branch().answers(c.text)
		if got := strings.Join(wrong, "|"); (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
		if c.want == "" && !unsure["p1s5"] {
			t.Errorf("the doubt on p1s5 is lost")
		}
	}
}

func TestAgainst(t *testing.T) {
	v := branch()
	ties, texts, _, _ := v.answers(filled)
	chart := "```mermaid\nflowchart TD\n  p1s1{\"印影は適合\"} -->|Yes| p1s2[\"受理\"]\n  p1s1 -->|\"No\"| p1s6[\"返却\"]\n```\n"
	for _, c := range []struct{ name, text, want string }{
		{"the same", chart, ""},
		{"the words changed over", strings.NewReplacer("Yes", "No", `"No"`, `"Yes"`).Replace(chart), "条件が違う"},
		{"turned round", strings.Replace(chart, `p1s1 -->|"No"| p1s6["返却"]`, `p1s6["返却"] -->|No| p1s1`, 1), "逆向き"},
		{"a line of its own", strings.Replace(chart, "\n```\n", "\n  p1s2 --> p1s6\n```\n", 1), ""},
		{"more than the condition on a line", strings.Replace(chart, "|Yes|", "|Yes / 受理|", 1), ""},
		{"a line left out", strings.Replace(chart, `p1s1 -->|"No"| `, "", 1), "L2 p1s1"},
	} {
		off, undrawn := v.against(c.text, ties, texts)
		got := strings.Join(append(off, undrawn...), "|")
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestALineMayEndOnAnother(t *testing.T) {
	v := newView(&model.Page{Number: 1, Width: 1000, Height: 800,
		Shapes: []model.Shape{
			{ID: "a", Box: model.Box{X: 100, Y: 100, W: 100, H: 50}, Geometry: "rect", Text: "申請\n管理"},
			{ID: "b", Box: model.Box{X: 700, Y: 101, W: 100, H: 50}, Geometry: "rect", Text: "記録"},
			{ID: "d", Box: model.Box{X: 420, Y: 300, W: 60, H: 80}, Geometry: "rect", Text: "予約<sup>1</sup>"},
		},
		Lines: []model.Line{
			{Connects: [2]string{"a", "b"}, Arrow: [2]bool{false, true}, Ends: [2]model.Point{{X: 200, Y: 125}, {X: 700, Y: 125}}},
			{Connects: [2]string{"d", ""}, Ends: [2]model.Point{{X: 450, Y: 300}, {X: 450, Y: 126}}},
		},
	})
	if sheet := v.sheetToAsk(); !strings.Contains(sheet, "線 L1 (2px)") {
		t.Errorf("the line the end is on is not named:\n%s", sheet)
	}
	ties, texts, unsure, wrong := v.answers("L1 p1s1 -> p1s2\nL2 p1s3 -- L1\n")
	if len(wrong) > 0 {
		t.Fatalf("%q", wrong)
	}
	got := v.extract(ties, texts, unsure)
	if !strings.Contains(got, "L1: p1s1「申請⏎管理」 -> p1s2「記録」、途中につながる p1s3「予約<sup>1</sup>」（L2）") {
		t.Errorf("what joins a line is not told at the line:\n%s", got)
	}
	for label, want := range map[string]int{"|予約1|": 0, "|別の紙|": 1, "": 1} {
		if _, undrawn := v.against("```mermaid\nflowchart TD\n  p1s1[申請<br>管理] -->"+label+" p1s2[記録]\n```\n", ties, texts); len(undrawn) != want {
			t.Errorf("%q on the line: %q", label, undrawn)
		}
	}
}

func TestANoteStandsForItsBracket(t *testing.T) {
	v := newView(&model.Page{Number: 1, Width: 1000, Height: 800,
		Shapes: []model.Shape{
			{ID: "a", Box: model.Box{X: 400, Y: 100, W: 100, H: 50}, Geometry: "rect", Text: "確認"},
			{ID: "b", Box: model.Box{X: 100, Y: 100, W: 100, H: 20}, Geometry: "leftBracket"},
			{ID: "n", Box: model.Box{X: 100, Y: 60, W: 100, H: 30}, FrameOnly: true, Text: "誤りは直す"},
			{ID: "o", Box: model.Box{X: 480, Y: 120, W: 10, H: 10}, Geometry: "ellipse"},
		},
		Lines: []model.Line{{Connects: [2]string{"b", "a"}, Dashed: true, Ends: [2]model.Point{{X: 200, Y: 110}, {X: 400, Y: 110}}}},
	})
	ties, texts, unsure, wrong := v.answers("L1 p1s2 -- p1s3\np1s1「誤りは直す」 = 説明 p1s2\np1s4「」 = 落とす\n")
	if len(wrong) > 0 {
		t.Fatalf("%q", wrong)
	}
	got := v.extract(ties, texts, unsure)
	for _, want := range []string{"L1: p1s2（文字なし。説明は p1s1「誤りは直す」） -- p1s3「確認」", "p1s4（文字なし。p1s3「確認」 の範囲の中にある）"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	off, undrawn := v.against("```mermaid\nflowchart TD\n  p1s1[誤りは直す] -.- p1s3[確認]\n```\n", ties, texts)
	if len(off)+len(undrawn) > 0 {
		t.Errorf("a line from the note is not taken for the bracket's: %q %q", off, undrawn)
	}
}

func TestAGroupsTitleMayComeFromAnywhereOnThePage(t *testing.T) {
	parts := passagesOf("<!-- from: p1s1 -->\n```mermaid\nflowchart TD\n  subgraph a[\"住民\"]\n    p1s1[受付]\n  end\n```\n")
	if len(parts) != 2 || parts[0].kind != heading || parts[1].kind != heading {
		t.Errorf("got %+v", parts)
	}
}

func TestAnExtractionsNumberStandsForTheName(t *testing.T) {
	v := newView(&model.Page{Number: 1, Width: 1000, Height: 800,
		Shapes: []model.Shape{
			{ID: "o", Box: model.Box{X: 100, Y: 100, W: 50, H: 50}, Geometry: "ellipse"},
			{ID: "n", Box: model.Box{X: 100, Y: 160, W: 50, H: 20}, FrameOnly: true, Text: "開始"},
		},
	})
	_, texts, _, wrong := v.answers("p1s1「」 = 箱\np1s2「開始」 = 名前 p1s1\np1s1「」 = 箱\n")
	if len(wrong) > 0 {
		t.Fatalf("%q", wrong)
	}
	if got := v.withNames("開始 <!-- from: p1s1 --> p1s1", texts); got != "開始 <!-- from: p1s1, p1s2 --> p1s1" {
		t.Errorf("got %q", got)
	}
	for says, want := range map[string]int{"開始": 0, "終了": 1} {
		if off, _ := v.against("```mermaid\nflowchart TD\n  p1s1(("+says+"))\n```\n", nil, texts); len(off) != want {
			t.Errorf("%s: got %q, want %d", says, off, want)
		}
	}
}

func TestALineFromADotMayBeDrawnFromWhatHoldsIt(t *testing.T) {
	v := newView(&model.Page{Number: 1, Width: 1000, Height: 800,
		Shapes: []model.Shape{
			{ID: "d", Box: model.Box{X: 100, Y: 100, W: 100, H: 120}, Geometry: "foldedCorner", Text: "死亡届"},
			{ID: "o", Box: model.Box{X: 180, Y: 150, W: 10, H: 10}, Geometry: "ellipse"},
			{ID: "r", Box: model.Box{X: 500, Y: 151, W: 100, H: 50}, Geometry: "rect", Text: "受領"},
		},
		Lines: []model.Line{{Connects: [2]string{"o", "r"}, Arrow: [2]bool{false, true}, Dashed: true, Ends: [2]model.Point{{X: 190, Y: 155}, {X: 500, Y: 155}}}},
	})
	ties, texts, unsure, wrong := v.answers("L1 p1s2 -> p1s3\np1s1「死亡届」 = 箱\n")
	if len(wrong) > 0 {
		t.Fatalf("%q", wrong)
	}
	if got := v.extract(ties, texts, unsure); !strings.Contains(got, "L1: p1s2（文字なし。p1s1「死亡届」 の範囲の中にある） -> p1s3「受領」") {
		t.Errorf("got:\n%s", got)
	}
	for _, from := range []string{"p1s1[死亡届]", "p1s2(( ))"} {
		if off, undrawn := v.against("```mermaid\nflowchart TD\n  "+from+" -.-> p1s3[受領]\n```\n", ties, texts); len(off)+len(undrawn) > 0 {
			t.Errorf("%s: %q %q", from, off, undrawn)
		}
	}
	chart := "```mermaid\nflowchart TD\n  p1s1[死亡届] --> p1s3[受領]\n  p1s1 --> p1s3\n  p1s2(( )) -.-> p1s3\n```\n"
	if got := v.oddities(chart, texts); len(got) != 2 {
		t.Errorf("want the line drawn twice and the dot drawn apart, got %q", got)
	}
}

func TestEachChartNamesItsOwnBoxes(t *testing.T) {
	page := &model.Page{Number: 1, Width: 1000, Height: 800, Shapes: []model.Shape{
		{ID: "a", Box: model.Box{X: 100, Y: 100, W: 100, H: 50}, Geometry: "rect", Text: "入力"},
		{ID: "b", Box: model.Box{X: 300, Y: 100, W: 100, H: 50}, Geometry: "rect", Text: "記録"},
	}}
	b := book{1, func(int) *model.Page { return page }}
	first := "```mermaid\nflowchart TD\n  p1s1[入力] --> p1s2[記録]\n```\n"
	for second, want := range map[string]int{"p1s1 --> p1s2[記録]": 1, "p1s1[入力] --> p1s2[記録]": 0} {
		doc := first + "```mermaid\nflowchart TD\n  " + second + "\n```\n"
		r := judge(doc, doc, b, []int{1}, []int{1}, nil)
		if len(r.places) != want {
			t.Errorf("%s: %q", second, r.places)
		}
	}
}

func TestABoxTiedToNothing(t *testing.T) {
	v := newView(&model.Page{Number: 1, Width: 1000, Height: 800,
		Shapes: []model.Shape{
			{ID: "a", Box: model.Box{X: 100, Y: 100, W: 100, H: 50}, Geometry: "rect", Text: "申請"},
			{ID: "b", Box: model.Box{X: 700, Y: 101, W: 100, H: 50}, Geometry: "rect", Text: "記録"},
			{ID: "d", Box: model.Box{X: 420, Y: 300, W: 60, H: 80}, Geometry: "rect", Text: "予約"},
		},
		Lines: []model.Line{
			{Connects: [2]string{"a", "b"}, Arrow: [2]bool{false, true}, Ends: [2]model.Point{{X: 200, Y: 125}, {X: 700, Y: 125}}},
			{Connects: [2]string{"d", ""}, Ends: [2]model.Point{{X: 450, Y: 300}, {X: 450, Y: 126}}},
			{Ends: [2]model.Point{{X: 0, Y: 600}, {X: 1000, Y: 600}}},
		},
	})
	ties, texts, _, wrong := v.answers("L1 p1s1 -> p1s2\nL2 p1s3 -- L1\nL3 = 落とす\n")
	if len(wrong) > 0 || len(ties) != 2 {
		t.Fatalf("a rule of the page is not dropped: %q %v", wrong, ties)
	}
	head := "```mermaid\nflowchart TD\n  p1s1[申請] --> p1s2[記録]\n  p1s3[予約]\n"
	for rest, want := range map[string]int{"": 1, "  p1s3 ~~~ p1s2\n": 1, "  p1s3 -.- p1s2\n": 0} {
		c := chart{Edges: []edge{{Start: "p1s1", End: "p1s2"}, {Start: "p1s3", End: "p1s2", Hidden: want == 1}}}
		for _, id := range []string{"p1s1", "p1s2", "p1s3"} {
			c.Boxes = append(c.Boxes, struct{ ID, Text string }{id, id})
		}
		got := v.alone([]chart{c}, ties, texts)
		off, undrawn := v.against(head+rest+"```\n", ties, texts)
		if len(got) != want || len(undrawn) != want || len(off) > 0 {
			t.Errorf("%q: alone %q, undrawn %q, off %q, want %d", rest, got, undrawn, off, want)
		}
		if want == 1 && !strings.Contains(got[0], "L1（p1s1「申請」 -> p1s2「記録」）の途中") {
			t.Errorf("where the page ties it is not told: %q", got)
		}
	}
	for _, bad := range []string{"L1 = 落とす\nL2 p1s3 -- p1s1\nL3 = 落とす\n", "L1 p1s1 -> p1s2\nL2 p1s3 -- L3\nL3 = 落とす\n"} {
		if _, _, _, wrong := v.answers(bad); len(wrong) != 1 {
			t.Errorf("%q: got %q", bad, wrong)
		}
	}
}

func TestWhatAFilledSheetLeavesUnnamed(t *testing.T) {
	v := newView(&model.Page{Number: 1, Width: 1000, Height: 800,
		Shapes: []model.Shape{
			{ID: "a", Box: model.Box{X: 100, Y: 100, W: 100, H: 50}, Geometry: "rect", Text: "申請"},
			{ID: "b", Box: model.Box{X: 700, Y: 101, W: 100, H: 50}, Geometry: "rect", Text: "記録"},
			{ID: "d", Box: model.Box{X: 420, Y: 300, W: 60, H: 80}, Geometry: "rect"},
			{ID: "n", Box: model.Box{X: 400, Y: 400, W: 100, H: 30}, Geometry: "rect", Text: "予約"},
		},
		Lines: []model.Line{
			{Connects: [2]string{"a", "b"}, Arrow: [2]bool{false, true}, Ends: [2]model.Point{{X: 200, Y: 125}, {X: 700, Y: 125}}},
			{Ends: [2]model.Point{{X: 450, Y: 300}, {X: 450, Y: 126}}},
		},
	})
	for said, want := range map[string]int{"箱": 1, "名前 p1s3": 0} {
		ties, texts, _, wrong := v.answers("L1 p1s1 -> p1s2\nL2 p1s3 -- L1\np1s4「予約」 = " + said + "\n")
		if len(wrong) > 0 {
			t.Fatal(wrong)
		}
		if shapes, boxes := v.unnamed(ties, texts); len(shapes) != want || len(boxes) != want {
			t.Errorf("%s: shapes %q, boxes %q", said, shapes, boxes)
		}
		if want == 0 {
			_, undrawn := v.against("```mermaid\nflowchart TD\n  p1s1[申請] --> p1s3[予約]\n  p1s3 --> p1s2[記録]\n```\n", ties, texts)
			if len(undrawn) > 0 {
				t.Errorf("a line drawn by way of its paper is told missing: %q", undrawn)
			}
		}
	}
}

func TestAnArrowShapedShapeTiesWhatItRunsBetween(t *testing.T) {
	v := newView(&model.Page{Number: 1, Width: 300, Height: 100, Shapes: []model.Shape{
		{ID: "1", Box: model.Box{X: 0, Y: 0, W: 80, H: 40}, Text: "更新", Geometry: "rect"},
		{ID: "2", Box: model.Box{X: 90, Y: 10, W: 40, H: 20}, Geometry: "rightArrow"},
		{ID: "3", Box: model.Box{X: 140, Y: 0, W: 80, H: 40}, Text: "台帳", Geometry: "rect"}}})
	if sheet := v.sheetToAsk(); !strings.Contains(sheet, "p1s3「」 = ?  # 形 rightArrow / 近く") {
		t.Errorf("the recorded shape is not told: %s", sheet)
	}
	ties, texts, _, wrong := v.answers("p1s1「更新」 = 箱\np1s3「」 = 矢印 p1s2 <- p1s1\np1s2「台帳」 = 箱")
	if len(wrong) > 0 || len(ties) != 1 || ties[0].ends != [2]string{"p1s1", "p1s2"} || ties[0].key() != "p1s3" {
		t.Fatalf("ties %v, wrong %v", ties, wrong)
	}
	if _, undrawn := v.against("```mermaid\nflowchart LR\np1s1[\"更新\"]\np1s2[\"台帳\"]\n```", ties, texts); len(undrawn) != 1 {
		t.Errorf("an arrow left out is not told: %v", undrawn)
	}
	if off, undrawn := v.against("```mermaid\nflowchart LR\np1s1[\"更新\"] ==> p1s2[\"台帳\"]\n```", ties, texts); len(off)+len(undrawn) != 0 {
		t.Errorf("an arrow drawn is told: %v %v", off, undrawn)
	}
}

func TestAnEndOnANamedPictureIsSaidToLieInIt(t *testing.T) {
	v := newView(&model.Page{Number: 1, Width: 1000, Height: 800,
		Shapes: []model.Shape{
			{ID: "d", Box: model.Box{X: 100, Y: 100, W: 100, H: 120}, Kind: model.KindPicture, Image: "doc.png"},
			{ID: "o", Box: model.Box{X: 180, Y: 150, W: 10, H: 10}, Geometry: "ellipse"},
			{ID: "r", Box: model.Box{X: 500, Y: 151, W: 100, H: 50}, Geometry: "rect", Text: "受領"},
			{ID: "t", Box: model.Box{X: 100, Y: 225, W: 100, H: 20}, FrameOnly: true, Text: "死亡届"},
		},
		Lines: []model.Line{{Connects: [2]string{"o", "r"}, Arrow: [2]bool{false, true}, Ends: [2]model.Point{{X: 190, Y: 155}, {X: 500, Y: 155}}}},
	})
	ties, texts, unsure, wrong := v.answers("L1 p1s2 -> p1s3\np1s4「死亡届」 = 名前 p1s1\np1s1「」 = 箱\n")
	if len(wrong) > 0 {
		t.Fatalf("%q", wrong)
	}
	if got := v.extract(ties, texts, unsure); !strings.Contains(got, "L1: p1s2（文字なし。p1s1「死亡届」 の範囲の中にある） -> p1s3「受領」") {
		t.Errorf("got:\n%s", got)
	}
}

func TestALineIsDashedAsTheFileDrawsIt(t *testing.T) {
	v := newView(&model.Page{Number: 1, Width: 1000, Height: 800,
		Shapes: []model.Shape{
			{ID: "a", Box: model.Box{X: 0, Y: 0, W: 100, H: 50}, Geometry: "rect", Text: "受付"},
			{ID: "b", Box: model.Box{X: 300, Y: 0, W: 100, H: 50}, Geometry: "rect", Text: "検品"},
			{ID: "c", Box: model.Box{X: 600, Y: 0, W: 100, H: 50}, Geometry: "rect", Text: "出荷"},
		},
		Lines: []model.Line{
			{Connects: [2]string{"a", "b"}, Arrow: [2]bool{false, true}, Ends: [2]model.Point{{X: 100, Y: 25}, {X: 300, Y: 25}}},
			{Connects: [2]string{"b", "c"}, Arrow: [2]bool{false, true}, Dashed: true, Ends: [2]model.Point{{X: 400, Y: 25}, {X: 600, Y: 25}}},
		},
	})
	ties, texts, _, _ := v.answers("")
	for chart, wrong := range map[string]int{
		"p1s1 --> p1s2 -.-> p1s3":                  0,
		"p1s1 ==> p1s2\n  p1s2 -. \"はい\" .-> p1s3": 0,
		"p1s1 -.-> p1s2\n  p1s2 -.-> p1s3":         1,
		"p1s1 -.-> p1s2 --> p1s3":                  2,
	} {
		if off, _ := v.against("```mermaid\nflowchart TD\n  "+chart+"\n```\n", ties, texts); len(off) != wrong {
			t.Errorf("%s: %q", chart, off)
		}
	}
}
