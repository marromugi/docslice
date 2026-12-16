package main

import (
	"strings"
	"testing"
)

func TestGuideGivesTheTwoThereAreAndRefusesAnother(t *testing.T) {
	for _, name := range []string{"deciding", "writing"} {
		if r := run(t, "guide", name); r.code != 0 || !strings.HasPrefix(r.stdout, "# ") {
			t.Errorf("%s: %+v", name, r)
		}
	}
	if r := run(t, "guide", "other"); r.code == 0 {
		t.Error("another was not refused")
	}
}
