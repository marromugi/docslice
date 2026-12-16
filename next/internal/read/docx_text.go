package read

import (
	"math"
	"strconv"
	"strings"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/ooxml"
	"github.com/marromugi/docslice/internal/paging"
	"github.com/marromugi/docslice/internal/pytext"
)

// twip is how many CSS pixels a twentieth of a point is.
const twip = 96.0 / 1440

// docxPara is a paragraph of a docx, in the order the file has them.
type docxPara struct {
	runs    []pytext.Run
	style   string
	level   int
	listed  bool   // the file asks for a number or a mark before it
	align   string // "center", "right" or another w:jc; "" when the file gives none
	float   bool   // drawn apart from the flow: in a textbox or a footnote
	cell    *docxCell
	row     *docxRow  // of its cell
	holder  *docxLeaf // the textbox that holds it
	anchors []*docxAnchor
	breaks  int  // page breaks the file asks for before its text
	after   int  // and before the end of its text
	begun   bool // some of its text was read
	onTop   bool // it asks to begin a page
	section *docxSection
	fields  []docxField
	found   paging.Found
	spot    docxSpot // where it was found to start, or is taken to be
}

// docxField is a field whose result is the bytes from start to end of its paragraph's text.
type docxField struct {
	code       string
	start, end int
	result     bool // its result has begun
}

// text is the paragraph's text without marks: what paging looks for, and what its parts' bytes count in.
func (p *docxPara) text() string {
	var b strings.Builder
	for _, r := range p.runs {
		b.WriteString(r.Text)
	}
	return b.String()
}

// marked is the text between two bytes of text, with the marks of its runs.
func (p *docxPara) marked(start, end int) string {
	var out []pytext.Run
	at := 0
	for _, r := range p.runs {
		from, to := max(start-at, 0), min(end-at, len(r.Text))
		if from < to {
			out = append(out, pytext.Run{Text: r.Text[from:to], Marks: r.Marks})
		}
		at += len(r.Text)
	}
	return pytext.Strip(pytext.Marked(out))
}

// all is the whole text with its marks.
func (p *docxPara) all() string { return p.marked(0, len(p.text())) }

// docxTable is a table. A table inside a cell is a table of its own.
type docxTable struct {
	id    string
	rows  []*docxRow
	cols  []float64         // left edge of each column from the table's left, then the right edge of the last
	again map[int]model.Box // page -> where its header rows are drawn again
	// The page of what was found before the table, and of what was found after it, -1 for nothing.
	before, after int
	begun         bool     // before is set
	spot          docxSpot // of a table no word of which was found: where it is taken to be
}

// maxLevel is the deepest level of a list, counted from 0.
const maxLevel = 8

// maxColumns is the most columns Word gives a table.
const maxColumns = 63

type docxRow struct {
	cells  []*docxCell
	header bool // drawn again on each page the table goes on to
	height float64
}

type docxCell struct {
	table  *docxTable
	row    *docxRow // of the outermost table it is in
	col    int      // the first column of the grid it covers
	span   int
	paras  []*docxPara
	goesOn bool // it is merged into the cell above it
}

// docxSection is the page the file asks for, in CSS pixels.
type docxSection struct{ top, right, bottom, left float64 }

// docxStyle is what a style sets itself; the rest comes from the one it is based on.
type docxStyle struct {
	name, base string
	ppr, rpr   *ooxml.Node
}

type docxStyles map[string]docxStyle

func readStyles(root *ooxml.Node) docxStyles {
	out := docxStyles{}
	for _, s := range root.FindAll(ooxml.W, "style") {
		id, _ := s.AttrNS(ooxml.W, "styleId")
		out[id] = docxStyle{name: wval(s.Child("name")), base: wval(s.Child("basedOn")), ppr: s.Child("pPr"), rpr: s.Child("rPr")}
	}
	return out
}

