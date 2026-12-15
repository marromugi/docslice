package sheetsvg_test

import (
	"archive/zip"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/draw/sheetsvg"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/ooxml"
	"github.com/marromugi/docslice/internal/read"
)

// openSheet packs testdata/sheet, with the parts in replace holding the text given there instead, and opens it.
func openSheet(t *testing.T, replace map[string]string) *ooxml.Zip {
	t.Helper()
	z, err := ooxml.Open(packSheet(t, replace))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { z.Close() })
	return z
}

// packSheet packs testdata/sheet, with the parts in replace holding the text given there instead, and returns its path.
func packSheet(t *testing.T, replace map[string]string) string {
	t.Helper()
	root := filepath.Join("testdata", "sheet")
	out := filepath.Join(t.TempDir(), "sheet.xlsx")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		name := filepath.ToSlash(rel)
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if text, ok := replace[name]; ok {
			data = []byte(text)
		}
		part, err := w.Create(name)
		if err != nil {
			return err
		}
		_, err = part.Write(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	w.Close()
	f.Close()
	return out
}

func render(t *testing.T, z *ooxml.Zip, metafile func(string) []byte) string {
	t.Helper()
	svg, err := sheetsvg.Render(z, 1, 700, 500, 30, 10, metafile)
	if err != nil {
		t.Fatal(err)
	}
	return svg
}

// sameAs compares a drawing with the one the first implementation makes, a line at a time. A line of the first
// implementation's that is a key of known may instead be the line it gives: a difference reported, not yet fixed.
func sameAs(t *testing.T, got, golden string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", golden))
	if err != nil {
		t.Fatal(err)
	}
	if got == string(data) {
		return
	}
	g, w := strings.Split(got, "\n"), strings.Split(string(data), "\n")
	for i := 0; i < max(len(g), len(w)); i++ {
		var a, b string
		if i < len(g) {
			a = g[i]
		}
		if i < len(w) {
			b = w[i]
		}
		if a == b {
			continue
		}
		t.Errorf("line %d:\n got %s\nwant %s", i+1, a, b)
	}
}

func TestRenderIsTheFirstImplementations(t *testing.T) {
	z := openSheet(t, nil)
	real := z.Read("xl/media/real.png")
	var asked []string
	sameAs(t, render(t, z, func(part string) []byte { asked = append(asked, part); return real }), "sheet.svg")
	if len(asked) != 1 || asked[0] != "xl/media/image2.emf" {
		t.Errorf("metafile was asked for %v", asked)
	}
	sameAs(t, render(t, z, nil), "sheet-no-metafile.svg")
}

// The cases below each name a rule the golden drawing holds, so a break says which rule it broke.

func TestRenderColors(t *testing.T) {
	svg := render(t, openSheet(t, nil), nil)
	for what, want := range map[string]string{
		"theme fill with tint":                   `<rect x="0.0" y="0.0" width="70.0" height="40.0" fill="#8FAADC"/>`,
		"rgb fill drops the alpha":               `fill="#FFFF00"`,
		"a pattern fill is grey":                 `<rect x="0.0" y="40.0" width="70.0" height="20.0" fill="#D9D9D9"/>`,
		"theme border with shade":                `stroke="#763E18" stroke-width="2" stroke-dasharray="4 2"`,
		"indexed font color":                     `fill="#0000FF"`,
		"scheme color with lumMod, 85.5 to even": `fill="#335693"`,
		"the style's fill and its shade":         `fill="#ED7D31" stroke="#223962"`,
		"lumOff":                                 `fill="#33FF33"`,
		"tint of tx2":                            `fill="#B4BBC3"`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("%s: no %s", what, want)
		}
	}
}

func TestRenderBorders(t *testing.T) {
	svg := render(t, openSheet(t, nil), nil)
	for _, want := range []string{
		`<line x1="158.0" y1="0.0" x2="158.0" y2="40.0" stroke="#000" stroke-width="0.5" stroke-dasharray="1.5 1.5"/>`, // hair
		`<line x1="158.0" y1="0.0" x2="222.0" y2="0.0" stroke="#000" stroke-width="1" stroke-dasharray="1.5 1.5"/>`,    // dotted
		`<line x1="158.0" y1="40.0" x2="222.0" y2="40.0" stroke="#000" stroke-width="1" stroke-dasharray="4 2"/>`,      // slantDashDot
		`<line x1="222.0" y1="0.0" x2="222.0" y2="40.0" stroke="#000000" stroke-width="1"/>`,                           // thin, indexed 64
		`<line x1="222.0" y1="40.0" x2="286.0" y2="40.0" stroke="#0000FF" stroke-width="3"/>`,                          // double
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("no %s", want)
		}
	}
}

