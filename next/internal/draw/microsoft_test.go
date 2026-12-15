package draw

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

// asked is one run of osascript as the app would see it.
type asked struct {
	script string
	args   []string
	copied []byte // the file the app is given to open
	made   string // what lay at the place to save when the app was asked: "none", "empty" or "something"
}

// aMac is a Mac with the apps named installed; a request to one is answered by answer, which gets the place to
// save. It returns what was asked, in order, the looks for an app left out.
func aMac(t *testing.T, installed []string, answer func(ctx context.Context, made string) ([]byte, error)) (Microsoft, *[]asked) {
	t.Helper()
	was := system
	system = "darwin"
	t.Cleanup(func() { system = was })
	var all []asked
	return Microsoft{func(ctx context.Context, script string, args ...string) ([]byte, error) {
		if script == whereIs {
			if !reflect.DeepEqual(args[:3], []string{"-l", "JavaScript", "-"}) {
				t.Errorf("an app was looked for with %q", args)
			}
			for _, app := range installed {
				if bundles[app] == args[3] {
					return []byte("/Applications/" + app + ".app\n"), nil
				}
			}
			return []byte("\n"), nil
		}
		a := asked{script: script, args: args, made: "none"}
		a.copied, _ = os.ReadFile(args[1])
		if st, err := os.Stat(args[2]); err == nil && st.Size() == 0 {
			a.made = "empty"
		} else if err == nil {
			a.made = "something"
		}
		all = append(all, a)
		return answer(ctx, args[2])
	}}, &all
}

// writes is an app that saves the PDF.
func writes(_ context.Context, made string) ([]byte, error) {
	return nil, os.WriteFile(made, []byte("%PDF"), 0o644)
}

// fails is osascript ending with what it wrote.
func fails(said string) func(context.Context, string) ([]byte, error) {
	return func(context.Context, string) ([]byte, error) { return []byte(said), errors.New("exit status 1") }
}

func officeFile(t *testing.T, name string) (src, out string) {
	t.Helper()
	src = filepath.Join(t.TempDir(), name)
	if err := writeZip(src, blankDocx); err != nil {
		t.Fatal(err)
	}
	return src, filepath.Join(t.TempDir(), "made.pdf")
}

// inOrder reports whether the parts lie in the text one after another.
func inOrder(text string, parts ...string) bool {
	for _, p := range parts {
		i := strings.Index(text, p)
		if i < 0 {
			return false
		}
		text = text[i+len(p):]
	}
	return true
}

// Word is given a copy of the .docx, of the same name, and the place to save; nothing lies there before, and only the
// PDF is left after.
func TestMicrosoftAsksWordForADocx(t *testing.T) {
	m, all := aMac(t, []string{Word}, writes)
	src, out := officeFile(t, "letter.DOCX")
	if err := m.PDF(src, out); err != nil {
		t.Fatal(err)
	}
	if len(*all) != 1 {
		t.Fatalf("asked %d times", len(*all))
	}
	a := (*all)[0]
	if a.script != documentToPDF || !inOrder(a.script, `tell application "Microsoft Word"`, `open (POSIX file src)`, `set doc to active document`,
		`save as doc file name made file format format PDF`, `on error`, `close doc saving no`, `end try`, `close doc saving no`) {
		t.Errorf("Word was given\n%s", a.script)
	}
	want, _ := os.ReadFile(src)
	if len(a.args) != 3 || a.args[0] != "-" || a.args[2] != out || a.args[1] == src || filepath.Base(a.args[1]) != "letter.DOCX" || !bytes.Equal(a.copied, want) {
		t.Errorf("osascript was run with %q on a file of %d bytes", a.args, len(a.copied))
	}
	if a.made != "none" {
		t.Errorf("at the place to save lay %s", a.made)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(out), "*")); !reflect.DeepEqual(left, []string{out}) {
		t.Errorf("left %v", left)
	}
}

