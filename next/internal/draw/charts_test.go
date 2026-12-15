package draw

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"fmt"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/ooxml"
	"github.com/marromugi/docslice/internal/read"
)

const chartNS = `xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"`

// barChart is a chart of one bar in the color, whose plot area has no fill; filled puts a white fill under it all,
// and without it the chart says it has none.
func barChart(color string, filled bool) string {
	fill := `<a:noFill/>`
	if filled {
		fill = `<a:solidFill><a:srgbClr val="FFFFFF"/></a:solidFill>`
	}
	return `<c:chartSpace ` + chartNS + `><c:chart><c:autoTitleDeleted val="1"/><c:plotArea><c:layout/><c:barChart><c:barDir val="col"/><c:grouping val="clustered"/>` +
		`<c:ser><c:idx val="0"/><c:order val="0"/><c:spPr><a:solidFill><a:srgbClr val="` + color + `"/></a:solidFill></c:spPr>` +
		`<c:val><c:numRef><c:f>Data!$A$1:$A$1</c:f><c:numCache><c:ptCount val="1"/><c:pt idx="0"><c:v>5</c:v></c:pt></c:numCache></c:numRef></c:val></c:ser>` +
		`<c:axId val="1"/><c:axId val="2"/></c:barChart>` +
		`<c:catAx><c:axId val="1"/><c:scaling/><c:delete val="1"/><c:axPos val="b"/><c:crossAx val="2"/></c:catAx>` +
		`<c:valAx><c:axId val="2"/><c:scaling><c:min val="0"/></c:scaling><c:delete val="1"/><c:axPos val="l"/><c:crossAx val="1"/></c:valAx><c:spPr><a:noFill/></c:spPr></c:plotArea></c:chart>` +
		`<c:spPr>` + fill + `</c:spPr></c:chartSpace>`
}

const (
	greenPart = "xl/charts/green.xml"
	bluePart  = "xl/charts/blue & co.xml"
	redPart   = "xl/charts/red.xml"
	dataSheet = "xl/worksheets/data.xml"
	shown     = "xl/worksheets/shown.xml"
	shownOver = "xl/drawings/shown.xml"
	hidRows   = `<row r="1" hidden="1"/><row r="2" hidden="1"/>`
)

