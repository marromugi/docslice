package read_test

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

func pars(texts ...string) string {
	var out strings.Builder
	for _, s := range texts {
		out.WriteString(par(run(s)))
	}
	return out.String()
}

func TestDocxRowGoesOnWhereOnlyOneOfItsCellsDoes(t *testing.T) {
	long := "右の欄は一頁目だけで終わる長い文章です"
	for what, right := range map[string]string{"a cell": pars(long), "a table in it": grid(row(cell(pars(long)))) + par()} {
		r := openDocx(t, grid(row(cell(pars("左の欄の一番目", "左の欄の二番目", "左の欄の三番目")), cell(right)))+pars("表の後にある段落"), drawnAs{
			{words: []model.BoxText{w("左の欄の一番目", 60, 700), w("左の欄の二番目", 60, 730), w(long, 260, 700)}}, lines("左の欄の三番目", "表の後にある段落")}, nil)
		one, two := pageOf(t, r, 1).Tables, pageOf(t, r, 2).Tables
		if one[0].Rows[0][0] != "左の欄の一番目\n左の欄の二番目" || len(two) != 1 || two[0].Rows[0][0] != "左の欄の三番目" || two[0].Rows[0][1] != "" {
			t.Errorf("%s: page 1 %+v, page 2 %+v", what, one, two)
		}
	}
}

func TestDocxHeaderIsDrawnAgainWhereTheLastRowGoesOn(t *testing.T) {
	head := `<w:tr><w:trPr><w:tblHeader/></w:trPr>` + cell(pars("項目の見出し")) + `</w:tr>`
	r := openDocx(t, grid(head, row(cell(pars("欄の一番目の段落", "欄の二番目の段落", "欄の三番目の段落")))), drawnAs{
		lines("項目の見出し", "欄の一番目の段落"), lines("項目の見出し", "欄の二番目の段落"), lines("項目の見出し", "欄の三番目の段落")}, nil)
	for n, want := range []string{"欄の一番目の段落", "欄の二番目の段落", "欄の三番目の段落"} {
		same(t, want, pageOf(t, r, n+1).Tables[0].Rows, [][]string{{"項目の見出し"}, {want}})
	}
}

func TestDocxRowNotFoundIsDoubtedOnlyWhereItMayBeOnAnotherPage(t *testing.T) {
	const lost = "見えない行の字"
	for what, c := range map[string]struct {
		body    string
		drawn   drawnAs
		page    int
		guessed bool
	}{
		"last, what follows on its page":    {grid(row(cell(pars("一行目の項目"))), row(cell(pars("二行目の項目"))), row(cell(pars(lost)))) + pars("表の後にある段落"), drawnAs{lines("一行目の項目"), lines("二行目の項目", "表の後にある段落")}, 2, false},
		"last, what follows on the next":    {grid(row(cell(pars("一行目の項目"))), row(cell(pars(lost)))) + pars("表の後にある段落"), drawnAs{lines("一行目の項目"), lines("表の後にある段落")}, 1, true},
		"last, nothing follows":             {grid(row(cell(pars("一行目の項目"))), row(cell(pars(lost)))), drawnAs{lines("一行目の項目"), {}}, 1, false},
		"first, what is before on its page": {pars("表の前にある段落") + grid(row(cell(pars(lost))), row(cell(pars("二行目の項目")))), drawnAs{lines("表の前にある段落", "二行目の項目")}, 1, false},
		"first, all on a later page":        {pars("最初の頁の段落", "表の前にある段落") + grid(row(cell(pars(lost))), row(cell(pars("二行目の項目")))), drawnAs{lines("最初の頁の段落"), lines("表の前にある段落", "二行目の項目")}, 2, false},
		"first, what is before on the last": {pars("表の前にある段落") + grid(row(cell(pars(lost))), row(cell(pars("二行目の項目")))), drawnAs{lines("表の前にある段落"), lines("二行目の項目")}, 2, true},
		"before an empty row":               {grid(row(cell(pars("一行目の項目"))), row(cell(pars(lost))), row(cell(par())), row(cell(pars("四行目の項目")))), drawnAs{lines("一行目の項目"), lines("四行目の項目")}, 1, true},
		"a paragraph of a row on two pages": {grid(row(cell(pars("欄の一番目の段落", "欄の二番目の段落", lost)))), drawnAs{lines("欄の一番目の段落"), lines("欄の二番目の段落")}, 1, true},
	} {
		r := openDocx(t, c.body, c.drawn, nil)
		for n := 1; n <= len(c.drawn); n++ {
			for _, table := range pageOf(t, r, n).Tables {
				if want := n == c.page && c.guessed; table.Guessed != want {
					t.Errorf("%s: page %d: guessed %v of %v", what, n, table.Guessed, table.Rows)
				}
			}
		}
	}
}

