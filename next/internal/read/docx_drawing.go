package read

import (
	"math"
	"path"
	"strconv"
	"strings"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/ooxml"
)

// docxAnchor is one drawing of a docx: a picture, a shape, or a group, tied to the paragraph it stands in.
type docxAnchor struct {
	para         *docxPara
	inline       bool // it stands in its paragraph's line, as a character does
	w, h         float64
	across, down docxPlace
	breaks       int // page breaks the file asks for before it
	leaves       []*docxLeaf
	page         int // index into the pages, once placed
	x, y         float64
	seen         bool        // found on the drawn page, not worked out from the file
	half         *[2]float64 // of a picture found with one side of it unknown: where it is, NaN for what is unknown
}

// docxPlace is where the file puts a floating drawing, one way.
type docxPlace struct {
	from    string // "page", "margin", "column", "paragraph" and others
	align   string // "center" and others; "" when an offset is given
	offset  float64
	percent bool // offset is a part of what from names
}

// docxLeaf is one thing of a drawing. Its boxes count from the drawing's top left until the drawing is placed.
type docxLeaf struct {
	shape   *model.Shape // nil for a line
	line    *model.Line
	content *ooxml.Node // the text a textbox holds
	paras   []*docxPara
	inset   [4]float64 // left, top, right, bottom of a textbox
	stands  string     // where a textbox's text stands: "t", "ctr" or "b"
	raster  bool       // a picture a drawer may draw as one
	crop    [4]float64 // the parts of a picture cut off at its left, top, right and bottom
}

// move puts a leaf's boxes and points on the page.
func (l *docxLeaf) move(x, y float64) {
	at := func(b model.Box) model.Box { return model.Box{X: b.X + x, Y: b.Y + y, W: b.W, H: b.H} }
	point := func(p model.Point) model.Point { return model.Point{X: p.X + x, Y: p.Y + y} }
	if l.line != nil {
		l.line.Box = at(l.line.Box)
		for i := range l.line.Path {
			l.line.Path[i] = point(l.line.Path[i])
		}
		l.line.Ends = [2]model.Point{point(l.line.Ends[0]), point(l.line.Ends[1])}
		return
	}
	l.shape.Box = at(l.shape.Box)
	if l.shape.Turned != nil {
		b := at(*l.shape.Turned)
		l.shape.Turned = &b
	}
	if l.shape.Tip != nil {
		p := point(*l.shape.Tip)
		l.shape.Tip = &p
	}
}

// ident returns an id no other shape or table of the file has: files often give the same one to several.
func (b *docxBody) ident(id string) string {
	if id == "" {
		b.unid++
		id = "noid-" + strconv.Itoa(int(b.unid))
	}
	b.ids[id]++
	if n := b.ids[id]; n > 1 {
		return b.ident(id + "-" + strconv.Itoa(n))
	}
	return id
}

// drawing reads a w:drawing, w:pict or w:object of a run.
func (b *docxBody) drawing(el *ooxml.Node, p *docxPara) {
	if el.Local != "drawing" {
		b.vml(el, p)
		return
	}
	for _, d := range el.Kids() {
		if d.Local != "inline" && d.Local != "anchor" {
			continue
		}
		pr, ext := d.Child("docPr"), d.Child("extent")
		hidden, _ := pr.Attr("hidden")
		if hidden == "1" || hidden == "true" || ext == nil {
			continue
		}
		a := &docxAnchor{para: p, inline: d.Local == "inline", breaks: b.breaks,
			w: float64(ooxml.Int(ext.Must("cx"))) / ooxml.EMU, h: float64(ooxml.Int(ext.Must("cy"))) / ooxml.EMU}
		if !a.inline {
			a.across, a.down = placeOf(d, "positionH"), placeOf(d, "positionV")
		}
		id, _ := pr.Attr("id")
		for _, g := range d.Child("graphic").Child("graphicData").Kids() {
			b.drawn(g, a, id)
		}
		p.anchors = append(p.anchors, a)
	}
}

