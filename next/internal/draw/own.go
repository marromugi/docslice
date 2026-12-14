package draw

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/marromugi/docslice/internal/canvas"
	"github.com/marromugi/docslice/internal/draw/sheetsvg"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/ooxml"
	"github.com/marromugi/docslice/internal/pynum"
	"github.com/marromugi/docslice/internal/read"
)

// Own is the program's own drawing of a sheet: SVG from the file's XML, turned into a PDF by a browser, read with
// poppler. Charts and EMF images are not drawn by it. Where LibreOffice is present it draws them: a chart takes
// the place of its hole, an EMF image is placed as a PNG. A linked picture whose saved image is not drawn is drawn
// as the range of cells it shows.
type Own struct{ browser string }

var browsers = []string{"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", "/Applications/Chromium.app/Contents/MacOS/Chromium",
	"google-chrome", "chromium", "chromium-browser", "chrome"}

// chartHole is the hole sheetsvg leaves for a chart: its box, and the corner of its anchor when that is not the box's.
var chartHole = regexp.MustCompile(`<rect x="([0-9.-]+)" y="([0-9.-]+)" width="([0-9.]+)" height="([0-9.]+)" fill="#F3E8FF"(?: data-anchor="([0-9.-]+) ([0-9.-]+)")?[^>]*/><text[^>]*>\[未対応: chart\]</text>`)

const (
	mostPixels    = 30e6  // a picture is drawn with at most about this many pixels
	smallestChart = 10000 // pixels: the smaller pictures of LibreOffice's web page are arrows and labels
)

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

// NewOwn returns the drawer, or an error naming the program it lacks.
func NewOwn() (*Own, error) {
	browser := Browser()
	if browser == "" {
		return nil, errors.New("the own drawer needs a Chromium browser (set DOCSLICE_BROWSER to its program)")
	}
	for _, tool := range []string{"pdftoppm", "pdftotext"} {
		if _, err := exec.LookPath(tool); err != nil {
			return nil, fmt.Errorf("the own drawer needs `%s` on PATH (poppler)", tool)
		}
	}
	return &Own{browser}, nil
}

// Mark is taken of the file: a sheet's pages are its sheets and its areas are named by cells, whatever the fonts.
func (*Own) Mark(path string) (Mark, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Mark{}, err
	}
	return Mark{"own", "the file", sum(data)}, nil
}

// SheetSVG draws a sheet in the page's own size, so the row and column names laid over the picture fall on the
// rows and columns drawn. A linked picture whose saved image is not drawn shows the range it is linked to, drawn
// here. metafile gives the PNG of an EMF image by its part, or nil.
func SheetSVG(path string, page *model.Page, metafile func(part string) []byte) (string, error) {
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

// chart is LibreOffice's picture of a chart, and the cell of the sheet it is anchored at.
type chart struct {
	row, col int
	file     string
}

// charts returns the charts of each sheet by its number: LibreOffice writes each thing lying over the cells as a
// picture of its own. None without LibreOffice or without a chart in the workbook.
func (o *Own) charts(path string) (found map[int][]chart, err error) {
	defer ooxml.Caught(&err)
	z, err := ooxml.Open(path)
	if err != nil {
		return nil, err
	}
	any := false
	for _, name := range z.Names() {
		any = any || strings.HasPrefix(name, "xl/charts/")
	}
	z.Close()
	if _, err := exec.LookPath("soffice"); err != nil || !any {
		return nil, nil
	}
	kept, err := fileCache(path)
	if err != nil {
		return nil, err
	}
	folder := filepath.Join(kept, "charts")
	page := filepath.Join(folder, strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))+".html")
	if _, err := os.Stat(page); err != nil {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			return nil, err
		}
		cache, err := CacheDir()
		if err != nil {
			return nil, err
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		office(cache, "--convert-to", "html", "--outdir", folder, abs) // no page made is no chart drawn, seen just below
	}
	text, err := os.ReadFile(page)
	if err != nil {
		return nil, nil
	}
	pictures, err := webPictures(strings.ToValidUTF8(string(text), ""))
	if err != nil {
		return nil, err
	}
	found = map[int][]chart{}
	for _, p := range pictures {
		if p.size >= smallestChart {
			found[p.table] = append(found[p.table], chart{p.row, p.col, filepath.Join(folder, p.src)})
		}
	}
	return found, nil
}

