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
	"regexp"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/ooxml"
	"github.com/marromugi/docslice/internal/read"
)

const chartNS = `xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"`

// barChart is a chart of one bar in the color; filled puts a white fill under it, and without it the chart says it has none.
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
		`<c:valAx><c:axId val="2"/><c:scaling><c:min val="0"/></c:scaling><c:delete val="1"/><c:axPos val="l"/><c:crossAx val="1"/></c:valAx></c:plotArea></c:chart>` +
		`<c:spPr>` + fill + `</c:spPr></c:chartSpace>`
}

// chartBook is a workbook of a hidden sheet Data with a green chart, and a sheet Shown whose row 1 and column A are
// hidden, with a value in every cell under its red chart and none under its blue one. Shown's drawing holds the blue
// chart first and a rectangle between the two. The red chart has no fill.
func chartBook(t *testing.T) string {
	t.Helper()
	frame := func(id, col, row int) string {
		return `<xdr:twoCellAnchor>` + anchorCell("from", col, row) + anchorCell("to", col+4, row+10) +
			fmt.Sprintf(`<xdr:graphicFrame macro=""><xdr:nvGraphicFramePr><xdr:cNvPr id="%d" name="c"/><xdr:cNvGraphicFramePr/></xdr:nvGraphicFramePr><xdr:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/></xdr:xfrm>`, id+1) +
			fmt.Sprintf(`<a:graphic><a:graphicData uri="%s"><c:chart xmlns:c="%s" r:id="rId%d"/></a:graphicData></a:graphic></xdr:graphicFrame><xdr:clientData/></xdr:twoCellAnchor>`, ooxml.C, ooxml.C, id)
	}
	rect := `<xdr:twoCellAnchor>` + anchorCell("from", 2, 14) + anchorCell("to", 8, 24) +
		`<xdr:sp macro="" textlink=""><xdr:nvSpPr><xdr:cNvPr id="9" name="r"/><xdr:cNvSpPr/></xdr:nvSpPr><xdr:spPr><a:prstGeom prst="rect"><a:avLst/></a:prstGeom><a:solidFill><a:srgbClr val="FFFF00"/></a:solidFill></xdr:spPr></xdr:sp><xdr:clientData/></xdr:twoCellAnchor>`
	rel := func(id int, kind, target string) string {
		return fmt.Sprintf(`<Relationship Id="rId%d" Type="%s/%s" Target="%s"/>`, id, relNS, kind, target)
	}
	var rows strings.Builder
	for r := 2; r <= 12; r++ {
		fmt.Fprintf(&rows, `<row r="%d">`, r)
		for _, c := range "BCDEF" {
			fmt.Fprintf(&rows, `<c r="%c%d" t="inlineStr"><is><t>under</t></is></c>`, c, r)
		}
		rows.WriteString(`</row>`)
	}
	kind := func(part, kind string) string {
		return `<Override PartName="/xl/` + part + `" ContentType="application/vnd.openxmlformats-officedocument.` + kind + `+xml"/>`
	}
	types := `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/>` +
		kind("workbook.xml", "spreadsheetml.sheet.main") + kind("worksheets/sheet1.xml", "spreadsheetml.worksheet") + kind("worksheets/sheet2.xml", "spreadsheetml.worksheet") +
		kind("styles.xml", "spreadsheetml.styles") + kind("drawings/drawing1.xml", "drawing") + kind("drawings/drawing2.xml", "drawing") +
		kind("charts/green.xml", "drawingml.chart") + kind("charts/blue.xml", "drawingml.chart") + kind("charts/red.xml", "drawingml.chart") + `</Types>`
	path := filepath.Join(t.TempDir(), "charts & cells.xlsx")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	for name, data := range map[string]string{
		"[Content_Types].xml":        types,
		"_rels/.rels":                rels(rel(1, "officeDocument", "xl/workbook.xml")),
		"xl/workbook.xml":            `<workbook ` + sheetNS + `><sheets><sheet name="Data" sheetId="1" state="veryHidden" r:id="rId1"/><sheet name="Shown" sheetId="2" r:id="rId2"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": rels(rel(1, "worksheet", "worksheets/sheet1.xml") + rel(2, "worksheet", "worksheets/sheet2.xml") + rel(3, "styles", "styles.xml")),
		"xl/styles.xml": `<styleSheet ` + sheetNS + `><fonts><font><sz val="11"/><name val="Calibri"/></font></fonts><fills><fill><patternFill patternType="none"/></fill></fills>` +
			`<borders><border/></borders><cellStyleXfs><xf/></cellStyleXfs><cellXfs><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellXfs></styleSheet>`,
		"xl/worksheets/sheet1.xml":            `<worksheet ` + sheetNS + `><sheetData><row r="1"><c r="A1"><v>5</v></c></row></sheetData><drawing r:id="rId1"/></worksheet>`,
		"xl/worksheets/sheet2.xml":            `<worksheet ` + sheetNS + `><cols><col min="1" max="1" width="0" hidden="1" customWidth="1"/></cols><sheetData><row r="1" hidden="1"/>` + rows.String() + `</sheetData><drawing r:id="rId1"/></worksheet>`,
		"xl/worksheets/_rels/sheet1.xml.rels": rels(rel(1, "drawing", "../drawings/drawing1.xml")),
		"xl/worksheets/_rels/sheet2.xml.rels": rels(rel(1, "drawing", "../drawings/drawing2.xml")),
		"xl/drawings/drawing1.xml":            `<xdr:wsDr ` + xdrNS + `>` + frame(1, 2, 2) + `</xdr:wsDr>`,
		"xl/drawings/_rels/drawing1.xml.rels": rels(rel(1, "chart", "../charts/green.xml")),
		"xl/drawings/drawing2.xml":            `<xdr:wsDr ` + xdrNS + `>` + frame(1, 7, 2) + rect + frame(2, 1, 1) + `</xdr:wsDr>`,
		"xl/drawings/_rels/drawing2.xml.rels": rels(rel(1, "chart", "../charts/blue.xml") + rel(2, "chart", "../charts/red.xml")),
		"xl/charts/green.xml":                 barChart("00FF00", true),
		"xl/charts/blue.xml":                  barChart("0000FF", true),
		"xl/charts/red.xml":                   barChart("FF0000", false),
	} {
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
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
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

func webPageOf(t *testing.T, path string, number int) (string, int) {
	t.Helper()
	page, err := sheet(path, number)
	if err != nil {
		t.Fatal(err)
	}
	web, holes, err := (&Own{}).webPage(path, page)
	if err != nil {
		t.Fatal(err)
	}
	return web, holes
}

var placedPicture = regexp.MustCompile(`(<rect x="[^"]*" y="[^"]*" width="[^"]*" height="[^"]*" fill="#FFFFFF"/>)?<image [^>]*href="data:image/png;base64,([^"]*)"/>`)