// wval returns the w:val of an element; "" for a nil one.
func wval(n *ooxml.Node) string {
	v, _ := n.AttrNS(ooxml.W, "val")
	return v
}

// chain returns the properties a style and those it is based on set, nearest first.
func (s docxStyles) chain(id string, of func(docxStyle) *ooxml.Node) []*ooxml.Node {
	var out []*ooxml.Node
	for seen := map[string]bool{}; id != "" && !seen[id]; id = s[id].base {
		seen[id] = true
		if n := of(s[id]); n != nil {
			out = append(out, n)
		}
	}
	return out
}

func paraProps(s docxStyle) *ooxml.Node { return s.ppr }
func runProps(s docxStyle) *ooxml.Node  { return s.rpr }

// firstOf returns the first element with the local name among properties, nearest first.
func firstOf(props []*ooxml.Node, local string) *ooxml.Node {
	for _, p := range props {
		if n := p.Child(local); n != nil {
			return n
		}
	}
	return nil
}

// on reports whether a property that is on or off is on.
func on(n *ooxml.Node) bool {
	if n == nil {
		return false
	}
	switch wval(n) {
	case "0", "false", "off":
		return false
	}
	return true
}

// docxBody gathers the paragraphs and tables of a docx's parts.
type docxBody struct {
	styles docxStyles
	paras  []*docxPara
	tables []*docxTable
	breaks int
	begun  int            // where the section being read begins among paras
	ids    map[string]int // how many times an id was given
	images map[string]string
	unid   unnamed
	charts func(el *ooxml.Node) (string, *model.Plot) // the part a frame's chart is in, and what it is drawn from; nil where none is read
}

// within is what holds the blocks being read.
type within struct {
	float  bool
	cell   *docxCell
	holder *docxLeaf
}

// blocks reads the paragraphs and tables of a body, a cell, a textbox or a footnote.
func (b *docxBody) blocks(n *ooxml.Node, in within) {
	for _, el := range n.Kids() {
		switch el.Local {
		case "p":
			b.para(el, in)
		case "tbl":
			b.table(el, in)
		case "AlternateContent":
			b.blocks(el.Child("Choice"), in)
		case "sdt", "sdtContent", "customXml", "ins", "moveTo", "smartTag":
			b.blocks(el, in)
		}
	}
}

func (b *docxBody) para(el *ooxml.Node, in within) {
	ppr := el.Child("pPr")
	id := wval(ppr.Child("pStyle"))
	props := append([]*ooxml.Node{}, b.styles.chain(id, paraProps)...)
	if ppr != nil {
		props = append([]*ooxml.Node{ppr}, props...)
	}
	p := &docxPara{style: b.styles[id].name, align: wval(firstOf(props, "jc")), float: in.float, cell: in.cell, holder: in.holder, onTop: on(firstOf(props, "pageBreakBefore"))}
	if in.cell != nil {
		p.row = in.cell.row
	}
	num := firstOf(props, "numPr")
	p.listed = num != nil && wval(num.Child("numId")) != "0"
	// The level of a numbered heading is the outline's, not a list's; outline level 9 is body text.
	if outline := firstOf(props, "outlineLvl"); outline == nil || wval(outline) == "9" {
		if p.listed {
			level, _ := strconv.Atoi(wval(num.Child("ilvl")))
			p.level = min(max(level, 0), maxLevel)
		}
	}
	if p.onTop && len(b.paras) > 0 {
		b.breaks++
	}
	p.breaks, p.after = b.breaks, b.breaks
	b.paras = append(b.paras, p)
	if in.cell != nil {
		in.cell.paras = append(in.cell.paras, p)
	}
	if in.holder != nil {
		in.holder.paras = append(in.holder.paras, p)
	}
	r := &docxRuns{body: b, para: p, style: id}
	r.walk(el, false)
	// What a textbox holds comes after the paragraph it is tied to: paging looks for it from there.
	for _, a := range p.anchors {
		for _, l := range a.leaves {
			if l.content != nil {
				b.blocks(l.content, within{float: true, holder: l})
			}
		}
	}
	if sect := ppr.Child("sectPr"); sect != nil {
		b.endSection(sect)
	}
}

