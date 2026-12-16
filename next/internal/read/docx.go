package read

import (
	"cmp"
	"math"
	"path"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/ooxml"
	"github.com/marromugi/docslice/internal/paging"
)

// docx reads a docx's materials from its XML and puts them on the pages its layout draws. The file itself has no pages.
type docx struct {
	z      *ooxml.Zip
	path   string
	layout Layout
	load   func() (*docxLaid, error) // reads the file and finds where it was drawn, once
}

// OpenDocx opens a docx whose pages are those the layout draws.
func OpenDocx(path string, l Layout) (Reader, error) {
	z, err := ooxml.Open(path)
	if err != nil {
		return nil, err
	}
	d := &docx{z: z, path: path, layout: l}
	d.load = sync.OnceValues(d.lay)
	return d, nil
}

func (d *docx) Close() error              { return d.z.Close() }
func (d *docx) Titles() ([]string, error) { return nil, nil }
func (d *docx) Hidden() ([]int, error)    { return nil, nil }
func (d *docx) Count() (int, error)       { return d.layout.Pages(d.path) }

func (d *docx) Image(name string) (data []byte, ok bool, err error) {
	defer ooxml.Caught(&err)
	rels := d.z.RelsOf(mainPart(d.z))
	for _, part := range []ooxml.Rels{rels, d.z.RelsOf(rels.First("footnotes")), d.z.RelsOf(rels.First("endnotes"))} {
		for _, r := range part {
			if r.Kind == "image" && path.Base(r.Target) == name {
				return media(d.z, strings.TrimSuffix(r.Target, name), name)
			}
		}
	}
	return nil, false, nil
}

// mainPart returns the name of the part that holds the text, which is not always word/document.xml.
func mainPart(z *ooxml.Zip) string {
	if main := z.RelsOf("").First("officeDocument"); main != "" {
		return main
	}
	return "word/document.xml"
}

func (d *docx) Page(number int) (pg *model.Page, err error) {
	defer ooxml.Caught(&err)
	l, err := d.load()
	if err != nil {
		return nil, err
	}
	if number < 1 || number > len(l.pages) {
		return nil, NoPage{"page", number, len(l.pages)}
	}
	return l.page(number - 1)
}

// docxPage is a page as its layout draws it, in CSS pixels.
type docxPage struct {
	w, h  float64
	words []model.BoxText // in reading order
}

// docxLaid is a docx with each of its things put on a page.
type docxLaid struct {
	body     *docxBody
	used     []map[int]bool // page -> the words found to be a paragraph's
	pages    []docxPage
	margins  []docxMargin // the texts of its headers and footers
	pictures func(page int) ([]model.Box, error)
	taken    map[int]map[int]bool // page -> the drawn pictures the body's pictures were found to be
	logo     bool                 // a header or footer draws a picture
}

// lay reads the file and finds each paragraph and drawing among what the layout drew.
func (d *docx) lay() (l *docxLaid, err error) {
	defer ooxml.Caught(&err)
	pages, err := d.drawnPages()
	if err != nil {
		return nil, err
	}
	l = &docxLaid{pages: pages, taken: map[int]map[int]bool{}}
	drawn := map[int][]model.Box{}
	l.pictures = func(page int) ([]model.Box, error) {
		if got, ok := drawn[page]; ok {
			return got, nil
		}
		got, err := d.layout.Pictures(d.path, page+1)
		if err == nil {
			drawn[page] = got
		}
		return got, err
	}
	d.read(l)
	if len(pages) == 0 {
		return l, nil
	}
	l.findParas()
	return l, l.placeDrawings()
}

