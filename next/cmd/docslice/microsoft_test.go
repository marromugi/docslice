package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// With Microsoft Office chosen, doctor says which of its apps are here, and why Word drew no docx in words that say
// what to do. An app that is not installed is a missing program; Word that is not let is not. A sheet's charts are
// Excel's, and LibreOffice is for its EMF images only.
func TestDoctorWithMicrosoftOffice(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Microsoft Office is chosen on a Mac only")
	}
	osascript := func(installed, answer string) string {
		return "#!/bin/sh\nif [ \"$1\" = -l ]; then case \"$4\" in " + installed + ") echo \"/Applications/$4.app\";; esac; exit 0; fi\n" +
			"cat > /dev/null\n" + answer + "\n"
	}
	const both = "com.microsoft.Word|com.microsoft.Powerpoint"
	const all = both + "|com.microsoft.Excel"
	for _, c := range []struct {
		name, osascript string
		code            int
		want            []string
		noPdftohtml     bool
	}{
		{"no pdftohtml", osascript(all, `printf pdf > "$3"`), 0, []string{"documents (.docx): not ready (pdftohtml (poppler) is not on PATH)"}, true},
		{"ready", osascript(all, `printf pdf > "$3"`), 0, []string{
			"ok       osascript (macOS): BIN/osascript  - for asking Microsoft Office",
			"ok       Microsoft PowerPoint: /Applications/com.microsoft.Powerpoint.app  - for pictures of slides",
			"ok       Microsoft Word: /Applications/com.microsoft.Word.app  - for pictures of documents",
			"ok       Microsoft Excel: /Applications/com.microsoft.Excel.app  - for pictures of a sheet's charts",
			"ok       soffice (LibreOffice): BIN/soffice  - for pictures of a sheet's EMF images",
			"ok       pdfinfo (poppler): BIN/pdfinfo  - for pictures of slides; pages of documents; pictures of a sheet's charts",
			"slides (.pptx): ready", "sheets (.xlsx): ready", "documents (.docx): ready"}, false},
		{"no Excel", osascript(both, `printf pdf > "$3"`), 1, []string{
			"missing  Microsoft Excel: not found (among the apps installed on this Mac)  - for pictures of a sheet's charts",
			"slides (.pptx): ready", "sheets (.xlsx): ready (a sheet with charts is not drawn without osascript, Microsoft Excel and pdfinfo)", "documents (.docx): ready"}, false},
		{"no Office", osascript("none", ""), 1, []string{
			"missing  Microsoft PowerPoint: not found (among the apps installed on this Mac)  - for pictures of slides",
			"missing  Microsoft Word: not found (among the apps installed on this Mac)  - for pictures of documents",
			"missing  Microsoft Excel: not found (among the apps installed on this Mac)  - for pictures of a sheet's charts",
			"slides (.pptx): not ready", "sheets (.xlsx): ready (a sheet with charts is not drawn without osascript, Microsoft Excel and pdfinfo)", "documents (.docx): not ready"}, false},
		{"osascript fails", "#!/bin/sh\necho broken >&2; exit 1\n", 1, []string{
			"missing  Microsoft Word: not found (Microsoft Word could not be looked for on this Mac: broken (exit status 1))  - for pictures of documents",
			"documents (.docx): not ready"}, false},
		{"not let", osascript(all, `echo "execution error: Not authorized to send Apple events to Microsoft Word. (-1743)" >&2; exit 1`), 0, []string{
			"slides (.pptx): ready",
			"documents (.docx): not ready (macOS has not let this terminal control Microsoft Word: allow it in System Settings > Privacy & Security > Automation, under the terminal or the app docslice runs in, and run this again)"}, false},
	} {
		bin := t.TempDir()
		programs := map[string]string{"osascript": c.osascript}
		for _, name := range []string{"soffice", "pdftoppm", "pdftotext", "pdfinfo", "pdftohtml"} {
			programs[name] = "#!/bin/sh\n"
		}
		if c.noPdftohtml {
			delete(programs, "pdftohtml")
		}
		for name, script := range programs {
			if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		t.Setenv("PATH", bin+":/bin") // the stand-in for osascript runs cat
		t.Setenv("DOCSLICE_BROWSER", "/x/chromium")
		t.Setenv("DOCSLICE_OFFICE", "microsoft")
		tmp := t.TempDir()
		t.Setenv("TMPDIR", tmp)
		r := run(t, "doctor")
		if left, _ := os.ReadDir(tmp); len(left) != 0 {
			t.Errorf("%s: left %v in the temporary folder", c.name, left)
		}
		if r.code != c.code {
			t.Errorf("%s: exit %d, %q", c.name, r.code, r.stderr)
		}
		for _, line := range c.want {
			if line = strings.ReplaceAll(line, "BIN", bin); !strings.Contains("\n"+r.stdout, "\n"+line+"\n") {
				t.Errorf("%s: no line %q in\n%s", c.name, line, r.stdout)
			}
		}
	}
}