// chartBook is a workbook of a hidden sheet Data with a green chart, a sheet Notes with nothing over it, and the sheet
// Shown, open, whose rows 1 and 2 and column A are hidden, with a value in every cell under its red chart and none
// under its blue one. Shown's drawing holds the blue chart, which is rId2 there, a rectangle, a diagram, and the red
// chart, which is rId1 and has no fill. change, when given, changes the parts before they are written.
func chartBook(t *testing.T, change ...func(parts map[string]string)) string {
	t.Helper()
	between := func(col, row, toCol, toRow int, inner string) string {
		return `<xdr:twoCellAnchor>` + anchorCell("from", col, row) + anchorCell("to", toCol, toRow) + inner + `<xdr:clientData/></xdr:twoCellAnchor>`
	}
	frame := func(uri, inner string) string {
		return `<xdr:graphicFrame macro=""><xdr:nvGraphicFramePr><xdr:cNvPr id="5" name="f"/><xdr:cNvGraphicFramePr/></xdr:nvGraphicFramePr><xdr:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/></xdr:xfrm>` +
			`<a:graphic><a:graphicData uri="` + uri + `">` + inner + `</a:graphicData></a:graphic></xdr:graphicFrame>`
	}
	chart := func(id string) string {
		return frame(ooxml.C, `<c:chart xmlns:c="`+ooxml.C+`" r:id="`+id+`"/>`)
	}
	rect := `<xdr:sp macro="" textlink=""><xdr:nvSpPr><xdr:cNvPr id="9" name="r"/><xdr:cNvSpPr/></xdr:nvSpPr><xdr:spPr><a:prstGeom prst="rect"><a:avLst/></a:prstGeom>` +
		`<a:solidFill><a:srgbClr val="FFFF00"/></a:solidFill></xdr:spPr></xdr:sp>`
	rel := func(id int, kind, target string) string {
		return fmt.Sprintf(`<Relationship Id="rId%d" Type="%s/%s" Target="%s"/>`, id, relNS, kind, target)
	}
	var rows strings.Builder
	for r := 3; r <= 12; r++ {
		fmt.Fprintf(&rows, `<row r="%d">`, r)
		for _, c := range "BCDEF" {
			fmt.Fprintf(&rows, `<c r="%c%d" t="inlineStr"><is><t>under</t></is></c>`, c, r)
		}
		rows.WriteString(`</row>`)
	}
	types := `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/>`
	for _, k := range [][2]string{{"workbook.xml", "spreadsheetml.sheet.main"}, {"styles.xml", "spreadsheetml.styles"},
		{"worksheets/data.xml", "spreadsheetml.worksheet"}, {"worksheets/notes.xml", "spreadsheetml.worksheet"}, {"worksheets/shown.xml", "spreadsheetml.worksheet"},
		{"drawings/data.xml", "drawing"}, {"drawings/shown.xml", "drawing"},
		{"charts/green.xml", "drawingml.chart"}, {"charts/blue &amp; co.xml", "drawingml.chart"}, {"charts/red.xml", "drawingml.chart"}} {
		types += `<Override PartName="/xl/` + k[0] + `" ContentType="application/vnd.openxmlformats-officedocument.` + k[1] + `+xml"/>`
	}
	sheetXML := func(inner string) string { return `<worksheet ` + sheetNS + `>` + inner + `</worksheet>` }
	parts := map[string]string{
		"[Content_Types].xml": types + `</Types>`,
		"_rels/.rels":         rels(rel(1, "officeDocument", "xl/workbook.xml")),
		"xl/workbook.xml": `<workbook ` + sheetNS + `><bookViews><workbookView activeTab="2"/></bookViews><sheets><sheet name="Data" sheetId="1" state="veryHidden" r:id="rId1"/>` +
			`<sheet name="Notes" sheetId="2" r:id="rId2"/><sheet name="Shown" sheetId="3" r:id="rId3"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": rels(rel(1, "worksheet", "worksheets/data.xml") + rel(2, "worksheet", "worksheets/notes.xml") + rel(3, "worksheet", "worksheets/shown.xml") + rel(4, "styles", "styles.xml")),
		"xl/styles.xml": `<styleSheet ` + sheetNS + `><fonts><font><sz val="11"/><name val="Calibri"/></font></fonts><fills><fill><patternFill patternType="none"/></fill></fills>` +
			`<borders><border/></borders><cellStyleXfs><xf/></cellStyleXfs><cellXfs><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellXfs></styleSheet>`,
		dataSheet:                            sheetXML(`<sheetData><row r="1"><c r="A1"><v>5</v></c></row></sheetData><drawing r:id="rId1"/>`),
		"xl/worksheets/notes.xml":            sheetXML(`<sheetData/>`),
		shown:                                sheetXML(`<cols><col min="1" max="1" width="0" hidden="1" customWidth="1"/></cols><sheetData>` + hidRows + rows.String() + `</sheetData><drawing r:id="rId1"/>`),
		"xl/worksheets/_rels/data.xml.rels":  rels(rel(1, "drawing", "../drawings/data.xml")),
		"xl/worksheets/_rels/shown.xml.rels": rels(rel(1, "drawing", "../drawings/shown.xml")),
		"xl/drawings/data.xml":               `<xdr:wsDr ` + xdrNS + `>` + between(2, 2, 6, 12, chart("rId1")) + `</xdr:wsDr>`,
		"xl/drawings/_rels/data.xml.rels":    rels(rel(1, "chart", "../charts/green.xml")),
		shownOver: `<xdr:wsDr ` + xdrNS + `>` + between(7, 2, 11, 12, chart("rId2")) + between(2, 14, 8, 24, rect) +
			between(9, 14, 13, 24, frame("http://schemas.openxmlformats.org/drawingml/2006/diagram", `<a:ext/>`)) + between(1, 1, 5, 11, chart("rId1")) + `</xdr:wsDr>`,
		"xl/drawings/_rels/shown.xml.rels": rels(rel(1, "chart", "../charts/red.xml") + rel(2, "chart", "../charts/blue &amp; co.xml")),
		greenPart:                          barChart("00FF00", true),
		bluePart:                           barChart("0000FF", true),
		redPart:                            barChart("FF0000", false),
	}
	for _, c := range change {
		c(parts)
	}
	path := filepath.Join(t.TempDir(), "charts & cells.xlsx")
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for name, data := range parts {
		part, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write([]byte(data)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// replacing changes a part of a workbook, which has to hold what is replaced.
func replacing(t *testing.T, part, from, to string) func(map[string]string) {
	return func(parts map[string]string) {
		t.Helper()
		if !strings.Contains(parts[part], from) {
			t.Fatalf("no %s in %s: %s", from, part, parts[part])
		}
		parts[part] = strings.Replace(parts[part], from, to, 1)
	}
}

// officeWriting puts a soffice on PATH that writes the web page, and a picture holding its own name for each named.
func officeWriting(t *testing.T, web string, pictures ...string) {
	t.Helper()
	bin := t.TempDir()
	script := "#!/bin/sh\nfor a; do case $was in --outdir) out=$a;; esac; was=$a; done\ncat > \"$out/charts.html\" <<'END'\n" + web + "\nEND\n"
	for _, p := range pictures {
		script += "printf %s '" + p + "' > \"$out/" + p + "\"\n"
	}
	if err := os.WriteFile(filepath.Join(bin, "soffice"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+"/usr/bin"+string(os.PathListSeparator)+"/bin")
}

// withLibreOffice is the own drawer with its charts and EMF images drawn by LibreOffice.
var withLibreOffice = &Own{chart: LibreOffice{}, emf: LibreOffice{}}

func sheetOf(t *testing.T, path string, number int) *model.Page {
	t.Helper()
	page, err := sheet(path, number)
	if err != nil {
		t.Fatal(err)
	}
	return page
}

func webPageOf(t *testing.T, path string, number int) (string, int) {
	t.Helper()
	web, holes, err := withLibreOffice.webPage(path, sheetOf(t, path, number))
	if err != nil {
		t.Fatal(err)
	}
	return web, holes
}

var placedPicture = regexp.MustCompile(`(?:<rect ([^>]*) fill="#FFFFFF"/>)?<image (x="[^"]*" y="[^"]*" width="[^"]*" height="[^"]*") [^>]*href="data:image/png;base64,([^"]*)"/>`)

