package main

import (
	"strings"
	"testing"
)

func TestHelpAndErrorTellOfOneCommand(t *testing.T) {
	c, _ := commandNamed("check")
	for _, text := range []string{c.help(), c.lacking("FILE").Error()} {
		if !strings.Contains(text, "docslice check [FILE] DOC.md [--pages 1-3]") || strings.Contains(text, "docslice render") {
			t.Errorf("want check alone, got:\n%s", text)
		}
	}
}

func TestDecidingGuideTellsHowItsCommandsAreWritten(t *testing.T) {
	text, err := guide("deciding")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range decidingCommands {
		c, ok := commandNamed(n)
		if !ok || !strings.Contains(text, "    "+c.form()+"\n") {
			t.Errorf("the guide does not give the form of %s", n)
		}
	}
}
