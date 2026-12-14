package read

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/paging"
	"github.com/marromugi/docslice/internal/pytext"
)

// docxSpot is a place on one of the pages, counted from 0.
type docxSpot struct {
	page int
	box  model.Box
}

// lineHeight is how tall a line nothing tells the height of is taken to be.
const lineHeight = 20

// flowEnd is how far down the pages what comes before a place reaches.
type flowEnd struct {
	page   int
	bottom float64
	breaks int // page breaks the file asks for before it
}

func (e flowEnd) after(o flowEnd) bool {
	return e.page > o.page || e.page == o.page && e.bottom > o.bottom
}

// findParas finds each paragraph of the body and the notes among the drawn words. Those of the body are drawn in the
// file's order: one found on a page that breaks it, as a short text also drawn elsewhere, is looked for again between
// its neighbours.
func (l *docxLaid) findParas() {
	var asked []paging.Paragraph
	var paras []*docxPara
	for _, p := range l.body.paras {
		if p.holder == nil {
			asked, paras = append(asked, paging.Paragraph{Text: p.text(), Float: p.float}), append(paras, p)
		}
	}
	words := make([][]model.BoxText, len(l.pages))
	l.used = make([]map[int]bool, len(l.pages))
	for i, p := range l.pages {
		words[i], l.used[i] = p.words, map[int]bool{}
	}
	var flow []*docxPara
	for i, f := range paging.Find(asked, words) {
		paras[i].found = f
		l.gather(paras[i])
		l.findInRows(paras[i])
	}
	for _, t := range l.body.tables {
		l.keepInColumns(t)
	}
	claims := make(docxClaims, len(l.pages))
	for i := range claims {
		claims[i] = map[int]int{}
	}
	for _, p := range paras {
		claims.add(p.found, 1)
	}
	before, begun := 0, map[*docxTable]bool{}
	for _, p := range paras {
		if p.cell != nil && !begun[p.cell.table] {
			begun[p.cell.table] = true
			l.keepInRows(p.cell.table, claims, before)
		}
		if parts := p.found.Parts; !p.float && len(parts) > 0 {
			before = parts[len(parts)-1].Page
		}
	}
	for i := range l.used { // no word is anyone's yet
		clear(l.used[i])
	}
	for _, p := range paras {
		if !p.float && len(p.found.Parts) > 0 {
			flow = append(flow, p)
		}
	}
	// A row's cells are drawn side by side, so in a row that goes on to the next page each cell turns back to the first.
	for from := 0; from < len(flow); {
		to := from + 1
		for to < len(flow) && flow[from].row != nil && flow[to].row == flow[from].row {
			to++
		}
		slices.SortStableFunc(flow[from:to], func(a, b *docxPara) int { return cmp.Compare(a.found.Parts[0].Page, b.found.Parts[0].Page) })
		from = to
	}
	ordered := inPageOrder(flow, len(l.pages))
	// A word two paragraphs were found in is the one's that has more text there: 「分類」 in a caption is not the cell's.
	sure, again := map[*docxPara]bool{}, map[*docxPara]bool{}
	longest := slices.Clone(paras)
	slices.SortStableFunc(longest, func(a, b *docxPara) int { return cmp.Compare(b.found.Hits, a.found.Hits) })
	for _, p := range longest {
		switch {
		case len(p.found.Parts) == 0 || !p.float && !ordered[p] || l.anyUsed(p):
			again[p] = true
		default:
			l.use(p)
			sure[p] = !p.float
		}
	}
	after := make([]int, len(paras)) // the page of the first sure paragraph after each
	last := len(l.pages) - 1
	for i := len(paras) - 1; i >= 0; i-- {
		after[i] = last
		if sure[paras[i]] {
			last = paras[i].found.Parts[0].Page
		}
	}
	rows := map[*docxRow][2]int{} // the first and the last page of each row's sure paragraphs
	for _, p := range paras {
		if p.row != nil && sure[p] {
			at := p.found.Parts[0].Page
			span, ok := rows[p.row]
			if !ok {
				span = [2]int{at, at}
			}
			rows[p.row] = [2]int{min(span[0], at), max(span[1], at)}
		}
	}
	before = 0
	var row *docxRow
	for i, p := range paras {
		if p.row != row { // the row before ends where the cell that goes on furthest does
			before, row = max(before, rows[row][1]), p.row
		}
		if sure[p] {
			before = p.found.Parts[0].Page
		}
		if !again[p] {
			continue
		}
		lo, hi := before, after[i]
		if span, ok := rows[p.row]; ok {
			lo, hi = min(lo, span[0]), max(hi, span[1])
		}
		if p.float {
			lo, hi = 0, len(l.pages)-1
		}
		if len(p.found.Parts) == 0 && hi-lo > fewPages {
			continue
		}
		first := p.found
		if l.find(p, lo, hi); p.found.Hits < first.Hits && (p.float || ordered[p]) {
			p.found = first // the words may hold both texts
		}
		l.use(p)
	}
	for _, t := range l.body.tables {
		l.keepInColumns(t)
	}
}

// docxClaims says how many paragraphs were found in each word of each page.
type docxClaims []map[int]int

func (c docxClaims) add(f paging.Found, by int) {
	for _, part := range f.Parts {
		for _, w := range part.Words {
			c[part.Page][w] += by
		}
	}
}

