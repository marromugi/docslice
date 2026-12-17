package sheetsvg

import (
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/numfmt"
	"github.com/marromugi/docslice/internal/ooxml"
	"github.com/marromugi/docslice/internal/pynum"
)

// borderWidths are the stroke widths of the border styles, as they are written; any other style is "1".
var borderWidths = map[string]string{"thin": "1", "hair": "0.5", "dotted": "1", "dashed": "1", "dashDot": "1", "medium": "2", "mediumDashed": "2",
	"thick": "3", "double": "3"}

// cell is a cell of the sheet as it is drawn.
type cell struct {
	row, col, style int
	value           string
	number          bool
	holds           bool   // a value or a formula, whether or not it shows anything
	image           string // the part of the image placed in it, or ""
	runs            []run  // of the value, when they differ in font; else nil
}

// run is a piece of a cell's text, with the font it has of its own.
type run struct {
	text string
	font *ooxml.Node
}

// runsOf returns the pieces of a string item.
func runsOf(si *ooxml.Node) []run {
	var out []run
	for _, r := range si.Kids() {
		switch r.Local {
		case "t":
			out = append(out, run{text: r.Text})
		case "r":
			text := ""
			for _, t := range r.FindAll(ooxml.X, "t") {
				text += t.Text
			}
			out = append(out, run{text, r.Child("rPr")})
		}
	}
	return out
}

// at returns item i of a list the styles hold, or fails saying what is missing.
func at(list []*ooxml.Node, i int, what string) *ooxml.Node {
	if i < 0 || i >= len(list) {
		ooxml.Fail("the workbook's styles have no %s %d", what, i)
	}
	return list[i]
}

// shownNumber writes a number of the file with at most ten digits, as C's %.10g does; what is not a number stays as it is.
func shownNumber(s string) string {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	switch {
	case err != nil:
		return s
	case math.IsNaN(f):
		return "nan"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	}
	return strconv.FormatFloat(f, 'g', 10, 64)
}

// sheet is what a worksheet's XML gives for its drawing.
type sheet struct {
	cells        []cell
	colWidth     map[int]float64
	rowHeight    map[int]float64
	defaultW     float64
	defaultH     float64
	lastRow      int
	lastCol      int
	xs, ys       []float64
	end          float64 // the right edge of the sheet's last column
	digit        float64 // the width of a digit of the workbook's first font, in px
	digitSize    float64 // the size of that font, in px
	plain        bool    // the sheet shows no gridlines
	merged       map[model.Cell]model.Cell
	covered      map[model.Cell]model.Cell // the merged cell each lies under
	anchors      []*ooxml.Node
	drawingPart  string
	fonts, fills []*ooxml.Node
	borders, xfs []*ooxml.Node
}

// Render draws sheet number index of a workbook, showing width by height px from its corner. Rows from maxRows and
// columns from maxCols are not drawn. metafile gives the PNG of an EMF image by its part, or nil; it may be nil.
func Render(z *ooxml.Zip, index int, width, height float64, maxRows, maxCols int, metafile func(part string) []byte) (string, error) {
	return render(z, index, "0", "0", width, height, maxRows, maxCols, metafile)
}

// RenderArea draws sheet number index of a workbook as Render does, showing only the area.
func RenderArea(z *ooxml.Zip, index int, area model.Box, maxRows, maxCols int, metafile func(part string) []byte) (string, error) {
	return render(z, index, pynum.Repr(area.X), pynum.Repr(area.Y), area.W, area.H, maxRows, maxCols, metafile)
}

// render draws the sheet showing width by height px from the point x, y, written as the viewBox has them.
func render(z *ooxml.Zip, index int, x, y string, width, height float64, maxRows, maxCols int, metafile func(part string) []byte) (svg string, err error) {
	defer ooxml.Caught(&err)
	wrels := z.RelsOf("xl/workbook.xml")
	sheets := z.Tree("xl/workbook.xml").Find(ooxml.X, "sheets").Kids()
	if index < 1 || index > len(sheets) {
		ooxml.Fail("no sheet %d: the file has %d", index, len(sheets))
	}
	rid, _ := sheets[index-1].AttrNS(ooxml.R, "id")
	rel, ok := wrels.ByID(rid)
	if !ok {
		ooxml.Fail("sheet %d is not among the workbook's parts", index)
	}
	th := theme{}
	if part := wrels.First("theme"); part != "" {
		th = themeColors(z, part)
	}
	out := []string{}
	c := &context{z: z, rels: z.RelsOf(rel.Target), th: th, defaultSize: 11, out: &out, metafile: metafile}
	s := readSheet(z, rel.Target, c.rels.First("drawing"), maxRows, maxCols)
	s.drawCells(c)
	s.drawInCells(c)
	if s.drawingPart != "" {
		dc := c.at(s.drawingPart)
		for _, an := range s.anchors {
			box := s.anchored(an)
			for _, el := range ooxml.Chosen(an) {
				dc.drawNode(el, ooxml.Page(), box)
			}
		}
	}
	return document(out, x, y, width, height), nil
}