// drawnPages returns the size and the words of every page. Each page is a run of the layout's programs, so several
// are asked for at once.
func (d *docx) drawnPages() ([]docxPage, error) {
	n, err := d.layout.Pages(d.path)
	if err != nil {
		return nil, err
	}
	pages, errs := make([]docxPage, n), make([]error, n)
	var wg sync.WaitGroup
	slots := make(chan struct{}, runtime.GOMAXPROCS(0))
	for i := range pages {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer func() { <-slots; wg.Done() }()
			w, h, err := d.layout.Size(d.path, i+1)
			if err != nil {
				errs[i] = err
				return
			}
			words, err := d.layout.Words(d.path, i+1)
			pages[i], errs[i] = docxPage{w * 96 / 72, h * 96 / 72, words}, err
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	return pages, nil
}

// strictW is the namespace of a document saved as Strict Open XML. Its other namespaces differ too.
const strictW = "http://purl.oclc.org/ooxml/wordprocessingml/main"

// read reads the file's parts.
func (d *docx) read(l *docxLaid) {
	z := d.z
	main := mainPart(z)
	root, rels := z.Tree(main), z.RelsOf(main)
	if root.Space == strictW {
		ooxml.Fail("the file is a Strict Open XML document, which is not read: save it in Word as an ordinary Word document (.docx)")
	}
	b := &docxBody{styles: docxStyles{}, ids: map[string]int{}, images: imageNames(rels), charts: func(el *ooxml.Node) (string, *model.Plot) {
		part, _ := rels.Chart(el)
		return part, plotOf(z, part)
	}}
	if part := rels.First("styles"); part != "" {
		b.styles = readStyles(z.Tree(part))
	}
	l.body = b
	body := root.MustChild("body")
	b.blocks(body, within{})
	if sect := body.Child("sectPr"); sect != nil {
		b.endSection(sect)
	}
	for _, kind := range []string{"footnotes", "endnotes"} {
		part := rels.First(kind)
		if part == "" {
			continue
		}
		b.images = imageNames(z.RelsOf(part))
		for _, note := range z.Tree(part).Kids() {
			if kind, _ := note.AttrNS(ooxml.W, "type"); kind == "" || kind == "normal" { // the others are the rules above the notes
				b.blocks(note, within{float: true})
			}
		}
	}
	for _, r := range rels {
		if r.Kind != "header" && r.Kind != "footer" {
			continue
		}
		root := z.Tree(r.Target)
		part := &docxBody{styles: b.styles, ids: map[string]int{}, images: map[string]string{}}
		part.blocks(root, within{})
		for _, p := range part.paras {
			if m, ok := marginOf(p, r.Kind == "footer"); ok && !slices.ContainsFunc(l.margins, m.same) {
				l.margins = append(l.margins, m)
			}
		}
		l.logo = l.logo || findLocal(root, "drawing") != nil || findLocal(root, "pict") != nil
	}
}

// page gathers what is on one page, counted from 0.
func (l *docxLaid) page(n int) (*model.Page, error) {
	pg := &model.Page{Number: n + 1, Document: true, Width: l.pages[n].w, Height: l.pages[n].h}
	for _, p := range l.body.paras {
		if p.cell != nil || p.holder != nil {
			continue
		}
		add := func(box model.Box, text, drawn, label string, guessed bool) {
			if text != "" {
				pg.Paragraphs = append(pg.Paragraphs, model.Paragraph{Frame: box, Text: text, Level: p.level, Style: p.style, Drawn: drawn, Label: label, Guessed: guessed})
			}
		}
		for i, part := range p.found.Parts {
			if part.Page == n {
				text, label := p.marked(part.Start, part.End), ""
				if i == 0 && p.listed {
					label = l.label(part)
				}
				add(part.Box, text, l.drawnAs(p, part), label, false)
			}
		}
		if len(p.found.Parts) == 0 && p.spot.page == n {
			add(p.spot.box, p.all(), "", "", true)
		}
	}
	var outer []int // the tables found there that are in no other
	for _, t := range l.body.tables {
		if table, ok := l.tableOn(t, n); ok {
			if _, seen := l.tableLeft(t, n); seen && !t.nested() {
				outer = append(outer, len(pg.Tables))
			}
			pg.Tables = append(pg.Tables, table)
		}
	}
	for i, a := range outer { // no two are drawn over each other: one has a text that is the other's
		for _, b := range outer[:i] {
			if a, b := &pg.Tables[a], &pg.Tables[b]; overlap(a.Box, b.Box) {
				a.Guessed, b.Guessed = true, true
			}
		}
	}
	for _, p := range l.body.paras {
		for _, a := range p.anchors {
			if a.page == n {
				addDrawing(pg, a)
			}
		}
	}
	return pg, l.addMargins(pg, n)
}

// label is what the page draws right before a part's first word that no paragraph has: the number of a list.
func (l *docxLaid) label(part paging.Part) string {
	if len(part.Words) == 0 {
		return ""
	}
	words := l.pages[part.Page].words
	at := words[part.Words[0]].Box
	var out []string
	for {
		near, next := 4*at.H, -1
		for i, w := range words {
			gap := at.X - w.Box.Right()
			if mid := w.Box.Y + w.Box.H/2; l.used[part.Page][i] || mid < at.Y || mid > at.Bottom() || gap < -1 || gap >= near {
				continue
			}
			near, next = gap, i
		}
		if next < 0 || len(out) == 4 { // a longer run is a text of its own, not a number
			break
		}
		out, at = append([]string{words[next].Text}, out...), words[next].Box
	}
	return strings.Join(out, " ")
}

// addDrawing adds what a placed drawing holds, with the paragraphs of its textboxes.
func addDrawing(pg *model.Page, a *docxAnchor) {
	for _, leaf := range a.leaves {
		if leaf.line != nil {
			ln := *leaf.line
			ln.Guessed = !a.seen
			pg.Lines = append(pg.Lines, ln)
			continue
		}
		s := *leaf.shape
		s.Guessed = !a.seen
		for _, p := range leaf.paras {
			text := p.all()
			if text == "" {
				continue
			}
			frame := s.Box
			if len(p.found.Parts) == 1 && p.found.Parts[0].Page == a.page && a.seen {
				frame = p.found.Parts[0].Box
			}
			if s.Text != "" {
				s.Text += "\n"
			}
			s.Text += text
			pg.Paragraphs = append(pg.Paragraphs, model.Paragraph{Frame: frame, Text: text, Level: p.level, Owner: s.ID, Style: p.style})
		}
		s.FrameOnly = s.FrameOnly && s.Text != ""
		pg.Shapes = append(pg.Shapes, s)
	}
}

// nested reports whether a table is in a cell of another.
func (t *docxTable) nested() bool {
	for _, r := range t.rows {
		for _, c := range r.cells {
			return c.row != r
		}
	}
	return false
}

// overlap reports whether two tables' frames lie over each other by more than their edges.
func overlap(a, b model.Box) bool {
	return min(a.Right(), b.Right())-max(a.X, b.X) > cellPad && min(a.Bottom(), b.Bottom())-max(a.Y, b.Y) > cellPad
}

// tableOn returns the rows of a table drawn on a page, and whether any is.
func (l *docxLaid) tableOn(t *docxTable, n int) (model.Table, bool) {
	out := model.Table{ID: t.id}
	var boxes []model.Box
	pages, unsure := l.rowPages(t)
	again, repeats := t.again[n]
	if repeats {
		boxes = append(boxes, again)
	}
	above := map[int]*model.Look{} // the cell that those merged into it below are in, by its first column
	labelled, plains := false, [][]string{}
	for i, r := range t.rows {
		repeated := repeats && i < t.headerRows()
		if !repeated && !slices.Contains(pages[i], n) {
			continue
		}
		out.Guessed = out.Guessed || unsure[i]
		row, plain, looks := []string{}, []string{}, []*model.Look{}
		for _, c := range r.cells {
			for len(row) < c.col {
				row, plain, looks = append(row, ""), append(plain, ""), append(looks, &model.Look{Cols: 1, Rows: 1})
			}
			look := &model.Look{Cols: c.span, Rows: 1}
			if top := above[c.col]; c.goesOn && top != nil && top.Cols == c.span {
				top.Rows++
				look.Covered = true
			} else {
				above[c.col] = look
			}
			text, bare := "", ""
			for _, p := range c.paras {
				piece, label := "", ""
				if repeated {
					piece = p.all()
				} else if len(p.found.Parts) == 0 && pages[i][0] == n {
					piece = p.all()
					out.Guessed = out.Guessed || piece != "" && len(pages[i]) > 1 // it may be on any of the row's pages
				}
				out.Guessed = out.Guessed || !repeated && len(p.found.Parts) > 0 && p.found.Hits < p.found.Length
				for k, part := range p.found.Parts {
					if !repeated && part.Page == n {
						piece = p.marked(part.Start, part.End)
						if k == 0 && p.listed {
							label = l.label(part)
						}
						boxes = append(boxes, part.Box)
					}
				}
				if piece == "" {
					continue
				}
				if text != "" {
					text, bare = text+"\n", bare+"\n"
				}
				bare += piece
				if label != "" {
					labelled, piece = true, label+" "+piece
				}
				text += piece
			}
			row, plain, looks = append(row, text), append(plain, bare), append(looks, look)
			for range c.span - 1 {
				row, plain, looks = append(row, ""), append(plain, ""), append(looks, &model.Look{Covered: true})
			}
		}
		out.Rows, out.Looks, plains = append(out.Rows, row), append(out.Looks, looks), append(plains, plain)
	}
	if labelled {
		out.Plain = plains
	}
	if len(out.Rows) == 0 {
		return out, false
	}
	if len(boxes) == 0 {
		out.Box, out.Guessed = t.spot.box, true
		return out, true
	}
	for _, r := range t.rows {
		for _, c := range r.cells {
			for _, p := range c.paras {
				for _, a := range p.anchors {
					if a.page == n && a.seen {
						boxes = append(boxes, model.Box{X: a.x, Y: a.y, W: a.w, H: a.h})
					}
				}
			}
		}
	}
	out.Box = model.Union(boxes)
	if left, ok := l.tableLeft(t, n); ok { // the ruled columns, which run past the words in them
		right := math.Min(left+t.cols[len(t.cols)-1], l.pages[n].w)
		out.Box = model.Union([]model.Box{out.Box, {X: left, Y: out.Box.Y, W: math.Max(right-left, 0), H: out.Box.H}})
	}
	out.Guessed = out.Guessed || l.misplaced(t, out.Box, n)
	return out, true
}

// misplaced reports whether a table's frame on a page has a drawn text in it that no paragraph was found in, and that
// a cell of its column has: the cell was taken to be somewhere else.
func (l *docxLaid) misplaced(t *docxTable, frame model.Box, n int) bool {
	left, ok := l.tableLeft(t, n)
	if !ok {
		return false
	}
	for w, word := range l.pages[n].words {
		text := withoutLeaders(word.Text)
		if l.used[n][w] || text == "" || !frame.Holds(word.Box.Centre()) {
			continue
		}
		for _, r := range t.rows {
			for _, c := range r.cells {
				if c.column(left)(word.Box) && slices.ContainsFunc(c.paras, func(p *docxPara) bool { return strings.Contains(withoutLeaders(p.text()), text) }) {
					return true
				}
			}
		}
	}
	return false
}

// cellPad is the room Word leaves between a cell's side and its text.
const cellPad = 108 * twip

// tableLeft works out where a table's left edge is drawn from where the words of its cells are, and whether any
// tell. A cell whose words are drawn elsewhere than its column, as one the layout widened, is outvoted by the others.
func (l *docxLaid) tableLeft(t *docxTable, n int) (float64, bool) {
	var lefts []float64
	for _, r := range t.rows {
		for _, c := range r.cells {
			if c.col+c.span >= len(t.cols) {
				continue
			}
			for _, p := range c.paras {
				for _, part := range p.found.Parts {
					if part.Page != n {
						continue
					}
					from, to := t.cols[c.col], t.cols[c.col+c.span]
					var told []float64 // by each line: one may have a word of another cell in it
					for _, line := range l.lines(part) {
						switch p.align {
						case "center":
							told = append(told, line.Centre().X-(from+to)/2)
						case "right", "end":
							told = append(told, line.Right()+cellPad-to)
						default:
							told = append(told, line.X-cellPad-from)
						}
					}
					lefts = append(lefts, usual(told, p.align, 2*l.pages[n].words[part.Words[0]].Box.H))
				}
			}
		}
	}
	if len(lefts) == 0 {
		return 0, false
	}
	slices.Sort(lefts)
	return math.Max(lefts[len(lefts)/2], 0), true
}

// usual returns the edge that a paragraph's lines tell: the outermost of them, as some may be indented, but for one
// further out than room, which has another cell's word in it.
func usual(told []float64, align string, room float64) float64 {
	slices.Sort(told)
	middle, outer := told[len(told)/2], told[0]
	switch align {
	case "center":
		return middle
	case "right", "end":
		middle = told[(len(told)-1)/2]
		for _, x := range told {
			if x <= middle+room {
				outer = x
			}
		}
		return outer
	}
	for _, x := range slices.Backward(told) {
		if x >= middle-room {
			outer = x
		}
	}
	return outer
}

// lines returns the boxes of the lines a paragraph's part is drawn in, from the top.
func (l *docxLaid) lines(part paging.Part) []model.Box {
	boxes := make([]model.Box, len(part.Words))
	for i, w := range part.Words {
		boxes[i] = l.pages[part.Page].words[w].Box
	}
	slices.SortFunc(boxes, func(a, b model.Box) int { return cmp.Compare(a.Centre().Y, b.Centre().Y) })
	var out []model.Box
	for i, b := range boxes {
		if n := len(out); i > 0 && b.Centre().Y-boxes[i-1].Centre().Y < b.H/2 {
			out[n-1] = model.Union([]model.Box{out[n-1], b})
		} else {
			out = append(out, b)
		}
	}
	return out
}

// rowPages returns the pages each row of a table is drawn on, in order. A row nothing was found of goes with the row
// before it, or the first after it that was found; unsure says it may as well be on another page.
func (l *docxLaid) rowPages(t *docxTable) (out [][]int, unsure []bool) {
	out, unsure = make([][]int, len(t.rows)), make([]bool, len(t.rows))
	lost := make([]bool, len(t.rows)) // it has text, and none was found
	for i, r := range t.rows {
		for _, c := range r.cells {
			for _, p := range c.paras {
				lost[i] = lost[i] || p.all() != ""
				for _, part := range p.found.Parts {
					if !slices.Contains(out[i], part.Page) {
						out[i] = append(out[i], part.Page)
					}
				}
			}
		}
		slices.Sort(out[i])
	}
	above, below := make([]int, len(t.rows)), make([]int, len(t.rows)) // the page of what was found before and after each row
	page := t.before
	for i := range out {
		if above[i] = page; len(out[i]) > 0 {
			page = slices.Max(out[i])
		}
	}
	page = t.after
	for i := len(out) - 1; i >= 0; i-- {
		if below[i] = page; len(out[i]) > 0 {
			page = out[i][0]
		}
	}
	first := slices.IndexFunc(out, func(pages []int) bool { return len(pages) > 0 })
	for i := range out {
		switch {
		case len(out[i]) > 0:
			continue
		case first < 0:
			out[i] = []int{t.spot.page}
		case i < first:
			out[i] = []int{below[i]}
		default:
			out[i] = []int{above[i]}
		}
		unsure[i] = lost[i] && below[i] >= 0 && above[i] != below[i]
	}
	return out, unsure
}