// picturesIn returns the pictures of charts in a web page: where the white under each lies, "" for none, where the
// picture lies, and what it holds.
func picturesIn(web string) (out [][3]string) {
	for _, m := range placedPicture.FindAllStringSubmatch(web, -1) {
		held, _ := base64.StdEncoding.DecodeString(m[3])
		out = append(out, [3]string{m[1], m[2], string(held)})
	}
	return out
}

// Each chart takes its own picture in its own place, wherever on the web page LibreOffice writes it, and only a chart
// with no fill leaves the cells under it seen.
func TestEachChartTakesItsOwnPicture(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	officeWriting(t, `<table><tr><td><img src="1.png"></td></tr></table><table><tr><td></td></tr></table><img src="2.png"><img src="3.png">`, "1.png", "2.png", "3.png")
	path := chartBook(t)
	shapes := sheetOf(t, path, 3).Shapes
	at := func(b model.Box) string {
		return fmt.Sprintf(`x="%.1f" y="%.1f" width="%.1f" height="%.1f"`, b.X, b.Y, b.W, b.H)
	}
	blue, red := at(shapes[0].Box), at(shapes[3].Box)
	web, holes := webPageOf(t, path, 3)
	if got, want := picturesIn(web), [][3]string{{blue, blue, "2.png"}, {"", red, "3.png"}}; !reflect.DeepEqual(got, want) || holes != 0 {
		t.Errorf("the sheet has\n%v and %d holes; want\n%v", got, holes, want)
	}
	file, err := withLibreOffice.ChartPicture(path, 1)
	if err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(file); err != nil || string(data) != "1.png" {
		t.Errorf("sheet 1's chart is %q in %s, %v; want 1.png", data, file, err)
	}
}

// Pictures that are not as many as the charts are nobody's: the holes stay, and are counted as undrawn.
func TestChartsStayHolesWhenThePicturesDoNotTell(t *testing.T) {
	for _, web := range []string{`<img src="1.png"><img src="2.png">`, `<img src="1.png"><img src="2.png"><img src="3.png"><img src="4.png">`} {
		t.Setenv("DOCSLICE_CACHE", t.TempDir())
		officeWriting(t, web, "1.png", "2.png", "3.png", "4.png")
		if page, holes := webPageOf(t, chartBook(t), 3); holes != 2 || picturesIn(page) != nil {
			t.Errorf("%s: %d holes and the pictures %v; want 2 and none", web, holes, picturesIn(page))
		}
	}
}

