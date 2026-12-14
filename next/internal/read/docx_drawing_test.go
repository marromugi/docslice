package read_test

import (
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

// ids returns the ids of the shapes and then of the lines of a page.
func ids(pg *model.Page) []string {
	out := []string{}
	for _, s := range pg.Shapes {
		out = append(out, s.ID)
	}
	for _, l := range pg.Lines {
		out = append(out, l.ID)
	}
	return out
}

// member is a shape of a group, at x and 100 wide.
func member(id, attrs, x, spPr, rest string) string {
	return `<wps:wsp><wps:cNvPr id="` + id + `" name="m"` + attrs + `/><wps:spPr><a:xfrm><a:off x="` + x + `" y="0"/><a:ext cx="952500" cy="476250"/></a:xfrm>` + spPr + `</wps:spPr>` + rest + `</wps:wsp>`
}

// groupOf is a group twice as wide as its members' own measure.
func groupOf(members ...string) string {
	return `<wpg:wgp><wpg:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="3810000" cy="476250"/><a:chOff x="0" y="0"/><a:chExt cx="1905000" cy="476250"/></a:xfrm></wpg:grpSpPr>` + strings.Join(members, "") + `</wpg:wgp>`
}

func TestDocxWhatIsHiddenOrBrokenIsSkippedAndTheRestIsRead(t *testing.T) {
	rect := `<a:prstGeom prst="rect"/>`
	one := func(attrs, extent, id string) string {
		return `<w:r><w:drawing><wp:inline>` + extent + `<wp:docPr id="` + id + `" name="x"` + attrs + `/><a:graphic><a:graphicData>` + ellipse + `</a:graphicData></a:graphic></wp:inline></w:drawing></w:r>`
	}
	size := `<wp:extent cx="952500" cy="476250"/>`
	r := openDocx(t, par(run("図を留めた段落の字"), one(` hidden="1"`, size, "1"), one(` hidden="true"`, size, "2"), one("", "", "3"), one("", size, "4"), one(` hidden="0"`, size, "5")), drawnAs{lines("図を留めた段落の字")}, nil)
	same(t, "drawings", ids(pageOf(t, r, 1)), []string{"4", "5"})

	noXfrm := `<wps:wsp><wps:cNvPr id="3" name="m"/><wps:spPr/></wps:wsp>`
	inner := func(id, attrs, xfrm string) string {
		return `<wpg:grpSp><wpg:cNvPr id="` + id + `" name="g"` + attrs + `/><wpg:grpSpPr>` + xfrm + `</wpg:grpSpPr>` + member(id+"0", "", "0", rect, "") + `</wpg:grpSp>`
	}
	whole := `<a:xfrm><a:off x="0" y="0"/><a:ext cx="1905000" cy="476250"/><a:chOff x="0" y="0"/><a:chExt cx="1905000" cy="476250"/></a:xfrm>`
	r = openDocx(t, par(run("図を留めた段落の字"), inline(400, 50, groupOf(member("1", ` hidden="1"`, "0", rect, ""), member("2", ` hidden="true"`, "0", rect, ""), noXfrm, inner("6", "", ""), inner("7", ` hidden="1"`, whole), inner("8", "", whole), member("4", "", "952500", rect, "")))), drawnAs{lines("図を留めた段落の字")}, nil)
	pg := pageOf(t, r, 1)
	same(t, "members", ids(pg), []string{"80", "4"})
	same(t, "scaled", pg.Shapes[1].Box.W, 200.0)
	same(t, "x", pg.Shapes[1].Box.X-pg.Shapes[0].Box.X, 200.0)
}

func TestDocxKindsOfShape(t *testing.T) {
	of := func(inner string) *model.Page {
		return pageOf(t, openDocx(t, par(run("図を留めた段落の字"), inline(100, 50, inner)), drawnAs{lines("図を留めた段落の字")}, nil), 1)
	}
	none, line := `<a:noFill/>`, `<a:ln><a:noFill/></a:ln>`
	shape := func(pr, before string) string {
		return `<wps:wsp>` + before + `<wps:spPr>` + pr + `</wps:spPr></wps:wsp>`
	}
	for what, c := range map[string]struct {
		inner string
		line  bool
		geom  string
	}{
		"a line":                       {shape(`<a:prstGeom prst="line"/>`, ""), true, ""},
		"a connector of another shape": {shape(`<a:prstGeom prst="rect"/>`, `<wps:cNvCnPr/>`), true, ""},
		"a chart":                      {`<c:chart r:id="x" xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart"/>`, false, "chart"},
		"another frame":                {`<dgm:relIds xmlns:dgm="http://schemas.openxmlformats.org/drawingml/2006/diagram"/>`, false, ""},
		"no fill and no outline":       {shape(`<a:prstGeom prst="rect"/>`+none+line, ""), false, "rect"},
	} {
		pg := of(c.inner)
		if c.line != (len(pg.Lines) == 1) || !c.line && (len(pg.Shapes) != 1 || pg.Shapes[0].Geometry != c.geom) {
			t.Errorf("%s: shapes %+v, lines %+v", what, pg.Shapes, pg.Lines)
		}
	}
}

func TestDocxAShapeThatDrawsNothingButItsTextIsSaidSo(t *testing.T) {
	box := func(pr, text string) string {
		return `<wps:wsp><wps:spPr><a:prstGeom prst="rect"/>` + pr + `</wps:spPr><wps:txbx><w:txbxContent>` + par(run(text)) + par() + par(run("次の段落の字")) + `</w:txbxContent></wps:txbx></wps:wsp>`
	}
	for what, c := range map[string]struct {
		inner string
		only  bool
		text  string
	}{
		"nothing": {box(`<a:noFill/><a:ln><a:noFill/></a:ln>`, "箱の中の文字"), true, "箱の中の文字\n次の段落の字"},
		"filled":  {box(`<a:solidFill><a:srgbClr val="FFFFFF"/></a:solidFill><a:ln><a:noFill/></a:ln>`, "箱の中の文字"), false, "箱の中の文字\n次の段落の字"},
	} {
		r := openDocx(t, par(run("図を留めた段落の字"))+par(inline(300, 90, c.inner)), drawnAs{lines("図を留めた段落の字", "箱の中の文字", "次の段落の字")}, nil)
		pg := pageOf(t, r, 1)
		if len(pg.Shapes) != 1 || pg.Shapes[0].FrameOnly != c.only || pg.Shapes[0].Text != c.text {
			t.Errorf("%s: %+v", what, pg.Shapes)
		}
		if len(pg.Paragraphs) != 3 || pg.Paragraphs[1].Frame != box4(50, 80, 60) || pg.Paragraphs[2].Frame != box4(50, 110, 60) {
			t.Errorf("%s: paragraphs %+v", what, pg.Paragraphs)
		}
	}
}

// box4 is the box of a line of text of the width given.
func box4(x, y, w float64) model.Box { return model.Box{X: x, Y: y, W: w, H: 16} }

func TestDocxOlderShapes(t *testing.T) {
	old := func(inner string) string { return `<w:r><w:pict>` + inner + `</w:pict></w:r>` }
	size := `style="width:75pt;height:37.5pt"`
	of := func(inner ...string) *model.Page {
		return pageOf(t, openDocx(t, par(append([]string{run("図を留めた段落の字")}, inner...)...), drawnAs{lines("図を留めた段落の字")}, nil), 1)
	}
	same(t, "what is no shape is skipped", ids(of(old(`<v:shapetype id="t"/><v:rect id="a" `+size+`/>`), old(`<v:oval id="b" `+size+`/>`))), []string{"a", "b"})
	group := func(size, style string) string {
		return old(`<v:group id="g" style="width:300pt;height:75pt" coordsize="` + size + `"><v:shapetype id="t"/><v:rect id="a" style=" left : 100 ;top:0;` + style + `"/></v:group>`)
	}
	same(t, "a group", of(group("400, 100", "width:100;height:50")).Shapes[0].Box, model.Box{X: 150, Y: 50, W: 100, H: 50})
	for _, none := range []string{"0,100", "100,0"} {
		same(t, "a group measured by "+none, ids(of(group(none, "width:1;height:1"))), []string{})
	}
	boxed := func(attrs string) bool {
		r := openDocx(t, par(run("図を留めた段落の字"), old(`<v:rect id="a" `+attrs+` style="position:absolute;width:75pt;height:37.5pt"><v:textbox><w:txbxContent>`+par(run("箱の中の文字"))+`</w:txbxContent></v:textbox></v:rect>`)), drawnAs{lines("図を留めた段落の字", "箱の中の文字")}, nil)
		return pageOf(t, r, 1).Shapes[0].FrameOnly
	}
	for attrs, want := range map[string]bool{`stroked="f" filled="f"`: true, `stroked="false" filled="false"`: true, `stroked="f"`: false, `filled="f"`: false, ``: false} {
		same(t, attrs, boxed(attrs), want)
	}
	for style, x := range map[string]float64{"mso-position-horizontal:right": 450, "mso-position-horizontal:absolute;margin-left:15pt": 70} {
		pg := of(old(`<v:rect id="a" style="position:absolute;width:75pt;height:37.5pt;` + style + `"/>`))
		same(t, style, pg.Shapes[0].Box.X, x)
	}
}

func TestDocxTwoHeaderRowsAreDrawnAgain(t *testing.T) {
	head := func(a, b string) string {
		return `<w:tr><w:trPr><w:tblHeader/></w:trPr>` + cell(par(run(a))) + cell(par(run(b))) + `</w:tr>`
	}
	top := []model.BoxText{w("大きい項目", 60, 50), w("大きい内容", 260, 50), w("小さい項目", 60, 80), w("小さい内容", 260, 80)}
	r := openDocx(t, grid(head("大きい項目", "大きい内容"), head("小さい項目", "小さい内容"), row(cell(par(run("一行目の項目"))), cell(par(run("一行目の内容")))), row(cell(par(run("二行目の項目"))), cell(par(run("二行目の内容"))))), drawnAs{
		{words: append(top[:4:4], w("一行目の項目", 60, 110), w("一行目の内容", 260, 110))}, {words: append(top[:4:4], w("二行目の項目", 60, 110), w("二行目の内容", 260, 110))}}, nil)
	got := pageOf(t, r, 2).Tables[0]
	same(t, "rows", got.Rows, [][]string{{"大きい項目", "大きい内容"}, {"小さい項目", "小さい内容"}, {"二行目の項目", "二行目の内容"}})
	same(t, "box", []float64{got.Box.Y, got.Box.Bottom()}, []float64{50, 126})
}

func TestDocxTableIsOnNoPageButItsOwn(t *testing.T) {
	r := openDocx(t, par(run("表の前にある段落"))+grid(row(cell(par(run("見えない左の欄"))), cell(par(run("見えない右の欄")))))+par(run("表の後にある段落"))+par(run("次の頁にある段落")),
		drawnAs{lines("表の前にある段落", "表の後にある段落"), lines("次の頁にある段落")}, nil)
	one, two := pageOf(t, r, 1).Tables, pageOf(t, r, 2).Tables
	if len(one) != 1 || !one[0].Guessed || len(two) != 0 {
		t.Errorf("page 1 %+v, page 2 %+v", one, two)
	}
}

func TestDocxTextNotFoundIsToldOnOnePage(t *testing.T) {
	r := openDocx(t, par(run("見えない最初の段落"))+par(run("最初の頁にある段落"))+par(run("次の頁にある段落")), drawnAs{lines("最初の頁にある段落"), lines("次の頁にある段落")}, nil)
	same(t, "page 1", paraTexts(pageOf(t, r, 1)), []string{"見えない最初の段落", "最初の頁にある段落"})
	same(t, "page 2", paraTexts(pageOf(t, r, 2)), []string{"次の頁にある段落"})
}

func TestDocxPartOfACellNotFoundIsToldOnTheRowsFirstPage(t *testing.T) {
	r := openDocx(t, grid(row(cell(par(run("左の欄の一番目"))+par(run("左の欄の二番目"))), cell(par(run("見えない右の欄"))))), drawnAs{lines("左の欄の一番目"), lines("左の欄の二番目")}, nil)
	same(t, "page 1", pageOf(t, r, 1).Tables[0].Rows, [][]string{{"左の欄の一番目", "見えない右の欄"}})
	same(t, "page 2", pageOf(t, r, 2).Tables[0].Rows, [][]string{{"左の欄の二番目", ""}})
}

func TestDocxTableHoldsOnlyThePicturesFoundOnThePage(t *testing.T) {
	body := grid(row(cell(par(run("図のある欄の字")) + par(inline(100, 60, picture(""))) + par(inline(80, 80, picture(""))) + par(inline(50, 300, ellipse)))))
	r := openDocx(t, body, drawnAs{{words: []model.BoxText{w("図のある欄の字", 60, 50)}, pictures: []model.Box{box(60, 80, 100, 60), box(60, 150, 80, 80)}}}, nil)
	got := pageOf(t, r, 1).Tables[0].Box
	same(t, "down", []float64{got.Y, got.Bottom()}, []float64{50, 230})
}

func TestDocxTablesLeftIsTheMiddleOfWhatItsCellsTell(t *testing.T) {
	// Columns are 200 wide and a cell's text stands 7.2 from its side.
	at := func(jc, text string) string { return cell(par(`<w:pPr><w:jc w:val="`+jc+`"/></w:pPr>`, run(text))) }
	last := cell(par(run("列の外の字")))
	for jc, x := range map[string]float64{"left": 107.2, "center": 165, "right": 222.8, "end": 222.8} {
		var rows string
		var words []model.BoxText
		for i, c := range []struct {
			text string
			off  float64
		}{{"一行目の項目だ", 80}, {"二行目の項目だ", 0}, {"三行目の項目だ", 0}, {"四行目の項目だ", 0}, {"五行目の項目だ", -40}} {
			rows += row(at(jc, c.text), last)
			words = append(words, w(c.text, x+c.off, float64(100+30*i)))
		}
		r := openDocx(t, grid(rows), drawnAs{{words: words}}, nil)
		got := pageOf(t, r, 1).Tables[0].Box
		if got.X > 100.01 || got.X < 59 {
			t.Errorf("%s: %+v", jc, got)
		}
	}
}

func TestDocxFooterOfSeveralParagraphsAndLogos(t *testing.T) {
	old := par(`<w:r><w:pict><v:shape style="width:75pt;height:30pt"><v:imagedata r:id="x"/></v:shape></w:pict></w:r>`)
	r := openDocx(t, par(run("最初の頁の本文")), drawnAs{{words: []model.BoxText{w("最初の頁の本文", 50, 100), w("業務の手引き", 50, 720), w("総務省", 200, 720), w("3", 300, 770)},
		pictures: []model.Box{box(50, 10, 40, 40), box(500, 10, 40, 40)}}}, map[string]string{"header1": "hdr|" + old, "footer1": "ftr|" + par(run("見えない脚注"), field("DATE", "x"), run("だけ")) + par(run("業務の手引き")) + par(run("総務省")) + par(field("PAGE", "1"))})
	pg := pageOf(t, r, 1)
	same(t, "backdrop", pg.Backdrop, []model.Box{box4(50, 720, 60), box4(200, 720, 30), box4(300, 770, 10), box(50, 10, 40, 40), box(500, 10, 40, 40)})
	same(t, "page number", pg.PageNumberBoxes, []model.Box{box4(300, 770, 10)})
}
