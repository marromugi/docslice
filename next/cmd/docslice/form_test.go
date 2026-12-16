package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

// A title over four columns, a box with text, an empty box, and a text box laid over the cells.
func sheetWithBoxes() *view {
	c := &model.Cells{Name: "申請", Used: model.Cell{Row: 3, Col: 4}}
	for i := 0; i <= 4; i++ {
		c.Xs = append(c.Xs, float64(i*40))
	}
	for i := 0; i <= 3; i++ {
		c.Ys = append(c.Ys, float64(i*20))
	}
	c.Merged.Set(model.Cell{Row: 0, Col: 0}, model.Cell{Row: 0, Col: 3})
	c.Text.Set(model.Cell{Row: 0, Col: 0}, "申請書")
	c.Text.Set(model.Cell{Row: 2, Col: 0}, "番号 <A>")
	c.Text.Set(model.Cell{Row: 2, Col: 1}, "7")
	all := model.Sides{Left: "thin", Right: "thin", Top: "thin", Bottom: "thin"}
	c.Border.Set(model.Cell{Row: 2, Col: 1}, all)
	c.Border.Set(model.Cell{Row: 2, Col: 3}, all)
	return newView(&model.Page{Number: 1, Name: "申請", Width: 160, Height: 60, Cells: c,
		Shapes: []model.Shape{{ID: "t", Box: model.Box{X: 80, Y: 21, W: 60, H: 15}, Geometry: "rect", Text: "注記"}}})
}

func TestFormKeepsEveryTextAndFillsEveryRow(t *testing.T) {
	v := sheetWithBoxes()
	page, short := v.formPage(), v.inDocument(shape{})
	for _, want := range []string{"申請書", "番号 &lt;A&gt;", ">7", "注記"} {
		if strings.Count(page, want) != 1 || strings.Count(short, want) != 1 {
			t.Errorf("%q is not there once:\n%s\n%s", want, page, short)
		}
	}
	span := regexp.MustCompile(`<td(?: colspan="(\d+)")?`)
	cols := strings.Count(page, "<col ")
	for _, row := range strings.Split(page, "\n") {
		if !strings.HasPrefix(row, "<tr") || strings.Contains(row, "rowspan") {
			continue
		}
		n := 0
		for _, m := range span.FindAllStringSubmatch(row, -1) {
			k, err := strconv.Atoi(m[1])
			if err != nil {
				k = 1
			}
			n += k
		}
		if n != cols {
			t.Errorf("a row of %d columns in a table of %d: %s", n, cols, row)
		}
	}
	if merged := v.inDocument(shape{whole: true}); !strings.Contains(merged, `<td data-at="D3" data-b="□"></td>`) || !strings.Contains(merged, `colspan="4" data-at="A1:D1"`) {
		t.Errorf("a merged cell or an empty box is lost:\n%s", merged)
	}
	if !strings.Contains(short, `<td data-at="B3" data-b="□">7</td><td data-b="左右"></td><td data-b="□">`) {
		t.Errorf("the empty box is not an empty cell:\n%s", short)
	}
}

func TestFormsTakesOnlyWhatTheMachineWrote(t *testing.T) {
	v, dir := sheetWithBoxes(), t.TempDir()
	doc := filepath.Join(dir, "document.md")
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("p1.html", v.formPage())
	write("mine.html", strings.Replace(v.formPage(), "申請書", "届出書", 1))
	for _, c := range []struct {
		link    string
		whole   bool
		changed int
	}{{"p1.html", true, 0}, {"mine.html", false, 1}, {"none.html", false, 1}, {"https://example.com/a.html", false, 0}} {
		whole, changed := forms(doc, "[申請書]("+c.link+")", book{1, func(int) *model.Page { return v.page }})
		if (whole != "") != c.whole || len(changed) != c.changed {
			t.Errorf("%s: got %v %q", c.link, whole, changed)
		}
	}
}