// keepInRows settles which page each row of a table begins on, and puts each of its paragraphs there or on the pages
// after it: a cell's text broken over lines beside another's is not found at first, and the same text elsewhere is.
// before is the page of what was found before the table.
func (l *docxLaid) keepInRows(t *docxTable, claims docxClaims, before int) {
	lefts := map[int]float64{}
	// elsewhere is the table's left on the first page it was found on, as a table keeps it from page to page.
	elsewhere := sync.OnceValue(func() float64 {
		for n := range l.pages {
			if left, ok := l.tableLeft(t, n); ok {
				return left
			}
		}
		return math.NaN()
	})
	// whole looks for all of a cell's paragraph on a page, or on it and the next, unless it was found there.
	whole := func(p *docxPara, c *docxCell, n int) (paging.Found, bool) {
		if len(p.found.Parts) > 0 && p.found.Parts[0].Page == n {
			return p.found, true
		}
		if c.col+c.span >= len(t.cols) {
			return paging.Found{}, false
		}
		in := func(n int, b model.Box) bool {
			left, ok := lefts[n]
			if !ok {
				if left, ok = l.tableLeft(t, n); !ok {
					left = elsewhere()
				}
				lefts[n] = left
			}
			return c.column(left)(b)
		}
		f, ok := l.findWhole(p, in, claims, n, n)
		if !ok && n+1 < len(l.pages) {
			f, ok = l.findWhole(p, in, claims, n, n+1)
		}
		return f, ok
	}
	move := func(p *docxPara, c *docxCell, n int) {
		if f, ok := whole(p, c, n); ok {
			claims.add(p.found, -1)
			p.found = f
			claims.add(p.found, 1)
		}
	}
	for _, r := range t.rows {
		pages := []int{before, min(before+1, len(l.pages)-1)}
		for _, c := range r.cells {
			if len(c.paras) > 0 && len(c.paras[0].found.Parts) > 0 {
				pages = append(pages, c.paras[0].found.Parts[0].Page)
			}
		}
		slices.Sort(pages)
		begins, most := -1, 0
		for _, n := range slices.Compact(pages) {
			hits := 0
			for _, c := range r.cells {
				if len(c.paras) > 0 {
					if f, ok := whole(c.paras[0], c, n); ok {
						hits += f.Hits
					}
				}
			}
			if hits > most {
				begins, most = n, hits
			}
		}
		if begins < 0 {
			continue
		}
		before = begins
		for _, c := range r.cells {
			at := begins // a cell's paragraphs go on from page to page
			for i, p := range c.paras {
				found := p.found.Parts
				switch {
				case i == 0 || len(found) == 0:
					move(p, c, at)
				default:
					for n := at; n < p.found.Parts[0].Page; n++ {
						move(p, c, n)
					}
				}
				if parts := p.found.Parts; len(parts) > 0 {
					at = max(at, parts[len(parts)-1].Page)
				}
			}
			before = max(before, at)
		}
	}
}

// findWhole looks for all of a paragraph on the pages from lo to hi, among the words to be looked at that no paragraph
// was found in, and returns it when it has a part on each and those hold nothing else.
func (l *docxLaid) findWhole(p *docxPara, look func(page int, b model.Box) bool, claims docxClaims, lo, hi int) (paging.Found, bool) {
	at := make([][]int, hi-lo+1)
	words := make([][]model.BoxText, hi-lo+1)
	claims.add(p.found, -1) // its own words are not another's
	defer claims.add(p.found, 1)
	for i := range at {
		for w, word := range l.pages[lo+i].words {
			if claims[lo+i][w] == 0 && look(lo+i, word.Box) {
				at[i], words[i] = append(at[i], w), append(words[i], word)
			}
		}
	}
	q := &docxPara{runs: p.runs, found: paging.Find([]paging.Paragraph{{Text: p.text(), Float: true}}, words)[0]}
	if len(q.found.Parts) != len(at) {
		return q.found, false
	}
	drawn := ""
	for i := range q.found.Parts {
		part := &q.found.Parts[i]
		n := part.Page
		part.Page += lo
		for k, w := range part.Words {
			drawn, part.Words[k] = drawn+words[n][w].Text, at[n][w]
		}
	}
	if utf8.RuneCountInString(withoutLeaders(drawn)) != utf8.RuneCountInString(withoutLeaders(p.text())) {
		return q.found, false
	}
	l.gather(q)
	return q.found, len(q.found.Parts) == len(at)
}

// columnOn returns a test of whether a box lies in a cell's column on a page, and false when where that is can't be told.
func (l *docxLaid) columnOn(t *docxTable, c *docxCell, n int) (func(model.Box) bool, bool) {
	left, ok := l.tableLeft(t, n)
	return c.column(left), ok && c.col+c.span < len(t.cols)
}

// column returns a test of whether a box lies in the cell's column, when the table's left edge is as given.
func (c *docxCell) column(left float64) func(model.Box) bool {
	cols := c.table.cols
	from, to := left+cols[min(c.col, len(cols)-1)], left+cols[min(c.col+c.span, len(cols)-1)]
	return func(b model.Box) bool { x := b.Centre().X; return x > from && x < to }
}

