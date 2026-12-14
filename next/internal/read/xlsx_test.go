package read_test

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/read"
)

// The expected pages are what the first implementation's reader gives for testdata/book.

func openBook(t *testing.T, replace ...map[string]string) read.Reader {
	t.Helper()
	r, err := read.Open(zipDir(t, "book", ".xlsx", replace...))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	return r
}

func TestXlsxCountTitlesHidden(t *testing.T) {
	r := openBook(t)
	if n, err := r.Count(); err != nil || n != 3 {
		t.Errorf("Count() = %d, %v; want 3", n, err)
	}
	if got, err := r.Titles(); err != nil || !slices.Equal(got, []string{"Data", "Secret（非表示）", "Chart1"}) {
		t.Errorf("Titles() = %q, %v", got, err)
	}
	if got, err := r.Hidden(); err != nil || !slices.Equal(got, []int{2}) {
		t.Errorf("Hidden() = %v, %v; want [2]", got, err)
	}
	_, err := r.Page(4)
	var np read.NoPage
	if !errors.As(err, &np) || np != (read.NoPage{Kind: "sheet", Number: 4, Count: 3}) {
		t.Errorf("Page(4) error = %v", err)
	}
	if data, ok, err := r.Image("image1.png"); err != nil || !ok || string(data) != "pixels" {
		t.Errorf("Image(image1.png) = %q, %v, %v", data, ok, err)
	}
}

type cellText struct {
	Row, Col int
	Text     string
}

func texts(c *model.Cells) []cellText {
	var out []cellText
	for _, k := range c.Text.Keys() {
		v, _ := c.Text.Get(k)
		out = append(out, cellText{k.Row, k.Col, v})
	}
	return out
}

func TestXlsxCells(t *testing.T) {
	pg, err := openBook(t).Page(1)
	if err != nil {
		t.Fatal(err)
	}
	c := pg.Cells
	if c == nil {
		t.Fatal("no cells")
	}
	if c.Name != "Data" || c.Hidden || pg.Name != "Data" {
		t.Errorf("Name, Hidden = %q, %v", c.Name, c.Hidden)
	}
	want := []cellText{
		{0, 0, "見出し"}, {0, 1, "inline"}, {0, 2, "2.28"}, {0, 3, "2023-03-15"}, {0, 4, "令和5年3月15日"}, {0, 5, "昭和62年8月11日"},
		{0, 6, "5.00 days"}, {0, 7, "formula text"}, {0, 8, "1"}, {0, 9, "#DIV/0!"},
		{1, 1, "Rich text"}, {1, 2, "padded & spaced"}, {1, 4, "昭和62年8月11日"}, {1, 5, "1927-05-18"}, {1, 6, "平成29年9月22日"},
		{2, 0, "7"}, {3, 1, "-0.1"}, {3, 2, "0.125"},
	}
	if got := texts(c); !slices.Equal(got, want) {
		t.Errorf("text:\n got %v\nwant %v", got, want)
	}
	if !slices.Equal(c.Border.Keys(), []model.Cell{{Row: 1, Col: 0}}) {
		t.Errorf("border cells = %v", c.Border.Keys())
	}
	if s, _ := c.Border.Get(model.Cell{Row: 1, Col: 0}); s != (model.Sides{Left: "thin", Bottom: "double"}) {
		t.Errorf("border of A2 = %+v", s)
	}
	if !slices.Equal(c.Merged.Keys(), []model.Cell{{Row: 4, Col: 0}, {Row: 4, Col: 4}}) {
		t.Errorf("merged = %v", c.Merged.Keys())
	}
	if end, _ := c.Merged.Get(model.Cell{Row: 4, Col: 0}); end != (model.Cell{Row: 5, Col: 2}) {
		t.Errorf("A5 merged to %v", end)
	}
	if end, _ := c.Merged.Get(model.Cell{Row: 4, Col: 4}); end != (model.Cell{Row: 4, Col: 4}) {
		t.Errorf("E5 merged to %v", end)
	}
	// Column D is 12.5 digits of 7 px, 87.5 rounded to even; E is 3.5 digits, 24.5 rounded to even. The page
	// stretches to a line anchored beyond the cells in use.
	if want := []float64{0, 70, 70, 70, 158, 182, 189, 253, 317, 381, 445, 509, 573, 637}; !slices.Equal(c.Xs, want) {
		t.Errorf("Xs = %v, want %v", c.Xs, want)
	}
	if want := []float64{0, 40, 60, 60, 70, 90, 110, 130, 150, 170, 190, 210, 230, 250, 270, 290, 310, 330, 350, 370, 390, 410}; !slices.Equal(c.Ys, want) {
		t.Errorf("Ys = %v, want %v", c.Ys, want)
	}
	if pg.Width != 637 || pg.Height != 410 {
		t.Errorf("size = %v x %v", pg.Width, pg.Height)
	}
}

