package read

import (
	"math"
	"strconv"
	"strings"

	"github.com/marromugi/docslice/internal/draw/sheetsvg"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/ooxml"
	"github.com/marromugi/docslice/internal/pytext"
)

// looks reads how the file says shapes look. A nil one reads nothing; there is one only with pytext.Emphasis set.
type looks struct {
	theme sheetsvg.Theme
	links map[string]string
}

func slideLooks(z *ooxml.Zip, part, master string) *looks {
	if !pytext.Emphasis {
		return nil
	}
	l := &looks{links: z.LinksOf(part), theme: sheetsvg.Theme{}}
	if theme := z.RelsOf(master).First("theme"); master != "" && theme != "" {
		l.theme = sheetsvg.ThemeColors(z, theme)
		named := sheetsvg.Theme{}
		for k, v := range l.theme {
			named[k] = v
		}
		for _, k := range []string{"bg1", "tx1", "bg2", "tx2"} { // the master says which theme color each stands for
			if name, ok := z.Tree(master).Child("clrMap").Attr(k); ok {
				l.theme[k] = named[name]
			}
		}
	}
	return l
}

func sheetLooks(z *ooxml.Zip, drawing string) *looks {
	if !pytext.Emphasis {
		return nil
	}
	l := &looks{links: z.LinksOf(drawing), theme: sheetsvg.Theme{}}
	if theme := z.RelsOf("xl/workbook.xml").First("theme"); theme != "" {
		l.theme = sheetsvg.ThemeColors(z, theme)
	}
	return l
}

// paint is what a shape's properties, or its line's, say of its color; "" when they say nothing.
func (l *looks) paint(holder *ooxml.Node) string {
	if c, ok := sheetsvg.DrawingColor(holder.Child("solidFill"), l.theme); ok {
		return c
	}
	for k, said := range map[string]string{"noFill": "none", "gradFill": "gradient", "blipFill": "picture", "pattFill": "pattern"} {
		if holder.Child(k) != nil {
			return said
		}
	}
	return ""
}

// styled is the color a shape's style gives. Only the first fill and the lines of a theme take the color as it is.
func (l *looks) styled(el *ooxml.Node, name string) string {
	ref := el.Child("style").Child(name)
	idx := ref.AttrOr("idx", "0")
	if ref == nil || idx == "0" || idx == "none" && name != "fontRef" || name == "fillRef" && idx != "1" {
		return ""
	}
	c, _ := sheetsvg.DrawingColor(ref, l.theme)
	return c
}

func (l *looks) line(ln model.Line, el, sp *ooxml.Node) model.Line {
	if l != nil {
		if ln.Color = l.paint(sp.Child("ln")); ln.Color == "" {
			ln.Color = l.styled(el, "lnRef")
		}
	}
	return ln
}

func (l *looks) shape(el, sp *ooxml.Node, box model.Box) *model.Look {
	if l == nil {
		return nil
	}
	k := &model.Look{Fill: l.paint(sp), Line: l.paint(sp.Child("ln"))}
	k.Turn = ooxml.Turn(sp.Child("xfrm")) * 180 / math.Pi
	k.Width = float64(ooxml.Int(sp.Child("ln").AttrOr("w", "0"))) / 12700
	if el.Local != "pic" {
		var known bool
		if k.Path, k.Mirror, k.Open, known = sheetsvg.Outline(sp, box.W, box.H); !known {
			k.Path = ""
		}
		if k.Fill == "" {
			k.Fill = l.styled(el, "fillRef")
		}
		if k.Line == "" {
			k.Line = l.styled(el, "lnRef")
		}
	}
	if k.Line != "" && k.Line != "none" {
		if d := sp.Child("ln").Child("prstDash").AttrOr("val", "solid"); d != "solid" {
			k.LineDash = d
		}
	}
	if len(el.Children) > 0 {
		if to := l.target(el.Children[0].Child("cNvPr").Child("hlinkClick")); to != "" {
			k.Links = append(k.Links, model.Piece{Says: to})
		}
	}
	l.text(k, el.Child("txBody"), l.styled(el, "fontRef"))
	return k
}

