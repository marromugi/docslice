package draw

import (
	"fmt"
	"html"
	"math"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/marromugi/docslice/internal/canvas"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/ooxml"
)

// A program that draws a workbook's charts only by printing the workbook is given a copy to print, and the charts are
// cut from the pages. Which page is a chart's, and where on it the chart lies, is read from the page: each chart's
// sheet frames the chart with a mark, and prints one page.

// The mark is a frame in a color of its own. Its inner edge is the edge of the chart.
const (
	markRGB   = "FF00FF"
	markWidth = int(8 * ooxml.EMU) // of the frame's line
	markRoom  = int(4 * ooxml.EMU) // left clear between the sheet's corner and the frame
)

// mostChartSide is the most pixels a chart's picture is cut with along its longer side.
const mostChartSide = 4000

// mostChartDPI is how finely a page is drawn at most to cut a chart from it.
const mostChartDPI = 16 * pageDPI

const (
	sheetType   = "application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"
	drawingType = "application/vnd.openxmlformats-officedocument.drawing+xml"
	chartType   = "application/vnd.openxmlformats-officedocument.drawingml.chart+xml"
	typesNS     = "http://schemas.openxmlformats.org/package/2006/content-types"
	typesPart   = "[Content_Types].xml"
)

var (
	// aloneSize finds the size chartsAlone gives a chart on its sheet.
	aloneSize = regexp.MustCompile(`<xdr:ext cx="(\d+)" cy="(\d+)"/>`)
	// typesEnd finds where the list of types ends.
	typesEnd = regexp.MustCompile(`</(?:\w+:)?Types\s*>`)
	// lookLinks finds a chart's relationships to how its kind looks in Excel's lists: the chart draws without them.
	lookLinks = regexp.MustCompile(`<(?:\w+:)?Relationship\b[^>]*/(?:chartStyle|chartColorStyle)["'][^>]*>(?:\s*</(?:\w+:)?Relationship\s*>)?`)
	// macroLink finds a workbook's relationship to its macros.
	macroLink = regexp.MustCompile(`<(?:\w+:)?Relationship\b[^>]*/vbaProject["'][^>]*>(?:\s*</(?:\w+:)?Relationship\s*>)?`)
)

// The types of a workbook's main part, with macros and without.
const (
	bookWithMacros = "application/vnd.ms-excel.sheet.macroEnabled.main+xml"
	bookType       = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"
)

// aloneParts returns the parts chartsAlone adds for the chart of the number, counted from 1.
func aloneParts(number int) (sheet, drawing string) {
	n := strconv.Itoa(number)
	return "xl/docslice/sheet" + n + ".xml", "xl/docslice/drawing" + n + ".xml"
}

// chartsToPrint returns the parts to change or add for the copy a program prints, from those of chartsAlone. The
// workbook's own sheets stay as the file has them, with what lies over them. After them each chart has a sheet that
// prints on one page, where a copy of the chart's part lies framed by the mark. Every added part is in the list of
// types, and the workbook holds no macros: a program that opens it asks nobody whether they may run.
func chartsToPrint(z *ooxml.Zip, alone map[string]string, parts []string) (map[string]string, error) {
	const book = "xl/workbook.xml"
	changed := map[string]string{book: alone[book], relsPart(book): macroLink.ReplaceAllString(alone[relsPart(book)], "")}
	kinds := map[string]string{}
	for _, kind := range z.Tree(typesPart).Kids() {
		if part, ok := kind.Attr("PartName"); ok {
			kinds[strings.TrimPrefix(part, "/")], _ = kind.Attr("ContentType")
		}
	}
	var listed strings.Builder
	list := func(part, kind string) {
		listed.WriteString(`<Override xmlns="` + typesNS + `" PartName="/` + html.EscapeString(part) + `" ContentType="` + html.EscapeString(kind) + `"/>`)
	}
	for i, part := range parts {
		sheet, drawing := aloneParts(i + 1)
		size := aloneSize.FindStringSubmatch(alone[drawing])
		if size == nil {
			return nil, fmt.Errorf("the copy of the workbook holds no size for chart %d", i+1)
		}
		cx, cy := ooxml.Int(size[1]), ooxml.Int(size[2])
		copied := path.Dir(part) + "/docslice" + strconv.Itoa(i+1) + ".xml" // beside the chart: what its relationships lead to stays where they say
		for z.Has(copied) {
			copied = strings.TrimSuffix(copied, ".xml") + "_.xml"
		}
		changed[copied] = string(z.Read(part))
		if z.Has(relsPart(part)) {
			changed[relsPart(copied)] = lookLinks.ReplaceAllString(string(z.Read(relsPart(part))), "")
		}
		kind := kinds[part]
		if kind == "" {
			kind = chartType
		}
		changed[sheet] = `<worksheet xmlns="` + ooxml.X + `" xmlns:r="` + ooxml.R + `"><sheetPr><pageSetUpPr fitToPage="1"/></sheetPr>` +
			`<cols><col min="1" max="1" width="20" customWidth="1"/></cols><sheetData><row r="1" ht="30" customHeight="1"/></sheetData>` + // room in the first cell for where the frame and the chart start
			`<pageMargins left="0.75" right="0.75" top="1" bottom="1" header="0.5" footer="0.5"/><pageSetup fitToWidth="1" fitToHeight="1"/><drawing r:id="rId1"/></worksheet>`
		changed[relsPart(sheet)] = relationships(relationship("rId1", "drawing", drawing))
		changed[drawing] = framedChart(cx, cy)
		changed[relsPart(drawing)] = relationships(relationship("rId1", "chart", copied))
		list(sheet, sheetType)
		list(drawing, drawingType)
		list(copied, kind)
	}
	types := strings.ReplaceAll(string(z.Read(typesPart)), bookWithMacros, bookType)
	if !typesEnd.MatchString(types) {
		return nil, fmt.Errorf("the workbook's list of types does not end")
	}
	changed[typesPart] = typesEnd.ReplaceAllStringFunc(types, func(end string) string { return listed.String() + end })
	return changed, nil
}

