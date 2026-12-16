package read_test

import (
	"archive/zip"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/read"
)

// sheet is a page a layout made up for a test draws.
type sheet struct {
	words    []model.BoxText
	pictures []model.Box
}

// drawnAs is a layout whose pages, 600 by 800 pixels, are told by the test.
type drawnAs []sheet

func (l drawnAs) Pages(string) (int, error)                      { return len(l), nil }
func (l drawnAs) Size(string, int) (w, h float64, err error)     { return 450, 600, nil }
func (l drawnAs) Words(_ string, n int) ([]model.BoxText, error) { return l[n-1].words, nil }
func (l drawnAs) Pictures(_ string, n int) ([]model.Box, error)  { return l[n-1].pictures, nil }

// w is a word drawn at x, y: 10 pixels a character, 16 high.
func w(text string, x, y float64) model.BoxText {
	return model.BoxText{Box: box(x, y, 10*float64(utf8.RuneCountInString(text)), 16), Text: text}
}

const docxSpaces = ` xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"` +
	` xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"` +
	` xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing" xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"` +
	` xmlns:wps="http://schemas.microsoft.com/office/word/2010/wordprocessingShape" xmlns:wpg="http://schemas.microsoft.com/office/word/2010/wordprocessingGroup"` +
	` xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006" xmlns:v="urn:schemas-microsoft-com:vml"`

// openDocx opens a docx with the body given, whose margins are 50 pixels, drawn as told. more are further parts of
// word/: the key is the part's name, and its relationship's kind what comes before the digits.
func openDocx(t *testing.T, body string, l drawnAs, more map[string]string) read.Reader {
	t.Helper()
	r, err := read.OpenDocx(docxFile(t, body, more), l)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	return r
}

// docxFile writes the docx of openDocx and returns its path.
func docxFile(t *testing.T, body string, more map[string]string) string {
	t.Helper()
	parts := map[string]string{
		"word/document.xml": `<w:document` + docxSpaces + `><w:body>` + body +
			`<w:sectPr><w:pgMar w:top="750" w:right="750" w:bottom="750" w:left="750"/></w:sectPr></w:body></w:document>`,
		"word/media/image1.png": "a picture",
	}
	rels := `<Relationship Id="rIdImage" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/image1.png"/>` +
		`<Relationship Id="rIdLines" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/image2.EMF"/>`
	for name, text := range more {
		root, inner, _ := strings.Cut(text, "|")
		parts["word/"+name+".xml"] = `<w:` + root + docxSpaces + `>` + inner + `</w:` + root + `>`
		rels += `<Relationship Id="rId` + name + `" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/` +
			strings.TrimRight(name, "0123456789") + `" Target="` + name + `.xml"/>`
	}
	parts["word/_rels/document.xml.rels"] = `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` + rels + `</Relationships>`
	path := filepath.Join(t.TempDir(), "a.docx")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for name, text := range parts {
		p, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := p.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := errors.Join(z.Close(), f.Close()); err != nil {
		t.Fatal(err)
	}
	return path
}

func pageOf(t *testing.T, r read.Reader, n int) *model.Page {
	t.Helper()
	pg, err := r.Page(n)
	if err != nil {
		t.Fatal(err)
	}
	return pg
}

func same(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\n got %+v\nwant %+v", what, got, want)
	}
}

func run(text string) string      { return `<w:r><w:t xml:space="preserve">` + text + `</w:t></w:r>` }
func par(inner ...string) string  { return `<w:p>` + strings.Join(inner, "") + `</w:p>` }
func cell(inner ...string) string { return `<w:tc>` + strings.Join(inner, "") + `</w:tc>` }
func row(cells ...string) string  { return `<w:tr>` + strings.Join(cells, "") + `</w:tr>` }
func paraTexts(pg *model.Page) []string {
	var out []string
	for _, p := range pg.Paragraphs {
		out = append(out, p.Text)
	}
	return out
}

// grid is a table of two columns, each 200 pixels.
func grid(rows ...string) string {
	return `<w:tbl><w:tblGrid><w:gridCol w:w="3000"/><w:gridCol w:w="3000"/></w:tblGrid>` + strings.Join(rows, "") + `</w:tbl>`
}

// emu writes a length in pixels as the file does.
func emu(px float64) string { return strconv.Itoa(int(px * 9525)) }

// floating is a drawing put at x, y from its column and its paragraph.
func floating(b model.Box, graphic string) string {
	return `<w:r><w:drawing><wp:anchor><wp:positionH relativeFrom="column"><wp:posOffset>` + emu(b.X) + `</wp:posOffset></wp:positionH>` +
		`<wp:positionV relativeFrom="paragraph"><wp:posOffset>` + emu(b.Y) + `</wp:posOffset></wp:positionV><wp:extent cx="` + emu(b.W) + `" cy="` + emu(b.H) + `"/>` +
		`<wp:docPr id="7" name="d"/><a:graphic><a:graphicData>` + graphic + `</a:graphicData></a:graphic></wp:anchor></w:drawing></w:r>`
}

// inline is a drawing that stands in its paragraph's line.
func inline(width, height float64, graphic string) string {
	return `<w:r><w:drawing><wp:inline><wp:extent cx="` + emu(width) + `" cy="` + emu(height) + `"/><wp:docPr id="8" name="d"/>` +
		`<a:graphic><a:graphicData>` + graphic + `</a:graphicData></a:graphic></wp:inline></w:drawing></w:r>`
}

// xfrm is where a thing is in its group.
func xfrm(b model.Box) string {
	return `<a:xfrm><a:off x="` + emu(b.X) + `" y="` + emu(b.Y) + `"/><a:ext cx="` + emu(b.W) + `" cy="` + emu(b.H) + `"/></a:xfrm>`
}

// textbox is a filled rectangle whose text begins 5 pixels in and 5 down.
func textbox(inner string) string {
	return `<wps:wsp><wps:spPr><a:prstGeom prst="rect"/><a:solidFill/></wps:spPr><wps:txbx><w:txbxContent>` + inner +
		`</w:txbxContent></wps:txbx><wps:bodyPr lIns="47625" tIns="47625"/></wps:wsp>`
}

// picture shows image1.png, with the parts of srcRect cut off.
func picture(srcRect string) string {
	return `<pic:pic><pic:nvPicPr><pic:cNvPr id="0" name="p"/></pic:nvPicPr><pic:blipFill><a:blip r:embed="rIdImage"/>` + srcRect +
		`</pic:blipFill><pic:spPr><a:prstGeom prst="rect"/></pic:spPr></pic:pic>`
}

func TestDocxParagraphAcrossPagesIsSplitWhereThePageTurns(t *testing.T) {
	r := openDocx(t, par(run("届出の受付について"))+par(run("住民の異動を届け出る時は、"), run("窓口で本人であることを確かめる。")), drawnAs{
		{words: []model.BoxText{w("届出の受付について", 50, 50), w("住民の異動を届け出る時は、", 50, 700)}},
		{words: []model.BoxText{w("窓口で本人であることを確かめる。", 50, 50)}},
	}, nil)
	if n, err := r.Count(); n != 2 || err != nil {
		t.Errorf("count %d, %v", n, err)
	}
	one, two := pageOf(t, r, 1), pageOf(t, r, 2)
	same(t, "page 1", one.Paragraphs, []model.Paragraph{
		{Frame: box(50, 50, 90, 16), Text: "届出の受付について"},
		{Frame: box(50, 700, 130, 16), Text: "住民の異動を届け出る時は、"}})
	same(t, "page 2", two.Paragraphs, []model.Paragraph{{Frame: box(50, 50, 160, 16), Text: "窓口で本人であることを確かめる。"}})
	same(t, "size", [2]float64{one.Width, one.Height}, [2]float64{600, 800})
	var none read.NoPage
	if _, err := r.Page(3); !errors.As(err, &none) {
		t.Errorf("page 3: %v, want NoPage", err)
	}
}

func TestDocxParagraphNotDrawnIsBetweenItsNeighbours(t *testing.T) {
	r := openDocx(t, par(run("前の段落の文章です"))+par(run("XYZ"))+par(run("後の段落の文章です")), drawnAs{
		{words: []model.BoxText{w("前の段落の文章です", 50, 100), w("後の段落の文章です", 50, 300)}},
	}, nil)
	pg := pageOf(t, r, 1)
	same(t, "texts", paraTexts(pg), []string{"前の段落の文章です", "XYZ", "後の段落の文章です"})
	if y := pg.Paragraphs[1].Frame.Y; y < 116 || y > 300 {
		t.Errorf("at y %v, want between its neighbours", y)
	}
	same(t, "guessed", []bool{pg.Paragraphs[0].Guessed, pg.Paragraphs[1].Guessed}, []bool{false, true})
}

