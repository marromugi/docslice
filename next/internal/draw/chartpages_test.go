package draw

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/canvas"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/ooxml"
)

// toPrintOf returns the parts of the copy made to print of a workbook, and the file of that copy.
func toPrintOf(t *testing.T, book string) (z *ooxml.Zip, changed map[string]string, parts []string, copied string) {
	t.Helper()
	z, alone, parts := aloneOf(t, book)
	changed, err := chartsToPrint(z, alone, parts)
	if err != nil {
		t.Fatal(err)
	}
	copied = filepath.Join(t.TempDir(), "charts.xlsx")
	if err := writeCopy(copied, z, changed); err != nil {
		t.Fatal(err)
	}
	return z, changed, parts, copied
}

// loose returns what is not whole about a workbook as a package: a relationship that leads to no part, a part of no
// listed type, and an r:id of a sheet or a drawing that names no relationship.
func loose(t *testing.T, book string) (found []string) {
	t.Helper()
	z, err := ooxml.Open(book)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	byName, byEnding := map[string]bool{}, map[string]bool{}
	for _, kind := range z.Tree(typesPart).Kids() {
		if name, ok := kind.Attr("PartName"); ok {
			byName[strings.TrimPrefix(name, "/")] = true
		}
		if ending, ok := kind.Attr("Extension"); ok {
			byEnding[ending] = true
		}
	}
	for _, name := range z.Names() {
		if name != typesPart && !byName[name] && !byEnding[strings.TrimPrefix(path.Ext(name), ".")] {
			found = append(found, name+" is of no listed type")
		}
		if strings.HasSuffix(name, ".rels") {
			continue
		}
		rels := z.RelsOf(name)
		for _, rel := range rels {
			if !z.Has(rel.Target) {
				found = append(found, name+" leads to "+rel.Target+", which is not there")
			}
		}
		if strings.HasPrefix(name, "xl/worksheets/") || strings.HasPrefix(name, "xl/docslice/") || strings.HasPrefix(name, "xl/drawings/") {
			for _, id := range regexpIDs.FindAllStringSubmatch(string(z.Read(name)), -1) {
				if _, ok := rels.ByID(id[1]); !ok {
					found = append(found, name+" names the relationship "+id[1]+", which it has not")
				}
			}
		}
	}
	return found
}

// regexpIDs finds the relationships a part names.
var regexpIDs = regexp.MustCompile(` r:(?:id|embed)="([^"]*)"`)

