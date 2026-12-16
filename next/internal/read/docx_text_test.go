package read_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/read"
)

// lines draws each text on a line of its own from y 50 down, 30 pixels apart.
func lines(texts ...string) sheet {
	var s sheet
	for i, text := range texts {
		s.words = append(s.words, w(text, 50, float64(50+30*i)))
	}
	return s
}

// failing is a layout of which one answer fails.
type failing struct {
	drawnAs
	what string
}

var errDrawing = errors.New("the drawing failed")

func (f failing) Pages(p string) (int, error) {
	if f.what == "pages" {
		return 0, errDrawing
	}
	return f.drawnAs.Pages(p)
}

func (f failing) Size(p string, n int) (float64, float64, error) {
	if f.what == "size" && n == 2 {
		return 0, 0, errDrawing
	}
	return 450, float64(600 * n), nil
}

func (f failing) Words(p string, n int) ([]model.BoxText, error) {
	if f.what == "words" && n == 2 {
		return nil, errDrawing
	}
	return f.drawnAs.Words(p, n)
}

func (f failing) Pictures(p string, n int) ([]model.Box, error) {
	if f.what == "pictures" {
		return nil, errDrawing
	}
	return f.drawnAs.Pictures(p, n)
}

func TestDocxAFailingLayoutIsAnError(t *testing.T) {
	file := docxFile(t, par(run("本文の段落です"))+par(inline(10, 10, picture(""))), nil)
	for _, what := range []string{"pages", "size", "words", "pictures"} {
		r, err := read.OpenDocx(file, failing{drawnAs{lines("本文の段落です"), {}}, what})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.Page(1); !errors.Is(err, errDrawing) {
			t.Errorf("%s: %v", what, err)
		}
		r.Close()
	}
	r, err := read.OpenDocx(file, failing{drawnAs{lines("本文の段落です"), {}}, ""})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for n, h := range map[int]float64{1: 800, 2: 1600} {
		if pg := pageOf(t, r, n); pg.Number != n || pg.Height != h || !pg.Document {
			t.Errorf("page %d: number %d, height %v, document %v", n, pg.Number, pg.Height, pg.Document)
		}
	}
	var none read.NoPage
	if _, err := r.Page(0); !errors.As(err, &none) {
		t.Errorf("page 0: %v", err)
	}
	if _, err := read.OpenDocx(filepath.Join(t.TempDir(), "none.docx"), drawnAs{}); err == nil {
		t.Error("a file that is not there opens")
	}
}

// styled is a style with the properties given.
func styled(id, base, ppr, rpr string) string {
	return `<w:style w:styleId="` + id + `"><w:name w:val="` + id + `"/><w:basedOn w:val="` + base + `"/><w:pPr>` + ppr + `</w:pPr><w:rPr>` + rpr + `</w:rPr></w:style>`
}

