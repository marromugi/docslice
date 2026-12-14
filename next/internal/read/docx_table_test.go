package read_test

import (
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
		if one[0].Rows[0][0] != "左の欄の一番目 左の欄の二番目" || len(two) != 1 || two[0].Rows[0][0] != "左の欄の三番目" || two[0].Rows[0][1] != "" {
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
	same(t, "page 2", pageOf(t, r, 2).Tables[0].Rows, [][]string{{"左の欄の二番目 同じ段落の字", "右の欄の二番目"}})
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
