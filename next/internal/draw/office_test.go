package draw

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// another is an office program that is not LibreOffice: it counts the PDFs it is asked for, and writes each chart's
// picture as its own name and the chart's place in the order, and each EMF's as its own name and the EMF's.
type another struct {
	asked *int
	fails error
}

func (a another) EMFPictures(emfs map[string][]byte, folder string, dpi float64) (map[string]string, error) {
	found := map[string]string{}
	for name := range emfs {
		found[name] = filepath.Join(folder, name+".png")
		if err := os.WriteFile(found[name], []byte("another "+name), 0o644); err != nil {
			return nil, err
		}
	}
	return found, a.fails
}

func (another) Name() string    { return "another" }
func (another) Product() string { return "Another Office" }

func (a another) PDF(src, out string) error {
	*a.asked++
	if a.fails != nil {
		return a.fails
	}
	return os.WriteFile(out, []byte("a PDF of "+src), 0o644)
}

func (a another) ChartPictures(book, folder string) ([]string, error) {
	if a.fails != nil {
		return []string{}, a.fails
	}
	var files []string
	for i := 1; i <= 3; i++ {
		file := filepath.Join(folder, "another"+strconv.Itoa(i))
		if err := os.WriteFile(file, []byte("another "+strconv.Itoa(i)), 0o644); err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	return files, nil
}

// The drawer is the office program's it is given: the program's PDF, its name, and its words; and a PDF kept of
// another program's is not taken for its own.
func TestPrintedDrawsWithThePDFMakerItIsGiven(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	fakePrograms(t, map[string]string{"pdftotext": `<doc><page width="960" height="540"></page></doc>`})
	deck := drawnDeck(t, "a deck") // LibreOffice's PDF of it is kept
	asked := 0
	m, err := Printed{another{asked: &asked}}.Mark(deck)
	if want := (Mark{"another", "the file, or the pages and the words Another Office draws of it with the fonts at hand,", m.Sum}); err != nil || m != want || asked != 1 {
		t.Errorf("mark %+v, %v, after %d PDFs asked for; want %+v after 1", m, err, asked, want)
	}
	if _, err := (Printed{another{asked: &asked}}).Mark(deck); err != nil || asked != 1 {
		t.Errorf("the PDF was asked for %d times, %v; want once", asked, err)
	}
	m, err = Printed{LibreOffice{}}.Mark(deck)
	if want := (Mark{"libreoffice", "the file, or the pages and the words LibreOffice draws of it with the fonts at hand,", m.Sum}); err != nil || m != want {
		t.Errorf("LibreOffice's mark %+v, %v; want %+v", m, err, want)
	}
	if _, err := (Printed{another{asked: &asked}}).Pages("book.xlsx"); err == nil ||
		err.Error() != "the another drawer handles .pptx and .docx only: a sheet's pages in the PDF do not map to sheets" {
		t.Errorf("a sheet: %v", err)
	}
}

// A program that made no PDF is told of with the file as it was given and where to look next; any other failure is
// the program's own words.
func TestPrintedSaysWhichFileNoPDFWasMadeOf(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	asked := 0
	t.Chdir(t.TempDir())
	const path = "deck.pptx" // as it was given, not the whole path the program is handed
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for said, want := range map[error]string{
		fmt.Errorf("another %w", ErrNoPDF): "another made no PDF of deck.pptx; `docslice doctor` says what can be drawn here",
		errors.New("another is not here"):  "another is not here",
	} {
		_, err := (Printed{another{&asked, said}}).Pages(path)
		if err == nil || err.Error() != want || !errors.Is(err, said) {
			t.Errorf("%v; want %s", err, want)
		}
	}
	fakePrograms(t, map[string]string{"soffice": ""})
	_, err := (Printed{LibreOffice{}}).Pages(path)
	if err == nil || err.Error() != "soffice made no PDF of deck.pptx; `docslice doctor` says what can be drawn here" || !errors.Is(err, ErrNoPDF) {
		t.Errorf("soffice that makes nothing: %v", err)
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "soffice"), []byte("#!/bin/sh\nexit 3\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	if _, err := (Printed{LibreOffice{}}).Pages(path); err == nil || !strings.HasPrefix(err.Error(), "soffice --convert-to pdf --outdir ") || !strings.HasSuffix(err.Error(), "deck.pptx: exit status 3") {
		t.Errorf("soffice that fails: %v", err)
	}
	if _, err := (Printed{another{asked: &asked}}).Pages("none.pptx"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a file that is not there: %v", err)
	}
}

// LibreOffice names the PDF after the file; it is left where it was asked for.
func TestLibreOfficeWritesThePDFWhereItIsAskedFor(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	bin, dir := t.TempDir(), t.TempDir()
	script := "#!/bin/sh\nfor a; do case $was in --outdir) out=$a;; esac; was=$a; done\nprintf made > \"$out/deck.pdf\"\n"
	if err := os.WriteFile(filepath.Join(bin, "soffice"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+"/usr/bin"+string(os.PathListSeparator)+"/bin")
	for _, name := range []string{"deck.pdf", "other.pdf"} {
		out := filepath.Join(dir, name)
		if err := (LibreOffice{}).PDF(filepath.Join(dir, "deck.pptx"), out); err != nil {
			t.Fatal(err)
		}
		if data, err := os.ReadFile(out); string(data) != "made" {
			t.Errorf("%s holds %q, %v", name, data, err)
		}
		if left, _ := filepath.Glob(filepath.Join(dir, "*.pdf")); !reflect.DeepEqual(left, []string{out}) {
			t.Errorf("asked for %s, the folder holds %v", name, left)
		}
		os.Remove(out)
	}
}

// The own drawer has charts drawn by the chart drawer it is given, in the order of its pictures; with none they stay
// holes, also where `soffice` is at hand; and what one drawer made is not taken for another's.
func TestOwnHasTheChartsDrawnByTheDrawerItIsGiven(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	officeWriting(t, `<img src="1.png"><img src="2.png"><img src="3.png">`, "1.png", "2.png", "3.png")
	path := chartBook(t)
	held := func(o *Own) (pictures []string, holes int) {
		t.Helper()
		web, holes, err := o.webPage(path, sheetOf(t, path, 3))
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range picturesIn(web) {
			pictures = append(pictures, p[2])
		}
		return pictures, holes
	}
	for _, c := range []struct {
		own    *Own
		want   []string
		holes  int
		folder string
	}{
		{&Own{chart: another{}}, []string{"another 2", "another 3"}, 0, "-another-none"},
		{&Own{}, nil, 2, "-none-none"},
		{withLibreOffice, []string{"2.png", "3.png"}, 0, "-libreoffice-libreoffice"},
		{&Own{chart: another{}}, []string{"another 2", "another 3"}, 0, "-another-none"},
	} {
		if got, holes := held(c.own); !reflect.DeepEqual(got, c.want) || holes != c.holes {
			t.Errorf("%s: the pictures %v and %d holes; want %v and %d", c.folder, got, holes, c.want, c.holes)
		}
		if kept, err := c.own.cache(path); err != nil || !strings.HasSuffix(kept, c.folder) {
			t.Errorf("kept in %s, %v; want a folder ending %s", kept, err, c.folder)
		}
	}
}

// A chart drawer that fails stops the drawing of the sheet; a page of the workbook with no picture on it is kept as no
// chart drawn, and the drawer is not asked again.
func TestOwnStopsWhenTheChartDrawerFailsAndKeepsAPageWithoutPictures(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	path := chartBook(t)
	failed := errors.New("another could not draw")
	if _, _, err := (&Own{chart: another{fails: failed}}).webPage(path, sheetOf(t, path, 3)); !errors.Is(err, failed) {
		t.Errorf("a chart drawer that fails: %v", err)
	}
	officeWriting(t, "")
	if _, holes := webPageOf(t, path, 3); holes != 2 {
		t.Errorf("%d holes; want 2", holes)
	}
	kept, err := withLibreOffice.cache(path)
	if err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(kept, "charts", "charts.json")); string(data) != "{}" {
		t.Errorf("kept %q, %v; want no chart drawn", data, err)
	}
}

// The own drawer has EMF images drawn by the EMF drawer it is given, kept in the folder named for it; with none they
// are not drawn; and a drawer that fails stops the drawing.
func TestOwnHasTheEMFImagesDrawnByTheDrawerItIsGiven(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	const part = "xl/media/image1.emf"
	path := filepath.Join(t.TempDir(), "book.xlsx")
	if err := writeZip(path, map[string]string{part: string(emf(0, 0, 100, 100))}); err != nil {
		t.Fatal(err)
	}
	if data, err := (&Own{}).metafile(path, part); data != nil || err != nil {
		t.Errorf("with no EMF drawer: %q, %v", data, err)
	}
	failed := errors.New("another could not draw")
	if _, err := (&Own{emf: another{fails: failed}}).metafile(path, part); !errors.Is(err, failed) {
		t.Errorf("an EMF drawer that fails: %v", err)
	}
	own := &Own{emf: another{}}
	if data, err := own.metafile(path, part); string(data) != "another xl_media_image1.emf" || err != nil {
		t.Errorf("the picture is %q, %v", data, err)
	}
	kept, err := own.cache(path)
	if err != nil || !strings.HasSuffix(kept, "-none-another") {
		t.Errorf("kept in %s, %v; want a folder ending -none-another", kept, err)
	}
	if left, _ := filepath.Glob(filepath.Join(kept, "metafiles", "*")); len(left) != 1 {
		t.Errorf("the folder holds %v; want the one picture", left)
	}
}

// A sheet's PDF is kept in the folder named for the drawers its pictures came from.
func TestOwnKeepsASheetWhereItsDrawersAreNamed(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	path := book(t)
	own := &Own{browser: fakeBrowser(t, "printf x > \"$pdf\"\nexit 0"), chart: another{}}
	pdf, _, err := own.pdf(path, 1)
	if err != nil {
		t.Fatal(err)
	}
	if kept, err := own.cache(path); err != nil || filepath.Dir(pdf) != kept || !strings.HasSuffix(kept, "-another-none") {
		t.Errorf("the PDF is %s, the folder %s, %v", pdf, kept, err)
	}
}

// Without `soffice` the own drawer is given no drawer of charts or EMF images.
func TestTheOwnDrawerIsGivenNoOfficeWithoutSoffice(t *testing.T) {
	fakePrograms(t, map[string]string{"pdftoppm": "", "pdftotext": ""})
	t.Setenv("DOCSLICE_BROWSER", "/a/browser")
	if got, err := New("own", "book.xlsx"); err != nil || !reflect.DeepEqual(got, &Own{browser: "/a/browser"}) {
		t.Errorf("New = %#v, %v", got, err)
	}
}
