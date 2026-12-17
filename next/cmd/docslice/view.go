package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/marromugi/docslice/internal/canvas"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/sheetfacts"
	"github.com/marromugi/docslice/internal/slidefacts"
)

const cols = 12

// view is a page with a number on every shape and line, and the range looked at.
type view struct {
	page    *model.Page
	shapes  []model.Shape // shape k is numbered k+1, down the page and then across
	number  map[string]int
	span    *model.Span
	box     *model.Box
	where   string
	without map[string]bool // the shapes and lines an HTML leaves out, by their names on the page (s3, L1)
	blank   []model.Span    // the cells whose texts it leaves out
	less    string          // both, as they were asked for
	boxed   bool            // each box that rules close is written as one cell
}

func newView(p *model.Page) *view {
	v := &view{page: p, shapes: append([]model.Shape(nil), p.Shapes...), number: map[string]int{}}
	sort.SliceStable(v.shapes, func(i, j int) bool {
		a, b := v.shapes[i].Box, v.shapes[j].Box
		if c := p.Cells; c != nil && foldedAway(c, a) != foldedAway(c, b) { // last, so that --hidden leaves the others their numbers
			return foldedAway(c, b)
		}
		return a.Y < b.Y || a.Y == b.Y && a.X < b.X
	})
	for i, s := range v.shapes {
		v.number[s.ID] = i + 1
	}
	return v
}

func (v *view) narrow(where string) error {
	v.where = where
	if v.page.Cells != nil {
		s, err := sheetfacts.CellRange(where)
		if err != nil {
			return err
		}
		b := v.page.Cells.Box(s)
		v.span, v.box = &s, &b
		return nil
	}
	b, err := slidefacts.Range(v.page, where, cols)
	if err != nil {
		return err
	}
	v.box = &b
	return nil
}

// holding looks at the rectangle that holds the shapes named (s14,s16), and reports whether that is what was named.
func (v *view) holding(names string) bool {
	var all *model.Box
	for _, name := range strings.Split(names, ",") {
		name = pageFirst.ReplaceAllString(strings.TrimSpace(name), "")
		found := false
		for i, s := range v.shapes {
			if name != shapeID(i) {
				continue
			}
			b := s.Box
			if s.Turned != nil {
				b = *s.Turned
			}
			if found = true; all != nil {
				x, y := math.Min(all.X, b.X), math.Min(all.Y, b.Y)
				b = model.Box{X: x, Y: y, W: math.Max(all.Right(), b.Right()) - x, H: math.Max(all.Bottom(), b.Bottom()) - y}
			}
			all = &b
		}
		if !found {
			return false
		}
	}
	v.box = all
	return true
}

func (v *view) in(b model.Box) bool {
	if v.box == nil {
		return true
	}
	b.W, b.H = math.Max(b.W, 1), math.Max(b.H, 1)
	return v.box.Meets(b)
}

// holds reports whether cells are in the range looked at, by their rows and columns: a hidden one has no size to go by.
func (v *view) holds(e model.Span) bool {
	if v.span == nil {
		return v.in(v.page.Cells.Box(e))
	}
	s := *v.span
	return s.R1 <= e.R2 && e.R1 <= s.R2 && s.C1 <= e.C2 && e.C1 <= s.C2
}

// at names where a box lies: cells of a sheet, squares of a slide.
func (v *view) at(b model.Box) string {
	if c := v.page.Cells; c != nil {
		cell := func(x float64, edges []float64) int {
			return max(0, min(len(edges)-2, sort.Search(len(edges), func(i int) bool { return edges[i] > x })-1))
		}
		return sheetfacts.RangeName(model.Span{R1: cell(b.Y+1, c.Ys), C1: cell(b.X+1, c.Xs), R2: cell(b.Y+b.H-1, c.Ys), C2: cell(b.X+b.W-1, c.Xs)})
	}
	size := v.page.Width / cols
	sq := func(x float64, top int) int { return max(0, min(top-1, int(x/size))) }
	rows := slidefacts.Rows(v.page, cols)
	s := model.Span{R1: sq(b.Y, rows), C1: sq(b.X, cols), R2: sq(b.Y+b.H-0.01, rows), C2: sq(b.X+b.W-0.01, cols)}
	return sheetfacts.RangeName(s)
}

func flat(s string) string {
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool { return r == '\n' || r == '\v' || r == '\r' }), "⏎")
}

