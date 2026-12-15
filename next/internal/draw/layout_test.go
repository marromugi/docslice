package draw

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/marromugi/docslice/internal/model"
)

// pt is the box between the edges pdftotext writes in points, in CSS pixels.
func pt(left, top, right, bottom float64) model.Box {
	return model.Box{X: left * pxPerPoint, Y: top * pxPerPoint, W: right*pxPerPoint - left*pxPerPoint, H: bottom*pxPerPoint - top*pxPerPoint}
}

// Words are each word pdftotext finds, in CSS pixels and in its order, without the ones that are only private-use
// signs.
func TestPdfWords(t *testing.T) {
	bbox, err := os.ReadFile(filepath.Join("testdata", "bbox.html"))
	if err != nil {
		t.Fatal(err)
	}
	fakePrograms(t, map[string]string{"pdftotext": string(bbox)})
	got, err := pdfWords("x.pdf", 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []model.BoxText{
		{Box: pt(90, 18, 180, 36), Text: "world"},
		{Box: pt(36, 18, 80, 36), Text: "Hello,"},
		{Box: pt(36, 40, 60, 60), Text: "売上"},
		{Box: pt(60, 40, 90, 60), Text: "合計"},
		{Box: pt(90, 40, 120, 60), Text: "100"},
		{Box: pt(120, 40, 150, 60), Text: "円"},
		{Box: pt(50, 70, 90, 90), Text: "Tom & Jerry"},
		{Box: pt(50, 70, 90, 90), Text: "A"},
		{Box: pt(36, 100, 36, 120), Text: "flat"},
	}
	same := len(got) == len(want)
	for i := 0; same && i < len(got); i++ {
		same = got[i].Text == want[i].Text && near([]model.Box{got[i].Box}, []model.Box{want[i].Box})
	}
	if !same {
		t.Errorf("pdfWords:\n got %+v\nwant %+v", got, want)
	}
	if a := argsOf(t, "pdftotext"); a != "-bbox-layout -f 3 -l 3 x.pdf -" {
		t.Errorf("pdftotext was run with %q", a)
	}
}

func TestPdfWordsNeedTheEdges(t *testing.T) {
	fakePrograms(t, map[string]string{"pdftotext": `<doc><line xMin="1" yMin="2" xMax="3" yMax="4"><word xMin="1" yMin="2" xMax="3">a</word></line></doc>`})
	if _, err := pdfWords("x.pdf", 1); err == nil {
		t.Error("a word without yMax gave no error")
	}
}

func TestPdfPages(t *testing.T) {
	fakePrograms(t, map[string]string{"pdfinfo": "Creator:         Writer\nPages:           72\nEncrypted:       no\n"})
	if n, err := pdfPages("x.pdf"); n != 72 || err != nil {
		t.Errorf("pdfPages = %d, %v", n, err)
	}
	fakePrograms(t, map[string]string{"pdfinfo": "Creator:         Writer\n"})
	if _, err := pdfPages("x.pdf"); err == nil {
		t.Error("no page count gave no error")
	}
	fakePrograms(t, map[string]string{"pdfinfo": "Pages:           many\n"})
	if n, err := pdfPages("x.pdf"); err == nil {
		t.Errorf("a page count that is no number gave %d and no error", n)
	}
}

// A page's size is read for its own number only, and a page turned a quarter swaps its width and height.
func TestPdfSize(t *testing.T) {
	for _, c := range []struct {
		name, info string
		w, h       float64
		fails      bool
	}{
		{"upright", "Pages:           72\nPage    2 size:  595.304 x 841.89 pts (A4)\nPage    2 rot:   0\n", 595.304, 841.89, false},
		{"turned by 90", "Page    2 size:  595.304 x 841.89 pts (A4)\nPage    2 rot:   90\n", 841.89, 595.304, false},
		{"turned by 270", "Page    2 size:  595.304 x 841.89 pts (A4)\nPage    2 rot:   270\n", 841.89, 595.304, false},
		{"a title like a size", "Title:   2 size: 1 x 2 pts\nPage    2 size:  595.304 x 841.89 pts (A4)\n", 595.304, 841.89, false},
		{"only a title like a size", "Title:   2 size: 1 x 2 pts\n", 0, 0, true},
		{"nothing after size", "Page    2 size:\n", 0, 0, true},
		{"nothing after rot", "Page    2 size:  595.304 x 841.89 pts (A4)\nPage    2 rot:\n", 595.304, 841.89, false},
		{"no x", "Page    2 size:  595.304 by 841.89 pts\n", 0, 0, true},
		{"a width that is no number", "Page    2 size:  wide x 841.89 pts\n", 0, 0, true},
		{"a height that is no number", "Page    2 size:  595.304 x tall pts\n", 0, 0, true},
		{"upside down", "Page    2 size:  595.304 x 841.89 pts (A4)\nPage    2 rot:   180\n", 595.304, 841.89, false},
		{"another page", "Page   12 size:  100 x 200 pts\n", 0, 0, true},
		{"no size", "Pages:           1\n", 0, 0, true},
		{"not a size", "Page    2 size:  wide\n", 0, 0, true},
	} {
		fakePrograms(t, map[string]string{"pdfinfo": c.info})
		w, h, err := pdfSize("x.pdf", 2)
		if (err != nil) != c.fails || w != c.w || h != c.h {
			t.Errorf("%s: pdfSize = %v x %v, %v", c.name, w, h, err)
		}
		if a := argsOf(t, "pdfinfo"); a != "-f 2 -l 2 x.pdf" {
			t.Errorf("pdfinfo was run with %q", a)
		}
	}
}

// Pictures come back from the scale pdftohtml drew the page at to CSS pixels, only those of the page asked for, cut to
// the page; one wholly off the page is left out.
func TestHtmlPictures(t *testing.T) {
	data := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE pdf2xml SYSTEM "pdf2xml.dtd">
<pdf2xml producer="poppler" version="26.02.0">
<page number="8" position="absolute" top="0" left="0" height="3368" width="2380">
<image top="40" left="40" width="400" height="400" src="page-8_1.png"/>
</page>
<page number="9" position="absolute" top="0" left="0" height="3368" width="2380">
<text top="10" left="10" width="20" height="10" font="0"><b>x</b></text>
<image top="978" left="284" width="1814" height="780" src="page-9_1.png"/>
<image top="-34" left="-152" width="2356" height="1648" src="page-9_2.png"/>
<image top="3400" left="0" width="100" height="100" src="page-9_3.png"/>
</page>
</pdf2xml>`)
	got, err := htmlPictures(data, 9, 595, 842)
	if err != nil {
		t.Fatal(err)
	}
	want := []model.Box{pt(71, 244.5, 524.5, 439.5), pt(0, 0, 551, 403.5)}
	if !near(got, want) {
		t.Errorf("htmlPictures:\n got %+v\nwant %+v", got, want)
	}
	if _, err := htmlPictures([]byte(`<pdf2xml><page number="9" top="0" left="0" height="4" width="4"><image top="1" left="1" width="1"/></page></pdf2xml>`), 9, 1, 1); err == nil {
		t.Error("an image without a height gave no error")
	}
	if _, err := htmlPictures([]byte(`<pdf2xml><page number="9" top="0" left="0" height="0" width="4"></page></pdf2xml>`), 9, 1, 1); err == nil {
		t.Error("a page without a height gave no error")
	}
}

func TestPdfPicturesRunsPdftohtml(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" > '" + dir + "/args'\nfor a; do out=$a; done\n" +
		"printf '<pdf2xml><page number=\"2\" top=\"0\" left=\"0\" height=\"400\" width=\"400\"><image top=\"4\" left=\"8\" width=\"40\" height=\"20\"/></page></pdf2xml>' > \"$out.xml\"\n"
	if err := os.WriteFile(filepath.Join(dir, "pdftohtml"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pdfinfo"), []byte("#!/bin/sh\necho 'Page    2 size:  200 x 200 pts'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+"/usr/bin"+string(os.PathListSeparator)+"/bin")
	pdf := filepath.Join(t.TempDir(), "x.pdf")
	got, err := pdfPictures(pdf, 2)
	if err != nil {
		t.Fatal(err)
	}
	if want := []model.Box{pt(4, 2, 24, 12)}; !near(got, want) {
		t.Errorf("pdfPictures = %+v", got)
	}
	args, err := os.ReadFile(filepath.Join(dir, "args"))
	if err != nil {
		t.Fatal(err)
	}
	if a := strings.TrimSpace(string(args)); !strings.HasPrefix(a, "-xml -q -f 2 -l 2 -zoom 3 "+pdf+" "+filepath.Dir(pdf)+"/pictures-") {
		t.Errorf("pdftohtml was run with %q", a)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(pdf), "pictures-*")); len(left) != 0 {
		t.Errorf("left behind %v", left)
	}
}

// docx is a one-page A4 document: a line of text, then a picture one inch square.
func docx(t *testing.T) string {
	t.Helper()
	var pic bytes.Buffer
	if err := png.Encode(&pic, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	const inch = "914400"
	parts := map[string]string{
		"[Content_Types].xml": `<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/>` +
			`<Default Extension="png" ContentType="image/png"/>` +
			`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`,
		"_rels/.rels": `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`,
		"word/_rels/document.xml.rels": `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/a.png"/></Relationships>`,
		"word/media/a.png": pic.String(),
		"word/document.xml": `<?xml version="1.0" encoding="UTF-8"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" ` +
			`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing" ` +
			`xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"><w:body>` +
			`<w:p><w:r><w:t>Hello drawn world</w:t></w:r></w:p>` +
			`<w:p><w:r><w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0"><wp:extent cx="` + inch + `" cy="` + inch + `"/><wp:docPr id="1" name="a"/>` +
			`<a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:pic><pic:nvPicPr><pic:cNvPr id="1" name="a.png"/><pic:cNvPicPr/></pic:nvPicPr>` +
			`<pic:blipFill><a:blip r:embed="rId1"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill>` +
			`<pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="` + inch + `" cy="` + inch + `"/></a:xfrm><a:prstGeom prst="rect"/></pic:spPr></pic:pic></a:graphicData></a:graphic>` +
			`</wp:inline></w:drawing></w:r></w:p>` +
			`<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440"/></w:sectPr></w:body></w:document>`,
	}
	path := filepath.Join(t.TempDir(), "doc.docx")
	if err := writeZip(path, parts); err != nil {
		t.Fatal(err)
	}
	return path
}

