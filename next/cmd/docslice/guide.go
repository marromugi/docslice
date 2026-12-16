package main

import (
	"embed"
	"fmt"
)

//go:embed guide/*.md
var guides embed.FS

// guide returns a guide for the agents that make the documents. It comes from the program, so that reading it asks
// for no permission but the program's own.
func guide(name string) (string, error) {
	text, err := guides.ReadFile("guide/" + name + ".md")
	if err != nil {
		return "", fmt.Errorf("no guide %s: there are deciding and writing", name)
	}
	return string(text), nil
}
