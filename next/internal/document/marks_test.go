package document

import (
	"reflect"
	"testing"
)

func TestEachLineKnowsWhereItComesFrom(t *testing.T) {
	got := Sources("# 題\n\n<!-- from: p1s1 -->\n- 増やす[^1]\n- 減らす <!-- from: p1s2 -->\n\n## 次\n\n```mermaid\np1s1 --> p1s2\n```\n\n[^1]: 費用は？ <!-- from: p1s2 -->\n")
	for line, want := range map[int][]string{1: nil, 4: {"p1s1"}, 5: {"p1s2"}, 7: nil, 10: {"p1s1", "p1s2"}, 13: {"p1s2"}} {
		if !reflect.DeepEqual(got[line-1], want) {
			t.Errorf("line %d comes from %v, not %v", line, got[line-1], want)
		}
	}
}

func TestAChartThatNamesNoBoxComesFromWhereItIsSaidTo(t *testing.T) {
	got := Sources("<!-- read-from-picture: p1 B7:K26 -->\n```mermaid\nflowchart LR\n  A --> B\n```\n")
	want := []string{"p1 B7:K26"}
	for line, marks := range got {
		if said := line >= 1 && line <= 4; said != reflect.DeepEqual(marks, want) {
			t.Errorf("line %d comes from %q", line+1, marks)
		}
	}
}

func TestACommentIsOnThePageOfTheMarkBefore(t *testing.T) {
	for marks, want := range map[string][]string{
		"p3 comment 2":           {"p3 comment 2"},
		"p3s39, comment 2":       {"p3s39", "p3 comment 2"},
		"p3s39, my comment 2":    {"p3s39", "my comment 2"},
		"p3s39, comment 2 and 3": {"p3s39", "comment 2 and 3"},
	} {
		if got := Split(marks); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q", marks, got)
		}
	}
}