// The copy made to print leaves the workbook's own sheets and charts as the file has them, and gives each chart a
// sheet that prints on one page, with a copy of the chart framed by the mark, in the chart's size. Every part of it is
// of a listed type and every relationship leads to a part: a strict reader takes it.
func TestTheCopyToPrintIsWholeAndFramesEachChart(t *testing.T) {
	book := chartBook(t)
	z, changed, parts, copied := toPrintOf(t, book)
	if got := loose(t, copied); got != nil {
		t.Errorf("the copy is not whole: %v", got)
	}
	_, alone, _ := aloneOf(t, book)
	if got := loose(t, writtenCopy(t, z, alone)); len(got) == 0 {
		t.Error("the copy LibreOffice is given counts as whole: the check sees nothing")
	}
	for _, own := range []string{"xl/worksheets/_rels/data.xml.rels", "xl/worksheets/_rels/shown.xml.rels", shown, dataSheet, greenPart, bluePart, redPart} {
		if _, ok := changed[own]; ok {
			t.Errorf("%s of the workbook is changed", own)
		}
	}
	sizes, err := framedSizes(copied)
	if err != nil || len(sizes) != len(parts) {
		t.Fatalf("the sizes read back are %v, %v; want one for each of %v", sizes, err, parts)
	}
	types := changed[typesPart]
	for i, part := range parts {
		sheet, drawing := aloneParts(i + 1)
		copy := fmt.Sprintf("xl/charts/docslice%d.xml", i+1)
		if changed[copy] != string(z.Read(part)) {
			t.Errorf("%s is not the chart of %s", copy, part)
		}
		for name, kind := range map[string]string{sheet: sheetType, drawing: drawingType, copy: chartType} {
			if !strings.Contains(types, `PartName="/`+name+`" ContentType="`+kind+`"`) {
				t.Errorf("%s is not listed as %s in %s", name, kind, types)
			}
		}
		if !inOrder(changed[sheet], `<sheetPr><pageSetUpPr fitToPage="1"/></sheetPr>`, `<sheetData>`, `<pageSetup fitToWidth="1" fitToHeight="1"/>`, `<drawing r:id="rId1"/>`) {
			t.Errorf("sheet %d does not fit one page: %s", i+1, changed[sheet])
		}
		if strings.Contains(changed[sheet], "<c ") {
			t.Errorf("sheet %d holds cells, which would print: %s", i+1, changed[sheet])
		}
		m := aloneSize.FindStringSubmatch(alone[drawing])
		cx, cy := ooxml.Int(m[1]), ooxml.Int(m[2])
		if sizes[i] != [2]int{cx, cy} {
			t.Errorf("chart %d is %v in the copy to print and %d by %d in the other", i+1, sizes[i], cx, cy)
		}
		// The frame's line is 8 px wide and centred on its shape's edge, so the shape starts 4 px before the chart
		// and is 8 px larger: the line's inner edge is the chart's edge. The frame comes after the chart, above it.
		if !inOrder(changed[drawing],
			`<xdr:colOff>114300</xdr:colOff>`, `<xdr:rowOff>114300</xdr:rowOff>`, fmt.Sprintf(`<xdr:ext cx="%d" cy="%d"/>`, cx, cy), `<c:chart `,
			`<xdr:colOff>76200</xdr:colOff>`, `<xdr:rowOff>76200</xdr:rowOff>`, fmt.Sprintf(`<xdr:ext cx="%d" cy="%d"/>`, cx+76200, cy+76200),
			`<a:noFill/><a:ln w="76200"><a:solidFill><a:srgbClr val="FF00FF"/>`) {
			t.Errorf("drawing %d does not frame the chart: %s", i+1, changed[drawing])
		}
		if rels := z2(t, copied).RelsOf(drawing); len(rels) != 1 || rels[0].Target != copy {
			t.Errorf("drawing %d leads to %v", i+1, rels)
		}
	}
}

func z2(t *testing.T, file string) *ooxml.Zip {
	t.Helper()
	z, err := ooxml.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { z.Close() })
	return z
}

func writtenCopy(t *testing.T, z *ooxml.Zip, changed map[string]string) string {
	t.Helper()
	to := filepath.Join(t.TempDir(), "copy.xlsx")
	if err := writeCopy(to, z, changed); err != nil {
		t.Fatal(err)
	}
	return to
}

