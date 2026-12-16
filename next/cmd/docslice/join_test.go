package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPagesAreJoinedWithTheirNotesAndFiles(t *testing.T) {
	dir := t.TempDir()
	put := func(name, text string) string {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	put("p1/images/a.png", "one")
	put("p1/images/logo.png", "logo")
	put("p2/images/a.png", "two")
	put("p2/images/logo.png", "logo")
	put("p2/form.html", `<img src="images/a.png"><a href="https://example.com/x">x</a>`)
	one := put("p1/document.md", "# 一\n\n受付[^2] と 検品[^1]\n\n![a](images/a.png) ![l](images/logo.png)\n\n[^1]: 外部\n[^2]: 窓口\n")
	two := put("p2/document.md", "# 二\n\n```mermaid\nflowchart TD\n  p2s1[\"受付[^1]\"]\n```\n\n![a](images/a.png) ![l](images/logo.png) [様式](form.html)\n\n[^1]: 二階\n")
	out := filepath.Join(dir, "all", "document.md")
	if err := join(out, []string{one, two}); err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		data, err := os.ReadFile(filepath.Join(dir, "all", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	got := read("document.md")
	for _, want := range []string{"受付[^1] と 検品[^2]", "[^2]: 外部\n[^1]: 窓口\n\n# 二", `p2s1["受付[^3]"]`, "[^3]: 二階", "](images/2_a.png) ![l](images/logo.png) [様式](form.html)"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	if read("images/a.png") != "one" || read("images/2_a.png") != "two" || read("form.html") != `<img src="images/2_a.png"><a href="https://example.com/x">x</a>` {
		t.Errorf("files are mixed up: %s", read("form.html"))
	}
	if err := join(one, []string{one, two}); err == nil {
		t.Error("a page's own document is written over")
	}
}