// placeOf reads a wp:positionH or wp:positionV. Word writes one given as a part of the page in an mc:AlternateContent.
func placeOf(anchor *ooxml.Node, name string) docxPlace {
	el := anchor.Child(name)
	for _, alt := range anchor.Kids() {
		if el == nil && alt.Local == "AlternateContent" {
			el = alt.Child("Choice").Child(name)
		}
	}
	from, _ := el.Attr("relativeFrom")
	out := docxPlace{from: from}
	for _, c := range el.Kids() {
		switch c.Local {
		case "align":
			out.align = strings.TrimSpace(c.Text)
		case "posOffset":
			out.offset = float64(ooxml.Int(c.Text)) / ooxml.EMU
		case "pctPosHOffset", "pctPosVOffset":
			out.offset, out.percent = float64(ooxml.Int(c.Text))/100000, true
		}
	}
	return out
}

// drawn reads what a drawing holds. Its box is the drawing's own, whatever its xfrm says.
func (b *docxBody) drawn(g *ooxml.Node, a *docxAnchor, id string) {
	box := model.Box{W: a.w, H: a.h}
	switch g.Local {
	case "wgp", "wpc":
		first := len(a.leaves)
		m := ooxml.Page()
		if xf := g.Child("grpSpPr").Child("xfrm"); xf != nil {
			m = m.Inside(xf, box)
		}
		names := map[string]string{}
		b.group(g, a, m, b.ident(id), names)
		for _, l := range a.leaves[first:] { // a line names what it is tied to by the id the file gives
			if l.line != nil {
				for i, c := range l.line.Connects {
					l.line.Connects[i] = names[c]
				}
			}
		}
	default:
		b.thing(g, a, box, g.Child("spPr").Child("xfrm"), b.ident(id), "")
	}
}

func (b *docxBody) group(g *ooxml.Node, a *docxAnchor, m ooxml.Map, top string, names map[string]string) {
	for _, el := range g.Kids() {
		switch el.Local {
		case "AlternateContent":
			b.group(el.Child("Choice"), a, m, top, names)
		case "grpSp", "wgp":
			xf := el.Child("grpSpPr").Child("xfrm")
			if xf == nil || hiddenChild(el) {
				continue
			}
			if box, ok := m.Box(xf); ok {
				b.group(el, a, m.Inside(xf, box), top, names)
			}
		case "wsp", "pic", "graphicFrame":
			xf := el.Child("spPr").Child("xfrm")
			if el.Local == "graphicFrame" {
				xf = el.Child("xfrm")
			}
			if xf == nil || hiddenChild(el) {
				continue
			}
			if box, ok := m.Box(xf); ok {
				given, _ := props(el).Attr("id")
				id := b.ident(given)
				if _, ok := names[given]; !ok && given != "" {
					names[given] = id
				}
				b.thing(el, a, box, xf, id, top)
			}
		}
	}
}

// props returns the element that names a thing of a group: cNvPr, its own child or its nvPicPr's.
func props(el *ooxml.Node) *ooxml.Node {
	if pr := el.Child("cNvPr"); pr != nil {
		return pr
	}
	if len(el.Kids()) == 0 {
		return nil
	}
	return el.Children[0].Child("cNvPr")
}

func hiddenChild(el *ooxml.Node) bool {
	hidden, _ := props(el).Attr("hidden")
	return hidden == "1" || hidden == "true"
}

// thing adds a picture, a line, a shape and its text, or a frame whose contents are not read.
func (b *docxBody) thing(el *ooxml.Node, a *docxAnchor, box model.Box, xf *ooxml.Node, id, group string) {
	l := &docxLeaf{}
	a.leaves = append(a.leaves, l)
	sp := el.Child("spPr")
	geometry, geom := ooxml.Geometry(sp)
	var turn *model.Box
	if xf != nil {
		turn = turned(box, xf)
	}
	switch {
	case el.Local == "pic":
		l.shape = &model.Shape{ID: id, Box: box, Turned: turn, Kind: model.KindPicture, Group: group, Image: imageOf(el, b.images), Crop: cropOf(el)}
		l.raster = !vector(l.shape.Image)
		src := el.Child("blipFill").Child("srcRect")
		for i, side := range []string{"l", "t", "r", "b"} {
			l.crop[i] = float64(ooxml.Int(src.AttrOr(side, "0"))) / 100000
		}
	case el.Local != "wsp":
		l.shape = &model.Shape{ID: id, Box: box, Kind: model.KindPicture, Group: group}
		if el.Local == "chart" || el.Within(ooxml.C, "chart") != nil {
			l.shape.Geometry = "chart"
			if b.charts != nil {
				l.shape.Chart, l.shape.Plot = b.charts(el)
			}
		}
	case ooxml.IsLineGeometry(geometry) || el.Child("cNvCnPr") != nil:
		ln := ooxml.LineOf(el, sp, xf, geom, id, box, geometry, group)
		l.line = &ln
	default:
		filled, outlined := ooxml.Drawn(el, sp)
		l.shape = &model.Shape{ID: id, Box: box, Turned: turn, Kind: model.KindShape, Geometry: geometry, Group: group, FrameOnly: !filled && !outlined,
			Stroke: ooxml.StrokeOf(el, sp, xf, geom, id, box, geometry, group)}
		if tip, ok := ooxml.Tip(box, xf, geom, geometry); ok {
			l.shape.Tip = &tip
		}
		l.content = el.Child("txbx").Child("txbxContent")
		body := el.Child("bodyPr")
		l.stands = body.AttrOr("anchor", "t")
		for i, side := range [][2]string{{"lIns", "91440"}, {"tIns", "45720"}, {"rIns", "91440"}, {"bIns", "45720"}} {
			l.inset[i] = float64(ooxml.Int(body.AttrOr(side[0], side[1]))) / ooxml.EMU
		}
	}
}

