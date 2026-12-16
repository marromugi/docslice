package main

import (
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/draw"
)

func TestMermaidReadsTheCharts(t *testing.T) {
	if draw.Browser() == "" {
		t.Skip("needs Chrome")
	}
	doc := "# 題\n```mermaid\nflowchart TD\n  %% 窓口\n  a[\"申請\"] & b[\"届出\"] -- Yes --> c\n  subgraph g[\"窓口\"]\n    d[\"</script>\"]\n  end\n  e[\"①\"] ~~~ c\n  c --> g\n```\n```mermaid\nflowchart TD\n  %% 窓口\n  a -- 届出 -.-> b\n```\n"
	charts, err := chartsOf(doc)
	if err != nil {
		t.Fatal(err)
	}
	if loose := charts[0].loose(); len(loose) != 1 || loose[0].Text != "①" {
		t.Errorf("loose: %v", loose)
	}
	got := plain(doc, charts[:2])
	for _, want := range []string{`a["申請"]`, `a -->|"Yes"| c`, `b -->|"Yes"| c`, "subgraph g[\"窓口\"]\nd["} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	if told := broken(doc, charts); len(told) != 1 || !strings.HasPrefix(told[0], "2 つ目の図（文書の 1") {
		t.Errorf("broken: %q", told)
	}
}
