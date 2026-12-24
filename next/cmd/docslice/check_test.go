package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

// slide is two boxes tied by a line, a third the line to which the file ties at one end only, and a document beside the first.
func slide() book {
	box := func(x, y float64) model.Box { return model.Box{X: x, Y: y, W: 100, H: 50} }
	p := &model.Page{Number: 1, Width: 1200, Height: 600, Name: "1",
		Shapes: []model.Shape{
			{ID: "a", Box: box(0, 0), Text: "印影\n審査"},
			{ID: "b", Box: box(200, 10), Text: "受理"},
			{ID: "c", Box: box(400, 20), Text: "説明・返却"},
			{ID: "d", Box: box(600, 30), Text: "申請書"},
			{ID: "e", Box: box(800, 40)},
			{ID: "f", Box: box(1000, 50), Text: "No"},
		},
		Lines: []model.Line{
			{ID: "l1", Connects: [2]string{"a", "b"}, Arrow: [2]bool{false, true}},
			{ID: "l2", Connects: [2]string{"a", ""}, Arrow: [2]bool{false, true}},
			{ID: "l3", Connects: [2]string{"d", "a"}, Arrow: [2]bool{false, true}},
		},
	}
	return book{1, func(int) *model.Page { return p }}
}

const flow = "<!-- from: p1 -->\n```mermaid\nflowchart LR\n  p1s1[\"印影審査\"] --> p1s2[\"受理\"]\n  p1s1 -->|No| p1s3[\"説明・返却\"]\n```\n"
const papers = "\n| | |\n|---|---|\n| 印影審査 | 申請書 <!-- from: p1s1, p1s4 --> |\n"

func TestCheckSettlesOnlyWhatTheFileRecords(t *testing.T) {
	for _, c := range []struct {
		name, doc             string
		places, copied, lines int
		drawn                 int
	}{
		{"a chart and a row that hold every tied line", flow + papers, 0, 0, 0, 1},
		{"a tied line to a shape the chart leaves out", flow, 0, 0, 0, 1},
		{"a tied line left out between two boxes of the chart", strings.Replace(flow, "\n  p1s1 --", "\n  p1s4[\"申請書\"] --> p1s2\n  p1s1 --", 1), 0, 0, 1, 2},
		{"a tied line turned round", strings.Replace(flow, `p1s1["印影審査"] --> p1s2["受理"]`, `p1s2["受理"] --> p1s1["印影審査"]`, 1) + papers, 0, 0, 1, 1},
		{"a box under another name", strings.Replace(flow, "受理", "受付", 1) + papers, 0, 2, 0, 1},
		{"a box with no text, named by the writer", flow + papers + "```mermaid\nflowchart LR\n  p1s5[\"終わり\"]\n```\n", 0, 1, 0, 1},
		{"a shape that is not there", strings.Replace(flow, "p1s3", "p1s9", 1) + papers, 1, 0, 0, 0},
		{"a cell with a word of the writer's", flow + strings.Replace(papers, "申請書 <", "申請書を渡す <", 1), 0, 1, 0, 1},
		{"a cell from another shape", flow + papers + "| 受理 <!-- from: p1s1 --> |\n", 0, 1, 0, 1},
		{"the first row of a table in the writer's words", flow + strings.Replace(papers, "| | |", "| 工程 | |", 1), 0, 1, 0, 1},
		{"a sentence in the writer's words", flow + papers + "\n審査のあと受理する。<!-- from: p1s1, p1s2 -->\n", 0, 1, 0, 1},
		{"a heading in the writer's words", "# 審査の流れ\n", 0, 1, 0, 0},
		{"a number the writer gave", "# 1. 審査\n", 0, 1, 0, 0},
		{"a picture's words that are the writer's", flow + papers + "![流れの図](x.png)\n", 0, 1, 0, 1},
		{"a count of empty boxes", flow + papers + "| 空のマス×20 <!-- from: p1s1 --> |\n", 0, 1, 0, 1},
		{"a text from nowhere", "受理\n", 1, 0, 0, 0},
		{"a page that is not there", "<!-- from: p7 -->\n# 審査\n", 1, 0, 0, 0},
	} {
		r := judge(c.doc, c.doc, slide(), []int{1}, []int{1}, nil)
		got := [4]int{len(r.places), len(r.copied), len(r.lines), len(r.drawn)}
		if want := [4]int{c.places, c.copied, c.lines, c.drawn}; got != want {
			t.Errorf("%s: got %v, want %v\n%+v", c.name, got, want, r)
		}
	}
}

