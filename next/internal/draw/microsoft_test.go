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
	kept   bool   // something lay where the PDF is kept when the app was asked
	made   string // what lay at the place to save when the app was asked: "none", "empty" or "something"
}

// aMac is a Mac with the apps named installed; a request to one is answered by answer, which gets the place to
// save. It returns what was asked, in order, the looks for an app left out. kept is where the PDFs are kept.
func aMac(t *testing.T, installed []string, kept string, answer func(ctx context.Context, made string) ([]byte, error)) (Microsoft, *[]asked) {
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
		if left, _ := filepath.Glob(filepath.Join(kept, "*.pdf")); len(left) != 0 {
			a.kept = true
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

// The scripts as they were written from the spike's, whole: a change to one is a change here too, and is run against
// Microsoft Office before it is made.
const (
	wordScript = `on run {src, made}
	tell application "Microsoft Word"
		open (POSIX file src)
		set doc to active document
		try
			save as doc file name made file format format PDF
		on error what number n
			close doc saving no
			error what number n
		end try
		close doc saving no
	end tell
end run
`
	powerPointScript = `on run {src, made}
	set target to POSIX file made
	tell application "Microsoft PowerPoint"
		open src
		set deck to active presentation
		try
			save deck in target as save as PDF
		on error what number n
			close deck saving no
			error what number n
		end try
	end tell
	repeat 120 times
		try
			do shell script "test -s " & quoted form of made
			exit repeat
		end try
		delay 1
	end repeat
	tell application "Microsoft PowerPoint" to close deck saving no
end run
`
)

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
	src, out := officeFile(t, "letter.DOCX")
	m, all := aMac(t, []string{Word}, filepath.Dir(out), writes)
	if err := m.PDF(src, out); err != nil {
		t.Fatal(err)
	}
	if len(*all) != 1 {
		t.Fatalf("asked %d times", len(*all))
	}
	a := (*all)[0]
	if a.script != wordScript || !inOrder(a.script, `tell application "Microsoft Word"`, `open (POSIX file src)`, `set doc to active document`,
		`save as doc file name made file format format PDF`, `on error`, `close doc saving no`, `end try`, `close doc saving no`) {
		t.Errorf("Word was given\n%s", a.script)
	}
	want, _ := os.ReadFile(src)
	if !reflect.DeepEqual(a.args, []string{"-", filepath.Join(filepath.Dir(out), "asked", "letter.DOCX"), filepath.Join(filepath.Dir(out), "asked", "made.pdf")}) || !bytes.Equal(a.copied, want) {
		t.Errorf("osascript was run with %q on a file of %d bytes", a.args, len(a.copied))
	}
	if a.made != "none" || a.kept {
		t.Errorf("at the place to save lay %s; where the PDF is kept, something: %v", a.made, a.kept)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(out), "*")); !reflect.DeepEqual(left, []string{out}) {
		t.Errorf("left %v", left)
	}
}

// PowerPoint writes only where a file already lies, so an empty one is there before it is asked; the place is made a
// file outside the tell block, and the deck is closed only after the wait for the PDF.
func TestMicrosoftAsksPowerPointForAPptx(t *testing.T) {
	src, out := officeFile(t, "deck.pptx")
	m, all := aMac(t, []string{PowerPoint}, filepath.Dir(out), writes)
	if err := m.PDF(src, out); err != nil {
		t.Fatal(err)
	}
	if len(*all) != 1 {
		t.Fatalf("asked %d times", len(*all))
	}
	a := (*all)[0]
	if a.script != powerPointScript || !inOrder(a.script, `set target to POSIX file made`, `tell application "Microsoft PowerPoint"`, `open src`,
		`set deck to active presentation`, `save deck in target as save as PDF`, `on error`, `close deck saving no`, `end tell`,
		untilWritten, `tell application "Microsoft PowerPoint" to close deck saving no`) {
		t.Errorf("PowerPoint was given\n%s", a.script)
	}
	if !reflect.DeepEqual(a.args, []string{"-", filepath.Join(filepath.Dir(out), "asked", "deck.pptx"), filepath.Join(filepath.Dir(out), "asked", "made.pdf")}) {
		t.Errorf("osascript was run with %q", a.args)
	}
	if a.made != "empty" || a.kept {
		t.Errorf("at the place to save lay %s, want an empty file; where the PDF is kept, something: %v", a.made, a.kept)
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
			src, out := officeFile(t, name)
			m, all := aMac(t, []string{Word, PowerPoint}, filepath.Dir(out), c.answer)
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
			if len(*all) != 1 || (*all)[0].kept {
				t.Errorf("%s, %s: asked %+v; want once, with nothing yet where the PDF is kept", c.name, name, *all)
			}
		}
	}
}

