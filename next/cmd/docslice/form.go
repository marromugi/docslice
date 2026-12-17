package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/sheetfacts"
)

// td is one cell of the table a sheet is written as: a cell of the file, or several with nothing in or between them.
type td struct {
	at         model.Span
	cols, rows int
	text       string
	own        bool // a cell with a text, or a merged one
	sides      [4]string
	look       model.Look
}

// area is the range looked at, grown to hold every merged cell it cuts; the cells in use when there is none.
func (v *view) area() model.Span {
	c := v.page.Cells
	s := model.Span{R2: c.Used.Row - 1, C2: c.Used.Col - 1}
	if v.span == nil {
		return s
	}
	s = model.Span{R1: min(v.span.R1, s.R2), C1: min(v.span.C1, s.C2), R2: min(v.span.R2, s.R2), C2: min(v.span.C2, s.C2)}
	for grown := true; grown; {
		grown = false
		for _, a := range c.Merged.Keys() {
			e := c.Extent(a)
			if e.R1 > s.R2 || e.R2 < s.R1 || e.C1 > s.C2 || e.C2 < s.C1 {
				continue
			}
			o := model.Span{R1: min(s.R1, e.R1), C1: min(s.C1, e.C1), R2: max(s.R2, min(e.R2, c.Used.Row-1)), C2: max(s.C2, min(e.C2, c.Used.Col-1))}
			if o != s {
				s, grown = o, true
			}
		}
	}
	return s
}

// boxes are the rectangles of the range that rules close on every side with none inside, of more than one cell.
func (v *view) boxes() []model.Span {
	c, all := v.page.Cells, v.area()
	around := func(r, k int) [4]string { return sides(c, model.Span{R1: r, C1: k, R2: r, C2: k}) }
	parted := func(a, b model.Cell) bool { // b is right of a, or below it
		if c.Extent(a) == c.Extent(b) {
			return false
		}
		if a.Row == b.Row {
			return around(a.Row, a.Col)[1] != "" || around(b.Row, b.Col)[0] != ""
		}
		return around(a.Row, a.Col)[3] != "" || around(b.Row, b.Col)[2] != ""
	}
	seen := map[model.Cell]bool{}
	var out []model.Span
	for r := all.R1; r <= all.R2; r++ {
		for k := all.C1; k <= all.C2; k++ {
			first := model.Cell{Row: r, Col: k}
			if seen[first] {
				continue
			}
			seen[first] = true
			e, reached := model.Span{R1: r, C1: k, R2: r, C2: k}, []model.Cell{first}
			for i := 0; i < len(reached); i++ {
				at := reached[i]
				e = model.Span{R1: min(e.R1, at.Row), C1: min(e.C1, at.Col), R2: max(e.R2, at.Row), C2: max(e.C2, at.Col)}
				for _, d := range []model.Cell{{Row: 0, Col: 1}, {Row: 1, Col: 0}, {Row: 0, Col: -1}, {Row: -1, Col: 0}} {
					to := model.Cell{Row: at.Row + d.Row, Col: at.Col + d.Col}
					if to.Row < all.R1 || to.Row > all.R2 || to.Col < all.C1 || to.Col > all.C2 || seen[to] {
						continue
					}
					if a, b := at, to; d.Row+d.Col > 0 && parted(a, b) || d.Row+d.Col < 0 && parted(b, a) {
						continue
					}
					seen[to] = true
					reached = append(reached, to)
				}
			}
			closed := len(reached) > 1 && len(reached) == (e.R2-e.R1+1)*(e.C2-e.C1+1)
			for _, at := range reached {
				s := around(at.Row, at.Col)
				closed = closed && (at.Col > e.C1 || s[0] != "") && (at.Col < e.C2 || s[1] != "") && (at.Row > e.R1 || s[2] != "") && (at.Row < e.R2 || s[3] != "")
			}
			if closed {
				out = append(out, e)
			}
		}
	}
	return out
}

// said are the texts of a box in the order they are read, those of a row set apart by a space.
func (v *view) said(e model.Span) string {
	var rows []string
	for r := e.R1; r <= e.R2; r++ {
		var row []string
		for k := e.C1; k <= e.C2; k++ {
			if t := v.cellText(model.Cell{Row: r, Col: k}); strings.TrimSpace(t) != "" {
				row = append(row, t)
			}
		}
		if len(row) > 0 {
			rows = append(rows, strings.Join(row, "　"))
		}
	}
	return strings.Join(rows, "\n")
}

