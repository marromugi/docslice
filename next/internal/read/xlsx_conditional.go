package read

import (
	"strings"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/ooxml"
)

// The namespaces of the conditional formats Excel 2010 added, which lie in the worksheet's extLst.
const (
	x14 = "http://schemas.microsoft.com/office/spreadsheetml/2009/9/main"
	xm  = "http://schemas.microsoft.com/office/excel/2006/main"
)

// conditional returns the worksheet's conditional formats, in the order the file has them, each range with each of
// its rules once: a data bar is in the file twice, in the older form and in the one Excel 2010 added. A rule that
// changes nothing of how a cell looks, such as one that only stops the rules after it, is left out.
func conditional(ws *ooxml.Node) []model.Conditional {
	var out []model.Conditional
	seen := map[model.Conditional]bool{}
	add := func(sqref string, rules []*ooxml.Node) {
		for _, ref := range strings.Fields(sqref) {
			for _, rule := range rules {
				one := model.Conditional{Range: ref, Rule: rule.AttrOr("type", "")}
				if shows(rule) && !seen[one] {
					seen[one] = true
					out = append(out, one)
				}
			}
		}
	}
	for _, f := range ws.FindAll(ooxml.X, "conditionalFormatting") {
		add(f.AttrOr("sqref", ""), f.FindAll(ooxml.X, "cfRule"))
	}
	for _, f := range ws.Find(ooxml.X, "extLst").All(x14, "conditionalFormatting") {
		if sqref := f.Find(xm, "sqref"); sqref != nil {
			add(sqref.Text, f.FindAll(x14, "cfRule"))
		}
	}
	return out
}

// shows reports whether a rule changes how a cell looks: it draws in the cell, or names a format to give it.
func shows(rule *ooxml.Node) bool {
	switch rule.AttrOr("type", "") {
	case "colorScale", "dataBar", "iconSet":
		return true
	}
	_, named := rule.Attr("dxfId")
	return named || rule.Find(x14, "dxf") != nil
}