// A chart's copy keeps what its relationships lead to, but for how its kind looks in Excel's lists; a pivot chart is
// copied as it is, with no cells for it; a workbook with macros is copied as one without; and a part already of the
// copy's name is not written over.
func TestTheCopyToPrintOfAnOddWorkbook(t *testing.T) {
	const links = "xl/charts/_rels/green.xml.rels"
	pivot := `<c:pivotSource><c:name>[b.xlsx]Data!P1</c:name><c:fmtId val="0"/></c:pivotSource><c:chart>`
	book := chartBook(t, func(parts map[string]string) {
		parts[links] = `<Relationships xmlns="` + relationsNS + `"><Relationship Id="rId1" Type="http://schemas.microsoft.com/office/2011/relationships/chartStyle" Target="style1.xml"/>` +
			`<Relationship Id="rId2" Type="http://schemas.microsoft.com/office/2011/relationships/chartColorStyle" Target="colors1.xml"></Relationship>` +
			`<Relationship Id="rId3" Type="` + ooxml.R + `/image" Target="../media/image1.png"/></Relationships>`
		parts["xl/charts/style1.xml"], parts["xl/charts/colors1.xml"], parts["xl/media/image1.png"] = "<a/>", "<a/>", "png"
		parts["xl/charts/docslice2.xml"] = "<taken/>"
		parts["xl/vbaProject.bin"] = "macros"
		replacing(t, greenPart, `<c:chart>`, pivot)(parts)
		replacing(t, typesPart, bookType, bookWithMacros)(parts)
		replacing(t, typesPart, `<Default Extension="xml"`, `<Default Extension="png" ContentType="image/png"/><Default Extension="bin" ContentType="application/vnd.ms-office.vbaProject"/><Default Extension="xml"`)(parts)
		replacing(t, "xl/_rels/workbook.xml.rels", `</Relationships>`, `<Relationship Id="rId9" Type="http://schemas.microsoft.com/office/2006/relationships/vbaProject" Target="vbaProject.bin"/></Relationships>`)(parts)
	})
	z, changed, _, copied := toPrintOf(t, book)
	if got := loose(t, copied); got != nil {
		t.Errorf("the copy is not whole: %v", got)
	}
	kept := changed["xl/charts/_rels/docslice1.xml.rels"]
	if strings.Contains(kept, "Style") || !strings.Contains(kept, `Target="../media/image1.png"`) || strings.Count(kept, "<Relationship ") != 1 {
		t.Errorf("the green chart's copy leads to %s", kept)
	}
	if changed["xl/charts/docslice1.xml"] != string(z.Read(greenPart)) || !strings.Contains(changed["xl/charts/docslice1.xml"], pivot+`<c:autoTitleDeleted`) ||
		!strings.Contains(changed["xl/charts/docslice1.xml"], `<c:f>Data!$A$1:$A$1</c:f>`) {
		t.Errorf("the pivot chart's copy is %s", changed["xl/charts/docslice1.xml"])
	}
	if _, ok := changed["xl/charts/docslice2.xml"]; ok || changed["xl/charts/docslice2_.xml"] != string(z.Read(bluePart)) {
		t.Errorf("the part that was there is written over: %v", changed["xl/charts/docslice2.xml"])
	}
	if types := changed[typesPart]; strings.Contains(types, "macroEnabled") || !strings.Contains(types, `PartName="/xl/workbook.xml" ContentType="`+bookType+`"`) {
		t.Errorf("the workbook is listed as %s", types)
	}
	if rels := changed["xl/_rels/workbook.xml.rels"]; strings.Contains(rels, "vbaProject") || strings.Count(rels, "<Relationship ") != 4+3 {
		t.Errorf("the workbook leads to %s", rels)
	}
}

// framedPage is a white picture with the mark's frame around the box, its line the width.
func framedPage(w, h int, box model.Box, line float64) *canvas.Canvas {
	c := &canvas.Canvas{W: w, H: h, Px: bytes.Repeat([]byte{255}, w*h*3), Scale: 1}
	c.Frame(box, canvas.Color{255, 0, 255}, line, false)
	return c
}

// chartIn returns where the chart cx by cy pixels lies on a picture, by the mark's frame found on it.
func chartIn(c *canvas.Canvas, cx, cy float64) (model.Box, bool) {
	outer, ok := framed(c)
	if !ok {
		return model.Box{}, false
	}
	return outer.chart(c, int(cx*ooxml.EMU), int(cy*ooxml.EMU))
}

