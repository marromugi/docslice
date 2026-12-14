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
	notes := repack(t, func(_, text string) (string, string) { return "doc/main.xml", text }, map[string]string{"_rels/.rels": rel("officeDocument", "doc/main.xml"), "doc/media/image1.png": "a note's"})
	if got, ok, err := notes.Image("image1.png"); string(got) != "a note's" || !ok || err != nil {
		t.Errorf("a picture of another part: %q, %v, %v", got, ok, err)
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
