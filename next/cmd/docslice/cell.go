package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/sheetfacts"
)

// A cell with a text can stand at the end of a line, or be a box of a chart, as a shape can: p1F21 is cell F21 of page 1.
var cellID = regexp.MustCompile(`^p(\d+)([A-Z]{1,3}\d+)$`)

// cell finds the cell with a text an id names: the id of its first cell, and the text.
func (v *view) cell(id string) (first, text string, ok bool) {
	m := cellID.FindStringSubmatch(id)
	if m == nil || v.page.Cells == nil || m[1] != fmt.Sprint(v.page.Number) {
		return "", "", false
	}
	s, err := sheetfacts.CellRange(m[2])
	if err != nil {
		return "", "", false
	}
	at := v.page.Cells.Extent(s.First()).First()
	t, _ := v.page.Cells.Text.Get(at)
	return v.cellID(at), flat(strings.TrimSpace(t)), strings.TrimSpace(t) != ""
}

func (v *view) cellID(at model.Cell) string {
	return fmt.Sprintf("p%d%s%d", v.page.Number, model.ColName(at.Col), at.Row+1)
}

// cellNames are the texts of the cells, by id.
func (v *view) cellNames() map[string]string {
	out := map[string]string{}
	if v.page.Cells == nil {
		return out
	}
	for _, k := range v.page.Cells.Text.Keys() {
		if id, t, ok := v.cell(v.cellID(k)); ok {
			out[id] = t
		}
	}
	return out
}

// cellsBy names the cells with a text nearest to a point.
func (v *view) cellsBy(at model.Point) string {
	type near struct {
		said string
		d    float64
	}
	var all []near
	for id, t := range v.cellNames() {
		s, _ := sheetfacts.CellRange(cellID.FindStringSubmatch(id)[2])
		d := gap(v.page.Cells.Box(v.page.Cells.Extent(s.First())), at)
		all = append(all, near{fmt.Sprintf(", セル %s「%s」 (%.0fpx)", id, t, d), d})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].d < all[j].d || all[i].d == all[j].d && all[i].said < all[j].said })
	said := ""
	for _, a := range all[:min(3, len(all))] {
		said += a.said
	}
	return said
}
