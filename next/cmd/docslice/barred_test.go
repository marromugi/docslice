package main

import "testing"

func TestEveryWayOfWritingWordsOnALineIsRead(t *testing.T) {
	if got := barred("a -- はい --> b\nb -. 翌朝 .-> c\nc == 即時 ==> d\nd ==> e"); got != "a -->|はい| b\nb -.->|翌朝| c\nc ==>|即時| d\nd ==> e" {
		t.Errorf("got %s", got)
	}
}

func TestABoxMayNameItsShape(t *testing.T) {
	if got := barred("```mermaid\nflowchart TD\n  p4s2@{ shape: doc, label: \"死亡届\" } --> p4s5@{ shape: circle }\n```\n"); got != "```mermaid\nflowchart TD\n  p4s2[\"死亡届\"] --> p4s5\n```\n" {
		t.Errorf("got %s", got)
	}
}
