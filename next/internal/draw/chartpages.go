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
// types, and the workbook is one without macros, which leads to none: the part that holds them stays, led to by
// nothing.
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
		anchor(chartAt, cx, cy, chart) + anchor(frameAt, cx+markWidth, cy+markWidth, frame) + `</xdr:wsDr>` // the mark above the chart: nothing the chart draws covers it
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
// is then not known, and why says which it was.
func chartsOfPages(pdf string, sizes [][2]int, folder string) (files []string, why string, err error) {
	pages, err := pdfPages(pdf)
	if err != nil {
		return nil, "", err
	}
	files = []string{}
	none := func(why string) ([]string, string, error) {
		for _, file := range files {
			os.Remove(file)
		}
		return []string{}, why, nil
	}
	if pages < len(sizes) {
		return none(fmt.Sprintf("the PDF has fewer pages (%d) than the workbook has charts (%d)", pages, len(sizes)))
	}
	for i, size := range sizes {
		number := pages - len(sizes) + i + 1
		picture, err := chartOfPage(pdf, number, size[0], size[1])
		if err != nil {
			return nil, "", err
		}
		if picture == nil {
			return none(fmt.Sprintf("page %d of %d does not frame chart %d of %d whole, %d by %d EMU", number, pages, i+1, len(sizes), size[0], size[1]))
		}
		file := filepath.Join(folder, "chart"+strconv.Itoa(i+1)+".png")
		if err := picture.Save(file); err != nil {
			return nil, "", err
		}
		files = append(files, file)
	}
	return files, "", nil
}

// chartOfPage cuts the chart, cx by cy, from a page of the PDF: what the mark frames. The page is drawn once to find
// the frame, and again as finely as gives the chart the pixels it has on its own sheet. nil when the page frames no
// chart of that size.
func chartOfPage(pdf string, number, cx, cy int) (*canvas.Canvas, error) {
	page, err := pdfPicture(pdf, number, pageDPI)
	if err != nil {
		return nil, err
	}
	outer, ok := framed(page)
	if !ok {
		return nil, nil
	}
	found, ok := outer.chart(page, cx, cy)
	if !ok {
		return nil, nil
	}
	w, h := float64(cx)/ooxml.EMU*pageDPI/96, float64(cy)/ooxml.EMU*pageDPI/96
	if most := max(w, h); most > mostChartSide {
		w, h = w*mostChartSide/most, h*mostChartSide/most
	}
	finer := min(w/found.W, h/found.H, mostChartDPI/pageDPI)
	x0, y0 := int(max(0, float64(outer.x-2)*finer)), int(max(0, float64(outer.y-2)*finer))
	x1 := int(math.Ceil(float64(min(page.W, outer.x+outer.w+2)) * finer))
	y1 := int(math.Ceil(float64(min(page.H, outer.y+outer.h+2)) * finer))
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
	if outer, ok = framed(near); !ok {
		return nil, nil
	}
	if found, ok = outer.chart(near, cx, cy); !ok {
		return nil, nil
	}
	// Only pixels that lie wholly inside the frame: one the frame's edge runs through is of the mark's color in part.
	x, y := math.Ceil(found.X), math.Ceil(found.Y)
	return near.Crop(model.Box{X: x, Y: y, W: math.Floor(found.X+found.W) - x, H: math.Floor(found.Y+found.H) - y}), nil
}

// frame is the mark's frame on a picture by its outer edge, in the picture's pixels.
type frame struct{ x, y, w, h int }

// isMark reports whether a pixel is of the mark's color, or mostly so, as at the frame's edge.
func isMark(c *canvas.Canvas, x, y int) bool {
	i := (y*c.W + x) * 3
	return c.Px[i] >= 160 && c.Px[i+1] <= 96 && c.Px[i+2] >= 160
}

// framed finds the outer edge of what a picture holds in the mark's color; false when it holds nothing in it. Outside
// the frame a chart's sheet is empty, so the edge is the frame's, whatever the chart holds.
func framed(c *canvas.Canvas) (frame, bool) {
	x0, y0, x1, y1 := c.W, c.H, -1, -1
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
	return frame{x0, y0, x1 - x0 + 1, y1 - y0 + 1}, true
}

// chart returns where on the picture the chart cx by cy lies inside the frame, in the picture's pixels: the frame
// drawn around a chart of that size is as much larger as its line is wide, so the chart's place follows from the
// frame's outer edge alone, and a chart that is of the mark's color at its own edge is not taken for the frame.
// False when the frame's shorter side is more than two and a half pixels from what its longer side gives a frame of
// that chart, or its line is not there at five places along each side: the frame is another chart's, or not whole on
// the picture.
func (f frame) chart(c *canvas.Canvas, cx, cy int) (model.Box, bool) {
	if cx <= 0 || cy <= 0 {
		return model.Box{}, false
	}
	w, h := float64(cx+2*markWidth), float64(cy+2*markWidth) // of the frame, in EMU
	long, short, wantLong, wantShort := float64(f.w), float64(f.h), w, h
	if h > w {
		long, short, wantLong, wantShort = short, long, h, w
	}
	if math.Abs(short-long*wantShort/wantLong) > 2.5 {
		return model.Box{}, false
	}
	lineX, lineY := float64(markWidth)*float64(f.w)/w, float64(markWidth)*float64(f.h)/h
	// held reports whether a side holds the frame's line at five places along it, from the outer edge inward for
	// at least half the line's width.
	held := func(mark func(along, in int) bool, length int, line float64) bool {
		for k := 1; k <= 5; k++ {
			for in := 0; in < max(1, int(line/2)); in++ {
				if !mark(k*length/6, in) {
					return false
				}
			}
		}
		return true
	}
	if !held(func(along, in int) bool { return isMark(c, f.x+in, f.y+along) }, f.h, lineX) ||
		!held(func(along, in int) bool { return isMark(c, f.x+f.w-1-in, f.y+along) }, f.h, lineX) ||
		!held(func(along, in int) bool { return isMark(c, f.x+along, f.y+in) }, f.w, lineY) ||
		!held(func(along, in int) bool { return isMark(c, f.x+along, f.y+f.h-1-in) }, f.w, lineY) {
		return model.Box{}, false
	}
	return model.Box{X: float64(f.x) + lineX, Y: float64(f.y) + lineY, W: float64(f.w) - 2*lineX, H: float64(f.h) - 2*lineY}, true
}