// keepInColumns looks again, in its own column, for each paragraph of a table found in words of another, or not whole as
// one of those may have its words: the lines of cells side by side come between one another. What it was found in stays
// when less is found there.
func (l *docxLaid) keepInColumns(t *docxTable) {
	lefts := map[int]float64{}
	// in reports whether a box on a page lies in a cell's column; ok is false when that can't be told.
	in := func(c *docxCell, n int, b model.Box) (in, ok bool) {
		left, known := lefts[n]
		if !known {
			if left, ok = l.tableLeft(t, n); !ok {
				left = math.NaN()
			}
			lefts[n] = left
		}
		if math.IsNaN(left) || c.col+c.span >= len(t.cols) {
			return true, false
		}
		return c.column(left)(b), true
	}
	type strayed struct {
		para *docxPara
		cell *docxCell
		last int // the last page its row is on
		was  paging.Found
	}
	var again []strayed
	for _, r := range t.rows {
		last := 0
		for _, c := range r.cells {
			for _, p := range c.paras {
				for _, part := range p.found.Parts {
					last = max(last, part.Page)
				}
			}
		}
		for _, c := range r.cells {
			for _, p := range c.paras {
				if len(p.found.Parts) == 0 {
					continue
				}
				_, known := in(c, p.found.Parts[0].Page, model.Box{})
				stray := false
				for _, part := range p.found.Parts {
					stray = stray || slices.ContainsFunc(part.Words, func(w int) bool {
						inside, _ := in(c, part.Page, l.pages[part.Page].words[w].Box)
						return !inside
					})
				}
				if known && stray {
					again = append(again, strayed{p, c, last, p.found})
				}
			}
		}
	}
	for _, s := range again {
		l.unuse(s.para)
	}
	for _, s := range again {
		l.findWhere(s.para, s.was.Parts[0].Page, s.last, func(n int, b model.Box) bool {
			inside, ok := in(s.cell, n, b)
			return inside && ok
		})
		if s.para.found.Hits < s.was.Hits {
			s.para.found = s.was
		}
		l.use(s.para)
	}
}

// findInRows looks again for a paragraph found in words with others between them, on its page taken row by row: a
// layout may give the numbers and the titles of a table of contents one column after the other.
func (l *docxLaid) findInRows(p *docxPara) {
	if len(p.found.Parts) != 1 || l.together(p.found.Parts[0].Page, p.found.Parts[0].Words, nil) {
		return
	}
	n := p.found.Parts[0].Page
	rows := l.pages[n].inRows()
	words := make([]model.BoxText, len(rows))
	for i, w := range rows {
		words[i] = l.pages[n].words[w]
	}
	again := &docxPara{runs: p.runs, found: paging.Find([]paging.Paragraph{{Text: p.text(), Float: true}}, [][]model.BoxText{words})[0]}
	for i := range again.found.Parts {
		part := &again.found.Parts[i]
		part.Page = n
		for k, w := range part.Words {
			part.Words[k] = rows[w]
		}
	}
	l.gather(again)
	if again.found.Hits >= p.found.Hits && len(again.found.Parts) == 1 && l.together(n, again.found.Parts[0].Words, rows) {
		p.found = again.found
	}
}

// together reports whether words of a page follow one another in an order of its words, or in their own for nil, with
// nothing but lines of dots between them.
func (l *docxLaid) together(page int, words, order []int) bool {
	all := l.pages[page].words
	if order == nil {
		order = make([]int, len(all))
		for i := range order {
			order[i] = i
		}
	}
	left, begun := len(words), false
	for _, w := range order {
		switch {
		case slices.Contains(words, w):
			if left, begun = left-1, true; left == 0 {
				return true
			}
		case begun && withoutLeaders(all[w].Text) != "":
			return false
		}
	}
	return true
}

// inRows returns the page's words from the top row down, each row from the left.
func (p *docxPage) inRows() []int {
	order := make([]int, len(p.words))
	for i := range order {
		order[i] = i
	}
	middle := func(w int) float64 { return p.words[w].Box.Centre().Y }
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(middle(a), middle(b)) })
	for from := 0; from < len(order); {
		to := from + 1
		for to < len(order) && middle(order[to])-middle(order[from]) < p.words[order[from]].Box.H/2 {
			to++
		}
		slices.SortStableFunc(order[from:to], func(a, b int) int { return cmp.Compare(p.words[a].Box.X, p.words[b].Box.X) })
		from = to
	}
	return order
}

// fewPages is how far apart its neighbours may be for a paragraph found nowhere to be looked for again between them.
// A file whose words are drawn in no way that can be read has all its paragraphs found nowhere.
const fewPages = 3

// anyUsed reports whether a word a paragraph was found to be is another's already.
func (l *docxLaid) anyUsed(p *docxPara) bool {
	for _, part := range p.found.Parts {
		for _, w := range part.Words {
			if l.used[part.Page][w] {
				return true
			}
		}
	}
	return false
}

// inPageOrder returns the paragraphs whose first pages go up in the file's order, chosen to hold the most text.
func inPageOrder(flow []*docxPara, pages int) map[*docxPara]bool {
	best := make([]int, pages)     // the most characters of a choice that ends on the page or before
	ends := make([]int, pages)     // the last paragraph of that choice, or -1
	back := make([]int, len(flow)) // the one before each in the choice that ends with it
	for i := range ends {
		ends[i] = -1
	}
	for i, p := range flow {
		page := p.found.Parts[0].Page
		sum, at := best[page]+p.found.Hits, i
		back[i] = ends[page]
		for q := page; q < pages && sum > best[q]; q++ {
			best[q], ends[q] = sum, at
		}
	}
	out := map[*docxPara]bool{}
	if len(flow) > 0 {
		for i := ends[pages-1]; i >= 0; i = back[i] {
			out[flow[i]] = true
		}
	}
	return out
}

// strayRunes is the fewest characters that are taken for a piece of a paragraph when they are drawn away from the rest.
const strayRunes = 8