// docxRuns reads the runs of one paragraph.
type docxRuns struct {
	body   *docxBody
	para   *docxPara
	style  string      // of the paragraph
	fields []docxField // those being read, outermost first
}

// walk adds the text and the drawings an element of a paragraph holds. struck: it lies in a tracked deletion.
func (r *docxRuns) walk(n *ooxml.Node, struck bool) {
	for _, el := range n.Kids() {
		switch el.Local {
		case "r":
			if el.Space == ooxml.W {
				r.run(el, struck)
			} else { // of an equation
				r.walk(el, struck)
			}
		case "del", "moveFrom":
			r.walk(el, true)
		case "fldSimple":
			code, _ := el.AttrNS(ooxml.W, "instr")
			start := len(r.para.text())
			r.walk(el, struck)
			r.para.fields = append(r.para.fields, docxField{code: code, start: start, end: len(r.para.text()), result: true})
		case "t": // of an equation
			r.add(el.Text, pytext.Marks{Struck: struck})
		case "AlternateContent":
			r.walk(el.Child("Choice"), struck)
		case "pPr", "rPr", "sdtPr", "sdtEndPr":
		default:
			r.walk(el, struck)
		}
	}
}

func (r *docxRuns) add(text string, m pytext.Marks) {
	if strings.TrimSpace(text) != "" {
		p := r.para
		if !p.begun {
			p.begun, p.breaks = true, r.body.breaks
		}
		p.after = r.body.breaks
	}
	if text != "" {
		r.para.runs = append(r.para.runs, pytext.Run{Text: text, Marks: m})
	}
}

func (r *docxRuns) run(el *ooxml.Node, struck bool) {
	rpr := el.Child("rPr")
	s := r.body.styles
	props := append(s.chain(wval(rpr.Child("rStyle")), runProps), s.chain(r.style, runProps)...)
	if rpr != nil {
		props = append([]*ooxml.Node{rpr}, props...)
	}
	shift := wval(firstOf(props, "vertAlign"))
	r.content(el, on(firstOf(props, "vanish")), pytext.Marks{
		Struck:  struck || on(firstOf(props, "strike")) || on(firstOf(props, "dstrike")),
		Raised:  shift == "superscript",
		Lowered: shift == "subscript",
	})
}

// content adds what a run draws. Of a field, only the result is drawn.
func (r *docxRuns) content(n *ooxml.Node, hidden bool, m pytext.Marks) {
	for _, el := range n.Kids() {
		if el.Local == "fldChar" {
			switch kind, _ := el.AttrNS(ooxml.W, "fldCharType"); {
			case kind == "begin":
				r.fields = append(r.fields, docxField{})
			case kind == "separate" && len(r.fields) > 0:
				f := &r.fields[len(r.fields)-1]
				f.result, f.start = true, len(r.para.text())
			case kind == "end" && len(r.fields) > 0:
				f := r.fields[len(r.fields)-1]
				if r.fields = r.fields[:len(r.fields)-1]; !f.result && strings.Contains(strings.ToUpper(f.code), "PAGE") {
					f.start, f.result = len(r.para.text()), true // a page number is drawn though the file holds no result
				}
				if f.result && !r.inCode() {
					f.end = len(r.para.text())
					r.para.fields = append(r.para.fields, f)
				}
			}
			continue
		}
		if el.Local == "instrText" {
			for i := range r.fields { // a field in another's code is part of that code
				if !r.fields[i].result {
					r.fields[i].code += el.Text
				}
			}
		}
		if hidden || r.inCode() {
			continue
		}
		switch el.Local {
		case "t", "delText":
			r.add(el.Text, m)
		case "tab", "ptab":
			r.add("\t", m)
		case "cr":
			r.add("\n", m)
		case "br":
			if kind, _ := el.AttrNS(ooxml.W, "type"); kind == "page" {
				r.body.breaks++
			} else {
				r.add("\n", m)
			}
		case "noBreakHyphen":
			r.add("-", m)
		case "ruby": // what is written above the text is drawn small, apart from its line
			r.walk(el.Child("rubyBase"), m.Struck)
		case "drawing", "pict", "object":
			r.body.drawing(el, r.para)
		case "AlternateContent":
			r.content(el.Child("Choice"), hidden, m)
		}
	}
}