// framedChart returns the drawing of a chart's sheet: the mark's frame, and inside it the chart, cx by cy.
func framedChart(cx, cy int) string {
	anchor := func(at, w, h int, inner string) string {
		return fmt.Sprintf(`<xdr:oneCellAnchor><xdr:from><xdr:col>0</xdr:col><xdr:colOff>%d</xdr:colOff><xdr:row>0</xdr:row><xdr:rowOff>%[1]d</xdr:rowOff></xdr:from>`+
			`<xdr:ext cx="%d" cy="%d"/>%s<xdr:clientData/></xdr:oneCellAnchor>`, at, w, h, inner)
	}
	frameAt, chartAt := markRoom+markWidth/2, markRoom+markWidth // a line is drawn half to each side of its shape's edge
	frame := fmt.Sprintf(`<xdr:sp macro="" textlink=""><xdr:nvSpPr><xdr:cNvPr id="2" name="mark"/><xdr:cNvSpPr/></xdr:nvSpPr><xdr:spPr>`+
		`<a:xfrm><a:off x="%d" y="%[1]d"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom><a:noFill/>`+
		`<a:ln w="%d"><a:solidFill><a:srgbClr val="%s"/></a:solidFill><a:miter lim="800000"/></a:ln></xdr:spPr></xdr:sp>`,
		frameAt, cx+markWidth, cy+markWidth, markWidth, markRGB)
	chart := fmt.Sprintf(`<xdr:graphicFrame macro=""><xdr:nvGraphicFramePr><xdr:cNvPr id="3" name="chart"/><xdr:cNvGraphicFramePr/></xdr:nvGraphicFramePr>`+
		`<xdr:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/></xdr:xfrm><a:graphic><a:graphicData uri="%s"><c:chart xmlns:c="%[1]s" xmlns:r="%s" r:id="rId1"/></a:graphicData></a:graphic></xdr:graphicFrame>`,
		ooxml.C, ooxml.R)
	return `<xdr:wsDr xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing" xmlns:a="` + ooxml.A + `">` +
		anchor(frameAt, cx+markWidth, cy+markWidth, frame) + anchor(chartAt, cx, cy, chart) + `</xdr:wsDr>`
}

// framedSizes returns the sizes of the charts in a copy made to print, in the order of their sheets.
func framedSizes(book string) (sizes [][2]int, err error) {
	defer ooxml.Caught(&err)
	z, err := ooxml.Open(book)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	for n := 1; ; n++ {
		sheet, drawing := aloneParts(n)
		if !z.Has(sheet) || !z.Has(drawing) {
			return sizes, nil
		}
		var size *ooxml.Node
		for _, anchor := range z.Tree(drawing).Kids() {
			if anchor.Child("graphicFrame") != nil {
				size = anchor.Child("ext")
			}
		}
		if size == nil {
			ooxml.Fail("%s frames no chart", drawing)
		}
		sizes = append(sizes, [2]int{ooxml.Int(size.Must("cx")), ooxml.Int(size.Must("cy"))})
	}
}