func readSheet(z *ooxml.Zip, part, drawingPart string, maxRows, maxCols int) *sheet {
	st := z.Tree("xl/styles.xml")
	s := &sheet{colWidth: map[int]float64{}, rowHeight: map[int]float64{}, merged: map[model.Cell]model.Cell{}, covered: map[model.Cell]model.Cell{},
		drawingPart: drawingPart, fonts: st.Find(ooxml.X, "fonts").Kids(), fills: st.Find(ooxml.X, "fills").Kids(),
		borders: st.Find(ooxml.X, "borders").Kids(), xfs: st.Find(ooxml.X, "cellXfs").Kids()}
	digit := 8.0
	first := at(s.fonts, 0, "font")
	switch strings.ToLower(first.Child("name").AttrOr("val", "")) {
	case "calibri", "arial", "aptos narrow":
		digit = 7
	}
	s.digit, s.digitSize = digit, sizeOf(first)
	formats := numfmt.Codes(st)
	from1904, _ := z.Tree("xl/workbook.xml").Find(ooxml.X, "workbookPr").Attr("date1904")
	epoch := numfmt.Epoch(from1904 == "1")
	images := z.CellImages()
	var shared [][]run
	if z.Has("xl/sharedStrings.xml") {
		for _, si := range z.Tree("xl/sharedStrings.xml").Children {
			shared = append(shared, runsOf(si))
		}
	}
	ws := z.Tree(part)
	s.defaultH, s.defaultW = 18, 8*digit+8
	if fp := ws.Find(ooxml.X, "sheetFormatPr"); fp != nil {
		s.defaultH = ooxml.Float(fp.AttrOr("defaultRowHeight", "13.5")) * pt
		if has(fp, "defaultColWidth") {
			s.defaultW = math.RoundToEven(ooxml.Float(fp.Must("defaultColWidth")) * digit)
		}
	}
	for _, col := range ws.Find(ooxml.X, "cols").Kids() {
		w := 0.0
		if hidden, _ := col.Attr("hidden"); hidden != "1" {
			w = math.RoundToEven(ooxml.Float(col.AttrOr("width", "8.38")) * digit)
		}
		for i := ooxml.Int(col.Must("min")) - 1; i < min(ooxml.Int(col.Must("max")), model.SheetColumns); i++ {
			s.colWidth[i] = w
		}
	}
	for _, v := range ws.Find(ooxml.X, "sheetViews").Kids() {
		on := v.AttrOr("showGridLines", "1")
		s.plain = on == "0" || on == "false"
	}
	data := ws.Find(ooxml.X, "sheetData")
	if data == nil {
		ooxml.Fail("%s has no sheetData", part)
	}
	for _, row := range data.Children {
		r := ooxml.Int(row.Must("r")) - 1
		if hidden, _ := row.Attr("hidden"); hidden == "1" {
			s.rowHeight[r] = 0
		} else if has(row, "ht") {
			s.rowHeight[r] = ooxml.Float(row.Must("ht")) * pt
		}
		if r >= maxRows {
			continue
		}
		for _, k := range row.Children {
			ci := model.ColIndex(k.Must("r"))
			if ci >= maxCols {
				continue
			}
			v := k.Find(ooxml.X, "v")
			t, typed := k.Attr("t")
			number := !typed || t == "n"
			style := ooxml.Int(k.AttrOr("s", "0"))
			val, parts := "", []run(nil)
			switch {
			case t == "s" && v != nil:
				i := ooxml.Int(v.Text)
				if i < 0 || i >= len(shared) {
					ooxml.Fail("the workbook has no shared string %d", i)
				}
				parts = shared[i]
			case t == "inlineStr":
				parts = runsOf(k.Find(ooxml.X, "is"))
			case v != nil && v.Text != "":
				val = v.Text
				if number {
					format := ooxml.Int(s.format(style).AttrOr("numFmtId", "0"))
					code, coded := formats[format]
					if shown, ok := numfmt.Shown(val, format, formats); ok {
						val = shown
					} else if shown, ok := numfmt.Date(val, format, code, coded, epoch); ok {
						val = shown
					} else {
						val = shownNumber(val)
					}
				}
			}
			for _, r := range parts {
				val += r.text
			}
			if !slices.ContainsFunc(parts, func(r run) bool { return r.font != nil }) {
				parts = nil
			}
			holds := val != "" || number && v != nil && v.Text != "" || k.Find(ooxml.X, "f") != nil
			if numfmt.Hides(ooxml.Int(s.format(style).AttrOr("numFmtId", "0")), formats, !number) {
				val, parts = "", nil
			}
			image := images[k.AttrOr("vm", "")]
			if image != "" {
				val = ""
			}
			s.cells = append(s.cells, cell{r, ci, style, val, number, holds, image, parts})
			if val != "" || image != "" || has(k, "s") {
				s.lastRow, s.lastCol = max(s.lastRow, r), max(s.lastCol, ci)
			}
		}
	}
	if drawingPart != "" {
		for _, an := range ooxml.Chosen(z.Tree(drawingPart)) {
			s.anchors = append(s.anchors, an)
			for _, tag := range []string{"from", "to"} {
				if e := an.Child(tag); e != nil {
					s.lastCol = max(s.lastCol, min(ooxml.Int(e.MustChild("col").Text), maxCols-1))
					s.lastRow = max(s.lastRow, min(ooxml.Int(e.MustChild("row").Text), maxRows-1))
				}
			}
		}
	}
	s.xs, s.ys = []float64{0}, []float64{0}
	for i := 0; i < s.lastCol+2; i++ {
		s.xs = append(s.xs, s.xs[len(s.xs)-1]+s.width(i))
	}
	for i := 0; i < s.lastRow+2; i++ {
		s.ys = append(s.ys, s.ys[len(s.ys)-1]+s.height(i))
	}
	s.end = beyond(s.xs, model.SheetColumns, s.width)
	for _, m := range ws.Find(ooxml.X, "mergeCells").Kids() {
		a, b, _ := strings.Cut(m.Must("ref"), ":")
		if b == "" {
			b = a
		}
		first, last := corner(a), corner(b)
		s.merged[first] = last
		for r := first.Row; r <= last.Row; r++ {
			for col := first.Col; col <= last.Col; col++ {
				if k := (model.Cell{Row: r, Col: col}); k != first {
					s.covered[k] = first
				}
			}
		}
	}
	return s
}

