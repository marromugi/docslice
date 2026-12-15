package draw

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Microsoft is Microsoft Office on a Mac, asked through AppleScript. It makes PDFs only: a sheet's charts are cut from
// the pages of the PDF Excel makes of the workbook.
type Microsoft struct {
	// osascript runs `osascript` with the arguments and the script on its standard input, and returns what the script
	// returned, or with an error what osascript said of it. nil is the program itself.
	osascript func(ctx context.Context, script string, args ...string) ([]byte, error)
}

var (
	_ PDFMaker     = Microsoft{}
	_ ChartPrinter = Microsoft{}
)

// The apps of Microsoft Office, by the names AppleScript and a person know them by.
const (
	Word       = "Microsoft Word"
	PowerPoint = "Microsoft PowerPoint"
	Excel      = "Microsoft Excel"
)

// bundles are the apps' names to macOS.
var bundles = map[string]string{Word: "com.microsoft.Word", PowerPoint: "com.microsoft.Powerpoint", Excel: "com.microsoft.Excel"}

// system is the kind of machine this runs on.
var system = runtime.GOOS

// asking is how long an app is given to answer one request.
var asking = 300 * time.Second

// macOnly is why Microsoft Office is refused anywhere but on a Mac.
const macOnly = "Microsoft Office is asked through AppleScript, which works on a Mac only"

// onAMac refuses Microsoft Office anywhere but on a Mac; instead says what to choose in its place.
func onAMac(instead string) error {
	if system != "darwin" {
		return errors.New(macOnly + "; " + instead)
	}
	return nil
}

// NewMicrosoft returns the drawer of Microsoft Office's PDF, or an error saying what it lacks.
func NewMicrosoft() (*Printed, error) {
	if err := onAMac("choose another drawer here (--draw or DOCSLICE_DRAW)"); err != nil {
		return nil, err
	}
	for _, tool := range [][2]string{{"osascript", "macOS"}, {"pdftoppm", "poppler"}, {"pdftotext", "poppler"}, {"pdfinfo", "poppler"}} {
		if _, err := exec.LookPath(tool[0]); err != nil {
			return nil, fmt.Errorf("the microsoft drawer needs `%s` on PATH (%s)", tool[0], tool[1])
		}
	}
	return &Printed{Microsoft{}}, nil
}

func (Microsoft) Name() string { return "microsoft" }

func (Microsoft) Product() string { return "Microsoft Office" }

// whereIs prints where the app of a bundle name is, and nothing when it is not installed. It does not start the app.
const whereIs = `ObjC.import('AppKit')
function run(argv) {
	const url = $.NSWorkspace.sharedWorkspace.URLForApplicationWithBundleIdentifier(argv[0])
	return url.isNil() ? '' : ObjC.unwrap(url.path)
}
`

// The scripts are the forms SPIKE.md on the branch spike/microsoft-office records as run against Office 16.115.3.

// documentToPDF has Word save the .docx at src as a PDF at made.
const documentToPDF = `on run {src, made}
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

// slidesToPDF has PowerPoint save the .pptx at src as a PDF at made, where an empty file already lies: PowerPoint
// writes to no other place. The place is made a file outside the tell block, where PowerPoint takes `POSIX file` for
// a word of its own.
const slidesToPDF = `on run {src, made}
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
` + untilWritten + `	tell application "Microsoft PowerPoint" to close deck saving no
end run
`

// workbookToPDF has Excel save the workbook at src, every sheet of it, as a PDF at made.
const workbookToPDF = `on run {src, made}
	set srcFile to POSIX file src
	tell application "Microsoft Excel"
		try
			open srcFile
		on error
			open workbook workbook file name src
		end try
		set book to active workbook
		try
			save workbook as book filename made file format PDF file format
		on error what number n
			close book saving no
			error what number n
		end try
		close book saving no
	end tell
end run
`

// untilWritten waits until the file at made holds something: PowerPoint's save returns before the PDF is written,
// and a deck closed by then leaves none.
const untilWritten = `	repeat 120 times
		try
			do shell script "test -s " & quoted form of made
			exit repeat
		end try
		delay 1
	end repeat