func TestRenderText(t *testing.T) {
	svg := render(t, openSheet(t, nil), nil)
	for what, want := range map[string]string{
		"a number to ten digits, right":  `text-anchor="end" xml:space="preserve">45000.12346</text>`,
		"%g of a large number":           `>1e+20</text>`,
		"escaped and wrapped":            `xml:space="preserve">here&gt; &amp; </text>`,
		"vertical text":                  `writing-mode="vertical-rl"`,
		"turned 45 degrees up":           `<g transform="rotate(-45 35.0 50.0)">`,
		"turned 135 is 45 down":          `<g transform="rotate(45 190.0 50.0)">`,
		"a merged cell to its far edges": `<text x="67.0" y="115.8" font-size="14.67" fill="#000000" text-anchor="end" xml:space="preserve">merged</text>`,
		"a line break in a cell":         `>lines</text>`,
		"bold heading":                   `font-weight="bold"`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("%s: no %s", what, want)
		}
	}
	if strings.Contains(svg, "too far") {
		t.Error("a row past maxRows was drawn")
	}
}

func TestRenderShapes(t *testing.T) {
	svg := render(t, openSheet(t, nil), nil)
	for what, want := range map[string]string{
		"a mirrored left arrow":       `transform=" translate(88.0 0) scale(-1 1)"`,
		"an up arrow flipped both":    `transform="translate(64.00 40.00) scale(-1 -1) translate(0 40.0) scale(1 -1)"`,
		"an unknown preset is marked": `stroke="#9333EA" stroke-width="1" stroke-dasharray="4 3" fill-rule="evenodd"/>`,
		"a custom path with an arc":   `A32.00,20.00 0 0 1 `,
		"a chart's hole":              `[未対応: chart]</text>`,
		"a picture it cannot draw":    `[画像: image1.png]`,
		"a PNG as data":               `href="data:image/png;base64,iVBORw0KGgo`,
		"open arrow at the start":     `marker-start="url(#open)" marker-end="url(#tri)"`,
		"a rotated group member":      ` rotate(30.00 `,
		"text turned a quarter back":  `<g transform="rotate(-90 `,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("%s: no %s", what, want)
		}
	}
	if strings.Contains(svg, ">hidden<") {
		t.Error("a hidden shape was drawn")
	}
}

func TestRenderFails(t *testing.T) {
	z := openSheet(t, nil)
	for _, n := range []int{0, 2} {
		if _, err := sheetsvg.Render(z, n, 1, 1, 1, 1, nil); err == nil || !strings.Contains(err.Error(), "no sheet") {
			t.Errorf("Render of sheet %d: %v", n, err)
		}
	}
	bad := openSheet(t, map[string]string{"xl/worksheets/sheet1.xml": `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"/>`})
	if _, err := sheetsvg.Render(bad, 1, 1, 1, 1, 1, nil); err == nil {
		t.Error("a sheet with no sheetData drew")
	}
}

func TestImageKind(t *testing.T) {
	emf := make([]byte, 44)
	emf[0] = 1
	copy(emf[40:], " EMF")
	for _, c := range []struct {
		data []byte
		name string
		want string
	}{
		{[]byte("\x89PNG\r\n\x1a\nrest"), "x.jpg", "png"},
		{[]byte("\xff\xd8\xff\xe0"), "x", "jpeg"},
		{[]byte("GIF89a"), "x", "gif"},
		{[]byte("BM\x00\x00\x00\x00\x00\x00\x00\x00"), "x", "bmp"},
		{[]byte("BMalso not"), "x", ""},
		{emf, "x.png", "emf"},
		{emf[:43], "x", ""},
		{[]byte("<?xml?><svg/>"), "x", "svg"},
		{[]byte("anything"), "pic.SVG", "svg"},
		{nil, "x", ""},
	} {
		if got := sheetsvg.ImageKind(c.data, c.name); got != c.want {
			t.Errorf("ImageKind(%q, %q) = %q, want %q", c.data, c.name, got, c.want)
		}
	}
}