func TestDocxParagraphOfWhichOnlyAFewCharactersAreFoundIsNotFound(t *testing.T) {
	r := openDocx(t, par(run("図の前にある段落"))+par(run("図 ３-１ 基幹系他システムとの連携パターン")), drawnAs{{words: []model.BoxText{
		w("図の前にある段落", 50, 50), w("Error: Reference source not found-5 基幹系他システムとの連携パターン", 50, 100), w("37 / 1042", 280, 770)}}}, nil)
	got := pageOf(t, r, 1).Paragraphs[1]
	if !got.Guessed || got.Frame.Y > 200 {
		t.Errorf("%+v, want it guessed below the paragraph before it, not at the page number", got)
	}
}

func TestDocxSaysTheStyleAndTheLevelOfAList(t *testing.T) {
	styles := `styles|<w:style w:styleId="1"><w:name w:val="heading 1"/><w:pPr><w:outlineLvl w:val="0"/><w:numPr><w:ilvl w:val="2"/><w:numId w:val="1"/></w:numPr></w:pPr></w:style>` +
		`<w:style w:styleId="L"><w:name w:val="List Deep"/><w:basedOn w:val="B"/></w:style>` +
		`<w:style w:styleId="B"><w:name w:val="List Base"/><w:pPr><w:numPr><w:ilvl w:val="1"/><w:numId w:val="1"/></w:numPr></w:pPr></w:style>`
	p := func(ppr, text string) string { return par(`<w:pPr>`+ppr+`</w:pPr>`, run(text)) }
	r := openDocx(t, p(`<w:pStyle w:val="1"/>`, "見出しの文")+p(`<w:pStyle w:val="L"/>`, "継いだ段の文")+
		p(`<w:numPr><w:ilvl w:val="3"/><w:numId w:val="1"/></w:numPr>`, "直接の段落だ")+
		p(`<w:numPr><w:ilvl w:val="3"/><w:numId w:val="0"/></w:numPr>`, "番号なしの行"), drawnAs{
		{words: []model.BoxText{w("見出しの文", 50, 50), w("継いだ段の文", 50, 80), w("直接の段落だ", 50, 110), w("番号なしの行", 50, 140)}},
	}, map[string]string{"styles": styles})
	type told struct {
		style string
		level int
	}
	var got []told
	for _, q := range pageOf(t, r, 1).Paragraphs {
		got = append(got, told{q.Style, q.Level})
	}
	same(t, "styles", got, []told{{"heading 1", 0}, {"List Deep", 1}, {"", 3}, {"", 0}})
}

func TestDocxTextHasTheMarksItsRunsAreDrawnWith(t *testing.T) {
	r := openDocx(t, par(run("期限は"), `<w:del><w:r><w:delText>三日</w:delText></w:r></w:del>`, `<w:ins>`+run("五日")+`</w:ins>`,
		`<w:r><w:rPr><w:vanish/></w:rPr><w:t>隠れた字</w:t></w:r>`, run("とする")), drawnAs{
		{words: []model.BoxText{w("期限は三日五日とする", 50, 50)}},
	}, nil)
	same(t, "texts", paraTexts(pageOf(t, r, 1)), []string{"期限は~~三日~~五日とする"})
}

func TestDocxReadsTheResultOfAFieldAndNotItsCode(t *testing.T) {
	char := func(kind string) string { return `<w:r><w:fldChar w:fldCharType="` + kind + `"/></w:r>` }
	r := openDocx(t, par(run("図"), char("begin"), `<w:r><w:instrText>SEQ 図</w:instrText></w:r>`, char("separate"), run("12"), char("end"), run("の流れを示す")), drawnAs{
		{words: []model.BoxText{w("図12の流れを示す", 50, 50)}},
	}, nil)
	same(t, "texts", paraTexts(pageOf(t, r, 1)), []string{"図12の流れを示す"})
}

func TestDocxFootnoteIsOnThePageThatDrawsIt(t *testing.T) {
	r := openDocx(t, par(run("本文の最初の段落"))+par(run("本文の次の段落だ")), drawnAs{
		{words: []model.BoxText{w("本文の最初の段落", 50, 50)}},
		{words: []model.BoxText{w("本文の次の段落だ", 50, 50), w("注として添えた説明", 50, 700)}},
	}, map[string]string{"footnotes": `footnotes|<w:footnote w:type="separator">` + par(run("区切りの線")) + `</w:footnote><w:footnote>` + par(run("注として添えた説明")) + `</w:footnote>`})
	same(t, "page 1", paraTexts(pageOf(t, r, 1)), []string{"本文の最初の段落"})
	same(t, "page 2", paraTexts(pageOf(t, r, 2)), []string{"本文の次の段落だ", "注として添えた説明"})
}

func TestDocxLineOfDotsIsSaidAsDrawn(t *testing.T) {
	r := openDocx(t, par(run("総則の目的"), `<w:r><w:tab/></w:r>`, run("3")), drawnAs{
		{words: []model.BoxText{w("総則の目的", 50, 50), w("..........", 110, 50), w("3", 500, 50)}},
	}, nil)
	got := pageOf(t, r, 1).Paragraphs
	if len(got) != 1 || got[0].Drawn != "総則の目的..........3" || strings.Contains(got[0].Text, "..") {
		t.Errorf("paragraphs %+v", got)
	}
}

func TestDocxTableHasOnlyThePagesRowsAndItsRepeatedHeader(t *testing.T) {
	cells := func(a, b string) string { return row(cell(par(run(a))), cell(par(run(b)))) }
	header := `<w:tr><w:trPr><w:tblHeader/></w:trPr>` + cell(par(run("項目の名前"))) + cell(par(run("項目の説明"))) + `</w:tr>`
	r := openDocx(t, grid(header, cells("住民の氏名", "届出をした人"), cells("転入の日付", "住み始めた日")), drawnAs{
		{words: []model.BoxText{w("項目の名前", 60, 50), w("項目の説明", 260, 50), w("住民の氏名", 60, 80), w("届出をした人", 260, 80)}},
		{words: []model.BoxText{w("項目の名前", 60, 50), w("項目の説明", 260, 50), w("転入の日付", 60, 80), w("住み始めた日", 260, 80)}},
	}, nil)
	one, two := pageOf(t, r, 1), pageOf(t, r, 2)
	if len(one.Tables) != 1 || len(two.Tables) != 1 {
		t.Fatalf("tables %+v, %+v", one.Tables, two.Tables)
	}
	same(t, "page 1", one.Tables[0].Rows, [][]string{{"項目の名前", "項目の説明"}, {"住民の氏名", "届出をした人"}})
	same(t, "page 2", two.Tables[0].Rows, [][]string{{"項目の名前", "項目の説明"}, {"転入の日付", "住み始めた日"}})
	b := one.Tables[0].Box
	if b.X > 60 || b.Right() < 440 || b.Y != 50 || b.Bottom() != 96 || one.Tables[0].Guessed {
		t.Errorf("table %+v, want round its two columns and rows", one.Tables[0])
	}
	if len(one.Paragraphs) > 0 {
		t.Errorf("paragraphs %+v: a cell's text is the table's alone", one.Paragraphs)
	}
}

func TestDocxCellOverColumnsIsFollowedByEmptyOnes(t *testing.T) {
	wide := `<w:tr><w:tc><w:tcPr><w:gridSpan w:val="2"/></w:tcPr>` + par(run("二つの列にまたがる")) + `</w:tc></w:tr>`
	late := `<w:tr><w:trPr><w:gridBefore w:val="1"/></w:trPr>` + cell(par(run("右だけの欄"))) + `</w:tr>`
	r := openDocx(t, grid(wide, late), drawnAs{{words: []model.BoxText{w("二つの列にまたがる", 60, 50), w("右だけの欄", 260, 80)}}}, nil)
	same(t, "rows", pageOf(t, r, 1).Tables[0].Rows, [][]string{{"二つの列にまたがる", ""}, {"", "右だけの欄"}})
}