// inCode reports whether a field being read is still in its code, which is not drawn.
func (r *docxRuns) inCode() bool {
	for _, f := range r.fields {
		if !f.result {
			return true
		}
	}
	return false
}

func (b *docxBody) table(el *ooxml.Node, in within) {
	t := &docxTable{id: "table-" + strconv.Itoa(len(b.tables)+1), cols: []float64{0}}
	b.tables = append(b.tables, t)
	for _, g := range el.Child("tblGrid").FindAll(ooxml.W, "gridCol") {
		t.cols = append(t.cols, t.cols[len(t.cols)-1]+twips(g, "w"))
	}
	b.rows(el, t, in)
}

func (b *docxBody) rows(n *ooxml.Node, t *docxTable, in within) {
	for _, el := range n.Kids() {
		switch el.Local {
		case "tr":
			pr := el.Child("trPr")
			row := &docxRow{header: on(pr.Child("tblHeader")), height: twips(pr.Child("trHeight"), "val")}
			t.rows = append(t.rows, row)
			col, _ := strconv.Atoi(wval(pr.Child("gridBefore")))
			col = min(max(col, 0), maxColumns)
			b.cells(el, t, row, &col, in)
		case "sdt", "sdtContent", "customXml", "ins", "del":
			b.rows(el, t, in)
		}
	}
}

func (b *docxBody) cells(n *ooxml.Node, t *docxTable, row *docxRow, col *int, in within) {
	for _, el := range n.Kids() {
		switch el.Local {
		case "tc":
			span, err := strconv.Atoi(wval(el.Child("tcPr").Child("gridSpan")))
			if err != nil || span < 1 {
				span = 1
			}
			span = min(span, maxColumns)
			c := &docxCell{table: t, row: row, col: *col, span: span}
			if down := el.Child("tcPr").Child("vMerge"); down != nil {
				c.goesOn = wval(down) != "restart"
			}
			if in.cell != nil {
				c.row = in.cell.row
			}
			*col += span
			row.cells = append(row.cells, c)
			b.blocks(el, within{float: in.float, cell: c})
		case "sdt", "sdtContent", "customXml":
			b.cells(el, t, row, col, in)
		}
	}
}

// twips returns a length of the element in CSS pixels; 0 when it gives none.
func twips(n *ooxml.Node, name string) float64 {
	v, _ := n.AttrNS(ooxml.W, name)
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 0
	}
	return f * twip
}

// endSection gives the paragraphs since the last section's end theirs, which the file tells at its end.
func (b *docxBody) endSection(sect *ooxml.Node) {
	mar := sect.Child("pgMar")
	s := &docxSection{top: math.Abs(twips(mar, "top")), right: twips(mar, "right"), bottom: math.Abs(twips(mar, "bottom")), left: twips(mar, "left")}
	onNewPage := b.begun > 0 && b.begun < len(b.paras) && !b.paras[b.begun].onTop && wval(sect.Child("type")) != "continuous"
	for _, p := range b.paras[b.begun:] {
		p.section = s
		if onNewPage {
			p.breaks++
			p.after++
			for _, a := range p.anchors {
				a.breaks++
			}
		}
	}
	if onNewPage {
		b.breaks++
	}
	b.begun = len(b.paras)
}
