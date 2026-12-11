package read

import (
	"math"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/ooxml"
)

// xlsx reads a sheet's materials from its XML: the cells, and the shapes, lines, pictures and charts that lie over them.
type xlsx struct{ z *ooxml.Zip }

func openXlsx(file string) (Reader, error) {
	z, err := ooxml.Open(file)
	if err != nil {
		return nil, err
	}
	return &xlsx{z}, nil
}

func (x *xlsx) Close() error { return x.z.Close() }

type sheet struct {
	name, part        string
	hidden, chartOnly bool
}

// sheets returns the workbook's sheets in its order.
func (x *xlsx) sheets() []sheet {
	rels := x.z.RelsOf("xl/workbook.xml")
	var out []sheet
	for _, s := range x.z.Tree("xl/workbook.xml").Find(ooxml.X, "sheets").Kids() {
		rid, _ := s.AttrNS(ooxml.R, "id")
		rel, ok := rels.ByID(rid)
		if !ok {
			ooxml.Fail("sheet %q is not among the workbook's parts", s.AttrOr("name", ""))
		}
		out = append(out, sheet{name: s.Must("name"), part: rel.Target, hidden: s.AttrOr("state", "visible") != "visible", chartOnly: rel.Kind == "chartsheet"})
	}
	return out
}

func (x *xlsx) Count() (n int, err error) {
	defer ooxml.Caught(&err)
	return len(x.sheets()), nil
}

func (x *xlsx) Titles() (out []string, err error) {
	defer ooxml.Caught(&err)
	out = []string{}
	for _, s := range x.sheets() {
		if s.hidden {
			s.name += "（非表示）"
		}
		out = append(out, s.name)
	}
	return out, nil
}

func (x *xlsx) Hidden() (out []int, err error) {
	defer ooxml.Caught(&err)
	for i, s := range x.sheets() {
		if s.hidden {
			out = append(out, i+1)
		}
	}
	return out, nil
}

func (x *xlsx) Image(name string) ([]byte, bool, error) { return media(x.z, "xl/media/", name) }

func (x *xlsx) Page(number int) (pg *model.Page, err error) {
	defer ooxml.Caught(&err)
	sheets := x.sheets()
	if number < 1 || number > len(sheets) {
		return nil, NoPage{"sheet", number, len(sheets)}
	}
	s := sheets[number-1]
	if s.chartOnly { // no cells: the chart fills the sheet
		pg = &model.Page{Number: number, Width: 960, Height: 600, Name: s.name}
		x.over(s.part, pg, func(*ooxml.Node) (model.Box, bool) { return model.Box{W: 960, H: 600}, true })
		return pg, nil
	}
	c := x.cells(s)
	pg = &model.Page{Number: number, Name: s.name, Cells: c}
	var furthest model.Cell
	for _, an := range x.over(s.part, pg, func(an *ooxml.Node) (model.Box, bool) { return anchorBox(c, an) }) {
		furthest = farCell(furthest, an)
	}
	stretch(c, pg, furthest)
	pg.Width, pg.Height = c.Xs[len(c.Xs)-1], c.Ys[len(c.Ys)-1]
	return pg, nil
}

// stretch adds columns and rows to the cells until they reach past every shape and line over them, and through the
// hidden ones up to the edges of the cell furthest, or the sheet ends. Past the cells, the sheet is drawn with each
// row and column at the default size: where that is 0, the hidden ones are drawn so without being added.
func stretch(c *model.Cells, pg *model.Page, furthest model.Cell) {
	if c.ColWidth == 0 {
		furthest.Col = 0
	}
	if c.RowHeight == 0 {
		furthest.Row = 0
	}
	right, bottom := c.Xs[len(c.Xs)-1], c.Ys[len(c.Ys)-1]
	for _, sh := range pg.Shapes {
		right, bottom = math.Max(right, sh.Box.Right()), math.Max(bottom, sh.Box.Bottom())
	}
	for _, ln := range pg.Lines {
		right, bottom = math.Max(right, ln.Box.Right()), math.Max(bottom, ln.Box.Bottom())
	}
	c.Xs = reach(c.Xs, right, furthest.Col, c.WidthOf, model.SheetColumns)
	c.Ys = reach(c.Ys, bottom, furthest.Row, c.HeightOf, model.SheetRows)
}

// reach adds edges, each the size of the next of the sheet's n rows or columns on from the last, until the last
// reaches to, then those of hidden ones, of size 0 as the sheet is drawn, up to edge number through; or until the
// sheet ends. Hidden ones past edge through and after the last that adds anything are left off.
func reach(edges []float64, to float64, through int, size func(int) float64, n int) []float64 {
	kept := len(edges)
	for len(edges) <= n {
		s := size(len(edges) - 1)
		if edges[len(edges)-1] >= to && (s != 0 || len(edges) > through) {
			break
		}
		edges = append(edges, edges[len(edges)-1]+s)
		if s != 0 || len(edges) <= through+1 {
			kept = len(edges)
		}
	}
	return edges[:kept]
}

// farCell returns the cell further down and right of far and the cells an anchor names: their top left edges are
// the ones the anchor is placed by.
func farCell(far model.Cell, an *ooxml.Node) model.Cell {
	for _, tag := range []string{"from", "to"} {
		if e := an.Child(tag); e != nil {
			far.Col = max(far.Col, ooxml.Int(e.MustChild("col").Text))
			far.Row = max(far.Row, ooxml.Int(e.MustChild("row").Text))
		}
	}
	return far
}

// SheetNumber returns the number of the workbook's sheet called name, or 0 when it has none.
func SheetNumber(file, name string) (n int, err error) {
	defer ooxml.Caught(&err)
	z, err := ooxml.Open(file)
	if err != nil {
		return 0, err
	}
	defer z.Close()
	for i, s := range (&xlsx{z}).sheets() {
		if s.name == name {
			return i + 1, nil
		}
	}
	return 0, nil
}

// RangeBox returns the place of the cells r1..r2, c1..c2, also beyond the cells in use.
func RangeBox(c *model.Cells, r1, c1, r2, c2 int) model.Box {
	x0, y0 := edge(c, c1, r1)
	x1, y1 := edge(c, c2+1, r2+1)
	return model.Box{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}