// testdata/presets-drawing.xml draws each preset shape Render knows, half of them with adjust values.
func TestRenderPresetShapesAsTheFirstImplementation(t *testing.T) {
	drawing, err := os.ReadFile(filepath.Join("testdata", "presets-drawing.xml"))
	if err != nil {
		t.Fatal(err)
	}
	z := openSheet(t, map[string]string{"xl/drawings/drawing1.xml": string(drawing)})
	svg, err := sheetsvg.Render(z, 1, 800, 900, 60, 20, nil)
	if err != nil {
		t.Fatal(err)
	}
	sameAs(t, svg, "presets.svg")
}

// drawnAt draws a sheet of Calibri rows 15pt high whose drawing holds one anchor from (160,100) to (360,200), holding inside.
func drawnAt(t *testing.T, inside string) string {
	t.Helper()
	return render(t, openSheet(t, anchoring(inside)), nil)
}

// anchoring returns the parts of a sheet of Calibri rows 15pt high whose drawing holds one anchor from (160,100) to
// (360,200), holding inside.
func anchoring(inside string) map[string]string {
	const ns = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"`
	at := func(col, off, row int) string {
		return "<xdr:col>" + strconv.Itoa(col) + "</xdr:col><xdr:colOff>" + emu(off) + "</xdr:colOff><xdr:row>" + strconv.Itoa(row) + "</xdr:row><xdr:rowOff>0</xdr:rowOff>"
	}
	return map[string]string{
		"xl/worksheets/sheet1.xml": `<worksheet ` + ns + `><sheetFormatPr defaultRowHeight="15"/><sheetData><row r="1"><c r="A1" t="inlineStr"><is><t>図</t></is></c></row></sheetData><drawing r:id="rId1"/></worksheet>`,
		"xl/styles.xml":            `<styleSheet ` + ns + `><fonts><font><name val="Calibri"/></font></fonts><fills><fill/></fills><borders><border/></borders><cellXfs><xf numFmtId="0" borderId="0"/></cellXfs></styleSheet>`,
		"xl/drawings/drawing1.xml": `<xdr:wsDr xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main">` +
			`<xdr:twoCellAnchor><xdr:from>` + at(2, 32, 5) + `</xdr:from><xdr:to>` + at(5, 40, 10) + `</xdr:to>` + inside + `<xdr:clientData/></xdr:twoCellAnchor></xdr:wsDr>`,
	}
}

func emu(px int) string { return strconv.Itoa(px * 9525) }

// elbow is an elbow line turned rot, 100 wide and 200 high at (210,50) before turning.
func elbow(rot string) string {
	return `<xdr:cxnSp macro=""><xdr:nvCxnSpPr><xdr:cNvPr id="4" name="c"/><xdr:cNvCxnSpPr/></xdr:nvCxnSpPr>` +
		`<xdr:spPr><a:xfrm rot="` + rot + `" flipH="1"><a:off x="` + emu(210) + `" y="` + emu(50) + `"/><a:ext cx="` + emu(100) + `" cy="` + emu(200) + `"/></a:xfrm>` +
		`<a:prstGeom prst="bentConnector3"><a:avLst/></a:prstGeom></xdr:spPr></xdr:cxnSp>`
}

// Excel saves an elbow line going down as one going across, turned 270 degrees: the anchor holds the turned outline
// (160,100)-(360,200), the line before turning is 100 wide and 200 high about the same center.
func TestRenderALineTurnedAQuarterInTheOutlineItsAnchorHolds(t *testing.T) {
	svg := drawnAt(t, elbow("16200000"))
	for _, want := range []string{
		`<g transform="translate(210.00 50.00) rotate(270.00 50.00 100.00)">`,
		`d="M0,0H50.0V200.0H100.0"`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("no %s in\n%s", want, svg)
		}
	}
}

// Whether the anchor's outline swaps follows ooxml.Sideways: from 45° up to 135°, and from 225° up to 315°.
func TestRenderSwapsTheAnchorForATurnThatLaysItSideways(t *testing.T) {
	swapped, kept := `<g transform="translate(210.00 50.00) rotate(`, `<g transform="translate(160.00 100.00) rotate(`
	for rot, want := range map[string]string{
		"5400000":  swapped, // 90
		"-5400000": swapped, // -90
		"2700000":  swapped, // 45
		"2699999":  kept,    // just under 45
		"8100000":  kept,    // 135
		"10800000": kept,    // 180
		"20820000": kept,    // 347
	} {
		if svg := drawnAt(t, elbow(rot)); !strings.Contains(svg, want) {
			t.Errorf("rot %s: no %s", rot, want)
		}
	}
}