// What a run that was stopped left beside the PDF's place is cleared, and is never taken for the PDF.
func TestMicrosoftAfterARunThatWasStopped(t *testing.T) {
	src, out := officeFile(t, "deck.pptx")
	left := filepath.Join(filepath.Dir(out), "asked")
	if err := os.Mkdir(left, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"made.pdf", "other.pptx"} {
		if err := os.WriteFile(filepath.Join(left, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	m, all := aMac(t, []string{PowerPoint}, filepath.Dir(out), func(_ context.Context, made string) ([]byte, error) {
		if here, _ := filepath.Glob(filepath.Join(filepath.Dir(made), "*")); len(here) != 2 {
			t.Errorf("PowerPoint is asked with %v beside the copy", here)
		}
		return writes(nil, made)
	})
	if err := m.PDF(src, out); err != nil || len(*all) != 1 {
		t.Fatalf("%v, asked %d times", err, len(*all))
	}
	if data, _ := os.ReadFile(out); string(data) != "%PDF" {
		t.Errorf("the PDF holds %q", data)
	}
}

// An app that is not installed is named before anything is asked of it.
func TestMicrosoftNamesTheAppThatIsNotInstalled(t *testing.T) {
	for name, want := range map[string]string{
		"letter.docx": "Microsoft Word is not installed on this Mac, and letter.docx needs it; `docslice doctor` says what can be drawn here",
		"deck.pptx":   "Microsoft PowerPoint is not installed on this Mac, and deck.pptx needs it; `docslice doctor` says what can be drawn here",
	} {
		src, out := officeFile(t, name)
		m, all := aMac(t, nil, filepath.Dir(out), writes)
		if err := m.PDF(src, out); err == nil || err.Error() != want {
			t.Errorf("%s: %v", name, err)
		}
		if len(*all) != 0 {
			t.Errorf("%s: asked %d times", name, len(*all))
		}
		if left, _ := filepath.Glob(filepath.Join(filepath.Dir(out), "*")); len(left) != 0 {
			t.Errorf("%s: left %v", name, left)
		}
	}
	lost := Microsoft{func(context.Context, string, ...string) ([]byte, error) {
		return []byte("a warning\nexecution error: Error: no AppKit (-2700)\n"), errors.New("exit status 1")
	}}
	src, out := officeFile(t, "letter.docx")
	if err := lost.PDF(src, out); err == nil || err.Error() != "Microsoft Word could not be looked for on this Mac: a warning execution error: Error: no AppKit (-2700) (exit status 1)" {
		t.Errorf("an app that cannot be looked for: %v", err)
	}
	gone, out := filepath.Join(t.TempDir(), "gone.pptx"), filepath.Join(t.TempDir(), "made.pdf")
	silent := Microsoft{func(context.Context, string, ...string) ([]byte, error) { return nil, errors.New("signal: killed") }}
	if _, err := silent.Installed(Word); err == nil || err.Error() != "Microsoft Word could not be looked for on this Mac: (signal: killed)" {
		t.Errorf("a look that said nothing: %v", err)
	}
	m, all := aMac(t, []string{Word, PowerPoint}, "", writes)
	if err := m.PDF(gone, out); !errors.Is(err, os.ErrNotExist) || len(*all) != 0 {
		t.Errorf("a file that is not there: %v, asked %d times", err, len(*all))
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(out), "*")); len(left) != 0 {
		t.Errorf("a file that is not there: left %v", left)
	}
	if err := m.PDF("/a/book.xlsx", "/a/book.pdf"); err == nil || !strings.Contains(err.Error(), "a .docx or a .pptx only") || len(*all) != 0 {
		t.Errorf("a workbook: %v, asked %d times", err, len(*all))
	}
}

// The number of an error is read where osascript ends with it, not out of a file's name; and what osascript warns
// of beside a script's answer is not the answer.
func TestWhatOsascriptSaidIsReadWhereItSaysIt(t *testing.T) {
	src, out := officeFile(t, "budget (-1743) (-1712).docx")
	m, _ := aMac(t, []string{Word}, filepath.Dir(out), fails("execution error: Microsoft Word got an error: cannot open “"+src+"” (-50)\n"))
	if err := m.PDF(src, out); err == nil || !strings.HasPrefix(err.Error(), "Microsoft Word could not make the PDF: ") {
		t.Errorf("a failure that names the file: %v", err)
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "osascript"), []byte("#!/bin/sh\necho a warning >&2\n[ \"$1\" = -l ] || echo an answer\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	if where, err := (Microsoft{}).Installed(Word); where != "" || err != nil {
		t.Errorf("Word is at %q, %v; want nowhere", where, err)
	}
	if said, err := osascript(context.Background(), "", "-"); string(said) != "an answer\n" || err != nil {
		t.Errorf("osascript said %q, %v", said, err)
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
	const why = "Microsoft Office is asked through AppleScript, which works on a Mac only; "
	want := why + "choose LibreOffice here (DOCSLICE_OFFICE=libreoffice)"
	t.Setenv("DOCSLICE_OFFICE", "microsoft")
	if name, err := Office(); err == nil || err.Error() != want || name != "" {
		t.Errorf("Office: %q, %v", name, err)
	}
	for _, name := range []string{"", "libreoffice", "own"} {
		for _, path := range []string{"deck.pptx", "letter.docx", "book.xlsx"} {
			if _, err := New(name, path); err == nil || err.Error() != want {
				t.Errorf("New(%q) for %s: %v", name, path, err)
			}
		}
	}
	if err := DrawsDocx(); err == nil || err.Error() != want {
		t.Errorf("DrawsDocx: %v", err)
	}
	t.Setenv("DOCSLICE_OFFICE", "libreoffice") // what the words say to choose: the drawer named is then the one refused
	want = why + "choose another drawer here (--draw or DOCSLICE_DRAW)"
	if _, err := New("microsoft", "deck.pptx"); err == nil || err.Error() != want {
		t.Errorf("New(microsoft): %v", err)
	}
	t.Setenv("DOCSLICE_DRAW", "microsoft")
	if _, err := New("", "deck.pptx"); err == nil || err.Error() != want {
		t.Errorf("New with DOCSLICE_DRAW=microsoft: %v", err)
	}
	if _, err := New("", "book.xlsx"); err == nil || err.Error() != want {
		t.Errorf("New for a sheet with DOCSLICE_DRAW=microsoft: %v", err)
	}
	if d, err := New("own", "book.xlsx"); err != nil || !reflect.DeepEqual(d, &Own{"/a/browser", LibreOffice{}, LibreOffice{}}) {
		t.Errorf("New(own) for a sheet, as the words say: %#v, %v", d, err)
	}
	if d, err := New("libreoffice", "deck.pptx"); err != nil || !reflect.DeepEqual(d, &Printed{LibreOffice{}}) {
		t.Errorf("New(libreoffice), as the words say: %#v, %v", d, err)
	}
	if err := (Microsoft{}).PDF("/a/deck.pptx", "/a/deck.pdf"); err == nil || err.Error() != why+"have LibreOffice make it here" {
		t.Errorf("PDF: %v", err)
	}
	if _, err := os.Stat(filepath.Join(filepath.SplitList(os.Getenv("PATH"))[0], "osascript.out.args")); err == nil {
		t.Error("osascript was run")
	}
}

// $DOCSLICE_OFFICE chooses who makes the PDF of slides and of a document when no drawer is named; a sheet is Own's,
// whose charts are the office program's chosen and whose EMF images stay LibreOffice's.
func TestTheOfficeChosenDraws(t *testing.T) {
	fakePrograms(t, map[string]string{"soffice": "", "pdftoppm": "", "pdftotext": "", "pdfinfo": "", "osascript": ""})
	t.Setenv("DOCSLICE_BROWSER", "/a/browser")
	was := system
	system = "darwin"
	defer func() { system = was }()
	sheets, withExcel := &Own{"/a/browser", LibreOffice{}, LibreOffice{}}, &Own{"/a/browser", Microsoft{}, LibreOffice{}}
	for _, c := range []struct {
		office, env, name, path string
		want                    Drawer
	}{
		{"microsoft", "", "", "deck.pptx", &Printed{Microsoft{}}},
		{"microsoft", "", "", "letter.DOCX", &Printed{Microsoft{}}},
		{"microsoft", "", "", "book.xlsx", withExcel},
		{"microsoft", "", "", "book.xlsm", withExcel},
		{"libreoffice", "", "", "book.xlsx", sheets},
		{"", "microsoft", "own", "book.xlsx", sheets},
		{"microsoft", "libreoffice", "", "deck.pptx", &Printed{LibreOffice{}}},
		{"microsoft", "", "libreoffice", "letter.docx", &Printed{LibreOffice{}}},
		{"microsoft", "", "own", "deck.pptx", withExcel},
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
	m, all := aMac(t, []string{Word, PowerPoint}, "", writes)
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

	m, _ = aMac(t, []string{Word, PowerPoint}, "", func(context.Context, string) ([]byte, error) { return nil, nil })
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

// Doctor's trial has LibreOffice make its PDF with a profile inside the trial's own folder, not the cache's.
func TestDrawsDocxWithAProfileOfItsOwn(t *testing.T) {
	fakePrograms(t, map[string]string{"soffice": ""})
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", tmp)
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	if err := DrawsDocx(); !errors.Is(err, ErrNoWriter) {
		t.Errorf("DrawsDocx = %v", err)
	}
	if a := argsOf(t, "soffice"); !strings.HasPrefix(a, "-env:UserInstallation=file://"+tmp+"/docslice-doctor-") || !strings.Contains(a, "/cache/profile --headless") {
		t.Errorf("soffice was run with %q", a)
	}
}