// joined names the boxes that bring texts of several cells into one, which the rows and columns beside them may tell apart.
func (v *view) joined() string {
	var out []string
	for _, e := range v.boxes() {
		texts := 0
		for r := e.R1; r <= e.R2; r++ {
			for k := e.C1; k <= e.C2; k++ {
				if t := v.cellText(model.Cell{Row: r, Col: k}); strings.TrimSpace(t) != "" {
					texts++
				}
			}
		}
		if texts > 1 {
			out = append(out, sheetfacts.RangeName(e))
		}
	}
	if out == nil {
		return ""
	}
	return "。別々のセルの文字を 1 つにまとめた枠: " + strings.Join(out, ", ")
}

// mark is how a document names the range looked at.
func (v *view) mark() string {
	if v.span != nil && v.page.Cells != nil {
		return fmt.Sprintf("p%d %s", v.page.Number, sheetfacts.RangeName(v.area()))
	}
	return strings.TrimSpace(fmt.Sprintf("p%d %s", v.page.Number, v.where))
}

// grid lays a sheet out as rows of an HTML table, with the merged cells of the file. Rows and columns where nothing starts or ends are folded into their neighbours.
func (v *view) grid() (out [][]td, rows, cols []int) {
	c, all := v.page.Cells, v.area()
	owner := map[model.Cell]int{}
	var kept []model.Span
	keep := func(e model.Span) {
		kept = append(kept, e)
		for i := e.R1; i <= e.R2; i++ {
			for j := e.C1; j <= e.C2; j++ {
				owner[model.Cell{Row: i, Col: j}] = len(kept)
			}
		}
	}
	boxed := 0
	if v.boxed {
		for _, e := range v.boxes() {
			keep(e)
		}
		boxed = len(kept)
	}
	for r := all.R1; r <= all.R2; r++ {
		for k := all.C1; k <= all.C2; k++ {
			e := c.Extent(model.Cell{Row: r, Col: k})
			if owner[model.Cell{Row: r, Col: k}] != 0 || e.First() != (model.Cell{Row: r, Col: k}) || e.Single() && !c.Text.Has(e.First()) {
				continue
			}
			e.R2, e.C2 = min(e.R2, c.Used.Row-1), min(e.C2, c.Used.Col-1) // a merged cell may run past the cells in use
			keep(e)
		}
	}
	around := func(r, k int) [4]string { return sides(c, model.Span{R1: r, C1: k, R2: r, C2: k}) }
	fill := func(r, k int) string { l, _ := c.Looks.Get(model.Cell{Row: r, Col: k}); return l.Fill }
	rowCut, colCut := map[int]bool{all.R1: true, all.R2 + 1: true}, map[int]bool{all.C1: true, all.C2 + 1: true}
	for _, e := range kept {
		rowCut[e.R1], rowCut[e.R2+1], colCut[e.C1], colCut[e.C2+1] = true, true, true, true
	}
	for r := all.R1; r <= all.R2; r++ {
		for k := all.C1; k <= all.C2; k++ {
			if owner[model.Cell{Row: r, Col: k}] != 0 {
				continue
			}
			s := around(r, k)
			colCut[k], colCut[k+1] = colCut[k] || s[0] != "", colCut[k+1] || s[1] != ""
			rowCut[r], rowCut[r+1] = rowCut[r] || s[2] != "", rowCut[r+1] || s[3] != ""
			if k > all.C1 && owner[model.Cell{Row: r, Col: k - 1}] == 0 {
				b := around(r, k-1)
				colCut[k] = colCut[k] || b[2] != s[2] || b[3] != s[3] || fill(r, k-1) != fill(r, k)
			}
			if r > all.R1 && owner[model.Cell{Row: r - 1, Col: k}] == 0 {
				rowCut[r] = rowCut[r] || fill(r-1, k) != fill(r, k)
			}
		}
	}
	sorted := func(m map[int]bool) []int {
		var out []int
		for k, cut := range m {
			if cut {
				out = append(out, k)
			}
		}
		sort.Ints(out)
		return out
	}
	rows, cols = sorted(rowCut), sorted(colCut)
	ri, ci := map[int]int{}, map[int]int{}
	for i, r := range rows {
		ri[r] = i
	}
	for i, k := range cols {
		ci[k] = i
	}
	for i := 0; i+1 < len(rows); i++ {
		r := rows[i]
		var row []td
		for j := 0; j+1 < len(cols); {
			k := cols[j]
			if n := owner[model.Cell{Row: r, Col: k}]; n != 0 {
				e := kept[n-1]
				if e.R1 == r && e.C1 == k {
					t := v.cellText(e.First())
					if n <= boxed {
						t = v.said(e)
					}
					look, _ := c.Looks.Get(e.First())
					if n <= boxed {
						for r := e.R1; r <= e.R2; r++ {
							for k := e.C1; k <= e.C2; k++ {
								if fill(r, k) != look.Fill {
									look.Fill = "" // only a part of the box is filled
								}
							}
						}
					}
					row = append(row, td{at: e, cols: ci[e.C2+1] - j, rows: ri[e.R2+1] - i, text: t, own: true, sides: sides(c, e), look: look})
				}
				j = ci[e.C2+1]
				continue
			}
			span := func(to int) model.Span { return model.Span{R1: r, C1: k, R2: rows[i+1] - 1, C2: cols[to] - 1} }
			end := j + 1
			for end+1 < len(cols) && owner[model.Cell{Row: r, Col: cols[end]}] == 0 && fill(r, cols[end]) == fill(r, k) {
				a, b := sides(c, span(end)), sides(c, model.Span{R1: r, C1: cols[end], R2: rows[i+1] - 1, C2: cols[end+1] - 1})
				if a[1] != "" || b[0] != "" || a[2] != b[2] || a[3] != b[3] {
					break
				}
				end++
			}
			row = append(row, td{at: span(end), cols: end - j, rows: 1, sides: sides(c, span(end)), look: model.Look{Fill: fill(r, k)}})
			j = end
		}
		out = append(out, row)
	}
	return unfolded(c, out, rows, cols)
}

