package main

import (
	"fmt"
	"html"
	"math"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pytext"
	"github.com/marromugi/docslice/internal/sheetfacts"
)

// unit is a shape with its number.
type unit struct {
	n     int
	box   model.Box
	shape string // "" for a text that draws nothing of its own
	text  string
	image string
	tip   *model.Point
	shows string
	group string
	look  model.Look
}

func area(b model.Box) float64 { return math.Max(b.W, 1) * math.Max(b.H, 1) }

// inside is how much of a lies in b, 0 to 1.
func inside(a, b model.Box) float64 {
	a.W, a.H = math.Max(a.W, 1), math.Max(a.H, 1)
	w := math.Min(a.Right(), b.Right()) - math.Max(a.X, b.X)
	h := math.Min(a.Bottom(), b.Bottom()) - math.Max(a.Y, b.Y)
	if w <= 0 || h <= 0 {
		return 0
	}
	return w * h / area(a)
}

func (v *view) units() (out []unit) {
	for i, s := range v.shapes {
		u := unit{n: i + 1, box: s.Box, text: strings.TrimSpace(s.Text), image: s.Image, tip: s.Tip, shows: s.Shows, group: s.Group}
		if !s.FrameOnly && s.Kind != model.KindPicture {
			u.shape = s.Geometry
			if u.shape == "" {
				u.shape = "shape"
			}
		} else if s.Kind == model.KindPicture && u.image == "" {
			u.image = "picture"
		}
		if s.Look != nil {
			u.look = *s.Look
		}
		out = append(out, u)
	}
	return out
}

const slack = 1.0 // a pixel: what a drawing is off by when its sides are meant to meet

// holders are the shapes and pictures whose box has all of a shape's box in it, the smallest first.
func (v *view) holders(n int) (out []unit) {
	b := v.shapes[n-1].Box
	for _, u := range v.units() {
		o := u.box
		if u.n != n && (u.shape != "" || u.image != "") && area(o) > area(b) && o.X <= b.X+slack && o.Y <= b.Y+slack && o.Right() >= b.Right()-slack && o.Bottom() >= b.Bottom()-slack {
			out = append(out, u)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return area(out[i].box) < area(out[j].box) })
	return out
}

// markup is html.EscapeString, but for the marks the reader put around parts of the text.
func markup(s string) string { return styled.ReplaceAllString(html.EscapeString(s), "<$1>") }

var styled = regexp.MustCompile(`&lt;(/?(?:su[pb]|b|u))&gt;`)

func esc(s string) string {
	return strings.ReplaceAll(markup(strings.TrimSpace(flat(s))), "⏎", "<br>")
}

// edgeGap is how far a point is from the sides of a box, inside it or out.
func edgeGap(b model.Box, p model.Point) float64 {
	if d := gap(b, p); d > 0 {
		return d
	}
	return math.Min(math.Min(p.X-b.X, b.Right()-p.X), math.Min(p.Y-b.Y, b.Bottom()-p.Y))
}

// tied names the shape the file ties a line's end to, or those whose sides are nearest to it.
func (v *view) tied(ln model.Line, k int) (string, string) {
	label := func(u unit) string {
		t := []rune(strings.ReplaceAll(flat(pytext.Unmarked(u.text)), "⏎", ""))
		if len(t) > 14 {
			t = append(t[:14], '…')
		}
		return strings.TrimSpace(fmt.Sprintf("%d %s", u.n, html.EscapeString(string(t))))
	}
	units := v.units()
	if id := ln.Connects[k]; id != "" {
		if n := v.number[id]; n > 0 {
			return label(units[n-1]), ""
		}
		return "図形ではないもの（ファイルの id " + id + "）", ""
	}
	sort.SliceStable(units, func(i, j int) bool { return edgeGap(units[i].box, ln.Ends[k]) < edgeGap(units[j].box, ln.Ends[k]) })
	var said []string
	units = slices.DeleteFunc(units, func(u unit) bool { return u.shape == "comment" })
	for _, u := range units[:min(4, len(units))] {
		said = append(said, fmt.Sprintf("%s (%.0fpx)", label(u), edgeGap(u.box, ln.Ends[k])))
	}
	if len(said) == 0 {
		said = []string{"なし"}
	}
	return "?", strings.Join(said, ", ")
}

// cellsAt names the cells of a sheet a point lies in, or between.
func (v *view) cellsAt(p model.Point) string {
	c := v.page.Cells
	if c == nil {
		return ""
	}
	within := func(edges []float64, at float64) int {
		for i := 0; i+1 < len(edges); i++ {
			if edges[i] <= at && at < edges[i+1] {
				return i
			}
		}
		return -1
	}
	var out []string
	for _, dy := range []float64{-slack, slack} {
		for _, dx := range []float64{-slack, slack} {
			at := model.Cell{Row: within(c.Ys, p.Y+dy), Col: within(c.Xs, p.X+dx)}
			if at.Row < 0 || at.Col < 0 {
				continue
			}
			first, merged := c.Anchor(at)
			if !merged {
				first = at
			}
			last, merged := c.Merged.Get(first)
			if !merged {
				last = first
			}
			if name := sheetfacts.RangeName(model.Span{R1: first.Row, C1: first.Col, R2: last.Row, C2: last.Col}); !slices.Contains(out, name) {
				out = append(out, name)
			}
		}
	}
	return strings.Join(out, ", ")
}

func attr(name, said string) string {
	if said == "" {
		return ""
	}
	return " " + name + `="` + html.EscapeString(said) + `"`
}