// Where the chart lies is worked out from the frame's outer edge and the chart's size, wherever on the picture the
// frame lies, however the sheet was shrunk, and whatever the chart holds, the mark's color at its own edge too. A
// frame of other proportions, or one that is not whole on the picture, gives nothing.
func TestTheChartIsFoundByItsFrame(t *testing.T) {
	magenta := canvas.Color{255, 0, 255}
	box := model.Box{X: 40, Y: 30, W: 200, H: 100}
	for what, paint := range map[string]func(c *canvas.Canvas){
		"a chart that holds nothing":                func(*canvas.Canvas) {},
		"the mark's color inside the chart":         func(c *canvas.Canvas) { c.Fill(model.Box{X: 60, Y: 50, W: 100, H: 50}, magenta) },
		"a chart all of the mark's color":           func(c *canvas.Canvas) { c.Fill(box, magenta) },
		"a chart of a color near the mark's":        func(c *canvas.Canvas) { c.Fill(box, canvas.Color{204, 51, 204}) },
		"a chart with a border of the mark's color": func(c *canvas.Canvas) { c.Frame(model.Box{X: 43, Y: 33, W: 194, H: 94}, magenta, 3, false) },
	} {
		c := framedPage(400, 300, box, 8)
		paint(c)
		if got, ok := chartIn(c, 200, 100); !ok || got != box {
			t.Errorf("%s: %+v, %v; want %+v", what, got, ok, box)
		}
	}
	// A sheet shrunk to its page: the chart 400 by 200 at half its size, and one 10 by 1000 at 1.66 of it, whose frame
	// is 43 pixels wide where 43.2 would be exact.
	if got, ok := chartIn(framedPage(400, 300, model.Box{X: 40, Y: 30, W: 200, H: 100}, 4), 400, 200); !ok || got != box {
		t.Errorf("a chart at half its size: %+v, %v; want %+v", got, ok, box)
	}
	got, ok := chartIn(framedPage(100, 1800, model.Box{X: 23, Y: 33, W: 17, H: 1660}, 13), 10, 1000)
	if want := (model.Box{X: 23, Y: 33, W: 17, H: 1660}); !ok || math.Abs(got.X-want.X) > 0.5 || math.Abs(got.Y-want.Y) > 0.5 || math.Abs(got.W-want.W) > 1 || math.Abs(got.H-want.H) > 1 {
		t.Errorf("a narrow chart taller than its page: %+v, %v; want about %+v", got, ok, want)
	}
	for what, size := range map[string][2]float64{"lower": {200, 94}, "taller": {200, 106}, "narrower": {190, 100}, "turned": {100, 200}, "of no size": {0, 100}, "of no height": {200, 0}} {
		if got, ok := chartIn(framedPage(400, 300, box, 8), size[0], size[1]); ok {
			t.Errorf("the frame of a chart 200 by 100 is taken for one %s, %v: %+v", what, size, got)
		}
	}
	if _, ok := chartIn(framedPage(400, 300, box, 8), 200, 102); !ok {
		t.Error("a frame two pixels off is not taken for the chart's")
	}
	if got, ok := chartIn(framedPage(400, 300, box, 8), 200, 103); ok {
		t.Errorf("a frame three pixels off is taken for the chart's: %+v", got)
	}
	if got, ok := framed(&canvas.Canvas{W: 40, H: 30, Px: bytes.Repeat([]byte{255}, 40*30*3), Scale: 1}); ok {
		t.Errorf("a page with no mark frames %+v", got)
	}
	for what, cut := range map[string]model.Box{
		"its right side":           {X: 240, Y: 0, W: 160, H: 300},
		"its bottom side":          {X: 0, Y: 130, W: 400, H: 170},
		"its left side":            {X: 0, Y: 0, W: 40, H: 300},
		"its top side":             {X: 0, Y: 0, W: 400, H: 30},
		"a part of its left side":  {X: 32, Y: 90, W: 8, H: 20},
		"a part of its right side": {X: 240, Y: 50, W: 8, H: 20},
		"a part of its top":        {X: 130, Y: 22, W: 20, H: 8},
		"a part of its bottom":     {X: 130, Y: 130, W: 20, H: 8},
		"the outer half of a side": {X: 32, Y: 90, W: 4, H: 20},
		"its line near a corner":   {X: 32, Y: 36, W: 8, H: 10},
		"its line near the other":  {X: 32, Y: 113, W: 8, H: 10},
		"the middle of its left":   {X: 33, Y: 90, W: 3, H: 20},
		"the middle of its right":  {X: 244, Y: 50, W: 3, H: 20},
		"the middle of its top":    {X: 130, Y: 23, W: 20, H: 3},
		"the middle of its bottom": {X: 130, Y: 134, W: 20, H: 3},
	} {
		c := framedPage(400, 300, box, 8)
		c.Fill(cut, canvas.White)
		if got, ok := chartIn(c, 200, 100); ok {
			t.Errorf("a frame without %s frames %+v", what, got)
		}
	}
	c := framedPage(400, 300, box, 8)
	c.Fill(model.Box{X: 37, Y: 90, W: 3, H: 20}, canvas.White) // the line's inner part is the chart's to paint over
	if got, ok := chartIn(c, 200, 100); !ok || got != box {
		t.Errorf("a frame whose line is thinner at a place: %+v, %v", got, ok)
	}
}

// madeByLibreOffice has LibreOffice make the PDF of a workbook. In these tests LibreOffice stands in for Excel as the
// maker of the PDF only: what they show is the way from a PDF's pages to the charts' pictures, not what Excel prints.
func madeByLibreOffice(t *testing.T, book, pdf string) {
	t.Helper()
	if err := (LibreOffice{}).PDF(book, pdf); err != nil {
		t.Fatal(err)
	}
}