func TestDocxTextboxIsAShapeThatOwnsItsParagraphs(t *testing.T) {
	old := `<mc:Fallback><w:pict><v:rect style="width:75pt;height:30pt"><v:textbox><w:txbxContent>` + par(run("古い形の箱")) + `</w:txbxContent></v:textbox></v:rect></w:pict></mc:Fallback>`
	drawing := strings.TrimSuffix(strings.TrimPrefix(floating(box(100, 40, 200, 60), textbox(par(run("箱の中の文字")))), `<w:r>`), `</w:r>`)
	r := openDocx(t, par(run("箱を留めた段落"), `<w:r><mc:AlternateContent><mc:Choice Requires="wps">`+drawing+`</mc:Choice>`+old+`</mc:AlternateContent></w:r>`), drawnAs{
		{words: []model.BoxText{w("箱を留めた段落", 50, 100), w("箱の中の文字", 165, 155)}},
	}, nil)
	pg := pageOf(t, r, 1)
	same(t, "shapes", pg.Shapes, []model.Shape{{ID: "7", Box: box(160, 150, 200, 60), Kind: model.KindShape, Geometry: "rect", Text: "箱の中の文字", FrameOnly: pg.Shapes[0].FrameOnly}})
	same(t, "paragraphs", pg.Paragraphs, []model.Paragraph{
		{Frame: box(50, 100, 70, 16), Text: "箱を留めた段落"},
		{Frame: box(165, 155, 60, 16), Text: "箱の中の文字", Owner: "7"}})
}

func TestDocxPictureIsThePictureDrawnAsLarge(t *testing.T) {
	r := openDocx(t, par(run("絵の前にある段落"))+par(inline(200, 100, picture("")))+par(run("絵の後にある段落")), drawnAs{{
		words:    []model.BoxText{w("絵の前にある段落", 50, 50), w("絵の後にある段落", 50, 400)},
		pictures: []model.Box{box(50, 80, 30, 30), box(120, 200, 200, 100)},
	}}, nil)
	got := pageOf(t, r, 1).Shapes
	same(t, "shapes", got, []model.Shape{{ID: "8", Box: box(120, 200, 200, 100), Kind: model.KindPicture, Image: "image1.png"}})
	if data, ok, err := r.Image("image1.png"); string(data) != "a picture" || !ok || err != nil {
		t.Errorf("image %q, %v, %v", data, ok, err)
	}
}

func TestDocxCroppedPictureIsWhereWhatIsLeftOfItIsDrawn(t *testing.T) {
	r := openDocx(t, par(run("絵の前にある段落"))+par(inline(100, 100, picture(`<a:srcRect l="25000" r="25000"/>`))), drawnAs{{
		words:    []model.BoxText{w("絵の前にある段落", 50, 50)},
		pictures: []model.Box{box(100, 200, 200, 100)},
	}}, nil)
	same(t, "box", pageOf(t, r, 1).Shapes[0].Box, box(150, 200, 100, 100))
}

func TestDocxPictureNotDrawnIsGuessedBetweenItsNeighbours(t *testing.T) {
	r := openDocx(t, par(run("絵の前にある段落"))+par(inline(200, 100, picture("")))+par(run("絵の後にある段落")), drawnAs{{
		words: []model.BoxText{w("絵の前にある段落", 50, 50), w("絵の後にある段落", 50, 400)},
	}}, nil)
	got := pageOf(t, r, 1).Shapes
	if len(got) != 1 || !got[0].Guessed || got[0].Box.X != 50 || got[0].Box.Y < 66 || got[0].Box.Bottom() > 400 {
		t.Errorf("shapes %+v, want one guessed between y 66 and 400", got)
	}
}

func TestDocxShapeWithoutTextIsGuessedFromItsParagraph(t *testing.T) {
	bare := `<wps:wsp><wps:spPr><a:prstGeom prst="ellipse"/></wps:spPr></wps:wsp>`
	r := openDocx(t, par(run("丸を付けた段落"), floating(box(100, 40, 30, 20), bare)), drawnAs{
		{words: []model.BoxText{w("別の頁の中身です", 50, 50)}},
		{words: []model.BoxText{w("丸を付けた段落", 50, 100)}},
	}, nil)
	if got := pageOf(t, r, 1).Shapes; len(got) > 0 {
		t.Errorf("page 1 shapes %+v", got)
	}
	got := pageOf(t, r, 2).Shapes
	if len(got) != 1 || got[0].Box != box(150, 140, 30, 20) || !got[0].Guessed || got[0].Geometry != "ellipse" {
		t.Errorf("page 2 shapes %+v", got)
	}
}

func TestDocxPictureInATextboxIsOnTheTextboxsPage(t *testing.T) {
	r := openDocx(t, par(run("最初の頁の段落"))+par(run("箱を留めた段落"), floating(box(100, 40, 200, 200), textbox(par(run("箱の中の文字"))+par(inline(80, 80, picture("")))))), drawnAs{
		{words: []model.BoxText{w("最初の頁の段落", 50, 50)}},
		{words: []model.BoxText{w("箱を留めた段落", 50, 100), w("箱の中の文字", 155, 145)}},
	}, nil)
	if got := pageOf(t, r, 1).Shapes; len(got) > 0 {
		t.Errorf("page 1 shapes %+v", got)
	}
	got := pageOf(t, r, 2).Shapes
	if len(got) != 2 || got[0].Guessed || got[0].Box != box(150, 140, 200, 200) || !got[1].Guessed || got[1].Box.X < 150 || got[1].Box.Y < 140 || got[1].Box.Right() > 350 || got[1].Box.Bottom() > 340 {
		t.Errorf("page 2 shapes %+v, want the picture guessed inside the textbox", got)
	}
}

func TestDocxGroupIsPlacedByItsTextAndItsLineTiedInIt(t *testing.T) {
	member := func(id string, b model.Box, text string) string {
		return `<wps:wsp><wps:cNvPr id="` + id + `" name="s"/><wps:spPr>` + xfrm(b) + `<a:prstGeom prst="rect"/></wps:spPr><wps:txbx><w:txbxContent>` + par(run(text)) +
			`</w:txbxContent></wps:txbx><wps:bodyPr lIns="47625" tIns="47625"/></wps:wsp>`
	}
	line := `<wps:wsp><wps:cNvPr id="3" name="l"/><wps:cNvCnPr><a:stCxn id="1" idx="3"/><a:endCxn id="2" idx="1"/></wps:cNvCnPr><wps:spPr>` + xfrm(box(100, 25, 100, 0)) +
		`<a:prstGeom prst="straightConnector1"/><a:ln><a:tailEnd type="triangle"/></a:ln></wps:spPr></wps:wsp>`
	group := `<wpg:wgp><wpg:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="` + emu(300) + `" cy="` + emu(50) + `"/><a:chOff x="0" y="0"/><a:chExt cx="` + emu(300) + `" cy="` + emu(50) + `"/></a:xfrm></wpg:grpSpPr>` +
		member("1", box(0, 0, 100, 50), "受付をする") + member("2", box(200, 0, 100, 50), "審査をする") + line + `</wpg:wgp>`
	r := openDocx(t, par(run("流れを示す段落"), floating(box(0, 0, 300, 50), group)), drawnAs{
		{words: []model.BoxText{w("流れを示す段落", 50, 100), w("受付をする", 105, 305), w("審査をする", 305, 305)}},
	}, nil)
	pg := pageOf(t, r, 1)
	if len(pg.Shapes) != 2 || len(pg.Lines) != 1 {
		t.Fatalf("shapes %+v, lines %+v", pg.Shapes, pg.Lines)
	}
	a, b, ln := pg.Shapes[0], pg.Shapes[1], pg.Lines[0]
	same(t, "boxes", []model.Box{a.Box, b.Box}, []model.Box{box(100, 300, 100, 50), box(300, 300, 100, 50)})
	if a.Group == "" || a.Group != b.Group || ln.Group != a.Group {
		t.Errorf("groups %q, %q, %q", a.Group, b.Group, ln.Group)
	}
	same(t, "ties", ln.Connects, [2]string{a.ID, b.ID})
	same(t, "ends", ln.Ends, [2]model.Point{pt(200, 325), pt(300, 325)})
}

