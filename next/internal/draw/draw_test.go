package draw

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"errors"
	"image/png"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/read"
)

// fakePrograms puts programs on an otherwise empty PATH: each prints what its entry gives.
func fakePrograms(t *testing.T, programs map[string]string) {
	t.Helper()
	dir := t.TempDir()
	for name, out := range programs {
		file := filepath.Join(dir, name+".out")
		if err := os.WriteFile(file, []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
		script := "#!/bin/sh\nprintf '%s\\n' \"$*\" > '" + file + ".args'\ncat '" + file + "'\n"
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+"/usr/bin"+string(os.PathListSeparator)+"/bin")
}

func argsOf(t *testing.T, program string) string {
	t.Helper()
	dir := filepath.SplitList(os.Getenv("PATH"))[0]
	data, err := os.ReadFile(filepath.Join(dir, program+".out.args"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(data))
}

func TestNewChoosesTheDrawer(t *testing.T) {
	fakePrograms(t, map[string]string{"soffice": "", "pdftoppm": "", "pdftotext": "", "pdfinfo": ""})
	t.Setenv("DOCSLICE_BROWSER", "/a/browser")
	t.Setenv("DOCSLICE_DRAW", "")
	for _, c := range []struct {
		name, path, env string
		want            Drawer
	}{
		{"", "deck.pptx", "", &Printed{LibreOffice{}}},
		{"", "letter.DOCX", "", &Printed{LibreOffice{}}},
		{"", "book.XLSX", "", &Own{"/a/browser", LibreOffice{}, LibreOffice{}}},
		{"", "book.xlsm", "", &Own{"/a/browser", LibreOffice{}, LibreOffice{}}},
		{"", "notes.txt", "", &Printed{LibreOffice{}}},
		{"", "deck.pptx", "own", &Own{"/a/browser", LibreOffice{}, LibreOffice{}}},
		{"libreoffice", "book.xlsx", "own", &Printed{LibreOffice{}}},
	} {
		t.Setenv("DOCSLICE_DRAW", c.env)
		got, err := New(c.name, c.path)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("New(%q, %q) with DOCSLICE_DRAW=%q = %#v, %v; want %#v", c.name, c.path, c.env, got, err, c.want)
		}
	}
	t.Setenv("DOCSLICE_DRAW", "")
	if _, err := New("paint", "x.pptx"); err == nil || err.Error() != "unknown drawer 'paint'; one of: libreoffice, microsoft, own" {
		t.Errorf("New(paint) error = %v", err)
	}
}

func TestNewNamesWhatIsMissing(t *testing.T) {
	fakePrograms(t, map[string]string{"soffice": ""})
	t.Setenv("DOCSLICE_BROWSER", "/a/browser")
	t.Setenv("DOCSLICE_DRAW", "")
	if _, err := New("", "deck.pptx"); err == nil || !strings.Contains(err.Error(), "`pdftoppm`") {
		t.Errorf("New for a deck without poppler: %v", err)
	}
	if _, err := New("", "book.xlsx"); err == nil || !strings.Contains(err.Error(), "the own drawer needs `pdftoppm`") {
		t.Errorf("New for a book without poppler: %v", err)
	}
}

// The expected lines are what the first implementation reads from the same pdftotext output.
func TestPdfTextLines(t *testing.T) {
	bbox, err := os.ReadFile(filepath.Join("testdata", "bbox.html"))
	if err != nil {
		t.Fatal(err)
	}
	fakePrograms(t, map[string]string{"pdftotext": string(bbox)})
	got, err := pdfTextLines("x.pdf", 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []TextLine{
		{model.Box{X: 48, Y: 24, W: 192, H: 24}, "Hello, world"},
		{model.Box{X: 48, Y: 53.33333333333333, W: 218.66666666666663, H: 26.66666666666667}, "売上合計100円"},
		{model.Box{X: 48, Y: 93.33333333333333, W: 218.66666666666663, H: 26.66666666666667}, "A Tom & Jerry"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("pdfTextLines:\n got %+v\nwant %+v", got, want)
	}
	if a := argsOf(t, "pdftotext"); a != "-bbox-layout -f 3 -l 3 x.pdf -" {
		t.Errorf("pdftotext was run with %q", a)
	}
}

func TestPdfTextLinesNeedsTheEdges(t *testing.T) {
	fakePrograms(t, map[string]string{"pdftotext": `<doc><line xMin="1" yMin="2" xMax="3"><word xMin="1">a</word></line></doc>`})
	if _, err := pdfTextLines("x.pdf", 1); err == nil {
		t.Error("a line without yMax gave no error")
	}
}

func TestPdfPicture(t *testing.T) {
	fakePrograms(t, map[string]string{"pdftoppm": "P6\n2 1\n255\n\x01\x02\x03\x04\x05\x06"})
	c, err := pdfPicture("x.pdf", 2, 192)
	if err != nil {
		t.Fatal(err)
	}
	if c.W != 2 || c.H != 1 || c.Scale != 2 || !bytes.Equal(c.Px, []byte{1, 2, 3, 4, 5, 6}) {
		t.Errorf("pdfPicture = %+v", c)
	}
	if a := argsOf(t, "pdftoppm"); a != "-f 2 -l 2 -r 192 x.pdf" {
		t.Errorf("pdftoppm was run with %q", a)
	}
}

func TestRunNamesTheProgramThatFailed(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := run("pdftoppm", "-v"); err == nil || !strings.HasPrefix(err.Error(), "pdftoppm -v: ") {
		t.Errorf("run error = %v", err)
	}
}

func TestWebPictures(t *testing.T) {
	page := `<!DOCTYPE html><HTML><head><style>td { x: "<img src=no.png>" }</style><script>var s = "<table><img src='no2.png' width=500 height=500>";</script></head>
<body><!-- <table><img src="c.png" width="999" height="999"> -->
<TABLE><TR><TD ROWSPAN=2 colspan="2"><IMG SRC="a&amp;b.png" WIDTH="200" HEIGHT="100"></TD><td>x</td><td><img src='q.png' width=10 height=10 /></td></TR>
<tr><td>y</td><th colspan=" 2 "><img src=r.png width=50 height=300></th></tr>
<tr/><tr><td><img src="nosize.png"></td></tr></TABLE>
<p>between</p>
<table><tr><td></td><td rowspan="3"></td><td><img alt=">" src="s.png" width="120" height="100"></td></tr><tr><td></td><td><img src="t.png" width="1" height="1"></td></tr></table>
</body></HTML>`
	want := []string{"a&b.png", "q.png", "r.png", "nosize.png", "s.png", "t.png"}
	if got := webPictures(page); !reflect.DeepEqual(got, want) {
		t.Errorf("webPictures:\n got %v\nwant %v", got, want)
	}
	for _, odd := range []string{"", "<", "<!-- open", "<img src='open", "<script>never closed", "< img>"} {
		if got := webPictures(odd); got != nil {
			t.Errorf("webPictures(%q) = %v", odd, got)
		}
	}
}

// emf returns a header and end record of an EMF whose frame runs between the edges, in 0.01 mm.
func emf(left, top, right, bottom int32) []byte {
	var b bytes.Buffer
	w := func(v ...any) {
		for _, x := range v {
			binary.Write(&b, binary.LittleEndian, x)
		}
	}
	w(uint32(1), uint32(88), int32(0), int32(0), int32(96), int32(48), left, top, right, bottom)
	b.WriteString(" EMF")
	w(uint32(0x10000), uint32(108), uint32(2), uint16(1), uint16(0), uint32(0), uint32(0), uint32(0), int32(1920), int32(1080), int32(508), int32(285))
	w(uint32(14), uint32(20), uint32(0), uint32(16), uint32(20))
	return b.Bytes()
}

func TestEMFFrame(t *testing.T) {
	for _, c := range []struct {
		data     []byte
		w, h     float64
		hasFrame bool
	}{
		{emf(0, 0, 2540, 1270), 25.4, 12.7, true},
		{emf(-100, 50, 100, 51), 2, 0.01, true},
		{emf(0, 0, 0, 100), 0, 0, false},
		{emf(0, 100, 100, 50), 0, 0, false},
		{emf(-2147483648, 0, 2147483647, 1), 42949672.95, 0.01, true},
		{make([]byte, 39), 0, 0, false},
	} {
		w, h, ok := emfFrame(c.data)
		if w != c.w || h != c.h || ok != c.hasFrame {
			t.Errorf("emfFrame = %v, %v, %v; want %v, %v, %v", w, h, ok, c.w, c.h, c.hasFrame)
		}
	}
}

func TestEMFPicturesLeavesOutWhatHasNoSize(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // LibreOffice is never run
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	folder := filepath.Join(t.TempDir(), "out")
	got, err := LibreOffice{}.EMFPictures(map[string][]byte{"flat.emf": emf(0, 0, 100, 0), "tiny.emf": emf(0, 0, 1, 1)}, folder, 96)
	if err != nil || len(got) != 0 {
		t.Errorf("EMFPictures = %v, %v; want none", got, err)
	}
	if st, err := os.Stat(folder); err != nil || !st.IsDir() {
		t.Error("the folder was not made")
	}
}

func TestEMFPicturesSize(t *testing.T) {
	for _, tool := range []string{"soffice", "pdftoppm"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("no %s", tool)
		}
	}
	if testing.Short() {
		t.Skip("runs LibreOffice")
	}
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	folder := t.TempDir()
	// 25.4 by 12.7 mm at 96 dpi is 96 by 48 pixels; 300 by 30 mm is larger than the page and is shrunk to lie on it,
	// then drawn at its own size: 1134 by 113 pixels at 96 dpi.
	got, err := LibreOffice{}.EMFPictures(map[string][]byte{"a.emf": emf(0, 0, 2540, 1270), "b.emf": emf(0, 0, 30000, 3000)}, folder, 96)
	if err != nil {
		t.Fatal(err)
	}
	for name, size := range map[string][2]int{"a.emf": {96, 48}, "b.emf": {1134, 113}} {
		f, err := os.Open(got[name])
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		cfg, err := png.DecodeConfig(f)
		f.Close()
		if err != nil || cfg.Width != size[0] || cfg.Height != size[1] {
			t.Errorf("%s is %dx%d (%v); want %dx%d", name, cfg.Width, cfg.Height, err, size[0], size[1])
		}
	}
	left, _ := filepath.Glob(filepath.Join(folder, "*.fodg"))
	pdfs, _ := filepath.Glob(filepath.Join(folder, "*.pdf"))
	if len(left)+len(pdfs) != 0 {
		t.Errorf("left behind: %v %v", left, pdfs)
	}
}

// zipDir packs the files under dir into a file named name, and returns its path.
func zipDir(t *testing.T, dir, name string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), name)
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		part, err := w.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		_, err = part.Write(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	w.Close()
	f.Close()
	return out
}

func book(t *testing.T) string {
	return zipDir(t, filepath.Join("..", "read", "testdata", "book"), "book.xlsx")
}

func TestWebPageLeavesAChartHoleWithoutLibreOffice(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	path := book(t)
	r, err := read.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	page, err := r.Page(1)
	if err != nil {
		t.Fatal(err)
	}
	web, holes, err := (&Own{}).webPage(path, page)
	if err != nil {
		t.Fatal(err)
	}
	if holes != 1 || !chartHole.MatchString(web) {
		t.Errorf("%d holes", holes)
	}
	if !strings.HasPrefix(web, `<!doctype html><meta charset="utf-8"><style>@page{size:637px 410px;margin:0}`) || !strings.Contains(web, `<svg xmlns="http://www.w3.org/2000/svg" width="637" height="410"`) {
		t.Errorf("web page starts %.200s", web)
	}
}

func TestOwnHandlesSheetsOnly(t *testing.T) {
	o := &Own{browser: "/a/browser"}
	if _, err := o.Picture("deck.pptx", 1); err == nil {
		t.Error("Own drew a slide")
	}
	if _, err := o.TextLines("letter.docx", 1); err == nil {
		t.Error("Own drew a document")
	}
	if n, err := (Printed{LibreOffice{}}).Undrawn("deck.pptx", 1); n != 0 || err != nil {
		t.Error("LibreOffice leaves charts undrawn")
	}
	if _, err := (Printed{LibreOffice{}}).Picture("book.xlsx", 1); err == nil || !strings.Contains(err.Error(), "handles .pptx and .docx only") {
		t.Error("LibreOffice drew a sheet")
	}
}

func TestOwnDrawsASheet(t *testing.T) {
	if testing.Short() {
		t.Skip("runs a browser")
	}
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	o, err := NewOwn(forSheets())
	if err != nil {
		t.Skip(err)
	}
	path := book(t)
	pic, err := o.Picture(path, 1)
	if err != nil {
		t.Fatal(err)
	}
	if pic.Scale != 2 || pic.W < 1272 || pic.W > 1276 || pic.H < 818 || pic.H > 822 {
		t.Errorf("the picture is %dx%d at %v; want about 1274x820 at 2", pic.W, pic.H, pic.Scale)
	}
	lines, err := o.TextLines(path, 1)
	if err != nil {
		t.Fatal(err)
	}
	seen := false
	for _, l := range lines {
		seen = seen || l.Text == "見出し"
	}
	if !seen {
		t.Errorf("no line reads %q among %v", "見出し", lines)
	}
	if n, err := o.Undrawn(path, 1); err != nil || (n != 1 && n != 0) {
		t.Errorf("Undrawn = %d, %v", n, err)
	}
	if n, err := o.Undrawn(path, 2); err != nil || n != 0 {
		t.Errorf("Undrawn of a sheet with no chart = %d, %v", n, err)
	}
	if _, err := o.Picture(path, 3); err != nil {
		t.Errorf("a chart sheet was not drawn: %v", err)
	}
}

// A browser that ends without an error but leaves no PDF, or an empty one, leaves the sheet not drawn, and nothing of it
// kept.
func TestABrowserThatPrintsNoPDFLeavesTheSheetNotDrawn(t *testing.T) {
	for _, printed := range []string{"", ": > \"$pdf\""} {
		t.Setenv("DOCSLICE_CACHE", t.TempDir())
		path := book(t)
		kept, err := (&Own{}).cache(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(kept, "sheet1.pdf.holes"), []byte("0"), 0o644); err != nil { // left by a version that kept it
			t.Fatal(err)
		}
		_, err = (&Own{browser: fakeBrowser(t, printed+"\nexit 0")}).Picture(path, 1)
		want := "sheet 1 could not be drawn: the browser printed no PDF of its 637 x 410 px page, likely too large to print"
		if !errors.As(err, &NotDrawn{}) || err.Error() != want {
			t.Errorf("printing %q: %v; want %q", printed, err, want)
		}
		if left := keptOf(t, path); len(left) != 0 {
			t.Errorf("printing %q: kept %v", printed, left)
		}
	}
}

// A browser that fails, or cannot be started, stops the drawing, and what it printed is not kept: it is not a sheet
// too large to print.
func TestABrowserThatFailsStops(t *testing.T) {
	for _, browser := range []string{fakeBrowser(t, "echo half > \"$pdf\"\nexit 1"), filepath.Join(t.TempDir(), "no-browser")} {
		t.Setenv("DOCSLICE_CACHE", t.TempDir())
		path := book(t)
		_, err := (&Own{browser: browser}).Picture(path, 1)
		if err == nil || errors.As(err, &NotDrawn{}) {
			t.Errorf("%s: %v; want an error that is not NotDrawn", browser, err)
		}
		if left := keptOf(t, path); len(left) != 0 {
			t.Errorf("%s: kept %v", browser, left)
		}
	}
}

// The error of a browser that fails holds its own words, and not what it writes on standard output.
func TestABrowserThatFailsIsQuoted(t *testing.T) {
	for _, c := range []struct{ browser, want string }{
		{"echo out\necho 'Page load failed' >&2\nexit 2", "could not print sheet 2: exit status 2; the browser said: Page load failed"},
		{"exit 2", "could not print sheet 2: exit status 2"},
		{"echo 'Page reading failed.' >&2\nexit 0", "likely too large to print; the browser said: Page reading failed."},
		{"echo 'Page is slow' >&2\nexec sleep 5", "could not print sheet 2 in 2s; the browser said: Page is slow"},
	} {
		t.Setenv("DOCSLICE_CACHE", t.TempDir())
		printWithin(t, 2*time.Second)
		_, err := (&Own{browser: fakeBrowser(t, c.browser)}).Picture(book(t), 2)
		if err == nil || !strings.HasSuffix(err.Error(), c.want) {
			t.Errorf("%s:\n%v; want it to end with %q", c.browser, err, c.want)
		}
	}
}

// The browser's words are its last lines on one line, without the ones that do not say why a print failed.
func TestLastSaid(t *testing.T) {
	for _, c := range []struct{ stderr, want string }{
		{"", ""},
		{"1\n2\n3\n4\n5\n6\n", "2 | 3 | 4 | 5 | 6"},
		{"1\r\n\r\n \n2\n3\n4\n\n5", "1 | 2 | 3 | 4 | 5"},
		{strings.Repeat("あ", 300), strings.Repeat("あ", 300)},
		{strings.Repeat("あ", 301), strings.Repeat("あ", 300) + "…"},
		{strings.Repeat("あ", 150), strings.Repeat("あ", 150)},
		{"[1:2:1215/020209.794725:ERROR:ui/display/mac/cv_display_link_mac.mm:221] CVDisplayLinkCreateWithCGDisplay failed. CVReturn: -6670\n" +
			"Trying to load the allocator multiple times. This is *not* supported.\n", ""},
		{"[7:36:1214/174754.073026:ERROR:dbus/bus.cc:405] Failed to connect to the bus: Failed to connect to socket /run/dbus/system_bus_socket\n" +
			"[7:7:1214/174754.073026:ERROR:dbus/object_proxy.cc:572] Failed to call method: org.freedesktop.DBus.NameHasOwner\n", ""},
		{"[1214/174758.073026:ERROR:third_party/crashpad/crashpad/util/file/file_io_posix.cc:145] open /sys/devices/system/cpu/cpu0/cpufreq/scaling_cur_freq: No such file or directory (2)\n", ""},
		{"[1:2:1215/020209.794725:VERBOSE1:chrome/updater/updater.cc:520] UpdaterMain (--wake-all) returned 0.\n", ""},
		{"Received signal 11 SEGV_ACCERR 000000000000\n[0x0001171bc114]\n0x00018902cd78\n#0 0x55d0c1a2b3c4 base::debug::CollectStackTrace()\n[end of stack trace]\n", "Received signal 11 SEGV_ACCERR 000000000000"},
	} {
		if got := lastSaid(c.stderr); got != c.want {
			t.Errorf("lastSaid(%q) = %q; want %q", c.stderr, got, c.want)
		}
	}
}

// A browser that ends with an error, or is stopped, after saying it wrote the whole PDF has printed the sheet; one
// whose PDF is not as long as it said, or is empty, has not.
func TestABrowserThatFailsAfterPrintingHasPrinted(t *testing.T) {
	for _, c := range []struct {
		pdf, said, end string
		printed        bool
	}{
		{"12345", "5 bytes written to file $pdf", "exit 2", true},
		{"12345", "5 bytes written to file $pdf", "exec sleep 5", true},
		{"12345", "Not supported.5 bytes written to file $pdf", "exit 2", true},
		{"12345", "15 bytes written to file $pdf", "exit 2", false},
		{"12345", "6 bytes written to file $pdf", "exit 2", false},
		{"12345", "5 pages", "exit 2", false},
		{"", "0 bytes written to file $pdf", "exit 2", false},
	} {
		t.Setenv("DOCSLICE_CACHE", t.TempDir())
		printWithin(t, 2*time.Second)
		path := book(t)
		_, _, err := (&Own{browser: fakeBrowser(t, "printf '"+c.pdf+"' > \"$pdf\"\necho \""+c.said+"\" >&2\necho 'Teardown watchdog expired; recording dump and terminating.' >&2\n"+c.end)}).pdf(path, 1)
		if (err == nil) != c.printed || errors.As(err, &NotDrawn{}) {
			t.Errorf("said %q: %v; want printed %v", c.said, err, c.printed)
		}
		want := 0
		if c.printed {
			want = 2 // the PDF and its count of holes
		}
		if left := keptOf(t, path); len(left) != want {
			t.Errorf("said %q: kept %v; want %d files", c.said, left, want)
		}
	}
}

// A process the browser leaves behind does not keep the run waiting, and no file is left in the temporary folder,
// even while the browser runs.
func TestABrowserLeavesNothingToWaitFor(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	path, seen := book(t), filepath.Join(t.TempDir(), "seen")
	browser := fakeBrowser(t, "ls \"$TMPDIR\" > '"+seen+"'\nsleep 20 &\necho 'Page load failed' >&2\nexit 2")
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	began := time.Now()
	_, err := (&Own{browser: browser}).Picture(path, 1)
	if took := time.Since(began); took > 10*time.Second {
		t.Errorf("took %v", took)
	}
	if err == nil || !strings.HasSuffix(err.Error(), "the browser said: Page load failed") {
		t.Error(err)
	}
	if during, err := os.ReadFile(seen); err != nil || len(during) != 0 {
		t.Errorf("the temporary folder held %q, %v", during, err)
	}
	t.Setenv("TMPDIR", filepath.Join(tmp, "none"))
	if _, err := (&Own{browser: browser}).Picture(path, 1); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("no temporary folder: %v", err)
	}
}