// metafile returns the PNG of LibreOffice's picture of an EMF image of the workbook, or nil. The pictures of a
// workbook are made in a folder of their own and kept only once all are made, so a failed making is made again.
func (o *Own) metafile(path, part string) ([]byte, error) {
	kept, err := fileCache(path)
	if err != nil {
		return nil, err
	}
	folder := filepath.Join(kept, "metafiles")
	if st, err := os.Stat(folder); err != nil || !st.IsDir() {
		if _, err := exec.LookPath("soffice"); err != nil {
			return nil, nil
		}
		if err := makeMetafiles(path, kept, folder); err != nil {
			return nil, err
		}
	}
	data, err := os.ReadFile(filepath.Join(folder, strings.ReplaceAll(part, "/", "_")+".png"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return data, err
}

func makeMetafiles(path, kept, folder string) (err error) {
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
	if _, err := EMFPictures(emfs, making, pageDPI); err != nil {
		return err
	}
	if err := os.Rename(making, folder); err != nil {
		if st, statErr := os.Stat(folder); statErr != nil || !st.IsDir() { // else another run kept its pictures first, and those are used
			return err
		}
	}
	return nil
}

// ChartPicture returns the file of LibreOffice's picture of a sheet that is a chart and nothing else, or "".
func (o *Own) ChartPicture(path string, number int) (string, error) {
	found, err := o.charts(path)
	if err != nil || len(found[number]) == 0 {
		return "", err
	}
	return found[number][0].file, nil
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
	var drawn []chart
	if chartHole.MatchString(drawing) {
		found, err := o.charts(path)
		if err != nil {
			return "", 0, err
		}
		drawn = found[page.Number]
	}
	drawing = chartHole.ReplaceAllStringFunc(drawing, func(hole string) string { // the hole takes LibreOffice's picture of the chart anchored at the same cell
		if len(drawn) == 0 {
			holes++
			return hole
		}
		at, nearest, perr := holeChart(hole, page.Cells, drawn)
		if perr != nil && failed == nil {
			failed = perr
		}
		var box [4]string
		for i, v := range at {
			box[i] = pynum.Repr(v)
		}
		data, rerr := os.ReadFile(nearest.file)
		if rerr != nil && failed == nil {
			failed = rerr
		}
		place := `x="` + box[0] + `" y="` + box[1] + `" width="` + box[2] + `" height="` + box[3] + `"`
		return `<rect ` + place + ` fill="#FFFFFF"/>` +
			`<image ` + place + ` preserveAspectRatio="none" href="data:image/png;base64,` + base64.StdEncoding.EncodeToString(data) + `"/>`
	})
	if failed != nil {
		return "", 0, failed
	}
	w, h := int(math.Ceil(page.Width)), int(math.Ceil(page.Height))
	return `<!doctype html><meta charset="utf-8"><style>@page{size:` + strconv.Itoa(w) + `px ` + strconv.Itoa(h) + `px;margin:0}html,body{margin:0}svg{display:block}</style>` + drawing, holes, nil
}

// holeChart returns the box of a chart's hole, and the chart of drawn anchored at the cell nearest the hole's anchor.
func holeChart(hole string, cells *model.Cells, drawn []chart) (box [4]float64, nearest chart, err error) {
	m := chartHole.FindStringSubmatch(hole)
	var nums [6]float64
	for i := range nums {
		if i >= 4 && m[i+1] == "" {
			nums[i] = nums[i-4] // the anchor's corner is the box's
			continue
		}
		f, perr := strconv.ParseFloat(m[i+1], 64)
		if perr != nil && err == nil {
			err = fmt.Errorf("a chart's hole lies at %q", m[i+1])
		}
		nums[i] = f
	}
	cellAt := func(edges []float64, v float64) int { // the cell whose edge is the last at or before v
		return sort.Search(len(edges), func(i int) bool { return edges[i] > v }) - 1
	}
	r, c := cellAt(cells.Ys, nums[5]+0.5), cellAt(cells.Xs, nums[4]+0.5)
	far := func(d chart) int { return abs(d.row-r) + abs(d.col-c) }
	nearest = drawn[0]
	for _, d := range drawn[1:] {
		if far(d) < far(nearest) {
			nearest = d
		}
	}
	return [4]float64(nums[:4]), nearest, err
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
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

// NotDrawn is a sheet the browser printed no PDF of, though it said it had.
type NotDrawn struct {
	Number        int
	Width, Height float64 // px
}

func (e NotDrawn) Error() string {
	return fmt.Sprintf("sheet %d could not be drawn: the browser printed no PDF of its %.0f x %.0f px page, likely too large to print", e.Number, e.Width, e.Height)
}

// pdf returns the sheet as a PDF of one page, made once for the file as it is now, and how many chart holes it leaves.
func (o *Own) pdf(path string, number int) (out string, holes int, err error) {
	if ext := strings.ToLower(filepath.Ext(path)); ext != ".xlsx" && ext != ".xlsm" {
		return "", 0, errors.New("the own drawer handles Excel sheets only")
	}
	kept, err := fileCache(path)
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
		if page.Cells == nil {
			return "", 0, fmt.Errorf("sheet %d has no cells to draw", number)
		}
		page0, holes, err := o.webPage(path, page)
		if err != nil {
			return "", 0, err
		}
		web := strings.TrimSuffix(out, ".pdf") + ".html"
		if err := os.WriteFile(web, []byte(page0), 0o644); err != nil {
			return "", 0, err
		}
		// Without --use-mock-keychain, Chrome on macOS asks for the login keychain, in a dialog when HOME has none.
		args := append([]string{"--headless", "--disable-gpu", "--no-pdf-header-footer", "--use-mock-keychain"}, strings.Fields(os.Getenv("DOCSLICE_BROWSER_ARGS"))...)
		ctx, cancel := context.WithTimeout(context.Background(), printing)
		defer cancel()
		ran := exec.CommandContext(ctx, o.browser, append(args, "--print-to-pdf="+out, "file://"+web)...).Run()
		os.Remove(web)
		if ran != nil {
			os.Remove(out)
			if ctx.Err() == context.DeadlineExceeded {
				return "", 0, fmt.Errorf("%s could not print sheet %d in %v", o.browser, number, printing)
			}
			return "", 0, fmt.Errorf("%s could not print sheet %d: %w", o.browser, number, ran)
		}
		if made, _ := os.Stat(out); made == nil || made.Size() == 0 {
			os.Remove(out)
			os.Remove(left)
			return "", 0, NotDrawn{Number: number, Width: page.Width, Height: page.Height}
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