func TestDocxHeaderAndPageNumberAreNotTheBodys(t *testing.T) {
	page := `<w:fldSimple w:instr=" PAGE ">` + run("1") + `</w:fldSimple>`
	words := func(body, n string) sheet {
		return sheet{words: []model.BoxText{w("業務の手引き", 50, 20), w(body, 50, 100), w("-", 280, 770), w(n, 300, 770), w("-", 320, 770)}}
	}
	r := openDocx(t, par(run("最初の頁の本文"))+par(run("次の頁の本文だ")), drawnAs{words("最初の頁の本文", "1"), words("次の頁の本文だ", "2")},
		map[string]string{"header1": "hdr|" + par(run("業務の手引き")), "footer1": "ftr|" + par(run("- "), page, run(" -"))})
	pg := pageOf(t, r, 2)
	same(t, "texts", paraTexts(pg), []string{"次の頁の本文だ"})
	same(t, "backdrop", pg.BackdropTexts, []model.BoxText{{Box: box(50, 20, 60, 16), Text: "業務の手引き"}, {Box: box(280, 770, 50, 16), Text: "- 2 -"}})
	same(t, "page number", pg.PageNumberBoxes, []model.Box{box(280, 770, 50, 16)})
}

func TestDocxFieldInAnothersCodeIsNotRead(t *testing.T) {
	char := func(kind string) string { return `<w:r><w:fldChar w:fldCharType="` + kind + `"/></w:r>` }
	code := func(s string) string { return `<w:r><w:instrText>` + s + `</w:instrText></w:r>` }
	r := openDocx(t, par(char("begin"), code("IF "), char("begin"), code("PAGE"), char("separate"), run("9"), char("end"), char("separate"), run("結果の文字"), char("end")), drawnAs{
		{words: []model.BoxText{w("結果の文字", 50, 50)}},
	}, nil)
	same(t, "texts", paraTexts(pageOf(t, r, 1)), []string{"結果の文字"})
}

func TestDocxTextNotDrawnGoesPastThePageBreakBeforeIt(t *testing.T) {
	plain := par(run("最初の頁の段落"))
	for name, body := range map[string]string{
		"break":           plain + par(`<w:r><w:br w:type="page"/></w:r>`) + par(run("XYZ")),
		"break in it":     plain + par(pageBreak, run("XYZ")),
		"pageBreakBefore": plain + par(`<w:pPr><w:pageBreakBefore/></w:pPr>`, run("XYZ")),
		"section":         par(`<w:pPr><w:sectPr/></w:pPr>`, run("最初の頁の段落")) + par(run("XYZ")),
	} {
		r := openDocx(t, body, drawnAs{{words: []model.BoxText{w("最初の頁の段落", 50, 50)}}, {}}, nil)
		same(t, name, paraTexts(pageOf(t, r, 2)), []string{"XYZ"})
	}
}

func TestDocxShortTextIsNotTakenFromALongerOne(t *testing.T) {
	r := openDocx(t, grid(row(cell(par(run("分類"))), cell(par(run("説明の欄")))))+par(run("分類の一覧を示した表")), drawnAs{{words: []model.BoxText{
		w("分類", 50, 50), w("の一覧を示した表", 70, 50), w("分類", 57, 300), w("説明の欄", 257, 300)}}}, nil)
	pg := pageOf(t, r, 1)
	same(t, "table", pg.Tables[0].Box.Y, 300.0)
	same(t, "paragraph", pg.Paragraphs[0].Frame, box(50, 50, 100, 16))
}

func TestDocxFewCharactersFoundFarFromTheRestAreNotTheParagraphs(t *testing.T) {
	r := openDocx(t, par(run("届出の受付番号について45"))+par(run("窓口の案内をした紙六七八九十")), drawnAs{
		{words: []model.BoxText{w("届出の受付番号について", 50, 50), w("窓口の案内をした紙", 50, 100), w("45", 300, 600)}},
		{words: []model.BoxText{w("六", 50, 50), w("別", 50, 400)}},
	}, nil)
	one := pageOf(t, r, 1)
	same(t, "texts", paraTexts(one), []string{"届出の受付番号について45", "窓口の案内をした紙六七八九十"})
	same(t, "frame", one.Paragraphs[0].Frame, box(50, 50, 110, 16))
	if got := paraTexts(pageOf(t, r, 2)); len(got) > 0 {
		t.Errorf("page 2 texts %q", got)
	}
}

func TestDocxPictureIsFoundHoweverItIsDrawn(t *testing.T) {
	for name, c := range map[string]struct{ drawn, want model.Box }{
		"smaller":          {box(80, 200, 100, 50), box(80, 200, 100, 50)},
		"cut by the right": {box(500, 200, 100, 100), box(500, 200, 200, 100)},
		"cut by the left":  {box(0, 200, 120, 100), box(-80, 200, 200, 100)},
		"cut by the top":   {box(80, 0, 200, 40), box(80, -60, 200, 100)},
	} {
		r := openDocx(t, par(run("絵の前にある段落"))+par(inline(200, 100, picture(""))), drawnAs{{
			words: []model.BoxText{w("絵の前にある段落", 50, 50)}, pictures: []model.Box{c.drawn}}}, nil)
		got := pageOf(t, r, 1).Shapes[0]
		same(t, name, got.Box, c.want)
		if got.Guessed {
			t.Errorf("%s: guessed", name)
		}
	}
}

func TestDocxPictureCutOnBothSidesIsGuessedThatWay(t *testing.T) {
	r := openDocx(t, par(run("絵の前にある段落"))+par(inline(900, 100, picture(""))), drawnAs{{
		words: []model.BoxText{w("絵の前にある段落", 50, 50)}, pictures: []model.Box{box(0, 300, 600, 100)}}}, nil)
	got := pageOf(t, r, 1).Shapes[0]
	if !got.Guessed || got.Box.Y != 300 {
		t.Errorf("%+v, want y as drawn and the place guessed", got)
	}
}

func TestDocxTwoPicturesAlikeAreEachFound(t *testing.T) {
	one := par(inline(200, 100, picture("")))
	r := openDocx(t, one+one, drawnAs{{pictures: []model.Box{box(50, 50, 200, 100), box(50, 400, 200, 100)}}}, nil)
	got := pageOf(t, r, 1).Shapes
	same(t, "boxes", []model.Box{got[0].Box, got[1].Box}, []model.Box{box(50, 50, 200, 100), box(50, 400, 200, 100)})
	if got[0].ID == got[1].ID {
		t.Errorf("both have the id %q", got[0].ID)
	}
}

func TestDocxDrawingIsGuessedFromOneOfItsParagraphThatWasFound(t *testing.T) {
	bare := `<wps:wsp><wps:spPr><a:prstGeom prst="ellipse"/></wps:spPr></wps:wsp>`
	line := `<wps:wsp><wps:cNvCnPr/><wps:spPr><a:prstGeom prst="line"/></wps:spPr></wps:wsp>`
	r := openDocx(t, par(run("箱を留めた段落"), floating(box(0, 0, 100, 40), textbox(par(run("箱の中の文字")))), floating(box(150, 10, 30, 20), bare), floating(box(0, 80, 50, 0), line)), drawnAs{
		{words: []model.BoxText{w("箱を留めた段落", 50, 100), w("箱の中の文字", 205, 405)}},
	}, nil)
	pg := pageOf(t, r, 1)
	same(t, "textbox", pg.Shapes[0].Box, box(200, 400, 100, 40))
	same(t, "ellipse", pg.Shapes[1].Box, box(350, 410, 30, 20))
	same(t, "line", pg.Lines[0].Ends, [2]model.Point{pt(200, 480), pt(250, 480)})
	same(t, "guessed", []bool{pg.Shapes[0].Guessed, pg.Shapes[1].Guessed, pg.Lines[0].Guessed}, []bool{false, true, true})
}

func TestDocxTextboxIsWhereItsTextStandsInIt(t *testing.T) {
	middle := strings.Replace(textbox(par(`<w:pPr><w:jc w:val="center"/></w:pPr>`, run("箱の中の文字"))), `<wps:bodyPr`, `<wps:bodyPr anchor="ctr"`, 1)
	r := openDocx(t, par(run("箱を留めた段落"), floating(box(0, 0, 100, 40), middle)), drawnAs{
		{words: []model.BoxText{w("箱を留めた段落", 50, 100), w("箱の中の文字", 220, 412)}},
	}, nil)
	same(t, "box", pageOf(t, r, 1).Shapes[0].Box, box(200, 400, 100, 40))
}