func TestDocxCellIsFoundInItsColumnAmongLinesOfTheNext(t *testing.T) {
	long, beside := "休みの日以外の申請が許容されていない項目で、休みの日以外が申請された場合", "申請された日が正しくありません。"
	r := openDocx(t, grid(row(cell(pars(long)), cell(pars(beside))), row(cell(pars("二行目の項目")), cell(pars("二行目の内容")))), drawnAs{{words: []model.BoxText{
		w("休みの日以外の申請が許容", 60, 135), w("されていない項目で、休", 60, 160), w("画面に出す言葉の例を並べた欄", 260, 50), w("※この規定では決めていないが", 260, 80), w("手引きの章番号と節番号", 460, 80), w("例を一つずつ下に示すこととする", 260, 105), w("章節項目番号", 460, 105), w("申請された日が正しくあり", 260, 135), w("ません。", 260, 160), w("みの日以外が申請された場", 60, 185), w("合", 60, 210),
		w("二行目の項目", 60, 240), w("二行目の内容", 260, 240)}}}, nil)
	got := pageOf(t, r, 1).Tables[0]
	same(t, "down", []float64{got.Box.Y, got.Box.Bottom()}, []float64{135, 256})
}

func TestDocxPageNumberWorkedOutOrWithoutAResult(t *testing.T) {
	code := func(inner ...string) string {
		out := `<w:r><w:fldChar w:fldCharType="begin"/></w:r>`
		for _, s := range inner {
			if !strings.HasPrefix(s, "<") {
				s = `<w:r><w:instrText>` + s + `</w:instrText></w:r>`
			}
			out += s
		}
		return out
	}
	end, result := `<w:r><w:fldChar w:fldCharType="end"/></w:r>`, `<w:r><w:fldChar w:fldCharType="separate"/></w:r>`+run("1")
	for what, foot := range map[string]string{
		"less one":      code(" = ", code("PAGE")+result+end, " - 1 ") + result + end,
		"no result":     code(" PAGE ") + end,
		"among letters": run("第") + code(" PAGE ") + end + run("頁"),
	} {
		words := []model.BoxText{w("最初の頁の本文", 50, 100), w("12", 300, 770)}
		if what == "among letters" {
			words = append(words[:1], w("第", 290, 770), words[1], w("頁", 320, 770))
		}
		r := openDocx(t, par(run("最初の頁の本文")), drawnAs{{words: words}}, map[string]string{"footer1": "ftr|" + par(foot)})
		same(t, what, pageOf(t, r, 1).PageNumberBoxes, []model.Box{box(300, 770, 20, 16)})
	}
}

func TestDocxPictureIsReadWhereverTheFileKeepsIt(t *testing.T) {
	rel := func(kind, target string) string {
		return `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rIdImage" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/` + kind + `" Target="` + target + `"/></Relationships>`
	}
	for _, kind := range []string{"footnotes", "endnotes"} {
		notes := repack(t, func(name, text string) (string, string) { return name, text }, map[string]string{"word/_rels/document.xml.rels": rel(kind, kind+".xml"),
			"word/" + kind + ".xml": `<w:notes` + docxSpaces + `/>`, "word/_rels/" + kind + ".xml.rels": rel("image", "/media/image1.png"), "media/image1.png": "a note's"})
		if got, ok, err := notes.Image("image1.png"); string(got) != "a note's" || !ok || err != nil {
			t.Errorf("a picture of the %s: %q, %v, %v", kind, got, ok, err)
		}
	}
	for main, c := range map[string][3]string{
		"document.xml": {"_rels/document.xml.rels", "media/image1.png", "media/image1.png"}, "doc/main.xml": {"doc/_rels/main.xml.rels", "media/image1.png", "doc/media/image1.png"},
		"word/document.xml": {"word/_rels/document.xml.rels", "/media/image1.png", "media/image1.png"},
	} {
		r := repack(t, func(_, text string) (string, string) { return main, text }, map[string]string{"_rels/.rels": rel("officeDocument", main), c[0]: rel("image", c[1]), c[2]: "the bytes"})
		if got, ok, err := r.Image("image1.png"); string(got) != "the bytes" || !ok || err != nil {
			t.Errorf("%s: %q, %v, %v", main, got, ok, err)
		}
	}
}

