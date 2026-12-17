package read

import (
	"math"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/numfmt"
	"github.com/marromugi/docslice/internal/ooxml"
	"github.com/marromugi/docslice/internal/pytext"
)

const pt = 96.0 / 72

var longFraction = regexp.MustCompile(`^-?\d+\.\d{12,}$`)

// book is what the cells of every sheet are read with.
type book struct {
	borders, xfs []*ooxml.Node
	fonts        []pytext.Marks // the marks each of the workbook's fonts sets
	formats      map[int]string // the number formats the workbook defines, by id
	digitWidth   float64
	epoch        time.Time
	shared       [][]run
	looks        *cellLooks
	sizes        []float64         // of each of the workbook's fonts, in px
	running      []running         // text that may run on past its cell
	images       map[string]string // the part of each image placed in a cell, by the cell's vm
	placed       []inCell
}

// inCell is an image placed in a cell.
type inCell struct {
	at    model.Cell
	image string
}

// running is a cell's text that is neither wrapped nor turned, and about how wide it is.
type running struct {
	at   model.Cell
	wide float64
}

func (x *xlsx) book() *book {
	st := x.z.Tree("xl/styles.xml")
	fonts := st.Find(ooxml.X, "fonts").Kids()
	b := &book{borders: st.Find(ooxml.X, "borders").Kids(), xfs: st.Find(ooxml.X, "cellXfs").Kids(), formats: numfmt.Codes(st), digitWidth: 8}
	if len(fonts) == 0 {
		ooxml.Fail("the workbook's styles list no font")
	}
	switch strings.ToLower(fonts[0].Child("name").AttrOr("val", "")) {
	case "calibri", "arial", "aptos narrow":
		b.digitWidth = 7
	}
	from1904, _ := x.z.Tree("xl/workbook.xml").Find(ooxml.X, "workbookPr").Attr("date1904")
	b.epoch = numfmt.Epoch(from1904 == "1")
	for _, f := range fonts {
		b.fonts = append(b.fonts, fontMarks(f))
		b.sizes = append(b.sizes, ooxml.Float(f.Child("sz").AttrOr("val", "11"))*pt)
	}
	b.shared = sharedStrings(x.z)
	b.images = x.z.CellImages()
	b.looks = x.cellLooks(st)
	return b
}

// run is a piece of a string item and its run properties, nil for none of its own.
type run struct {
	text string
	rPr  *ooxml.Node
}

func sharedStrings(z *ooxml.Zip) [][]run {
	if !z.Has("xl/sharedStrings.xml") {
		return nil
	}
	var out [][]run
	for _, si := range z.Tree("xl/sharedStrings.xml").Children {
		out = append(out, runs(si))
	}
	return out
}

// runs returns the pieces of a string item: its own text, or its runs.
func runs(si *ooxml.Node) []run {
	var out []run
	for _, r := range si.Kids() {
		switch r.Local {
		case "t":
			out = append(out, run{text: r.Text})
		case "r":
			var b strings.Builder
			for _, t := range r.FindAll(ooxml.X, "t") {
				b.WriteString(t.Text)
			}
			out = append(out, run{text: b.String(), rPr: r.Child("rPr")})
		}
	}
	return out
}

// fontMarks returns the marks a font sets: a run's rPr, or a font of styles.xml.
func fontMarks(font *ooxml.Node) pytext.Marks {
	var m pytext.Marks
	on := func(name string) bool {
		n := font.Child(name)
		return n != nil && n.AttrOr("val", "1") != "0" && n.AttrOr("val", "1") != "false"
	}
	m.Struck, m.Bold = on("strike"), on("b")
	m.Underlined = font.Child("u") != nil && font.Child("u").AttrOr("val", "single") != "none"
	switch font.Child("vertAlign").AttrOr("val", "") {
	case "superscript":
		m.Raised = true
	case "subscript":
		m.Lowered = true
	}
	return m
}

// written returns a cell's text with its marks: a run without properties of its own takes the cell's font.
func written(rs []run, font pytext.Marks) string {
	out := make([]pytext.Run, len(rs))
	for i, r := range rs {
		out[i] = pytext.Run{Text: r.text, Marks: font}
		if r.rPr != nil {
			out[i].Marks = fontMarks(r.rPr)
		}
	}
	pytext.Uneven([][]pytext.Run{out})
	return pytext.Marked(out)
}