func TestDocxDrawingPutByAPartOfThePage(t *testing.T) {
	bare := `<wps:wsp><wps:spPr><a:prstGeom prst="ellipse"/></wps:spPr></wps:wsp>`
	at := func(name, inner string) string {
		return `<mc:AlternateContent><mc:Choice Requires="wp14"><wp:` + name + ` relativeFrom="page">` + inner + `</wp:` + name + `></mc:Choice></mc:AlternateContent>`
	}
	anchor := func(hidden string) string {
		return `<w:r><w:drawing><wp:anchor>` + at("positionH", `<wp:pctPosHOffset>50000</wp:pctPosHOffset>`) + at("positionV", `<wp:pctPosVOffset>25000</wp:pctPosVOffset>`) +
			`<wp:extent cx="` + emu(30) + `" cy="` + emu(20) + `"/><wp:docPr id="7" name="d"` + hidden + `/><a:graphic><a:graphicData>` + bare + `</a:graphicData></a:graphic></wp:anchor></w:drawing></w:r>`
	}
	r := openDocx(t, par(run("丸を付けた段落"), anchor(""), anchor(` hidden="1"`)), drawnAs{{words: []model.BoxText{w("丸を付けた段落", 50, 100)}}}, nil)
	got := pageOf(t, r, 1).Shapes
	if len(got) != 1 || got[0].Box != box(300, 200, 30, 20) {
		t.Errorf("shapes %+v, want the one that is not hidden, at 300, 200", got)
	}
}

func TestDocxReadsDrawingsOfOlderFiles(t *testing.T) {
	r := openDocx(t, par(run("箱を留めた段落"), `<w:r><w:pict><v:rect id="b" style="position:absolute;margin-left:75pt;margin-top:30pt;width:150pt;height:45pt"><v:textbox><w:txbxContent>`+
		par(run("箱の中の文字"))+`</w:txbxContent></v:textbox></v:rect></w:pict></w:r>`)+
		par(`<w:r><w:pict><v:shape id="p" style="width:150pt;height:75pt"><v:imagedata r:id="rIdImage"/></v:shape></w:pict></w:r>`), drawnAs{
		{words: []model.BoxText{w("箱を留めた段落", 50, 100), w("箱の中の文字", 159.6, 144.8)}, pictures: []model.Box{box(50, 300, 200, 100)}},
	}, nil)
	got := pageOf(t, r, 1).Shapes
	same(t, "shapes", got, []model.Shape{
		{ID: "b", Box: box(150, 140, 200, 60), Kind: model.KindShape, Text: "箱の中の文字"},
		{ID: "p", Box: box(50, 300, 200, 100), Kind: model.KindPicture, Image: "image1.png"}})
}

func TestDocxLineIsTiedInItsOwnGroupThoughAnotherHasTheSameIDs(t *testing.T) {
	member := func(id, x string) string {
		return `<wps:wsp><wps:cNvPr id="` + id + `" name="s"/><wps:spPr><a:xfrm><a:off x="` + x + `" y="0"/><a:ext cx="95250" cy="95250"/></a:xfrm><a:prstGeom prst="rect"/></wps:spPr></wps:wsp>`
	}
	group := `<wpg:wgp><wpg:grpSpPr/>` + member("1", "0") + member("2", "190500") + `<wps:wsp><wps:cNvPr id="3" name="l"/><wps:cNvCnPr><a:stCxn id="1" idx="3"/><a:endCxn id="2" idx="1"/></wps:cNvCnPr>` +
		`<wps:spPr><a:xfrm><a:off x="95250" y="0"/><a:ext cx="95250" cy="0"/></a:xfrm><a:prstGeom prst="line"/></wps:spPr></wps:wsp></wpg:wgp>`
	one := par(run("流れを示す段落"), floating(box(0, 20, 30, 10), group))
	r := openDocx(t, one+one, drawnAs{{words: []model.BoxText{w("流れを示す段落", 50, 100), w("流れを示す段落", 50, 300)}}}, nil)
	pg := pageOf(t, r, 1)
	if len(pg.Shapes) != 4 || len(pg.Lines) != 2 {
		t.Fatalf("shapes %+v, lines %+v", pg.Shapes, pg.Lines)
	}
	for i, ln := range pg.Lines {
		same(t, "ties", ln.Connects, [2]string{pg.Shapes[2*i].ID, pg.Shapes[2*i+1].ID})
	}
	if pg.Shapes[0].ID == pg.Shapes[2].ID {
		t.Errorf("two shapes have the id %q", pg.Shapes[0].ID)
	}
}

func TestDocxTableBeginsWhereMostOfItsCellsTell(t *testing.T) {
	centred := func(s string) string { return cell(par(`<w:pPr><w:jc w:val="center"/></w:pPr>`, run(s))) }
	r := openDocx(t, grid(row(centred("中央の字"), centred("右の中央"))), drawnAs{{words: []model.BoxText{w("中央の字", 130, 50), w("右の中央", 330, 50)}}}, nil)
	same(t, "centred", pageOf(t, r, 1).Tables[0].Box, box(50, 50, 400, 16))

	three := `<w:tbl><w:tblGrid><w:gridCol w:w="1500"/><w:gridCol w:w="1500"/><w:gridCol w:w="1500"/></w:tblGrid><w:tr><w:tc><w:tcPr><w:gridSpan w:val="2"/></w:tcPr>` +
		par(run("広い欄の字")) + `</w:tc>` + cell(par(run("三列目の字"))) + `</w:tr></w:tbl>`
	r = openDocx(t, three, drawnAs{{words: []model.BoxText{w("広い欄の字", 57.2, 50), w("三列目の字", 257.2, 50)}}}, nil)
	if x := pageOf(t, r, 1).Tables[0].Box.X; x < 49.9 || x > 50.1 {
		t.Errorf("begins at %v, want 50", x)
	}
}

func TestDocxTableNotDrawnIsGuessed(t *testing.T) {
	r := openDocx(t, par(run("表の前にある段落"))+grid(row(cell(par(run("XYZ"))), cell(par()))), drawnAs{{words: []model.BoxText{w("表の前にある段落", 50, 50)}}}, nil)
	got := pageOf(t, r, 1).Tables
	if len(got) != 1 || !got[0].Guessed || got[0].Box.Y < 66 {
		t.Errorf("tables %+v, want one guessed below the paragraph", got)
	}
}

func TestDocxPictureOfAHeaderIsOfTheBackdrop(t *testing.T) {
	logo := sheet{words: []model.BoxText{w("最初の頁の本文", 50, 100)}, pictures: []model.Box{box(450, 10, 100, 40), box(50, 300, 100, 40)}}
	r := openDocx(t, par(run("最初の頁の本文")), drawnAs{logo}, map[string]string{"header1": "hdr|" + par(inline(100, 40, picture("")))})
	same(t, "backdrop", pageOf(t, r, 1).Backdrop, []model.Box{box(450, 10, 100, 40)})
}

func TestDocxDrawingsOfACellAreGuessedInItsColumn(t *testing.T) {
	bare := `<wps:wsp><wps:spPr><a:prstGeom prst="ellipse"/></wps:spPr></wps:wsp>`
	r := openDocx(t, grid(row(cell(par(run("左の欄の字"))), cell(par(inline(50, 20, picture("")))+par(floating(box(10, 0, 30, 20), bare))))), drawnAs{
		{words: []model.BoxText{w("左の欄の字", 57.2, 100)}},
	}, nil)
	got := pageOf(t, r, 1).Shapes
	if len(got) != 2 || got[0].Box.X < 257 || got[0].Box.X > 258 || got[1].Box.X < 267 || got[1].Box.X > 268 {
		t.Errorf("shapes %+v, want them from 257 and 267", got)
	}
}

func TestDocxTableHoldsThePicturesDrawnInIt(t *testing.T) {
	r := openDocx(t, grid(row(cell(par(run("左の欄の字"))), cell(par(inline(100, 200, picture("")))))), drawnAs{
		{words: []model.BoxText{w("左の欄の字", 57.2, 100)}, pictures: []model.Box{box(260, 100, 100, 200)}},
	}, nil)
	if got := pageOf(t, r, 1).Tables[0].Box; got.Bottom() != 300 {
		t.Errorf("table %+v, want it down to 300", got)
	}
}

