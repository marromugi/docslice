package ooxml

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pytext"
)

// EMU is how many English Metric Units a CSS pixel is.
const EMU = 9525.0

// IsLineGeometry reports whether a preset shape is a line.
func IsLineGeometry(geometry string) bool {
	return geometry == "line" || geometry == "straightConnector1"
}

// A product that is then added to is written float64(a*b): the conversion keeps the two steps apart, so the
// result does not depend on whether the machine has a fused multiply-add.

// Map takes a group's EMU to pixels; a group nests one inside another.
type Map struct{ sx, sy, tx, ty float64 }

// Page is the map of what lies on the page itself, in no group.
func Page() Map { return Map{sx: 1 / EMU, sy: 1 / EMU} }

// Box returns the box an xfrm gives before turning, and whether it gives one. In a map whose scales differ, a turn
// that lays it Sideways keeps its center and takes the scales swapped: its width scales down and its height across.
func (m Map) Box(xfrm *Node) (model.Box, bool) {
	off, ext := xfrm.Child("off"), xfrm.Child("ext")
	if off == nil || ext == nil {
		return model.Box{}, false
	}
	x, y := float64(Int(off.Must("x"))), float64(Int(off.Must("y")))
	w, h := float64(Int(ext.Must("cx"))), float64(Int(ext.Must("cy")))
	if m.sx == m.sy || !Sideways(xfrm) {
		return model.Box{X: m.tx + float64(x*m.sx), Y: m.ty + float64(y*m.sy), W: w * m.sx, H: h * m.sy}, true
	}
	cx, cy := m.tx+float64((x+w/2)*m.sx), m.ty+float64((y+h/2)*m.sy)
	return model.Box{X: cx - float64(w*m.sy)/2, Y: cy - float64(h*m.sx)/2, W: w * m.sy, H: h * m.sx}, true
}

// Inside returns the map of what lies in the group whose xfrm and box are given.
func (m Map) Inside(xfrm *Node, box model.Box) Map {
	off, ext := xfrm.Child("chOff"), xfrm.Child("chExt")
	if off == nil || ext == nil {
		return m
	}
	or1 := func(n int) float64 {
		if n == 0 {
			return 1
		}
		return float64(n)
	}
	sx, sy := box.W/or1(Int(ext.Must("cx"))), box.H/or1(Int(ext.Must("cy")))
	return Map{sx: sx, sy: sy, tx: box.X - float64(float64(Int(off.Must("x")))*sx), ty: box.Y - float64(float64(Int(off.Must("y")))*sy)}
}

// Para is a paragraph of a text body that has text.
type Para struct {
	Text       string
	Level      int
	PageNumber bool // it holds the page-number field
}

// Paragraphs returns the paragraphs of a text body that have text. The text carries the marks of pytext.Marked: a
// run's own strike and baseline, over those of its level in the body's list style.
func Paragraphs(tx *Node) []Para {
	var out []Para
	var all [][]pytext.Run
	styles := tx.Child("lstStyle")
	for _, p := range tx.FindAll(A, "p") {
		var runs []pytext.Run
		number := false
		level := 0
		if ppr := p.Child("pPr"); ppr != nil {
			level = Int(ppr.AttrOr("lvl", "0"))
		}
		base := runMarks(styles.Child("lvl"+strconv.Itoa(level+1)+"pPr").Child("defRPr"), pytext.Marks{})
		for _, r := range p.Children {
			switch r.Local {
			case "r", "fld":
				text := ""
				if t := r.Child("t"); t != nil {
					text = t.Text
				}
				runs = append(runs, pytext.Run{Text: text, Marks: runMarks(r.Child("rPr"), base)})
				if kind, _ := r.Attr("type"); r.Local == "fld" && kind == "slidenum" {
					number = true
				}
			case "br":
				runs = append(runs, pytext.Run{Text: "\n"})
			}
		}
		all = append(all, runs)
		out = append(out, Para{Level: level, PageNumber: number})
	}
	pytext.Uneven(all)
	kept := out[:0]
	for i, p := range out {
		if p.Text = pytext.Strip(pytext.Marked(all[i])); p.Text != "" {
			kept = append(kept, p)
		}
	}
	if len(kept) == 0 {
		return nil
	}
	return kept
}