// LibreOffice lays a docx out: its page, its words where they are drawn, and its picture.
func TestLibreOfficeLaysOutADocx(t *testing.T) {
	for _, tool := range []string{"soffice", "pdftoppm", "pdftotext", "pdfinfo", "pdftohtml"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("no %s", tool)
		}
	}
	if testing.Short() {
		t.Skip("runs LibreOffice")
	}
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	path := docx(t)
	l, err := NewLibreOffice()
	if err != nil {
		t.Fatal(err)
	}
	if n, err := l.Pages(path); n != 1 || err != nil {
		t.Fatalf("Pages = %d, %v", n, err)
	}
	about := func(a, b float64) bool { return math.Abs(a-b) < 2 }
	if w, h, err := l.Size(path, 1); err != nil || !about(w, 595.3) || !about(h, 841.9) {
		t.Errorf("Size = %v x %v, %v; want A4", w, h, err)
	}
	words, err := l.Words(path, 1)
	if err != nil {
		t.Fatal(err)
	}
	var texts []string
	for _, w := range words {
		texts = append(texts, w.Text)
		if w.Box.X < 96-1 || w.Box.Y < 96-1 || w.Box.Y > 96+40 { // the one-inch margin is 96 px
			t.Errorf("%q is drawn at %+v, not on the first line inside the one-inch margin", w.Text, w.Box)
		}
	}
	if strings.Join(texts, " ") != "Hello drawn world" {
		t.Errorf("Words = %q", texts)
	}
	pictures, err := l.Pictures(path, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(pictures) != 1 || !about(pictures[0].X, 96) || !about(pictures[0].W, 96) || !about(pictures[0].H, 96) || pictures[0].Y < words[0].Box.Bottom() {
		t.Errorf("Pictures = %+v; want one inch square at the left margin, below the text", pictures)
	}
	if _, err := l.Picture(path, 1); err != nil {
		t.Errorf("Picture: %v", err)
	}
}