func TestDocxDrawingAfterABreakInItsParagraphIsOnTheNextPage(t *testing.T) {
	r := openDocx(t, pars("最初の頁の段落")+par(pageBreak, inline(50, 20, ellipse))+par(inline(50, 20, ellipse), pageBreak)+pars("最後の頁の見出し"), drawnAs{lines("最初の頁の段落"), {}, lines("最後の頁の見出し")}, nil)
	same(t, "shapes", []int{len(pageOf(t, r, 1).Shapes), len(pageOf(t, r, 2).Shapes), len(pageOf(t, r, 3).Shapes)}, []int{0, 2, 0})
}

func TestDocxTallDrawingInALineStaysOnThePage(t *testing.T) {
	r := openDocx(t, pars("図の前にある段落")+par(inline(300, 700, ellipse))+pars("図の後にある段落"), drawnAs{lines("図の前にある段落", "図の後にある段落")}, nil)
	same(t, "top", pageOf(t, r, 1).Shapes[0].Box.Y, 0.0)
}

func TestDocxCellBrokenOverLinesIsNotTakenForTheSameTextOfAnotherPage(t *testing.T) {
	const label, long, other = "受付番号", "届出の時に窓口で付ける番号で、年ごとに一から数える", "二つ目の表で使う番号で、月ごとに一から数える"
	two := func(a, b string) string { return row(cell(pars(a)), cell(pars(b))) }
	before := drawnAs{{words: []model.BoxText{w("表の前にある段落", 50, 600), w("受付", 60, 700), w("届出の時に窓口で付ける番号で、", 260, 700), w("番号", 60, 720), w("年ごとに一から数える", 260, 720)}},
		{words: []model.BoxText{w(label, 60, 50), w(other, 260, 50)}}}
	r := openDocx(t, pars("表の前にある段落")+grid(two(label, long), two(label, other)), before, nil)
	same(t, "the next page has the row", pageOf(t, r, 1).Tables[0].Rows, [][]string{{label, long}})
	same(t, "page 2", pageOf(t, r, 2).Tables[0].Rows, [][]string{{label, other}})
	r = openDocx(t, pars("表の前にある段落")+grid(two(label, long))+pars(label, "後の頁にある段落"), drawnAs{before[0], lines(label, "後の頁にある段落")}, nil)
	same(t, "the next page has a paragraph", pageOf(t, r, 1).Tables[0].Rows, [][]string{{label, long}})
	same(t, "page 2", len(pageOf(t, r, 2).Tables), 0)
	same(t, "its paragraphs", paraTexts(pageOf(t, r, 2)), []string{label, "後の頁にある段落"})

	r = openDocx(t, grid(two(label, other), two(long, label), two("最後の行の左の文字", "最後の行の右の文字")), drawnAs{{words: []model.BoxText{w(label, 60, 50), w(other, 260, 50), w(label, 60, 400)}},
		{words: []model.BoxText{w("届出の時に窓口で付ける番号で、", 60, 50), w("受付", 260, 50), w("年ごとに一から数える", 60, 70), w("番号", 260, 70), w("最後の行の左の文字", 60, 120), w("最後の行の右の文字", 260, 120)}}}, nil)
	same(t, "the page before", pageOf(t, r, 1).Tables[0].Rows, [][]string{{label, other}})
	same(t, "its own page", pageOf(t, r, 2).Tables[0].Rows, [][]string{{long, label}, {"最後の行の左の文字", "最後の行の右の文字"}})
}

func TestDocxWhatFollowsARowIsPlacedFromWhereItEnds(t *testing.T) {
	crossing := grid(row(cell(pars("左の欄の一番目", "左の欄の二番目", "左の欄の三番目")), cell(pars("右の欄は一頁目だけで終わる長い文章です"))))
	one := sheet{words: []model.BoxText{w("左の欄の一番目", 60, 700), w("左の欄の二番目", 60, 730), w("右の欄は一頁目だけで終わる長い文章です", 260, 700)}}
	r := openDocx(t, crossing+pars("見えない段落の字", "後の頁にある段落"), drawnAs{one, lines("左の欄の三番目", "後の頁にある段落")}, nil)
	same(t, "a paragraph", paraTexts(pageOf(t, r, 2)), []string{"見えない段落の字", "後の頁にある段落"})
	r = openDocx(t, crossing+par(inline(50, 20, ellipse))+par(pageBreak, run("最後の頁の見出し")), drawnAs{one, lines("左の欄の三番目"), lines("最後の頁の見出し")}, nil)
	same(t, "a drawing", []int{len(pageOf(t, r, 1).Shapes), len(pageOf(t, r, 2).Shapes)}, []int{0, 1})
	r = openDocx(t, crossing+par()+grid(row(cell(pars("見えない行の字"))), row(cell(pars("次の表の二行目"))))+pars("後の頁にある段落"), drawnAs{one, lines("左の欄の三番目", "次の表の二行目", "後の頁にある段落")}, nil)
	for _, table := range pageOf(t, r, 2).Tables {
		same(t, "a table", table.Guessed, false)
	}
}