// Each chart takes its own picture, wherever on the web page LibreOffice writes it, and only a chart with no fill
// leaves the cells under it seen.
func TestEachChartTakesItsOwnPicture(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	officeWriting(t, `<table><tr><td><img src="1.png"></td></tr></table><table><tr><td></td></tr></table><img src="2.png"><img src="3.png">`, "1.png", "2.png", "3.png")
	path := chartBook(t)
	web, holes := webPageOf(t, path, 2)
	var got []string
	for _, m := range placedPicture.FindAllStringSubmatch(web, -1) {
		name, _ := base64.StdEncoding.DecodeString(m[2])
		got = append(got, fmt.Sprintf("%s white under %t", name, m[1] != ""))
	}
	if want := "[2.png white under true 3.png white under false]"; fmt.Sprint(got) != want || holes != 0 {
		t.Errorf("sheet 2 has %v and %d holes; want %s", got, holes, want)
	}
	if file, err := (&Own{}).ChartPicture(path, 1); err != nil || filepath.Base(file) != "1.png" {
		t.Errorf("sheet 1's chart is %q, %v; want 1.png", file, err)
	}
}

// Pictures that are not as many as the charts are nobody's: the holes stay, and are counted as undrawn.
func TestChartsStayHolesWhenThePicturesDoNotTell(t *testing.T) {
	for _, web := range []string{`<img src="1.png"><img src="2.png">`, `<img src="1.png"><img src="2.png"><img src="3.png"><img src="4.png">`} {
		t.Setenv("DOCSLICE_CACHE", t.TempDir())
		officeWriting(t, web, "1.png", "2.png", "3.png", "4.png")
		page, holes := webPageOf(t, chartBook(t), 2)
		if holes != 2 || placedPicture.MatchString(page) {
			t.Errorf("%s: %d holes; want 2 and no picture", web, holes)
		}
	}
}