// format returns cell format i, the first for a number past the last.
func (s *sheet) format(i int) *ooxml.Node {
	if i >= len(s.xfs) {
		i = 0
	}
	return at(s.xfs, i, "cell format")
}

// drawCells draws the fills, the grid, the borders and the text, in that order.
func (s *sheet) drawCells(c *context) {
	W, H := s.xs[s.lastCol+1], s.ys[s.lastRow+1]
	var lines strings.Builder
	lines.WriteString(`<path d="`)
	for _, x := range s.xs[:s.lastCol+2] {
		lines.WriteString("M" + f1(x) + ",0V" + f1(H))
	}
	for _, y := range s.ys[:s.lastRow+2] {
		lines.WriteString("M0," + f1(y) + "H" + f1(W))
	}
	lines.WriteString(`" stroke="#E2E2E2" stroke-width="0.5" fill="none"/>`)
	grid := lines.String()
	filled := map[model.Cell]bool{}
	for _, k := range s.cells {
		if k.holds {
			filled[model.Cell{Row: k.row, Col: k.col}] = true
		}
	}
	for first := range s.merged {
		filled[first] = true
	}
	for k := range s.covered {
		filled[k] = true
	}
	var fills, borders, texts []string
	for _, k := range s.cells {
		if k.row > s.lastRow || k.col > s.lastCol {
			continue
		}
		xf := s.format(k.style)
		x0, y0, x1, y1 := s.xs[k.col], s.ys[k.row], s.xs[k.col+1], s.ys[k.row+1]
		if fill := at(s.fills, ooxml.Int(xf.AttrOr("fillId", "0")), "fill").Find(ooxml.X, "patternFill"); fill != nil {
			if pattern, _ := fill.Attr("patternType"); pattern != "" && pattern != "none" {
				color, ok := "#D9D9D9", true
				if pattern == "solid" {
					color, ok = sheetColor(fill.Find(ooxml.X, "fgColor"), c.th)
				}
				if ok && color != "" {
					fills = append(fills, `<rect x="`+f1(x0)+`" y="`+f1(y0)+`" width="`+f1(x1-x0)+`" height="`+f1(y1-y0)+`" fill="`+color+`"/>`)
				}
			}
		}
		place := model.Cell{Row: k.row, Col: k.col}
		first, covered := s.covered[place]
		if !covered {
			first = place
		}
		last, merged := s.merged[first]
		if !merged {
			last = first
		}
		b := at(s.borders, ooxml.Int(xf.AttrOr("borderId", "0")), "border")
		for _, side := range []struct {
			name           string
			ax, ay, bx, by float64
			inside         bool // a merged cell shows only the borders at its own edges
		}{{"left", x0, y0, x0, y1, k.col > first.Col}, {"right", x1, y0, x1, y1, k.col < last.Col},
			{"top", x0, y0, x1, y0, k.row > first.Row}, {"bottom", x0, y1, x1, y1, k.row < last.Row}} {
			if side.inside {
				continue
			}
			e := b.Find(ooxml.X, side.name)
			style, _ := e.Attr("style")
			if style == "" {
				continue
			}
			dash := ""
			if style == "hair" || style == "dotted" {
				dash = ` stroke-dasharray="1.5 1.5"`
			} else if strings.Contains(style, "ash") {
				dash = ` stroke-dasharray="4 2"`
			}
			width, ok := borderWidths[style]
			if !ok {
				width = "1"
			}
			borders = append(borders, `<line x1="`+f1(side.ax)+`" y1="`+f1(side.ay)+`" x2="`+f1(side.bx)+`" y2="`+f1(side.by)+`" `+
				`stroke="`+sheetColorOr(e.Find(ooxml.X, "color"), c.th, "#000")+`" stroke-width="`+width+`"`+dash+`/>`)
		}
		if k.value == "" || covered {
			continue
		}
		if merged {
			x1, y1 = s.xs[min(last.Col, s.lastCol)+1], s.ys[min(last.Row, s.lastRow)+1]
		}
		if x1 <= x0 || y1 <= y0 { // a hidden column or row shows nothing of its cells
			continue
		}
		spill := func(align string) (left, right float64) {
			left, right = x0, x1
			if align != "r" {
				right = s.end
				for col := k.col + 1; col <= s.lastCol; col++ {
					if filled[model.Cell{Row: k.row, Col: col}] {
						right = s.xs[col]
						break
					}
				}
			}
			if align != "l" {
				left = 0
				for col := k.col - 1; col >= 0; col-- {
					if filled[model.Cell{Row: k.row, Col: col}] {
						left = s.xs[col+1]
						break
					}
				}
			}
			return left, right
		}
		if merged {
			spill = nil
		}
		texts = append(texts, s.cellText(c, k, xf, x0, y0, x1, y1, spill)...)
	}
	*c.out = append(*c.out, fills...)
	if !s.plain {
		*c.out = append(*c.out, grid)
	}
	*c.out = append(*c.out, borders...)
	*c.out = append(*c.out, texts...)
}