func TestDocxFloatingDrawingAfterABreakInItsParagraphIsOnTheNextPage(t *testing.T) {
	float := anchored("column", "<wp:posOffset>0</wp:posOffset>", "paragraph", "<wp:posOffset>0</wp:posOffset>", ellipse)
	r := openDocx(t, pars("最初の頁の段落")+par(pageBreak, float, pageBreak)+pars("最後の頁の見出し"), drawnAs{lines("最初の頁の段落"), {}, lines("最後の頁の見出し")}, nil)
	same(t, "shapes", []int{len(pageOf(t, r, 1).Shapes), len(pageOf(t, r, 2).Shapes), len(pageOf(t, r, 3).Shapes)}, []int{0, 1, 0})
}

func TestDocxCellGivesBackTheWordItTookFromTheOneBesideIt(t *testing.T) {
	label, long := "Registration number of the office", "The number the counter gives when a notice is handed in, counted from one each year, and written on the copy the person takes home that day."
	p1 := sheet{words: []model.BoxText{w("Text", 50, 50), w("before", 78, 50), w("the", 120, 50), w("table", 143, 50)}}
	for i, line := range [][2]string{{"Registration", "The number the counter gives when a notice is"}, {"number of", "handed in, counted from one each year, and written"}, {"the office", "on the copy the person takes home that day."}} {
		for c, x := range []float64{57, 144} {
			for _, word := range strings.Fields(line[c]) {
				width := 6 * float64(len(word))
				p1.words = append(p1.words, model.BoxText{Text: word, Box: model.Box{X: x, Y: float64(68 + 18*i), W: width, H: 15}})
				x += width + 3
			}
		}
	}
	wide := `<w:tbl><w:tblGrid><w:gridCol w:w="1300"/><w:gridCol w:w="5000"/></w:tblGrid>` + row(cell(pars(label)), cell(pars(long))) + `</w:tbl>`
	r := openDocx(t, pars("Text before the table")+wide+pars(label, "How the number is written is told here."), drawnAs{p1, lines(label, "How the number is written is told here.")}, nil)
	same(t, "page 1", pageOf(t, r, 1).Tables[0].Rows, [][]string{{label, long}})
	same(t, "page 2", len(pageOf(t, r, 2).Tables), 0)
	same(t, "paragraphs", paraTexts(pageOf(t, r, 2)), []string{label, "How the number is written is told here."})
}

func TestDocxTextARowHasOnBothItsPagesStaysOnBoth(t *testing.T) {
	r := openDocx(t, grid(row(cell(pars("同じ段落の字", "左の欄の二番目", "同じ段落の字")), cell(pars("右の欄の一番目", "右の欄の二番目")))), drawnAs{
		{words: []model.BoxText{w("同じ段落の字", 60, 700), w("右の欄の一番目", 260, 700)}}, {words: []model.BoxText{w("左の欄の二番目", 60, 50), w("同じ段落の字", 60, 80), w("右の欄の二番目", 260, 50)}}}, nil)
	same(t, "page 1", pageOf(t, r, 1).Tables[0].Rows, [][]string{{"同じ段落の字", "右の欄の一番目"}})
	same(t, "page 2", pageOf(t, r, 2).Tables[0].Rows, [][]string{{"左の欄の二番目\n同じ段落の字", "右の欄の二番目"}})
}

func TestDocxCellIsNotTakenForTextWithMoreInIt(t *testing.T) {
	const label = "受付番号"
	for what, words := range map[string][]model.BoxText{
		"more in its words": {w("受付", 60, 730), w("ここに書くのは、その日に受け取った届の数だけとする。", 260, 730), w("番号の欄", 60, 750)}, "less in its words": {w("受付番", 60, 730)},
	} {
		r := openDocx(t, grid(row(cell(pars("左の欄の一番目の段落", label)), cell(pars("右の欄の一番目の段落", "右の欄の二番目の段落")))), drawnAs{
			{words: append([]model.BoxText{w("左の欄の一番目の段落", 60, 700), w("右の欄の一番目の段落", 260, 700)}, words...)}, {words: []model.BoxText{w(label, 60, 50), w("右の欄の二番目の段落", 260, 50)}}}, nil)
		same(t, what, pageOf(t, r, 2).Tables[0].Rows, [][]string{{label, "右の欄の二番目の段落"}})
	}
}