func TestDocxMarksComeFromTheRunAndItsStyles(t *testing.T) {
	styles := `styles|` + styled("Loop", "Loop", "", `<w:vertAlign w:val="subscript"/>`) + styled("Base", "", "", `<w:strike/>`) + styled("Struck", "Base", "", "") + styled("Hid", "", "", `<w:vanish/>`)
	with := func(rpr, text string) string {
		return `<w:r><w:rPr>` + rpr + `</w:rPr><w:t>` + text + `</w:t></w:r>`
	}
	for _, c := range []struct{ what, body, drawn, want string }{
		{"strike", par(run("前の字"), with(`<w:strike/>`, "消す字")), "前の字消す字", "前の字~~消す字~~"},
		{"dstrike", par(run("前の字"), with(`<w:dstrike/>`, "消す字")), "前の字消す字", "前の字~~消す字~~"},
		{"strike off", par(run("前の字"), with(`<w:strike w:val="0"/>`, "残す字")), "前の字残す字", "前の字残す字"},
		{"strike false", par(run("前の字"), with(`<w:strike w:val="false"/>`, "残す字")), "前の字残す字", "前の字残す字"},
		{"vanish off", par(run("前の字"), with(`<w:vanish w:val="off"/>`, "残す字")), "前の字残す字", "前の字残す字"},
		{"raised", par(run("面積は三m"), with(`<w:vertAlign w:val="superscript"/>`, "2")), "面積は三m2", "面積は三m<sup>2</sup>"},
		{"lowered", par(run("水はH"), with(`<w:vertAlign w:val="subscript"/>`, "2"), run("Oという")), "水はH2Oという", "水はH<sub>2</sub>Oという"},
		{"the run's style", par(run("前の字"), with(`<w:rStyle w:val="Struck"/>`, "消す字")), "前の字消す字", "前の字~~消す字~~"},
		{"the paragraph's style", par(`<w:pPr><w:pStyle w:val="Struck"/></w:pPr>`, run("消す段落の字")), "消す段落の字", "~~消す段落の字~~"},
		{"the run over its style", par(`<w:pPr><w:pStyle w:val="Struck"/></w:pPr>`, with(`<w:strike w:val="0"/>`, "残す段落の字")), "残す段落の字", "残す段落の字"},
		{"hidden by a style", par(run("見える字は"), with(`<w:rStyle w:val="Hid"/>`, "隠れた"), run("これだけ")), "見える字はこれだけ", "見える字はこれだけ"},
		{"a style of itself", par(`<w:pPr><w:pStyle w:val="Loop"/></w:pPr>`, run("自分を継ぐ字")), "自分を継ぐ字", "<sub>自分を継ぐ字</sub>"},
	} {
		r := openDocx(t, c.body, drawnAs{lines(c.drawn)}, map[string]string{"styles": styles})
		same(t, c.what, paraTexts(pageOf(t, r, 1)), []string{c.want})
	}
}

func TestDocxTextIsReadThroughWhatWrapsIt(t *testing.T) {
	one := par(run("包まれた段落の字"))
	for what, body := range map[string]string{
		"sdt":              `<w:sdt><w:sdtPr/><w:sdtContent>` + one + `</w:sdtContent></w:sdt>`,
		"customXml":        `<w:customXml>` + one + `</w:customXml>`,
		"ins":              `<w:ins>` + one + `</w:ins>`,
		"moveTo":           `<w:moveTo>` + one + `</w:moveTo>`,
		"smartTag":         `<w:smartTag>` + one + `</w:smartTag>`,
		"Choice":           `<mc:AlternateContent><mc:Choice Requires="x">` + one + `</mc:Choice><mc:Fallback>` + par(run("古い形の段落")) + `</mc:Fallback></mc:AlternateContent>`,
		"hyperlink":        par(`<w:hyperlink>` + run("包まれた段落の字") + `</w:hyperlink>`),
		"sdt in a line":    par(`<w:sdt><w:sdtPr><w:t>x</w:t></w:sdtPr><w:sdtContent>` + run("包まれた段落の字") + `</w:sdtContent></w:sdt>`),
		"Choice in a line": par(`<mc:AlternateContent><mc:Choice Requires="x">` + run("包まれた段落の字") + `</mc:Choice><mc:Fallback>` + run("古い形") + `</mc:Fallback></mc:AlternateContent>`),
		"equation":         par(run("包まれた"), `<m:oMath xmlns:m="http://schemas.openxmlformats.org/officeDocument/2006/math"><m:r><m:t>段落の字</m:t></m:r></m:oMath>`),
		"two in a wrap":    `<w:sdt><w:sdtContent>` + one + `</w:sdtContent></w:sdt><w:bookmarkStart/>`,
	} {
		r := openDocx(t, body, drawnAs{lines("包まれた段落の字")}, nil)
		same(t, what, paraTexts(pageOf(t, r, 1)), []string{"包まれた段落の字"})
	}
}

func TestDocxSignsThatAreElements(t *testing.T) {
	for inner, want := range map[string]string{
		`<w:t>前の字</w:t><w:br/><w:t>後の字</w:t>`:            "前の字\n後の字",
		`<w:t>前の字</w:t><w:cr/><w:t>後の字</w:t>`:            "前の字\n後の字",
		`<w:t>前の字</w:t><w:ptab/><w:t>後の字</w:t>`:          "前の字\t後の字",
		`<w:t>前の字</w:t><w:noBreakHyphen/><w:t>後の字</w:t>`: "前の字-後の字",
		`<w:t>前の字</w:t><w:ruby><w:rt><w:r><w:t>あと</w:t></w:r></w:rt><w:rubyBase><w:r><w:t>後の字</w:t></w:r></w:rubyBase></w:ruby>`: "前の字後の字",
	} {
		r := openDocx(t, par(`<w:r>`+inner+`</w:r>`), drawnAs{lines("前の字後の字")}, nil)
		same(t, inner, paraTexts(pageOf(t, r, 1)), []string{want})
	}
}

