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