func TestDocxPictureInATextboxIsNotTakenFromAnotherPage(t *testing.T) {
	r := openDocx(t, par(run("箱を留めた段落"), floating(box(100, 40, 200, 200), textbox(par(run("箱の中の文字"))+par(inline(80, 80, picture(""))))))+par(run("次の頁の段落だ")), drawnAs{
		{words: []model.BoxText{w("箱を留めた段落", 50, 100), w("箱の中の文字", 155, 145)}},
		{words: []model.BoxText{w("次の頁の段落だ", 50, 50)}},
		{pictures: []model.Box{box(50, 100, 80, 80)}},
	}, nil)
	if got := pageOf(t, r, 1).Shapes; len(got) != 2 || !got[1].Guessed {
		t.Errorf("page 1 shapes %+v, want the picture there, guessed", got)
	}
}

func TestDocxChartIsAPictureOfWhichThePlaceIsGuessed(t *testing.T) {
	chart := `<c:chart xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart" r:id="rIdChart"/>`
	r := openDocx(t, par(run("図表の前の段落"))+par(inline(200, 100, chart)), drawnAs{{words: []model.BoxText{w("図表の前の段落", 50, 50)}}}, nil)
	got := pageOf(t, r, 1).Shapes
	if len(got) != 1 || got[0].Kind != model.KindPicture || got[0].Geometry != "chart" || !got[0].Guessed || got[0].Box.W != 200 {
		t.Errorf("shapes %+v", got)
	}
}

func TestDocxTextboxsParagraphIsNotFoundInTheBoxBesideIt(t *testing.T) {
	member := func(id string, b model.Box, first, second string) string {
		return `<wps:wsp><wps:cNvPr id="` + id + `" name="s"/><wps:spPr>` + xfrm(b) + `<a:prstGeom prst="rect"/></wps:spPr><wps:txbx><w:txbxContent>` + par(run(first)) + par(run(second)) +
			`</w:txbxContent></wps:txbx><wps:bodyPr lIns="47625" tIns="47625"/></wps:wsp>`
	}
	group := `<wpg:wgp><wpg:grpSpPr/>` + member("1", box(0, 0, 120, 50), "文字の集まり", "character (set)") + member("2", box(200, 0, 150, 50), "符号の位置は", "code point(s)") + `</wpg:wgp>`
	r := openDocx(t, par(run("図を留めた段落"), floating(box(0, 20, 350, 50), group)), drawnAs{{words: []model.BoxText{ // 「(set)」 is cut off
		w("図を留めた段落", 50, 50), w("文字の集まり", 105, 305), w("符号の位置は", 305, 305), w("character", 105, 325), w("code", 305, 325), w("point(s)", 355, 325)}}}, nil)
	pg := pageOf(t, r, 1)
	var got []model.Box
	for _, q := range pg.Paragraphs[1:] {
		got = append(got, q.Frame)
	}
	same(t, "frames", got, []model.Box{box(105, 305, 60, 16), box(105, 325, 90, 16), box(305, 305, 60, 16), box(305, 325, 130, 16)})
}

func TestDocxTableOfContentsGivenColumnByColumnIsFoundRowByRow(t *testing.T) {
	line := func(a, b, c string) string {
		return par(run(a), `<w:r><w:tab/></w:r>`, run(b), `<w:r><w:tab/></w:r>`, run(c))
	}
	r := openDocx(t, line("4.2.1", "職権記載", "108")+line("4.2.2", "職権消除", "110")+line("4.2.3", "職権修正", "111"), drawnAs{{words: []model.BoxText{
		w("4.2.1", 50, 50), w("4.2.2", 50, 80), w("職権消除........110", 120, 80), w("4.2.3", 50, 110), w("職権記載........108", 120, 50), w("職権修正........111", 120, 110)}}}, nil)
	got := pageOf(t, r, 1).Paragraphs
	for i, y := range []float64{50, 80, 110} {
		same(t, "frame", got[i].Frame, box(50, y, 220, 16))
		if !strings.Contains(got[i].Drawn, "........") {
			t.Errorf("%q is drawn as %q", got[i].Text, got[i].Drawn)
		}
	}
}

func TestDocxLineOfDotsBeforeTheTextIsSaidAsDrawn(t *testing.T) {
	r := openDocx(t, par(`<w:r><w:tab/></w:r>`, run("総則の目的を示す")), drawnAs{{words: []model.BoxText{w("..........", 50, 50), w("総則の目的を示す", 160, 50), w(".....", 50, 300)}}}, nil)
	if got := pageOf(t, r, 1).Paragraphs[0]; got.Drawn != "..........総則の目的を示す" || got.Text != "総則の目的を示す" {
		t.Errorf("%+v", got)
	}
}

func TestDocxPageNumberDoesNotTakeInTheWordBesideIt(t *testing.T) {
	page := par(`<w:fldSimple w:instr="PAGE">` + run("1") + `</w:fldSimple>`)
	for _, beside := range []string{"2024年度版", "Confidential"} {
		for _, first := range []bool{true, false} {
			foot, words := page+par(run(beside)), []model.BoxText{w("最初の頁の本文", 50, 100), w("3", 300, 770), w(beside, 400, 770)}
			if !first {
				foot, words = par(run(beside))+page, []model.BoxText{w("最初の頁の本文", 50, 100), w(beside, 50, 770), w("3", 300, 770)}
			}
			r := openDocx(t, par(run("最初の頁の本文")), drawnAs{{words: words}}, map[string]string{"footer1": "ftr|" + foot})
			same(t, beside, pageOf(t, r, 1).PageNumberBoxes, []model.Box{box(300, 770, 10, 16)})
		}
		r := openDocx(t, par(run("最初の頁の本文")), drawnAs{{words: []model.BoxText{w("最初の頁の本文", 50, 100), w(beside, 50, 770)}}}, map[string]string{"footer1": "ftr|" + page, "footer2": "ftr|" + par(run(beside))})
		if got := pageOf(t, r, 1).PageNumberBoxes; len(got) != 0 {
			t.Errorf("a page that draws only %q: page number %+v", beside, got)
		}
	}
}

func TestDocxTableWithARowThatMayBeOnEitherPageIsGuessed(t *testing.T) {
	one := func(s string) string { return row(cell(par(run(s)))) }
	two := drawnAs{{words: []model.BoxText{w("最初の行の文字", 60, 700)}}, {words: []model.BoxText{w("最後の行の文字", 60, 50)}}}
	first := pageOf(t, openDocx(t, grid(one("最初の行の文字"), one("XYZ"), one("最後の行の文字")), two, nil), 1).Tables[0]
	if !first.Guessed || len(first.Rows) != 2 {
		t.Errorf("%+v, want it guessed, with the row not drawn", first)
	}
	if got := pageOf(t, openDocx(t, grid(one("最初の行の文字"), row(cell(par())), one("最後の行の文字")), two, nil), 1).Tables[0]; got.Guessed {
		t.Errorf("%+v: a row without text leaves nothing to find", got)
	}
	together := drawnAs{{words: []model.BoxText{w("最初の行の文字", 60, 600), w("最後の行の文字", 60, 700)}}}
	if got := pageOf(t, openDocx(t, grid(one("最初の行の文字"), one("XYZ"), one("最後の行の文字")), together, nil), 1).Tables[0]; got.Guessed {
		t.Errorf("%+v: the row is between two of the page", got)
	}
}

func TestDocxListInBodyTextOfTheOutlineKeepsItsLevel(t *testing.T) {
	r := openDocx(t, par(`<w:pPr><w:outlineLvl w:val="9"/><w:numPr><w:ilvl w:val="2"/><w:numId w:val="1"/></w:numPr></w:pPr>`, run("三段目の項目")), drawnAs{{words: []model.BoxText{w("三段目の項目", 50, 50)}}}, nil)
	same(t, "level", pageOf(t, r, 1).Paragraphs[0].Level, 2)
}

func TestDocxPictureOfLinesIsNotTakenForAnotherDrawnAsLarge(t *testing.T) {
	emf := strings.Replace(picture(""), "rIdImage", "rIdLines", 1)
	r := openDocx(t, par(inline(200, 100, emf))+par(run("二つの絵の間の段落"))+par(inline(200, 100, picture(""))), drawnAs{{
		words: []model.BoxText{w("二つの絵の間の段落", 50, 200)}, pictures: []model.Box{box(50, 250, 200, 100)}}}, nil)
	got := pageOf(t, r, 1).Shapes
	same(t, "guessed", []bool{got[0].Guessed, got[1].Guessed}, []bool{true, false})
	same(t, "box", got[1].Box, box(50, 250, 200, 100))
}