// LibreOffice is run again after it made no page, and not once it has drawn the charts.
func TestTheChartsAreDrawnOnce(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	path := chartBook(t)
	for _, run := range []struct {
		what  string
		ready func()
		holes int
	}{
		{"makes no page", func() { fakePrograms(t, map[string]string{"soffice": ""}) }, 2},
		{"draws", func() {
			officeWriting(t, `<img src="1.png"><img src="2.png"><img src="3.png">`, "1.png", "2.png", "3.png")
		}, 0},
		{"would draw nothing now", func() { officeWriting(t, "") }, 0},
	} {
		run.ready()
		if _, holes := webPageOf(t, path, 3); holes != run.holes {
			t.Errorf("when LibreOffice %s, %d holes; want %d", run.what, holes, run.holes)
		}
		kept, err := withLibreOffice.cache(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(kept, "charts", "charts.xlsx")); err == nil {
			t.Errorf("when LibreOffice %s, the copy is kept", run.what)
		}
	}
}

// A chart whose part is missing stays a hole, and one whose part is broken is taken for filled.
func TestAMissingOrBrokenChartLeavesTheOthersTheirPictures(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	officeWriting(t, `<img src="1.png"><img src="2.png">`, "1.png", "2.png")
	web, holes := webPageOf(t, chartBook(t, func(parts map[string]string) {
		delete(parts, bluePart)
		parts[redPart] = "<broken"
	}), 3)
	if got := picturesIn(web); holes != 1 || len(got) != 1 || got[0][0] == "" || got[0][2] != "2.png" {
		t.Errorf("%d holes and the pictures %v; want 1 hole, and 2.png over white", holes, got)
	}
}

// chartexFrame is a frame of a chart of a kind Office 2016 added, such as a waterfall.
const chartexFrame = `<xdr:graphicFrame macro=""><xdr:nvGraphicFramePr><xdr:cNvPr id="7" name="w"/><xdr:cNvGraphicFramePr/></xdr:nvGraphicFramePr><xdr:xfrm><a:off x="0" y="0"/><a:ext cx="95250" cy="95250"/></xdr:xfrm>` +
	`<a:graphic><a:graphicData uri="http://schemas.microsoft.com/office/drawing/2014/chartex"><cx:chart xmlns:cx="http://schemas.microsoft.com/office/drawing/2014/chartex" r:id="rId9"/></a:graphicData></a:graphic></xdr:graphicFrame>`

// A chartex chart is a chart left undrawn, and the other charts of its sheet still take their pictures. Excel writes
// one as the Choice of an mc:AlternateContent whose Fallback is a shape.
func TestAChartexChartIsCountedAsUndrawn(t *testing.T) {
	fallback := `<xdr:sp macro="" textlink=""><xdr:nvSpPr><xdr:cNvPr id="0" name=""/><xdr:cNvSpPr/></xdr:nvSpPr><xdr:spPr><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></xdr:spPr></xdr:sp>`
	wrapped := `<mc:AlternateContent xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006"><mc:Choice xmlns:cx1="http://schemas.microsoft.com/office/drawing/2015/9/8/chartex" Requires="cx1">` +
		chartexFrame + `</mc:Choice><mc:Fallback>` + fallback + `</mc:Fallback></mc:AlternateContent>`
	group := `<xdr:grpSp><xdr:nvGrpSpPr><xdr:cNvPr id="8" name="g"/><xdr:cNvGrpSpPr/></xdr:nvGrpSpPr><xdr:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="95250" cy="95250"/>` +
		`<a:chOff x="0" y="0"/><a:chExt cx="95250" cy="95250"/></a:xfrm></xdr:grpSpPr>` + wrapped + `</xdr:grpSp>`
	for what, inner := range map[string]string{"in an AlternateContent": wrapped, "by itself": chartexFrame, "in a group": group} {
		t.Setenv("DOCSLICE_CACHE", t.TempDir())
		officeWriting(t, `<img src="1.png"><img src="2.png"><img src="3.png">`, "1.png", "2.png", "3.png")
		path := chartBook(t,
			replacing(t, shownOver, `</xdr:wsDr>`, `<xdr:twoCellAnchor>`+anchorCell("from", 1, 26)+anchorCell("to", 5, 36)+inner+`<xdr:clientData/></xdr:twoCellAnchor></xdr:wsDr>`),
			replacing(t, "xl/drawings/_rels/shown.xml.rels", `</Relationships>`,
				`<Relationship Id="rId9" Type="http://schemas.microsoft.com/office/2014/relationships/chartEx" Target="../charts/chartEx1.xml"/></Relationships>`),
			func(parts map[string]string) { parts["xl/charts/chartEx1.xml"] = `<broken` })
		web, holes := webPageOf(t, path, 3)
		if got := picturesIn(web); holes != 1 || len(got) != 2 || got[0][2] != "2.png" || got[1][2] != "3.png" {
			t.Errorf("%s: %d holes and the pictures %v; want 1 hole, 2.png and 3.png", what, holes, got)
		}
		if !strings.Contains(web, ">[未対応: diagram]</text>") {
			t.Errorf("%s: the diagram beside it is not left as a diagram's frame", what)
		}
		shapes := sheetOf(t, path, 3).Shapes
		if len(shapes) != 5 || shapes[4].Geometry != "chart" || shapes[4].Chart != "" {
			t.Errorf("%s: the shapes are %+v; want a chart with no part last", what, shapes)
		}
	}
}