`

// Installed returns where the app is on this Mac, "" when it is not installed; an error when it could not be looked
// for.
func (m Microsoft) Installed(app string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	said, err := m.run(ctx, whereIs, "-l", "JavaScript", "-", bundles[app])
	if err != nil {
		why := strings.Join(strings.Fields(string(said)), " ") // one line: doctor says it in a row
		if why != "" {
			why += " "
		}
		return "", fmt.Errorf("%s could not be looked for on this Mac: %s(%w)", app, why, err)
	}
	return strings.TrimSpace(string(said)), nil
}

// PDF has Word or PowerPoint save the file as a PDF.
func (m Microsoft) PDF(src, out string) error {
	app, script := Word, documentToPDF
	switch strings.ToLower(filepath.Ext(src)) {
	case ".docx":
	case ".pptx":
		app, script = PowerPoint, slidesToPDF
	default:
		return fmt.Errorf("Microsoft Office makes the PDF of a .docx or a .pptx only: %s", src)
	}
	if err := onAMac("have LibreOffice make it here"); err != nil {
		return err
	}
	return m.saved(app, script, src, filepath.Base(src), filepath.Base(src)+" needs it", out) // of the same name, for a FILENAME field
}

// askedCharts returns the name Excel is given the workbook of the charts by. Excel opens no second workbook of a
// name, so it is one no workbook a person has open is likely to have, and another for another workbook.
func askedCharts(book string) (string, error) {
	data, err := os.ReadFile(book)
	if err != nil {
		return "", err
	}
	return "docslice-charts-" + sum(data)[:12] + ".xlsx", nil
}

func (Microsoft) printsCharts() {}

// ChartPictures has Excel save the workbook as a PDF, and cuts the charts from its last pages. When they cannot be
// cut, the PDF is left in the folder with why in notCut, for a person to look at.
func (m Microsoft) ChartPictures(book, folder string) ([]string, error) {
	if err := onAMac("choose LibreOffice here (DOCSLICE_OFFICE=libreoffice)"); err != nil {
		return nil, err
	}
	sizes, err := framedSizes(book)
	if err != nil {
		return nil, err
	}
	if len(sizes) == 0 {
		return []string{}, nil
	}
	for _, tool := range []string{"pdfinfo", "pdftoppm"} {
		if _, err := exec.LookPath(tool); err != nil {
			return nil, fmt.Errorf("the charts of a sheet need `%s` on PATH (poppler) to be cut from Microsoft Excel's PDF; `docslice doctor` says what can be drawn here", tool)
		}
	}
	as, err := askedCharts(book)
	if err != nil {
		return nil, err
	}
	pdf := filepath.Join(folder, "charts.pdf")
	if err := m.saved(Excel, workbookToPDF, book, as, "the charts of a sheet need it", pdf); errors.Is(err, ErrNoPDF) {
		return nil, fmt.Errorf("%w of the workbook to cut a sheet's charts from", err)
	} else if err != nil {
		return nil, err
	}
	files, why, err := chartsOfPages(pdf, sizes, folder)
	if err != nil || why == "" {
		os.Remove(pdf)
		return files, err
	}
	return files, os.WriteFile(filepath.Join(folder, notCut), []byte(why+"\n"), 0o644)
}

// notCut is the file that says why no chart was cut from Excel's PDF, left beside that PDF.
const notCut = "charts-not-cut.txt"

// saved has the app open a copy of the file, named as, and save it as a PDF at out; needing says what needs the app,
// for when it is not installed. A copy, so that closing it without saving never closes the file itself, open in the
// app with changes not yet saved. The app is left running.
func (m Microsoft) saved(app, script, src, as, needing, out string) error {
	if where, err := m.Installed(app); err != nil {
		return err
	} else if where == "" {
		return fmt.Errorf("%s is not installed on this Mac, and %s; `docslice doctor` says what can be drawn here", app, needing)
	}
	dir := filepath.Join(filepath.Dir(out), "asked") // always the same: a FILENAME field can show it
	if err := os.RemoveAll(dir); err != nil {        // what a run that was stopped left
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	copied := filepath.Join(dir, as)
	if err := copyFile(src, copied); err != nil {
		return err
	}
	// The app saves beside the copy, and the PDF is moved to out once it is whole: a file at out is taken for the
	// file's PDF, also one a run that was stopped left empty.
	made := filepath.Join(dir, filepath.Base(out))
	if app == PowerPoint {
		if err := os.WriteFile(made, nil, 0o644); err != nil {
			return err
		}
	}
	if err := m.ask(app, script, copied, made); err != nil {
		return err
	}
	if st, err := os.Stat(made); err != nil || st.Size() == 0 {
		return fmt.Errorf("%s %w", app, ErrNoPDF)
	}
	return os.Rename(made, out)
}

// ask has the app run the script, and says what the person can do when it did not.
func (m Microsoft) ask(app, script string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), asking)
	defer cancel()
	said, err := m.run(ctx, script, append([]string{"-"}, args...)...)
	stuck := "a dialog may be waiting, in " + app + " or from macOS asking whether it may be controlled. Answer it, close what docslice opened in " + app + ", and run this again"
	switch {
	case err == nil:
		return nil
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return fmt.Errorf("%s did not answer within %v: %s", app, asking, stuck)
	case failedWith(said, -1712):
		return fmt.Errorf("%s did not answer within the time AppleScript waits: %s", app, stuck)
	case failedWith(said, -1743):
		return fmt.Errorf("macOS has not let this terminal control %s: allow it in System Settings > Privacy & Security > Automation, under the terminal or the app docslice runs in, and run this again", app)
	}
	return fmt.Errorf("%s could not make the PDF: %s (%w)", app, strings.TrimSpace(string(said)), err)
}

// failedWith reports whether what osascript said ends with the number of the error, as it ends what it says of a
// script that failed. Anywhere else the number may be part of a file's name.
func failedWith(said []byte, number int) bool {
	return bytes.HasSuffix(bytes.TrimSpace(said), fmt.Appendf(nil, "(%d)", number))
}

func (m Microsoft) run(ctx context.Context, script string, args ...string) ([]byte, error) {
	if m.osascript != nil {
		return m.osascript(ctx, script, args...)
	}
	return osascript(ctx, script, args...)
}

func osascript(ctx context.Context, script string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "osascript", args...)
	var out, said bytes.Buffer
	cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(script), &out, &said
	if err := cmd.Run(); err != nil {
		return said.Bytes(), err
	}
	return out.Bytes(), nil
}

func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
