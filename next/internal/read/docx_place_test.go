package read_test

import (
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

const ellipse = `<wps:wsp><wps:spPr><a:prstGeom prst="ellipse"/></wps:spPr></wps:wsp>`

// anchored is a floating drawing of 100 by 50 pixels placed from and to what is given, as offsets or as alignments.
func anchored(fromH, atH, fromV, atV, inner string) string {
	return `<w:r><w:drawing><wp:anchor><wp:positionH relativeFrom="` + fromH + `">` + atH + `</wp:positionH><wp:positionV relativeFrom="` + fromV + `">` + atV + `</wp:positionV>` +
		`<wp:extent cx="952500" cy="476250"/><wp:docPr id="7" name="x"/><a:graphic><a:graphicData>` + inner + `</a:graphicData></a:graphic></wp:anchor></w:drawing></w:r>`
}

// The pages of these tests are 600 by 800 with margins of 50; the paragraph is drawn at 50, 300.
func TestDocxGuessedPlaceFollowsWhatTheFilePlacesItFrom(t *testing.T) {
	off := func(emu string) string { return `<wp:posOffset>` + emu + `</wp:posOffset>` }
	align := func(a string) string { return `<wp:align>` + a + `</wp:align>` }
	for _, c := range []struct {
		fromH, atH, fromV, atV string
		x, y                   float64
	}{
		{"page", off("190500"), "page", off("285750"), 20, 30},
		{"margin", off("190500"), "margin", off("285750"), 70, 80},
		{"column", off("190500"), "paragraph", off("285750"), 70, 330},
		{"leftMargin", off("95250"), "topMargin", off("190500"), 10, 20},
		{"rightMargin", off("-1905000"), "bottomMargin", off("-1428750"), 350, 600},
		{"page", align("left"), "page", align("top"), 0, 0},
		{"page", align("center"), "page", align("center"), 250, 375},
		{"page", align("right"), "page", align("bottom"), 500, 750},
		{"margin", align("center"), "margin", align("center"), 250, 375},
		{"margin", align("right"), "margin", align("bottom"), 450, 700},
		{"page", off("9525000"), "page", off("9525000"), 500, 750},
		{"page", off("-9525000"), "page", off("-9525000"), 0, 0},
	} {
		r := openDocx(t, par(run("図を留めた段落の字"), anchored(c.fromH, c.atH, c.fromV, c.atV, ellipse)), drawnAs{{words: []model.BoxText{w("図を留めた段落の字", 50, 300)}}}, nil)
		got := pageOf(t, r, 1).Shapes
		if len(got) != 1 || !got[0].Guessed || got[0].Box != box(c.x, c.y, 100, 50) {
			t.Errorf("%s %s, %s %s: %+v, want it at %v, %v", c.fromH, c.atH, c.fromV, c.atV, got, c.x, c.y)
		}
	}
}

func TestDocxOlderDrawingIsPlacedFromWhatItNames(t *testing.T) {
	for style, want := range map[string]model.Box{
		"margin-left:15pt;margin-top:15pt;mso-position-horizontal-relative:left-margin-area;mso-position-vertical-relative:top-margin-area": box(20, 20, 100, 50),
		"margin-left:15pt;margin-top:15pt;mso-position-horizontal-relative:page;mso-position-vertical-relative:page":                        box(20, 20, 100, 50),
		"margin-left:15pt;margin-top:15pt;mso-position-horizontal-relative:text;mso-position-vertical-relative:text":                        box(70, 320, 100, 50),
	} {
		r := openDocx(t, par(run("図を留めた段落の字"), `<w:r><w:pict><v:oval style="position:absolute;width:75pt;height:37.5pt;`+style+`"/></w:pict></w:r>`), drawnAs{{words: []model.BoxText{w("図を留めた段落の字", 50, 300)}}}, nil)
		got := pageOf(t, r, 1).Shapes
		if len(got) != 1 || got[0].Box != want {
			t.Errorf("%s: %+v, want %v", style, got, want)
		}
	}
}

func TestDocxPictureIsMatchedByItsProportions(t *testing.T) {
	crop := func(rect string) string {
		return `<pic:pic><pic:nvPicPr><pic:cNvPr id="5" name="p"/></pic:nvPicPr><pic:blipFill><a:blip r:embed="rIdImage"/>` + rect + `</pic:blipFill><pic:spPr/></pic:pic>`
	}
	for what, c := range map[string]struct {
		inner   string
		drawn   model.Box
		guessed bool
	}{
		"as it is":          {crop(""), box(50, 400, 200, 100), false},
		"drawn smaller":     {crop(""), box(50, 400, 150, 75), false},
		"another shape":     {crop(""), box(50, 400, 100, 200), true},
		"cropped across":    {crop(`<a:srcRect l="25000" r="25000"/>`), box(0, 400, 400, 100), false},
		"cropped down":      {crop(`<a:srcRect t="25000" b="25000"/>`), box(50, 375, 200, 200), false},
		"cropped to naught": {crop(`<a:srcRect l="60000" r="60000"/>`), box(50, 400, 200, 100), true},
	} {
		r := openDocx(t, par(run("図を留めた段落の字"))+par(inline(200, 100, c.inner)), drawnAs{{words: []model.BoxText{w("図を留めた段落の字", 50, 300)}, pictures: []model.Box{c.drawn}}}, nil)
		got := pageOf(t, r, 1).Shapes
		if len(got) != 1 || got[0].Guessed != c.guessed {
			t.Errorf("%s: %+v, want guessed %v", what, got, c.guessed)
		}
	}
}

func TestDocxPicturesOfOneSizeAreTakenInTheirOrder(t *testing.T) {
	r := openDocx(t, par(run("最初の図の前の段落"))+par(inline(200, 100, picture("")))+par(run("二つの図の間の段落"))+par(inline(200, 100, picture("")))+par(run("後の頁の段落の字")),
		drawnAs{{words: []model.BoxText{w("最初の図の前の段落", 50, 50), w("二つの図の間の段落", 50, 250)}, pictures: []model.Box{box(50, 100, 200, 100), box(50, 300, 200, 100)}}, {words: []model.BoxText{w("後の頁の段落の字", 50, 50)}, pictures: []model.Box{box(50, 100, 200, 100)}}}, nil)
	got := pageOf(t, r, 1).Shapes
	if len(got) != 2 || got[0].Box != box(50, 100, 200, 100) || got[1].Box != box(50, 300, 200, 100) {
		t.Errorf("page 1 %+v", got)
	}
	same(t, "page 2", len(pageOf(t, r, 2).Shapes), 0)
}

func TestDocxSpotBetweenWhatIsFound(t *testing.T) {
	for what, c := range map[string]struct {
		between string
		next, y float64
	}{
		"under the one before":     {par(inline(100, 50, ellipse)), 400, 66},
		"under an empty paragraph": {par() + par(inline(100, 50, ellipse)), 400, 86},
		"over a narrow room":       {par(inline(100, 50, ellipse)), 90, 53},
	} {
		r := openDocx(t, par(run("図の前にある段落"))+c.between+par(run("図の後にある段落")), drawnAs{{words: []model.BoxText{w("図の前にある段落", 50, 50), w("図の後にある段落", 50, c.next)}}}, nil)
		got := pageOf(t, r, 1).Shapes
		if len(got) != 1 || got[0].Box.Y != c.y {
			t.Errorf("%s: %+v, want y %v", what, got, c.y)
		}
	}
	// no room is left at the foot of the page
	r := openDocx(t, par(run("図の前にある段落"))+par(inline(100, 50, ellipse)), drawnAs{{words: []model.BoxText{w("図の前にある段落", 50, 720)}}, {}}, nil)
	if one, two := pageOf(t, r, 1).Shapes, pageOf(t, r, 2).Shapes; len(one) != 0 || len(two) != 1 || two[0].Box.Y != 50 {
		t.Errorf("page 1 %+v, page 2 %+v, want it at the top of page 2", one, two)
	}
}

func TestDocxRepeatedHeaderOverThreePages(t *testing.T) {
	head := `<w:tr><w:trPr><w:tblHeader/></w:trPr>` + cell(par(run("項目の見出し"))) + cell(par(run("内容の見出し"))) + `</w:tr>`
	body := grid(head, row(cell(par(run("一行目の項目"))), cell(par(run("一行目の内容")))), row(cell(par(run("二行目の項目"))), cell(par(run("二行目の内容")))), row(cell(par(run("三行目の項目"))), cell(par(run("三行目の内容")))))
	at := func(header bool, row string) sheet {
		var s sheet
		if header {
			s.words = append(s.words, w("項目の見出し", 60, 50), w("内容の見出し", 260, 50))
		}
		s.words = append(s.words, w(row+"の項目", 60, 80), w(row+"の内容", 260, 80))
		return s
	}
	r := openDocx(t, body, drawnAs{at(true, "一行目"), at(true, "二行目"), at(false, "三行目")}, nil)
	h := []string{"項目の見出し", "内容の見出し"}
	same(t, "page 1", pageOf(t, r, 1).Tables[0].Rows, [][]string{h, {"一行目の項目", "一行目の内容"}})
	same(t, "page 2", pageOf(t, r, 2).Tables[0].Rows, [][]string{h, {"二行目の項目", "二行目の内容"}})
	same(t, "page 3", pageOf(t, r, 3).Tables[0].Rows, [][]string{{"三行目の項目", "三行目の内容"}})
}

func TestDocxTextboxesOfAGroupAreEachAtTheirText(t *testing.T) {
	member := func(id, x, text string) string {
		return `<wps:wsp><wps:cNvPr id="` + id + `" name="m"/><wps:spPr><a:xfrm><a:off x="` + x + `" y="0"/><a:ext cx="952500" cy="476250"/></a:xfrm><a:prstGeom prst="rect"/></wps:spPr><wps:txbx><w:txbxContent>` + par(run(text)) + `</w:txbxContent></wps:txbx><wps:bodyPr lIns="0" tIns="0" rIns="0" bIns="0"/></wps:wsp>`
	}
	group := `<wpg:wgp><wpg:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="1905000" cy="476250"/><a:chOff x="0" y="0"/><a:chExt cx="1905000" cy="476250"/></a:xfrm></wpg:grpSpPr>` + member("1", "0", "左の箱の中の字") + member("2", "952500", "右の箱の中の字") + `</wpg:wgp>`
	r := openDocx(t, par(run("箱を留めた段落の字"))+par(inline(200, 50, group)), drawnAs{{words: []model.BoxText{w("箱を留めた段落の字", 50, 50), w("左の箱の中の字", 60, 200), w("右の箱の中の字", 160, 200)}}}, nil)
	pg := pageOf(t, r, 1)
	if len(pg.Shapes) != 2 || pg.Shapes[0].Group == "" || pg.Shapes[0].Group != pg.Shapes[1].Group {
		t.Fatalf("shapes %+v, want two of one group", pg.Shapes)
	}
	same(t, "boxes", []model.Box{pg.Shapes[0].Box, pg.Shapes[1].Box}, []model.Box{box(60, 200, 100, 50), box(160, 200, 100, 50)})
	same(t, "guessed", []bool{pg.Shapes[0].Guessed, pg.Shapes[1].Guessed}, []bool{false, false})
}

func TestDocxTabDrawnAsDotsOfAnyKind(t *testing.T) {
	for _, dots := range []string{"......", "……", "・・・・", "‥‥", "------", "______"} {
		r := openDocx(t, par(`<w:r><w:t>目次の項目の名</w:t><w:tab/><w:t>12</w:t></w:r>`), drawnAs{{words: []model.BoxText{w("目次の項目の名", 50, 50), w(dots, 200, 50), w("12", 400, 50)}}}, nil)
		got := pageOf(t, r, 1).Paragraphs
		if len(got) != 1 || got[0].Guessed || got[0].Text != "目次の項目の名\t12" || got[0].Frame.Right() != 420 {
			t.Errorf("%s: %+v", dots, got)
		}
	}
}
