package doctor

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/marromugi/docslice/internal/draw"
)

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
}

// writerSoffice makes the PDF it is asked to, as soffice with Writer does; a bare script makes none, as soffice
// without Writer does.
const writerSoffice = "#!/bin/sh\nwhile [ $# -gt 0 ]; do [ \"$1\" = --outdir ] && out=$2; in=$1; shift; done\n" +
	"name=${in##*/}; : > \"$out/${name%.*}.pdf\"\n"

// Doctor finds each program on PATH and the browser $DOCSLICE_BROWSER names, and says what can be drawn with them;
// documents only when pdftohtml is here too and soffice made a PDF of a docx. pdftohtml is not one of the programs
// listed, so lacking it leaves no program missing.
func TestDoctorSaysWhatCanBeDrawn(t *testing.T) {
	all := []string{"soffice", "pdftoppm", "pdftotext", "pdfinfo", "pdftohtml"}
	for _, c := range []struct {
		name                              string
		tools                             []string
		writer                            bool
		browser                           string
		slides, sheets, office, documents bool
	}{
		{"everything", all, true, "/x/chromium", true, true, true, true},
		{"no writer", all, false, "/x/chromium", true, true, true, false},
		{"no pdftohtml", []string{"soffice", "pdftoppm", "pdftotext", "pdfinfo"}, true, "/x/chromium", true, true, true, false},
		{"no office", []string{"pdftoppm", "pdftotext", "pdftohtml"}, false, "/x/chromium", false, true, false, false},
		{"no pdfinfo and no writer", []string{"soffice", "pdftoppm", "pdftotext", "pdftohtml"}, false, "/x/chromium", false, true, true, false},
		{"no pdfinfo", []string{"soffice", "pdftoppm", "pdftotext", "pdftohtml"}, true, "/x/chromium", false, true, true, false},
		{"no pdftotext", []string{"soffice", "pdftoppm", "pdfinfo", "pdftohtml"}, true, "/x/chromium", false, false, true, false},
		{"nothing on PATH", nil, false, "/x/chromium", false, false, false, false},
	} {
		bin := t.TempDir()
		for _, tool := range c.tools {
			script := "#!/bin/sh\n"
			if tool == "soffice" && c.writer {
				script = writerSoffice
			}
			writeFile(t, filepath.Join(bin, tool), script)
		}
		t.Setenv("PATH", bin)
		t.Setenv("DOCSLICE_BROWSER", c.browser)
		h := Look()
		if h.Slides != c.slides || h.Sheets != c.sheets || h.Office != c.office || h.Documents != c.documents {
			t.Errorf("%s: slides %v sheets %v office %v documents %v; want %v %v %v %v", c.name, h.Slides, h.Sheets, h.Office, h.Documents,
				c.slides, c.sheets, c.office, c.documents)
		}
		var why error
		switch {
		case !c.slides:
		case !contains(c.tools, "pdftohtml"):
			why = ErrNoPdftohtml
		case !c.writer:
			why = draw.ErrNoWriter
		}
		if !errors.Is(h.Docx, why) || (why == nil) != (h.Docx == nil) {
			t.Errorf("%s: a docx cannot be drawn for %v, want %v", c.name, h.Docx, why)
		}
		found := map[string]string{}
		for _, p := range h.Programs {
			found[p.Name] = p.Found
		}
		if len(h.Programs) != 5 {
			t.Errorf("%s: %d programs listed", c.name, len(h.Programs))
		}
		for name, tool := range map[string]string{"soffice (LibreOffice)": "soffice", "pdftoppm (poppler)": "pdftoppm", "pdftotext (poppler)": "pdftotext",
			"pdfinfo (poppler)": "pdfinfo"} {
			want := ""
			if contains(c.tools, tool) {
				want = filepath.Join(bin, tool)
			}
			if found[name] != want {
				t.Errorf("%s: %s found at %q, want %q", c.name, name, found[name], want)
			}
		}
		if found["a Chromium browser"] != c.browser {
			t.Errorf("%s: browser %q", c.name, found["a Chromium browser"])
		}
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