// A number drawn over a box may be written with it; one drawn elsewhere, or another number, may not.
func TestABoxMayWearWhatIsDrawnOverIt(t *testing.T) {
	p := &model.Page{Number: 1, Width: 600, Height: 600, Shapes: []model.Shape{
		{ID: "a", Box: model.Box{X: 10, Y: 100, W: 100, H: 50}, Text: "審査"},
		{ID: "b", Box: model.Box{X: 0, Y: 110, W: 20, H: 20}, Text: "1"},
		{ID: "c", Box: model.Box{X: 300, Y: 120, W: 20, H: 20}, Text: "2"},
	}}
	b := book{1, func(int) *model.Page { return p }}
	for says, want := range map[string]bool{"1 審査": true, "審査 1": true, "1<br>審査": true, "審査": true, "2 審査": false, "1 1 審査": false, "1": false, "11 審査": false} {
		doc := "```mermaid\nflowchart LR\n  p1s1[\"" + says + "\"]\n```\n<!-- from: p1 -->\n"
		if r := judge(doc, doc, b, []int{1}, []int{1}, nil); (len(r.copied) == 0) != want {
			t.Errorf("%s: %q", says, r.copied)
		}
	}
}

func TestForeign(t *testing.T) {
	sources := []line{plainLine("１．新規　　２．更新", true), plainLine("許可番号", true), plainLine("1.5%", true), plainLine("Sales report of May", true)}
	for text, want := range map[string]string{
		"新規 / 許可番号":     "",
		"1. 新規":         "",
		"許可":            "許可",
		"許可番号を書く":       "許可番号を書く",
		"15%":           "15%",
		"Sales of May":  "sales of may",
		"許可番号 2.更新":     "",
		"2.更新\n1.新規 追加": "追加",
	} {
		if got := strings.Join(foreign(text, sources), " "); got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}

func TestUnusedNamesThePlaceOfEachText(t *testing.T) {
	p := &model.Page{Number: 1, Width: 1200, Height: 600, Shapes: []model.Shape{
		{ID: "a", Box: model.Box{X: 0, Y: 0, W: 90, H: 50}, Text: "登録印鑑"},
		{ID: "b", Box: model.Box{X: 500, Y: 10, W: 90, H: 50}, Text: "登録印鑑"},
		{ID: "c", Box: model.Box{X: 800, Y: 20, W: 90, H: 50}, Text: "本人"},
	}}
	b := book{1, func(int) *model.Page { return p }}
	for _, c := range []struct {
		doc         string
		none, fewer string
	}{
		{"登録印鑑<!-- from: p1s1 -->\n本人<!-- from: p1s3 -->\n", "p1 F1（図形 p1s2）「登録印鑑」", ""},
		{"<!-- from: p1 -->\n登録印鑑\n\n本人\n", "", "p1「登録印鑑」 資料に 2、文書に 1: A1（図形 p1s1）、F1（図形 p1s2）"},
		{"<!-- from: p1 -->\n登録印鑑\n\n登録印鑑\n\n本人\n", "", ""},
	} {
		r := judge(c.doc, c.doc, b, []int{1}, []int{1}, nil)
		if none, fewer := strings.Join(r.none, "|"), strings.Join(r.fewer, "|"); none != c.none || fewer != c.fewer {
			t.Errorf("%q: got none %q fewer %q, want %q %q", c.doc, none, fewer, c.none, c.fewer)
		}
	}
}

func TestNumbersASpaceApartAreTwoNumbers(t *testing.T) {
	if got := foreign("2024 年度に試した", []line{plainLine("※2　2024 年度に試した", true)}); len(got) > 0 {
		t.Errorf("%q is taken for the file's own", got)
	}
}

func TestAChartReadFromAPictureIsNotHeldAgainstTheFile(t *testing.T) {
	parts := passagesOf("<!-- read-from-picture: p1 B7:K26 -->\n```mermaid\nflowchart LR\n  A[\"種まき\"] --> B[\"間引き\"]\n```\n\n後の文\n")
	if len(parts) != 3 || parts[0].kind != picture || parts[1].kind != picture || parts[2].kind != body || len(parts[2].marks) > 0 {
		t.Errorf("read as %+v", parts)
	}
}

func TestASignIsToldOfAndItsWordsAreHeld(t *testing.T) {
	source := []line{plainLine("検査 血液 尿", true)}
	if got := foreign("○血液", source); len(got) != 1 || got[0] != "○" {
		t.Errorf("foreign: %q", got)
	}
	if got := foreign("○血圧", source); len(got) != 2 {
		t.Errorf("foreign: %q", got)
	}
}

func TestWordsAPersonAskedForAreToldOfNotFailed(t *testing.T) {
	sent := map[string]bool{"p1 comment 2": true}
	for _, c := range []struct {
		name, doc             string
		places, copied, asked int
	}{
		{"a heading a comment asked for", "# 審査の流れ <!-- from: p1 comment 2 -->\n", 0, 0, 1},
		{"a sentence a comment asked for, beside its shapes", "審査のあと受理する。<!-- from: p1s1, comment 2 -->\n", 0, 0, 1},
		{"words of the file under a comment", "<!-- from: p1 comment 2 -->\n受理\n", 0, 0, 0},
		{"a comment not sent", "# 審査の流れ <!-- from: p1 comment 3 -->\n", 1, 1, 0},
		{"words beside a comment's, not marked with it", "<!-- from: p1 comment 2 -->\n受理\n\n審査のあと <!-- from: p1s2 -->\n", 0, 1, 0},
		{"two parts a comment asked for, then one it did not", "# 概要 <!-- from: p1 comment 2 -->\n\n# 補足 <!-- from: p1 comment 2 -->\n\n審査のあと <!-- from: p1s2 -->\n", 0, 1, 2},
		{"one comment not sent, named twice", "# 概要 <!-- from: p1 comment 3 -->\n\n# 補足 <!-- from: p1 comment 3 -->\n", 1, 2, 0},
		{"two comments not sent, and a shape not there", "# 概要 <!-- from: p1 comment 3, comment 4, s9 -->\n", 3, 1, 0},
		{"a box of a chart renamed as a comment asked", "<!-- from: p1, comment 2 -->\n```mermaid\nflowchart LR\n  p1s2[\"受付\"]\n```\n", 0, 0, 2},
		{"a box with no text named as a comment asked", "<!-- from: p1, comment 2 -->\n```mermaid\nflowchart LR\n  p1s5[\"終わり\"]\n```\n", 0, 0, 1},
		{"a box renamed, with the comment on the words after the chart", "<!-- from: p1 -->\n```mermaid\nflowchart LR\n  p1s2[\"受付\"]\n```\n<!-- from: p1 comment 2 -->\n# 補足\n", 0, 2, 1},
		{"a box renamed, with the comment on the words before the chart", "# 補足 <!-- from: p1 comment 2 -->\n<!-- from: p1 -->\n```mermaid\nflowchart LR\n  p1s2[\"受付\"]\n```\n", 0, 2, 1},
	} {
		r := judge(c.doc, c.doc, slide(), []int{1}, []int{1}, sent)
		got := [3]int{len(r.places), len(r.copied), len(r.asked)}
		if want := [3]int{c.places, c.copied, c.asked}; got != want {
			t.Errorf("%s: got %v, want %v\n%+v", c.name, got, want, r)
		}
	}
}

func TestOnlyAWholeMarkNamesAComment(t *testing.T) {
	r := judge("# 概要 <!-- from: xp1 comment 2 -->\n", "", slide(), []int{1}, []int{1}, map[string]bool{"xp1 comment 2": true})
	if len(r.places) != 1 || !strings.HasPrefix(r.places[0], "読めない書き方") {
		t.Errorf("places %q", r.places)
	}
}

func TestARenamedBoxNamesEachCommentOnce(t *testing.T) {
	doc := "<!-- from: p1, comment 2, comment 3 -->\n```mermaid\nflowchart LR\n  p1s2[\"受付\"] --> p1s3[\"返却\"]\n```\n"
	r := judge(doc, doc, slide(), []int{1}, []int{1}, map[string]bool{"p1 comment 2": true, "p1 comment 3": true})
	want := "図の p1s2「受付」 → その図形の文字は「受理」（p1 comment 2, p1 comment 3）"
	if !slices.Contains(r.asked, want) || len(r.copied) > 0 {
		t.Errorf("asked %q, copied %q", r.asked, r.copied)
	}
}

func TestWordsAPersonTypedAreNotHeldAgainstTheFile(t *testing.T) {
	doc := "郵送でも受け付ける\n\n<!-- from: p1s1 -->\n担当は総務課\n\n勝手な言葉\n"
	typed := []string{"郵送でも受け付ける", "**担当は総務課** <!-- from: p1s1 -->"}
	if r := judge(doc, "", slide(), []int{1}, []int{1}, nil); r.failed() != 3 {
		t.Errorf("with nothing typed, %d failures: %q %q", r.failed(), r.places, r.copied)
	}
	if r := judge(doc, "", slide(), []int{1}, []int{1}, nil, typed...); r.failed() != 1 || len(r.copied) != 1 || len(r.typed) != 2 {
		t.Errorf("copied %q, places %q, typed %q", r.copied, r.places, r.typed)
	}
}
