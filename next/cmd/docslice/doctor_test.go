package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Doctor's last line says whether a docx can be drawn and, when not, why in words; neither soffice without Writer
// nor a missing pdftohtml is a missing program, so neither makes it fail. Without a program slides need, the line
// above that says it is missing is the why.
func TestDoctorSaysWhetherADocxCanBeDrawn(t *testing.T) {
	const writer = "#!/bin/sh\nwhile [ $# -gt 0 ]; do [ \"$1\" = --outdir ] && out=$2; in=$1; shift; done\n" +
		"name=${in##*/}; : > \"$out/${name%.*}.pdf\"\n"
	for _, c := range []struct {
		name, soffice string
		pdftohtml     bool
		noPdfinfo     bool   // a program slides need
		tmp           string // the temporary folder; "" for the usual one
		last          string
	}{
		{"ready", writer, true, false, "", "documents (.docx): ready"},
		{"no writer", "#!/bin/sh\n", true, false, "", "documents (.docx): not ready (LibreOffice Writer is likely missing: soffice made no PDF of a .docx)"},
		{"soffice fails", "#!/bin/sh\nexit 3\n", true, false, "", "documents (.docx): not ready (LibreOffice could not draw a .docx; run `soffice --headless --convert-to pdf` on one to see why)"},
		{"no temporary folder", writer, true, false, "/nonexistent", "documents (.docx): not ready (no .docx could be written to try; check that the temporary folder, $TMPDIR, can be written to)"},
		{"no pdfinfo", writer, true, true, "", "documents (.docx): not ready"},
		{"no pdftohtml", writer, false, false, "", "documents (.docx): not ready (pdftohtml (poppler) is not on PATH)"},
	} {
		bin := t.TempDir()
		tmp := c.tmp
		if tmp == "" {
			tmp = t.TempDir()
		}
		programs := map[string]string{"soffice": c.soffice, "pdftoppm": "#!/bin/sh\n", "pdftotext": "#!/bin/sh\n", "pdfinfo": "#!/bin/sh\n"}
		if c.noPdfinfo {
			delete(programs, "pdfinfo")
		}
		if c.pdftohtml {
			programs["pdftohtml"] = "#!/bin/sh\n"
		}
		for name, script := range programs {
			if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		t.Setenv("PATH", bin)
		t.Setenv("DOCSLICE_BROWSER", "/x/chromium")
		t.Setenv("TMPDIR", tmp)
		r := run(t, "doctor")
		if left, _ := os.ReadDir(tmp); len(left) != 0 {
			t.Errorf("%s: left %v in the temporary folder", c.name, left)
		}
		out := strings.Split(strings.TrimSpace(r.stdout), "\n")
		if (r.code != 0) != c.noPdfinfo || out[len(out)-1] != c.last || strings.Contains("\n"+r.stdout, "\nmissing") != c.noPdfinfo {
			t.Errorf("%s: exit %d, printed\n%s", c.name, r.code, r.stdout)
		}
	}
}

// --draw reaches every command that opens a .docx to read it: the drawer it names is the one refused.
func TestDrawIsPassedOn(t *testing.T) {
	file, folder := filepath.Join(t.TempDir(), "a.docx"), t.TempDir()
	write(t, file, "x")
	bin := t.TempDir()
	for _, name := range []string{"pdftoppm", "pdftotext"} {
		write(t, filepath.Join(bin, name), "#!/bin/sh\n")
		if err := os.Chmod(filepath.Join(bin, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("DOCSLICE_BROWSER", "/x/chromium")
	for _, argv := range [][]string{{"pages", file}, {"look", file, "1", "A1"}, {"find", file, "1", "x"}, {"crop", file, folder, "1", "A1"}, {"document", file, folder}} {
		got := run(t, append([]string{"--draw", "own"}, argv...)...)
		if got.code != 1 || got.stdout != "" || !strings.Contains(got.stderr, "the drawer 'own' does not lay a .docx out") {
			t.Errorf("%v: exit %d, %q, %q", argv, got.code, got.stdout, got.stderr)
		}
	}
	if got := run(t, "find", testFile(t, "slides.pptx"), "1", "Styled"); got.code != 0 || !strings.Contains(got.stdout, "Styled") {
		t.Errorf("find: %+v", got)
	}
}