func aloneOf(t *testing.T, path string) (z *ooxml.Zip, changed map[string]string, parts []string) {
	t.Helper()
	z, err := ooxml.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { z.Close() })
	if changed, parts, err = chartsAlone(path, z); err != nil {
		t.Fatal(err)
	}
	return z, changed, parts
}

// The copy LibreOffice is given has nothing over the workbook's own sheets, and after them a sheet for each chart.
func TestTheCopyGivesEachChartASheet(t *testing.T) {
	path := chartBook(t)
	z, changed, parts := aloneOf(t, path)
	if want := []string{greenPart, bluePart, redPart}; !reflect.DeepEqual(parts, want) {
		t.Errorf("the charts come as %v; want %v", parts, want)
	}
	to := filepath.Join(t.TempDir(), "copy.xlsx")
	if err := writeCopy(to, z, changed); err != nil {
		t.Fatal(err)
	}
	if links := changed["xl/worksheets/_rels/data.xml.rels"]; strings.Contains(links, "/drawing") {
		t.Errorf("sheet 1 of the copy leads to %s", links)
	}
	data, over := sheetOf(t, path, 1).Shapes, sheetOf(t, path, 3).Shapes
	if over[2].Geometry != "" {
		t.Errorf("a diagram is read as %+v", over[2])
	}
	r, err := read.Open(to)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if n, err := r.Count(); n != 6 || err != nil {
		t.Fatalf("the copy has %d sheets, %v; want 3 and 3", n, err)
	}
	for i, want := range []*model.Shape{nil, nil, nil, &data[0], &over[0], &over[3]} {
		got := sheetOf(t, to, i+1).Shapes
		if want == nil {
			if len(got) != 0 {
				t.Errorf("over sheet %d of the copy lies %+v", i+1, got)
			}
			continue
		}
		if len(got) != 1 || got[0].Chart != want.Chart || got[0].Box != (model.Box{W: want.Box.W, H: want.Box.H}) {
			t.Errorf("over sheet %d of the copy lies %+v; want %+v at the corner", i+1, got, *want)
		}
	}
}

// A sheet of the copy leads to what its cells are worked out from, and to nothing that lies over them.
func TestTheCopyKeepsWhatCellsAreWorkedOutFrom(t *testing.T) {
	const links = "xl/worksheets/_rels/data.xml.rels"
	var all string
	for i, kind := range []string{"drawing", "vmlDrawing", "comments", "control", "ctrlProp", "oleObject", "package", "image", "table", "pivotTable"} {
		all += fmt.Sprintf(`<Relationship Id="r&amp;%d" Type="%s/%s" Target="../%[3]s &amp; co.xml"/>`, i, relNS, kind)
	}
	z, changed, _ := aloneOf(t, chartBook(t, func(parts map[string]string) { parts[links] = rels(all) }))
	to := filepath.Join(t.TempDir(), "copy.xlsx")
	if err := writeCopy(to, z, changed); err != nil {
		t.Fatal(err)
	}
	written, err := ooxml.Open(to)
	if err != nil {
		t.Fatal(err)
	}
	defer written.Close()
	want := ooxml.Rels{{ID: "r&8", Kind: "table", Target: "xl/table & co.xml"}, {ID: "r&9", Kind: "pivotTable", Target: "xl/pivotTable & co.xml"}}
	if got := written.RelsOf(dataSheet); !reflect.DeepEqual(got, want) {
		t.Errorf("the sheet leads to %v; want %v", got, want)
	}
}

