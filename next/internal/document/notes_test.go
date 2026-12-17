package document

import (
	"reflect"
	"strings"
	"testing"
)

func TestNotesAreReadAsAViewerReadsThem(t *testing.T) {
	n := ReadNotes("端末を増やす[^b]。\n\n```mermaid\nA[本部[^a]]\n```\n\n| 店[^c] |\n\n[^b]: 【佐藤】\n費用は？\n[^a]: 誰も指さない\n\n次の文[^z]")
	if n.Said["b"] != "【佐藤】\n費用は？" || !reflect.DeepEqual(n.Names, []string{"b"}) {
		t.Errorf("notes %q, in order %v", n.Said, n.Names)
	}
	if !reflect.DeepEqual(n.Missing, []string{"[^c]", "[^z]"}) || !reflect.DeepEqual(n.Idle, []string{"[^a]"}) || !reflect.DeepEqual(n.Stray, []string{"[^a]"}) {
		t.Errorf("missing %v, idle %v, stray %v", n.Missing, n.Idle, n.Stray)
	}
	if s := n.Shown(); !strings.Contains(s, "増やす<sup>[1]</sup>") || !strings.Contains(s, "1. 【佐藤】") || !strings.Contains(s, "次の文") || strings.Contains(s, "誰も指さない") {
		t.Errorf("shown as %s", s)
	}
	if plain := "| a |\n\n文"; ReadNotes(plain).Shown() != plain {
		t.Error("a document without notes is changed")
	}
}

func TestAChartHoldsNotesInItsNames(t *testing.T) {
	n := ReadNotes("先[^x]\n```mermaid\nflowchart TD\n  p1s1[\"本部[^a]\"] -->|\"はい[^b]\"| p1s2[店[^c]]\n  %% [^a]\n```\n```text\n\"[^a]\"\n```\n\n[^a]: あ\n\n[^b]: い\n\n[^c]: う\n\n[^x]: え\n")
	if !strings.Contains(n.Body, `p1s1["本部<sup>[2]</sup>"] -->|"はい<sup>[3]</sup>"| p1s2[店[^c]]`) {
		t.Errorf("drawn as %s", n.Body)
	}
	if !reflect.DeepEqual(n.Names, []string{"x", "a", "b"}) || !reflect.DeepEqual(n.Stray, []string{"[^c]", "[^a]", "[^a]"}) || !reflect.DeepEqual(n.Idle, []string{"[^c]"}) || len(n.Missing) > 0 {
		t.Errorf("names %v, stray %v, idle %v, missing %v", n.Names, n.Stray, n.Idle, n.Missing)
	}
}

func TestNamesOfNotesAreNotTheDocumentsWords(t *testing.T) {
	if got := WithoutNames("増やす[^1]\n[^1]: 費用は？\n"); got != "増やす\n費用は？\n" {
		t.Errorf("got %q", got)
	}
}

func TestATableInHTMLHoldsNotesInItsCells(t *testing.T) {
	n := ReadNotes("<table>\n<tr><td>0千円[^a]</td><td>[^b]</td></tr>\n</table>\n\n[^a]: 全選抜学生に使用可能\n[^b]: 空のセル\n")
	if !strings.Contains(n.Body, "<td>0千円<sup>[1]</sup></td><td><sup>[2]</sup></td>") || len(n.Stray)+len(n.Missing)+len(n.Idle) > 0 {
		t.Errorf("body %s, stray %v, missing %v, idle %v", n.Body, n.Stray, n.Missing, n.Idle)
	}
	if n.Said["a"] != "全選抜学生に使用可能" {
		t.Errorf("notes %q", n.Said)
	}
}