// PowerPoint writes only where a file already lies, so an empty one is there before it is asked; the place is made a
// file outside the tell block, and the deck is closed only after the wait for the PDF.
func TestMicrosoftAsksPowerPointForAPptx(t *testing.T) {
	m, all := aMac(t, []string{PowerPoint}, writes)
	src, out := officeFile(t, "deck.pptx")
	if err := m.PDF(src, out); err != nil {
		t.Fatal(err)
	}
	if len(*all) != 1 {
		t.Fatalf("asked %d times", len(*all))
	}
	a := (*all)[0]
	if a.script != slidesToPDF || !inOrder(a.script, `set target to POSIX file made`, `tell application "Microsoft PowerPoint"`, `open src`,
		`set deck to active presentation`, `save deck in target as save as PDF`, `on error`, `close deck saving no`, `end tell`,
		untilWritten, `tell application "Microsoft PowerPoint" to close deck saving no`) {
		t.Errorf("PowerPoint was given\n%s", a.script)
	}
	if len(a.args) != 3 || a.args[0] != "-" || a.args[2] != out || a.args[1] == src || filepath.Base(a.args[1]) != "deck.pptx" {
		t.Errorf("osascript was run with %q", a.args)
	}
	if a.made != "empty" {
		t.Errorf("at the place to save lay %s; want an empty file", a.made)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(out), "*")); !reflect.DeepEqual(left, []string{out}) {
		t.Errorf("left %v", left)
	}
}