// What is odd about one sheet or chart leaves the charts of the others told apart.
func TestTheCopyOfAnOddWorkbook(t *testing.T) {
	red := anchorCell("from", 1, 1) + anchorCell("to", 5, 11)
	all := []string{greenPart, bluePart, redPart}
	for _, c := range []struct {
		what           string
		part, from, to string
		charts         []string
		size           string
	}{
		{"a sheet that cannot be read", dataSheet, `</worksheet>`, ``, []string{bluePart, redPart}, ""},
		{"a chart with no width", shownOver, red, anchorCell("from", 0, 1) + anchorCell("to", 1, 11), all, `<xdr:ext cx="9525" cy="`},
		{"a chart with no height", shownOver, red, anchorCell("from", 1, 0) + anchorCell("to", 5, 2), all, ` cy="9525"/>`},
	} {
		_, changed, parts := aloneOf(t, chartBook(t, replacing(t, c.part, c.from, c.to)))
		if last := changed["xl/docslice/drawing3.xml"]; !reflect.DeepEqual(parts, c.charts) || !strings.Contains(last, c.size) {
			t.Errorf("%s: the charts are %v, the last in %s; want %v", c.what, parts, last, c.charts)
		}
	}
}

// LibreOffice itself gives each chart its picture, clear where the chart has no fill: whatever the charts' sizes and
// the cells under them, and whatever of the sheets is hidden.
func TestLibreOfficeDrawsEachChartAsItself(t *testing.T) {
	if testing.Short() {
		t.Skip("runs LibreOffice")
	}
	if _, err := exec.LookPath("soffice"); err != nil {
		t.Skip(err)
	}
	for what, change := range map[string]func(map[string]string){
		"as it is": func(map[string]string) {},
		"a tall chart and a short one, with values from row 10": func(parts map[string]string) {
			replacing(t, shownOver, anchorCell("from", 7, 2)+anchorCell("to", 11, 12), anchorCell("from", 7, 1)+anchorCell("to", 11, 16))(parts)
			replacing(t, shownOver, anchorCell("from", 1, 1)+anchorCell("to", 5, 11), anchorCell("from", 7, 18)+anchorCell("to", 11, 24))(parts)
			parts[shown] = `<worksheet ` + sheetNS + `><sheetData>` + textRow(10, 0, "a", "b", "c", "d", "e", "f") + textRow(11, 0, "a", "b", "c", "d", "e", "f") + `</sheetData><drawing r:id="rId1"/></worksheet>`
		},
		"a value worked out from a table": func(parts map[string]string) {
			parts[dataSheet] = `<worksheet ` + sheetNS + `><sheetData><row r="1"><c r="A1"><f>SUM(Sales[v])</f><v>5</v></c><c r="C1" t="inlineStr"><is><t>v</t></is></c></row>` +
				`<row r="2"><c r="C2"><v>2</v></c></row><row r="3"><c r="C3"><v>3</v></c></row></sheetData><drawing r:id="rId1"/><tableParts count="1"><tablePart r:id="rId2"/></tableParts></worksheet>`
			replacing(t, "xl/worksheets/_rels/data.xml.rels", `</Relationships>`, `<Relationship Id="rId2" Type="`+relNS+`/table" Target="../tables/table1.xml"/></Relationships>`)(parts)
			replacing(t, "[Content_Types].xml", `</Types>`, `<Override PartName="/xl/tables/table1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.table+xml"/></Types>`)(parts)
			parts["xl/tables/table1.xml"] = `<table ` + sheetNS + ` id="1" name="Sales" displayName="Sales" ref="C1:C3"><autoFilter ref="C1:C3"/><tableColumns count="1"><tableColumn id="1" name="v"/></tableColumns></table>`
		},
		"a workbook with prefixes of its own": func(parts map[string]string) {
			book := regexp.MustCompile(`<(/?)(\w)`).ReplaceAllString(parts["xl/workbook.xml"], `<${1}x:$2`)
			parts["xl/workbook.xml"] = strings.NewReplacer(`xmlns=`, `xmlns:x=`, `xmlns:r=`, `xmlns:q=`, ` r:id=`, ` q:id=`, `</x:sheets>`, `</x:sheets >`).Replace(book)
			links := regexp.MustCompile(`<(/?)(\w)`).ReplaceAllString(parts["xl/_rels/workbook.xml.rels"], `<${1}p:$2`)
			parts["xl/_rels/workbook.xml.rels"] = strings.Replace(links, `xmlns=`, `xmlns:p=`, 1)
		},
		"a pivot chart, whose reference leads to the pivot table's corner": func(parts map[string]string) {
			replacing(t, greenPart, `<c:f>Data!$A$1:$A$1</c:f>`, `<c:f>Notes!$A$1</c:f>`)(parts)
			replacing(t, greenPart, `<c:chart>`, `<c:pivotSource><c:name>[b.xlsx]Data!P1</c:name><c:fmtId val="0"/></c:pivotSource><c:chart>`)(parts)
		},
		"rows hidden unless listed": func(parts map[string]string) {
			replacing(t, shown, hidRows, ``)(parts)
			replacing(t, shown, `<cols>`, `<sheetFormatPr zeroHeight="1" defaultRowHeight="15"/><cols>`)(parts)
		},
	} {
		t.Run(what, func(t *testing.T) {
			t.Setenv("DOCSLICE_CACHE", t.TempDir())
			found, err := withLibreOffice.charts(chartBook(t, change))
			if err != nil {
				t.Fatal(err)
			}
			checkColors(t, found)
		})
	}
}

