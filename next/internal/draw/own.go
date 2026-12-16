package draw

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"html"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/marromugi/docslice/internal/canvas"
	"github.com/marromugi/docslice/internal/draw/sheetsvg"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/ooxml"
	"github.com/marromugi/docslice/internal/read"
)

// Own is the program's own drawing of a sheet: SVG from the file's XML, turned into a PDF by a browser, read with
// poppler. Charts and EMF images are not drawn by it. Where it is given a drawer of them, that draws them: a chart
// takes the place of its hole, an EMF image is placed as a PNG. A linked picture whose saved image is not drawn is
// drawn as the range of cells it shows.
type Own struct {
	browser string
	chart   ChartDrawer // nil for none: charts stay holes
	emf     EMFDrawer   // nil for none: EMF images are not drawn
}

var browsers = []string{"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", "/Applications/Chromium.app/Contents/MacOS/Chromium",
	"google-chrome", "chromium", "chromium-browser", "chrome"}

// chartHole is the hole sheetsvg leaves for a chart: its box, and the chart's part of the file.
var chartHole = regexp.MustCompile(`<rect (x="[0-9.-]+" y="[0-9.-]+" width="[0-9.]+" height="[0-9.]+") fill="#F3E8FF"(?: data-chart="([^"]*)")?[^>]*/><text[^>]*>\[未対応: chart\]</text>`)

const mostPixels = 30e6 // a picture is drawn with at most about this many pixels

// installed reports whether a program is a file or on PATH.
func installed(program string) bool {
	if _, err := os.Stat(program); err == nil {
		return true
	}
	_, err := exec.LookPath(program)
	return err == nil
}

// Browser returns the Chromium browser the own drawer would use: $DOCSLICE_BROWSER, else the first one found; ""
// when there is none.
func Browser() string {
	if said := os.Getenv("DOCSLICE_BROWSER"); said != "" {
		return said
	}
	for _, b := range browsers {
		if installed(b) {
			return b
		}
	}
	return ""
}

// NewOwn returns the drawer, which has its charts and EMF images drawn by the drawers given, each nil for none; or an
// error naming the program it lacks.
func NewOwn(chart ChartDrawer, emf EMFDrawer) (*Own, error) {
	browser := Browser()
	if browser == "" {
		return nil, errors.New("the own drawer needs a Chromium browser (set DOCSLICE_BROWSER to its program)")
	}
	for _, tool := range []string{"pdftoppm", "pdftotext"} {
		if _, err := exec.LookPath(tool); err != nil {
			return nil, fmt.Errorf("the own drawer needs `%s` on PATH (poppler)", tool)
		}
	}
	return &Own{browser, chart, emf}, nil
}

// cache is the folder for what is made from the file as it is now. A sheet's picture holds the pictures the chart
// drawer and the EMF drawer made, so the folder is theirs.
func (o *Own) cache(path string) (string, error) {
	chart, emf := o.offices()
	return fileCache(path, chart+"-"+emf)
}

// offices returns the names of what draws the charts and the EMF images, "none" for nothing.
func (o *Own) offices() (chart, emf string) {
	chart, emf = "none", "none"
	if o.chart != nil {
		chart = o.chart.Name()
	}
	if o.emf != nil {
		emf = o.emf.Name()
	}
	return chart, emf
}

// Mark is taken of the file, and of the names of what draws its charts and its EMF images, whose pictures a sheet's
// picture holds. A sheet's pages are its sheets and its areas are named by cells, whatever the fonts.
func (o *Own) Mark(path string) (Mark, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Mark{}, err
	}
	chart, emf := o.offices()
	of := "the file, or the programs that draw its charts (" + chart + ") and its EMF images (" + emf + "),"
	return Mark{"own", of, sum([]byte(sum(data) + " " + chart + " " + emf))}, nil
}