// gather keeps, of each part of a found paragraph, the words drawn together: a few characters found away from the
// lines of the rest, as a number is in a page's other numbers, are another text's. So is all of it when less than half
// was found.
func (l *docxLaid) gather(p *docxPara) {
	f := &p.found
	if 2*f.Hits < f.Length {
		*f = paging.Found{Length: f.Length}
		return
	}
	p.dropStrayParts()
	for i := range f.Parts {
		part := &f.Parts[i]
		words := l.pages[part.Page].words
		down := slices.Clone(part.Words)
		slices.SortStableFunc(down, func(a, b int) int { return cmp.Compare(words[a].Box.Y, words[b].Box.Y) })
		type run struct {
			words  []int
			runes  int
			bottom float64
		}
		var runs []run
		for _, w := range down {
			b := words[w].Box
			if n := len(runs); n == 0 || b.Y-runs[n-1].bottom > 2*b.H {
				runs = append(runs, run{})
			}
			r := &runs[len(runs)-1]
			r.words, r.runes, r.bottom = append(r.words, w), r.runes+utf8.RuneCountInString(withoutLeaders(words[w].Text)), math.Max(r.bottom, b.Bottom())
		}
		most := slices.MaxFunc(runs, func(a, b run) int { return cmp.Compare(a.runes, b.runes) })
		part.Words = nil
		var boxes []model.Box
		for _, r := range runs {
			if r.runes == most.runes || r.runes >= strayRunes {
				part.Words = append(part.Words, r.words...)
			}
		}
		slices.Sort(part.Words)
		for _, w := range part.Words {
			boxes = append(boxes, words[w].Box)
		}
		part.Box = model.Union(boxes)
	}
}

// dropStrayParts keeps the page with the most found, and those before and after it up to one where less than half of
// what should be drawn there was found. The text of a page dropped goes to the nearest page kept.
func (p *docxPara) dropStrayParts() {
	parts := p.found.Parts
	if len(parts) < 2 {
		return
	}
	text := p.text()
	most := 0
	for i, part := range parts {
		if part.Hits > parts[most].Hits {
			most = i
		}
	}
	// A paragraph goes on from page to page, with none left out but those its drawings and page breaks take.
	skips := len(p.anchors) + p.after - p.breaks
	holds := func(i, beside int) bool {
		apart := max(parts[i].Page-parts[beside].Page, parts[beside].Page-parts[i].Page)
		return apart <= 1+skips && 2*parts[i].Hits >= utf8.RuneCountInString(withoutLeaders(text[parts[i].Start:parts[i].End]))
	}
	first, end := most, most
	for first > 0 && holds(first-1, first) {
		first--
	}
	for end+1 < len(parts) && holds(end+1, end) {
		end++
	}
	kept := slices.Clone(parts[first : end+1])
	for i := range kept {
		if i == 0 {
			kept[i].Start = 0
		}
		if i+1 < len(kept) {
			kept[i].End = kept[i+1].Start
		} else {
			kept[i].End = len(text)
		}
	}
	p.found.Parts = kept
}

// withoutLeaders is a text for comparing, without the dots a tab may be drawn as.
func withoutLeaders(s string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(".…‥·・-_", r) {
			return -1
		}
		return r
	}, pytext.Squash(s))
}

// drawnAs returns the text of a paragraph's part as it is drawn, when all it has beyond the file's text is the dots of
// a tab; else "".
func (l *docxLaid) drawnAs(p *docxPara, part paging.Part) string {
	text := p.text()[part.Start:part.End]
	if !strings.Contains(text, "\t") || len(part.Words) == 0 {
		return ""
	}
	words := l.pages[part.Page].words
	var b strings.Builder
	for _, w := range l.pages[part.Page].inRows() {
		dots := withoutLeaders(words[w].Text) == "" && slices.ContainsFunc(part.Words, func(o int) bool {
			return math.Abs(words[w].Box.Centre().Y-words[o].Box.Centre().Y) < words[o].Box.H/2
		})
		if dots || slices.Contains(part.Words, w) {
			b.WriteString(words[w].Text)
		}
	}
	if drawn := b.String(); pytext.Squash(drawn) != pytext.Squash(text) && withoutLeaders(drawn) == withoutLeaders(text) {
		return drawn
	}
	return ""
}

// keepInside looks again, each in its own textbox of a placed drawing, for the paragraphs found to be words drawn
// outside it, which are another's, and for those not found.
func (l *docxLaid) keepInside(a *docxAnchor) {
	type inBox struct {
		para *docxPara
		box  model.Box
	}
	var again []inBox
	for _, leaf := range a.leaves {
		if leaf.shape == nil {
			continue
		}
		box := leaf.covers()
		for _, p := range leaf.paras {
			outside := slices.ContainsFunc(p.found.Parts, func(part paging.Part) bool {
				return part.Page != a.page || slices.ContainsFunc(part.Words, func(w int) bool {
					return !box.HoldsNear(l.pages[part.Page].words[w].Box.Centre(), insideSlack)
				})
			})
			if outside || len(p.found.Parts) == 0 {
				again = append(again, inBox{p, box})
				l.unuse(p)
			}
		}
	}
	for _, s := range again {
		l.findWhere(s.para, a.page, a.page, func(_ int, b model.Box) bool { return s.box.HoldsNear(b.Centre(), insideSlack) })
		l.use(s.para)
	}
}

// insideSlack is how far past a textbox's side the middle of a word of it may be drawn.
const insideSlack = 4

func (l *docxLaid) unuse(p *docxPara) {
	for _, part := range p.found.Parts {
		for _, w := range part.Words {
			delete(l.used[part.Page], w)
		}
	}
}