func needsLibreOfficeAndPoppler(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("runs LibreOffice")
	}
	for _, tool := range []string{"soffice", "pdftoppm", "pdfinfo"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(err)
		}
	}
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
}

// wideAndTall makes the blue chart about 60 cm wide and the red one about 70 cm tall: each larger than a page.
func wideAndTall(t *testing.T) func(map[string]string) {
	return func(parts map[string]string) {
		replacing(t, shownOver, anchorCell("from", 7, 2)+anchorCell("to", 11, 12), anchorCell("from", 7, 2)+anchorCell("to", 43, 12))(parts)
		replacing(t, shownOver, anchorCell("from", 1, 1)+anchorCell("to", 5, 11), anchorCell("from", 1, 1)+anchorCell("to", 5, 134))(parts)
	}
}

// middle returns the color in the middle of a picture, and its size.
func middle(t *testing.T, file string) (rgb [3]uint8, w, h int) {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	pic, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	b := pic.Bounds()
	r, g, bl, _ := pic.At(b.Dx()/2, b.Dy()/2).RGBA()
	return [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(bl >> 8)}, b.Dx(), b.Dy()
}

// isChart checks that a picture is the chart cx by cy of the bar's color: of the chart's proportions, with the
// pixels the chart has on its sheet up to the most a picture is cut with, and none of the frame left on it.
func isChart(t *testing.T, what, file string, cx, cy int, bar [3]uint8) {
	t.Helper()
	rgb, w, h := middle(t, file)
	if rgb != bar {
		t.Errorf("%s: the middle is %v, want %v", what, rgb, bar)
	}
	wantW, wantH := float64(cx)/ooxml.EMU*2, float64(cy)/ooxml.EMU*2
	if most := max(wantW, wantH); most > mostChartSide {
		wantW, wantH = wantW*mostChartSide/most, wantH*mostChartSide/most
	}
	if near := max(2, wantW/250); math.Abs(float64(w)-wantW) > near || math.Abs(float64(h)-wantH) > max(2, wantH/250) || math.Abs(float64(h)-float64(w)*wantH/wantW) > 3 && math.Abs(float64(w)-float64(h)*wantW/wantH) > 3 {
		t.Errorf("%s: the picture is %d by %d, want %.0f by %.0f", what, w, h, wantW, wantH)
	}
	data, _ := os.ReadFile(file)
	pic, _ := png.Decode(bytes.NewReader(data))
	marked := func(x, y int) bool {
		r, g, b, _ := pic.At(x, y).RGBA()
		return r>>8 >= 160 && g>>8 <= 96 && b>>8 >= 160
	}
	for x := 0; x < w; x++ {
		if marked(x, 0) || marked(x, h-1) {
			t.Fatalf("%s: the frame is left on the picture at its top or bottom, %d along", what, x)
		}
	}
	for y := 0; y < h; y++ {
		if marked(0, y) || marked(w-1, y) {
			t.Fatalf("%s: the frame is left on the picture at its left or right, %d down", what, y)
		}
	}
}