// printWithin gives the browser this long for the rest of the test.
func printWithin(t *testing.T, limit time.Duration) {
	was := printing
	printing = limit
	t.Cleanup(func() { printing = was })
}

// The browser is told to leave the person's keychain alone.
func TestTheBrowserIsKeptOffTheKeychain(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	said := filepath.Join(t.TempDir(), "args")
	(&Own{browser: fakeBrowser(t, "printf '%s\\n' \"$@\" > '"+said+"'\nexit 1")}).Picture(book(t), 1)
	args, err := os.ReadFile(said)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(args), "--use-mock-keychain\n") {
		t.Errorf("the browser was started with %s", args)
	}
}

// A browser that takes too long is told as such.
func TestABrowserThatTakesTooLongStops(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	printWithin(t, 100*time.Millisecond)
	_, err := (&Own{browser: fakeBrowser(t, "exec sleep 5")}).Picture(book(t), 1)
	if err == nil || !strings.HasSuffix(err.Error(), "could not print sheet 1 in 100ms") {
		t.Errorf("%v; want could not print sheet 1 in 100ms", err)
	}
}

// fakeBrowser is a program that runs the shell's lines, with $pdf the file it is asked to print to.
func fakeBrowser(t *testing.T, lines string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "browser")
	script := "#!/bin/sh\nfor a; do case $a in --print-to-pdf=*) pdf=${a#--print-to-pdf=};; esac; done\n" + lines + "\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// keptOf returns the files the own drawer keeps for sheet 1 of the file.
