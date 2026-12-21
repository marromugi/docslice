package main

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var updateAgents = flag.Bool("update-agents", false, "rewrite the guides at the end of the plugin's agents from the program's")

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

// The plugin's agents carry the guides they read in their own definitions, so that every agent started from one
// shares them as a cached prefix. They have to say what `docslice guide` says.
func TestAgentsEndWithTheGuidesTheyRead(t *testing.T) {
	const cut = "\n\n---\n\n"
	for agent, names := range map[string][]string{
		"writer":   {"deciding", "writing"},
		"reviewer": {"deciding"},
		"worker":   {"writing"},
	} {
		path := filepath.Join("..", "..", "..", "agents", agent+".md")
		text, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		body, _, _ := strings.Cut(string(text), cut)
		want := strings.TrimRight(body, "\n")
		for _, name := range names {
			g, err := guide(name)
			if err != nil {
				t.Fatal(err)
			}
			want += cut + strings.TrimRight(g, "\n")
		}
		want += "\n"
		if string(text) == want {
			continue
		}
		if *updateAgents {
			if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		t.Errorf("%s doesn't end with the guides %v as `docslice guide` gives them; go test -run TestAgentsEndWithTheGuidesTheyRead -update-agents rewrites them", path, names)
	}
}