// bare reports whether the file records nothing of a cell.
func (t td) bare() bool { return !t.own && t.sides == [4]string{} && t.look.Fill == "" }

func (t td) html() string {
	s := markup(t.text)
	if t.look.Bold && s != "" {
		s = "<b>" + s + "</b>"
	}
	if t.look.Underlined && s != "" {
		s = "<u>" + s + "</u>"
	}
	for _, l := range t.look.Links {
		if l.Says != "" && s != "" {
			s = `<a href="` + html.EscapeString(l.Says) + `">` + s + "</a>"
		}
	}
	return strings.ReplaceAll(s, "\n", "<br>")
}

func colored(fill, color string) string {
	out := ""
	if strings.HasPrefix(fill, "#") {
		out = "background:" + fill
	}
	if color != "" {
		out = strings.TrimPrefix(out+";color:"+color, ";")
	}
	return out
}

// css is how a browser draws a line of the sheet.
func css(s string) string {
	switch s {
	case "", partly:
		return ""
	case "medium", "thick":
		return "2px solid"
	case "double":
		return "3px double"
	case "dotted", "hair":
		return "1px dotted"
	case "thin":
		return "1px solid"
	}
	return "1px dashed"
}

// stands is where a browser puts a text that stands so in its cell; the rest stand at the bottom, as a sheet has them.
var stands = map[string]string{"top": "top", "center": "middle", "justify": "top", "distributed": "middle"}