// target is where a link goes, as the file writes it; "" for none.
func (l *looks) target(link *ooxml.Node) string {
	if link == nil {
		return ""
	}
	id, _ := link.AttrNS(ooxml.R, "id")
	if to := l.links[id]; to != "" {
		return to
	}
	action, _ := link.Attr("action")
	return action
}

// text adds the colors, the emphasis all of it has, and the links of a text body.
func (l *looks) text(k *model.Look, tx *ooxml.Node, color string) {
	if tx == nil {
		return
	}
	k.Stands = map[string]string{"t": "top", "ctr": "center", "b": "bottom"}[tx.Child("bodyPr").AttrOr("anchor", "")]
	said, bold, under := false, true, true
	var colors, links []model.Piece
	for _, p := range tx.FindAll(ooxml.A, "p") {
		for _, r := range p.Children {
			if r.Local != "r" && r.Local != "fld" || r.Child("t") == nil || strings.TrimSpace(r.Child("t").Text) == "" {
				continue
			}
			t, rpr := r.Child("t").Text, r.Child("rPr")
			if !said {
				k.Align = map[string]string{"l": "left", "ctr": "center", "r": "right", "just": "justify"}[p.Child("pPr").AttrOr("algn", "")]
				k.Size = float64(ooxml.Int(rpr.AttrOr("sz", "0"))) / 100
			}
			c := l.paint(rpr)
			if c == "" {
				c = color
			}
			if c == "#000000" {
				c = ""
			}
			colors = model.Add(colors, t, c)
			links = model.Add(links, t, l.target(rpr.Child("hlinkClick")))
			b, u := rpr.AttrOr("b", "0"), rpr.AttrOr("u", "none")
			said, bold, under = true, bold && (b == "1" || b == "true"), under && u != "none"
		}
	}
	k.Bold, k.Underlined = said && bold, said && under
	if len(colors) == 1 {
		k.Color = colors[0].Says
	} else {
		k.Colors = told(colors)
	}
	k.Links = append(k.Links, told(links)...)
}

// told leaves out the parts nothing is said of.
func told(all []model.Piece) (out []model.Piece) {
	for _, p := range all {
		if p.Says != "" {
			out = append(out, p)
		}
	}
	return out
}

func (l *looks) table(tbl *ooxml.Node) [][]*model.Look {
	if l == nil {
		return nil
	}
	var out [][]*model.Look
	for _, tr := range tbl.FindAll(ooxml.A, "tr") {
		row := []*model.Look{}
		for _, tc := range tr.FindAll(ooxml.A, "tc") {
			k := &model.Look{Fill: l.paint(tc.Child("tcPr")), Cols: ooxml.Int(tc.AttrOr("gridSpan", "1")), Rows: ooxml.Int(tc.AttrOr("rowSpan", "1"))}
			for _, side := range []string{"hMerge", "vMerge"} {
				v := tc.AttrOr(side, "0")
				k.Covered = k.Covered || v == "1" || v == "true"
			}
			l.text(k, tc.Child("txBody"), "")
			row = append(row, k)
		}
		out = append(out, row)
	}
	return out
}

// cellLooks reads how the file says cells look; nil as looks is.
type cellLooks struct {
	theme        sheetsvg.Theme
	fills, fonts []*ooxml.Node
}

func (x *xlsx) cellLooks(st *ooxml.Node) *cellLooks {
	if !pytext.Emphasis {
		return nil
	}
	l := &cellLooks{theme: sheetsvg.Theme{}, fills: st.Find(ooxml.X, "fills").Kids(), fonts: st.Find(ooxml.X, "fonts").Kids()}
	if theme := x.z.RelsOf("xl/workbook.xml").First("theme"); theme != "" {
		l.theme = sheetsvg.ThemeColors(x.z, theme)
	}
	return l
}