// The pictures cut from the pages of a real PDF of the copy made to print are the charts, in the charts' order and
// at their proportions: also a chart wider than a page and one taller, which the copy keeps on one page each. Too
// few pages, a page that frames a chart of another size, and pages with no frame give none. The PDF is LibreOffice's,
// standing in for Excel's.
func TestChartsAreCutFromThePagesOfAPDF(t *testing.T) {
	needsLibreOfficeAndPoppler(t)
	bars := [][3]uint8{{0, 255, 0}, {0, 0, 255}, {255, 0, 0}}
	for what, change := range map[string]func(map[string]string){"as it is": func(map[string]string) {}, "a wide chart and a tall one": wideAndTall(t)} {
		t.Run(what, func(t *testing.T) {
			book := chartBook(t, change)
			_, _, parts, copied := toPrintOf(t, book)
			if want := []string{greenPart, bluePart, redPart}; !reflect.DeepEqual(parts, want) {
				t.Fatalf("the charts are %v", parts)
			}
			folder := t.TempDir()
			pdf := filepath.Join(folder, "charts.pdf")
			madeByLibreOffice(t, copied, pdf)
			sizes, err := framedSizes(copied)
			if err != nil {
				t.Fatal(err)
			}
			if what != "as it is" && (float64(sizes[1][0])/ooxml.EMU < 2000 || float64(sizes[2][1])/ooxml.EMU < 2300) {
				t.Fatalf("the charts are not larger than a page: %v", sizes)
			}
			pages, err := pdfPages(pdf)
			if err != nil {
				t.Fatal(err)
			}
			files, why, err := chartsOfPages(pdf, sizes, folder)
			if err != nil || len(files) != 3 || why != "" {
				t.Fatalf("the pictures are %v, %q, %v", files, why, err)
			}
			for i, file := range files {
				isChart(t, parts[i], file, sizes[i][0], sizes[i][1], bars[i])
			}
			many := slices.Repeat(sizes[:1], pages+1)
			none := t.TempDir()
			if got, why, err := chartsOfPages(pdf, many, none); err != nil || got == nil || len(got) != 0 || why != fmt.Sprintf("the PDF has fewer pages (%d) than the workbook has charts (%d)", pages, pages+1) {
				t.Errorf("more charts than pages give %v, %q, %v", got, why, err)
			}
			want := fmt.Sprintf("page %d of %d does not frame chart 2 of 3 whole, %d by %d EMU", pages-1, pages, sizes[1][0], sizes[1][1]*2)
			if got, why, err := chartsOfPages(pdf, [][2]int{sizes[0], {sizes[1][0], sizes[1][1] * 2}, sizes[2]}, none); err != nil || got == nil || len(got) != 0 || why != want {
				t.Errorf("a page that frames a chart of another size gives %v, %q, %v; want %q", got, why, err, want)
			}
			if left, _ := filepath.Glob(filepath.Join(none, "*")); len(left) != 0 {
				t.Errorf("the pictures of a PDF that gave none are left: %v", left)
			}
			if got, _, err := chartsOfPages(pdf, sizes[1:], t.TempDir()); err != nil || len(got) != 2 {
				t.Errorf("the last two pages give %v, %v", got, err)
			} else {
				isChart(t, "the last page but one", got[0], sizes[1][0], sizes[1][1], bars[1])
				isChart(t, "the last page", got[1], sizes[2][0], sizes[2][1], bars[2])
			}
		})
	}
	t.Run("pages with no frame", func(t *testing.T) {
		book := chartBook(t)
		z, alone, _ := aloneOf(t, book)
		pdf := filepath.Join(t.TempDir(), "charts.pdf")
		madeByLibreOffice(t, writtenCopy(t, z, alone), pdf)
		if got, why, err := chartsOfPages(pdf, [][2]int{{2438400, 1714500}}, t.TempDir()); err != nil || got == nil || len(got) != 0 || !strings.Contains(why, "does not frame chart 1 of 1 whole") {
			t.Errorf("pages with no frame give %v, %q, %v", got, why, err)
		}
	})
}

// givenToExcel returns the workbook Excel was given to open, by the place it was given to save at.
func givenToExcel(t *testing.T, made string) string {
	t.Helper()
	given, _ := filepath.Glob(filepath.Join(filepath.Dir(made), "docslice-charts-*.xlsx"))
	if len(given) != 1 {
		t.Fatalf("Excel was given %v", given)
	}
	return given[0]
}

// excelScript is the script as it was written from the spike's, whole: a change to it is a change here too, and is
// run against Microsoft Excel before it is made.
const excelScript = `on run {src, made}
	set srcFile to POSIX file src
	tell application "Microsoft Excel"
		try
			open srcFile
		on error
			open workbook workbook file name src
		end try
		set book to active workbook
		try
			save workbook as book filename made file format PDF file format
		on error what number n
			close book saving no
			error what number n
		end try
		close book saving no
	end tell
end run
`