// A rect anchored (100,100)-(165,290) and turned 64° is drawn as Excel draws it: 190×65 before turning about the
// anchor's center, so turned it covers 141.7 wide and 199.3 high.
func TestRenderARectTurned64AsExcelDoes(t *testing.T) {
	at := func(x, y int) string {
		return "<xdr:col>0</xdr:col><xdr:colOff>" + emu(x) + "</xdr:colOff><xdr:row>0</xdr:row><xdr:rowOff>" + emu(y) + "</xdr:rowOff>"
	}
	const ns = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"`
	rect := func(rot string) string {
		return render(t, openSheet(t, map[string]string{
			"xl/worksheets/sheet1.xml": `<worksheet ` + ns + `><sheetFormatPr defaultRowHeight="15"/><sheetData><row r="1"><c r="A1" t="inlineStr"><is><t>図</t></is></c></row></sheetData><drawing r:id="rId1"/></worksheet>`,
			"xl/drawings/drawing1.xml": `<xdr:wsDr xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main">` +
				`<xdr:twoCellAnchor><xdr:from>` + at(100, 100) + `</xdr:from><xdr:to>` + at(165, 290) + `</xdr:to>` +
				`<xdr:sp><xdr:nvSpPr><xdr:cNvPr id="2" name="r"/><xdr:cNvSpPr/></xdr:nvSpPr><xdr:spPr><a:xfrm rot="` + rot + `"><a:off x="0" y="0"/>` +
				`<a:ext cx="` + emu(190) + `" cy="` + emu(65) + `"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></xdr:spPr></xdr:sp>` +
				`<xdr:clientData/></xdr:twoCellAnchor></xdr:wsDr>`,
		}), nil)
	}
	for rot, want := range map[string]string{
		"3840000":  `<g transform="translate(37.50 162.50) rotate(64.00 95.00 32.50)">`,
		"20820000": `<g transform="translate(100.00 100.00) rotate(347.00 32.50 95.00)">`,
	} {
		if svg := rect(rot); !strings.Contains(svg, want) {
			t.Errorf("rot %s: no %s in\n%s", rot, want, svg)
		}
	}
}

// A shape a group places by its own xfrm keeps its outline when turned a quarter.
func TestRenderSwapsNothingInsideAGroup(t *testing.T) {
	group := `<xdr:grpSp><xdr:nvGrpSpPr><xdr:cNvPr id="2" name="g"/><xdr:cNvGrpSpPr/></xdr:nvGrpSpPr>` +
		`<xdr:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="` + emu(200) + `" cy="` + emu(100) + `"/><a:chOff x="0" y="0"/><a:chExt cx="` + emu(200) + `" cy="` + emu(100) + `"/></a:xfrm></xdr:grpSpPr>` +
		strings.Replace(elbow("5400000"), emu(210), "0", 1) + `</xdr:grpSp>`
	svg := drawnAt(t, group)
	if want := `<g transform="translate(160.00 150.00) rotate(90.00 50.00 100.00)">`; !strings.Contains(svg, want) {
		t.Errorf("no %s in\n%s", want, svg)
	}
}

// The anchor (160,100)-(360,200) holds a group that scales down by 2. An elbow line in it, turned 90 about its
// center (100,25) in the group's units, lies about (260,150): 100 long before turning, the down scale makes it 200.
func TestRenderScalesATurnedLineInAGroupAsItLies(t *testing.T) {
	group := `<xdr:grpSp><xdr:nvGrpSpPr><xdr:cNvPr id="2" name="g"/><xdr:cNvGrpSpPr/></xdr:nvGrpSpPr>` +
		`<xdr:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="` + emu(200) + `" cy="` + emu(100) + `"/><a:chOff x="0" y="0"/><a:chExt cx="` + emu(200) + `" cy="` + emu(50) + `"/></a:xfrm></xdr:grpSpPr>` +
		`<xdr:cxnSp macro=""><xdr:nvCxnSpPr><xdr:cNvPr id="4" name="c"/><xdr:cNvCxnSpPr/></xdr:nvCxnSpPr>` +
		`<xdr:spPr><a:xfrm rot="5400000"><a:off x="` + emu(50) + `" y="0"/><a:ext cx="` + emu(100) + `" cy="` + emu(50) + `"/></a:xfrm>` +
		`<a:prstGeom prst="bentConnector3"><a:avLst/></a:prstGeom></xdr:spPr></xdr:cxnSp></xdr:grpSp>`
	svg := drawnAt(t, group)
	for _, want := range []string{
		`<g transform="translate(160.00 125.00) rotate(90.00 100.00 25.00)">`,
		`d="M0,0H100.0V50.0H200.0"`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("no %s in\n%s", want, svg)
		}
	}
}