func TestDocxTextMovedAwayIsStruck(t *testing.T) {
	r := openDocx(t, par(run("文の初めは"), `<w:moveFrom><w:r><w:t>移した字</w:t></w:r></w:moveFrom>`, run("残る")), drawnAs{lines("文の初めは移した字残る")}, nil)
	same(t, "texts", paraTexts(pageOf(t, r, 1)), []string{"文の初めは~~移した字~~残る"})
}

func TestDocxFieldMarksThatDoNotMatchAreHarmless(t *testing.T) {
	char := func(kind string) string { return `<w:r><w:fldChar w:fldCharType="` + kind + `"/></w:r>` }
	for what, inner := range map[string]string{
		"a stray end":      char("end") + char("separate") + run("欄の外にある字"),
		"no result":        char("begin") + `<w:r><w:instrText>TC</w:instrText></w:r>` + char("end") + run("欄の外にある字"),
		"a run holds it":   `<w:r><w:fldChar w:fldCharType="begin"/><w:instrText>X</w:instrText><w:fldChar w:fldCharType="separate"/><w:t>欄の外に</w:t><w:fldChar w:fldCharType="end"/><w:t>ある字</w:t></w:r>`,
		"text in its code": char("begin") + run("符号の字") + char("separate") + run("欄の外にある字") + char("end"),
	} {
		r := openDocx(t, par(inner), drawnAs{lines("欄の外にある字")}, nil)
		same(t, what, paraTexts(pageOf(t, r, 1)), []string{"欄の外にある字"})
	}
}

func TestDocxEndnotesComeAfterFootnotes(t *testing.T) {
	note := func(kind, attr, text string) string {
		return `<w:` + kind + attr + `>` + par(run(text)) + `</w:` + kind + `>`
	}
	r := openDocx(t, par(run("本文の段落です")), drawnAs{lines("本文の段落です", "脚にある注の字", "末にある注の字")}, map[string]string{
		"endnotes":  "endnotes|" + note("endnote", ` w:type="separator"`, "") + note("endnote", "", "末にある注の字"),
		"footnotes": "footnotes|" + note("footnote", ` w:type="normal"`, "脚にある注の字")})
	same(t, "both", paraTexts(pageOf(t, r, 1)), []string{"本文の段落です", "脚にある注の字", "末にある注の字"})
	r = openDocx(t, par(run("本文の段落です")), drawnAs{lines("本文の段落です", "末にある注の字")}, map[string]string{"endnotes": "endnotes|" + note("endnote", "", "末にある注の字")})
	same(t, "endnotes alone", paraTexts(pageOf(t, r, 1)), []string{"本文の段落です", "末にある注の字"})
}

func TestDocxAlignmentOfAStyleAndOfTheParagraph(t *testing.T) {
	styles := `styles|` + styled("Right", "", `<w:jc w:val="right"/>`, "")
	for what, c := range map[string]struct {
		ppr string
		x   float64
	}{
		"style": {`<w:pStyle w:val="Right"/>`, 500}, "over it": {`<w:pStyle w:val="Right"/><w:jc w:val="center"/>`, 275}, "end": {`<w:jc w:val="end"/>`, 500}, "left": {``, 50},
	} {
		r := openDocx(t, par(run("本文の段落です"))+`<w:p><w:pPr>`+c.ppr+`</w:pPr>`+inline(50, 20, picture(""))+`</w:p>`, drawnAs{lines("本文の段落です")}, map[string]string{"styles": styles})
		same(t, what, pageOf(t, r, 1).Shapes[0].Box.X, c.x)
	}
}