// runMarks returns the marks a run's properties set, over those it inherits.
func runMarks(rpr *Node, base pytext.Marks) pytext.Marks {
	if rpr == nil {
		return base
	}
	out := base
	if strike, ok := rpr.Attr("strike"); ok {
		out.Struck = strike != "noStrike"
	}
	if b, ok := rpr.Attr("b"); ok {
		out.Bold = b == "1" || b == "true"
	}
	if u, ok := rpr.Attr("u"); ok {
		out.Underlined = u != "none"
	}
	if shift, ok := rpr.Attr("baseline"); ok {
		n := Int(shift)
		out.Raised, out.Lowered = n > 0, n < 0
	}
	return out
}

// Texts returns the texts of the paragraphs.
func Texts(paras []Para) []string {
	out := make([]string, len(paras))
	for i, p := range paras {
		out[i] = p.Text
	}
	return out
}

// Ident returns the id the file gives a shape, and whether it gives one.
func Ident(el *Node) (string, bool) {
	if len(el.Children) == 0 {
		return "", false
	}
	return el.Children[0].Child("cNvPr").Attr("id")
}

// Hidden reports whether the file hides a shape or group: its cNvPr's hidden is true, written 1 or true.
func Hidden(el *Node) bool {
	if len(el.Children) == 0 {
		return false
	}
	hidden, _ := el.Children[0].Child("cNvPr").Attr("hidden")
	return hidden == "1" || hidden == "true"
}

// pi is a variable so that degree is worked out in float64, as the angles of the files' lines were settled with.
var pi float64 = math.Pi
var degree = pi / 180

// Turn returns an xfrm's rotation in radians; 0 for a nil xfrm.
func Turn(xfrm *Node) float64 {
	return float64(Int(xfrm.AttrOr("rot", "0"))) / 60000 * degree
}

// Sideways reports whether an xfrm's turn, in [45°, 135°) or [225°, 315°), lays it on its side: Excel saves its
// anchor with width and height swapped about the same center, and a group scales it as it lies (Map.Box).
func Sideways(xfrm *Node) bool {
	turn := Int(xfrm.AttrOr("rot", "0")) % (180 * 60000)
	if turn < 0 {
		turn += 180 * 60000
	}
	return turn >= 45*60000 && turn < 135*60000
}

// adjustments returns the adjustments a preset geometry is given, each as a part of the shape's width or height.
func adjustments(geom *Node) map[string]float64 {
	out := map[string]float64{}
	for _, gd := range geom.All(A, "gd") {
		f := strings.Fields(gd.Must("fmla"))
		if len(f) < 2 {
			Fail("an adjustment is written %q", gd.Must("fmla"))
		}
		out[gd.Must("name")] = float64(Int(f[1])) / 100000
	}
	return out
}

// linePoints returns the points a line runs through, start to end, after its flips and rotation.
// xfrm may be nil: the line is then neither flipped nor turned.
func linePoints(box model.Box, xfrm *Node, geometry string, adjust map[string]float64) []model.Point {
	w, h := box.W, box.H
	a := func(k string) float64 {
		if v, ok := adjust[k]; ok {
			return v
		}
		return 0.5
	}
	pt := func(x, y float64) model.Point { return model.Point{X: x, Y: y} }
	var bends []model.Point
	switch geometry {
	case "bentConnector2":
		bends = []model.Point{pt(0, 0), pt(w, 0), pt(w, h)}
	case "bentConnector3":
		bends = []model.Point{pt(0, 0), pt(a("adj1")*w, 0), pt(a("adj1")*w, h), pt(w, h)}
	case "bentConnector4":
		bends = []model.Point{pt(0, 0), pt(a("adj1")*w, 0), pt(a("adj1")*w, a("adj2")*h), pt(w, a("adj2")*h), pt(w, h)}
	default:
		bends = []model.Point{pt(0, 0), pt(w, h)}
	}
	out := make([]model.Point, 0, len(bends))
	for _, p := range bends {
		out = append(out, onPage(box, xfrm, p))
	}
	return out
}