// drawInCells draws the images placed in cells, whole within their cell, and the corner that marks a cell people commented on.
func (s *sheet) drawInCells(c *context) {
	box := func(at model.Cell) (x0, y0, x1, y1 float64) {
		last, merged := s.merged[at]
		if !merged {
			last = at
		}
		return beyond(s.xs, at.Col, s.width), beyond(s.ys, at.Row, s.height), beyond(s.xs, last.Col+1, s.width), beyond(s.ys, last.Row+1, s.height)
	}
	for _, k := range s.cells {
		if k.image == "" {
			continue
		}
		x0, y0, x1, y1 := box(model.Cell{Row: k.row, Col: k.col})
		if uri := c.partURI(k.image); uri != "" {
			c.add(`<image x="` + f1(x0) + `" y="` + f1(y0) + `" width="` + f1(x1-x0) + `" height="` + f1(y1-y0) + `" href="` + uri + `"/>`)
		} else {
			c.hole(rect{x0, y0, x1 - x0, y1 - y0}, "[画像: "+path.Base(k.image)+"]")
		}
	}
	if part := c.rels.First("comments"); part != "" && c.z.Has(part) {
		for _, n := range c.z.Tree(part).Find(ooxml.X, "commentList").Kids() {
			_, y0, x1, _ := box(corner(n.Must("ref")))
			c.add(`<path d="M` + f1(x1-7) + "," + f1(y0) + "H" + f1(x1) + "V" + f1(y0+7) + `Z" fill="#FF0000"/>`)
		}
	}
}

