package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/read"
)

type onePage struct {
	read.Reader
	page func() *model.Page
}

func (o onePage) Page(int) (*model.Page, error) { return o.page(), nil }

// folding is a sheet whose column B and row 3 are hidden, under a title merged from B1 to C1, with a comment on B2 and a
// cell whose format shows nothing.
func folding() *model.Page {
	c := &model.Cells{Name: "見積", Used: model.Cell{Row: 4, Col: 3}, Xs: []float64{0, 40, 40, 80}, Ys: []float64{0, 20, 40, 40, 60}}
	c.Merged.Set(model.Cell{Row: 0, Col: 1}, model.Cell{Row: 0, Col: 2})
	for at, t := range map[model.Cell]string{{Row: 0, Col: 1}: "題名", {Row: 1, Col: 0}: "机", {Row: 1, Col: 1}: "仕入値", {Row: 1, Col: 2}: "単価",
		{Row: 2, Col: 0}: "社内メモ", {Row: 3, Col: 0}: "期限"} {
		c.Text.Set(at, t)
	}
	c.Unseen.Set(model.Cell{Row: 3, Col: 2}, "係数")
	return &model.Page{Number: 1, Name: "見積", Width: 80, Height: 60, Cells: c, Shapes: []model.Shape{
		{ID: "c", Box: model.Box{X: 40, Y: 20, H: 20}, Geometry: "comment", Text: "言わない"}, {ID: "s", Box: model.Box{X: 10, Y: 30, W: 20, H: 10}, Text: "付箋"}}}
}

func TestWhatASheetHidesIsInNoOutput(t *testing.T) {
	outputs := func() (*view, map[string]string) {
		p, _ := asShown{onePage{page: folding}}.Page(1)
		v := newView(p)
		return v, map[string]string{"inspect": v.inspect(), "page": v.formPage(), "table": v.inDocument(shape{whole: true}), "md": v.markdown()}
	}
	v, all := outputs()
	for name, out := range all {
		for _, gone := range []string{"仕入値", "社内メモ", "係数", "言わない"} {
			if strings.Contains(out, gone) {
				t.Errorf("%s tells %s, which is hidden:\n%s", name, gone, out)
			}
		}
		for _, kept := range []string{"題名", "机", "単価", "期限", "付箋"} {
			if !strings.Contains(out, kept) {
				t.Errorf("%s has lost %s:\n%s", name, kept, out)
			}
		}
	}
	if want := "列 B、行 3、何も表示しない書式のセル C4"; unseen(v.page.Cells) != want || !strings.Contains(all["inspect"], want) {
		t.Errorf("unseen %q, want %q, in inspect too", unseen(v.page.Cells), want)
	}
	if want := "<tr><td data-at=\"A2\">机</td><td data-at=\"C2\">単価</td></tr>"; !strings.Contains(all["table"], want) || strings.Contains(all["table"], "colspan") {
		t.Errorf("the table is not two columns wide:\n%s", all["table"])
	}

	withHidden = true
	defer func() { withHidden = false }()
	w, all := outputs()
	for _, back := range []string{"仕入値", "社内メモ", "係数", "言わない"} {
		if !strings.Contains(all["inspect"], back) {
			t.Errorf("--hidden does not tell %s", back)
		}
	}
	if w.number["s"] != v.number["s"] {
		t.Errorf("the shape that shows is s%d, and s%d with --hidden", v.number["s"], w.number["s"])
	}
}

func TestCheckFindsAHiddenTextInItsOwnRow(t *testing.T) {
	withHidden = true
	defer func() { withHidden = false }()
	b := book{1, func(int) *model.Page { p, _ := asShown{onePage{page: folding}}.Page(1); return p }}
	r := judge("<!-- from: p1 A3 -->\n社内メモ\n\n<!-- from: p1 A4 -->\n期限", "", b, []int{1}, []int{1}, nil)
	if len(r.copied) != 0 || slices.ContainsFunc(r.none, func(l string) bool { return strings.Contains(l, "社内メモ") }) {
		t.Errorf("copied %q, none %q", r.copied, r.none)
	}
	if r = judge("<!-- from: p1 A4 -->\n社内メモ", "", b, []int{1}, []int{1}, nil); len(r.copied) != 1 {
		t.Errorf("a hidden text marked with the row below is taken: %q", r.copied)
	}
}

func TestCheckSaysThatATextIsHidden(t *testing.T) {
	b := book{1, func(int) *model.Page { p, _ := asShown{onePage{page: folding}}.Page(1); return p }}
	r := judge("<!-- from: p1 -->\n仕入値", "", b, []int{1}, []int{1}, nil)
	if len(r.copied) != 1 || !strings.Contains(r.copied[0], "隠れた所にある") {
		t.Errorf("copied %q", r.copied)
	}
	for _, l := range r.none {
		if strings.Contains(l, "社内メモ") {
			t.Errorf("a hidden text is told of as left out: %s", l)
		}
	}
}

func TestAClosingTagOfNothingIsFound(t *testing.T) {
	text := "<table>\n<tr><td>a</td></tr>\n</table>\n`</b>` a <br> b\n```html\n</p>\n```\n</content>\n"
	if got := loose(text); len(got) != 1 || !strings.Contains(got[0], "8 行目 </content>") {
		t.Errorf("loose %q", got)
	}
}
