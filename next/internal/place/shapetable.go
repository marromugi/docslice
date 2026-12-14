package place

import (
	"sort"

	"github.com/marromugi/docslice/internal/kinds"
	"github.com/marromugi/docslice/internal/model"
)

// tableOfShapes writes a table area that holds no table of the file, and whose shapes with text stand in rows and
// columns, as one table of those shapes. It is a grid only when each shape has a cell of its own, and every row and
// every column holds two shapes or more; an area that is no grid is left as it is.
func (p *placing) tableOfShapes() {
	boxOf, named := map[string]model.Box{}, map[string]int{}
	for i := range p.page.Shapes {
		s := &p.page.Shapes[i]
		boxOf[s.ID] = seen(s)
		named[s.ID]++
	}
	for _, a := range p.areas {
		if a.Kind != kinds.Table || a.Omitted || !a.AsText() {
			continue
		}
		owned := map[string][]*Item{}
		var owners []string
		hasTable, oneEach := false, true
		for _, it := range a.Items {
			hasTable = hasTable || it.Kind == Table
			if it.Source == nil {
				continue
			}
			if _, ok := boxOf[it.Source.Owner]; !ok {
				continue
			}
			if owned[it.Source.Owner] == nil {
				owners = append(owners, it.Source.Owner)
				oneEach = oneEach && named[it.Source.Owner] == 1
			}
			owned[it.Source.Owner] = append(owned[it.Source.Owner], it)
		}
		if hasTable || !oneEach {
			continue
		}
		boxes := make([]model.Box, len(owners))
		for i, id := range owners {
			boxes[i] = boxOf[id]
		}
		rows, cols := bands(boxes, 1), bands(boxes, 0)
		if rows == nil || cols == nil {
			continue
		}
		var inRow, inCol []int
		taken := map[[2]int]bool{}
		clean := true
		for i := range owners {
			for len(inRow) <= rows[i] {
				inRow = append(inRow, 0)
			}
			for len(inCol) <= cols[i] {
				inCol = append(inCol, 0)
			}
			inRow[rows[i]]++
			inCol[cols[i]]++
			at := [2]int{rows[i], cols[i]}
			clean = clean && !taken[at]
			taken[at] = true
		}
		clean = clean && len(inRow) >= 2 && len(inCol) >= 2
		for _, n := range append(append([]int(nil), inRow...), inCol...) {
			clean = clean && n >= 2
		}
		if !clean {
			continue
		}
		cells := make([][]string, len(inRow))
		for r := range cells {
			cells[r] = make([]string, len(inCol))
		}
		var seq *[2]int
		for i, id := range owners {
			its := owned[id]
			sort.SliceStable(its, func(x, y int) bool { return its[x].Source.At < its[y].Source.At })
			text := ""
			for k, it := range its {
				if k > 0 {
					text += "\n"
				}
				if it.Marker != "" {
					text += it.Marker + " "
				}
				text += it.Text
				if it.Seq != nil && (seq == nil || earlier(it.Seq, seq)) {
					seq = it.Seq
				}
			}
			cells[rows[i]][cols[i]] = text
		}
		table := &Item{Kind: Table, Box: model.Union(boxes), Rows: cells, Drawn: true, Seq: seq}
		kept := []*Item{table}
		for _, it := range a.Items {
			if it.Source == nil || owned[it.Source.Owner] == nil {
				kept = append(kept, it)
			} else {
				table.From = append(table.From, it)
			}
		}
		a.Items = kept
	}
}

// earlier reports whether one place among the named parts of an area comes before another.
func earlier(a, b *[2]int) bool { return a[0] < b[0] || a[0] == b[0] && a[1] < b[1] }

// bands puts boxes into bands along an axis (1: rows, by height; 0: columns, by width), numbered in order: taken by
// their centres, a box joins a band when its centre lies within what every box of the band spans. It returns nil
// when a box reaches past the middle of a band not its own, as a box across two columns does.
func bands(boxes []model.Box, axis int) []int {
	lo := func(b model.Box) float64 {
		if axis == 1 {
			return b.Y
		}
		return b.X
	}
	hi := func(b model.Box) float64 {
		if axis == 1 {
			return b.Bottom()
		}
		return b.Right()
	}
	mid := func(b model.Box) float64 { return (lo(b) + hi(b)) / 2 }
	order := make([]int, len(boxes))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool { return mid(boxes[order[i]]) < mid(boxes[order[j]]) })
	type band struct{ lo, hi float64 }
	var made []band
	out := make([]int, len(boxes))
	for _, i := range order {
		b, m := boxes[i], mid(boxes[i])
		if n := len(made); n > 0 && m <= made[n-1].hi { // no centre taken later lies before the band's start
			made[n-1] = band{max(made[n-1].lo, lo(b)), min(made[n-1].hi, hi(b))}
			out[i] = n - 1
			continue
		}
		made = append(made, band{lo(b), hi(b)})
		out[i] = len(made) - 1
	}
	for i, b := range boxes {
		for k, o := range made {
			if m := (o.lo + o.hi) / 2; k != out[i] && lo(b) < m && m < hi(b) {
				return nil
			}
		}
	}
	return out
}