// vmlShapes are the elements of VML, the drawing of older files, that draw.
var vmlShapes = map[string]bool{"shape": true, "rect": true, "roundrect": true, "oval": true, "line": true, "group": true}

// vml reads a drawing written in VML.
func (b *docxBody) vml(el *ooxml.Node, p *docxPara) {
	for _, v := range el.Kids() {
		if !vmlShapes[v.Local] {
			continue
		}
		style := vmlStyle(v)
		box := model.Box{X: length(style["margin-left"]), Y: length(style["margin-top"]), W: length(style["width"]), H: length(style["height"])}
		var ends [2]model.Point
		if v.Local == "line" {
			ends = [2]model.Point{vmlPoint(v, "from", "0,0", length), vmlPoint(v, "to", "10,10", length)}
			box = around(ends)
		}
		a := &docxAnchor{para: p, inline: style["position"] != "absolute", breaks: b.breaks, w: box.W, h: box.H}
		a.across = docxPlace{from: vmlFrom(style["mso-position-horizontal-relative"], "column"), offset: box.X}
		a.down = docxPlace{from: vmlFrom(style["mso-position-vertical-relative"], "paragraph"), offset: box.Y}
		if at := style["mso-position-horizontal"]; at != "absolute" {
			a.across.align = at
		}
		if at := style["mso-position-vertical"]; at != "absolute" {
			a.down.align = at
		}
		p.anchors = append(p.anchors, a)
		for i := range ends {
			ends[i] = model.Point{X: ends[i].X - box.X, Y: ends[i].Y - box.Y}
		}
		b.vmlThing(v, a, model.Box{W: box.W, H: box.H}, ends, "")
	}
}