func (v *view) name(n int) string {
	s := v.shapes[n-1]
	text := s.Text
	if strings.TrimSpace(text) == "" && s.Group != "" { // a drawing of several shapes: its text is often on another of its group
		for _, o := range v.shapes {
			if o.Group == s.Group && strings.TrimSpace(o.Text) != "" {
				text = o.Text
				break
			}
		}
	}
	if strings.TrimSpace(text) == "" {
		return strconv.Itoa(n)
	}
	t := []rune(flat(text))
	if len(t) > 12 {
		t = append(t[:12], '…')
	}
	return fmt.Sprintf("%d「%s」", n, string(t))
}

func gap(b model.Box, p model.Point) float64 {
	dx := math.Max(0, math.Max(b.X-p.X, p.X-b.Right()))
	dy := math.Max(0, math.Max(b.Y-p.Y, p.Y-b.Bottom()))
	return math.Hypot(dx, dy)
}

// slideTable writes a table of a slide as HTML, with the merged cells of the file.
func slideTable(t model.Table) string {
	var b strings.Builder
	b.WriteString("<table>\n")
	for i, r := range t.Rows {
		b.WriteString("<tr>")
		for j, said := range r {
			attrs := ""
			if t.Looks != nil {
				k := t.Looks[i][j]
				if k.Covered {
					continue
				}
				if k.Cols > 1 {
					attrs += fmt.Sprintf(` colspan="%d"`, k.Cols)
				}
				if k.Rows > 1 {
					attrs += fmt.Sprintf(` rowspan="%d"`, k.Rows)
				}
				attrs += lookAttrs(*k)
			}
			b.WriteString("<td" + attrs + ">" + esc(said) + "</td>")
		}
		b.WriteString("</tr>\n")
	}
	return b.String() + "</table>"
}

// running is the text of a document that no shape or table holds, down the page.
func running(p *model.Page) (out []model.Paragraph) {
	for _, q := range p.Paragraphs {
		if q.Owner == "" && strings.TrimSpace(q.Text) != "" {
			out = append(out, q)
		}
	}
	return out
}

const textLegend = "## 本文\nat は RANGE に書ける番地。style はファイルが段落に付けた様式の名前、level はその段の深さで、記録がある時だけ付く。label は、箇条書きの番号や印として、ページでその段落の前に描かれている文字。"

// paragraph writes a paragraph of the running text with what the file records of it.
func (v *view) paragraph(q model.Paragraph) string {
	attrs := attr("label", q.Label) + attr("style", q.Style)
	if q.Level > 0 {
		attrs += fmt.Sprintf(` level="%d"`, q.Level)
	}
	if q.Guessed {
		attrs += ` at-found="no"`
	}
	return fmt.Sprintf(`<p at="%s"%s>%s</p>`, v.at(q.Frame), attrs, esc(q.Text))
}

func (v *view) inspect() string {
	p := v.page
	texts := 0
	var body []string
	var said []string
	for _, q := range running(p) {
		if v.in(q.Frame) {
			said = append(said, v.paragraph(q))
		}
	}
	if len(said) > 0 {
		texts += len(said)
		body = append(append(body, textLegend), said...)
	}
	if p.Cells != nil {
		texts += p.Cells.Text.Len()
		body = append(body, v.table()...)
	}
	for _, t := range p.Tables {
		if v.in(t.Box) {
			texts += len(t.Rows)
			body = append(body, fmt.Sprintf("## 表 %s（%d 行。fill は塗り、color は文字の色で、セル自身に記録がある時だけ付く。黒は書かない）", v.at(t.Box), len(t.Rows)), slideTable(t))
		}
	}
	if len(p.Shapes)+len(p.Lines) > 0 {
		body = append(body, shapeLegend, strings.TrimRight(v.markup(), "\n"))
	}
	if len(p.BackdropTexts)+len(p.Backdrop) > 0 {
		body = append(body, "## レイアウト（ほかのページと共通のもの。番号は無い）")
		for _, b := range p.Backdrop {
			if v.in(b) {
				body = append(body, fmt.Sprintf("%s 描かれたもの x=%.0f y=%.0f w=%.0f h=%.0f", v.at(b), math.Round(b.X)+0, math.Round(b.Y)+0, b.W, b.H))
			}
		}
		for _, t := range p.BackdropTexts {
			if v.in(t.Box) {
				body = append(body, fmt.Sprintf("%s 文字 x=%.0f y=%.0f w=%.0f h=%.0f %s", v.at(t.Box), t.Box.X, t.Box.Y, t.Box.W, t.Box.H, flat(t.Text)))
			}
		}
	}
	head := fmt.Sprintf("# p%d %s %s\n本文とセルと表の文字 %d、図形 %d、線 %d。<b> <u> <sup> <sub> ~~ は文字飾り（Word の変更履歴で消された文字も ~~）、⏎ と <br> は元の改行", p.Number, p.Name, v.where, texts, len(p.Shapes), len(p.Lines))
	return head + "\n" + strings.Join(body, "\n") + "\n"
}