// Excel is given the copy made to print, under a name of docslice's own, and the place to save, and its PDF's last
// pages become the charts' pictures: each chart its own, clear where the chart says so. The PDF is LibreOffice's,
// standing in for Excel's.
func TestExcelIsAskedForTheChartsOfASheet(t *testing.T) {
	needsLibreOfficeAndPoppler(t)
	book := chartBook(t)
	m, all := aMac(t, []string{Excel}, "", func(_ context.Context, made string) ([]byte, error) {
		return nil, (LibreOffice{}).PDF(givenToExcel(t, made), made)
	})
	own := &Own{chart: m}
	found, err := own.charts(book)
	if err != nil {
		t.Fatal(err)
	}
	if len(*all) != 1 {
		t.Fatalf("asked %d times", len(*all))
	}
	kept, err := own.cache(book)
	if err != nil {
		t.Fatal(err)
	}
	a := (*all)[0]
	folder := filepath.Join(kept, "charts")
	if a.script != excelScript {
		t.Errorf("Excel was given\n%s", a.script)
	}
	if want := []string{"-", filepath.Join(folder, "asked", "docslice-charts-"), filepath.Join(folder, "asked", "charts.pdf")}; len(a.args) != 3 || a.args[0] != want[0] ||
		!regexp.MustCompile("^"+regexp.QuoteMeta(want[1])+`[0-9a-f]{12}\.xlsx$`).MatchString(a.args[1]) || a.args[2] != want[2] || a.made != "none" {
		t.Errorf("osascript was run with %q, and at the place to save lay %s; want %q and none", a.args, a.made, want)
	}
	if !strings.HasSuffix(kept, "-microsoft-none") {
		t.Errorf("the pictures are kept in %s", kept)
	}
	if left, _ := filepath.Glob(filepath.Join(folder, "*")); len(left) != 4 { // three pictures and their list
		t.Errorf("left %v", left)
	}
	wantClear := map[string]bool{greenPart: false, bluePart: false, redPart: true}
	bars := map[string][3]uint8{greenPart: {0, 255, 0}, bluePart: {0, 0, 255}, redPart: {255, 0, 0}}
	if len(found) != 3 {
		t.Fatalf("found %v", found)
	}
	for part, c := range found {
		if rgb, _, _ := middle(t, c.File); rgb != bars[part] || c.Clear != wantClear[part] {
			t.Errorf("%s: the middle of its picture is %v and it is clear: %v", part, rgb, c.Clear)
		}
	}
	if _, err := own.charts(book); err != nil || len(*all) != 1 {
		t.Errorf("asked again for charts already drawn: %d times, %v", len(*all), err)
	}
}

// What Excel is given to open is the copy made to print, whole: nothing in it leads nowhere.
func TestExcelIsGivenTheCopyToPrint(t *testing.T) {
	book := chartBook(t)
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	fakePrograms(t, map[string]string{"pdfinfo": "", "pdftoppm": ""})
	var wasLoose []string
	var sizes [][2]int
	m, all := aMac(t, []string{Excel}, "", func(_ context.Context, made string) ([]byte, error) {
		given := givenToExcel(t, made)
		wasLoose = loose(t, given)
		sizes, _ = framedSizes(given)
		return nil, nil
	})
	_, err := (&Own{chart: m}).charts(book)
	if err == nil || err.Error() != "Microsoft Excel made no PDF of the workbook to cut a sheet's charts from" || !errors.Is(err, ErrNoPDF) || len(*all) != 1 {
		t.Fatalf("asked %d times: %v", len(*all), err)
	}
	if wasLoose != nil || len(sizes) != 3 {
		t.Errorf("Excel was given a workbook that frames %d charts and is not whole: %v", len(sizes), wasLoose)
	}
}