// The copy LibreOffice is given has each sheet's charts and nothing else, all at the first cell shown, in sheets all shown.
func TestTheCopyHoldsTheChartsAlone(t *testing.T) {
	path := chartBook(t)
	z, err := ooxml.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	changed, parts, err := chartsAlone(path, z)
	if err != nil {
		t.Fatal(err)
	}
	if want := "[xl/charts/green.xml xl/charts/blue.xml xl/charts/red.xml]"; fmt.Sprint(parts) != want {
		t.Errorf("the charts come as %v; want %s", parts, want)
	}
	to := filepath.Join(t.TempDir(), "copy.xlsx")
	if err := writeCopy(to, z, changed); err != nil {
		t.Fatal(err)
	}
	r, err := read.Open(to)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if hidden, err := r.Hidden(); err != nil || len(hidden) != 0 {
		t.Errorf("sheets %v of the copy are hidden, %v", hidden, err)
	}
	was, err := sheet(path, 2)
	if err != nil {
		t.Fatal(err)
	}
	page, err := r.Page(2)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Shapes) != 2 {
		t.Fatalf("sheet 2 of the copy holds %+v; want its 2 charts", page.Shapes)
	}
	for i, from := range []int{0, 2} {
		got, want := page.Shapes[i], was.Shapes[from]
		if got.Chart != want.Chart || got.Box.W != want.Box.W || got.Box.H != want.Box.H || got.Box.X != 0 || got.Box.Y != 0 {
			t.Errorf("chart %d of the copy is %+v; want %+v at the corner", i+1, got, want)
		}
	}
	if !strings.Contains(changed["xl/drawings/drawing2.xml"], `<xdr:col>1</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>1</xdr:row>`) {
		t.Errorf("the charts are not at B2: %s", changed["xl/drawings/drawing2.xml"])
	}
}

// LibreOffice itself gives each chart its picture, which shows through where the chart has no fill.
func TestLibreOfficeDrawsEachChartAsItself(t *testing.T) {
	if testing.Short() {
		t.Skip("runs LibreOffice")
	}
	if _, err := exec.LookPath("soffice"); err != nil {
		t.Skip(err)
	}
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	found, err := charts(chartBook(t))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]struct {
		bar   color.NRGBA
		clear bool
	}{
		"green": {color.NRGBA{0, 255, 0, 255}, false},
		"blue":  {color.NRGBA{0, 0, 255, 255}, false},
		"red":   {color.NRGBA{255, 0, 0, 255}, true},
	} {
		data, err := os.ReadFile(found["xl/charts/"+name+".xml"].File)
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
			t.Errorf("the middle of the %s chart's picture is %v", name, got)
		}
		if got := at(3, 3).A == 0; got != want.clear {
			t.Errorf("the corner of the %s chart's picture is clear: %t; want %t", name, got, want.clear)
		}
	}
}