// tailed is each callout whose tail ends at adj1 and adj2 from its centre, each a part of the width or height, with
// the values its preset gives when the file leaves them out.
var tailed = map[string][2]float64{
	"wedgeRectCallout":      {-0.20833, 0.625},
	"wedgeRoundRectCallout": {-0.20833, 0.625},
	"wedgeEllipseCallout":   {-0.20833, 0.625},
	"cloudCallout":          {-0.20833, 0.625},
}

// Tip returns where a callout's tail ends on the page, and false for a shape that is not such a callout or whose tail
// ends inside its own box. geom is the preset's element, as Geometry returns it; xfrm may be nil.
func Tip(box model.Box, xfrm, geom *Node, geometry string) (model.Point, bool) {
	given, ok := tailed[geometry]
	if !ok {
		return model.Point{}, false
	}
	adjust := map[string]float64{}
	if geom != nil {
		adjust = adjustments(geom)
	}
	for i, k := range []string{"adj1", "adj2"} {
		if v, ok := adjust[k]; ok {
			given[i] = v
		}
	}
	if math.Abs(given[0]) <= 0.5 && math.Abs(given[1]) <= 0.5 {
		return model.Point{}, false
	}
	return onPage(box, xfrm, model.Point{X: box.W * (0.5 + given[0]), Y: box.H * (0.5 + given[1])}), true
}

// onPage returns where a point given in a shape's own box, from its top left, lies on the page once the shape is
// flipped and turned. xfrm may be nil: the shape is then neither flipped nor turned.
func onPage(box model.Box, xfrm *Node, p model.Point) model.Point {
	w, h := box.W, box.H
	rad := Turn(xfrm)
	cos, sin := math.Cos(rad), math.Sin(rad)
	flipH, _ := xfrm.Attr("flipH")
	flipV, _ := xfrm.Attr("flipV")
	px, py := p.X, p.Y
	if flipH == "1" {
		px = w - px
	}
	if flipV == "1" {
		py = h - py
	}
	dx, dy := px-w/2, py-h/2
	return model.Point{
		X: box.X + w/2 + float64(dx*cos) - float64(dy*sin),
		Y: box.Y + h/2 + float64(dx*sin) + float64(dy*cos),
	}
}

// painted reports whether a shape's properties (or its line's) give it a fill.
func painted(holder *Node) bool {
	for _, k := range []string{"solidFill", "gradFill", "blipFill", "pattFill"} {
		if holder.Child(k) != nil {
			return true
		}
	}
	return false
}

// Drawn reports whether a shape is filled and whether it is outlined: by its own properties, or by its style where
// the properties do not say there is none.
func Drawn(el, sp *Node) (filled, outlined bool) {
	style := el.Child("style")
	ref := func(k string) bool {
		r := style.Child(k)
		return r != nil && r.AttrOr("idx", "0") != "0"
	}
	ln := sp.Child("ln")
	filled = painted(sp) || sp.Child("noFill") == nil && ref("fillRef")
	outlined = painted(ln) || ln.Child("noFill") == nil && ref("lnRef")
	return filled, outlined
}