// The wait PowerPoint's script holds ends once the file holds something, and not before.
func TestUntilWrittenWaitsForTheFile(t *testing.T) {
	if _, err := exec.LookPath("osascript"); err != nil || runtime.GOOS != "darwin" {
		t.Skip("no osascript")
	}
	made := filepath.Join(t.TempDir(), "it's made.pdf")
	if err := os.WriteFile(made, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	written := make(chan time.Time, 1)
	go func() {
		time.Sleep(1500 * time.Millisecond)
		os.WriteFile(made, []byte("%PDF"), 0o644)
		written <- time.Now()
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if said, err := osascript(ctx, "on run {made}\n"+untilWritten+"end run\n", "-", made); err != nil {
		t.Fatalf("%v: %s", err, said)
	}
	select {
	case at := <-written:
		if late := time.Since(at); late > 5*time.Second {
			t.Errorf("went on %v after the file was written", late)
		}
	default:
		t.Error("went on before the file held anything")
	}
}

// What went wrong is said with what the person can do, and nothing is left at the place to save: a PDF found there
// would be taken for the file's.
func TestMicrosoftSaysWhatThePersonCanDo(t *testing.T) {
	was := asking
	asking = 50 * time.Millisecond
	defer func() { asking = was }()
	late := func(ctx context.Context, _ string) ([]byte, error) {
		<-ctx.Done()
		return nil, errors.New("signal: killed")
	}
	for _, c := range []struct {
		name   string
		answer func(context.Context, string) ([]byte, error)
		docx   string
		pptx   string
	}{
		{"no permission", fails("execution error: Not authorized to send Apple events to Microsoft Word. (-1743)\n"),
			"macOS has not let this terminal control Microsoft Word: allow it in System Settings > Privacy & Security > Automation, under the terminal or the app docslice runs in, and run this again",
			"macOS has not let this terminal control Microsoft PowerPoint: allow it in System Settings > Privacy & Security > Automation, under the terminal or the app docslice runs in, and run this again"},
		{"past the limit", late,
			"Microsoft Word did not answer within 50ms: a dialog may be waiting, in Microsoft Word or from macOS asking whether it may be controlled. Answer it, close what docslice opened in Microsoft Word, and run this again",
			"Microsoft PowerPoint did not answer within 50ms: a dialog may be waiting, in Microsoft PowerPoint or from macOS asking whether it may be controlled. Answer it, close what docslice opened in Microsoft PowerPoint, and run this again"},
		{"past AppleScript's own limit", fails("execution error: Microsoft Word got an error: AppleEvent timed out. (-1712)\n"),
			"Microsoft Word did not answer within the time AppleScript waits: a dialog may be waiting, in Microsoft Word or from macOS asking whether it may be controlled. Answer it, close what docslice opened in Microsoft Word, and run this again",
			"Microsoft PowerPoint did not answer within the time AppleScript waits: a dialog may be waiting, in Microsoft PowerPoint or from macOS asking whether it may be controlled. Answer it, close what docslice opened in Microsoft PowerPoint, and run this again"},
		{"another failure", fails("36:41: execution error: the file is damaged (-50)\n"),
			"Microsoft Word could not make the PDF: 36:41: execution error: the file is damaged (-50) (exit status 1)",
			"Microsoft PowerPoint could not make the PDF: 36:41: execution error: the file is damaged (-50) (exit status 1)"},
		{"nothing written", func(context.Context, string) ([]byte, error) { return nil, nil },
			"Microsoft Word made no PDF", "Microsoft PowerPoint made no PDF"},
	} {
		for name, want := range map[string]string{"letter.docx": c.docx, "deck.pptx": c.pptx} {
			m, _ := aMac(t, []string{Word, PowerPoint}, c.answer)
			src, out := officeFile(t, name)
			err := m.PDF(src, out)
			if err == nil || err.Error() != want {
				t.Errorf("%s, %s: %v", c.name, name, err)
			}
			if got := errors.Is(err, ErrNoPDF); got != (c.name == "nothing written") {
				t.Errorf("%s, %s: no PDF made is %v", c.name, name, got)
			}
			if left, _ := filepath.Glob(filepath.Join(filepath.Dir(out), "*")); len(left) != 0 {
				t.Errorf("%s, %s: left %v", c.name, name, left)
			}
		}
	}
}

// An app that is not installed is named before anything is asked of it.
func TestMicrosoftNamesTheAppThatIsNotInstalled(t *testing.T) {
	for name, want := range map[string]string{
		"letter.docx": "Microsoft Word is not installed on this Mac, and letter.docx needs it; `docslice doctor` says what can be drawn here",
		"deck.pptx":   "Microsoft PowerPoint is not installed on this Mac, and deck.pptx needs it; `docslice doctor` says what can be drawn here",
	} {
		m, all := aMac(t, nil, writes)
		src, out := officeFile(t, name)
		if err := m.PDF(src, out); err == nil || err.Error() != want {
			t.Errorf("%s: %v", name, err)
		}
		if len(*all) != 0 {
			t.Errorf("%s: asked %d times", name, len(*all))
		}
	}
	m, all := aMac(t, []string{Word, PowerPoint}, writes)
	if err := m.PDF("/a/book.xlsx", "/a/book.pdf"); err == nil || !strings.Contains(err.Error(), "a .docx or a .pptx only") || len(*all) != 0 {
		t.Errorf("a workbook: %v, asked %d times", err, len(*all))
	}
}

// Where an app is, is asked of macOS by the app's bundle name, and starts nothing.
func TestWhereAnAppIs(t *testing.T) {
	if _, err := exec.LookPath("osascript"); err != nil || runtime.GOOS != "darwin" {
		t.Skip("no osascript")
	}
	for id, want := range map[string]string{"com.apple.finder": "Finder.app", "io.github.marromugi.docslice.none": ""} {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		said, err := osascript(ctx, whereIs, "-l", "JavaScript", "-", id)
		cancel()
		if got := strings.TrimSpace(string(said)); err != nil || filepath.Base(got) != want && got != want {
			t.Errorf("%s is at %q, %v", id, got, err)
		}
	}
}

// osascript that runs past the limit is stopped.
func TestMicrosoftStopsOsascriptThatHangs(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "osascript"), []byte("#!/bin/sh\n[ \"$1\" = -l ] && { echo /Applications/Word.app; exit 0; }\nexec /bin/sleep 20\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	was, on := asking, system
	asking, system = 200*time.Millisecond, "darwin"
	defer func() { asking, system = was, on }()
	src, out := officeFile(t, "letter.docx")
	start := time.Now()
	if err := (Microsoft{}).PDF(src, out); err == nil || !strings.Contains(err.Error(), "Microsoft Word did not answer within 200ms") {
		t.Errorf("PDF = %v", err)
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("stopped after %v", took)
	}
}

// Off a Mac, Microsoft Office is refused wherever it is chosen, before anything is run.
func TestMicrosoftIsRefusedOffAMac(t *testing.T) {
	fakePrograms(t, map[string]string{"soffice": "", "pdftoppm": "", "pdftotext": "", "pdfinfo": "", "osascript": ""})
	t.Setenv("DOCSLICE_BROWSER", "/a/browser")
	t.Setenv("DOCSLICE_DRAW", "")
	was := system
	system = "linux"
	defer func() { system = was }()
	const want = "Microsoft Office is asked through AppleScript, which works on a Mac only; draw with LibreOffice here (DOCSLICE_OFFICE=libreoffice, or --draw libreoffice)"
	t.Setenv("DOCSLICE_OFFICE", "microsoft")
	if _, err := Office(); err == nil || err.Error() != want {
		t.Errorf("Office: %v", err)
	}
	for _, path := range []string{"deck.pptx", "letter.docx", "book.xlsx"} {
		if _, err := New("", path); err == nil || err.Error() != want {
			t.Errorf("New for %s: %v", path, err)
		}
	}
	if err := DrawsDocx(); err == nil || err.Error() != want {
		t.Errorf("DrawsDocx: %v", err)
	}
	t.Setenv("DOCSLICE_OFFICE", "")
	if _, err := New("microsoft", "deck.pptx"); err == nil || err.Error() != want {
		t.Errorf("New(microsoft): %v", err)
	}
	if err := (Microsoft{}).PDF("/a/deck.pptx", "/a/deck.pdf"); err == nil || err.Error() != want {
		t.Errorf("PDF: %v", err)
	}
	if _, err := os.Stat(filepath.Join(filepath.SplitList(os.Getenv("PATH"))[0], "osascript.out.args")); err == nil {
		t.Error("osascript was run")
	}
}

// $DOCSLICE_OFFICE chooses who makes the PDF of slides and of a document when no drawer is named; a sheet is Own's,
// whose charts and EMF images stay LibreOffice's.
func TestTheOfficeChosenDraws(t *testing.T) {
	fakePrograms(t, map[string]string{"soffice": "", "pdftoppm": "", "pdftotext": "", "pdfinfo": "", "osascript": ""})
	t.Setenv("DOCSLICE_BROWSER", "/a/browser")
	was := system
	system = "darwin"
	defer func() { system = was }()
	sheets := &Own{"/a/browser", LibreOffice{}, LibreOffice{}}
	for _, c := range []struct {
		office, env, name, path string
		want                    Drawer
	}{
		{"microsoft", "", "", "deck.pptx", &Printed{Microsoft{}}},
		{"microsoft", "", "", "letter.DOCX", &Printed{Microsoft{}}},
		{"microsoft", "", "", "book.xlsx", sheets},
		{"microsoft", "", "", "book.xlsm", sheets},
		{"microsoft", "libreoffice", "", "deck.pptx", &Printed{LibreOffice{}}},
		{"microsoft", "", "libreoffice", "letter.docx", &Printed{LibreOffice{}}},
		{"microsoft", "", "own", "deck.pptx", sheets},
		{"libreoffice", "", "", "deck.pptx", &Printed{LibreOffice{}}},
		{"libreoffice", "", "microsoft", "deck.pptx", &Printed{Microsoft{}}},
		{"", "microsoft", "", "letter.docx", &Printed{Microsoft{}}},
		{"", "", "microsoft", "letter.docx", &Printed{Microsoft{}}},
	} {
		t.Setenv("DOCSLICE_OFFICE", c.office)
		t.Setenv("DOCSLICE_DRAW", c.env)
		got, err := New(c.name, c.path)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("New(%q, %q) with DOCSLICE_OFFICE=%q DOCSLICE_DRAW=%q = %#v, %v; want %#v", c.name, c.path, c.office, c.env, got, err, c.want)
		}
	}
	t.Setenv("DOCSLICE_DRAW", "")
	for office, want := range map[string]string{"": "libreoffice", "libreoffice": "libreoffice", "microsoft": "microsoft"} {
		t.Setenv("DOCSLICE_OFFICE", office)
		if got, err := Office(); err != nil || got != want {
			t.Errorf("Office with DOCSLICE_OFFICE=%q = %q, %v", office, got, err)
		}
	}
	t.Setenv("DOCSLICE_OFFICE", "excel")
	const want = "DOCSLICE_OFFICE is 'excel'; one of: libreoffice, microsoft"
	if _, err := Office(); err == nil || err.Error() != want {
		t.Errorf("Office: %v", err)
	}
	for _, name := range []string{"", "libreoffice", "own"} {
		if _, err := New(name, "book.xlsx"); err == nil || err.Error() != want {
			t.Errorf("New(%q): %v", name, err)
		}
	}
	if err := DrawsDocx(); err == nil || err.Error() != want {
		t.Errorf("DrawsDocx: %v", err)
	}
}

func TestNewMicrosoftNamesWhatIsMissing(t *testing.T) {
	was := system
	system = "darwin"
	defer func() { system = was }()
	t.Setenv("DOCSLICE_OFFICE", "")
	tools := map[string]string{"osascript": "", "pdftoppm": "", "pdftotext": "", "pdfinfo": ""}
	for tool, of := range map[string]string{"osascript": "macOS", "pdftoppm": "poppler", "pdftotext": "poppler", "pdfinfo": "poppler"} {
		here := maps.Clone(tools)
		delete(here, tool)
		fakePrograms(t, here)
		t.Setenv("PATH", filepath.SplitList(os.Getenv("PATH"))[0])
		if _, err := New("microsoft", "deck.pptx"); err == nil || err.Error() != "the microsoft drawer needs `"+tool+"` on PATH ("+of+")" {
			t.Errorf("without %s: %v", tool, err)
		}
	}
}

// What Printed does for any office program holds for Microsoft Office: its PDF is kept in a folder of its own name,
// its mark carries its name, a .docx with a date is given with the date the file keeps, and no PDF made names the
// file and doctor.
func TestPrintedByMicrosoft(t *testing.T) {
	fakePrograms(t, map[string]string{"pdftotext": `<doc><page width="10" height="10"><word xMin="1" yMin="2" xMax="3" yMax="4">a</word></page></doc>`})
	cache := t.TempDir()
	t.Setenv("DOCSLICE_CACHE", cache)
	m, all := aMac(t, []string{Word, PowerPoint}, writes)
	dir := t.TempDir()
	dated := filepath.Join(dir, "dated.docx")
	parts := maps.Clone(blankDocx)
	parts["word/document.xml"] = body(field(fieldText, ` DATE \@ "yyyy-MM-dd" `))
	if err := writeZip(dated, parts); err != nil {
		t.Fatal(err)
	}
	mark, err := Printed{m}.Mark(dated)
	if err != nil || mark.Drawer != "microsoft" || mark.Of != "the file, or the pages and the words Microsoft Office draws of it with the fonts at hand," {
		t.Errorf("the mark is %+v, %v", mark, err)
	}
	if again, err := (Printed{m}).Mark(dated); err != nil || again != mark || len(*all) != 1 {
		t.Errorf("marked again: %+v, %v, Word asked %d times", again, err, len(*all))
	}
	kept, err := filepath.Glob(filepath.Join(cache, "dated.docx-*-microsoft", "*"))
	if err != nil || len(kept) != 1 || filepath.Base(kept[0]) != "dated.pdf" {
		t.Errorf("the cache holds %v, %v; want the PDF alone, in a folder of Microsoft Office's", kept, err)
	}
	original, _ := os.ReadFile(dated)
	wanted := filepath.Join(dir, "wanted.docx")
	if had, err := withDatesKept(dated, wanted); err != nil || !had {
		t.Fatalf("the file's dates: %v, %v", had, err)
	}
	want, _ := os.ReadFile(wanted)
	if a := (*all)[0]; filepath.Base(a.args[1]) != "dated.docx" || bytes.Equal(a.copied, original) || !sameParts(t, a.copied, want) {
		t.Errorf("Word was given %q, %d bytes; want the copy that keeps the file's date", a.args[1], len(a.copied))
	}

	m, _ = aMac(t, []string{Word, PowerPoint}, func(context.Context, string) ([]byte, error) { return nil, nil })
	deck := filepath.Join(dir, "deck.pptx")
	if err := writeZip(deck, blankDocx); err != nil {
		t.Fatal(err)
	}
	if _, err := (Printed{m}).Pages(deck); err == nil || err.Error() != "Microsoft PowerPoint made no PDF of "+deck+"; `docslice doctor` says what can be drawn here" {
		t.Errorf("no PDF made: %v", err)
	}
}

// sameParts reports whether two zips hold the same parts.
func sameParts(t *testing.T, a, b []byte) bool {
	t.Helper()
	read := func(data []byte) map[string]string {
		z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			t.Fatal(err)
		}
		parts := map[string]string{}
		for _, f := range z.File {
			text, err := readPart(f)
			if err != nil {
				t.Fatal(err)
			}
			parts[f.Name] = string(text)
		}
		return parts
	}
	return reflect.DeepEqual(read(a), read(b))
}