// near is whether the boxes are the same, but for rounding.
func near(got, want []model.Box) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		g, w := got[i], want[i]
		for _, d := range []float64{g.X - w.X, g.Y - w.Y, g.W - w.W, g.H - w.H} {
			if math.Abs(d) > 1e-9 {
				return false
			}
		}
	}
	return true
}

// soffice without Writer exits well and makes no PDF.
func TestDrawsDocxSaysWhenNoPDFIsMade(t *testing.T) {
	fakePrograms(t, map[string]string{"soffice": ""})
	if err := DrawsDocx(); !errors.Is(err, ErrNoWriter) {
		t.Errorf("DrawsDocx = %v", err)
	}
	if a := argsOf(t, "soffice"); !strings.Contains(a, "--headless --convert-to pdf --outdir ") || !strings.HasSuffix(a, "blank.docx") {
		t.Errorf("soffice was run with %q", a)
	}
}

func TestDrawsDocx(t *testing.T) {
	if _, err := exec.LookPath("soffice"); err != nil {
		t.Skip("no soffice")
	}
	if testing.Short() {
		t.Skip("runs LibreOffice")
	}
	if err := DrawsDocx(); err != nil {
		t.Error(err)
	}
}

// On a turned page pdftohtml writes a picture from its far edge, with a width or height below 0; these are what it
// wrote for the same picture with the page turned by 90, 180 and 270.
func TestHtmlPicturesOnATurnedPage(t *testing.T) {
	for _, c := range []struct {
		name, page, image string
		want              model.Box // in pdftohtml's units
	}{
		{"90", `height="595" width="841"`, `top="524" left="433" width="195" height="-453"`, model.Box{X: 433, Y: 71, W: 195, H: 453}},
		{"180", `height="841" width="595"`, `top="628" left="524" width="-453" height="-194"`, model.Box{X: 71, Y: 434, W: 453, H: 194}},
		{"270", `height="595" width="841"`, `top="71" left="409" width="-194" height="454"`, model.Box{X: 215, Y: 71, W: 194, H: 454}},
	} {
		data := []byte(`<pdf2xml><page number="1" position="absolute" top="0" left="0" ` + c.page + `><image ` + c.image + ` src="x.png"/></page></pdf2xml>`)
		got, err := htmlPictures(data, 1, 100, 100)
		var pw, ph float64
		if c.name == "180" {
			pw, ph = 595, 841
		} else {
			pw, ph = 841, 595
		}
		sx, sy := 100/pw, 100/ph
		want := []model.Box{pt(c.want.X*sx, c.want.Y*sy, c.want.Right()*sx, c.want.Bottom()*sy)}
		if err != nil || !near(got, want) {
			t.Errorf("turned %s: %+v, %v; want %+v", c.name, got, err, want)
		}
	}
}

