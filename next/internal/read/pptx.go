package read

import (
	"math"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/ooxml"
)

// pptx reads a slide's materials from its XML. Nothing here interprets them.
type pptx struct{ z *ooxml.Zip }

func openPptx(file string) (Reader, error) {
	z, err := ooxml.Open(file)
	if err != nil {
		return nil, err
	}
	return &pptx{z}, nil
}

func (p *pptx) Close() error              { return p.z.Close() }
func (p *pptx) Titles() ([]string, error) { return nil, nil }

func (p *pptx) Count() (n int, err error) {
	defer ooxml.Caught(&err)
	return len(p.z.Tree("ppt/presentation.xml").Child("sldIdLst").Kids()), nil
}

func (p *pptx) Hidden() (out []int, err error) {
	defer ooxml.Caught(&err)
	rels := p.z.RelsOf("ppt/presentation.xml")
	for i, id := range p.z.Tree("ppt/presentation.xml").Child("sldIdLst").Kids() {
		rid, _ := id.AttrNS(ooxml.R, "id")
		if rel, ok := rels.ByID(rid); ok {
			if show, _ := p.z.Tree(rel.Target).Attr("show"); show == "0" || show == "false" {
				out = append(out, i+1)
			}
		}
	}
	return out, nil
}

func (p *pptx) Image(name string) ([]byte, bool, error) { return media(p.z, "ppt/media/", name) }

// placeholder returns the placeholder a shape stands in for, or nil.
func placeholder(el *ooxml.Node) *ooxml.Node {
	if el.Local != "sp" {
		return nil
	}
	return el.Find(ooxml.P, "nvSpPr").Find(ooxml.P, "nvPr").Find(ooxml.P, "ph")
}

// turned returns the box a shape covers once turned by its rotation, about its centre; nil when the turn leaves the box as it is.
func turned(box model.Box, xfrm *ooxml.Node) *model.Box {
	rad := ooxml.Turn(xfrm)
	if rad == 0 || math.Sin(rad) == 0 {
		return nil
	}
	c, s := math.Abs(math.Cos(rad)), math.Abs(math.Sin(rad))
	w, h := float64(box.W*c)+float64(box.H*s), float64(box.W*s)+float64(box.H*c)
	cx, cy := box.X+box.W/2, box.Y+box.H/2
	return &model.Box{X: cx - w/2, Y: cy - h/2, W: w, H: h}
}

func (p *pptx) Page(number int) (pg *model.Page, err error) {
	defer ooxml.Caught(&err)
	z := p.z
	pres := z.Tree("ppt/presentation.xml")
	ids := pres.Child("sldIdLst").Kids()
	if number < 1 || number > len(ids) {
		return nil, NoPage{"slide", number, len(ids)}
	}
	rid, _ := ids[number-1].AttrNS(ooxml.R, "id")
	rel, ok := z.RelsOf("ppt/presentation.xml").ByID(rid)
	if !ok {
		ooxml.Fail("slide %d is not among the presentation's parts", number)
	}
	part := rel.Target
	rels := z.RelsOf(part)
	layout := rels.First("slideLayout")
	master := ""
	if layout != "" {
		master = z.RelsOf(layout).First("slideMaster")
	}
	size := pres.Child("sldSz")
	s := &slide{z: z, rels: rels, pg: &model.Page{Number: number, Width: float64(ooxml.Int(size.Must("cx"))) / ooxml.EMU, Height: float64(ooxml.Int(size.Must("cy"))) / ooxml.EMU}}
	tree := z.Tree(part).Within(ooxml.P, "spTree")
	s.images = imageNames(rels)
	s.looks = slideLooks(z, part, master)
	for _, shared := range []string{layout, master} {
		if shared != "" {
			s.above = append(s.above, z.Tree(shared).Within(ooxml.P, "spTree"))
		}
	}

	for _, el := range ooxml.Chosen(tree) {
		s.walk(el, ooxml.Page(), "")
	}
	for _, t := range s.above {
		for _, el := range ooxml.Chosen(t) {
			s.backdropText(el, ooxml.Page())
		}
	}
	s.backdrop()
	return s.pg, nil
}

// slide gathers one slide's materials.
type slide struct {
	z      *ooxml.Zip
	rels   ooxml.Rels
	pg     *model.Page
	images map[string]string
	looks  *looks
	above  []*ooxml.Node // the shape trees of the slide's layout, then of its master
	ids    unnamed
}

// walk adds what an element of the shape tree draws.
func (s *slide) walk(el *ooxml.Node, m ooxml.Map, top string) {
	if ooxml.Hidden(el) {
		return
	}
	switch el.Local {
	case "grpSp":
		id, _ := ooxml.Ident(el)
		s.group(el, m, top, id)
	case "graphicFrame":
		s.frame(el, m, top, s.ids.ident(el))
	case "sp", "cxnSp", "pic":
		s.shape(el, m, top, s.ids.ident(el))
	}
}

func (s *slide) group(el *ooxml.Node, m ooxml.Map, top, id string) {
	xf := el.Child("grpSpPr").Child("xfrm")
	if xf == nil {
		return
	}
	box, ok := m.Box(xf)
	if !ok {
		return
	}
	inner, top := enterGroup(m, xf, box, top, id)
	for _, c := range ooxml.Chosen(el) {
		s.walk(c, inner, top)
	}
}

