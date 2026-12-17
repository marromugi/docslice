package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/read"
	"github.com/marromugi/docslice/internal/sheetfacts"
)

// withHidden is --hidden: what a sheet hides is told as the rest is.
var withHidden bool

// asShown reads a sheet as it is shown: what lies in its hidden rows and columns is kept apart, as Unseen.
type asShown struct{ read.Reader }

func (r asShown) Page(n int) (*model.Page, error) {
	p, err := r.Reader.Page(n)
	if err != nil || p.Cells == nil {
		return p, err
	}
	c := p.Cells
	if withHidden {
		for _, k := range c.Unseen.Keys() {
			t, _ := c.Unseen.Get(k)
			c.Text.Set(k, t)
		}
		c.Unseen = model.ByCell[string]{}
		return p, nil
	}
	var shown model.ByCell[string]
	for _, k := range c.Text.Keys() {
		t, _ := c.Text.Get(k)
		if folded(c, c.Extent(k)) {
			c.Unseen.Set(k, t)
		} else {
			shown.Set(k, t)
		}
	}
	c.Text = shown
	p.Shapes = slices.DeleteFunc(p.Shapes, func(s model.Shape) bool { return foldedAway(c, s.Box) })
	return p, nil
}

// folded reports whether every row or every column of a range is hidden, and not asked for.
func folded(c *model.Cells, e model.Span) bool {
	if withHidden || len(c.Xs) < 2 || len(c.Ys) < 2 {
		return false
	}
	b := c.Box(e)
	return b.W == 0 || b.H == 0
}

// foldedAway reports whether a shape has no size, as it lies in hidden rows or columns alone.
func foldedAway(c *model.Cells, b model.Box) bool {
	in := func(edges []float64, at, size float64) bool {
		i := slices.Index(edges, at)
		return size == 0 && i >= 0 && i+1 < len(edges) && edges[i+1] == at
	}
	return in(c.Xs, b.X, b.W) || in(c.Ys, b.Y, b.H)
}

// unseen tells where a sheet hides a text, "" when it does nowhere.
func unseen(c *model.Cells) string {
	if c == nil {
		return ""
	}
	rows, cols := map[int]bool{}, map[int]bool{}
	var cells []string
	for _, k := range c.Unseen.Keys() {
		e := c.Extent(k)
		b := c.Box(e)
		for r := e.R1; b.H == 0 && r <= e.R2; r++ {
			rows[r] = true
		}
		for j := e.C1; b.W == 0 && j <= e.C2; j++ {
			cols[j] = true
		}
		if b.W != 0 && b.H != 0 {
			cells = append(cells, sheetfacts.RangeName(e))
		}
	}
	var out []string
	say := func(what string, at map[int]bool, name func(int) string) {
		var runs []string
		for i := 0; len(at) > 0 && i < model.SheetRows; i++ {
			if !at[i] {
				continue
			}
			j := i
			for delete(at, j); at[j+1]; delete(at, j) {
				j++
			}
			if one := name(i); j > i {
				runs = append(runs, one+"…"+name(j))
			} else {
				runs = append(runs, one)
			}
			i = j
		}
		if runs != nil {
			out = append(out, what+strings.Join(runs, ", "))
		}
	}
	say("列 ", cols, model.ColName)
	say("行 ", rows, func(i int) string { return fmt.Sprint(i + 1) })
	if cells != nil {
		out = append(out, "何も表示しない書式のセル "+strings.Join(cells, ", "))
	}
	return strings.Join(out, "、")
}

// unfolded leaves hidden rows and columns out of a grid: each cell stands at the first row and column of it that show.
func unfolded(c *model.Cells, grid [][]td, rows, cols []int) ([][]td, []int, []int) {
	if withHidden || len(rows) < 2 || len(cols) < 2 {
		return grid, rows, cols
	}
	gone := func(edges []float64, cuts []int, i int) bool { return edges[cuts[i+1]] == edges[cuts[i]] }
	type spot struct{ row, at int }
	holds := make([][]spot, len(grid)) // the cell over each place of the grid
	for i := range holds {
		holds[i] = make([]spot, len(cols)-1)
		for j := range holds[i] {
			holds[i][j].row = -1
		}
	}
	for i, row := range grid {
		j := 0
		for k, t := range row {
			for holds[i][j].row >= 0 {
				j++
			}
			for r := i; r < i+t.rows; r++ {
				for l := j; l < j+t.cols; l++ {
					holds[r][l] = spot{i, k}
				}
			}
		}
	}
	var outRows, outCols []int
	for j := 0; j+1 < len(cols); j++ {
		if !gone(c.Xs, cols, j) {
			outCols = append(outCols, cols[j])
		}
	}
	var out [][]td
	placed := map[spot]bool{}
	for i := range grid {
		if gone(c.Ys, rows, i) {
			continue
		}
		outRows = append(outRows, rows[i])
		var row []td
		for j := range holds[i] {
			s := holds[i][j]
			if gone(c.Xs, cols, j) || s.row < 0 || placed[s] {
				continue
			}
			placed[s] = true
			t := grid[s.row][s.at]
			t.rows, t.cols = 0, 0
			for r := i; r < len(grid) && holds[r][j] == s; r++ {
				if !gone(c.Ys, rows, r) {
					t.rows++
				}
			}
			for l := j; l < len(holds[i]) && holds[i][l] == s; l++ {
				if !gone(c.Xs, cols, l) {
					t.cols++
				}
			}
			row = append(row, t)
		}
		out = append(out, row)
	}
	return out, append(outRows, rows[len(rows)-1]), append(outCols, cols[len(cols)-1])
}