// use keeps the words a paragraph was found to be from being taken for another's.
func (l *docxLaid) use(p *docxPara) {
	for _, part := range p.found.Parts {
		for _, w := range part.Words {
			l.used[part.Page][w] = true
		}
	}
}

// find looks for a paragraph among the words of the pages from lo to hi that are not used.
func (l *docxLaid) find(p *docxPara, lo, hi int) {
	l.findWhere(p, lo, hi, func(int, model.Box) bool { return true })
}

// findWhere is find among the words whose boxes are to be looked at.
func (l *docxLaid) findWhere(p *docxPara, lo, hi int, look func(page int, b model.Box) bool) {
	var words [][]model.BoxText
	var from [][]int
	for n := lo; n <= hi; n++ {
		var free []model.BoxText
		var at []int
		for w, word := range l.pages[n].words {
			if !l.used[n][w] && look(n, word.Box) {
				free, at = append(free, word), append(at, w)
			}
		}
		words, from = append(words, free), append(from, at)
	}
	p.found = paging.Find([]paging.Paragraph{{Text: p.text(), Float: true}}, words)[0]
	for i := range p.found.Parts {
		part := &p.found.Parts[i]
		for k, w := range part.Words {
			part.Words[k] = from[part.Page][w]
		}
		part.Page += lo
	}
	l.gather(p)
}

// placeDrawings puts every drawing on a page: where it is found among what was drawn, else where the file and what
// was found round it tell. It also takes a place for each paragraph and table that was not found.
func (l *docxLaid) placeDrawings() error {
	paras := l.body.paras
	next := make([]*docxPara, len(paras)) // the first paragraph of the flow after each that was found
	var ahead *docxPara
	for i := len(paras) - 1; i >= 0; i-- {
		next[i] = ahead
		if p := paras[i]; !p.float && len(p.found.Parts) > 0 {
			ahead = p
		}
	}
	last := flowEnd{bottom: l.top(nil)}
	if len(paras) > 0 {
		last.bottom = l.top(paras[0].section)
	}
	empties := 0 // paragraphs of the flow since last that nothing was found of
	var row *docxRow
	var rowEnd flowEnd // the furthest that a cell of row goes
	for i, p := range paras {
		if p.holder != nil {
			continue
		}
		if p.row != row {
			if row != nil && rowEnd.after(last) {
				last, empties = rowEnd, 0
			}
			row, rowEnd = p.row, flowEnd{}
		}
		if c := p.cell; c != nil {
			if !c.table.begun {
				c.table.begun, c.table.before = true, last.page
			}
			if c.table.after = -1; next[i] != nil {
				c.table.after = next[i].found.Parts[0].Page
			}
		}
		if parts := p.found.Parts; len(parts) > 0 {
			p.spot = docxSpot{parts[0].Page, parts[0].Box}
		} else {
			p.spot = l.between(p, p.breaks, last, next[i], empties, 0)
		}
		if err := l.placeAll(p, last, next[i], empties); err != nil {
			return err
		}
		if p.float {
			continue
		}
		empties++
		if parts := p.found.Parts; len(parts) > 0 {
			end := parts[len(parts)-1]
			last, empties = flowEnd{end.Page, end.Box.Bottom(), p.after}, 0
		}
		for _, a := range p.anchors {
			if a.inline && (a.page > last.page || a.page == last.page && a.y+a.h > last.bottom) {
				last, empties = flowEnd{a.page, a.y + a.h, a.breaks}, 0
			}
		}
		if last.after(rowEnd) {
			rowEnd = last
		}
	}
	for _, t := range l.body.tables {
		l.spotTable(t)
		l.findHeaderAgain(t)
	}
	return nil
}

// headerRows returns how many rows at a table's top are drawn again on each page it goes on to.
func (t *docxTable) headerRows() int {
	n := 0
	for n < len(t.rows) && t.rows[n].header {
		n++
	}
	return n
}

// findHeaderAgain finds where a table's header rows are drawn again: nearly whole, above the rows of a later page.
func (l *docxLaid) findHeaderAgain(t *docxTable) {
	t.again = map[int]model.Box{}
	head := t.headerRows()
	if head == 0 || head == len(t.rows) {
		return
	}
	pages, _ := l.rowPages(t)
	for n := pages[0][0] + 1; n <= slices.Max(pages[len(pages)-1]); n++ {
		top := l.pages[n].h
		for _, r := range t.rows[head:] {
			for _, c := range r.cells {
				for _, p := range c.paras {
					for _, part := range p.found.Parts {
						if part.Page == n {
							top = math.Min(top, part.Box.Y)
						}
					}
				}
			}
		}
		var copies []*docxPara
		var boxes []model.Box
		hits, length := 0, 0
		for _, r := range t.rows[:head] {
			for _, c := range r.cells {
				for _, p := range c.paras {
					q := l.findHeaderCell(t, c, p, n, top)
					length += q.found.Length
					for _, part := range q.found.Parts {
						hits += part.Hits
						boxes = append(boxes, part.Box)
						copies = append(copies, q)
						l.use(q)
					}
				}
			}
		}
		if length > 0 && hits*5 >= length*4 { // a short text broken over lines between those beside it is not found
			t.again[n] = model.Union(boxes)
			continue
		}
		for _, q := range copies {
			l.unuse(q)
		}
	}
}