func TestDocxShortTextAfterARowIsLookedForWhereTheRowEnds(t *testing.T) {
	const short = "別記"
	r := openDocx(t, grid(row(cell(pars("左の欄の一番目の段落", "左の欄の二番目の段落")), cell(pars("右の欄は最初の頁だけで終わる長い文章です"))))+pars(short, "後の頁にある段落の文章"), drawnAs{
		{words: []model.BoxText{w("左の欄の一番目の段落", 60, 600), w("右の欄は最初の頁だけで終わる長い文章です", 260, 600), w(short, 60, 700)}},
		lines("左の欄の二番目の段落", short, "後の頁にある段落の文章")}, nil)
	same(t, "page 2", paraTexts(pageOf(t, r, 2)), []string{short, "後の頁にある段落の文章"})
	same(t, "page 1", len(pageOf(t, r, 1).Paragraphs), 0)
}

func TestDocxWrappedLabelBesideLessTextIsNotTakenForTheSameTextOfTheNextPage(t *testing.T) {
	const before, label, after = "表の前にある段落", "受付番号", "後の頁にある段落"
	form := func(a, b string) string { return row(cell(pars(a)), cell(pars(b))) }
	first := sheet{words: []model.BoxText{w(before, 50, 600), w("受付", 60, 700), w("あり", 260, 700), w("番号", 60, 720)}}

	r := openDocx(t, pars(before)+grid(form(label, "あり"))+pars(label, after), drawnAs{first, lines(label, after)}, nil)
	same(t, "before a heading", pageOf(t, r, 1).Tables[0].Rows, [][]string{{label, "あり"}})
	same(t, "the heading's page", len(pageOf(t, r, 2).Tables), 0)
	same(t, "the heading", paraTexts(pageOf(t, r, 2)), []string{label, after})

	r = openDocx(t, pars(before)+grid(form(label, "あり"))+par()+grid(form(label, "あり"), form("氏名の欄", "なし"))+pars(after), drawnAs{first,
		{words: []model.BoxText{w(label, 60, 50), w("あり", 260, 50), w("氏名の欄", 60, 80), w("なし", 260, 80), w(after, 50, 200)}}}, nil)
	same(t, "before the same form", pageOf(t, r, 1).Tables[0].Rows, [][]string{{label, "あり"}})
	same(t, "the same form's page", len(pageOf(t, r, 2).Tables), 1)
	same(t, "the same form", pageOf(t, r, 2).Tables[0].Rows, [][]string{{label, "あり"}, {"氏名の欄", "なし"}})
}

func TestDocxCellThatSaysWhatItsHeaderDoesIsNotTakenForIt(t *testing.T) {
	head := `<w:tr><w:trPr><w:tblHeader/></w:trPr>` + cell(pars("項目")) + cell(pars("備考")) + `</w:tr>`
	page := func(words ...model.BoxText) sheet {
		return sheet{words: append([]model.BoxText{w("項目", 60, 50), w("備考", 260, 50)}, words...)}
	}
	r := openDocx(t, grid(head, row(cell(pars("左の欄の一番目の段落", "左の欄の二番目の段落", "左の欄の三番目の段落")), cell(pars("備考")))), drawnAs{
		page(w("左の欄の一番目の段落", 60, 700)), page(w("左の欄の二番目の段落", 60, 80)), page(w("左の欄の三番目の段落", 60, 80), w("備考", 260, 80))}, nil)
	same(t, "page 2", pageOf(t, r, 2).Tables[0].Rows, [][]string{{"項目", "備考"}, {"左の欄の二番目の段落", ""}})
	same(t, "page 3", pageOf(t, r, 3).Tables[0].Rows, [][]string{{"項目", "備考"}, {"左の欄の三番目の段落", "備考"}})
}

func TestDocxTableBeginsWhereItsIndentedLinesDoNot(t *testing.T) {
	one, two := "(1)申請した人の氏名を台帳に書き写して渡す", "(5)窓口の担当者がそれを見て確かめておく"
	for what, words := range map[string][]model.BoxText{
		"the first line is further in": {w("(1)申請した人の氏名", 80, 50), w("(5)窓口の担当者が", 280, 50), w("を台帳に書き写して渡す", 60, 70), w("それを見て確かめておく", 260, 70)},
		"the others are further in": {w("(1)申請した人の", 60, 50), w("氏名を台帳に書", 90, 70), w("き写して渡す", 90, 90),
			w("(5)窓口の担当者", 260, 50), w("がそれを見て確", 290, 70), w("かめておく", 290, 90)},
	} {
		r := openDocx(t, grid(row(cell(pars(one)), cell(pars(two)))), drawnAs{{words: words}}, nil)
		same(t, what, math.Round(pageOf(t, r, 1).Tables[0].Box.X), 53.0)
	}
}

