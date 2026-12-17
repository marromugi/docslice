package main

import (
	"fmt"
	"strings"

	"github.com/marromugi/docslice/internal/document"
	"github.com/marromugi/docslice/internal/model"
)

// splitRows tells the tables of a document, each under its own mark of a range of a sheet, that hold the same rows of it.
func splitRows(text string, b book) []string {
	type table struct {
		mark string
		page int
		span model.Span
	}
	var tables []table
	var marks []string
	for _, l := range strings.Split(text, "\n") {
		bare := strings.TrimSpace(document.Comment.ReplaceAllString(l, ""))
		if bare == "" {
			for _, m := range document.From.FindAllStringSubmatch(l, -1) {
				if m[1] == "from" {
					marks = document.Split(m[2])
				}
			}
			continue
		}
		if strings.HasPrefix(bare, "<table") || strings.HasPrefix(bare, "|") {
			for _, mark := range marks {
				if v, shape, err := b.place(mark); err == nil && shape == 0 && v.page.Cells != nil && v.span != nil {
					tables = append(tables, table{mark, v.page.Number, v.area()})
				}
			}
		}
		marks = nil
	}
	var out []string
	for i, a := range tables {
		for _, o := range tables[i+1:] {
			if a.page != o.page || a.span.R2 < o.span.R1 || o.span.R2 < a.span.R1 || (a.span.C2 >= o.span.C1 && o.span.C2 >= a.span.C1) {
				continue
			}
			r1, r2 := max(a.span.R1, o.span.R1)+1, min(a.span.R2, o.span.R2)+1
			rows := fmt.Sprintf("行 %d", r1)
			if r2 > r1 {
				rows = fmt.Sprintf("行 %d…%d", r1, r2)
			}
			out = append(out, fmt.Sprintf("%s と %s（%s）", a.mark, o.mark, rows))
		}
	}
	return out
}

