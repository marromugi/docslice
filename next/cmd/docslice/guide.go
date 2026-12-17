package main

import (
	"embed"
	"fmt"
	"strings"
)

//go:embed guide/*.md
var guides embed.FS

// decidingCommands are the commands the ones who read the deciding guide run.
var decidingCommands = []string{"pages", "inspect", "screenshot", "picture", "html", "extract", "find", "check", "render", "rules", "comments", "ask", "answer"}

// guide returns a guide for the agents that make the documents. It comes from the program, so that reading it asks
// for no permission but the program's own.
func guide(name string) (string, error) {
	text, err := guides.ReadFile("guide/" + name + ".md")
	if err != nil {
		return "", fmt.Errorf("no guide %s: there are deciding and writing", name)
	}
	if name != "deciding" {
		return string(text), nil
	}
	var forms strings.Builder
	for _, n := range decidingCommands {
		c, _ := commandNamed(n)
		forms.WriteString("    " + c.form() + "\n")
	}
	return string(text) + "\n## コマンドの呼び方\n\n`docslice` は、依頼に書かれたコマンドのこと。\n\n" + forms.String(), nil
}
