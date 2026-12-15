package steps

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/draw"
)

// fakeOsascript is osascript on a Mac where the apps of the bundle names are installed; a request to one is answered
// by the lines of answer, which find the place to save in $3.
func fakeOsascript(installed, answer string) string {
	return "#!/bin/sh\nif [ \"$1\" = -l ]; then case \"$4\" in " + installed + ") echo \"/Applications/$4.app\";; esac; exit 0; fi\n" +
		"cat > /dev/null\n" + answer + "\n"
}

const (
	bothApps  = "com.microsoft.Word|com.microsoft.Powerpoint"
	allApps   = bothApps + "|com.microsoft.Excel"
	savesPDF  = `printf pdf > "$3"`
	notLet    = `echo "execution error: Not authorized to send Apple events to Microsoft Word. (-1743)" >&2; exit 1`
	fewWords  = `<doc><page width="10" height="10"><word xMin="1" yMin="2" xMax="3" yMax="4">a</word></page></doc>`
	sayWords  = "#!/bin/sh\ncat <<'END'\n" + fewWords + "\nEND\n"
	doNothing = "#!/bin/sh\n"
)

// With Microsoft Office chosen, Doctor lists what it needs: osascript and the three apps, each for its own format, and
// LibreOffice for a sheet's EMF images only. A docx is tried with Word.
func TestDoctorWithMicrosoftOffice(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Microsoft Office is chosen on a Mac only")
	}
	poppler := []string{"pdftoppm", "pdftotext", "pdfinfo", "pdftohtml"}
	for _, c := range []struct {
		name                              string
		tools                             []string
		osascript                         string // "" for none
		slides, sheets, office, documents bool
		why                               string // "" when nothing says why a docx is not drawn
		charts                            bool
	}{
		{"everything", append([]string{"soffice"}, poppler...), fakeOsascript(allApps, savesPDF), true, true, true, true, "", true},
		{"no Excel", append([]string{"soffice"}, poppler...), fakeOsascript(bothApps, savesPDF), true, true, true, true, "", false},
		{"no LibreOffice", poppler, fakeOsascript(allApps, savesPDF), true, true, false, true, "", true},
		{"no Word", poppler, fakeOsascript("com.microsoft.Powerpoint", savesPDF), true, true, false, false, "", false},
		{"no PowerPoint", poppler, fakeOsascript("com.microsoft.Word", savesPDF), false, true, false, true, "", false},
		{"no Office", append([]string{"soffice"}, poppler...), fakeOsascript("none", savesPDF), false, true, true, false, "", false},
		{"no osascript", append([]string{"soffice"}, poppler...), "", false, true, true, false, "", false},
		{"no pdfinfo", []string{"pdftoppm", "pdftotext", "pdftohtml"}, fakeOsascript(allApps, savesPDF), false, true, false, false, "", false},
		{"no pdftohtml", []string{"pdftoppm", "pdftotext", "pdfinfo"}, fakeOsascript(bothApps, savesPDF), true, true, false, false, ErrNoPdftohtml.Error(), false},
		{"osascript fails", poppler, "#!/bin/sh\necho broken >&2; exit 1\n", false, true, false, false, "", false},
		{"not let", poppler, fakeOsascript(bothApps, notLet), true, true, false, false, "macOS has not let this terminal control Microsoft Word", false},
		{"Word saves nothing", poppler, fakeOsascript(bothApps, ""), true, true, false, false, "Microsoft Word made no PDF", false},
	} {
		bin := t.TempDir()
		for _, tool := range c.tools {
			writeFile(t, filepath.Join(bin, tool), doNothing)
		}
		if c.osascript != "" {
			writeFile(t, filepath.Join(bin, "osascript"), c.osascript)
		}
		t.Setenv("PATH", bin+":/bin") // the fake osascript runs cat
		t.Setenv("DOCSLICE_BROWSER", "/x/chromium")
		t.Setenv("DOCSLICE_OFFICE", "microsoft")
		h := Doctor()
		if h.Slides != c.slides || h.Sheets != c.sheets || h.Office != c.office || h.Documents != c.documents || h.Charts != c.charts {
			t.Errorf("%s: slides %v sheets %v office %v documents %v charts %v; want %v %v %v %v %v", c.name, h.Slides, h.Sheets, h.Office, h.Documents, h.Charts,
				c.slides, c.sheets, c.office, c.documents, c.charts)
		}
		if (h.Docx == nil) != (c.why == "") || h.Docx != nil && !strings.Contains(h.Docx.Error(), c.why) {
			t.Errorf("%s: a docx cannot be drawn for %v, want %q", c.name, h.Docx, c.why)
		}
		var names []string
		found := map[string]string{}
		for _, p := range h.Programs {
			names = append(names, p.Name)
			found[p.Name] = p.Found
		}
		if got := strings.Join(names, ", "); got != "osascript (macOS), Microsoft PowerPoint, Microsoft Word, Microsoft Excel, soffice (LibreOffice), pdftoppm (poppler), pdftotext (poppler), pdfinfo (poppler), a Chromium browser" {
			t.Errorf("%s: lists %s", c.name, got)
		}
		want := map[string]string{"osascript (macOS)": "", draw.PowerPoint: "", draw.Word: "", draw.Excel: ""}
		if c.osascript != "" {
			want["osascript (macOS)"] = filepath.Join(bin, "osascript")
			if strings.Contains(c.osascript, "com.microsoft.Powerpoint") {
				want[draw.PowerPoint] = "/Applications/com.microsoft.Powerpoint.app"
			}
			if strings.Contains(c.osascript, "com.microsoft.Word") {
				want[draw.Word] = "/Applications/com.microsoft.Word.app"
			}
			if strings.Contains(c.osascript, "com.microsoft.Excel") {
				want[draw.Excel] = "/Applications/com.microsoft.Excel.app"
			}
		}
		for name, where := range want {
			if found[name] != where {
				t.Errorf("%s: %s found at %q, want %q", c.name, name, found[name], where)
			}
		}
	}
}

