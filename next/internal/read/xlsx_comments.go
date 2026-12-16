package read

import (
	"strconv"
	"strings"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/ooxml"
	"github.com/marromugi/docslice/internal/pytext"
)

// comments adds what people said of cells with Excel's comments and notes: each as a shape over its cell, which the sheet's
// picture does not show.
func (x *xlsx) comments(part string, pg *model.Page) {
	if !pytext.Emphasis {
		return
	}
	rels := x.z.RelsOf(part)
	said := map[string][]string{}
	var order []string
	say := func(ref, text string) {
		if text = strings.TrimSpace(text); text == "" {
			return
		}
		if said[ref] == nil {
			order = append(order, ref)
		}
		said[ref] = append(said[ref], text)
	}
	threaded := map[string]bool{} // cells whose note only says, for an older Excel, that there is a thread
	if at := rels.First("threadedComment"); at != "" && x.z.Has(at) {
		names := map[string]string{}
		if people := x.z.RelsOf("xl/workbook.xml").First("person"); people != "" && x.z.Has(people) {
			for _, p := range x.z.Tree(people).Children {
				names[p.AttrOr("id", "")] = p.AttrOr("displayName", "")
			}
		}
		for _, t := range x.z.Tree(at).Children {
			text := t.Child("text")
			if text == nil {
				continue
			}
			line := text.Text
			if who := names[t.AttrOr("personId", "")]; who != "" {
				line = who + ": " + line
			}
			ref := t.AttrOr("ref", "")
			threaded[ref] = true
			say(ref, line)
		}
	}
	if at := rels.First("comments"); at != "" && x.z.Has(at) {
		for _, n := range x.z.Tree(at).Find(ooxml.X, "commentList").Kids() {
			ref := n.Must("ref")
			if threaded[ref] {
				continue
			}
			text := ""
			for _, r := range runs(n.Find(ooxml.X, "text")) {
				text += r.text
			}
			say(ref, text)
		}
	}
	for i, ref := range order {
		text := strings.Join(said[ref], "\n")
		pg.Shapes = append(pg.Shapes, model.Shape{ID: "comment" + strconv.Itoa(i+1), Box: cellBox(pg.Cells, cellAt(ref)), Kind: model.KindShape, Text: text, Geometry: "comment"})
	}
}