// SheetSVG draws a sheet in the page's own size, so the row and column names laid over the picture fall on the
// rows and columns drawn. A linked picture whose saved image is not drawn shows the range it is linked to, drawn
// here. metafile gives the PNG of an EMF image by its part, or nil.
func SheetSVG(path string, page *model.Page, metafile func(part string) []byte) (string, error) {
	if page.Cells == nil { // a sheet that is a chart
		return chartOnly(page), nil
	}
	z, err := ooxml.Open(path)
	if err != nil {
		return "", err
	}
	drawing, err := sheetsvg.Render(z, page.Number, page.Width, page.Height, len(page.Cells.Ys), len(page.Cells.Xs), metafile)
	z.Close()
	if err != nil {
		return "", err
	}
	return withLinked(drawing, path, page, metafile)
}

// chartOnly is the drawing of a sheet with no cells: its charts, each a hole to fill.
func chartOnly(page *model.Page) string {
	px := func(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) }
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="` + px(page.Width) + `" height="` + px(page.Height) + `" viewBox="0 0 ` + px(page.Width) + " " + px(page.Height) + `">`)
	for _, s := range page.Shapes {
		if s.Geometry == "chart" {
			b.WriteString(`<rect x="` + px(s.Box.X) + `" y="` + px(s.Box.Y) + `" width="` + px(s.Box.W) + `" height="` + px(s.Box.H) +
				`" fill="#F3E8FF" data-chart="` + html.EscapeString(s.Chart) + `" stroke="#9333EA"/><text x="8" y="20">[未対応: chart]</text>`)
		}
	}
	return b.String() + "</svg>"
}