// OpenPath returns the points of a freeform drawn as one open stroke — one path that is not closed, not filled, and
// made only of straight and curved runs — as parts of the shape's width and height, and whether it is one. A curve
// is taken as the straight run to where it ends.
func OpenPath(sp *Node) ([]model.Point, bool) {
	paths := sp.Child("custGeom").Child("pathLst").FindAll(A, "path")
	if len(paths) != 1 {
		return nil, false
	}
	path := paths[0]
	ext := sp.Child("xfrm").Child("ext") // with no size of its own, a path is measured in the shape's
	w, okW := number(path.AttrOr("w", ext.AttrOr("cx", "0")))
	h, okH := number(path.AttrOr("h", ext.AttrOr("cy", "0")))
	if !okW || !okH {
		return nil, false
	}
	filled := path.AttrOr("fill", "norm") != "none" && sp.Child("noFill") == nil
	if filled || w == 0 && h == 0 {
		return nil, false
	}
	var out []model.Point
	for _, step := range path.Kids() {
		pts := step.FindAll(A, "pt")
		switch {
		case step.Local == "moveTo" && len(out) == 0, step.Local == "lnTo", step.Local == "cubicBezTo", step.Local == "quadBezTo":
		default:
			return nil, false // a second stroke, a close, an arc
		}
		if len(pts) == 0 {
			return nil, false
		}
		p := pts[len(pts)-1]
		x, okX := number(p.AttrOr("x", "0"))
		y, okY := number(p.AttrOr("y", "0"))
		if !okX || !okY {
			return nil, false // a point a guide names
		}
		out = append(out, model.Point{X: part(x, w), Y: part(y, h)})
	}
	return out, len(out) >= 2
}

// number reads a finite number, and whether it is one: a path's point may name a guide instead, and a guide may be
// called Inf or NaN.
func number(s string) (float64, bool) {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return f, err == nil && !math.IsNaN(f) && !math.IsInf(f, 0)
}

func part(v, of float64) float64 {
	if of == 0 {
		return 0
	}
	return v / of
}

// StrokeOf returns the line a shape draws when it is an open freeform or a block arrow, and nil otherwise. A block
// arrow runs from the middle of its tail to its tip. Its points are on the page, turned and flipped as the shape is.
func StrokeOf(el, sp, xfrm, geom *Node, id string, box model.Box, geometry, group string) *model.Line {
	if xfrm == nil {
		return nil
	}
	if geometry == "custom" {
		if _, ok := OpenPath(sp); !ok {
			return nil
		}
		ln := LineOf(el, sp, xfrm, geom, id, box, geometry, group)
		return &ln
	}
	w, h := box.W, box.H
	var from, to model.Point // in the shape's own box, before it is turned
	switch geometry {
	case "rightArrow", "notchedRightArrow", "stripedRightArrow":
		from, to = model.Point{X: 0, Y: h / 2}, model.Point{X: w, Y: h / 2}
	case "leftArrow":
		from, to = model.Point{X: w, Y: h / 2}, model.Point{X: 0, Y: h / 2}
	case "downArrow":
		from, to = model.Point{X: w / 2, Y: 0}, model.Point{X: w / 2, Y: h}
	case "upArrow":
		from, to = model.Point{X: w / 2, Y: h}, model.Point{X: w / 2, Y: 0}
	default:
		return nil
	}
	a, b := onPage(box, xfrm, from), onPage(box, xfrm, to)
	x, y := math.Min(a.X, b.X), math.Min(a.Y, b.Y)
	return &model.Line{ID: id, Box: model.Box{X: x, Y: y, W: math.Max(a.X, b.X) - x, H: math.Max(a.Y, b.Y) - y},
		Ends: [2]model.Point{a, b}, Path: []model.Point{a, b}, Arrow: [2]bool{false, true}, Group: group}
}