// Excel that cannot be asked is said in words a person can act on, and stops the sheet's drawing; a workbook none
// of whose charts lies on a sheet asks nobody.
func TestExcelThatCannotBeAsked(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	fakePrograms(t, map[string]string{"pdfinfo": "", "pdftoppm": ""})
	book := chartBook(t)
	for what, c := range map[string]struct {
		installed []string
		answer    func(context.Context, string) ([]byte, error)
		want      string
	}{
		"not installed": {nil, writes, "Microsoft Excel is not installed on this Mac, and the charts of a sheet need it; `docslice doctor` says what can be drawn here"},
		"not let": {[]string{Excel}, fails("execution error: Not authorized to send Apple events to Microsoft Excel. (-1743)\n"),
			"macOS has not let this terminal control Microsoft Excel: allow it in System Settings > Privacy & Security > Automation, under the terminal or the app docslice runs in, and run this again"},
		"another failure": {[]string{Excel}, fails("execution error: Microsoft Excel got an error: Parameter error. (-50)\n"),
			"Microsoft Excel could not make the PDF: execution error: Microsoft Excel got an error: Parameter error. (-50) (exit status 1)"},
	} {
		m, _ := aMac(t, c.installed, "", c.answer)
		own := &Own{chart: m}
		if found, err := own.charts(book); err == nil || err.Error() != c.want || found != nil {
			t.Errorf("%s: %v, %v", what, found, err)
		}
		kept, _ := own.cache(book)
		if left, _ := filepath.Glob(filepath.Join(kept, "charts", "*")); len(left) != 0 {
			t.Errorf("%s: left %v", what, left)
		}
	}
	m, all := aMac(t, []string{Excel}, "", writes)
	unshown := chartBook(t, func(parts map[string]string) {
		for _, sheet := range []string{dataSheet, shown} {
			replacing(t, sheet, `<drawing r:id="rId1"/>`, ``)(parts)
			delete(parts, relsPart(sheet))
		}
	})
	if found, err := (&Own{chart: m}).charts(unshown); err != nil || found == nil || len(found) != 0 || len(*all) != 0 {
		t.Errorf("a workbook whose charts lie on no sheet: %v, %v, asked %d times", found, err, len(*all))
	}
	was := system
	system = "linux"
	defer func() { system = was }()
	if _, err := (Microsoft{}).ChartPictures(book, t.TempDir()); err == nil || err.Error() != macOnly+"; choose LibreOffice here (DOCSLICE_OFFICE=libreoffice)" {
		t.Errorf("off a Mac: %v", err)
	}
}

// When no chart can be cut from Excel's PDF, the charts stay holes, and the PDF is left with why beside it for a
// person to look at. The PDF is LibreOffice's, of the workbook as it is, standing in for an Excel that printed no frame.
func TestWhyNoChartWasCutIsLeftWithThePDF(t *testing.T) {
	needsLibreOfficeAndPoppler(t)
	book := chartBook(t)
	m, _ := aMac(t, []string{Excel}, "", func(_ context.Context, made string) ([]byte, error) {
		return nil, (LibreOffice{}).PDF(book, made)
	})
	own := &Own{chart: m}
	found, err := own.charts(book)
	if err != nil || found == nil || len(found) != 0 {
		t.Fatalf("found %v, %v", found, err)
	}
	kept, _ := own.cache(book)
	why, err := os.ReadFile(filepath.Join(kept, "charts", "charts-not-cut.txt"))
	if err != nil || string(why) != "the PDF has fewer pages (1) than the workbook has charts (3)\n" {
		t.Errorf("why says %q, %v", why, err)
	}
	if st, err := os.Stat(filepath.Join(kept, "charts", "charts.pdf")); err != nil || st.Size() == 0 {
		t.Errorf("the PDF is not left: %v", err)
	}
}

// The name Excel is given a workbook by is another for another workbook: Excel opens no second one of a name.
func TestExcelIsGivenEachWorkbookByItsOwnName(t *testing.T) {
	name := func(content string) string {
		t.Helper()
		book := filepath.Join(t.TempDir(), "charts.xlsx")
		if err := os.WriteFile(book, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		as, err := askedCharts(book)
		if err != nil {
			t.Fatal(err)
		}
		return as
	}
	one := name("a book")
	if !regexp.MustCompile(`^docslice-charts-[0-9a-f]{12}\.xlsx$`).MatchString(one) || one != name("a book") || one == name("another book") {
		t.Errorf("the names are %s, %s and %s", one, name("a book"), name("another book"))
	}
	if _, err := askedCharts(filepath.Join(t.TempDir(), "none.xlsx")); err == nil {
		t.Error("a workbook that is not there has a name")
	}
}

// Excel is not asked for a PDF that poppler is not here to read.
func TestExcelIsNotAskedWithoutPoppler(t *testing.T) {
	needsLibreOfficeAndPoppler(t)
	book := chartBook(t)
	m, all := aMac(t, []string{Excel}, "", func(context.Context, string) ([]byte, error) { return nil, nil })
	t.Setenv("PATH", t.TempDir())
	_, err := (&Own{chart: m}).charts(book)
	if want := "the charts of a sheet need `pdfinfo` on PATH (poppler) to be cut from Microsoft Excel's PDF; `docslice doctor` says what can be drawn here"; err == nil || err.Error() != want || len(*all) != 0 {
		t.Errorf("the error is %v, and osascript ran %d times; want %s and none", err, len(*all), want)
	}
}