func (l *cellLooks) read(c *model.Cells, at model.Cell, el, xf *ooxml.Node, b *book) {
	if l == nil {
		return
	}
	var k model.Look
	if i := ooxml.Int(xf.AttrOr("fillId", "0")); i > 1 && i < len(l.fills) { // the first two are no fill and a default no cell is given
		p := l.fills[i].Child("patternFill")
		switch kind := p.AttrOr("patternType", "none"); {
		case l.fills[i].Child("gradientFill") != nil:
			k.Fill = "gradient"
		case kind == "solid":
			k.Fill, _ = sheetsvg.SheetColor(p.Child("fgColor"), l.theme)
		case kind != "none":
			k.Fill = "pattern"
		}
	}
	align := xf.Child("alignment")
	k.Align = align.AttrOr("horizontal", "")
	if (k.Align == "" || k.Align == "general") && holdsNumber(el) {
		k.Align = "right" // where a sheet shows a number it is told nothing of
	}
	k.Stands = align.AttrOr("vertical", "")
	wrap := align.AttrOr("wrapText", "0")
	k.Wrap = wrap == "1" || wrap == "true"

	var rs []run
	if v := el.Find(ooxml.X, "v"); el.AttrOr("t", "") == "s" && v != nil {
		rs = b.shared[ooxml.Int(v.Text)]
	} else if el.AttrOr("t", "") == "inlineStr" {
		rs = runs(el.Find(ooxml.X, "is"))
	} else if v != nil && v.Text != "" {
		rs = []run{{text: v.Text}}
	}
	font := l.fonts[ooxml.Int(xf.AttrOr("fontId", "0"))]
	k.Size, _ = strconv.ParseFloat(font.Child("sz").AttrOr("val", "0"), 64)
	bold, under, said := true, true, false
	var colors []model.Piece
	for _, r := range rs {
		if pytext.Strip(r.text) == "" {
			continue
		}
		f := font
		if r.rPr != nil {
			f = r.rPr
		}
		m := fontMarks(f)
		bold, under, said = bold && m.Bold, under && m.Underlined, true
		color, _ := sheetsvg.SheetColor(f.Child("color"), l.theme)
		if color == "#000000" {
			color = ""
		}
		colors = model.Add(colors, r.text, color)
	}
	k.Bold, k.Underlined = said && bold, said && under
	if len(colors) == 1 {
		k.Color = colors[0].Says
	} else {
		k.Colors = told(colors)
	}
	if k.Fill != "" || k.Color != "" || k.Colors != nil || k.Bold || k.Underlined || k.Align != "" || k.Wrap || k.Stands != "" || k.Size != 0 && k.Size != 11 {
		c.Looks.Set(at, k)
	}
}

func (l *cellLooks) links(c *model.Cells, z *ooxml.Zip, part string, ws *ooxml.Node) {
	if l == nil {
		return
	}
	to := z.LinksOf(part)
	for _, h := range ws.Find(ooxml.X, "hyperlinks").Kids() {
		id, _ := h.AttrNS(ooxml.R, "id")
		where := to[id]
		if in := h.AttrOr("location", ""); in != "" {
			where += "#" + in
		}
		first, _, _ := strings.Cut(h.Must("ref"), ":")
		at := cellAt(first)
		k, _ := c.Looks.Get(at)
		k.Links = append(k.Links, model.Piece{Says: where})
		c.Looks.Set(at, k)
	}
}

// cropOf is what a picture cuts off its image.
func cropOf(el *ooxml.Node) *model.Crop {
	if !pytext.Emphasis {
		return nil
	}
	cut := el.Child("blipFill").Child("srcRect")
	if cut == nil {
		return nil
	}
	share := func(name string) float64 { return max(0, ooxml.Float(cut.AttrOr(name, "0"))/100000) }
	c := model.Crop{Left: share("l"), Top: share("t"), Right: share("r"), Bottom: share("b")}
	if c == (model.Crop{}) {
		return nil
	}
	return &c
}