func keptOf(t *testing.T, path string) []string {
	t.Helper()
	kept, err := (&Own{}).cache(path)
	if err != nil {
		t.Fatal(err)
	}
	left, _ := filepath.Glob(filepath.Join(kept, "sheet1.*"))
	return left
}

// With no DOCSLICE_CACHE, each folder a run is in has its own cache in ~/.docslice/cache, and a home that is not known
// is an error naming the way out.
func TestCacheDirDefaultsToHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("DOCSLICE_CACHE", "")
	t.Setenv("HOME", home)
	kept := map[string]bool{}
	for _, in := range []string{t.TempDir(), t.TempDir()} {
		dir := filepath.Join(in, "same")
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		t.Chdir(dir)
		for range 2 {
			got, err := CacheDir()
			if err != nil || filepath.Dir(got) != filepath.Join(home, ".docslice", "cache") || len(filepath.Base(got)) < 12 {
				t.Errorf("CacheDir() = %q, %v", got, err)
			}
			kept[got] = true
		}
	}
	if len(kept) != 2 {
		t.Errorf("two folders have the caches %v; want one each", kept)
	}
	t.Setenv("HOME", "")
	if _, err := CacheDir(); err == nil || !strings.Contains(err.Error(), "DOCSLICE_CACHE") {
		t.Errorf("no home: %v", err)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOCSLICE_CACHE", "given")
	if got, err := CacheDir(); err != nil || got != filepath.Join(wd, "given") {
		t.Errorf("CacheDir() = %q, %v", got, err)
	}
}

// A path with characters a URL keeps for itself reaches LibreOffice as a URL of that path.
func TestOfficeNamesItsProfileAsAURL(t *testing.T) {
	bin := t.TempDir()
	said := filepath.Join(bin, "said")
	if err := os.WriteFile(filepath.Join(bin, "soffice"), []byte("#!/bin/sh\nprintf %s \"$1\" > '"+said+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	cache := filepath.Join(t.TempDir(), "a b%c#d?e")
	if err := office(cache); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(said)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(strings.TrimPrefix(string(got), "-env:UserInstallation="))
	if err != nil || u.Scheme != "file" || u.Path != filepath.Join(cache, "profile") || u.RawQuery != "" || u.Fragment != "" {
		t.Errorf("given %s (%v); want the file URL of %s", got, err, filepath.Join(cache, "profile"))
	}
}