func TestDocxVMLGroupHoldsItsMembersAndLines(t *testing.T) {
	text := func(s string) string {
		return `<v:textbox><w:txbxContent>` + par(run(s)) + `</w:txbxContent></v:textbox>`
	}
	group := `<w:r><w:pict><v:group id="g" style="position:absolute;margin-left:0;margin-top:0;width:225pt;height:37.5pt" coordorigin="100,0" coordsize="3000,500">` +
		`<v:rect id="a" style="position:absolute;left:100;top:0;width:1000;height:500">` + text("受付をする") + `</v:rect>` +
		`<v:rect id="b" style="position:absolute;left:2100;top:0;width:1000;height:500">` + text("審査をする") + `</v:rect>` +
		`<v:line id="l" from="1100,250" to="2100,250"><v:stroke endarrow="block" dashstyle="dash"/></v:line>` +
		`<v:shape id="c" type="#_x0000_t32" style="left:1100;top:100;width:1000;height:100;flip:x"/>` +
		`<v:shape id="p" style="left:100;top:400;width:100;height:100"><v:imagedata r:id="rIdImage"/></v:shape></v:group></w:pict></w:r>`
	r := openDocx(t, par(run("流れを示す段落"), group), drawnAs{{words: []model.BoxText{
		w("流れを示す段落", 50, 100), w("受付をする", 109.6, 304.8), w("審査をする", 309.6, 304.8)}}}, nil)
	pg := pageOf(t, r, 1)
	same(t, "shapes", pg.Shapes, []model.Shape{
		{ID: "a", Box: box(100, 300, 100, 50), Kind: model.KindShape, Group: "g", Text: "受付をする"},
		{ID: "b", Box: box(300, 300, 100, 50), Kind: model.KindShape, Group: "g", Text: "審査をする"},
		{ID: "p", Box: box(100, 340, 10, 10), Kind: model.KindPicture, Group: "g", Image: "image1.png"}})
	same(t, "lines", pg.Lines, []model.Line{
		{ID: "l", Box: box(200, 325, 100, 0), Ends: [2]model.Point{pt(200, 325), pt(300, 325)}, Path: []model.Point{pt(200, 325), pt(300, 325)}, Dashed: true, Arrow: [2]bool{false, true}, Group: "g"},
		{ID: "c", Box: box(200, 310, 100, 10), Ends: [2]model.Point{pt(300, 310), pt(200, 320)}, Path: []model.Point{pt(300, 310), pt(200, 320)}, Group: "g"}})
}

func TestDocxVMLLineIsALine(t *testing.T) {
	r := openDocx(t, par(run("線を引いた段落"), `<w:r><w:pict><v:line id="l" style="position:absolute" from="7.5pt,15pt" to="75pt,15pt"/></w:pict></w:r>`), drawnAs{{words: []model.BoxText{w("線を引いた段落", 50, 100)}}}, nil)
	pg := pageOf(t, r, 1)
	if len(pg.Shapes) != 0 || len(pg.Lines) != 1 || pg.Lines[0].Ends != [2]model.Point{pt(60, 120), pt(150, 120)} || !pg.Lines[0].Guessed {
		t.Errorf("shapes %+v, lines %+v", pg.Shapes, pg.Lines)
	}
}

const pageBreak = `<w:r><w:br w:type="page"/></w:r>`

func TestDocxListLevelIsOneWordHas(t *testing.T) {
	for given, want := range map[string]int{"-1": 0, "2": 2, "40": 8, "99999999999999999999": 8, "x": 0} {
		r := openDocx(t, par(`<w:pPr><w:numPr><w:ilvl w:val="`+given+`"/><w:numId w:val="1"/></w:numPr></w:pPr>`, run("一つの項目です")), drawnAs{{words: []model.BoxText{w("一つの項目です", 50, 50)}}}, nil)
		same(t, given, pageOf(t, r, 1).Paragraphs[0].Level, want)
	}
}

func TestDocxParagraphGoesOnPastThePageOfItsPicture(t *testing.T) {
	first, second := "段落の前半はこの頁に描かれている。", "後半は絵の頁を越えて描かれている。"
	for name, body := range map[string]string{
		"picture": par(run(first), inline(500, 700, picture("")), run(second)),
		"breaks":  par(run(first), pageBreak, pageBreak, run(second)),
	} {
		r := openDocx(t, body, drawnAs{{words: []model.BoxText{w(first, 50, 50)}}, {pictures: []model.Box{box(50, 50, 500, 700)}}, {words: []model.BoxText{w(second, 50, 50)}}}, nil)
		same(t, name+" page 1", paraTexts(pageOf(t, r, 1)), []string{first})
		same(t, name+" page 3", paraTexts(pageOf(t, r, 3)), []string{second})
	}
}

func TestDocxRowAcrossPagesHasEachCellsTextOnThePageThatDrawsIt(t *testing.T) {
	left, right := []string{"左の欄の一番目", "左の欄の二番目", "左の欄の三番目"}, []string{"右の欄の最初だ", "右の欄の真中だ", "右の欄の最後だ"}
	pars := func(ss []string) (out string) {
		for _, s := range ss {
			out += par(run(s))
		}
		return out
	}
	r := openDocx(t, grid(row(cell(pars(left)), cell(pars(right)))), drawnAs{
		{words: []model.BoxText{w(left[0], 60, 700), w(right[0], 260, 700), w(left[1], 60, 730), w(right[1], 260, 730)}},
		{words: []model.BoxText{w(left[2], 60, 50), w(right[2], 260, 50)}}}, nil)
	same(t, "page 1", pageOf(t, r, 1).Tables[0].Rows, [][]string{{left[0] + "\n" + left[1], right[0] + "\n" + right[1]}})
	same(t, "page 2", pageOf(t, r, 2).Tables[0].Rows, [][]string{{left[2], right[2]}})
}

func TestDocxPageBreakIsCountedOnce(t *testing.T) {
	bare := `<wps:wsp><wps:spPr><a:prstGeom prst="ellipse"/></wps:spPr></wps:wsp>`
	mark := par(inline(50, 20, bare))
	one, two, three := "最初の頁の段落", "次の頁の見出し", "最後の頁の見出し"
	drawn := drawnAs{{words: []model.BoxText{w(one, 50, 50)}}, {words: []model.BoxText{w(two, 50, 50)}}, {words: []model.BoxText{w(three, 50, 50)}}}
	for name, body := range map[string]string{
		"in the paragraph": par(run(one)) + par(pageBreak, run(two)) + mark + par(pageBreak, run(three)),
		"after the text":   par(run(one), pageBreak) + mark + par(pageBreak, run(three)),
		"section":          par(`<w:pPr><w:sectPr/></w:pPr>`, run(one)) + par(run(two)) + mark + par(pageBreak, run(three)),
		"section on top":   par(`<w:pPr><w:sectPr/></w:pPr>`, run(one)) + `<w:p><w:pPr><w:pageBreakBefore/></w:pPr>` + inline(50, 20, bare) + `</w:p>` + par(pageBreak, run(three)),
	} {
		r := openDocx(t, body, drawn, nil)
		var on []int
		for n := 1; n <= 3; n++ {
			for range pageOf(t, r, n).Shapes {
				on = append(on, n)
			}
		}
		same(t, name, on, []int{2})
	}
	r := openDocx(t, `<w:p><w:pPr><w:pageBreakBefore/></w:pPr>`+inline(50, 20, bare)+`</w:p>`+par(pageBreak, run(two)), drawnAs{{}, drawn[1]}, nil)
	if got := pageOf(t, r, 1).Shapes; len(got) != 1 {
		t.Errorf("a break before the first paragraph: %+v", got)
	}
}

func TestDocxPictureInTheBreaksOfASectionIsCountedWithIt(t *testing.T) {
	bare := `<wps:wsp><wps:spPr><a:prstGeom prst="ellipse"/></wps:spPr></wps:wsp>`
	r := openDocx(t, par(`<w:pPr><w:sectPr/></w:pPr>`, run("最初の頁の段落"))+par(inline(200, 100, picture("")))+par(inline(50, 20, bare))+par(pageBreak, run("最後の頁の見出し")), drawnAs{
		{words: []model.BoxText{w("最初の頁の段落", 50, 50)}}, {pictures: []model.Box{box(50, 50, 200, 100)}}, {words: []model.BoxText{w("最後の頁の見出し", 50, 50)}}}, nil)
	if got := pageOf(t, r, 2).Shapes; len(got) != 2 || got[0].Guessed || !got[1].Guessed {
		t.Errorf("page 2 shapes %+v, want the picture found and the ellipse guessed", got)
	}
}