func TestDocxCellsWithTheSameWordsBreakOverAPageEachInItsColumn(t *testing.T) {
	const text = "除票の記載事項及び統合欄に誤記のある旨"
	r := openDocx(t, grid(row(cell(pars("記載内容")), cell(pars("事象"))), row(cell(pars(text)), cell(pars(text)))), drawnAs{
		{words: []model.BoxText{w("記載内容", 60, 670), w("事象", 260, 670), w("除票の記載事項及び", 60, 700), w("除票の記載事項及び統合欄に", 260, 700)}},
		{words: []model.BoxText{w("統合欄に誤記のある旨", 60, 50), w("誤記のある旨", 260, 50)}}}, nil)
	same(t, "page 1", pageOf(t, r, 1).Tables[0].Rows, [][]string{{"記載内容", "事象"}, {"除票の記載事項及び", "除票の記載事項及び統合欄に"}})
	same(t, "page 2", pageOf(t, r, 2).Tables[0].Rows, [][]string{{"統合欄に誤記のある旨", "誤記のある旨"}})
}

func TestDocxTablesOverEachOtherAreDoubted(t *testing.T) {
	two := func(ys ...float64) (a, b, inner bool) {
		texts := []string{"一つ目の表の最初の行", "一つ目の表の最後の行", "二つ目の表にある行", "表の中にある表の行", "中の表の後にある段落"}
		var s sheet
		for i, y := range ys {
			s.words = append(s.words, w(texts[i], 60, y))
		}
		slices.SortFunc(s.words, func(a, b model.BoxText) int { return cmp.Compare(a.Box.Y, b.Box.Y) })
		r := openDocx(t, grid(row(cell(pars(texts[0]))), row(cell(pars(texts[1]))))+par()+grid(row(cell(pars(texts[2])+grid(row(cell(pars(texts[3]))))+pars(texts[4])))), drawnAs{s}, nil)
		tables := pageOf(t, r, 1).Tables
		same(t, "tables", len(tables), 3)
		for _, table := range tables {
			switch table.Rows[0][0] {
			case texts[0]:
				a = table.Guessed
			case texts[3]:
				inner = table.Guessed
			default:
				b = table.Guessed
			}
		}
		return a, b, inner
	}
	a, b, inner := two(50, 80, 140, 170, 200)
	same(t, "one below the other", []bool{a, b, inner}, []bool{false, false, false})
	a, b, _ = two(50, 140, 80, 95, 110)
	same(t, "one over the other", []bool{a, b}, []bool{true, true})
}