func TestDocxSectionsEachHaveTheirMargins(t *testing.T) {
	sect := func(kind, left string) string {
		return `<w:pPr><w:sectPr><w:type w:val="` + kind + `"/><w:pgMar w:top="1500" w:right="750" w:bottom="750" w:left="` + left + `"/></w:sectPr></w:pPr>`
	}
	mark := func(head string) string { return `<w:p>` + head + inline(50, 20, picture("")) + `</w:p>` }
	r := openDocx(t, par(run("本文の段落です"))+mark(sect("nextPage", "1500"))+mark(sect("continuous", "3000"))+mark(""), drawnAs{lines("本文の段落です"), {}}, nil)
	one, two := pageOf(t, r, 1).Shapes, pageOf(t, r, 2).Shapes
	if len(one) != 2 || len(two) != 1 {
		t.Fatalf("page 1 %+v, page 2 %+v, want the last section alone on page 2", one, two)
	}
	same(t, "left", []float64{one[0].Box.X, one[1].Box.X, two[0].Box.X}, []float64{100, 200, 50})
	same(t, "top", two[0].Box.Y, 50.0)
}

func TestDocxTableReadThroughWhatWrapsItsRowsAndCells(t *testing.T) {
	c := func(s string) string { return cell(par(run(s))) }
	for what, rows := range map[string]string{
		"sdt":       `<w:sdt><w:sdtContent><w:tr>` + `<w:sdt><w:sdtContent>` + c("左の欄の字") + `</w:sdtContent></w:sdt>` + c("右の欄の字") + `</w:tr></w:sdtContent></w:sdt>`,
		"ins":       `<w:ins>` + row(c("左の欄の字"), c("右の欄の字")) + `</w:ins>`,
		"customXml": `<w:customXml><w:tr><w:customXml>` + c("左の欄の字") + `</w:customXml>` + c("右の欄の字") + `</w:tr></w:customXml>`,
	} {
		r := openDocx(t, grid(rows), drawnAs{{words: []model.BoxText{w("左の欄の字", 60, 50), w("右の欄の字", 260, 50)}}}, nil)
		same(t, what, pageOf(t, r, 1).Tables[0].Rows, [][]string{{"左の欄の字", "右の欄の字"}})
	}
}

func TestDocxCellsOfManyParagraphsAndOddSpans(t *testing.T) {
	span := func(n, s string) string {
		return `<w:tc><w:tcPr><w:gridSpan w:val="` + n + `"/></w:tcPr>` + par(run(s)) + `</w:tc>`
	}
	r := openDocx(t, grid(row(cell(par(run("一つ目の段落")), par(), par(run("二つ目の段落"))), cell(par(run("右の欄の字")))),
		`<w:tr><w:trPr><w:gridBefore w:val="2"/></w:trPr>`+cell(par(run("三列目の字")))+`</w:tr>`, row(span("0", "零の幅の字"), span("-3", "負の幅の字"))), drawnAs{{words: []model.BoxText{
		w("一つ目の段落", 60, 50), w("二つ目の段落", 60, 80), w("右の欄の字", 260, 50), w("三列目の字", 460, 110), w("零の幅の字", 60, 140), w("負の幅の字", 260, 140)}}}, nil)
	pg := pageOf(t, r, 1)
	same(t, "rows", pg.Tables[0].Rows, [][]string{{"一つ目の段落\n二つ目の段落", "右の欄の字"}, {"", "", "三列目の字"}, {"零の幅の字", "負の幅の字"}})
	r = openDocx(t, grid(row(span("900", "とても広い欄"))), drawnAs{lines("とても広い欄")}, nil)
	same(t, "columns", len(pageOf(t, r, 1).Tables[0].Rows[0]), 63)
}

func TestDocxTableInACellIsATableOfItsOwn(t *testing.T) {
	inner := grid(row(cell(par(run("内の表の字"))), cell(par(run("内の右の字")))))
	r := openDocx(t, grid(row(cell(par(run("外の表の字")), inner, par()), cell(par(run("外の右の字"))))), drawnAs{{words: []model.BoxText{
		w("外の表の字", 60, 50), w("外の右の字", 260, 50), w("内の表の字", 70, 80), w("内の右の字", 170, 80)}}}, nil)
	got := pageOf(t, r, 1).Tables
	if len(got) != 2 || got[0].ID == got[1].ID {
		t.Fatalf("tables %+v", got)
	}
	same(t, "outer", got[0].Rows, [][]string{{"外の表の字", "外の右の字"}})
	same(t, "inner", got[1].Rows, [][]string{{"内の表の字", "内の右の字"}})
}