// metafile returns the PNG of the EMF drawer's picture of an EMF image of the workbook, or nil. The pictures of a
// workbook are made in a folder of their own and kept only once all are made, so a failed making is made again.
func (o *Own) metafile(path, part string) ([]byte, error) {
	kept, err := o.cache(path)
	if err != nil {
		return nil, err
	}
	folder := filepath.Join(kept, "metafiles")
	if st, err := os.Stat(folder); err != nil || !st.IsDir() {
		if o.emf == nil {
			return nil, nil
		}
		if err := makeMetafiles(o.emf, path, kept, folder); err != nil {
			return nil, err
		}
	}
	data, err := os.ReadFile(filepath.Join(folder, strings.ReplaceAll(part, "/", "_")+".png"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return data, err
}

func makeMetafiles(by EMFDrawer, path, kept, folder string) (err error) {
	defer ooxml.Caught(&err)
	z, err := ooxml.Open(path)
	if err != nil {
		return err
	}
	emfs := map[string][]byte{}
	for _, name := range z.Names() {
		if strings.HasPrefix(name, "xl/media/") {
			if data := z.Read(name); sheetsvg.ImageKind(data, name) == "emf" {
				emfs[strings.ReplaceAll(name, "/", "_")] = data
			}
		}
	}
	z.Close()
	making, err := os.MkdirTemp(kept, "making-metafiles-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(making)
	if _, err := by.EMFPictures(emfs, making, pageDPI); err != nil {
		return err
	}
	if err := os.Rename(making, folder); err != nil {
		if st, statErr := os.Stat(folder); statErr != nil || !st.IsDir() { // else another run kept its pictures first, and those are used
			return err
		}
	}
	return nil
}

// ChartPicture returns the file of the chart drawer's picture of a sheet that is a chart and nothing else, or "".
func (o *Own) ChartPicture(path string, number int) (string, error) {
	page, err := sheet(path, number)
	if err != nil {
		return "", err
	}
	found, err := o.charts(path)
	if err != nil {
		return "", err
	}
	for _, sh := range page.Shapes {
		if drawn, ok := found[sh.Chart]; ok {
			return drawn.File, nil
		}
	}
	return "", nil
}

// webPage returns the page the browser prints for a sheet, and how many chart holes it leaves.
func (o *Own) webPage(path string, page *model.Page) (web string, holes int, err error) {
	var failed error
	drawing, err := SheetSVG(path, page, func(part string) []byte {
		data, err := o.metafile(path, part)
		if err != nil && failed == nil {
			failed = err
		}
		return data
	})
	if err == nil {
		err = failed
	}
	if err != nil {
		return "", 0, err
	}
	var drawn map[string]chart
	if chartHole.MatchString(drawing) {
		if drawn, err = o.charts(path); err != nil {
			return "", 0, err
		}
	}
	drawing = chartHole.ReplaceAllStringFunc(drawing, func(hole string) string {
		m := chartHole.FindStringSubmatch(hole)
		its, ok := drawn[html.UnescapeString(m[2])]
		if !ok {
			holes++
			return hole
		}
		data, rerr := os.ReadFile(its.File)
		if rerr != nil && failed == nil {
			failed = rerr
		}
		under := `<rect ` + m[1] + ` fill="#FFFFFF"/>`
		if its.Clear {
			under = ""
		}
		return under + `<image ` + m[1] + ` preserveAspectRatio="none" href="data:image/png;base64,` + base64.StdEncoding.EncodeToString(data) + `"/>`
	})
	if failed != nil {
		return "", 0, failed
	}
	w, h := int(math.Ceil(page.Width)), int(math.Ceil(page.Height))
	return `<!doctype html><meta charset="utf-8"><style>@page{size:` + strconv.Itoa(w) + `px ` + strconv.Itoa(h) + `px;margin:0}html,body{margin:0}svg{display:block}</style>` + drawing, holes, nil
}

// sheet returns the materials of a sheet.
func sheet(path string, number int) (*model.Page, error) {
	if ext := strings.ToLower(filepath.Ext(path)); ext != ".xlsx" && ext != ".xlsm" {
		return nil, errors.New("the own drawer handles Excel sheets only")
	}
	r, err := read.Open(path)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return r.Page(number)
}

// printing is how long the browser is given to print a sheet.
var printing = 300 * time.Second

// NotDrawn is a sheet the browser printed no PDF of, though it ended without an error.
type NotDrawn struct {
	Number        int
	Width, Height float64 // px
	Said          string  // the browser's own words
}

func (e NotDrawn) Error() string {
	return fmt.Sprintf("sheet %d could not be drawn: the browser printed no PDF of its %.0f x %.0f px page, likely too large to print%s", e.Number, e.Width, e.Height, itSaid(e.Said))
}

// browserNoise matches the lines that say nothing of why a print failed: the ones Chrome writes on every run, on
// macOS or with no D-Bus, its updater's log, and the frames of a stack trace.
var browserNoise = regexp.MustCompile(`CVDisplayLink|Trying to load the allocator multiple times|:ERROR:dbus/|/cpufreq/scaling_|:VERBOSE\d|^\[?0x[0-9a-f]+\]?|^#\d+ 0x|^\[end of stack trace\]`)

const (
	mostSaid     = 5   // lines of the browser's words an error holds
	mostSaidLine = 300 // characters of one of them
)

// lastSaid returns the last lines of what the browser wrote on standard error, as one line, without its noise.
func lastSaid(stderr string) string {
	var lines []string
	for line := range strings.Lines(stderr) {
		line = strings.TrimSpace(line)
		if line == "" || browserNoise.MatchString(line) {
			continue
		}
		if r := []rune(line); len(r) > mostSaidLine {
			line = string(r[:mostSaidLine]) + "…"
		}
		lines = append(lines, line)
	}
	return strings.Join(lines[max(0, len(lines)-mostSaid):], " | ")
}

// itSaid is the end of an error that holds the browser's words, or "" when it said nothing.
func itSaid(said string) string {
	if said == "" {
		return ""
	}
	return "; the browser said: " + said
}

// printedAll reports whether the browser said it wrote as many bytes as the PDF has. Chrome says so once the whole
// PDF is written, and on a busy machine can still end with an error after it: "Teardown watchdog expired".
func printedAll(stderr, pdf string) bool {
	st, err := os.Stat(pdf)
	if err != nil || st.Size() == 0 {
		return false
	}
	return slices.ContainsFunc(bytesWritten.FindAllStringSubmatch(stderr, -1), func(m []string) bool { return m[1] == strconv.FormatInt(st.Size(), 10) })
}

// bytesWritten is found anywhere in a line: Chrome's processes write to the same standard error.
var bytesWritten = regexp.MustCompile(`(\d+) bytes written to file `)

// print has the browser print a web page to a PDF, and returns what it wrote on standard error.
func (o *Own) print(ctx context.Context, web, pdf string) (stderr string, err error) {
	// A file and not a pipe: a process the browser leaves behind would hold a pipe open, and the run would wait for it.
	said, err := os.CreateTemp("", "docslice-browser-")
	if err != nil {
		return "", err
	}
	// Removed while open, so that a run stopped halfway leaves no file. Windows removes no open file: there it goes once closed.
	if os.Remove(said.Name()) != nil {
		defer os.Remove(said.Name())
	}
	defer said.Close()
	// Without --use-mock-keychain, Chrome on macOS asks for the login keychain, in a dialog when HOME has none.
	args := append([]string{"--headless", "--disable-gpu", "--no-pdf-header-footer", "--use-mock-keychain"}, strings.Fields(os.Getenv("DOCSLICE_BROWSER_ARGS"))...)
	cmd := exec.CommandContext(ctx, o.browser, append(args, "--print-to-pdf="+pdf, "file://"+web)...)
	cmd.Stderr = said
	ran := cmd.Run()
	text, err := io.ReadAll(io.NewSectionReader(said, 0, math.MaxInt64)) // such a process shares the file's offset
	if err != nil && ran == nil {
		return "", err
	}
	return string(text), ran
}

// pdf returns the sheet as a PDF of one page, made once for the file as it is now, and how many chart holes it leaves.
func (o *Own) pdf(path string, number int) (out string, holes int, err error) {
	if ext := strings.ToLower(filepath.Ext(path)); ext != ".xlsx" && ext != ".xlsm" {
		return "", 0, errors.New("the own drawer handles Excel sheets only")
	}
	kept, err := o.cache(path)
	if err != nil {
		return "", 0, err
	}
	out = filepath.Join(kept, "sheet"+strconv.Itoa(number)+".pdf")
	left := out + ".holes"
	if _, err := os.Stat(out); err != nil {
		page, err := sheet(path, number)
		if err != nil {
			return "", 0, err
		}
		page0, holes, err := o.webPage(path, page)
		if err != nil {
			return "", 0, err
		}
		web := strings.TrimSuffix(out, ".pdf") + ".html"
		if err := os.WriteFile(web, []byte(page0), 0o644); err != nil {
			return "", 0, err
		}
		ctx, cancel := context.WithTimeout(context.Background(), printing)
		defer cancel()
		stderr, ran := o.print(ctx, web, out)
		os.Remove(web)
		if ran != nil && !printedAll(stderr, out) {
			os.Remove(out)
			if ctx.Err() == context.DeadlineExceeded {
				return "", 0, fmt.Errorf("%s could not print sheet %d in %v%s", o.browser, number, printing, itSaid(lastSaid(stderr)))
			}
			return "", 0, fmt.Errorf("%s could not print sheet %d: %w%s", o.browser, number, ran, itSaid(lastSaid(stderr)))
		}
		if made, _ := os.Stat(out); made == nil || made.Size() == 0 {
			os.Remove(out)
			os.Remove(left)
			return "", 0, NotDrawn{Number: number, Width: page.Width, Height: page.Height, Said: lastSaid(stderr)}
		}
		if err := os.WriteFile(left, []byte(strconv.Itoa(holes)), 0o644); err != nil {
			return "", 0, err
		}
	}
	text, err := os.ReadFile(left)
	if err != nil {
		return "", 0, err
	}
	holes, err = strconv.Atoi(strings.TrimSpace(string(text)))
	return out, holes, err
}

func (o *Own) Picture(path string, number int) (*canvas.Canvas, error) {
	pdf, _, err := o.pdf(path, number)
	if err != nil {
		return nil, err
	}
	page, err := sheet(path, number)
	if err != nil {
		return nil, err
	}
	scale := math.Max(0.5, math.Min(2.0, math.Sqrt(mostPixels/math.Max(float64(page.Width*page.Height), 1))))
	return pdfPicture(pdf, 1, math.RoundToEven(96*scale))
}

func (o *Own) TextLines(path string, number int) ([]TextLine, error) {
	pdf, _, err := o.pdf(path, number)
	if err != nil {
		return nil, err
	}
	return pdfTextLines(pdf, 1)
}

func (o *Own) Undrawn(path string, number int) (int, error) {
	_, holes, err := o.pdf(path, number)
	return holes, err
}
