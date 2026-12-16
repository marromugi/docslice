package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/sheetfacts"
)

func shapeID(i int) string { return fmt.Sprintf("s%d", i+1) }
func lineID(i int) string  { return fmt.Sprintf("L%d", i+1) }

var pageFirst = regexp.MustCompile(`^p\d+`)

// leave takes what an HTML is not to hold: shapes (s3), lines (L1), and cells whose texts are left out (B2:C4).
func (v *view) leave(said string) error {
	for _, one := range strings.FieldsFunc(said, func(r rune) bool { return r == ',' || r == ' ' }) {
		one = pageFirst.ReplaceAllString(one, "")
		known := false
		for i := range v.shapes {
			known = known || one == shapeID(i)
		}
		for i := range v.page.Lines {
			known = known || one == lineID(i)
		}
		if known {
			if v.without == nil {
				v.without = map[string]bool{}
			}
			v.without[one] = true
			continue
		}
		s, err := sheetfacts.CellRange(one)
		if err != nil || v.page.Cells == nil || one[0] == 's' { // a small s is a shape, not the column S
			return fmt.Errorf("除くものが見つからない: %s", one)
		}
		v.blank = append(v.blank, s)
	}
	v.less = said
	return nil
}

// cellText is the text of a cell, "" for one that is left out.
func (v *view) cellText(at model.Cell) string {
	for _, s := range v.blank {
		if s.R1 <= at.Row && at.Row <= s.R2 && s.C1 <= at.Col && at.Col <= s.C2 {
			return ""
		}
	}
	t, _ := v.page.Cells.Text.Get(at)
	return t
}

// laid are the texts of shapes that lie over the cells, and how many shapes there have none. A comment lies in no place of the sheet.
func (v *view) laid() (texts []model.Shape, other int) {
	for i, s := range v.shapes {
		if !v.in(s.Box) || v.without[shapeID(i)] || s.Geometry == "comment" {
			continue
		}
		if strings.TrimSpace(s.Text) != "" {
			texts = append(texts, s)
		} else {
			other++
		}
	}
	return texts, other
}

// remarks tells which comments of cells, and what asked to be left out, an HTML does not hold.
func (v *view) remarks() (out []string) {
	var comments []string
	for i, s := range v.shapes {
		if s.Geometry == "comment" && v.in(s.Box) && !v.without[shapeID(i)] {
			comments = append(comments, fmt.Sprintf("%s（%s）", v.id(i+1), v.at(s.Box)))
		}
	}
	if comments != nil {
		out = append(out, "セルに付いたコメントは写していない: "+strings.Join(comments, ", "))
	}
	if v.less != "" {
		out = append(out, "除いたもの: "+v.less)
	}
	return out
}

// drawable tells what of a shape the page as HTML does not show as the file has it; "" when it shows all.
func drawable(s model.Shape) string {
	switch {
	case s.Kind == model.KindPicture || s.Image != "":
		if s.Geometry == "chart" {
			return "グラフ"
		}
	case s.Look != nil && s.Look.Path == "" && !s.FrameOnly:
		return "形（" + s.Geometry + "）"
	case s.Look != nil && (s.Look.Fill == "gradient" || s.Look.Fill == "pattern" || s.Look.Fill == "picture"):
		return "塗り"
	}
	return ""
}

// undrawn tells what the page as HTML does not show.
func (v *view) undrawn() string {
	var out []string
	for i, s := range v.shapes {
		if lost := drawable(s); lost != "" && s.Geometry != "comment" && v.in(s.Box) && !v.without[shapeID(i)] {
			out = append(out, v.id(i+1)+" の"+lost)
		}
	}
	if out != nil {
		out = []string{"写していない: " + strings.Join(out, ", ")}
	}
	var behind []string
	for _, t := range v.page.BackdropTexts {
		if v.in(t.Box) {
			behind = append(behind, "「"+flat(t.Text)+"」")
		}
	}
	if len(v.page.Backdrop) > 0 && v.page.Cells == nil {
		out = append(out, fmt.Sprintf("スライドのレイアウトに描かれたもの %d 個は写していない %s", len(v.page.Backdrop), strings.Join(behind, "")))
	}
	return strings.Join(append(out, v.remarks()...), "\n")
}