// form writes a sheet as one HTML table that looks as the file says: merged cells, rules, colors, sizes.
func (v *view) form() string {
	c := v.page.Cells
	grid, rows, cols := v.grid()
	classes := map[string]string{} // the look of each kind of cell is a class, so a row reads as its contents
	var order []string
	var body strings.Builder
	for i, row := range grid {
		fmt.Fprintf(&body, `<tr style="height:%.0fpx">`, c.Ys[rows[i+1]]-c.Ys[rows[i]])
		for _, t := range row {
			body.WriteString("<td")
			if t.cols > 1 {
				fmt.Fprintf(&body, ` colspan="%d"`, t.cols)
			}
			if t.rows > 1 {
				fmt.Fprintf(&body, ` rowspan="%d"`, t.rows)
			}
			look := ""
			for k, side := range sideNames {
				if line := css(t.sides[k]); line != "" {
					look += "border-" + side.name + ":" + line + ";"
				}
			}
			look += colored(t.look.Fill, t.look.Color)
			switch t.look.Align {
			case "center", "right", "left", "justify":
				look = strings.TrimSuffix(look, ";") + ";text-align:" + t.look.Align
			case "centerContinuous", "distributed":
				look = strings.TrimSuffix(look, ";") + ";text-align:center"
			}
			if t.look.Size != 0 && t.look.Size != 11 {
				look = strings.TrimSuffix(look, ";") + fmt.Sprintf(";font-size:%gpx", t.look.Size)
			}
			if at := stands[t.look.Stands]; at != "" {
				look = strings.TrimSuffix(look, ";") + ";vertical-align:" + at
			}
			if t.look.Wrap {
				look = strings.TrimSuffix(look, ";") + ";white-space:pre-wrap"
			}
			if look = strings.TrimPrefix(look, ";"); look != "" {
				if classes[look] == "" {
					classes[look] = fmt.Sprintf("b%d", len(classes)+1)
					order = append(order, look)
				}
				body.WriteString(` class="` + classes[look] + `"`)
			}
			if !t.bare() {
				body.WriteString(` data-at="` + sheetfacts.RangeName(t.at) + `"`)
			}
			body.WriteString(">" + t.html() + "</td>")
		}
		body.WriteString("</tr>\n")
	}
	var b strings.Builder
	b.WriteString("<style>\n.sheet{border-collapse:collapse;table-layout:fixed;font-size:11px;line-height:1.1}\n.sheet td{padding:0;white-space:pre;vertical-align:bottom}\n")
	for _, s := range order {
		fmt.Fprintf(&b, ".sheet .%s{%s}\n", classes[s], strings.TrimSuffix(s, ";"))
	}
	fmt.Fprintf(&b, "</style>\n<table class=\"sheet\" style=\"width:%.0fpx\">\n<colgroup>", c.Xs[v.area().C2+1]-c.Xs[v.area().C1])
	for j := 0; j+1 < len(cols); j++ {
		fmt.Fprintf(&b, `<col style="width:%.1fpx">`, c.Xs[cols[j+1]]-c.Xs[cols[j]])
	}
	b.WriteString("</colgroup>\n" + body.String() + "</table>\n")
	return b.String()
}

// left tells what a table to set in a document does not carry.
func (v *view) left() string {
	_, other := v.laid()
	lines := 0
	for i, ln := range v.page.Lines {
		if v.in(ln.Box) && !v.without[lineID(i)] {
			lines++
		}
	}
	var out []string
	if other+lines > 0 {
		out = append(out, fmt.Sprintf("文字の無い図形と絵 %d 個、線 %d 本は写していない", other, lines))
	}
	return strings.Join(append(out, v.remarks()...), "。")
}

// beside tells where, in the rows of a range of a sheet, cells with text lie left and right of it.
func (v *view) beside() string {
	c := v.page.Cells
	if c == nil || v.span == nil {
		return ""
	}
	all := v.area()
	var sides [2]*model.Span // left, right
	for _, at := range c.Text.Keys() {
		if s, _ := c.Text.Get(at); strings.TrimSpace(s) == "" {
			continue
		}
		e := c.Extent(at)
		if e.R2 < all.R1 || e.R1 > all.R2 || (e.C2 >= all.C1 && e.C1 <= all.C2) {
			continue
		}
		side := &sides[0]
		if e.C1 > all.C2 {
			side = &sides[1]
		}
		e = model.Span{R1: max(e.R1, all.R1), C1: e.C1, R2: min(e.R2, all.R2), C2: e.C2}
		if *side == nil {
			*side = &e
			continue
		}
		s := *side
		*s = model.Span{R1: min(s.R1, e.R1), C1: min(s.C1, e.C1), R2: max(s.R2, e.R2), C2: max(s.C2, e.C2)}
	}
	var out []string
	for i, name := range []string{"左", "右"} {
		if s := sides[i]; s != nil {
			out = append(out, name+" "+sheetfacts.RangeName(*s))
		}
	}
	if len(out) == 0 {
		return ""
	}
	return "同じ行の、この範囲の外にも文字のあるセルがある: " + strings.Join(out, "、")
}