func checkColors(t *testing.T, found map[string]chart) {
	t.Helper()
	for part, want := range map[string]struct {
		bar   color.NRGBA
		clear bool
	}{
		greenPart: {color.NRGBA{0, 255, 0, 255}, false},
		bluePart:  {color.NRGBA{0, 0, 255, 255}, false},
		redPart:   {color.NRGBA{255, 0, 0, 255}, true},
	} {
		data, err := os.ReadFile(found[part].File)
		if err != nil {
			t.Fatal(err)
		}
		pic, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		at := func(x, y int) color.NRGBA { return color.NRGBAModel.Convert(pic.At(x, y)).(color.NRGBA) }
		b := pic.Bounds()
		if got := at(b.Dx()/2, b.Dy()/2); got != want.bar {
			t.Errorf("the middle of the picture of %s is %v", part, got)
		}
		if got := at(3, 3).A == 0; got != want.clear {
			t.Errorf("the corner of the picture of %s is clear: %t; want %t", part, got, want.clear)
		}
	}
}

// pivotChart is a pivot chart of two series over categories of two levels. The second series keeps NaN and #N/A, and a
// value past its count.
const pivotChart = `<c:chartSpace ` + chartNS + `><c:pivotSource><c:name>[b.xlsx]Data!P1</c:name><c:fmtId val="0"/></c:pivotSource><c:chart><c:plotArea><c:barChart>` +
	`<c:ser><c:tx><c:strRef><c:f>Data!$B$1</c:f><c:strCache><c:ptCount val="1"/><c:pt idx="0"><c:v>East &amp; co</c:v></c:pt></c:strCache></c:strRef></c:tx>` +
	`<c:cat><c:multiLvlStrRef><c:f>Data!$A$1</c:f><c:multiLvlStrCache><c:ptCount val="3"/>` +
	`<c:lvl><c:pt idx="0"><c:v>a</c:v></c:pt><c:pt idx="1"><c:v>b</c:v></c:pt><c:pt idx="2"><c:v>c</c:v></c:pt></c:lvl>` +
	`<c:lvl><c:pt idx="0"><c:v>One</c:v></c:pt><c:pt idx="2"><c:v>Two</c:v></c:pt></c:lvl></c:multiLvlStrCache></c:multiLvlStrRef></c:cat>` +
	`<c:val><c:numRef><c:f>Data!$A$1</c:f><c:numCache><c:formatCode>General</c:formatCode><c:ptCount val="3"/><c:pt idx="0"><c:v>1</c:v></c:pt><c:pt idx="1"><c:v>0x1.4p1</c:v></c:pt><c:pt idx="2"><c:v>3</c:v></c:pt></c:numCache></c:numRef></c:val></c:ser>` +
	`<c:ser><c:tx><c:strRef><c:f>Data!$C$1</c:f><c:strCache><c:ptCount val="1"/><c:pt idx="0"><c:v>West</c:v></c:pt></c:strCache></c:strRef></c:tx>` +
	`<c:val><c:numRef><c:f>Data!$A$1</c:f><c:numCache><c:ptCount val="3"/><c:pt idx="0"><c:v>4</c:v></c:pt><c:pt idx="1"><c:v>NaN</c:v></c:pt><c:pt idx="2"><c:v>#N/A</c:v></c:pt><c:pt idx="7"><c:v>9</c:v></c:pt></c:numCache></c:numRef></c:val></c:ser>` +
	`</c:barChart></c:plotArea></c:chart></c:chartSpace>`