func TestXlsxOverTheCells(t *testing.T) {
	pg, err := openBook(t).Page(1)
	if err != nil {
		t.Fatal(err)
	}
	want := &model.Page{
		Number: 1, Width: 637, Height: 410, Name: "Data", Cells: pg.Cells,
		Paragraphs: []model.Paragraph{
			{Frame: box(10, 40, 60, 40), Text: "Step 1", Owner: "2"},
			{Frame: box(10, 40, 60, 40), Text: "detail", Level: 2, Owner: "2"},
			{Frame: box(5, 165, 60, 70), Text: "Side", Owner: "5"},
			{Frame: box(189, 0, 64, 30), Text: "Yes", Owner: "7"},
		},
		Shapes: []model.Shape{
			{ID: "2", Box: box(10, 40, 60, 40), Kind: model.KindShape, Text: "Step 1\ndetail", Geometry: "flowChartProcess"},
			{ID: "3", Box: box(158, 0, 100, 50), Kind: model.KindPicture, Image: "image1.png"},
			{ID: "4", Box: box(70, 70, 88, 80), Kind: model.KindPicture, Geometry: "chart"},
			{ID: "5", Box: box(5, 165, 60, 70), Kind: model.KindShape, Text: "Side", Geometry: "rect", FrameOnly: true}, // turned onto its side within its anchor
			{ID: "7", Box: box(189, 0, 64, 30), Kind: model.KindShape, Text: "Yes", Geometry: "ellipse", Group: "6"},
			{ID: "noid-1", Box: box(189, 30, 32, 30), Kind: model.KindShape, Geometry: "rect", Group: "6"},
		},
		Lines: []model.Line{
			{ID: "8", Box: box(253, 0, 64, 60), Ends: [2]model.Point{pt(253, 60), pt(317, 0)}, Path: []model.Point{pt(253, 60), pt(317, 60), pt(317, 0)},
				Connects: [2]string{"7", ""}, Arrow: [2]bool{false, true}, Group: "6"},
			{ID: "10", Box: box(574, 390, 10, 10), Ends: [2]model.Point{pt(574, 390), pt(584, 400)}, Path: []model.Point{pt(574, 390), pt(584, 400)}},
		},
	}
	comparePages(t, pg, want)
}

func TestXlsxHiddenSheet(t *testing.T) {
	pg, err := openBook(t).Page(2)
	if err != nil {
		t.Fatal(err)
	}
	c := pg.Cells
	if !c.Hidden || c.Text.Len() != 0 || !slices.Equal(c.Xs, []float64{0, 63, 126}) || !slices.Equal(c.Ys, []float64{0, 18, 36}) {
		t.Errorf("hidden sheet: hidden %v, %d texts, Xs %v, Ys %v", c.Hidden, c.Text.Len(), c.Xs, c.Ys)
	}
}