// grids are the tables in the range looked at: the cells of a sheet, or each table of a slide.
func (v *view) grids() (out [][][]td) {
	if v.page.Cells != nil {
		grid, _, _ := v.grid()
		return [][][]td{grid}
	}
	for _, t := range v.page.Tables {
		if !v.in(t.Box) {
			continue
		}
		var rows [][]td
		for i, r := range t.Rows {
			var row []td
			for j, said := range r {
				one := td{text: said, own: true, cols: 1, rows: 1}
				if t.Looks != nil {
					if one.look = *t.Looks[i][j]; one.look.Covered {
						continue
					}
					one.cols, one.rows = one.look.Cols, one.look.Rows
				}
				row = append(row, one)
			}
			rows = append(rows, row)
		}
		out = append(out, rows)
	}
	return out
}

// shape is a form the cells can be set in a document as.
type shape struct {
	whole bool // with the merged cells and the space between them; else only what the file records something of, a row after another
	bare  bool // without the addresses and the rules
}

func (v *view) inDocument(f shape) string {
	var b strings.Builder
	var notes []string
	sheet := v.page.Cells != nil
	if sheet && !f.bare {
		notes = append(notes, "data-at は元の番地。data-b はセルの罫線の辺（□ は四辺、太 は太い線）。間に線の無い隣どうしは、見た目には 1 つの枠")
	}
	if !f.whole {
		notes = append(notes, "結合と、何も無いセルは写していない")
	}
	if v.boxed {
		notes = append(notes, "四方を罫線で囲まれ、中に罫線の無い枠は、ファイルで結合されていなくても 1 つのマスにした"+v.joined())
	}
	if l := v.left(); l != "" && sheet {
		notes = append(notes, l)
	}
	if l := v.beside(); l != "" {
		notes = append(notes, l)
	}
	b.WriteString("<!-- from: " + v.mark() + " -->\n")
	if len(notes) > 0 {
		b.WriteString("<!-- " + strings.Join(notes, "。") + " -->\n")
	}
	for _, grid := range v.grids() {
		b.WriteString("<table>\n")
		for _, row := range grid {
			line := ""
			for _, t := range row {
				if !f.whole && t.bare() {
					continue
				}
				first := line == ""
				line += "<td"
				if f.whole && t.cols > 1 {
					line += fmt.Sprintf(` colspan="%d"`, t.cols)
				}
				if f.whole && t.rows > 1 {
					line += fmt.Sprintf(` rowspan="%d"`, t.rows)
				}
				if sheet && !f.bare && !t.bare() {
					if f.whole || first || t.text != "" {
						line += ` data-at="` + sheetfacts.RangeName(t.at) + `"`
					}
					if said := ruled(t.sides); said != "" {
						line += ` data-b="` + said + `"`
					}
				}
				if look := colored(t.look.Fill, t.look.Color); look != "" {
					line += ` style="` + look + `"`
				}
				line += ">" + t.html() + "</td>"
			}
			if f.whole || line != "" {
				b.WriteString("<tr>" + line + "</tr>\n")
			}
		}
		b.WriteString("</table>\n")
	}
	if v.page.Cells != nil {
		b.WriteString(v.over(!f.bare))
	}
	return b.String()
}

// over writes the texts of the shapes that lie over a sheet's cells.
func (v *view) over(at bool) string {
	var b strings.Builder
	texts, _ := v.laid()
	for _, s := range texts {
		b.WriteString("<p")
		if at {
			b.WriteString(` data-at="` + v.at(s.Box) + `"`)
		}
		b.WriteString(">" + strings.ReplaceAll(markup(strings.TrimSpace(s.Text)), "\n", "<br>") + "</p>\n")
	}
	return b.String()
}

