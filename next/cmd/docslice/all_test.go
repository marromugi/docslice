package main

import (
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/pytext"
	"github.com/marromugi/docslice/internal/read"
)

// With DOCSLICE_SAMPLES set, every text of every sheet there is in both forms.
func TestFormsOfTheSamples(t *testing.T) {
	root := os.Getenv("DOCSLICE_SAMPLES")
	if root == "" {
		t.Skip("DOCSLICE_SAMPLES is not set")
	}
	bare := func(s string) string { return strings.Join(strings.Fields(strings.ReplaceAll(s, "<br>", "")), "") }
	tag := regexp.MustCompile(`<[^>]*>`)
	files, sheets, texts, biggest := 0, 0, 0, 0
	filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasPrefix(strings.ToLower(filepath.Ext(path)), ".xls") || strings.HasPrefix(d.Name(), "~") {
			return nil
		}
		r, err := read.Open(path)
		if err != nil {
			t.Logf("%s: %v", d.Name(), err)
			return nil
		}
		defer r.Close()
		files++
		n, _ := r.Count()
		for i := 1; i <= n; i++ {
			p, err := r.Page(i)
			if err != nil || p.Cells == nil {
				continue
			}
			v := newView(p)
			sheets++
			for name, out := range map[string]string{"page": v.formPage(), "table": v.inDocument(shape{whole: true}), "short": v.inDocument(shape{}), "inspect": v.inspect(), "md": v.markdown(), "boxed": boxed(v)} {
				biggest = max(biggest, len(out))
				out = strings.ReplaceAll(strings.ReplaceAll(out, "⏎", ""), `\|`, "|")
				if name != "inspect" { // its cells are plain text
					out = html.UnescapeString(tag.ReplaceAllString(out, ""))
				}
				all := bare(pytext.Unmarked(out))
				lost := 0
				for _, k := range p.Cells.Text.Keys() {
					if a, in := p.Cells.Anchor(k); in && a != k { // under a merged cell, where no one sees it
						continue
					}
					s, _ := p.Cells.Text.Get(k)
					texts++
					if !strings.Contains(all, bare(pytext.Unmarked(s))) {
						if lost++; lost == 1 {
							t.Errorf("%s p%d %s: %v %q is lost", d.Name(), i, name, k, s)
						}
					}
				}
			}
		}
		return nil
	})
	t.Logf("files %d, sheets %d, texts %d, biggest %d bytes", files, sheets, texts/6, biggest)
}

func boxed(v *view) string {
	w := *v
	w.boxed = true
	return w.inDocument(shape{whole: true})
}