// doctor says after the sheets what a sheet's charts and EMF images are not drawn without: LibreOffice for both with
// nothing chosen; with Microsoft Office chosen, osascript, Excel and pdfinfo for the charts and LibreOffice for the EMF images.
func TestDoctorSaysWhatASheetIsNotDrawnWithout(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Microsoft Office is chosen on a Mac only")
	}
	const charts, images = "a sheet with charts is not drawn without osascript, Microsoft Excel and pdfinfo", "EMF images are not drawn without soffice"
	for _, c := range []struct {
		office, installed string
		without           []string
		want              string
	}{
		{"", "none", nil, "sheets (.xlsx): ready"},
		{"", "none", []string{"soffice"}, "sheets (.xlsx): ready (charts and EMF images are not drawn without soffice)"},
		{"microsoft", "com.microsoft.Excel", nil, "sheets (.xlsx): ready"},
		{"microsoft", "com.microsoft.Excel", []string{"soffice"}, "sheets (.xlsx): ready (" + images + ")"},
		{"microsoft", "none", nil, "sheets (.xlsx): ready (" + charts + ")"},
		{"microsoft", "none", []string{"soffice"}, "sheets (.xlsx): ready (" + charts + "; " + images + ")"},
		{"microsoft", "com.microsoft.Excel", []string{"pdfinfo"}, "sheets (.xlsx): ready (" + charts + ")"},
		{"microsoft", "com.microsoft.Excel", []string{"osascript"}, "sheets (.xlsx): ready (" + charts + ")"},
	} {
		bin := t.TempDir()
		programs := map[string]string{"osascript": "#!/bin/sh\ncase \"$4\" in " + c.installed + ") echo \"/Applications/$4.app\";; esac\n"}
		for _, name := range []string{"soffice", "pdftoppm", "pdftotext", "pdfinfo"} {
			programs[name] = "#!/bin/sh\n"
		}
		for _, name := range c.without {
			delete(programs, name)
		}
		for name, script := range programs {
			if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		t.Setenv("PATH", bin+":/bin")
		t.Setenv("DOCSLICE_BROWSER", "/x/chromium")
		t.Setenv("DOCSLICE_OFFICE", c.office)
		if r := run(t, "doctor"); !strings.Contains("\n"+r.stdout, "\n"+c.want+"\n") {
			t.Errorf("office %q without %v, with %s installed: no line %q in\n%s", c.office, c.without, c.installed, c.want, r.stdout)
		}
	}
}

// An office program that is none is refused by doctor and by a command that draws; microsoft is a drawer DOCSLICE_DRAW takes.
func TestTheOfficeProgramIsChosen(t *testing.T) {
	t.Setenv("DOCSLICE_OFFICE", "excel")
	for _, argv := range [][]string{{"doctor"}, {"pages", testFile(t, "slides.pptx"), "-o", t.TempDir()}, {"pages", testFile(t, "book.xlsx"), "-o", t.TempDir()}} {
		if r := run(t, argv...); r.code != 1 || !strings.Contains(r.stderr, "DOCSLICE_OFFICE is 'excel'; one of: libreoffice, microsoft") {
			t.Errorf("%v: exit %d, %q, %q", argv, r.code, r.stdout, r.stderr)
		}
	}
	t.Setenv("DOCSLICE_OFFICE", "")
	t.Setenv("PATH", t.TempDir())
	t.Setenv("DOCSLICE_DRAW", "microsoft")
	want := "the microsoft drawer needs `osascript` on PATH (macOS)"
	if runtime.GOOS != "darwin" {
		want = "works on a Mac only; choose another drawer here"
	}
	if r := run(t, "pages", testFile(t, "slides.pptx"), "-o", t.TempDir()); r.code != 1 || !strings.Contains(r.stderr, want) {
		t.Errorf("DOCSLICE_DRAW=microsoft: exit %d, %q", r.code, r.stderr)
	}
}

// The container is told which drawer and which office program were chosen outside, so that one it cannot run is
// refused there in words, and not replaced.
func TestTheContainerIsToldWhatWasChosen(t *testing.T) {
	fake := filepath.Join(t.TempDir(), "fake")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(program, "pages", testFile(t, "slides.pptx"))
	cmd.Dir = here
	cmd.Env = append(os.Environ(), "DOCSLICE_CACHE="+t.TempDir(), "DOCSLICE_IMAGE=image", "DOCSLICE_CONTAINER="+fake, "DOCSLICE_DRAW=own", "DOCSLICE_OFFICE=microsoft")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, want := range []string{"-e\nDOCSLICE_DRAW=own\n", "-e\nDOCSLICE_OFFICE=microsoft\n"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("the container is not given %q:\n%s", want, out)
		}
	}
}