// LineOf reads a line or connector: its path, what its ends are tied to, and how it is drawn.
func LineOf(el, sp, xfrm, geom *Node, id string, box model.Box, geometry, group string) model.Line {
	ln := sp.Child("ln")
	dash := ln.Child("prstDash")
	end := func(k string) string {
		e := ln.Child(k)
		if e == nil {
			return "none"
		}
		return e.AttrOr("type", "none")
	}
	headTip, headMark := LineEnd(end("headEnd"))
	tailTip, tailMark := LineEnd(end("tailEnd"))
	tied := func(k string) string {
		v, _ := el.Within(A, k).Attr("id")
		return v
	}
	adjust := map[string]float64{}
	if geom != nil {
		adjust = adjustments(geom)
	}
	pts := linePoints(box, xfrm, geometry, adjust)
	if rel, ok := OpenPath(sp); geometry == "custom" && ok {
		pts = pts[:0]
		for _, p := range rel {
			pts = append(pts, onPage(box, xfrm, model.Point{X: p.X * box.W, Y: p.Y * box.H}))
		}
	}
	dashed := false
	if dash != nil {
		v, _ := dash.Attr("val")
		dashed = v != "solid"
	}
	return model.Line{ID: id, Box: box, Ends: [2]model.Point{pts[0], pts[len(pts)-1]}, Path: pts, Group: group,
		Connects: [2]string{tied("stCxn"), tied("endCxn")}, Dashed: dashed, Arrow: [2]bool{headTip, tailTip}, Marks: [2]string{headMark, tailMark}}
}

// LineEnd returns whether a line end of the given type is an arrowhead, and the mark it is when it is an oval or a diamond.
func LineEnd(kind string) (arrow bool, mark string) {
	switch kind {
	case "none":
		return false, ""
	case "oval", "diamond":
		return false, kind
	}
	return true, ""
}

// Geometry returns the name of a shape's preset geometry, "custom" for one drawn by its own path, or "" for none,
// and the preset's element.
func Geometry(sp *Node) (string, *Node) {
	if geom := sp.Child("prstGeom"); geom != nil {
		name, _ := geom.Attr("prst")
		return name, geom
	}
	if sp.Child("custGeom") != nil {
		return "custom", nil
	}
	return "", nil
}

// a14 is the namespace of Office 2010's drawing additions, among them the cameraTool that marks a linked picture.
const a14 = "http://schemas.microsoft.com/office/drawing/2010/main"

// The shapes the drawing and the facts read, and what holds them: a sheet's anchors and a group.
var (
	shapes  = map[string]bool{"sp": true, "cxnSp": true, "pic": true, "graphicFrame": true}
	holders = map[string]bool{"twoCellAnchor": true, "oneCellAnchor": true, "absoluteAnchor": true, "grpSp": true}
)

// holdsShape reports whether n holds one of shapes, itself or in what holds them. An mc:AlternateContent holds one
// when any of its branches does, since Chosen takes a Choice that holds one before the Fallback. It looks at each
// element below n once.
func holdsShape(n *Node) bool {
	return slices.ContainsFunc(n.Kids(), func(k *Node) bool {
		switch {
		case shapes[k.Local]:
			return true
		case holders[k.Local]:
			return holdsShape(k)
		case k.Local == "AlternateContent":
			return slices.ContainsFunc(k.Kids(), func(b *Node) bool { return (b.Local == "Choice" || b.Local == "Fallback") && holdsShape(b) })
		}
		return false
	})
}

// Chosen returns n's child elements with each mc:AlternateContent among them replaced by the elements its chosen
// branch holds, chosen the same way: its first Choice that holds a shape, itself or in an anchor, group or branch, else
// its Fallback. The facts and the drawing both read a drawing's elements through it, so the two show the same branch.
func Chosen(n *Node) []*Node {
	var out []*Node
	for _, el := range n.Kids() {
		if el.Local != "AlternateContent" {
			out = append(out, el)
			continue
		}
		var pick *Node
		for _, c := range el.Children {
			if c.Local == "Choice" && holdsShape(c) {
				pick = c
				break
			}
		}
		if pick == nil {
			pick = el.Child("Fallback")
		}
		out = append(out, Chosen(pick)...)
	}
	return out
}

// LinkedRange returns the range of cells a linked picture shows, as the file writes it; "" for any other picture.
func LinkedRange(pic *Node) string {
	ref, _ := pic.Within(a14, "cameraTool").Attr("cellRange")
	return ref
}