// corner is the cell a reference names.
func corner(ref string) model.Cell {
	digits := strings.Map(func(ch rune) rune {
		if unicode.IsDigit(ch) {
			return ch
		}
		return -1
	}, ref)
	return model.Cell{Row: ooxml.Int(digits) - 1, Col: model.ColIndex(ref)}
}

// sizeOf returns the size of a font of the styles, in px.
func sizeOf(font *ooxml.Node) float64 {
	if fs := font.Child("sz"); fs != nil {
		return ooxml.Float(fs.Must("val")) * pt
	}
	return 11 * pt
}

// digitsWide returns how wide a number is written, in digits: a comma, a point, a space and a parenthesis
// take about half of one.
func digitsWide(number string) float64 {
	wide := 0.0
	for _, ch := range number {
		if strings.ContainsRune(",. ()", ch) {
			wide += 0.5
		} else {
			wide += advance(ch) / advance('0')
		}
	}
	return wide
}

// cellText draws a cell's value into the place from (x0, y0) to (x1, y1), cut at its edges as Excel cuts it. Text
// that may run on past the place sideways is cut where spill says, given the alignment; spill is nil when it may not.
func (s *sheet) cellText(c *context, k cell, xf *ooxml.Node, x0, y0, x1, y1 float64, spill func(align string) (left, right float64)) []string {
	font := at(s.fonts, ooxml.Int(xf.AttrOr("fontId", "0")), "font")
	size := sizeOf(font)
	al := xf.Find(ooxml.X, "alignment")
	ha, _ := al.Attr("horizontal")
	va, rot := al.AttrOr("vertical", "bottom"), al.AttrOr("textRotation", "")
	align := "l"
	if k.number {
		align = "r"
	}
	switch ha {
	case "center", "centerContinuous", "distributed":
		align = "ctr"
	case "right":
		align = "r"
	case "left":
		align = "l"
	}
	vertical := rot == "255"
	turned := rot != "" && rot != "0" && !vertical
	wrap, _ := al.Attr("wrapText")
	value := k.value
	fitted := 0.0
	if k.number && !turned && !vertical {
		// A column holds as many digits as fit in its width less 5 px of padding (ECMA-376 18.3.1.13); a number wider
		// than that is shrunk where the cell says so, and else shown as #s filling the cell.
		shrink, _ := al.Attr("shrinkToFit")
		if wide := digitsWide(value) * s.digit * size / s.digitSize; wide > x1-x0-5 && (shrink == "1" || shrink == "true") && wrap != "1" && x1-x0 > 6 {
			size *= (x1 - x0 - 5) / wide
			fitted = x1 - x0 - 6
		} else if wide > x1-x0-5 {
			value = strings.Repeat("#", max(0, int((x1-x0-6)/(advance('#')*size))))
		}
	}
	color := sheetColorOr(font.Child("color"), c.th, "#000000")
	if color == "" {
		color = "#000000"
	}
	marks := func(font *ooxml.Node, color string) textRun {
		return textRun{color: color, bold: font.Child("b") != nil, struck: font.Child("strike") != nil && font.Child("strike").AttrOr("val", "1") != "0",
			underlined: font.Child("u") != nil && font.Child("u").AttrOr("val", "single") != "none"}
	}
	var each []textRun // the look of each character of the value
	for _, r := range k.runs {
		look := marks(font, color)
		if r.font != nil {
			own := sheetColorOr(r.font.Child("color"), c.th, "#000000")
			if own == "" {
				own = "#000000"
			}
			look = marks(r.font, own)
		}
		for range []rune(r.text) {
			each = append(each, look)
		}
	}
	own := marks(font, color)
	drawn := 0 // how many characters of the value are in the lines so far
	var lines []textLine
	for _, seg := range strings.Split(value, "\n") {
		pieces := []string{seg}
		if vertical {
			pieces = wrapped(seg, size, y1-y0-4)
		} else if wrap == "1" && !k.number { // a number is never broken
			pieces = wrapped(seg, size, x1-x0-6)
		}
		for _, piece := range pieces {
			n := len([]rune(piece))
			l := textLine{text: piece, size: size, bold: own.bold, color: color, align: align, width: fitted, struck: own.struck, underlined: own.underlined}
			if each != nil {
				l.runs = runsAlike([]rune(piece), each[drawn:drawn+n])
			}
			drawn += n
			lines = append(lines, l)
		}
		drawn++ // the line break
	}
	valign, ok := map[string]string{"top": "t", "center": "ctr", "bottom": "b"}[va]
	if !ok {
		valign = "ctr"
	}
	var out []string
	emitLines(&out, lines, rect{x0 + 3, y0 + 1, x1 - x0 - 6, y1 - y0 - 2}, valign, vertical)
	if turned {
		deg := ooxml.Int(rot)
		if deg <= 90 {
			deg = -deg
		} else {
			deg -= 90
		}
		return append(append([]string{`<g transform="rotate(` + strconv.Itoa(deg) + " " + f1((x0+x1)/2) + " " + f1((y0+y1)/2) + `)">`}, out...), "</g>")
	}
	if len(out) == 0 {
		return nil
	}
	left, right := x0, x1
	switch {
	case k.number: // shown whole or as #s, never cut
		left, right = 0, s.end
	case spill != nil && !vertical && wrap != "1" && (ha == "" || ha == "general" || ha == "left" || ha == "right" ||
		ha == "center" || ha == "centerContinuous"):
		left, right = spill(align)
	}
	place := f1(left) + `" y="` + f1(y0) + `" width="` + f1(right-left) + `" height="` + f1(y1-y0)
	viewBox := f1(left) + " " + f1(y0) + " " + f1(right-left) + " " + f1(y1-y0)
	return append(append([]string{`<svg x="` + place + `" viewBox="` + viewBox + `" overflow="hidden">`}, out...), "</svg>")
}

