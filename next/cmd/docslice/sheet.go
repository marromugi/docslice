package main

import (
	"fmt"
	"strings"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/sheetfacts"
)

// style is the line on a side of a cell, given by the cell or by its neighbour; the heavier when both give one.
func style(c *model.Cells, k model.Cell, side string) string {
	next, other := k, ""
	switch side {
	case "left":
		next.Col, other = k.Col-1, "right"
	case "right":
		next.Col, other = k.Col+1, "left"
	case "top":
		next.Row, other = k.Row-1, "bottom"
	case "bottom":
		next.Row, other = k.Row+1, "top"
	}
	thick := func(s string) bool { return s == "medium" || s == "thick" || s == "double" }
	own, _ := c.Border.Get(k)
	theirs, _ := c.Border.Get(next)
	a, b := own.Of(side), theirs.Of(other)
	if a == "" || thick(b) {
		return b
	}
	return a
}

const partly = "一部"

var sideNames = []struct{ name, said string }{{"left", "左"}, {"right", "右"}, {"top", "上"}, {"bottom", "下"}}

// sides are the lines around a range, as sideNames; "一部" where not all of a side has the same one.
func sides(c *model.Cells, e model.Span) (out [4]string) {
	for i, side := range sideNames {
		first := true
		add := func(r, k int) {
			s := style(c, model.Cell{Row: r, Col: k}, side.name)
			if first {
				out[i], first = s, false
			} else if out[i] != s {
				out[i] = partly
			}
		}
		for r := e.R1; r <= e.R2 && i < 2; r++ {
			add(r, map[int]int{0: e.C1, 1: e.C2}[i])
		}
		for k := e.C1; k <= e.C2 && i >= 2; k++ {
			add(map[int]int{2: e.R1, 3: e.R2}[i], k)
		}
	}
	return out
}

// ruled writes the lines around a cell: the sides, then their style; a thin line has none, and □ is every side.
func ruled(s [4]string) string {
	var out []string
	done := map[string]bool{"": true}
	for _, first := range append([]string{"thin"}, s[:]...) {
		if done[first] {
			continue
		}
		done[first] = true
		at := ""
		for i, side := range sideNames {
			if s[i] == first {
				at += side.said
			}
		}
		if at == "" {
			continue
		}
		name := first
		switch first {
		case "thin":
			name = ""
		case "medium":
			name = "太"
		}
		if at == "左右上下" && first != partly {
			at = "□"
		}
		out = append(out, at+name)
	}
	return strings.Join(out, " ")
}

// repeated reports whether an empty cell has one line, which is told at the cell across it.
func repeated(c *model.Cells, at model.Cell, s [4]string) bool {
	side, n := 0, 0
	for i := range s {
		if s[i] != "" {
			side, n = i, n+1
		}
	}
	if n != 1 || s[side] == partly {
		return false
	}
	next := []model.Cell{{Row: at.Row, Col: at.Col - 1}, {Row: at.Row, Col: at.Col + 1}, {Row: at.Row - 1, Col: at.Col}, {Row: at.Row + 1, Col: at.Col}}[side]
	if next.Row < 0 || next.Col < 0 || next.Row >= c.Used.Row || next.Col >= c.Used.Col {
		return false
	}
	e := c.Extent(next)
	if folded(c, e) {
		return false
	}
	t, _ := c.Text.Get(e.First())
	look, _ := c.Looks.Get(e.First())
	lines := sides(c, e)
	has := 0
	for _, l := range lines {
		if l != "" {
			has++
		}
	}
	return lines[[]int{1, 0, 3, 2}[side]] == s[side] && (t != "" || !e.Single() || look.Fill != "" || has > 1)
}

func pieces(all []model.Piece, sep string) string {
	var out []string
	for _, p := range all {
		said := p.Says
		if p.Text != "" {
			said = "「" + flat(p.Text) + "」" + said
		}
		out = append(out, said)
	}
	return strings.Join(out, sep)
}

// looked writes what the file says of a cell's look, and its links.
func looked(k model.Look) []string {
	var out []string
	add := func(name, v string) {
		if v != "" {
			out = append(out, name+v)
		}
	}
	add("塗", k.Fill)
	add("字", k.Color)
	add("字", pieces(k.Colors, "、"))
	if k.Bold {
		out = append(out, "太字")
	}
	if k.Underlined {
		out = append(out, "下線")
	}
	add("リンク", pieces(k.Links, "、"))
	return out
}

const sheetLegend = "## セル\n" +
	"番地〔罫線や色〕文字。B3:D3 は結合した 1 つのセル、E5…H5 は同じ形の別々のセルが並ぶ所。文字が無ければ、そのセルは空。\n" +
	"□ は四辺に細い罫線、「左上」などはその辺だけ。後ろに付く太（medium）、dotted などは線の種類、「一部」はその辺の途中まで。隣と共有する線は両方に書く。\n" +
	"書いていないセルは空で、塗りも無く、線も無いか、一辺だけにあって隣のセルに書いてある。黒い文字は色を書かない。"