// Pages drawn by one office program are not taken for the other's: every step on the folder stops and names both.
func TestPagesOfTheOtherOfficeProgramAreRefused(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Microsoft Office is chosen on a Mac only")
	}
	nothingDraws(t)
	bin := filepath.SplitList(os.Getenv("PATH"))[0]
	writeFile(t, filepath.Join(bin, "osascript"), fakeOsascript(bothApps, savesPDF))
	writeFile(t, filepath.Join(bin, "pdftotext"), sayWords)
	writeFile(t, filepath.Join(bin, "soffice"), writerSoffice)
	t.Setenv("PATH", bin+":/bin")
	deck := testFile(t, "slides.pptx")
	t.Setenv("DOCSLICE_OFFICE", "microsoft")
	stopsUnchanged(t, deck, builtFolder(t, `{"drawer": "libreoffice", "sum": "any"}`), "",
		"were drawn by libreoffice and are now drawn by microsoft", true)
	t.Setenv("DOCSLICE_OFFICE", "")
	stopsUnchanged(t, deck, builtFolder(t, `{"drawer": "microsoft", "sum": "any"}`), "",
		"were drawn by microsoft and are now drawn by libreoffice", true)
}

// The pages of a sheet drawn with one office program's charts are not taken for the other's, nor those drawn with
// nobody's: every step on the folder stops and says who draws them now.
func TestSheetsOfTheOtherOfficeProgramAreRefused(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Microsoft Office is chosen on a Mac only")
	}
	nothingDraws(t)
	book := testFile(t, "book.xlsx")
	markWith := func(office string) string {
		t.Helper()
		t.Setenv("DOCSLICE_OFFICE", office)
		d, err := draw.New("", book)
		if err != nil {
			t.Fatal(err)
		}
		m, err := d.Mark(book)
		if err != nil {
			t.Fatal(err)
		}
		return `{"drawer": "` + m.Drawer + `", "sum": "` + m.Sum + `"}`
	}
	libreoffice, microsoft := markWith(""), markWith("microsoft")
	stopsUnchanged(t, book, builtFolder(t, libreoffice), "",
		"no longer fit the drawing: the file, or the programs that draw its charts (microsoft) and its EMF images (libreoffice), changed since they were drawn by own", true)
	t.Setenv("DOCSLICE_OFFICE", "")
	stopsUnchanged(t, book, builtFolder(t, microsoft), "",
		"no longer fit the drawing: the file, or the programs that draw its charts (libreoffice) and its EMF images (libreoffice), changed since they were drawn by own", true)
	if err := os.Remove(filepath.Join(os.Getenv("PATH"), "soffice")); err != nil { // nobody draws them
		t.Fatal(err)
	}
	stopsUnchanged(t, book, builtFolder(t, libreoffice), "",
		"no longer fit the drawing: the file, or the programs that draw its charts (none) and its EMF images (none), changed since they were drawn by own", true)
}

// With nothing chosen, slides and documents need LibreOffice and all of poppler, and LibreOffice's line says all it
// is for.
func TestDoctorWithLibreOfficeNeedsItAndPoppler(t *testing.T) {
	for _, c := range []struct {
		name              string
		tools             []string
		slides, documents bool
	}{
		{"everything", []string{"soffice", "pdftoppm", "pdftotext", "pdfinfo", "pdftohtml"}, true, true},
		{"no pdftoppm", []string{"soffice", "pdftotext", "pdfinfo", "pdftohtml"}, false, false},
		{"no LibreOffice", []string{"pdftoppm", "pdftotext", "pdfinfo", "pdftohtml"}, false, false},
	} {
		bin := t.TempDir()
		for _, tool := range c.tools {
			script := doNothing
			if tool == "soffice" {
				script = writerSoffice
			}
			writeFile(t, filepath.Join(bin, tool), script)
		}
		t.Setenv("PATH", bin)
		t.Setenv("DOCSLICE_BROWSER", "/x/chromium")
		h := Doctor()
		if h.Slides != c.slides || h.Documents != c.documents || h.Docx != nil {
			t.Errorf("%s: slides %v documents %v, %v; want %v %v", c.name, h.Slides, h.Documents, h.Docx, c.slides, c.documents)
		}
		if want := slices.Contains(c.tools, "soffice"); h.Charts != want || h.Office != want {
			t.Errorf("%s: charts %v office %v, want both %v", c.name, h.Charts, h.Office, want)
		}
		if p := h.Programs[0]; p.Name != "soffice (LibreOffice)" || p.Use != "pictures of slides and documents; pictures of a sheet's charts and EMF images" {
			t.Errorf("%s: the first program is %+v", c.name, p)
		}
	}
}