func TestDocxRowsWithWrappedLabelsStayOnTheirPages(t *testing.T) {
	const label, after = "受付番号", "後の頁にある段落"
	words := func(words ...model.BoxText) sheet { return sheet{words: words} }
	form := func(cells ...string) string { return row(cell(cells[0]), cell(cells[1])) }
	for _, c := range []struct {
		what  string
		body  string
		drawn drawnAs
		want  [][][]string // the rows of the one table on each page; nil for no table
	}{
		{"a label alone in its row", pars("表の前にある段落") + grid(form(pars(label), par())) + pars(label, after),
			drawnAs{words(w("表の前にある段落", 50, 600), w("受付", 60, 700), w("※", 200, 705), w("番号", 60, 720)), lines(label, after)},
			[][][]string{{{label, ""}}, nil}},
		{"the same row on the next page", grid(form(pars(label), pars("あり")), form(pars(label), pars("あり"))),
			drawnAs{words(w(label, 60, 700), w("あり", 260, 700)), words(w(label, 60, 50), w("あり", 260, 50))},
			[][][]string{{{label, "あり"}}, {{label, "あり"}}}},
		{"the same row wrapped on both pages", grid(form(pars(label), pars("あり")), form(pars(label), pars("あり"))) + pars(after),
			drawnAs{words(w("受付", 60, 700), w("あり", 260, 700), w("番号", 60, 720)), words(w("受付", 60, 50), w("あり", 260, 50), w("番号", 60, 70), w(after, 50, 100))},
			[][][]string{{{label, "あり"}}, {{label, "あり"}}}},
		{"the label last in its cell", grid(form(pars("左の欄の一番目の段落", label), pars("右の欄の一番目の段落", "右の欄の二番目の段落"))) + pars(label, after),
			drawnAs{words(w("左の欄の一番目の段落", 60, 700), w("右の欄の一番目の段落", 260, 700), w("受付", 60, 720), w("右の欄の二番目の段落", 260, 720), w("番号", 60, 740)), lines(label, after)},
			[][][]string{{{"左の欄の一番目の段落\n" + label, "右の欄の一番目の段落\n右の欄の二番目の段落"}}, nil}},
		{"a label after a row that crosses pages", grid(form(pars("左の欄の一番目の段落", "左の欄の二番目の段落"), par()), form(pars(label), par())) + pars(label, after),
			drawnAs{words(w("左の欄の一番目の段落", 60, 700)), words(w("左の欄の二番目の段落", 60, 50), w("受付", 60, 80), w("※", 200, 85), w("番号", 60, 100)), lines(label, after)},
			[][][]string{{{"左の欄の一番目の段落", ""}}, {{"左の欄の二番目の段落", ""}, {label, ""}}, nil}},
		{"a label broken over the pages", grid(form(pars("届出の受付番号"), pars("あり なし"))) + pars("届出の受付番号", after),
			drawnAs{words(w("届出の", 60, 700), w("あり", 260, 700)), words(w("受付番号", 60, 50), w("なし", 260, 50), w("届出の受付番号", 50, 100), w(after, 50, 130))},
			[][][]string{{{"届出の", "あり"}}, {{"受付番号", "なし"}}}},
		{"other text as long as the label", grid(form(pars("左の欄の一番目の段落", label), pars("右の欄の一番目の段落", "右の欄の二番目の段落"))) + pars(after),
			drawnAs{words(w("左の欄の一番目の段落", 60, 700), w("右の欄の一番目の段落", 260, 700), w("受付番地", 60, 720)), words(w(label, 60, 50), w("右の欄の二番目の段落", 260, 50), w(after, 50, 80))},
			[][][]string{{{"左の欄の一番目の段落", "右の欄の一番目の段落"}}, {{label, "右の欄の二番目の段落"}}}},
	} {
		t.Run(c.what, func(t *testing.T) {
			r := openDocx(t, c.body, c.drawn, nil)
			for i, want := range c.want {
				var got [][]string
				for _, table := range pageOf(t, r, i+1).Tables {
					got = append(got, table.Rows...)
				}
				same(t, strconv.Itoa(i+1), got, want)
			}
		})
	}
}

func TestDocxRowBeginsWhereMostOfItStands(t *testing.T) {
	const town = "住所"
	one, two, three := "氏名と生年月日が異なる者", "再転入の入力時に番号を見る", "転居届に印字をしない場合"
	r := openDocx(t, grid(row(cell(pars(one)), cell(pars(town))), row(cell(pars(one)), cell(pars(town))), row(cell(pars(two)), cell(pars(town))))+pars(three), drawnAs{
		{words: []model.BoxText{w("氏名と生年月", 60, 600), w(town, 260, 600), w("日が異なる者", 60, 620), w("氏名と生年月日", 60, 640), w(town, 260, 640)}},
		{words: []model.BoxText{w("が異なる者", 60, 50), w("再転入の入力時に", 60, 70), w(town, 260, 70), w("番号を見る", 60, 90), w(three, 50, 130)}}}, nil)
	same(t, "page 1", pageOf(t, r, 1).Tables[0].Rows, [][]string{{one, town}, {"氏名と生年月日", town}})
	same(t, "page 2", pageOf(t, r, 2).Tables[0].Rows, [][]string{{"が異なる者", ""}, {two, town}})
}

