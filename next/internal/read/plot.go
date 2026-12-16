package read

import (
	"strings"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/numfmt"
	"github.com/marromugi/docslice/internal/ooxml"
)

// plotOf reads what a chart's part keeps of what it is drawn from; nil when it keeps nothing, or cannot be read.
func plotOf(z *ooxml.Zip, part string) (plot *model.Plot) {
	var broken error
	defer func() {
		if broken != nil {
			plot = nil
		}
	}()
	defer ooxml.Caught(&broken)
	if part == "" || !z.Has(part) {
		return nil
	}
	chart := z.Tree(part).Child("chart")
	area := chart.Child("plotArea")
	p := &model.Plot{Title: titled(chart.Child("title"))}
	for _, kind := range area.Kids() {
		if strings.HasSuffix(kind.Local, "Ax") {
			if t := titled(kind.Child("title")); t != "" {
				p.Axes = append(p.Axes, t)
			}
			continue
		}
		for _, ser := range kind.FindAll(ooxml.C, "ser") {
			s := model.Series{Kind: strings.TrimSuffix(kind.Local, "Chart"), Name: strings.Join(kept(ser.Child("tx")), " ")}
			names, values := kept(ser.Child("cat")), kept(ser.Child("val"))
			if ser.Child("yVal") != nil {
				names, values = kept(ser.Child("xVal")), kept(ser.Child("yVal"))
			}
			for i := range max(len(names), len(values)) {
				var pt [2]string
				if i < len(names) {
					pt[0] = names[i]
				}
				if i < len(values) {
					pt[1] = values[i]
				}
				if pt != [2]string{} {
					s.Points = append(s.Points, pt)
				}
			}
			p.Series = append(p.Series, s)
		}
	}
	if len(p.Texts()) == 0 {
		return nil
	}
	if p.Title == "" && len(p.Series) == 1 && chart.Child("autoTitleDeleted").AttrOr("val", "0") == "0" && chart.Child("title") != nil {
		p.Title = p.Series[0].Name // a title without words of its own shows the only series' name
	}
	return p
}

func titled(title *ooxml.Node) string {
	if title == nil {
		return ""
	}
	if rich := title.Child("tx").Child("rich"); rich != nil {
		var paras []string
		for _, p := range rich.FindAll(ooxml.A, "p") {
			text := ""
			for _, t := range p.All(ooxml.A, "t") {
				text += t.Text
			}
			paras = append(paras, text)
		}
		return strings.TrimSpace(strings.Join(paras, "\n"))
	}
	return strings.Join(kept(title.Child("tx")), " ")
}

// kept returns the points a reference to cells keeps, each under its number's format; those of several levels are joined.
func kept(ref *ooxml.Node) []string {
	if ref == nil {
		return nil
	}
	if v := ref.Child("v"); v != nil {
		return []string{strings.TrimSpace(v.Text)}
	}
	var out []string
	read := func(list *ooxml.Node) {
		code := list.Child("formatCode")
		for _, pt := range list.FindAll(ooxml.C, "pt") {
			i := ooxml.Int(pt.AttrOr("idx", "0"))
			if i < 0 || i > 1<<16 {
				continue
			}
			for len(out) <= i {
				out = append(out, "")
			}
			said := ""
			if v := pt.Child("v"); v != nil {
				said = strings.TrimSpace(v.Text)
			}
			if format := pt.AttrOr("formatCode", ""); format != "" || code != nil {
				if format == "" {
					format = code.Text
				}
				said = underFormat(said, format)
			}
			out[i] = strings.TrimSpace(said + " " + out[i])
		}
	}
	for _, list := range append(append(ref.All(ooxml.C, "strCache"), ref.All(ooxml.C, "numCache")...), append(ref.All(ooxml.C, "strLit"), ref.All(ooxml.C, "numLit")...)...) {
		read(list)
	}
	for _, levels := range ref.All(ooxml.C, "lvl") {
		read(levels)
	}
	return out
}

func underFormat(val, code string) string {
	const id = 1 << 20 // none of a workbook's own
	if shown, ok := numfmt.Shown(val, id, map[int]string{id: code}); ok {
		return shown
	}
	if shown, ok := numfmt.Date(val, id, code, true, numfmt.Epoch(false)); ok {
		return shown
	}
	if longFraction.MatchString(val) {
		return short(val)
	}
	return val
}