// findHeaderCell looks on a page for a header cell's paragraph drawn again above the rows there, whose top is given. Its
// lines have those of the cells beside it between them, so it is looked for in its column first.
func (l *docxLaid) findHeaderCell(t *docxTable, c *docxCell, p *docxPara, n int, top float64) *docxPara {
	above := func(_ int, b model.Box) bool { return b.Centre().Y < top }
	whole := &docxPara{runs: p.runs}
	l.findWhere(whole, n, n, above)
	in, ok := l.columnOn(t, c, n)
	if !ok {
		return whole
	}
	column := &docxPara{runs: p.runs}
	l.findWhere(column, n, n, func(n int, b model.Box) bool { return above(n, b) && in(b) })
	if column.found.Hits < whole.found.Hits { // the layout may have drawn the columns wider than the file says
		return whole
	}
	return column
}

// top is where a page's text begins, an inch down when the file does not say.
func (l *docxLaid) top(s *docxSection) float64 {
	if s == nil {
		return 96
	}
	return s.top
}

func (l *docxLaid) sides(page int, s *docxSection) (left, right, bottom float64) {
	if s == nil {
		s = &docxSection{right: 96, bottom: 96, left: 96}
	}
	return s.left, l.pages[page].w - s.right, l.pages[page].h - s.bottom
}

// between takes a place for a paragraph nothing was found of, or a drawing h high in its line: after what was found
// before it and before what was found after it.
func (l *docxLaid) between(p *docxPara, breaks int, last flowEnd, next *docxPara, empties int, h float64) docxSpot {
	end := len(l.pages) - 1
	if next != nil {
		end = max(next.found.Parts[0].Page, last.page)
	}
	s := docxSpot{page: last.page}
	y := last.bottom + float64(empties)*lineHeight
	if breaks > last.breaks {
		s.page, y = min(last.page+breaks-last.breaks, end), l.top(p.section)+float64(empties)*lineHeight
	}
	left, right, bottom := l.sides(s.page, p.section)
	if next != nil && next.found.Parts[0].Page == s.page {
		to := next.found.Parts[0].Box.Y
		y = math.Max(math.Min(y, (y+to-h)/2), 0) // a drawing fills the room between the two
	} else if y+math.Max(h, lineHeight) > bottom && s.page < end {
		s.page++
		y = l.top(p.section)
	}
	if c := p.cell; c != nil {
		if x, ok := l.tableLeft(c.table, s.page); ok && c.col+c.span < len(c.table.cols) {
			left, right = x+c.table.cols[c.col]+cellPad, x+c.table.cols[c.col+c.span]-cellPad
		}
	}
	s.box = model.Box{X: left, Y: y, W: math.Max(right-left, 1), H: math.Max(h, lineHeight)}
	return s
}

// placeAll places the drawings of one paragraph. One found among what was drawn tells where the others are, since
// the file puts them all from the same paragraph.
func (l *docxLaid) placeAll(p *docxPara, last flowEnd, next *docxPara, empties int) error {
	if len(p.anchors) == 0 {
		return nil
	}
	lo, hi := last.page, len(l.pages)-1
	if next != nil {
		hi = max(next.found.Parts[0].Page, lo)
	}
	if p.holder != nil {
		hi = lo
	}
	if parts := p.found.Parts; len(parts) > 0 {
		lo, hi = parts[0].Page, parts[len(parts)-1].Page
	}
	// A floating drawing may lie past what comes after its paragraph, and its picture on the next page.
	for _, a := range p.anchors {
		for _, leaf := range a.leaves {
			if leaf.raster && !a.seen && a.half == nil {
				if err := l.findPicture(a, leaf, lo, min(hi+1, len(l.pages)-1)); err != nil {
					return err
				}
			}
		}
		if !a.seen {
			l.findTexts(a, lo, min(hi+1, len(l.pages)-1))
		}
	}
	var told *docxAnchor
	for _, a := range p.anchors {
		if a.seen && !a.inline {
			told = a
			break
		}
	}
	for _, a := range p.anchors {
		if !a.seen {
			l.guess(a, told, last, next, empties)
			if h := a.half; h != nil && !math.IsNaN(h[0]) {
				a.x = h[0]
			} else if h != nil && !math.IsNaN(h[1]) {
				a.y = h[1]
			}
		}
		for _, leaf := range a.leaves {
			leaf.move(a.x, a.y)
		}
		if a.seen {
			l.keepInside(a)
		}
		for _, leaf := range a.leaves {
			if err := l.placeHeld(a, leaf); err != nil {
				return err
			}
		}
		if a.inline {
			last, empties = flowEnd{a.page, a.y + a.h, a.breaks}, 0
		}
	}
	return nil
}

// placeHeld places the drawings in the text of a textbox that is placed: on its page, where their paragraph is.
func (l *docxLaid) placeHeld(a *docxAnchor, leaf *docxLeaf) error {
	for _, p := range leaf.paras {
		p.spot = docxSpot{a.page, leaf.shape.Box}
		if parts := p.found.Parts; len(parts) > 0 {
			p.spot = docxSpot{parts[0].Page, parts[0].Box}
		}
		if err := l.placeAll(p, flowEnd{page: a.page}, nil, 0); err != nil {
			return err
		}
	}
	return nil
}