func TestDocxMainPartIsTheOneTheFileNames(t *testing.T) {
	file := repack(t, func(name, text string) (string, string) {
		return strings.Replace(name, "word/document.xml", "word/document2.xml", 1), text
	}, map[string]string{"_rels/.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="r" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document2.xml"/></Relationships>`})
	same(t, "texts", paraTexts(pageOf(t, file, 1)), []string{"本文の段落です"})
}

func TestDocxStrictIsRefused(t *testing.T) {
	file := repack(t, func(name, text string) (string, string) {
		return name, strings.ReplaceAll(text, "http://schemas.openxmlformats.org/wordprocessingml/2006/main", "http://purl.oclc.org/ooxml/wordprocessingml/main")
	}, nil)
	if _, err := file.Page(1); err == nil || !strings.Contains(err.Error(), "Strict") {
		t.Errorf("%v, want it refused as Strict", err)
	}
}

// repack opens a docx of one paragraph, each part of it changed, with more parts.
func repack(t *testing.T, change func(name, text string) (string, string), more map[string]string) read.Reader {
	t.Helper()
	path := filepath.Join(t.TempDir(), "b.docx")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	add := func(name, text string) {
		p, err := z.Create(name)
		if err == nil {
			_, err = p.Write([]byte(text))
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	add(change("word/document.xml", `<w:document`+docxSpaces+`><w:body>`+par(run("本文の段落です"))+`</w:body></w:document>`))
	for name, text := range more {
		add(name, text)
	}
	if err := errors.Join(z.Close(), f.Close()); err != nil {
		t.Fatal(err)
	}
	r, err := read.OpenDocx(path, drawnAs{{words: []model.BoxText{w("本文の段落です", 50, 50)}}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	return r
}

func TestDocxWhatCannotBePlacedIsLeftOutWithoutACrash(t *testing.T) {
	r := openDocx(t, par(run("本文の段落です"))+`<w:tbl><w:tr><w:tc/></w:tr></w:tbl>`, drawnAs{{words: []model.BoxText{w("本文の段落です", 50, 50)}}}, nil)
	if got := pageOf(t, r, 1).Tables; len(got) != 0 {
		t.Errorf("tables %+v", got)
	}
	var none read.NoPage
	if _, err := openDocx(t, par(run("本文の段落です")), drawnAs{}, nil).Page(1); !errors.As(err, &none) {
		t.Errorf("no pages: %v, want NoPage", err)
	}
}

func TestDocxTextOfAVMLTextboxWithAPictureIsKept(t *testing.T) {
	r := openDocx(t, par(run("箱を留めた段落"), `<w:r><w:pict><v:rect id="b" style="position:absolute;width:200pt;height:150pt"><v:textbox><w:txbxContent>`+par(run("箱の中の文字"))+
		par(`<w:r><w:pict><v:shape id="p" style="width:75pt;height:37.5pt"><v:imagedata r:id="rIdImage"/></v:shape></w:pict></w:r>`)+`</w:txbxContent></v:textbox></v:rect></w:pict></w:r>`), drawnAs{
		{words: []model.BoxText{w("箱を留めた段落", 50, 100), w("箱の中の文字", 109.6, 204.8)}, pictures: []model.Box{box(110, 230, 100, 50)}}}, nil)
	got := pageOf(t, r, 1).Shapes
	if len(got) != 2 || got[0].ID != "b" || got[0].Text != "箱の中の文字" || got[1].ID != "p" || got[1].Guessed {
		t.Errorf("shapes %+v", got)
	}
}

func TestDocxVMLPictureOfLinesIsGuessed(t *testing.T) {
	old := func(rid string) string {
		return par(`<w:r><w:pict><v:shape style="width:150pt;height:75pt"><v:imagedata r:id="` + rid + `"/></v:shape></w:pict></w:r>`)
	}
	r := openDocx(t, old("rIdLines")+old("rIdImage"), drawnAs{{pictures: []model.Box{box(50, 250, 200, 100)}}}, nil)
	got := pageOf(t, r, 1).Shapes
	same(t, "guessed", []bool{got[0].Guessed, got[1].Guessed}, []bool{true, false})
}

func TestDocxHeaderCellOverTwoLinesIsDrawnAgain(t *testing.T) {
	head := `<w:tr><w:trPr><w:tblHeader/></w:trPr>` + cell(par(run("エラー番号"))) + cell(par(run("エラーとした考え方"))) + `</w:tr>`
	top := []model.BoxText{w("エラー", 60, 50), w("エラーとした考え方", 260, 50), w("番号", 60, 80)}
	r := openDocx(t, grid(head, row(cell(par(run("一行目の項目"))), cell(par(run("一行目の内容")))), row(cell(par(run("二行目の項目"))), cell(par(run("二行目の内容"))))), drawnAs{
		{words: append(top[:3:3], w("一行目の項目", 60, 110), w("一行目の内容", 260, 110))}, {words: append(top[:3:3], w("二行目の項目", 60, 110), w("二行目の内容", 260, 110))}}, nil)
	got := pageOf(t, r, 2).Tables[0]
	same(t, "rows", got.Rows, [][]string{{"エラー番号", "エラーとした考え方"}, {"二行目の項目", "二行目の内容"}})
	same(t, "top", got.Box.Y, 50.0)
}

func TestDocxAListsNumberIsTheOneThePageDrawsBeforeIt(t *testing.T) {
	listed := `<w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr></w:pPr>`
	r := openDocx(t, par(listed, run("申請を受け付ける"))+par(listed, run("内容を確認する"))+par(run("以上とする")), drawnAs{{words: []model.BoxText{
		w("①", 30, 50), w("申請を受け付ける", 50, 50), w("②", 30, 80), w("内容を確認する", 50, 80), w("※", 30, 110), w("以上とする", 50, 110)}}}, nil)
	var got []string
	for _, p := range pageOf(t, r, 1).Paragraphs {
		got = append(got, p.Label)
	}
	same(t, "labels", got, []string{"①", "②", ""})
}

func TestDocxAListInACellHasTheNumbersThePageDraws(t *testing.T) {
	listed := `<w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr></w:pPr>`
	r := openDocx(t, grid(row(cell(par(listed, run("申請を受け付ける"))+par(listed, run("内容を確認する"))), cell(par(run("窓口の担当"))))), drawnAs{{words: []model.BoxText{
		w("①", 60, 50), w("申請を受け付ける", 80, 50), w("②", 60, 80), w("内容を確認する", 80, 80), w("窓口の担当", 260, 50)}}}, nil)
	got := pageOf(t, r, 1).Tables[0]
	same(t, "rows", got.Rows, [][]string{{"① 申請を受け付ける\n② 内容を確認する", "窓口の担当"}})
	same(t, "without the numbers", got.Plain, [][]string{{"申請を受け付ける\n内容を確認する", "窓口の担当"}})
}

func TestDocxMergedCellsSpanTheRowsAndColumnsTheFileSays(t *testing.T) {
	merged := func(pr, s string) string { return `<w:tc><w:tcPr>` + pr + `</w:tcPr>` + par(run(s)) + `</w:tc>` }
	down, on := `<w:vMerge w:val="restart"/>`, `<w:vMerge/>`
	one := func(s string) string { return cell(par(run(s))) }
	r := openDocx(t, grid(row(merged(down, "平日の係"), one("情報係の者")), row(merged(on, ""), one("委託先の者")), row(merged(down, "休日の係"), one("当直の者")), row(merged(`<w:gridSpan w:val="2"/>`, "館長へ知らせる"))), drawnAs{{words: []model.BoxText{
		w("平日の係", 60, 50), w("情報係の者", 260, 50), w("委託先の者", 260, 80), w("休日の係", 60, 110), w("当直の者", 260, 110), w("館長へ知らせる", 60, 140)}}}, nil)
	var got [][3]int
	for _, r := range pageOf(t, r, 1).Tables[0].Looks {
		for _, k := range r {
			covered := 0
			if k.Covered {
				covered = 1
			}
			got = append(got, [3]int{k.Cols, k.Rows, covered})
		}
	}
	same(t, "columns, rows, covered", got, [][3]int{{1, 2, 0}, {1, 1, 0}, {1, 1, 1}, {1, 1, 0}, {1, 1, 0}, {1, 1, 0}, {2, 1, 0}, {0, 0, 1}})
}