// pdftotext and pdftoppm take page 0 or below for every page, so those are refused before they run.
func TestNoPageBelowOne(t *testing.T) {
	fakePrograms(t, map[string]string{"pdftoppm": "P6\n1 1\n255\n\x01\x02\x03", "pdftotext": `<doc><page><line xMin="1" yMin="2" xMax="3" yMax="4"><word xMin="1" yMin="2" xMax="3" yMax="4">a</word></line></page></doc>`})
	for _, n := range []int{0, -1} {
		if got, err := pdfWords("x.pdf", n); err == nil {
			t.Errorf("page %d: %v and no error", n, got)
		}
		if _, err := pdfPicture("x.pdf", n, 96); err == nil {
			t.Errorf("page %d: a picture and no error", n)
		}
		if got, err := pdfTextLines("x.pdf", n); err == nil {
			t.Errorf("page %d: %v and no error", n, got)
		}
	}
}

// soffice that exits well and makes no PDF is an error naming the file and where to look next.
func TestLibreOfficeSaysWhenSofficeMadeNoPDF(t *testing.T) {
	fakePrograms(t, map[string]string{"soffice": ""})
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	dir := t.TempDir()
	for _, name := range []string{"letter.docx", "deck.pptx"} {
		path := filepath.Join(dir, name)
		if err := writeZip(path, blankDocx); err != nil {
			t.Fatal(err)
		}
		_, err := Printed{LibreOffice{}}.Pages(path)
		if err == nil || !strings.Contains(err.Error(), "made no PDF of "+path) || !strings.Contains(err.Error(), "docslice doctor") {
			t.Errorf("%s: %v", name, err)
		}
		_, _, sizeErr := Printed{LibreOffice{}}.Size(path, 1)
		_, wordsErr := Printed{LibreOffice{}}.Words(path, 1)
		_, picturesErr := Printed{LibreOffice{}}.Pictures(path, 1)
		for what, e := range map[string]error{"Size": sizeErr, "Words": wordsErr, "Pictures": picturesErr} {
			if e == nil || err == nil || e.Error() != err.Error() {
				t.Errorf("%s: %s says %v, Pages says %v", name, what, e, err)
			}
		}
	}
}