// cellFacts writes every cell the file records something of, a row to a line; only with a text when texts is set.
func (v *view) cellFacts(texts bool) []string {
	c := v.page.Cells
	type piece struct {
		at        model.Span
		many      bool
		said, txt string
	}
	s := model.Span{R2: c.Used.Row - 1, C2: c.Used.Col - 1}
	if v.span != nil {
		s = *v.span
	}
	var out []string
	var last []piece // the row before, when it has no text
	from, to := 0, 0 // the row written, and the last one like it
	same := func(a, b []piece) bool {
		if len(a) != len(b) || len(a) == 0 {
			return false
		}
		for i := range a {
			x, y := a[i], b[i]
			d := y.at.R1 - x.at.R1
			x.at.R1, x.at.R2 = x.at.R1+d, x.at.R2+d
			if x != y {
				return false
			}
		}
		return true
	}
	flush := func() {
		if to > from {
			out = append(out, fmt.Sprintf("行%d…%d は、どの行も行%d と同じ形（文字は無い）", from+2, to+1, from+1))
		}
		last = nil
	}
	for r := s.R1; r <= s.R2; r++ {
		var row []piece
		written := false
		for k := s.C1; k <= s.C2; k++ {
			cell := model.Cell{Row: r, Col: k}
			e := c.Extent(cell)
			if e.First() != cell && !(v.span != nil && (r == s.R1 || e.R1 == r) && (k == s.C1 || e.C1 == k)) {
				continue
			}
			if folded(c, e) {
				continue
			}
			t, _ := c.Text.Get(e.First())
			look, _ := c.Looks.Get(e.First())
			p := piece{at: e, txt: flat(t)}
			lines := sides(c, e)
			p.said = strings.TrimSpace(ruled(lines) + " " + strings.Join(looked(look), " "))
			if t == "" && (texts || e.Single() && look.Fill == "" && len(look.Links) == 0 && (lines == [4]string{} || v.span == nil && repeated(c, cell, lines))) {
				continue
			}
			written = written || t != ""
			if n := len(row); n > 0 && t == "" && e.Single() {
				if b := &row[n-1]; b.txt == "" && b.said == p.said && b.at.C2 == k-1 && b.at.R1 == b.at.R2 && (b.many || b.at.Single()) {
					b.at.C2, b.many = k, true
					continue
				}
			}
			row = append(row, p)
		}
		if !written && same(last, row) && r == to+1 {
			to, last = r, row
			continue
		}
		flush()
		if len(row) == 0 {
			continue
		}
		if !written {
			last = row
		}
		from, to = r, r
		line := fmt.Sprintf("行%d", r+1)
		for _, p := range row {
			name := sheetfacts.RangeName(p.at)
			if p.many {
				name = strings.Replace(name, ":", "…", 1)
			}
			if p.said != "" {
				name += "〔" + p.said + "〕"
			}
			line += " | " + strings.TrimRight(name+" "+p.txt, " ")
		}
		out = append(out, line)
	}
	flush()
	return out
}

// sizes writes how wide the columns, or high the rows, are, like ones together.
func sizes(edges []float64, name func(int) string, n int) string {
	var out []string
	for i := 0; i < n && i+1 < len(edges); {
		w := edges[i+1] - edges[i]
		j := i + 1
		for j < n && j+1 < len(edges) && fmt.Sprintf("%.0f", edges[j+1]-edges[j]) == fmt.Sprintf("%.0f", w) {
			j++
		}
		at := name(i)
		if j-i > 1 {
			at += "…" + name(j-1)
		}
		out = append(out, fmt.Sprintf("%s %.0f", at, w))
		i = j
	}
	return strings.Join(out, ", ")
}

// table is all the file records of a sheet's cells.
func (v *view) table() []string {
	c := v.page.Cells
	out := []string{sheetLegend,
		"列の幅（px。0 は隠れた列）: " + sizes(c.Xs, model.ColName, c.Used.Col),
		"行の高さ（px。0 は隠れた行）: " + sizes(c.Ys, func(i int) string { return fmt.Sprint(i + 1) }, c.Used.Row)}
	if said := unseen(c); said != "" {
		out = append(out, "隠れていて、文字を出していない所: "+said+"（--hidden で出る）")
	}
	for _, k := range c.Conditional {
		out = append(out, "条件付き書式 "+k.Range+" "+k.Rule+"（当てはまるセルの見た目は、ここにも絵にも出ない）")
	}
	return append(out, v.cellFacts(false)...)
}