// A pivot chart's references lead to cells that hold what the chart keeps: its own lead only to the pivot table's corner.
func TestAPivotChartShowsCellsOfWhatItKeeps(t *testing.T) {
	changed, rows := pivotOnCells([]byte(pivotChart), "own")
	var formulas []string
	for _, m := range regexp.MustCompile(`<c:f>([^<]*)</c:f>`).FindAllStringSubmatch(changed, -1) {
		formulas = append(formulas, m[1])
	}
	if want := []string{"'own'!$A$1:$A$1", "'own'!$B$1:$C$3", "'own'!$D$1:$D$3", "'own'!$E$1:$E$1", "'own'!$F$1:$F$3"}; !reflect.DeepEqual(formulas, want) {
		t.Errorf("the references are %v; want %v", formulas, want)
	}
	if formula.ReplaceAllString(changed, "") != formula.ReplaceAllString(pivotChart, "") {
		t.Errorf("the chart is\n%s\nwant it kept but for the references", changed)
	}
	text := func(ref, v string) string {
		return `<c r="` + ref + `" t="inlineStr"><is><t xml:space="preserve">` + v + `</t></is></c>`
	}
	want := `<row r="1">` + text("A1", "East &amp; co") + text("B1", "One") + text("C1", "a") + `<c r="D1"><v>1</v></c>` + text("E1", "West") + `<c r="F1"><v>4</v></c></row>` +
		`<row r="2">` + text("C2", "b") + `<c r="D2"><v>2.5</v></c></row>` +
		`<row r="3">` + text("B3", "Two") + text("C3", "c") + `<c r="D3"><v>3</v></c></row>`
	if rows != want {
		t.Errorf("the cells are\n%s\nwant\n%s", rows, want)
	}
}

// A chart that is no pivot chart, or cannot be read, stays as it is.
func TestOnlyAPivotChartIsChanged(t *testing.T) {
	for _, part := range []string{barChart("00FF00", true), strings.TrimSuffix(pivotChart, "</c:chartSpace>")} {
		if changed, rows := pivotOnCells([]byte(part), "own"); changed != part || rows != "" {
			t.Errorf("%s\nbecomes\n%s\nwith %s", part, changed, rows)
		}
	}
}

// A reference of a pivot chart that has no formula stays as it is, and takes no cells.
func TestAPivotChartsReferenceWithNoFormulaStays(t *testing.T) {
	part := strings.Replace(pivotChart, `<c:f>Data!$B$1</c:f>`, `<c:f/>`, 1)
	changed, rows := pivotOnCells([]byte(part), "own")
	if !strings.Contains(changed, `<c:strRef><c:f/>`) || !strings.Contains(changed, `<c:f>'own'!$A$1:$B$3</c:f>`) || strings.Contains(rows, "East") {
		t.Errorf("the chart is\n%s\nwith %s", changed, rows)
	}
}

// A reference of a pivot chart that keeps no values, or more rows or columns than a sheet has, stays as it is; so does
// a chart whose values cannot be read.
func TestAPivotChartsOddReferencesStay(t *testing.T) {
	val := func(cache string) string {
		return `<c:ser><c:val><c:numRef><c:f>Data!$A$1</c:f>` + cache + `</c:numRef></c:val></c:ser>`
	}
	chart := func(series string) string {
		return `<c:chartSpace ` + chartNS + `><c:pivotSource><c:name>P</c:name></c:pivotSource><c:chart><c:plotArea><c:barChart>` + series + `</c:barChart></c:plotArea></c:chart></c:chartSpace>`
	}
	one := `<c:numCache><c:ptCount val="1"/><c:pt idx="0"><c:v>1</c:v></c:pt></c:numCache>`
	for what, part := range map[string]string{
		"no values":         chart(val(``)),
		"a count of none":   chart(val(`<c:numCache><c:ptCount val="0"/></c:numCache>`)),
		"more rows":         chart(val(`<c:numCache><c:ptCount val="1048577"/><c:pt idx="0"><c:v>1</c:v></c:pt></c:numCache>`)),
		"values unreadable": chart(val(`<c:numCache><c:ptCount val="1"></c:numCache>`)),
	} {
		if changed, rows := pivotOnCells([]byte(part), "own"); strings.Contains(changed, "own") || rows != "" {
			t.Errorf("%s: %s\nbecomes\n%s\nwith %s", what, part, changed, rows)
		}
	}
	many := strings.Repeat(val(one), 16385)
	changed, _ := pivotOnCells([]byte(chart(many)), "own")
	if n := strings.Count(changed, "'own'!"); n != 16384 {
		t.Errorf("%d references lead to cells; want as many as a sheet has columns, 16384", n)
	}
}