func TestDocxCellGoesOnToTheNextPageAboveTheSameText(t *testing.T) {
	const town, house = "○○市△△町", "□□□マンション"
	address := cell(par(run(town + "　" + house)))
	first, second := "届書の標準様式に定めたとおりに、届出をする人の欄は番地と棟の間を改行とする。", "ただし、ほかの様式で郵便の番号を番地に付けて書く場合はその様式の「書き方の決まりなど」にそのことを書いておく。"
	form := `<w:tbl><w:tblGrid><w:gridCol w:w="1555"/><w:gridCol w:w="2126"/><w:gridCol w:w="1904"/><w:gridCol w:w="3482"/></w:tblGrid>` +
		row(cell(pars("住所", "（宛名）")), cell(pars("住所＋改行＋方書")), address, cell(pars(first, second))) +
		row(cell(pars("住所", "（宛名以外）")), cell(pars("住所＋全角スペース＋方書")), address, cell(par())) + `</w:tbl>`
	r := openDocx(t, pars("前の頁にある段落の文章")+form, drawnAs{
		{words: []model.BoxText{w("前の頁にある段落の文章", 95, 900), w("住所", 102, 979), w("住所＋改行＋方書", 206, 979), w(town, 348, 979),
			w("62", 386, 1020), w("/", 410, 1020), w("1042", 423, 1020), w("届書の標準様式に定めたとおり", 475, 979)}},
		{words: []model.BoxText{w("（宛名）", 102, 134), w("□□□マンショ", 348, 120), w("に、届出をする人の欄は番地と", 475, 120), w("ン", 348, 148), w("棟の間を改行とする。", 475, 148),
			w("ただし、ほかの様式で郵便の番", 475, 176), w("住所", 102, 218), w("住所＋全角スペー", 206, 218), w("（宛名以外）", 102, 246), w("ス＋方書", 206, 246),
			w(town, 348, 204), w("号を番地に付けて書く場合はそ", 475, 204), w("□□□マンショ", 348, 232), w("の様式の「書き方の決まりなど", 475, 232), w("ン", 348, 260), w("」にそのことを書いておく。", 475, 260)}}}, nil)
	same(t, "page 1", pageOf(t, r, 1).Tables[0].Rows, [][]string{{"住所", "住所＋改行＋方書", town, "届書の標準様式に定めたとおり"}})
	same(t, "page 2", pageOf(t, r, 2).Tables[0].Rows, [][]string{{"（宛名）", "", house, "に、届出をする人の欄は番地と棟の間を改行とする。\n" + second}, {"住所\n（宛名以外）", "住所＋全角スペース＋方書", town + "　" + house, ""}})
}

func TestDocxLabelBeginsOnThePageBeforeWithAFewOfItsCharacters(t *testing.T) {
	const label = "提出先の窓口の名称と担当者の氏名"
	left, right := "届出書を受け付けた窓口の名称を、略さずに書くこと。担当", "者の氏名は、受付の時に記入した者の氏名とする。"
	r := openDocx(t, pars("前の頁にある段落の文章")+grid(row(cell(pars(label)), cell(pars(left+right)))), drawnAs{
		{words: []model.BoxText{w("前の頁にある段落の文章", 50, 700), w("提出先の窓口", 60, 730), w(left, 260, 730)}},
		{words: []model.BoxText{w("の名称と担当", 60, 50), w(right, 260, 50), w("者の氏名", 60, 70)}}}, nil)
	same(t, "page 1", pageOf(t, r, 1).Tables[0].Rows, [][]string{{"提出先の窓口", left}})
	same(t, "page 2", pageOf(t, r, 2).Tables[0].Rows, [][]string{{"の名称と担当者の氏名", right}})
}

func TestDocxTableIsDoubtedForWhatItDoesNotAccountFor(t *testing.T) {
	const a, b, c = "左の欄に書いた一つ目の文章", "右の欄に書いた一つ目の文章", "左の欄に書いた二つ目の文章"
	rows := [][2]string{{a, b}, {c, ""}}
	for _, tc := range []struct {
		what  string
		extra []model.BoxText
		last  model.BoxText
		want  bool
	}{
		{"all of it found", nil, w(c, 60, 110), false},
		{"a cell half found", nil, w("左の欄に書いた二つ", 60, 110), true},
		{"a piece of a cell nothing was found in", []model.BoxText{w("二つ目", 60, 80)}, w(c, 60, 110), true},
		{"an automatic number", []model.BoxText{w("12", 60, 80)}, w(c, 60, 110), false},
		{"the same piece in another column", []model.BoxText{w("二つ目", 260, 80)}, w(c, 60, 110), false},
		{"the same piece below the table", []model.BoxText{w("二つ目", 60, 300)}, w(c, 60, 110), false},
	} {
		words := append([]model.BoxText{w(a, 60, 50), w(b, 260, 50)}, append(tc.extra, tc.last)...)
		r := openDocx(t, grid(row(cell(pars(rows[0][0])), cell(pars(rows[0][1]))), row(cell(pars(rows[1][0])), cell(par()))), drawnAs{{words: words}}, nil)
		same(t, tc.what, pageOf(t, r, 1).Tables[0].Guessed, tc.want)
	}
}

func TestDocxBlankTableDoesNotMakeTheOneThereDoubted(t *testing.T) {
	blank := grid(strings.Repeat(row(cell(par()), cell(par())), 5))
	r := openDocx(t, blank+grid(row(cell(pars("左の欄に書いた文章")), cell(pars("右の欄に書いた文章")))), drawnAs{{words: []model.BoxText{w("左の欄に書いた文章", 60, 100), w("右の欄に書いた文章", 260, 100)}}}, nil)
	tables := pageOf(t, r, 1).Tables
	same(t, "doubted", []bool{tables[0].Guessed, tables[1].Guessed}, []bool{true, false})
}
