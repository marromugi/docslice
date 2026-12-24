package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/marromugi/docslice/internal/pytext"
)

// rulesFile holds the user's standing rules, in the folder the command runs in or the nearest one above it.
const rulesFile = "DOCSLICE.md"

// tidyRulesFile holds those for tidying alone, found the same way, by itself.
const tidyRulesFile = "DOCSLICE.tidy.md"

// rulesSaid is what the rules command prints of the files named that are found from start, in that order.
func rulesSaid(start string, names ...string) (string, error) {
	said := ""
	for _, name := range names {
		path, text, err := rulesAt(start, name)
		if err != nil {
			return "", err
		}
		if path != "" {
			said += fmt.Sprintf("rules %s\n%s\n", path, text)
		}
	}
	if said == "" {
		return "no rules\n", nil
	}
	return said, nil
}

// rulesAt returns the path and the text of the nearest file of that name at or above start; "" and "" when there is none or
// it says nothing.
func rulesAt(start, name string) (path, text string, err error) {
	folder, err := filepath.Abs(start)
	if err != nil {
		return "", "", err
	}
	for {
		path := filepath.Join(folder, name)
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			data, err := os.ReadFile(path)
			if err != nil {
				return "", "", err
			}
			if text := pytext.Strip(string(data)); text != "" {
				return path, text, nil
			}
			return "", "", nil
		}
		above := filepath.Dir(folder)
		if above == folder {
			return "", "", nil
		}
		folder = above
	}
}