func (v *view) holdsImages() bool {
	for i, s := range v.shapes {
		if (s.Kind == model.KindPicture || s.Image != "") && v.in(s.Box) && !v.without[shapeID(i)] {
			return true
		}
	}
	return false
}

func solid(color string) string {
	if strings.HasPrefix(color, "#") {
		return color
	}
	return "none"
}

// point is how many pixels of the page a point is: a sheet is measured in points, a slide in pixels.
func (v *view) point() float64 {
	if v.page.Cells != nil {
		return 1
	}
	return 4.0 / 3
}

// corner is where the range looked at starts.
func (v *view) corner() (x, y float64) {
	if c := v.page.Cells; c != nil {
		return c.Xs[v.area().C1], c.Ys[v.area().R1]
	}
	if v.box != nil {
		return v.box.X, v.box.Y
	}
	return 0, 0
}

func spot(b model.Box, x, y float64) string {
	return fmt.Sprintf("left:%.0fpx;top:%.0fpx;width:%.0fpx;height:%.0fpx", b.X-x, b.Y-y, b.W, b.H)
}

// tinted is a text with the colors its parts have.
func tinted(text string, colors []model.Piece) string {
	out, rest := "", markup(text)
	for _, c := range colors {
		part := markup(strings.TrimSpace(c.Text))
		if i := strings.Index(rest, part); i >= 0 && part != "" && strings.HasPrefix(c.Says, "#") {
			out += rest[:i] + `<span style="color:` + c.Says + `">` + part + "</span>"
			rest = rest[i+len(part):]
		}
	}
	return out + rest
}

// lay writes one shape where it lies: its outline or image, and its text over it.
func (v *view) lay(s model.Shape, id string, x, y float64) string {
	look := model.Look{}
	if s.Look != nil {
		look = *s.Look
	}
	css, outline := spot(s.Box, x, y), ""
	if look.Turn != 0 {
		css += fmt.Sprintf(";transform:rotate(%.0fdeg)", look.Turn)
	}
	if s.Kind == model.KindPicture || s.Image != "" {
		return fmt.Sprintf(`<img class="laid" id="%s" data-at="%s" style="%s" src="images/%s%s" alt="">`+"\n", id, v.at(s.Box), css, id, imageExt(s))
	}
	fill, line := solid(look.Fill), solid(look.Line)
	if look.Open {
		fill = "none"
	}
	if d := look.Path; fill+line != "nonenone" {
		more := ""
		if look.LineDash != "" {
			more = ` stroke-dasharray="6 4"`
		}
		if d == "" {
			d, more = fmt.Sprintf("M0,0H%.0fV%.0fH0Z", s.Box.W, s.Box.H), ` stroke-dasharray="2 2"`
		}
		if w := look.Width * v.point(); w != 0 && w != 1 {
			more += fmt.Sprintf(` stroke-width="%.1f"`, w)
		}
		if s.Geometry == "can" || s.Geometry == "flowChartMagneticDisk" {
			more += ` fill-rule="nonzero"` // its lid is drawn over its body
		}
		if look.Mirror != "" {
			more += ` transform="` + look.Mirror + `"`
		}
		outline = fmt.Sprintf(`<svg width="100%%" height="100%%" fill-rule="evenodd"><path d="%s" fill="%s" stroke="%s"%s/></svg>`, rounded(d), fill, line, more)
	}
	if look.Color != "" {
		css += ";color:" + look.Color
	}
	size := look.Size
	if size == 0 && v.page.Cells == nil {
		size = 18 // what a slide sets a text in when the file says nothing
	}
	if size != 0 && size*v.point() != 11 {
		css += fmt.Sprintf(";font-size:%.0fpx", size*v.point())
	}
	if look.Align != "" && look.Align != "left" {
		css += ";text-align:" + look.Align
	}
	if up := map[string]string{"center": "center", "bottom": "end"}[look.Stands]; up != "" {
		css += ";align-content:" + up
	}
	text := tinted(strings.TrimSpace(s.Text), look.Colors)
	if look.Bold && text != "" {
		text = "<b>" + text + "</b>"
	}
	kind := attr("data-type", s.Geometry)
	if s.FrameOnly {
		kind = ""
	}
	return fmt.Sprintf(`<div class="laid" id="%s" data-at="%s"%s style="%s">%s%s</div>`+"\n", id, v.at(s.Box), kind, css, outline, text)
}

