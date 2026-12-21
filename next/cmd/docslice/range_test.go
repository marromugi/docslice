package main

import (
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

// Only the cells of a range are written, with every merged cell it cuts, and the mark says which.
func TestARangeIsWrittenAlone(t *testing.T) {
	v := sheetWithBoxes()
	if err := v.narrow("A3:D3"); err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string]string{"table": v.inDocument(shape{whole: true}), "short": v.inDocument(shape{bare: true}), "md": v.markdown(), "page": v.formPage()} {
		if strings.Contains(got, "申請書") || strings.Contains(got, "注記") || !strings.Contains(got, "番号") || !strings.Contains(got, "p1 A3:D3") {
			t.Errorf("%s:\n%s", name, got)
		}
		if bare := name == "short" || name == "md"; bare && strings.Contains(got, "data-") {
			t.Errorf("%s has addresses:\n%s", name, got)
		}
	}
	if err := v.narrow("C1:D1"); err != nil {
		t.Fatal(err)
	}
	if got := v.inDocument(shape{whole: true}); !strings.Contains(got, "p1 A1:D1") || !strings.Contains(got, "申請書") {
		t.Errorf("a merged cell is cut:\n%s", got)
	}
}

func TestMarkdownKeepsColumnsUnderMergedCells(t *testing.T) {
	look := func(cols, rows int, covered bool) *model.Look {
		return &model.Look{Cols: cols, Rows: rows, Covered: covered}
	}
	v := newView(&model.Page{Number: 1, Width: 960, Height: 540, Tables: []model.Table{{Box: model.Box{W: 900, H: 100},
		Rows:  [][]string{{"年次", "人口", ""}, {"", "男", "女"}, {"1", "2|3", "4"}},
		Looks: [][]*model.Look{{look(1, 2, false), look(2, 1, false), look(1, 1, true)}, {look(1, 1, true), look(1, 1, false), look(1, 1, false)}, {look(1, 1, false), look(1, 1, false), look(1, 1, false)}}}}})
	want := "| 年次 | 人口 |  |\n|---|---|---|\n|  | 男 | 女 |\n| 1 | 2\\|3 | 4 |\n"
	if got := v.markdown(); !strings.Contains(got, want) {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if got := v.markdown(); !strings.Contains(got, "「年次」2 行×1 列, 「人口」1 行×2 列") {
		t.Errorf("the merged cells are not told:\n%s", got)
	}
	if got := v.inDocument(shape{whole: true}); !strings.Contains(got, `<td rowspan="2">年次</td><td colspan="2">人口</td></tr>`) {
		t.Errorf("got\n%s", got)
	}
}

// The sheet of lines says its range, so what reads it back asks for no more than was asked.
func TestLinesOfARange(t *testing.T) {
	page := branch().page
	page.Lines[1].Box = model.Box{X: 125, Y: 150, W: 1, H: 150}
	page.Lines[0].Box = model.Box{X: 150, Y: 125, W: 150, H: 1}
	v := newView(page)
	if err := v.narrow("A3:C4"); err != nil {
		t.Fatal(err)
	}
	sheet := v.sheetToAsk()
	if strings.Contains(sheet, "\nL1 ") || !strings.Contains(sheet, "\nL2 ") || strings.Contains(sheet, "Yes") {
		t.Fatalf("not only what is in the range:\n%s", sheet)
	}
	head, _, _ := strings.Cut(sheet, "\n")
	ties, texts, _, wrong := newView(page).answers(head + "\nL2 p1s1 -> p1s6\np1s5「No」 = 条件 L2\np1s6「返却」 = 箱\n")
	if len(wrong) > 0 || len(ties) != 1 || len(texts) != 2 {
		t.Errorf("ties %v, texts %v, wrong %q", ties, texts, wrong)
	}
}

// The first row of a table read from a picture is read from it too.
func TestATableReadFromAPicture(t *testing.T) {
	v := newView(&model.Page{Number: 1, Width: 960, Height: 540, Shapes: []model.Shape{{Kind: model.KindPicture, Box: model.Box{X: 0, Y: 0, W: 900, H: 500}}}})
	r := judge("<!-- read-from-picture: p1 -->\n| 職員数 | 出勤 |\n|---|---|\n| 業務 | 休止 |\n", "", book{1, func(int) *model.Page { return v.page }}, []int{1}, []int{1}, nil)
	if len(r.places) > 0 || len(r.copied) > 0 || len(r.pictures) != 4 {
		t.Errorf("places %q, copied %q, pictures %q", r.places, r.copied, r.pictures)
	}
}

// What is read from a picture ends at the empty line after it, so a text that follows is held against the file again.
func TestAPictureMarkEndsAtAnEmptyLine(t *testing.T) {
	parts := passagesOf("<!-- read-from-picture: p1 -->\n\n| 職員数 |\n|---|\n| 休止 |\n\n無い言葉\n")
	if len(parts) != 3 || parts[1].kind != picture || parts[2].kind == picture || len(parts[2].marks) != 0 {
		t.Errorf("%+v", parts)
	}
}

// A box is one cell when rules close it and none is inside; what no rule closes stays as the file has it.
func TestEachRuledBoxIsOneCell(t *testing.T) {
	v := sheetWithBoxes()
	v.shapes = nil
	v.page.Cells.Text.Set(model.Cell{Row: 1, Col: 1}, "年")
	v.page.Cells.Text.Set(model.Cell{Row: 1, Col: 3}, "月")
	for k := 0; k <= 3; k++ {
		s := model.Sides{Top: "thin", Bottom: "thin"}
		if k == 0 {
			s.Left = "thin"
		}
		if k == 3 {
			s.Right = "thin"
		}
		v.page.Cells.Border.Set(model.Cell{Row: 1, Col: k}, s)
	}
	if err := v.narrow("A2:D2"); err != nil {
		t.Fatal(err)
	}
	if got := v.inDocument(shape{whole: true, bare: true}); strings.Contains(got, "年　月") {
		t.Errorf("joined unasked:\n%s", got)
	}
	v.boxed = true
	v.page.Cells.Looks.Set(model.Cell{Row: 1, Col: 0}, model.Look{Fill: "#FFFFCC"}) // a part of the box
	if got := v.inDocument(shape{whole: true, bare: true}); !strings.Contains(got, "1 つにまとめた枠: A2:D2") || !strings.Contains(got, "<tr><td>年　月</td></tr>") {
		t.Errorf("not one cell:\n%s", got)
	}
}

// A fill the Markdown table cannot hold is told by the cells it was on, an empty one too.
func TestMarkdownTellsTheColorsItLoses(t *testing.T) {
	v := sheetWithBoxes()
	c := v.page.Cells
	c.Looks.Set(model.Cell{Row: 2, Col: 1}, model.Look{Fill: "#FFCCFF"})
	c.Looks.Set(model.Cell{Row: 2, Col: 3}, model.Look{Fill: "#FFCCFF"})
	c.Looks.Set(model.Cell{Row: 2, Col: 0}, model.Look{Fill: "#FFC000", Color: "#FF0000"})
	got := v.markdown()
	if !strings.Contains(got, "色の付いていたセル: background:#FFC000;color:#FF0000 A3 / background:#FFCCFF B3, D3 -->") {
		t.Errorf("got\n%s", got)
	}
	if plain := sheetWithBoxes().markdown(); strings.Contains(plain, "色の付いていた") {
		t.Errorf("colors are told of a table without any:\n%s", plain)
	}
}

// A range of a sheet tells where the rows it cuts hold text outside it, so a table cut from its row names can be seen as cut.
func TestARangeTellsTheTextBesideItsRows(t *testing.T) {
	v := sheetWithBoxes()
	if err := v.narrow("B3:B3"); err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string]string{"table": v.inDocument(shape{whole: true, bare: true}), "md": v.markdown()} {
		if !strings.Contains(got, "この範囲の外にも文字のあるセルがある: 左 A3 -->") {
			t.Errorf("%s:\n%s", name, got)
		}
	}
	if err := v.narrow("A3:D3"); err != nil {
		t.Fatal(err)
	}
	if got := v.inDocument(shape{whole: true}); strings.Contains(got, "範囲の外にも") {
		t.Errorf("a range with nothing beside it tells of some:\n%s", got)
	}
	if got := sheetWithBoxes().inDocument(shape{whole: true}); strings.Contains(got, "範囲の外にも") {
		t.Errorf("a whole sheet tells of text beside it:\n%s", got)
	}
}