// markdown writes the cells as a Markdown table. It has no merged cells: their text is in the first place, and the rest are empty. Rows and columns with no text are left out.
func (v *view) markdown() string {
	var b strings.Builder
	b.WriteString("<!-- from: " + v.mark() + " -->\n")
	if l := v.beside(); l != "" {
		b.WriteString("<!-- " + l + " -->\n")
	}
	for _, grid := range v.grids() {
		texts := make([]map[int]string, len(grid))
		taken := make([]map[int]bool, len(grid))
		used := map[int]bool{}
		for i := range grid {
			texts[i], taken[i] = map[int]string{}, map[int]bool{}
		}
		width, merged := 0, []string{}
		looks, painted := []string{}, map[string][]string{}
		for i, row := range grid {
			k := 0
			for _, t := range row {
				for taken[i][k] {
					k++
				}
				for r := i; r < min(i+t.rows, len(grid)); r++ {
					for c := k; c < k+t.cols; c++ {
						taken[r][c] = true
					}
				}
				if look := colored(t.look.Fill, t.look.Color); look != "" {
					at := "「" + strings.ReplaceAll(strings.TrimSpace(t.text), "\n", "") + "」"
					if v.page.Cells != nil {
						at = sheetfacts.RangeName(t.at)
					}
					if painted[look] == nil {
						looks = append(looks, look)
					}
					painted[look] = append(painted[look], at)
				}
				if said := strings.TrimSpace(t.html()); said != "" {
					texts[i][k], used[k] = strings.ReplaceAll(said, "|", `\|`), true
					if t.cols > 1 || t.rows > 1 {
						at := fmt.Sprintf("「%s」%d 行×%d 列", strings.TrimSpace(t.text), t.rows, t.cols)
						if v.page.Cells != nil {
							at = sheetfacts.RangeName(t.at)
						}
						merged = append(merged, strings.ReplaceAll(at, "\n", ""))
					}
				}
				k += t.cols
				width = max(width, k)
			}
		}
		if len(merged) > 0 {
			fmt.Fprintf(&b, "<!-- Markdown の表では結合が消える。文字が左上だけに入り、掛かる範囲が分からなくなったセル: %s -->\n", strings.Join(merged, ", "))
		}
		if len(looks) > 0 {
			said := make([]string, len(looks))
			for i, look := range looks {
				said[i] = look + " " + strings.Join(painted[look], ", ")
			}
			fmt.Fprintf(&b, "<!-- Markdown の表では色が消える。色の付いていたセル: %s -->\n", strings.Join(said, " / "))
		}
		b.WriteString("\n")
		n := 0
		for i := range grid {
			if len(texts[i]) == 0 {
				continue
			}
			b.WriteString("|")
			for k := 0; k < width; k++ {
				if used[k] {
					b.WriteString(" " + texts[i][k] + " |")
				}
			}
			b.WriteString("\n")
			if n++; n == 1 {
				b.WriteString("|" + strings.Repeat("---|", len(used)) + "\n")
			}
		}
		b.WriteString("\n")
	}
	b.WriteString(v.over(false))
	return b.String()
}

var (
	formLink = regexp.MustCompile(`\]\(([^)\s]+\.html)\)`)
	formFrom = regexp.MustCompile(`<meta name="from" content="p(\d+)(?: (\S+))?">`)
	formLess = regexp.MustCompile(`<meta name="without" content="([^"]+)">`)
)

// forms reads the HTML files of docslice html a document links to, as passages of the document, and tells which links are to anything else.
func forms(doc, text string, b book) (held string, changed []string) {
	for _, m := range formLink.FindAllStringSubmatch(text, -1) {
		if strings.Contains(m[1], "://") {
			continue
		}
		said, err := os.ReadFile(filepath.Join(filepath.Dir(doc), filepath.FromSlash(m[1])))
		if err != nil {
			changed = append(changed, m[1]+" が無い")
			continue
		}
		if f := formFrom.FindStringSubmatch(string(said)); f != nil {
			v, _, err := b.place(strings.TrimSpace("p" + f[1] + " " + f[2]))
			if less := formLess.FindStringSubmatch(string(said)); less != nil && err == nil {
				err = v.leave(less[1])
			}
			if err == nil && v.formPage() == string(said) {
				held += "\n" + v.inDocument(shape{whole: true, bare: true})
				if v.page.Cells == nil {
					held += v.over(false)
				}
				continue
			}
		}
		changed = append(changed, m[1]+" が、docslice html の出すものと違う")
	}
	return held, changed
}
