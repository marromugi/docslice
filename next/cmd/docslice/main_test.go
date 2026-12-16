package main

import (
	"testing"

	"github.com/marromugi/docslice/internal/steps"
)

func TestGridLine(t *testing.T) {
	for _, c := range []struct {
		page steps.GridPage
		line string
	}{
		{steps.GridPage{Number: 3, ChartOnly: true}, "p3 a chart and nothing else"},
		{steps.GridPage{Number: 1, Sheet: true, Name: "Data", Files: []string{"grid.png", "facts.md"}}, "p1 grid.png facts.md | Data "},
		{steps.GridPage{Number: 2, Sheet: true, Name: "Secret", Hidden: true, Files: []string{"grid.png"}}, "p2 grid.png | Secret (hidden)"},
		{steps.GridPage{Number: 4, Sheet: true, Name: "Wide", NotDrawn: "too large"}, "p4 not drawn | Wide | too large"},
		{steps.GridPage{Number: 5, Sheet: true, Name: "Secret", Hidden: true, NotDrawn: "too large"}, "p5 not drawn | Secret (hidden) | too large"},
		{steps.GridPage{Number: 7, Sheet: true, Name: " Data ", NotDrawn: "too large"}, "p7 not drawn |  Data  | too large"},
		{steps.GridPage{Number: 6, Files: []string{"grid.png", "parts.png", "facts.json"}}, "p6 grid.png parts.png facts.json"},
	} {
		if got := gridLine(c.page); got != c.line {
			t.Errorf("gridLine(%+v) = %q, want %q", c.page, got, c.line)
		}
	}
}

func TestBuildTakesEditedOverwriteAndNothingElse(t *testing.T) {
	a, err := parse([]string{"build", "f", "w", "--edited", "overwrite"})
	if err != nil || a.said["edited"] != "overwrite" {
		t.Errorf("--edited overwrite: %v %v", a.said, err)
	}
	if _, err := parse([]string{"build", "f", "w", "--edited", "keep"}); err == nil || err.Error() != "argument --edited: invalid choice: 'keep'" {
		t.Errorf("--edited keep: %v", err)
	}
	if _, err := parse([]string{"grid", "f", "w", "--edited", "overwrite"}); err == nil {
		t.Error("grid took --edited")
	}
}