var long = regexp.MustCompile(`(\d+\.\d)\d+`)

func rounded(d string) string { return strings.ReplaceAll(long.ReplaceAllString(d, "$1"), ".0", "") }

// end tells what the file records of a line's end: the shape it is tied to, or the cells it lies in, or the shapes nearest to it.
func (v *view) end(ln model.Line, k int) string {
	side := [2]string{"from", "to"}[k]
	if n := v.number[ln.Connects[k]]; n > 0 {
		return attr("data-"+side, v.id(n))
	}
	if v.page.Cells != nil {
		return attr("data-"+side+"-at", v.cellsAt(ln.Ends[k]))
	}
	units := v.units()
	sort.SliceStable(units, func(i, j int) bool { return edgeGap(units[i].box, ln.Ends[k]) < edgeGap(units[j].box, ln.Ends[k]) })
	var near []string
	for _, u := range units[:min(3, len(units))] {
		near = append(near, fmt.Sprintf("%s %.0fpx", v.id(u.n), edgeGap(u.box, ln.Ends[k])))
	}
	return attr("data-"+side+"-near", strings.Join(near, ", "))
}

// strokes writes the lines as one drawing over the page.
func (v *view) strokes(x, y float64) string {
	var b strings.Builder
	for i, ln := range v.page.Lines {
		if !v.in(ln.Box) || v.without[lineID(i)] {
			continue
		}
		color := ln.Color
		if !strings.HasPrefix(color, "#") {
			color = "#000000"
		}
		var points []string
		for _, p := range path(ln) {
			points = append(points, fmt.Sprintf("%.0f,%.0f", p.X-x, p.Y-y))
		}
		more := ""
		if ln.Dashed {
			more += ` stroke-dasharray="6 4"`
		}
		for k, side := range []string{"start", "end"} {
			if ln.Arrow[k] {
				more += ` marker-` + side + `="url(#tip)"`
			} else if ln.Marks[k] != "" {
				more += ` marker-` + side + `="url(#` + ln.Marks[k] + `)"`
			}
		}
		fmt.Fprintf(&b, `<polyline id="p%d%s"%s%s points="%s" stroke="%s"%s/>`+"\n", v.page.Number, lineID(i), v.end(ln, 0), v.end(ln, 1), strings.Join(points, " "), color, more)
	}
	if b.Len() == 0 {
		return ""
	}
	width := ""
	if v.page.Cells == nil {
		width = ` stroke-width="2"`
	}
	return `<svg class="lines"` + width + `><defs><marker id="oval" viewBox="0 0 10 10" refX="5" refY="5" markerWidth="7" markerHeight="7" markerUnits="userSpaceOnUse"><circle cx="5" cy="5" r="5" fill="context-stroke"/></marker><marker id="diamond" viewBox="0 0 10 10" refX="5" refY="5" markerWidth="7" markerHeight="7" markerUnits="userSpaceOnUse" orient="auto"><path d="M0,5L5,0L10,5L5,10Z" fill="context-stroke"/></marker><marker id="tip" viewBox="0 0 10 10" refX="10" refY="5" markerWidth="7" markerHeight="7" markerUnits="userSpaceOnUse" orient="auto-start-reverse"><path d="M0,0L10,5L0,10z" fill="context-stroke"/></marker></defs>` + "\n" + b.String() + "</svg>\n"
}