// scaledGroup is a group filling the anchor (160,100)-(360,200) that scales down by 2, holding inside.
func scaledGroup(inside string) string {
	return `<xdr:grpSp><xdr:nvGrpSpPr><xdr:cNvPr id="2" name="g"/><xdr:cNvGrpSpPr/></xdr:nvGrpSpPr>` +
		`<xdr:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="` + emu(200) + `" cy="` + emu(100) + `"/><a:chOff x="0" y="0"/><a:chExt cx="` + emu(200) + `" cy="` + emu(50) + `"/></a:xfrm></xdr:grpSpPr>` +
		inside + `</xdr:grpSp>`
}

// rectAt is a rect at (10,5), 50 by 25, in the units of what holds it.
const rectAt = `<xdr:sp macro="" textlink=""><xdr:nvSpPr><xdr:cNvPr id="5" name="r"/><xdr:cNvSpPr/></xdr:nvSpPr>` +
	`<xdr:spPr><a:xfrm><a:off x="95250" y="47625"/><a:ext cx="476250" cy="238125"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></xdr:spPr></xdr:sp>`

// What a scaled group holds is placed by its map: a group in it, and the rect that group holds, at (170,110); a
// frame in it at (170,110), 50 by 50. A group in it with no chOff or chExt places what it holds on the page's map.
func TestRenderPlacesWhatAScaledGroupHoldsByItsMap(t *testing.T) {
	inner := func(child string) string {
		return `<xdr:grpSp><xdr:nvGrpSpPr><xdr:cNvPr id="3" name="h"/><xdr:cNvGrpSpPr/></xdr:nvGrpSpPr>` +
			`<xdr:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="` + emu(100) + `" cy="` + emu(50) + `"/>` + child + `</a:xfrm></xdr:grpSpPr>` + rectAt + `</xdr:grpSp>`
	}
	frame := `<xdr:graphicFrame macro=""><xdr:nvGraphicFramePr><xdr:cNvPr id="4" name="f"/><xdr:cNvGraphicFramePr/></xdr:nvGraphicFramePr>` +
		`<xdr:xfrm><a:off x="95250" y="47625"/><a:ext cx="476250" cy="238125"/></xdr:xfrm><a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/chart">` +
		`<c:chart xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" r:id="rId9"/>` +
		`</a:graphicData></a:graphic></xdr:graphicFrame>`
	for name, c := range map[string]struct{ inside, want string }{
		"group":                   {inner(`<a:chOff x="0" y="0"/><a:chExt cx="` + emu(100) + `" cy="` + emu(50) + `"/>`), `<g transform="translate(170.00 110.00)">`},
		"group with no child box": {inner(""), `<g transform="translate(10.00 5.00)">`},
		"frame":                   {frame, `<rect x="170.0" y="110.0" width="50.0" height="50.0" fill="#F3E8FF"`},
	} {
		if svg := drawnAt(t, scaledGroup(c.inside)); !strings.Contains(svg, c.want) {
			t.Errorf("%s: no %s in\n%s", name, c.want, svg)
		}
	}
}

// An absolute anchor gives no box: what it holds lies where its xfrm says on the page.
func TestRenderPlacesWhatAnAbsoluteAnchorHoldsOnThePage(t *testing.T) {
	parts := anchoring("")
	parts["xl/drawings/drawing1.xml"] = `<xdr:wsDr xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main">` +
		`<xdr:absoluteAnchor><xdr:pos x="0" y="0"/><xdr:ext cx="0" cy="0"/>` + rectAt + `<xdr:clientData/></xdr:absoluteAnchor></xdr:wsDr>`
	if svg, want := render(t, openSheet(t, parts), nil), `<g transform="translate(10.00 5.00)">`; !strings.Contains(svg, want) {
		t.Errorf("no %s in\n%s", want, svg)
	}
}