func TestXlsxChartSheet(t *testing.T) {
	pg, err := openBook(t).Page(3)
	if err != nil {
		t.Fatal(err)
	}
	comparePages(t, pg, &model.Page{Number: 3, Width: 960, Height: 600, Name: "Chart1",
		Shapes: []model.Shape{{ID: "2", Box: box(0, 0, 960, 600), Kind: model.KindPicture, Geometry: "chart"}}})
}

func TestXlsxDate1904(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "book", "xl", "workbook.xml"))
	if err != nil {
		t.Fatal(err)
	}
	wb := strings.Replace(string(data), "<workbookPr/>", `<workbookPr date1904="1"/>`, 1)
	pg, err := openBook(t, map[string]string{"xl/workbook.xml": wb}).Page(1)
	if err != nil {
		t.Fatal(err)
	}
	for cell, want := range map[model.Cell]string{{Row: 0, Col: 3}: "2027-03-16", {Row: 0, Col: 4}: "令和9年3月16日", {Row: 0, Col: 5}: "平成3年8月12日",
		{Row: 1, Col: 5}: "1931-05-19", {Row: 1, Col: 6}: "令和3年9月23日"} {
		if got, _ := pg.Cells.Text.Get(cell); got != want {
			t.Errorf("%v = %q, want %q", cell, got, want)
		}
	}
}

func TestXlsxWithoutSharedStrings(t *testing.T) {
	sheet := `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="2"><c r="C2"><v>1</v></c></row></sheetData></worksheet>`
	pg, err := openBook(t, map[string]string{"xl/sharedStrings.xml": "", "xl/worksheets/sheet1.xml": sheet, "xl/worksheets/_rels/sheet1.xml.rels": ""}).Page(1)
	if err != nil {
		t.Fatal(err)
	}
	if got := texts(pg.Cells); !reflect.DeepEqual(got, []cellText{{1, 2, "1"}}) {
		t.Errorf("text = %v", got)
	}
	if !slices.Equal(pg.Cells.Xs, []float64{0, 64, 128, 192, 256}) || !slices.Equal(pg.Cells.Ys, []float64{0, 18, 36, 54}) {
		t.Errorf("Xs %v, Ys %v", pg.Cells.Xs, pg.Cells.Ys)
	}
}

func TestXlsxShowsNumbersUnderTheirFormats(t *testing.T) {
	styles := `<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><numFmts><numFmt numFmtId="176" formatCode="#,##0;&quot;△&quot;#,##0"/>` +
		`<numFmt numFmtId="177" formatCode="#,##0.0_ "/><numFmt numFmtId="178" formatCode=";;;"/><numFmt numFmtId="179"/><numFmt numFmtId="15" formatCode="0.00"/></numFmts>` +
		`<fonts><font><sz val="11"/><name val="Calibri"/></font></fonts><borders><border/></borders><cellXfs><xf numFmtId="0"/><xf numFmtId="176"/><xf numFmtId="177"/>` +
		`<xf numFmtId="178"/><xf numFmtId="3"/><xf numFmtId="20"/><xf numFmtId="14"/><xf numFmtId="179"/><xf numFmtId="15"/></cellXfs><dxfs><dxf><numFmt numFmtId="14" formatCode="0.00%"/></dxf></dxfs></styleSheet>`
	sheet := `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1"><c r="A1" s="1"><v>205349</v></c><c r="B1" s="1" t="n"><v>-1234</v></c>` +
		`<c r="C1" s="2"><v>90</v></c><c r="D1" s="4"><f>1+1</f><v>1980</v></c><c r="E1" s="1" t="str"><v>1234</v></c><c r="F1"><v>205349</v></c><c r="G1" s="5"><v>0.25</v></c>` +
		`<c r="H1" s="3"><v>7</v></c></row><row r="2"><c r="A2" t="str"><v>x</v></c><c r="B2" s="6"><v>45079</v></c><c r="C2" s="7"><v>5.5</v></c><c r="D2" s="8"><v>45000</v></c></row><row r="3"><c r="I3" t="str"><v>the last</v></c></row></sheetData></worksheet>`
	pg, err := openBook(t, map[string]string{"xl/styles.xml": styles, "xl/worksheets/sheet1.xml": sheet, "xl/worksheets/_rels/sheet1.xml.rels": ""}).Page(1)
	if err != nil {
		t.Fatal(err)
	}
	want := []cellText{{0, 0, "205,349"}, {0, 1, "△1,234"}, {0, 2, "90.0"}, {0, 3, "1,980"}, {0, 4, "1234"}, {0, 5, "205349"}, {0, 6, "0.25"}, {1, 0, "x"}, {1, 1, "2023-06-02"}, {1, 2, "5.5"}, {1, 3, "45000.00"}, {2, 8, "the last"}}
	if got := texts(pg.Cells); !slices.Equal(got, want) {
		t.Errorf("text:\n got %v\nwant %v", got, want)
	}
	if want := (model.Cell{Row: 3, Col: 9}); pg.Cells.Used != want {
		t.Errorf("Used = %v, want %v", pg.Cells.Used, want)
	}
	sheet = `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1"><c r="H1" s="3"><v>7</v></c></row></sheetData></worksheet>`
	if pg, err = openBook(t, map[string]string{"xl/styles.xml": styles, "xl/worksheets/sheet1.xml": sheet, "xl/worksheets/_rels/sheet1.xml.rels": ""}).Page(1); err != nil {
		t.Fatal(err)
	}
	if want := (model.Cell{Row: 1, Col: 8}); pg.Cells.Used != want {
		t.Errorf("Used = %v, want %v: the cell holds a number its format does not show", pg.Cells.Used, want)
	}
}