var (
	violet = canvas.Color{162, 28, 175}
	red    = canvas.Color{220, 38, 38}
)

func (v *view) screenshot(pic *canvas.Canvas, ids, grid bool) *canvas.Canvas {
	white := canvas.White
	if ids {
		pic = pic.Copy()
		for i, s := range v.shapes {
			if v.in(s.Box) {
				pic.Frame(s.Box, violet, 1, false)
				pic.Text(s.Box.X+1, s.Box.Y+1, strconv.Itoa(i+1), violet, 1.5, &white)
			}
		}
		for i, ln := range v.page.Lines {
			if !v.in(ln.Box) {
				continue
			}
			m := ln.Box.Centre()
			if n := len(ln.Path); n > 1 {
				a, b := ln.Path[(n-1)/2], ln.Path[(n-1)/2+1]
				m = model.Point{X: (a.X + b.X) / 2, Y: (a.Y + b.Y) / 2}
			}
			pic.Text(m.X-6, m.Y-5, "L"+strconv.Itoa(i+1), red, 1.5, &white)
		}
	}
	if c := v.page.Cells; c != nil && grid {
		s := model.Span{R2: len(c.Ys) - 2, C2: len(c.Xs) - 2}
		if v.span != nil {
			s = *v.span
		}
		return must(sheetfacts.Piece(pic, c, s))
	}
	if grid {
		pic = slidefacts.Pictures(pic, v.page.Width, v.page.Height, cols)[0].Canvas
	}
	if v.box != nil {
		return pic.Crop(v.box.Grow(4))
	}
	return pic
}

func outline(p *model.Page, hidden bool) string {
	texts := 0
	var first []string
	take := func(t string) {
		if t = strings.TrimSpace(flat(t)); t != "" {
			texts++
			if len(first) < 4 {
				r := []rune(t)
				first = append(first, string(r[:min(24, len(r))]))
			}
		}
	}
	size := ""
	if c := p.Cells; c != nil {
		for _, k := range c.Text.Keys() {
			t, _ := c.Text.Get(k)
			take(t)
		}
		size = fmt.Sprintf(" %d行×%d列", c.Used.Row, c.Used.Col)
	}
	for _, q := range running(p) {
		take(q.Text)
	}
	pictures := 0
	for _, s := range newView(p).shapes {
		take(s.Text)
		if s.Kind == model.KindPicture {
			pictures++
		}
	}
	mark := ""
	if hidden {
		mark = "（非表示）"
	}
	apart := ""
	if said := unseen(p.Cells); said != "" {
		apart = "\n   隠れた所（文書に入れない）: " + said
	}
	return fmt.Sprintf("p%d %s%s%s 文字 %d、表 %d、図形 %d、画像 %d、線 %d | %s%s", p.Number, p.Name, mark, size, texts, len(p.Tables), len(p.Shapes)-pictures, pictures, len(p.Lines), strings.Join(first, " / "), apart)
}

func find(p *model.Page, word string) {
	v := newView(p)
	bare := func(s string) string { return strings.Join(strings.Fields(s), "") }
	has := func(s string) bool { return strings.Contains(bare(s), bare(word)) }
	if c := p.Cells; c != nil {
		for _, k := range c.Text.Keys() {
			if t, _ := c.Text.Get(k); has(t) {
				fmt.Printf("p%d %s %s\n", p.Number, sheetfacts.RangeName(c.Extent(k)), flat(t))
			}
		}
	}
	for _, q := range running(p) {
		if has(q.Text) {
			fmt.Printf("p%d %s 「%s」\n", p.Number, v.at(q.Frame), flat(q.Text))
		}
	}
	for i, s := range v.shapes {
		if has(s.Text) {
			fmt.Printf("p%d %s 図形 %d 「%s」\n", p.Number, v.at(s.Box), i+1, flat(s.Text))
		}
		for _, t := range s.Plot.Texts() {
			if has(t) {
				fmt.Printf("p%d %s グラフ %d 「%s」\n", p.Number, v.at(s.Box), i+1, flat(t))
			}
		}
	}
	for _, t := range p.Tables {
		for r, row := range t.Rows {
			if has(strings.Join(row, " ")) {
				fmt.Printf("p%d 表 %s の %d 行目 %s\n", p.Number, v.at(t.Box), r+1, flat(strings.Join(row, " | ")))
			}
		}
	}
}