// soffice that hangs is stopped, and nothing of the trial is left.
func TestDrawsDocxStopsSofficeThatHangs(t *testing.T) {
	bin, tmp := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "soffice"), []byte("#!/bin/sh\nexec /bin/sleep 20\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("TMPDIR", tmp)
	was := trying
	trying = 200 * time.Millisecond
	defer func() { trying = was }()
	start := time.Now()
	if err := DrawsDocx(); err == nil || errors.Is(err, ErrNoWriter) || errors.Is(err, ErrNotTried) {
		t.Errorf("DrawsDocx = %v", err)
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("stopped after %v", took)
	}
	if left, _ := os.ReadDir(tmp); len(left) != 0 {
		t.Errorf("left %v", left)
	}
}

// soffice is given whole paths also when the temporary folder is a relative one.
func TestDrawsDocxWithARelativeTemporaryFolder(t *testing.T) {
	fakePrograms(t, map[string]string{"soffice": ""})
	t.Chdir(t.TempDir())
	if err := os.Mkdir("rel", 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", "rel")
	if err := DrawsDocx(); !errors.Is(err, ErrNoWriter) {
		t.Errorf("DrawsDocx = %v", err)
	}
	if a := argsOf(t, "soffice"); !strings.HasPrefix(a, "-env:UserInstallation=file:///") || !strings.Contains(a, "--outdir /") {
		t.Errorf("soffice was run with %q", a)
	}
	if left, _ := os.ReadDir("rel"); len(left) != 0 {
		t.Errorf("left %v", left)
	}
}

// A docx and a pptx alike but for the extension do not share what is made from them.
func TestADocxAndAPptxAreKeptApart(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	dir, at := t.TempDir(), time.Unix(1700000000, 0)
	var folders []string
	for _, name := range []string{"plan.docx", "plan.pptx"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
		folder, err := fileCache(path, "libreoffice")
		if err != nil {
			t.Fatal(err)
		}
		folders = append(folders, folder)
	}
	if folders[0] == folders[1] {
		t.Errorf("both in %s", folders[0])
	}
}

// A picture is cut at every edge of the page, and one that only touches an edge or lies past it is left out.
func TestHtmlPicturesAtTheEdges(t *testing.T) {
	for _, c := range []struct {
		name, image string
		want        []model.Box
	}{
		{"past the right and bottom edges", `top="80" left="90" width="50" height="50"`, []model.Box{pt(90, 80, 100, 100)}},
		{"past the left and top edges", `top="-10" left="-20" width="50" height="50"`, []model.Box{pt(0, 0, 30, 40)}},
		{"left of the page", `top="10" left="-60" width="50" height="50"`, nil},
		{"right of the page", `top="10" left="110" width="50" height="50"`, nil},
		{"above the page", `top="-60" left="10" width="50" height="50"`, nil},
		{"below the page", `top="110" left="10" width="50" height="50"`, nil},
		{"touching the left edge", `top="10" left="-50" width="50" height="50"`, nil},
		{"touching the right edge", `top="10" left="100" width="50" height="50"`, nil},
		{"touching the top edge", `top="-50" left="10" width="50" height="50"`, nil},
		{"touching the bottom edge", `top="100" left="10" width="50" height="50"`, nil},
	} {
		got, err := htmlPictures([]byte(`<pdf2xml><page number="1" top="0" left="0" height="100" width="100"><image `+c.image+`/></page></pdf2xml>`), 1, 100, 100)
		if err != nil || !near(got, c.want) {
			t.Errorf("%s: %+v, %v; want %+v", c.name, got, err, c.want)
		}
	}
}

// What pdftohtml writes is read past bytes that are not UTF-8 and a tag left open; what is cut short, or has no size
// or no number where one belongs, is an error and not a guess.
func TestHtmlPicturesOfOddOutput(t *testing.T) {
	const page, image = `<pdf2xml><page number="1" top="0" left="0" height="100" width="100">`, `<image top="10" left="10" width="20" height="20"/>`
	got, err := htmlPictures([]byte(page+"<text><b><i>\xff&nbsp;</b></text>"+image+`</page></pdf2xml>`), 1, 100, 100)
	if want := []model.Box{pt(10, 10, 30, 30)}; err != nil || !near(got, want) {
		t.Errorf("odd text: %+v, %v", got, err)
	}
	for name, data := range map[string]string{
		"cut short":          page + image + `<image top="1`,
		"a page of no width": `<pdf2xml><page number="1" top="0" left="0" height="100" width="0">` + image + `</page></pdf2xml>`,
		"no page number":     `<pdf2xml><page top="0" left="0" height="100" width="100">` + image + `</page></pdf2xml>`,
		"not a number":       page + `<image top="x" left="10" width="20" height="20"/></page></pdf2xml>`,
	} {
		if got, err := htmlPictures([]byte(data), 1, 100, 100); err == nil {
			t.Errorf("%s: %+v and no error", name, got)
		}
	}
}

// Signs of a symbol font are dropped from a word that holds text too, a word outside a line is passed over, and
// a word with an edge that is no number is an error.
func TestPdfWordsOfOddOutput(t *testing.T) {
	fakePrograms(t, map[string]string{"pdftotext": `<doc><page><word>out</word><line xMin="1" yMin="2" xMax="3" yMax="4">` +
		`<word xMin=" 1 " yMin="2" xMax="3" yMax="4">&#xF0B7;売上</word></line></page></doc>`})
	got, err := pdfWords("x.pdf", 1)
	if err != nil || len(got) != 1 || got[0].Text != "売上" || !near([]model.Box{got[0].Box}, []model.Box{pt(1, 2, 3, 4)}) {
		t.Errorf("pdfWords = %+v, %v", got, err)
	}
	fakePrograms(t, map[string]string{"pdftotext": `<doc><page><line xMin="1" yMin="2" xMax="3" yMax="4"><word xMin="x" yMin="2" xMax="3" yMax="4">a</word></line></page></doc>`})
	if got, err := pdfWords("x.pdf", 1); err == nil {
		t.Errorf("%+v and no error", got)
	}
}

// A picture's page is asked of pdfinfo and pdftohtml, and either failing is an error.
func TestPdfPicturesNeedsItsPrograms(t *testing.T) {
	pdf := filepath.Join(t.TempDir(), "x.pdf")
	fakePrograms(t, map[string]string{"pdfinfo": "Page    1 size:  200 x 200 pts\n"})
	if _, err := pdfPictures(pdf, 1); err == nil || !strings.HasPrefix(err.Error(), "pdftohtml ") {
		t.Errorf("without pdftohtml: %v", err)
	}
	fakePrograms(t, map[string]string{"pdftohtml": ""})
	if _, err := pdfPictures(pdf, 1); err == nil || !strings.HasPrefix(err.Error(), "pdfinfo ") {
		t.Errorf("without pdfinfo: %v", err)
	}
}

// Each part of the layout is read from the PDF of the file, on the page asked for; an extension in capitals is the
// same format.
func TestLibreOfficeReadsThePageAskedFor(t *testing.T) {
	fakePrograms(t, map[string]string{"pdftotext": "<doc></doc>", "pdftohtml": "", "pdfinfo": "Page    3 size:  200 x 100 pts\n"})
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	path := filepath.Join(t.TempDir(), "letter.DOCX")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	folder, err := fileCache(path, "libreoffice")
	if err != nil {
		t.Fatal(err)
	}
	pdf := filepath.Join(folder, "letter.pdf")
	if err := os.WriteFile(pdf, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if w, h, err := (Printed{LibreOffice{}}).Size(path, 3); w != 200 || h != 100 || err != nil {
		t.Errorf("Size = %v x %v, %v", w, h, err)
	}
	if _, err := (Printed{LibreOffice{}}).Words(path, 3); err != nil {
		t.Errorf("Words: %v", err)
	}
	if got, err := (Printed{LibreOffice{}}).Pictures(path, 3); err == nil { // the pdftohtml here writes no file
		t.Errorf("Pictures = %v and no error", got)
	}
	for program, want := range map[string]string{"pdfinfo": "-f 3 -l 3 " + pdf, "pdftotext": "-f 3 -l 3 " + pdf, "pdftohtml": "-f 3 -l 3 -zoom 3 " + pdf} {
		if a := argsOf(t, program); !strings.Contains(a, want) {
			t.Errorf("%s was run with %q, want %q in it", program, a, want)
		}
	}
}