func TestXlsxReadsNumberFormatsInAlternateContent(t *testing.T) {
	format := func(code string) string { return `<numFmt numFmtId="176" formatCode="` + code + `"/>` }
	either := func(choice, fallback string) string {
		return `<mc:AlternateContent><mc:Choice Requires="x">` + choice + `</mc:Choice><mc:Fallback>` + fallback + `</mc:Fallback></mc:AlternateContent>`
	}
	for what, formats := range map[string]string{
		"a format":     `<numFmts>` + either(format("0"), format("#,##0.0")) + `</numFmts>`,
		"the list":     either(`<numFmts>`+format("0")+`</numFmts>`, `<numFmts>`+format("#,##0.0")+`</numFmts>`),
		"another kind": `<numFmts><other/>` + format("#,##0.0") + `</numFmts>`,
	} {
		styles := `<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006">` + formats +
			`<fonts><font><name val="Calibri"/></font></fonts><borders><border/></borders><cellXfs><xf numFmtId="176"/></cellXfs></styleSheet>`
		sheet := `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1"><c r="A1"><v>205349</v></c></row></sheetData></worksheet>`
		pg, err := openBook(t, map[string]string{"xl/styles.xml": styles, "xl/worksheets/sheet1.xml": sheet, "xl/worksheets/_rels/sheet1.xml.rels": ""}).Page(1)
		if err != nil {
			t.Errorf("%s: %v", what, err)
			continue
		}
		if got := texts(pg.Cells); !slices.Equal(got, []cellText{{0, 0, "205,349.0"}}) {
			t.Errorf("%s: text = %v", what, got)
		}
	}
}