// findPicture places a drawing by the first picture drawn on the pages from lo to hi that is as large as the file's,
// or else has its proportions.
func (l *docxLaid) findPicture(a *docxAnchor, leaf *docxLeaf, lo, hi int) error {
	box := leaf.covers()
	if box.W <= 0 || box.H <= 0 || leaf.crop[0]+leaf.crop[2] >= 1 || leaf.crop[1]+leaf.crop[3] >= 1 {
		return nil
	}
	for _, fits := range []func(page, d model.Box) (model.Box, bool){leaf.asLarge, leaf.alike} {
		for n := lo; n <= hi; n++ {
			drawn, err := l.pictures(n)
			if err != nil {
				return err
			}
			for k, d := range drawn {
				if l.taken[n][k] {
					continue
				}
				at, ok := fits(model.Box{W: l.pages[n].w, H: l.pages[n].h}, d)
				if !ok {
					continue
				}
				if l.taken[n] == nil {
					l.taken[n] = map[int]bool{}
				}
				l.taken[n][k] = true
				scale := at.W / box.W
				a.page = n
				a.x, a.y = at.X-box.X*scale, at.Y-box.Y*scale
				if a.seen = !math.IsNaN(a.x + a.y); !a.seen {
					a.half = &[2]float64{a.x, a.y}
				}
				if len(a.leaves) == 1 && leaf.shape.Turned == nil {
					leaf.shape.Box.W, leaf.shape.Box.H, a.w, a.h = at.W, at.H, at.W, at.H
				}
				return nil
			}
		}
	}
	return nil
}

// covers is the box a picture covers in its drawing, turned as it is drawn.
func (l *docxLeaf) covers() model.Box {
	if l.shape.Turned != nil {
		return *l.shape.Turned
	}
	return l.shape.Box
}

// asLarge reports whether a drawn picture is as large as the file's, and where the file's then is. A layout gives a
// cropped picture as it is before the crop, and either cut to the page, so a side on the page's edge tells nothing: where
// it starts is NaN, one way or the other, when both sides are on the edge.
func (l *docxLeaf) asLarge(page, d model.Box) (model.Box, bool) {
	box, c := l.covers(), l.crop
	w, h := box.W/(1-c[0]-c[2]), box.H/(1-c[1]-c[3])
	x, okX := alongside(d.X, d.Right(), page.W, w)
	y, okY := alongside(d.Y, d.Bottom(), page.H, h)
	if okX && okY {
		return model.Box{X: x + c[0]*w, Y: y + c[1]*h, W: box.W, H: box.H}, true
	}
	return model.Box{}, false
}

// alongside returns where a picture size long starts, of which from to to is what lies on a page that long, and
// whether it can be so.
func alongside(from, to, page, size float64) (float64, bool) {
	const off = 2
	cutFrom, cutTo := from < off, to > page-off
	switch {
	case !cutFrom && !cutTo:
		return from, math.Abs(to-from-size) <= math.Max(size*0.02, off)
	case !cutFrom:
		return from, from+size >= to-off
	case !cutTo:
		return to - size, to-size <= from+off
	}
	return math.NaN(), size >= to-from-off
}

// alike reports whether a drawn picture has the proportions of the file's, drawn smaller.
func (l *docxLeaf) alike(_, d model.Box) (model.Box, bool) {
	box, c := l.covers(), l.crop
	w, h := box.W/(1-c[0]-c[2]), box.H/(1-c[1]-c[3])
	if d.W > w || math.Abs(d.W/d.H*h-w) > 0.03*w {
		return model.Box{}, false
	}
	return model.Box{X: d.X + c[0]*d.W, Y: d.Y + c[1]*d.H, W: box.W * d.W / w, H: box.H * d.H / h}, true
}

// findTexts looks for the text of a drawing's textboxes on the pages from lo to hi, among the words no paragraph was
// found to be, and places the drawing where most of them tell.
func (l *docxLaid) findTexts(a *docxAnchor, lo, hi int) {
	type told struct {
		page int
		x, y float64
	}
	var all []told
	for _, leaf := range a.leaves {
		var boxes []model.Box
		page := -1
		for _, p := range leaf.paras {
			l.find(p, lo, hi)
			l.use(p)
			for _, part := range p.found.Parts {
				if page < 0 {
					page = part.Page
				}
				if part.Page == page {
					boxes = append(boxes, part.Box)
				}
			}
		}
		if page >= 0 {
			x, y := leaf.corner(model.Union(boxes))
			all = append(all, told{page, x, y})
		}
	}
	if len(all) == 0 {
		return
	}
	middle := func(of func(told) float64) float64 {
		var vs []float64
		for _, t := range all {
			if t.page == all[len(all)/2].page {
				vs = append(vs, of(t))
			}
		}
		slices.Sort(vs)
		return vs[len(vs)/2]
	}
	slices.SortStableFunc(all, func(p, q told) int { return p.page - q.page })
	a.page, a.seen = all[len(all)/2].page, true
	a.x, a.y = middle(func(t told) float64 { return t.x }), middle(func(t told) float64 { return t.y })
}

// corner returns where the drawing's top left is, when the words of a textbox of it are drawn in the box given.
func (l *docxLeaf) corner(words model.Box) (x, y float64) {
	box := l.shape.Box
	switch l.paras[0].align {
	case "center":
		x = words.Centre().X - box.W/2
	case "right", "end":
		x = words.Right() + l.inset[2] - box.W
	default:
		x = words.X - l.inset[0]
	}
	switch l.stands {
	case "ctr":
		y = words.Centre().Y - box.H/2
	case "b":
		y = words.Bottom() + l.inset[3] - box.H
	default:
		y = words.Y - l.inset[1]
	}
	return x - box.X, y - box.Y
}