// A group or a frame an anchor holds, turned a quarter, is drawn where the page's facts put it: in the anchor's
// outline before turning, so what a group holds lands in the box its fact gives. A chart's hole names the chart's part.
func TestRenderPutsAQuarterTurnedGroupAndFrameWhereTheFactsDo(t *testing.T) {
	const (
		turned = "5400000"
		inGrp  = "3"
		frame  = "4"
	)
	box := `<a:off x="0" y="0"/><a:ext cx="` + emu(200) + `" cy="` + emu(100) + `"/>`
	group := `<xdr:grpSp><xdr:nvGrpSpPr><xdr:cNvPr id="2" name="g"/><xdr:cNvGrpSpPr/></xdr:nvGrpSpPr>` +
		`<xdr:grpSpPr><a:xfrm rot="` + turned + `">` + box + `<a:chOff x="0" y="0"/><a:chExt cx="` + emu(200) + `" cy="` + emu(100) + `"/></a:xfrm></xdr:grpSpPr>` +
		`<xdr:sp macro="" textlink=""><xdr:nvSpPr><xdr:cNvPr id="` + inGrp + `" name="b"/><xdr:cNvSpPr/></xdr:nvSpPr>` +
		`<xdr:spPr><a:xfrm><a:off x="` + emu(20) + `" y="` + emu(10) + `"/><a:ext cx="` + emu(60) + `" cy="` + emu(30) + `"/></a:xfrm>` +
		`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom></xdr:spPr></xdr:sp></xdr:grpSp>`
	chart := `<xdr:graphicFrame macro=""><xdr:nvGraphicFramePr><xdr:cNvPr id="` + frame + `" name="f"/><xdr:cNvGraphicFramePr/></xdr:nvGraphicFramePr>` +
		`<xdr:xfrm rot="` + turned + `">` + box + `</xdr:xfrm><a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/chart">` +
		`<c:chart xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" r:id="rId9"/>` +
		`</a:graphicData></a:graphic></xdr:graphicFrame>`
	f1 := func(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) }
	f2 := func(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }
	for name, c := range map[string]struct {
		inside, id string
		drawn      func(model.Box) string
	}{
		"group": {group, inGrp, func(b model.Box) string { return `<g transform="translate(` + f2(b.X) + ` ` + f2(b.Y) + `)">` }},
		"frame": {chart, frame, func(b model.Box) string {
			return `<rect x="` + f1(b.X) + `" y="` + f1(b.Y) + `" width="` + f1(b.W) + `" height="` + f1(b.H) + `" fill="#F3E8FF" data-chart="xl/charts/chart1.xml"`
		}},
	} {
		parts := anchoring(c.inside)
		parts["xl/drawings/_rels/drawing1.xml.rels"] = `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId9" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/chart" Target="../charts/chart1.xml"/></Relationships>`
		r, err := read.Open(packSheet(t, parts))
		if err != nil {
			t.Fatal(err)
		}
		pg, err := r.Page(1)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		var fact *model.Box
		for _, s := range pg.Shapes {
			if s.ID == c.id {
				fact = &s.Box
			}
		}
		if fact == nil {
			t.Fatalf("%s: no shape %s in the facts %+v", name, c.id, pg.Shapes)
		}
		svg := render(t, openSheet(t, parts), nil)
		if want := c.drawn(*fact); !strings.Contains(svg, want) {
			t.Errorf("%s: facts put %s at %+v, but no %s in\n%s", name, c.id, *fact, want, svg)
		}
	}
}

// A line break inside a shape's text starts a new line, as one between runs does.
func TestRenderBreaksAShapesTextAtALineBreakInside(t *testing.T) {
	const part = "xl/drawings/drawing1.xml"
	data, err := os.ReadFile(filepath.Join("testdata", "sheet", filepath.FromSlash(part)))
	if err != nil {
		t.Fatal(err)
	}
	drawing := strings.Replace(string(data), "<a:t>Sideways text</a:t>", "<a:t>Sideways\ntext</a:t>", 1)
	svg := render(t, openSheet(t, map[string]string{part: drawing}), nil)
	for _, want := range []string{`>Sideways</text>`, `>text</text>`} {
		if !strings.Contains(svg, want) {
			t.Errorf("no %s", want)
		}
	}
}