func (x *xlsx) cells(s sheet) (*model.Cells, []inCell) {
	b := x.book()
	ws := x.z.Tree(s.part)
	c := &model.Cells{Name: s.name, Hidden: s.hidden, RowHeights: map[int]float64{}, RowHeight: 18, ColWidth: 8*b.digitWidth + 8}
	sizes(c, ws, b.digitWidth)
	data := ws.Find(ooxml.X, "sheetData")
	if data == nil {
		ooxml.Fail("%s has no sheetData", s.part)
	}
	lastR, lastC := 0, 0
	for _, row := range data.Children {
		r := ooxml.Int(row.Must("r")) - 1
		if v, _ := row.Attr("hidden"); v == "1" {
			c.RowHeights[r] = 0
		} else if ht := row.AttrOr("ht", ""); ht != "" {
			c.RowHeights[r] = ooxml.Float(ht) * pt
		}
		for _, el := range row.Children {
			if col, used := b.cell(c, el, r); used {
				lastR, lastC = max(lastR, r), max(lastC, col)
			}
		}
	}
	c.Used = model.Cell{Row: lastR + 1, Col: lastC + 1}
	c.Xs, c.Ys = runningEdges(c.WidthOf, lastC+2), runningEdges(c.HeightOf, lastR+2)
	for _, m := range ws.Find(ooxml.X, "mergeCells").Kids() {
		first, last, _ := strings.Cut(m.Must("ref"), ":")
		if last == "" {
			last = first
		}
		c.Merged.Set(cellAt(first), cellAt(last))
	}
	c.Reach = b.reach(c)
	c.Conditional = conditional(ws)
	b.looks.links(c, x.z, s.part, ws)
	return c, b.placed
}

// sizes sets the default row height and column width, and the widths of the columns, that the sheet gives.
func sizes(c *model.Cells, ws *ooxml.Node, digit float64) {
	if fp := ws.Find(ooxml.X, "sheetFormatPr"); fp != nil {
		c.RowHeight = ooxml.Float(fp.AttrOr("defaultRowHeight", "13.5")) * pt
		if w := fp.AttrOr("defaultColWidth", ""); w != "" {
			c.ColWidth = math.RoundToEven(ooxml.Float(w) * digit)
		}
	}
	for _, col := range ws.Find(ooxml.X, "cols").Kids() {
		w := 0.0
		if v, _ := col.Attr("hidden"); v != "1" {
			w = math.RoundToEven(ooxml.Float(col.AttrOr("width", "8.38")) * digit)
		}
		c.ColWidths = append(c.ColWidths, model.ColWidth{First: ooxml.Int(col.Must("min")) - 1, Last: ooxml.Int(col.Must("max")) - 1, Width: w})
	}
}

// style returns entry i of one of the workbook's lists of styles.
func style(list []*ooxml.Node, i int, what string) *ooxml.Node {
	if i < 0 || i >= len(list) {
		ooxml.Fail("the workbook's styles have no %s %d", what, i)
	}
	return list[i]
}

// cell reads a cell's text and borders into c, and returns its column and whether it has a value or a border.
func (b *book) cell(c *model.Cells, el *ooxml.Node, row int) (col int, used bool) {
	col = model.ColIndex(el.Must("r"))
	xf := style(b.xfs, ooxml.Int(el.AttrOr("s", "0")), "cell format")
	val := b.value(el, xf)
	sides := borderSides(style(b.borders, ooxml.Int(xf.AttrOr("borderId", "0")), "border"))
	key := model.Cell{Row: row, Col: col}
	if part := b.images[el.AttrOr("vm", "")]; part != "" {
		b.placed, val = append(b.placed, inCell{key, path.Base(part)}), ""
	}
	if sides != (model.Sides{}) {
		c.Border.Set(key, sides)
	}
	b.looks.read(c, key, el, xf, b)
	hidden := numfmt.Hides(ooxml.Int(xf.AttrOr("numFmtId", "0")), b.formats, !holdsNumber(el))
	if hidden && val == "" && holdsNumber(el) {
		val = short(el.Find(ooxml.X, "v").Text)
	}
	if text := pytext.Strip(val); text != "" && hidden {
		c.Unseen.Set(key, text)
	} else if text != "" {
		c.Text.Set(key, text)
		b.runs(key, text, el, xf)
	}
	return col, val != "" || el.AttrOr("vm", "") != "" || holdsNumber(el) || sides != (model.Sides{})
}