// guess places a drawing nothing was found of, from what the file says. told is a drawing of the same paragraph that
// was found, or nil.
func (l *docxLaid) guess(a, told *docxAnchor, last flowEnd, next *docxPara, empties int) {
	p := a.para
	host := p.spot
	if !a.inline && a.breaks > p.breaks && len(p.found.Parts) == 0 && p.holder == nil {
		host = l.between(p, a.breaks, last, next, empties, 0)
	}
	if a.inline {
		if len(p.found.Parts) == 0 && p.holder == nil {
			host = l.between(p, a.breaks, last, next, empties, a.h)
		}
		if a.half == nil {
			a.page = host.page
		}
		a.x, a.y = host.box.X, host.box.Y
		switch room := host.box.W - a.w; {
		case len(p.found.Parts) > 0: // beside the words of its line
		case p.align == "center":
			a.x += room / 2
		case p.align == "right" || p.align == "end":
			a.x += room
		}
		return
	}
	switch {
	case a.half != nil:
	case told != nil:
		a.page = told.page
	default:
		a.page = host.page
	}
	w, h := l.pages[a.page].w, l.pages[a.page].h
	left, right, bottom := l.sides(a.page, p.section)
	top := l.top(p.section)
	if p.cell != nil && a.across.from == "column" {
		left, right = host.box.X, host.box.Right()
	}
	across := map[string][2]float64{"page": {0, w}, "leftMargin": {0, left}, "rightMargin": {right, w}}
	down := map[string][2]float64{"page": {0, h}, "margin": {top, bottom}, "topMargin": {0, top}, "bottomMargin": {bottom, h}}
	span, ok := across[a.across.from]
	if !ok {
		span = [2]float64{left, right}
	}
	a.x = a.across.at(span, a.w)
	if span, ok = down[a.down.from]; !ok {
		span = [2]float64{host.box.Y, host.box.Y}
	}
	a.y = a.down.at(span, a.h)
	if told != nil && told.across.from == a.across.from && told.across.align+a.across.align == "" {
		a.x = told.x - told.across.offset + a.across.offset
	}
	if told != nil && told.down.from == a.down.from && told.down.align+a.down.align == "" {
		a.y = told.y - told.down.offset + a.down.offset
	}
	// A drawing that would run off the page's end is moved up onto it.
	a.x, a.y = math.Max(math.Min(a.x, w-a.w), 0), math.Max(math.Min(a.y, h-a.h), 0)
}

// at returns where a drawing of the size begins in the span it is put from.
func (p docxPlace) at(span [2]float64, size float64) float64 {
	switch p.align {
	case "center":
		return (span[0] + span[1] - size) / 2
	case "right", "bottom", "outside":
		return span[1] - size
	}
	if p.percent {
		return span[0] + p.offset*(span[1]-span[0])
	}
	return span[0] + p.offset
}

// spotTable takes a place for a table, for when none of its words are found on any page: that of its first paragraph,
// as high as its rows.
func (l *docxLaid) spotTable(t *docxTable) {
	h := 0.0
	var first *docxPara
	for _, r := range t.rows {
		h += math.Max(r.height, lineHeight)
		for _, c := range r.cells {
			for _, p := range c.paras {
				if first == nil {
					first = p
				}
			}
		}
	}
	if first == nil { // the file gives no cell a paragraph, though each must have one
		t.spot.page = -1
		return
	}
	left, _, _ := l.sides(first.spot.page, first.section)
	t.spot = docxSpot{first.spot.page, model.Box{X: left, Y: first.spot.box.Y, W: t.cols[len(t.cols)-1], H: h}}
}

// addMargins adds the header and footer drawn on a page: their texts as what other pages share, and the page number.
func (l *docxLaid) addMargins(pg *model.Page, n int) error {
	page, used := l.pages[n], l.used[n]
	first, end := page.h/4, page.h*3/4
	for _, p := range l.body.paras {
		for _, part := range p.found.Parts {
			if part.Page == n {
				first, end = math.Min(first, part.Box.Y), math.Max(end, part.Box.Bottom())
			}
		}
	}
	for _, foot := range []bool{false, true} {
		var free []int
		for w, word := range page.words {
			y := word.Box.Centre().Y
			if !used[w] && (!foot && y < first || foot && y > end) {
				free = append(free, w)
			}
		}
		for _, m := range l.margins {
			if m.foot != foot {
				continue
			}
			whole, number := m.in(page.words, free)
			if len(whole) == 0 {
				continue
			}
			var rest []int
			var texts []string
			var boxes, numbers []model.Box
			for _, w := range free {
				if !slices.Contains(whole, w) {
					rest = append(rest, w)
				}
			}
			for _, w := range whole {
				texts, boxes = append(texts, page.words[w].Text), append(boxes, page.words[w].Box)
			}
			for _, w := range number {
				numbers = append(numbers, page.words[w].Box)
			}
			free = rest
			box := model.Union(boxes)
			pg.Backdrop = append(pg.Backdrop, box)
			pg.BackdropTexts = append(pg.BackdropTexts, model.BoxText{Box: box, Text: strings.Join(texts, " ")})
			switch {
			case len(numbers) == 0:
			case m.lettered:
				pg.PageNumberBoxes = append(pg.PageNumberBoxes, model.Union(numbers))
			default: // 「- 3 -」 and 「3 / 20」 are the page number as a whole
				pg.PageNumberBoxes = append(pg.PageNumberBoxes, box)
			}
		}
	}
	if !l.logo {
		return nil
	}
	drawn, err := l.pictures(n)
	for k, d := range drawn {
		if y := d.Centre().Y; !l.taken[n][k] && (y < first || y > end) {
			pg.Backdrop = append(pg.Backdrop, d)
		}
	}
	return err
}