func TestXlsxMalformedIsAnError(t *testing.T) {
	sheet := func(cells string) string {
		return `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1">` + cells + `</row></sheetData></worksheet>`
	}
	for name, replace := range map[string]map[string]string{
		"no shared string":   {"xl/worksheets/sheet1.xml": sheet(`<c r="A1" t="s"><v>9</v></c>`)},
		"no cell format":     {"xl/worksheets/sheet1.xml": sheet(`<c r="A1" s="99"><v>1</v></c>`)},
		"a number that isnt": {"xl/worksheets/sheet1.xml": sheet(`<c r="A1" s="x"><v>1</v></c>`)},
		"no sheetData":       {"xl/worksheets/sheet1.xml": `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"/>`},
		"no styles":          {"xl/styles.xml": ""},
		"not XML":            {"xl/worksheets/sheet1.xml": "<worksheet"},
	} {
		if _, err := openBook(t, replace).Page(1); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestOpenNamesTheFormatsItReads(t *testing.T) {
	for _, path := range []string{"notes.txt", "README"} {
		_, err := read.Open(path)
		if err == nil || !strings.Contains(err.Error(), ".docx, .pptx, .xlsx, .xlsm") {
			t.Errorf("Open(%q) error = %v", path, err)
		}
	}
	if _, err := read.Open("notes.docx"); err == nil || !strings.Contains(err.Error(), "notes.docx has no pages until it is laid out") {
		t.Errorf("Open of a docx with no layout: %v", err)
	}
	if _, err := read.Open(filepath.Join(t.TempDir(), "missing.xlsx")); err == nil {
		t.Error("Open of a missing file gave no error")
	}
}

// turnedRect is a sheet whose drawing holds one rect anchored (100,100)-(165,290) px, turned rot.
func turnedRect(t *testing.T, rot string) model.Box {
	t.Helper()
	at := func(x, y int) string {
		return "<xdr:col>0</xdr:col><xdr:colOff>" + strconv.Itoa(x*9525) + "</xdr:colOff><xdr:row>0</xdr:row><xdr:rowOff>" + strconv.Itoa(y*9525) + "</xdr:rowOff>"
	}
	drawing := `<xdr:wsDr xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main">` +
		`<xdr:twoCellAnchor><xdr:from>` + at(100, 100) + `</xdr:from><xdr:to>` + at(165, 290) + `</xdr:to>` +
		`<xdr:sp><xdr:nvSpPr><xdr:cNvPr id="2" name="r"/><xdr:cNvSpPr/></xdr:nvSpPr><xdr:spPr><a:xfrm rot="` + rot + `"><a:off x="0" y="0"/>` +
		`<a:ext cx="` + strconv.Itoa(190*9525) + `" cy="` + strconv.Itoa(65*9525) + `"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></xdr:spPr></xdr:sp>` +
		`<xdr:clientData/></xdr:twoCellAnchor></xdr:wsDr>`
	pg, err := openBook(t, map[string]string{"xl/drawings/drawing1.xml": drawing}).Page(1)
	if err != nil {
		t.Fatal(err)
	}
	if len(pg.Shapes) != 1 {
		t.Fatalf("shapes %+v", pg.Shapes)
	}
	return pg.Shapes[0].Box
}

// Excel saves a rect turned 64° with the anchor holding its outline sideways: the box is the rect before turning,
// 190×65 about the anchor's center, which turned 64° covers 141.7×199.3 as Excel draws it.
func TestXlsxTurned64HoldsTheOutlineSideways(t *testing.T) {
	b := turnedRect(t, "3840000")
	if want := box(37.5, 162.5, 190, 65); b != want {
		t.Fatalf("box %+v, want %+v", b, want)
	}
	turn := 64.0 * math.Pi / 180
	w := b.W*math.Abs(math.Cos(turn)) + b.H*math.Abs(math.Sin(turn))
	h := b.W*math.Abs(math.Sin(turn)) + b.H*math.Abs(math.Cos(turn))
	if math.Abs(w-141.7) > 0.05 || math.Abs(h-199.3) > 0.05 {
		t.Errorf("turned covers %.1f×%.1f, want 141.7×199.3", w, h)
	}
}

// Turned 347°, Excel keeps the anchor as the outline before turning.
func TestXlsxTurned347KeepsTheAnchor(t *testing.T) {
	if b, want := turnedRect(t, "20820000"), box(100, 100, 65, 190); b != want {
		t.Errorf("box %+v, want %+v", b, want)
	}
}

// A width and a fill on every column, and cells with neither text nor a border at the last column and the last row,
// leave the sheet as wide and as tall as the cells with text or a border, and the one column and row after them
// every sheet has.
func TestXlsxSheetFormattedToTheLastColumn(t *testing.T) {
	sheet := `<?xml version="1.0" encoding="UTF-8"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetFormatPr defaultRowHeight="15"/>
<cols><col min="1" max="16384" width="10" style="5"/></cols>
<sheetData><row r="1" spans="1:16384"><c r="A1"><v>1</v></c><c r="XFD1" s="5"/></row>
<row r="2" spans="1:16384"><c r="B2" s="2"/><c r="XFC2" s="5"/></row>
<row r="1048576" s="5" customFormat="1"><c r="A1048576" s="5"/></row></sheetData></worksheet>`
	pg, err := openBook(t, map[string]string{"xl/worksheets/sheet2.xml": sheet}).Page(2)
	if err != nil {
		t.Fatal(err)
	}
	if want := []float64{0, 70, 140, 210}; !slices.Equal(pg.Cells.Xs, want) || pg.Width != 210 {
		t.Errorf("Xs = %v, width %v; want %v, 210", pg.Cells.Xs, pg.Width, want)
	}
	if want := []float64{0, 20, 40, 60}; !slices.Equal(pg.Cells.Ys, want) || pg.Height != 60 {
		t.Errorf("Ys = %v, height %v; want %v, 60", pg.Cells.Ys, pg.Height, want)
	}
}

func TestXlsxAHiddenShapeFarOffDoesNotStretchThePage(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "book", "xl", "drawings", "drawing1.xml"))
	if err != nil {
		t.Fatal(err)
	}
	far := `<xdr:twoCellAnchor><xdr:from><xdr:col>40</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>100</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:from>` +
		`<xdr:to><xdr:col>41</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>101</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:to>` +
		`<xdr:sp><xdr:nvSpPr><xdr:cNvPr id="99" name="far" hidden="1"/><xdr:cNvSpPr/></xdr:nvSpPr><xdr:spPr><a:prstGeom prst="rect"/></xdr:spPr></xdr:sp><xdr:clientData/></xdr:twoCellAnchor>`
	drawing := strings.Replace(string(raw), "</xdr:wsDr>", far+"</xdr:wsDr>", 1)
	pg, err := openBook(t, map[string]string{"xl/drawings/drawing1.xml": drawing}).Page(1)
	if err != nil {
		t.Fatal(err)
	}
	if pg.Width != 637 || pg.Height != 410 {
		t.Errorf("size = %v x %v, want 637 x 410", pg.Width, pg.Height)
	}
	sheet, err := os.ReadFile(filepath.Join("testdata", "book", "xl", "worksheets", "sheet1.xml"))
	if err != nil {
		t.Fatal(err)
	}
	hiddenOn := strings.Replace(string(sheet), "</cols>", `<col min="14" max="16384" hidden="1"/></cols>`, 1) // columns N on are hidden
	pg, err = openBook(t, map[string]string{"xl/drawings/drawing1.xml": drawing, "xl/worksheets/sheet1.xml": hiddenOn}).Page(1)
	if err != nil {
		t.Fatal(err)
	}
	if len(pg.Cells.Xs) != 14 {
		t.Errorf("%d column edges, want 14 as without the hidden shape", len(pg.Cells.Xs))
	}
}