// frame adds a table, or a picture for a frame whose contents are not read.
func (s *slide) frame(el *ooxml.Node, m ooxml.Map, top, id string) {
	xf := el.Child("xfrm")
	if xf == nil {
		return
	}
	box, ok := m.Box(xf)
	if !ok {
		return
	}
	tbl := el.Within(ooxml.A, "tbl")
	if tbl == nil {
		one := model.Shape{ID: id, Box: box, Kind: model.KindPicture, Group: top}
		if part, ok := s.rels.Chart(el); ok {
			one.Geometry, one.Chart, one.Plot = "chart", part, plotOf(s.z, part)
		}
		s.pg.Shapes = append(s.pg.Shapes, one)
		return
	}
	s.pg.Tables = append(s.pg.Tables, model.Table{Box: box, Rows: tableRows(tbl), Looks: s.looks.table(tbl), ID: id})
}

// tableRows returns the text of each cell of a table, a row at a time.
func tableRows(tbl *ooxml.Node) [][]string {
	var rows [][]string
	for _, tr := range tbl.FindAll(ooxml.A, "tr") {
		row := []string{}
		for _, tc := range tr.FindAll(ooxml.A, "tc") {
			row = append(row, joined(paragraphsOf(tc), " "))
		}
		rows = append(rows, row)
	}
	return rows
}

// shape adds a picture, a line, a page-number frame, or a shape and its text.
func (s *slide) shape(el *ooxml.Node, m ooxml.Map, top, id string) {
	sp := el.Child("spPr")
	xf := sp.Child("xfrm")
	ph := placeholder(el)
	var box model.Box
	ok := false
	if xf != nil {
		box, ok = m.Box(xf)
	} else if ph != nil {
		box, ok = s.inherited(ph)
	}
	if !ok {
		return
	}
	geometry, geom := ooxml.Geometry(sp)
	switch {
	case el.Local == "pic":
		s.pg.Shapes = append(s.pg.Shapes, model.Shape{ID: id, Box: box, Turned: turned(box, xf), Kind: model.KindPicture, Group: top, Image: imageOf(el, s.images), Crop: cropOf(el), Look: s.looks.shape(el, sp, box)})
		return
	case xf != nil && isLine(el, geometry):
		s.pg.Lines = append(s.pg.Lines, s.looks.line(ooxml.LineOf(el, sp, xf, geom, id, box, geometry, top), el, sp))
		return
	}
	paras := paragraphsOf(el)
	if kind, _ := ph.Attr("type"); kind == "sldNum" || pageNumberOnly(paras) {
		s.pg.PageNumberBoxes = append(s.pg.PageNumberBoxes, box)
		return
	}
	if ph != nil && len(paras) == 0 {
		return // an empty placeholder draws nothing
	}
	text := joined(paras, "\n")
	filled, outlined := ooxml.Drawn(el, sp)
	shape := model.Shape{ID: id, Box: box, Turned: turned(box, xf), Kind: model.KindShape, Text: text, Geometry: geometry, Group: top, Image: fillImage(sp, s.images),
		FrameOnly: text != "" && (!filled && !outlined || ph != nil && geometry == ""), Stroke: ooxml.StrokeOf(el, sp, xf, geom, id, box, geometry, top), Look: s.looks.shape(el, sp, box)}
	if tip, ok := ooxml.Tip(box, xf, geom, geometry); ok {
		shape.Tip = &tip
	}
	addTextShape(s.pg, shape, paras)
}

// pageNumberOnly reports whether there are paragraphs and each holds the page-number field.
func pageNumberOnly(paras []ooxml.Para) bool {
	for _, para := range paras {
		if !para.PageNumber {
			return false
		}
	}
	return len(paras) > 0
}

// inherited returns the box of a placeholder with no position of its own: the layout's, then the master's.
func (s *slide) inherited(ph *ooxml.Node) (model.Box, bool) {
	idx, _ := ph.Attr("idx")
	for _, t := range s.above {
		for _, cand := range ooxml.Chosen(t) {
			cp := placeholder(cand)
			if cp == nil {
				continue
			}
			cidx, _ := cp.Attr("idx")
			if idx != "" && cidx == idx || cp.AttrOr("type", "body") == ph.AttrOr("type", "body") {
				if xf := cand.Child("spPr").Child("xfrm"); xf != nil {
					if box, ok := ooxml.Page().Box(xf); ok {
						return box, true
					}
				}
			}
		}
	}
	return model.Box{}, false
}

// backdropText adds the text of a shape of the layout or master that is not a placeholder.
func (s *slide) backdropText(el *ooxml.Node, m ooxml.Map) {
	switch {
	case el.Local == "grpSp":
		xf := el.Child("grpSpPr").Child("xfrm")
		if xf == nil {
			return
		}
		if box, ok := m.Box(xf); ok {
			for _, c := range ooxml.Chosen(el) {
				s.backdropText(c, m.Inside(xf, box))
			}
		}
	case el.Local == "sp" && placeholder(el) == nil:
		xf := el.Child("spPr").Child("xfrm")
		if xf == nil {
			return
		}
		box, ok := m.Box(xf)
		text := joined(paragraphsOf(el), "")
		if ok && text != "" {
			s.pg.BackdropTexts = append(s.pg.BackdropTexts, model.BoxText{Box: box, Text: text})
		}
	}
}

// backdrop adds the box of each thing the layout and master draw that is not a placeholder, at least a pixel each way.
func (s *slide) backdrop() {
	for _, t := range s.above {
		for _, el := range ooxml.Chosen(t) {
			switch el.Local {
			case "sp", "cxnSp", "pic", "grpSp", "graphicFrame":
			default:
				continue
			}
			if placeholder(el) != nil {
				continue
			}
			if xf := el.Within(ooxml.A, "xfrm"); xf != nil {
				if box, ok := ooxml.Page().Box(xf); ok {
					s.pg.Backdrop = append(s.pg.Backdrop, model.Box{X: box.X, Y: box.Y, W: math.Max(box.W, 1), H: math.Max(box.H, 1)})
				}
			}
		}
	}
}