// under is what the shapes lie over: the cells of a sheet, or a slide with its tables.
func (v *view) under(x, y float64) string {
	if v.page.Cells != nil {
		return v.form()
	}
	var b strings.Builder
	size := model.Box{W: v.page.Width, H: v.page.Height}
	if v.box != nil {
		size = *v.box
	}
	fmt.Fprintf(&b, "<div class=\"slide\" style=\"width:%.0fpx;height:%.0fpx\"></div>\n", size.W, size.H)
	for _, t := range v.page.Tables {
		if !v.in(t.Box) {
			continue
		}
		fmt.Fprintf(&b, "<table class=\"on\" data-at=\"%s\" style=\"%s\">\n", v.at(t.Box), spot(t.Box, x, y))
		for i, r := range t.Rows {
			b.WriteString("<tr>")
			for j, said := range r {
				one := td{text: said, cols: 1, rows: 1}
				if t.Looks != nil {
					if one.look = *t.Looks[i][j]; one.look.Covered {
						continue
					}
					one.cols, one.rows = one.look.Cols, one.look.Rows
				}
				b.WriteString("<td")
				if one.cols > 1 {
					fmt.Fprintf(&b, ` colspan="%d"`, one.cols)
				}
				if one.rows > 1 {
					fmt.Fprintf(&b, ` rowspan="%d"`, one.rows)
				}
				look := colored(one.look.Fill, one.look.Color)
				if one.look.Size != 0 {
					look = strings.TrimPrefix(look+fmt.Sprintf(";font-size:%.0fpx", one.look.Size*v.point()), ";")
				}
				b.WriteString(attr("style", look) + ">" + one.html() + "</td>")
			}
			b.WriteString("</tr>\n")
		}
		b.WriteString("</table>\n")
	}
	return b.String()
}

// formPage is the page as a file of its own: its cells or tables, with the shapes, images and lines over them, each where it lies.
func (v *view) formPage() string {
	var b strings.Builder
	less, name, pad := "", v.page.Name, "3px 7px"
	if v.less != "" {
		less = `<meta name="without" content="` + html.EscapeString(v.less) + `">`
	}
	if v.page.Cells == nil {
		name, pad = fmt.Sprintf("p%d", v.page.Number), "5px 10px"
	}
	fmt.Fprintf(&b, "<!DOCTYPE html>\n<html lang=\"ja\"><meta charset=\"utf-8\"><meta name=\"from\" content=\"%s\">%s<title>%s</title>\n", v.mark(), less, html.EscapeString(name))
	b.WriteString("<style>\n.laid{position:absolute;box-sizing:border-box;padding:" + pad + ";font-size:11px;line-height:1.15;white-space:pre-wrap;z-index:0}\nimg.laid{padding:0}\n.laid svg{position:absolute;inset:0;z-index:-1;overflow:visible}\n.lines{position:absolute;left:0;top:0;width:100%;height:100%;overflow:visible;fill:none;pointer-events:none;z-index:1}\n")
	if v.page.Cells == nil {
		b.WriteString(".slide{outline:1px solid #ccc}\n.on{position:absolute;border-collapse:collapse;table-layout:fixed;font-size:24px;line-height:1.15}\n.on td{border:1px solid #999;padding:5px 10px;vertical-align:top}\n")
	}
	x, y := v.corner()
	b.WriteString("</style>\n<body style=\"margin:12px;font-family:sans-serif\">\n<div style=\"position:relative\">\n" + v.under(x, y))
	for _, s := range v.page.Shapes { // in the order they lie over each other
		if n := v.number[s.ID]; s.Geometry != "comment" && v.in(s.Box) && !v.without[shapeID(n-1)] {
			b.WriteString(v.lay(s, v.id(n), x, y))
		}
	}
	b.WriteString(v.strokes(x, y) + "</div>\n</body></html>\n")
	return b.String()
}

var laidImage = regexp.MustCompile(`<img class="laid" id="(p\d+s\d+)"`)

// shownIn are the pasted images the linked HTML files show, as a document places them.
func shownIn(doc, text string) string {
	var b strings.Builder
	for _, m := range formLink.FindAllStringSubmatch(text, -1) {
		said, err := os.ReadFile(filepath.Join(filepath.Dir(doc), filepath.FromSlash(m[1])))
		if err != nil {
			continue
		}
		for _, i := range laidImage.FindAllStringSubmatch(string(said), -1) {
			fmt.Fprintf(&b, "\n![](images/%s.png) <!-- from: %s -->", i[1], i[1])
		}
	}
	return b.String()
}