// callout reads one shape of the given preset in a 200×100 box at (100, 100), with the attributes and adjustments
// given, and returns where its tail ends, or nil.
func callout(t *testing.T, prst, xfrm, gd string) *model.Point {
	t.Helper()
	at := func(x, y int) string {
		return "<xdr:col>0</xdr:col><xdr:colOff>" + strconv.Itoa(x*9525) + "</xdr:colOff><xdr:row>0</xdr:row><xdr:rowOff>" + strconv.Itoa(y*9525) + "</xdr:rowOff>"
	}
	drawing := `<xdr:wsDr xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main">` +
		`<xdr:twoCellAnchor><xdr:from>` + at(100, 100) + `</xdr:from><xdr:to>` + at(300, 200) + `</xdr:to>` +
		`<xdr:sp><xdr:nvSpPr><xdr:cNvPr id="2" name="c"/><xdr:cNvSpPr/></xdr:nvSpPr><xdr:spPr><a:xfrm ` + xfrm + `/>` +
		`<a:prstGeom prst="` + prst + `"><a:avLst>` + gd + `</a:avLst></a:prstGeom></xdr:spPr>` +
		`<xdr:txBody><a:bodyPr/><a:p><a:r><a:t>note</a:t></a:r></a:p></xdr:txBody></xdr:sp>` +
		`<xdr:clientData/></xdr:twoCellAnchor></xdr:wsDr>`
	pg, err := openBook(t, map[string]string{"xl/drawings/drawing1.xml": drawing}).Page(1)
	if err != nil {
		t.Fatal(err)
	}
	if len(pg.Shapes) != 1 {
		t.Fatalf("shapes %+v", pg.Shapes)
	}
	return pg.Shapes[0].Tip
}