// vmlThing adds a group's members, a picture, a line, or a shape and its text. ends are a v:line's.
func (b *docxBody) vmlThing(v *ooxml.Node, a *docxAnchor, box model.Box, ends [2]model.Point, group string) {
	given, _ := v.Attr("id")
	id, style := b.ident(given), vmlStyle(v)
	if v.Local == "group" {
		if group == "" {
			group = id
		}
		origin, size := vmlPoint(v, "coordorigin", "0,0", number), vmlPoint(v, "coordsize", "1000,1000", number)
		if size.X <= 0 || size.Y <= 0 {
			return
		}
		at := func(p model.Point) model.Point {
			return model.Point{X: box.X + (p.X-origin.X)/size.X*box.W, Y: box.Y + (p.Y-origin.Y)/size.Y*box.H}
		}
		for _, el := range v.Kids() {
			if !vmlShapes[el.Local] {
				continue
			}
			if el.Local == "line" {
				ends := [2]model.Point{at(vmlPoint(el, "from", "0,0", number)), at(vmlPoint(el, "to", "10,10", number))}
				b.vmlThing(el, a, around(ends), ends, group)
				continue
			}
			css := vmlStyle(el)
			corner := model.Point{X: number(css["left"]), Y: number(css["top"])}
			from, to := at(corner), at(model.Point{X: corner.X + number(css["width"]), Y: corner.Y + number(css["height"])})
			b.vmlThing(el, a, around([2]model.Point{from, to}), ends, group)
		}
		return
	}
	l := &docxLeaf{}
	a.leaves = append(a.leaves, l)
	kind, _ := v.Attr("type")
	if connector := strings.HasSuffix(kind, "_t32"); connector || v.Local == "line" {
		if connector {
			ends = [2]model.Point{{X: box.X, Y: box.Y}, {X: box.Right(), Y: box.Bottom()}}
			if strings.Contains(style["flip"], "x") {
				ends[0].X, ends[1].X = ends[1].X, ends[0].X
			}
			if strings.Contains(style["flip"], "y") {
				ends[0].Y, ends[1].Y = ends[1].Y, ends[0].Y
			}
		}
		stroke := v.Child("stroke")
		startTip, startMark := ooxml.LineEnd(stroke.AttrOr("startarrow", "none"))
		endTip, endMark := ooxml.LineEnd(stroke.AttrOr("endarrow", "none"))
		l.line = &model.Line{ID: id, Box: box, Ends: ends, Path: ends[:], Group: group,
			Dashed: stroke.AttrOr("dashstyle", "solid") != "solid", Arrow: [2]bool{startTip, endTip}, Marks: [2]string{startMark, endMark}}
		return
	}
	l.shape = &model.Shape{ID: id, Box: box, Kind: model.KindShape, Group: group}
	if data := v.Child("imagedata"); data != nil {
		rid, _ := data.AttrNS(ooxml.R, "id")
		l.shape.Kind, l.shape.Image = model.KindPicture, b.images[rid]
		l.raster = !vector(l.shape.Image)
		return
	}
	l.shape.FrameOnly = off(v, "stroked") && off(v, "filled")
	l.content, l.stands, l.inset = v.Child("textbox").Child("txbxContent"), "t", [4]float64{9.6, 4.8, 9.6, 4.8}
}

// vector reports whether an image file is of a kind a layout draws as lines, so that it is in none of its pictures.
func vector(image string) bool {
	ext := strings.ToLower(path.Ext(image))
	return ext == ".emf" || ext == ".wmf"
}

func off(v *ooxml.Node, name string) bool {
	s := v.AttrOr(name, "t")
	return s == "f" || s == "false"
}

// around is the box two points are the corners of.
func around(ends [2]model.Point) model.Box {
	x, y := math.Min(ends[0].X, ends[1].X), math.Min(ends[0].Y, ends[1].Y)
	return model.Box{X: x, Y: y, W: math.Abs(ends[0].X - ends[1].X), H: math.Abs(ends[0].Y - ends[1].Y)}
}

// vmlStyle reads the CSS of a VML element.
func vmlStyle(v *ooxml.Node) map[string]string {
	out := map[string]string{}
	css, _ := v.Attr("style")
	for _, rule := range strings.Split(css, ";") {
		if k, val, ok := strings.Cut(rule, ":"); ok {
			out[strings.TrimSpace(k)] = strings.TrimSpace(val)
		}
	}
	return out
}

// vmlPoint reads an attribute that holds two values, as "10pt,20pt".
func vmlPoint(v *ooxml.Node, name, def string, read func(string) float64) model.Point {
	x, y, _ := strings.Cut(v.AttrOr(name, def), ",")
	return model.Point{X: read(strings.TrimSpace(x)), Y: read(strings.TrimSpace(y))}
}

// number reads a number with no unit; 0 for what is none.
func number(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	return f
}

// findLocal returns the first element below n with the local name, in whatever namespace.
func findLocal(n *ooxml.Node, local string) *ooxml.Node {
	for _, c := range n.Kids() {
		if c.Local == local {
			return c
		}
		if got := findLocal(c, local); got != nil {
			return got
		}
	}
	return nil
}

func vmlFrom(s, def string) string {
	switch s {
	case "", "text", "char", "line":
		return def
	}
	if side, ok := strings.CutSuffix(s, "-margin-area"); ok { // DrawingML's leftMargin and the others
		return side + "Margin"
	}
	return s
}

// length reads a CSS length in pixels; 0 for one it cannot.
func length(s string) float64 {
	for unit, px := range map[string]float64{"pt": 96.0 / 72, "in": 96, "cm": 96 / 2.54, "mm": 96 / 25.4, "px": 1} {
		if n, ok := strings.CutSuffix(s, unit); ok {
			return number(n) * px
		}
	}
	return 0
}