// chartsOfPages cuts the charts of the sizes from the PDF of a copy made to print, and returns the files of their
// pictures, written into the folder, in the charts' order. The charts' sheets are the last pages, one each. None when
// the PDF has fewer pages than charts, or a page does not frame a chart of its size whole: whose picture a page holds
// is then not known.
func chartsOfPages(pdf string, sizes [][2]int, folder string) ([]string, error) {
	pages, err := pdfPages(pdf)
	if err != nil {
		return nil, err
	}
	files := []string{}
	none := func() ([]string, error) {
		for _, file := range files {
			os.Remove(file)
		}
		return []string{}, nil
	}
	if pages < len(sizes) {
		return none()
	}
	for i, size := range sizes {
		picture, err := chartOfPage(pdf, pages-len(sizes)+i+1, size[0], size[1])
		if err != nil {
			return nil, err
		}
		if picture == nil {
			return none()
		}
		file := filepath.Join(folder, "chart"+strconv.Itoa(i+1)+".png")
		if err := picture.Save(file); err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	return files, nil
}

// chartOfPage cuts the chart, cx by cy, from a page of the PDF: what the mark frames. The page is drawn once to find
// the frame, and again as finely as gives the chart the pixels it has on its own sheet. nil when the page frames no
// chart of that size.
func chartOfPage(pdf string, number, cx, cy int) (*canvas.Canvas, error) {
	page, err := pdfPicture(pdf, number, pageDPI)
	if err != nil {
		return nil, err
	}
	found, ok := framed(page)
	if !ok || !found.fits(cx, cy) {
		return nil, nil
	}
	w, h := float64(cx)/ooxml.EMU*pageDPI/96, float64(cy)/ooxml.EMU*pageDPI/96
	if most := max(w, h); most > mostChartSide {
		w, h = w*mostChartSide/most, h*mostChartSide/most
	}
	finer := min(max(w/float64(found.w), h/float64(found.h)), mostChartDPI/pageDPI)
	around := float64(found.line + 2)
	x0, y0 := int(max(0, (float64(found.x)-around)*finer)), int(max(0, (float64(found.y)-around)*finer))
	x1 := int(math.Ceil(min(float64(page.W), float64(found.x+found.w)+around) * finer))
	y1 := int(math.Ceil(min(float64(page.H), float64(found.y+found.h)+around) * finer))
	n := strconv.Itoa(number)
	ppm, err := run("pdftoppm", "-f", n, "-l", n, "-r", strconv.FormatFloat(pageDPI*finer, 'f', 4, 64),
		"-x", strconv.Itoa(x0), "-y", strconv.Itoa(y0), "-W", strconv.Itoa(x1-x0), "-H", strconv.Itoa(y1-y0), pdf)
	if err != nil {
		return nil, err
	}
	near, err := canvas.FromPPM(ppm, 1)
	if err != nil {
		return nil, err
	}
	if found, ok = framed(near); !ok || !found.fits(cx, cy) {
		return nil, nil
	}
	return near.Crop(model.Box{X: float64(found.x), Y: float64(found.y), W: float64(found.w), H: float64(found.h)}), nil
}

// frame is what the mark frames on a picture, in the picture's pixels, and how wide the frame's line is.
type frame struct{ x, y, w, h, line int }

// fits reports whether what is framed has the proportions of a chart cx by cy.
func (f frame) fits(cx, cy int) bool {
	h := float64(f.w) * float64(cy) / float64(cx)
	return math.Abs(float64(f.h)-h) <= max(2, h/100)
}

// isMark reports whether a pixel is of the mark's color, or mostly so, as at the frame's edge.
func isMark(c *canvas.Canvas, x, y int) bool {
	i := (y*c.W + x) * 3
	return c.Px[i] >= 160 && c.Px[i+1] <= 96 && c.Px[i+2] >= 160
}

// framed finds the mark's frame on a picture and returns what it frames. The frame is looked for from outside in, so
// what the chart holds in the mark's color is not taken for it; false when no frame is whole on the picture.
func framed(c *canvas.Canvas) (frame, bool) {
	x0, y0, x1, y1 := c.W, c.H, -1, -1 // the frame's outer edge
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			if isMark(c, x, y) {
				x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
			}
		}
	}
	if x1 < 0 {
		return frame{}, false
	}
	// line returns how many pixels of the frame lie from its outer edge inward along a row or a column: the fewest of
	// those met at five places along the side. 0 when the side is not there at one of them.
	line := func(mark func(along, in int) bool, length, depth int) int {
		least := depth
		for k := 1; k <= 5; k++ {
			in := 0
			for in < depth && mark(k*length/6, in) {
				in++
			}
			least = min(least, in)
		}
		return least
	}
	w, h := x1-x0+1, y1-y0+1
	left := line(func(along, in int) bool { return isMark(c, x0+in, y0+along) }, h, w)
	right := line(func(along, in int) bool { return isMark(c, x1-in, y0+along) }, h, w)
	top := line(func(along, in int) bool { return isMark(c, x0+along, y0+in) }, w, h)
	bottom := line(func(along, in int) bool { return isMark(c, x0+along, y1-in) }, w, h)
	if min(left, right, top, bottom) == 0 || left+right >= w || top+bottom >= h {
		return frame{}, false
	}
	return frame{x0 + left, y0 + top, w - left - right, h - top - bottom, max(left, right, top, bottom)}, true
}