func lookAttrs(k model.Look) string {
	out := attr("fill", k.Fill) + attr("line", k.Line) + attr("dash", k.LineDash) + attr("color", k.Color) + attr("colors", pieces(k.Colors, " "))
	if k.Bold {
		out += ` bold="yes"`
	}
	if k.Underlined {
		out += ` underline="yes"`
	}
	return out + attr("link", pieces(k.Links, " "))
}

const shapeLegend = "## 図形と線\n" +
	"位置は左上からのピクセル。at は RANGE に書ける番地。id は screenshot --ids の番号で、上から下への順。\n" +
	"shape は図形の種類で、text は枠も塗りも描かない文字。group はファイルのグループの番号。in は、範囲の全部が入る図形の id（小さい順）。\n" +
	"fill（塗り）、line（枠線）、color（文字の色）、link は、その図形自身に記録がある時だけ付く。黒い文字は色を書かない。\n" +
	"type=\"comment\" は、at のセルに付いたコメントやメモ。絵では、そのセルの右上の赤い三角だけが見える。shape の image は、塗りに使った画像。\n" +
	"chart はグラフで、中身はファイルに残っている題名、軸の題名、系列ごとの「項目: 値」。項目と値が無ければ、ファイルに残っていない。\n" +
	"線の from / to が ? の端は、つながりの記録がファイルに無い。near はその端に近い図形と、その辺までの距離。arrow は矢じりのある端。from-mark / to-mark は、その端に付いた丸（oval）かひし形（diamond）で、矢じりではない。from-at / to-at は、その端があるセル（境目にあれば両側）。"

// plotted writes what a chart is drawn from.
func plotted(p *model.Plot) string {
	var b strings.Builder
	if p.Title != "" {
		b.WriteString("    <title>" + esc(p.Title) + "</title>\n")
	}
	for _, a := range p.Axes {
		b.WriteString("    <axis>" + esc(a) + "</axis>\n")
	}
	for _, s := range p.Series {
		fmt.Fprintf(&b, "    <series%s>", attr("type", s.Kind)+attr("name", s.Name))
		for i, pt := range s.Points {
			if i > 0 {
				b.WriteString(" | ")
			}
			b.WriteString(strings.Trim(esc(pt[0])+": "+esc(pt[1]), ": "))
		}
		b.WriteString("</series>\n")
	}
	return b.String()
}

// markup writes each shape and line with what the file records of it.
func (v *view) markup() string {
	var b strings.Builder
	place := func(x model.Box) string {
		return fmt.Sprintf(`x="%.0f" y="%.0f" w="%.0f" h="%.0f"`, x.X, x.Y, x.W, x.H)
	}
	fmt.Fprintf(&b, "<page width=\"%.0f\" height=\"%.0f\">\n", v.page.Width, v.page.Height)
	for _, u := range v.units() {
		if !v.in(u.box) {
			continue
		}
		name, attrs := "shape", ""
		switch {
		case v.shapes[u.n-1].Kind == model.KindPicture:
			if name, attrs = "picture", attr("image", u.image); v.shapes[u.n-1].Geometry == "chart" {
				name, attrs = "chart", ""
			}
		case u.shape == "":
			name = "text"
		case u.shape != "shape":
			attrs = attr("type", u.shape)
		}
		if name == "shape" {
			attrs += attr("image", u.image)
		}
		attrs += attr("shows", u.shows)
		if u.tip != nil {
			attrs += fmt.Sprintf(` tip="%.0f,%.0f"`, u.tip.X, u.tip.Y)
		}
		if t := v.shapes[u.n-1].Turned; t != nil {
			attrs += fmt.Sprintf(` turned="%.0f,%.0f,%.0f,%.0f"`, t.X, t.Y, t.W, t.H)
		}
		var in []string
		for _, h := range v.holders(u.n) {
			in = append(in, fmt.Sprint(h.n))
		}
		attrs += attr("group", u.group) + attr("in", strings.Join(in, ",")) + lookAttrs(u.look)
		fmt.Fprintf(&b, `  <%s id="%d" at="%s" %s%s`, name, u.n, v.at(u.box), place(u.box), attrs)
		if plot := v.shapes[u.n-1].Plot; plot != nil {
			b.WriteString(">\n" + plotted(plot) + "  </chart>\n")
		} else if u.text == "" {
			b.WriteString("/>\n")
		} else {
			b.WriteString(">" + esc(u.text) + "</" + name + ">\n")
		}
	}
	for i, ln := range v.page.Lines {
		if !v.in(ln.Box) {
			continue
		}
		from, fromNear := v.tied(ln, 0)
		to, toNear := v.tied(ln, 1)
		attrs := fmt.Sprintf(`from="%s" to="%s"`, from, to)
		if fromNear != "" {
			attrs += fmt.Sprintf(` from-near="%s"`, fromNear)
		}
		if toNear != "" {
			attrs += fmt.Sprintf(` to-near="%s"`, toNear)
		}
		attrs += attr("from-at", v.cellsAt(ln.Ends[0])) + attr("to-at", v.cellsAt(ln.Ends[1]))
		attrs += fmt.Sprintf(` arrow="%s"`, map[[2]bool]string{{false, true}: "to", {true, false}: "from", {true, true}: "both", {false, false}: "none"}[ln.Arrow])
		attrs += attr("from-mark", ln.Marks[0]) + attr("to-mark", ln.Marks[1])
		if ln.Dashed {
			attrs += ` dashed="yes"`
		}
		attrs += attr("color", ln.Color) + attr("group", ln.Group)
		var points []string
		for _, p := range path(ln) {
			points = append(points, fmt.Sprintf("%.0f,%.0f", p.X, p.Y))
		}
		fmt.Fprintf(&b, "  <line id=\"L%d\" %s path=\"%s\"/>\n", i+1, attrs, strings.Join(points, " "))
	}
	b.WriteString("</page>\n")
	return b.String()
}