// width returns the width of column i, hidden or past the columns drawn.
func (s *sheet) width(i int) float64 {
	if w, ok := s.colWidth[i]; ok {
		return w
	}
	return s.defaultW
}

// height returns the height of row i, hidden or past the rows drawn.
func (s *sheet) height(i int) float64 {
	if h, ok := s.rowHeight[i]; ok {
		return h
	}
	return s.defaultH
}

// beyond returns edge i of edges, adding the sizes of the rows or columns past the last.
func beyond(edges []float64, i int, size func(int) float64) float64 {
	if i < len(edges) {
		return edges[i]
	}
	var steps []float64
	for k := len(edges) - 1; k < i; k++ {
		steps = append(steps, size(k))
	}
	return edges[len(edges)-1] + pynum.Sum(steps)
}

// anchored returns where an anchor of the drawing puts what it holds; nil for an anchor that names no cell.
func (s *sheet) anchored(an *ooxml.Node) *rect {
	corner := func(e *ooxml.Node) (x, y float64) {
		n := func(name string) int { return ooxml.Int(e.MustChild(name).Text) }
		col, row := n("col"), n("row")
		if col < 0 || row < 0 {
			ooxml.Fail("an anchor names column %d, row %d", col, row)
		}
		x, y = beyond(s.xs, col, s.width), beyond(s.ys, row, s.height)
		return x + float64(n("colOff"))/ooxml.EMU, y + float64(n("rowOff"))/ooxml.EMU
	}
	switch an.Local {
	case "twoCellAnchor":
		ax, ay := corner(an.MustChild("from"))
		bx, by := corner(an.MustChild("to"))
		return &rect{ax, ay, bx - ax, by - ay}
	case "oneCellAnchor":
		ax, ay := corner(an.MustChild("from"))
		ext := an.MustChild("ext")
		return &rect{ax, ay, float64(ooxml.Int(ext.Must("cx"))) / ooxml.EMU, float64(ooxml.Int(ext.Must("cy"))) / ooxml.EMU}
	}
	return nil
}

// BorderWidth returns the stroke width a border style is drawn with.
func BorderWidth(style string) float64 {
	if w, ok := borderWidths[style]; ok {
		return ooxml.Float(w)
	}
	return 1
}
