package main

import "testing"

func TestOtherChartsAreReadAsFlowcharts(t *testing.T) {
	for _, c := range []struct{ name, chart, want string }{
		{"who sends what", "sequenceDiagram\n  participant p1s1 as 店\n  actor 客\n  p1s1->>p1s2: 1. 送る\n  p1s2-->>+p1s1: 返す\n  alt 足りる\n  Note over p1s1,p1s2: 5 秒待つ\n  end\n",
			"sequenceDiagram\np1s1[\"店\"]\nx[\"客\"]\np1s1 -->|\"1. 送る\"| p1s2\np1s2 -.->|\"返す\"| p1s1\nx[\"足りる\"]\nx[\"5 秒待つ\"]\nend\n"},
		{"states", "stateDiagram-v2\n  state \"準備中\" as p1s1\n  p1s2: 発送済み\n  p1s1 --> p1s2: 渡す\n  [*] --> p1s1\n",
			"stateDiagram-v2\np1s1[\"準備中\"]\np1s2[\"発送済み\"]\np1s1 -->|\"渡す\"| p1s2\n[*] --> p1s1\n"},
		{"what belongs to what", "erDiagram\n  p1s1[\"会員\"] {\n    string ★会員番号 PK \"6 けた\"\n    string 氏名\n  }\n  p1s1 ||--o{ p1s2 : \"借りる\"\n",
			"erDiagram\np1s1[\"会員\"] {\nx[\"★会員番号\"]x[\"6 けた\"]\nx[\"氏名\"]x[\"\"]\n}\np1s1 ---|\"借りる\"| p1s2\n"},
		{"a flowchart", "flowchart LR\n  p1s1 --> p1s2\n", "flowchart LR\n  p1s1 --> p1s2\n"},
	} {
		if got := asFlow("```mermaid\n" + c.chart + "```"); got != "```mermaid\n"+c.want+"```" {
			t.Errorf("%s:\n%s", c.name, got)
		}
	}
}

func TestANameInASequenceIsHeldAgainstItsShape(t *testing.T) {
	doc := func(name string) string {
		return "<!-- from: p1 -->\n```mermaid\nsequenceDiagram\n  participant p1s1 as 印影審査\n  participant p1s2 as " + name + "\n  p1s1->>p1s2: No\n```\n"
	}
	for name, copied := range map[string]int{"受理": 0, "受付": 2} {
		if r := judge(doc(name), doc(name), slide(), []int{1}, []int{1}, nil); len(r.places)+len(r.lines) != 0 || len(r.copied) != copied {
			t.Errorf("%s: places %v, lines %v, copied %v", name, r.places, r.lines, r.copied)
		}
	}
}