// A callout's tail ends at adj1 and adj2 from its centre, as parts of its width and height, after its flips; a
// callout that leaves them out takes its preset's -20833 and 62500. A tail that ends inside the box, and a shape
// that is not a callout, give none.
func TestXlsxCalloutTip(t *testing.T) {
	gd := `<a:gd name="adj1" fmla="val -75000"/><a:gd name="adj2" fmla="val 100000"/>`
	near := func(p *model.Point, x, y float64) bool {
		return p != nil && math.Abs(p.X-x) < 0.01 && math.Abs(p.Y-y) < 0.01
	}
	cases := []struct {
		name, prst, xfrm, gd string
		x, y                 float64
	}{
		{"given", "wedgeRectCallout", "", gd, 50, 250},
		{"left, level", "wedgeRectCallout", "", `<a:gd name="adj1" fmla="val -75000"/><a:gd name="adj2" fmla="val 0"/>`, 50, 150},
		{"up, centred", "wedgeRectCallout", "", `<a:gd name="adj1" fmla="val 0"/><a:gd name="adj2" fmla="val -100000"/>`, 200, 50},
		{"rect's preset", "wedgeRectCallout", "", "", 158.334, 212.5},
		{"round rect's preset", "wedgeRoundRectCallout", "", "", 158.334, 212.5},
		{"ellipse's preset", "wedgeEllipseCallout", "", "", 158.334, 212.5},
		{"cloud's preset", "cloudCallout", "", "", 158.334, 212.5},
		{"flipped across", "wedgeEllipseCallout", `flipH="1"`, gd, 350, 250},
		{"flipped down", "cloudCallout", `flipV="1"`, gd, 50, 50},
	}
	for _, c := range cases {
		if tip := callout(t, c.prst, c.xfrm, c.gd); !near(tip, c.x, c.y) {
			t.Errorf("%s: tip %+v, want (%v, %v)", c.name, tip, c.x, c.y)
		}
	}
	if tip := callout(t, "wedgeRectCallout", "", `<a:gd name="adj1" fmla="val 0"/><a:gd name="adj2" fmla="val 20000"/>`); tip != nil {
		t.Errorf("tail inside the box: tip %+v", *tip)
	}
	if tip := callout(t, "rect", "", gd); tip != nil {
		t.Errorf("rect: tip %+v", *tip)
	}
}

func TestIsDocument(t *testing.T) {
	for path, want := range map[string]bool{"a.docx": true, "A.DOCX": true, "a.docx.pptx": false, "a.docx/b.xlsx": false, "docx": false} {
		if got := read.IsDocument(path); got != want {
			t.Errorf("IsDocument(%q) = %v", path, got)
		}
	}
}