// runs notes a text that may run on to the right of its cell.
func (b *book) runs(at model.Cell, text string, el, xf *ooxml.Node) {
	al := xf.Find(ooxml.X, "alignment")
	if !pytext.Emphasis || holdsNumber(el) || al.AttrOr("wrapText", "0") == "1" || al.AttrOr("wrapText", "0") == "true" || al.AttrOr("textRotation", "0") != "0" {
		return
	}
	switch al.AttrOr("horizontal", "general") {
	case "general", "left":
	default:
		return
	}
	wide := 0.0
	for _, line := range strings.Split(pytext.Unmarked(text), "\n") {
		w := 0.0
		for _, ch := range line {
			if ch < 0x2000 {
				w += 0.55
			} else {
				w++
			}
		}
		wide = max(wide, w)
	}
	b.running = append(b.running, running{at, wide*b.sizes[ooxml.Int(xf.AttrOr("fontId", "0"))] + 6})
}

// reach is how far right the texts run that nothing stops: a cell with text to the right cuts one, and a merged cell its own.
func (b *book) reach(c *model.Cells) float64 {
	far := 0.0
	end := len(c.Xs) - 1
texts:
	for _, t := range b.running {
		to := c.Xs[min(t.at.Col, end)] + t.wide
		if to <= max(far, c.Xs[end]) {
			continue
		}
		if _, merged := c.Anchor(t.at); merged {
			continue
		}
		for col := t.at.Col + 1; col < end; col++ {
			next := model.Cell{Row: t.at.Row, Col: col}
			if _, merged := c.Anchor(next); merged {
				continue texts
			}
			if _, has := c.Text.Get(next); has {
				continue texts
			}
		}
		far = to
	}
	return far
}

// holdsNumber reports whether a cell holds a number, which its format may show nothing of.
func holdsNumber(el *ooxml.Node) bool {
	t := el.AttrOr("t", "n")
	v := el.Find(ooxml.X, "v")
	return t == "n" && v != nil && v.Text != ""
}

// value returns a cell's value as the sheet shows it, with the marks of its font and its runs.
func (b *book) value(el, xf *ooxml.Node) string {
	v := el.Find(ooxml.X, "v")
	t, typed := el.Attr("t")
	f := ooxml.Int(xf.AttrOr("fontId", "0"))
	if f < 0 || f >= len(b.fonts) {
		ooxml.Fail("the workbook's styles have no font %d", f)
	}
	font := b.fonts[f]
	switch {
	case t == "s":
		if v == nil {
			return ""
		}
		i := ooxml.Int(v.Text)
		if i < 0 || i >= len(b.shared) {
			ooxml.Fail("the workbook has no shared string %d", i)
		}
		return written(b.shared[i], font)
	case t == "inlineStr":
		return written(runs(el.Find(ooxml.X, "is")), font)
	case v != nil && v.Text != "":
		if typed && t != "n" {
			return written([]run{{text: v.Text}}, font)
		}
		return written([]run{{text: b.number(v.Text, xf)}}, font)
	}
	return ""
}

// number returns a number as the sheet shows it: under its format, a date as a date, a long fraction to 15 digits.
func (b *book) number(val string, xf *ooxml.Node) string {
	format := ooxml.Int(xf.AttrOr("numFmtId", "0"))
	if shown, ok := numfmt.Shown(val, format, b.formats); ok {
		return shown
	}
	code, coded := b.formats[format]
	if shown, ok := numfmt.Date(val, format, code, coded, b.epoch); ok && shown != "" {
		return shown
	}
	if longFraction.MatchString(val) { // 2.2799999999999998 in the file is 2.28 in the sheet
		return short(val)
	}
	return val
}

func short(val string) string { return strconv.FormatFloat(ooxml.Float(val), 'g', 15, 64) }

// borderSides returns the style of each side a border rules.
func borderSides(border *ooxml.Node) model.Sides {
	side := func(name string) string { v, _ := border.Find(ooxml.X, name).Attr("style"); return v }
	return model.Sides{Left: side("left"), Right: side("right"), Top: side("top"), Bottom: side("bottom")}
}

// runningEdges returns n+1 edges from 0, each the one before plus the size of the column or row between them.
func runningEdges(size func(int) float64, n int) []float64 {
	out := []float64{0}
	for i := 0; i < n; i++ {
		out = append(out, out[i]+size(i))
	}
	return out
}

// cellAt returns the cell a reference such as "AB12" names.
func cellAt(ref string) model.Cell {
	digits := strings.Map(func(ch rune) rune {
		if unicode.IsDigit(ch) {
			return ch
		}
		return -1
	}, ref)
	return model.Cell{Row: ooxml.Int(digits) - 1, Col: model.ColIndex(ref)}
}
