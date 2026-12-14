package steps

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/work"
)

// document writes a docx of the paragraphs, in letters of so many half points.
func document(t *testing.T, name string, size int, paragraphs ...string) string {
	t.Helper()
	const xml = `<?xml version="1.0" encoding="UTF-8"?>`
	var body strings.Builder
	for _, p := range paragraphs {
		fmt.Fprintf(&body, `<w:p><w:r><w:rPr><w:sz w:val="%d"/></w:rPr><w:t>%s</w:t></w:r></w:p>`, size, p)
	}
	path := filepath.Join(t.TempDir(), name)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z := zip.NewWriter(f)
	for part, text := range map[string]string{
		"[Content_Types].xml": xml + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`,
		"_rels/.rels": xml + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`,
		"word/document.xml": xml + `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` + body.String() +
			`<w:sectPr><w:pgSz w:w="11906" w:h="16838"/></w:sectPr></w:body></w:document>`,
	} {
		w, err := z.Create(part)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, text); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

// everyReading runs each step that only reads the file, by the drawer of the name.
func everyReading(file string, folder work.Folder, name string) map[string]func() error {
	return map[string]func() error{
		"pages":    func() error { _, _, err := Pages(file, name); return err },
		"look":     func() error { _, err := Look(file, 1, "A1", 12, name); return err },
		"find":     func() error { _, err := Find(file, 1, "x", 12, name); return err },
		"crop":     func() error { _, err := Crop(file, folder, 1, "A1", 12, name); return err },
		"document": func() error { _, err := MakeDocument(file, folder, "", name); return err },
	}
}

// A drawer that cannot lay a docx out is refused by its name, also when it is the one $DOCSLICE_DRAW says.
func TestADrawerThatLaysNothingOutIsNamed(t *testing.T) {
	nothingDraws(t)
	file := document(t, "doc.docx", 21, "x")
	const words = "the drawer 'own' does not lay a .docx out on pages"
	check := func(name string) {
		t.Helper()
		folder := builtFolder(t, "")
		for _, steps := range []map[string]func() error{everyStep(file, folder, name), everyReading(file, folder, name)} {
			for what, run := range steps {
				if err := run(); !errors.As(err, new(Refusal)) || !strings.Contains(err.Error(), words) {
					t.Errorf("%s by %q: %v; want %q", what, name, err, words)
				}
			}
		}
	}
	check("own")
	t.Setenv("DOCSLICE_DRAW", "own")
	check("")
	if _, err := ListPieces(file, builtFolder(t, "")); err == nil || !strings.Contains(err.Error(), words) {
		t.Errorf("arrange: %v; want %q", err, words)
	}
}

// Reading a file that has pages of its own needs none of the drawer's programs.
func TestReadingSlidesAndSheetsNeedsNoDrawer(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, file := range []string{"slides.pptx", "book.xlsx"} {
		steps := everyReading(testFile(t, file), work.Folder(t.TempDir()), "libreoffice")
		for _, what := range []string{"pages", "look", "find", "document"} {
			if err := steps[what](); err != nil {
				t.Errorf("%s of %s: %v", what, file, err)
			}
		}
	}
}

// A docx goes through the steps as a deck does. Its pages are the drawing's: once they move — here the cached PDF is
// replaced by one of smaller letters, which has fewer pages — the folder's pages are put together no more, as some
// would be left out unsaid. This draws with LibreOffice.
func TestADocxGoesRoundAndStopsWhenItsPagesMove(t *testing.T) {
	if testing.Short() {
		t.Skip("draws with LibreOffice")
	}
	if _, err := exec.LookPath("soffice"); err != nil {
		t.Skip("needs LibreOffice")
	}
	cache := t.TempDir()
	t.Setenv("DOCSLICE_CACHE", cache)
	var text []string
	for i := range 60 {
		text = append(text, fmt.Sprintf("Paragraph number %d", i+1))
	}
	file, smaller := document(t, "doc.docx", 28, text...), document(t, "smaller.docx", 12, text...)
	needDrawer(t, file)
	pages := func(file string) int {
		t.Helper()
		n, hidden, err := Pages(file, "")
		if err != nil || hidden != nil {
			t.Fatalf("Pages(%s) = %d, %v, %v", file, n, hidden, err)
		}
		return n
	}
	n := pages(file)
	if fewer := pages(smaller); fewer >= n {
		t.Fatalf("%d pages of small letters, %d of large ones", fewer, n)
	}
	folder := work.Folder(t.TempDir())
	if err := Grid(GridAsk{File: file, Work: folder, Cols: 12}, func(Chosen) {}, func(GridPage) {}); err != nil {
		t.Fatal(err)
	}
	for i := range n {
		if err := os.WriteFile(filepath.Join(folder.Page(i+1), work.AreasFile), []byte(`{"areas": [{"from": "A1", "to": "L17", "kind": "text", "label": "本文"}]}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := Build(BuildAsk{File: file, Work: folder}, func(Chosen) {}, func(BuiltPage) {}); err != nil {
		t.Fatal(err)
	}
	doc, err := MakeDocument(file, folder, "", "")
	if err != nil || doc.Pages != n || doc.Doubts != 0 || len(doc.NotBuilt) != 0 {
		t.Fatalf("document: %+v, %v", doc, err)
	}
	md, err := os.ReadFile(filepath.Join(string(folder), "document.md"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, line := range strings.Split(string(md), "\n") {
		if strings.HasPrefix(line, "Paragraph") {
			got = append(got, line)
		}
	}
	if strings.Join(got, "\n") != strings.Join(text, "\n") {
		t.Errorf("document.md holds %q", got)
	}
	t.Setenv("DOCSLICE_DRAW", "own") // the pages are put together by the drawer that drew them
	if listed, err := ListPieces(file, folder); err != nil || listed.Pieces != n {
		t.Errorf("arrange list: %+v, %v", listed, err)
	}
	if doc, err := MakeDocument(file, folder, "", ""); err != nil || doc.Pages != n {
		t.Errorf("document with another drawer named: %+v, %v", doc, err)
	}
	t.Setenv("DOCSLICE_DRAW", "")

	pdf := func(name string) string {
		t.Helper()
		found, err := filepath.Glob(filepath.Join(cache, name+".docx-*", name+".pdf"))
		if err != nil || len(found) != 1 {
			t.Fatalf("the PDF of %s: %v %v", name, found, err)
		}
		return found[0]
	}
	copyFile(t, pdf("smaller"), pdf("doc"))
	before := filesOf(t, string(folder))
	for what, run := range map[string]func() error{
		"build":    func() error { return Build(BuildAsk{File: file, Work: folder}, func(Chosen) {}, func(BuiltPage) {}) },
		"document": func() error { _, err := MakeDocument(file, folder, work.HiddenSkip, ""); return err },
		"list":     func() error { _, err := ListPieces(file, folder); return err },
		"apply":    func() error { _, err := Arrange(file, folder); return err },
	} {
		if err := run(); !errors.As(err, new(Refusal)) || !strings.Contains(err.Error(), "no longer fit the drawing") {
			t.Errorf("%s once the pages moved: %v", what, err)
		}
	}
	if after := filesOf(t, string(folder)); fmt.Sprint(after) != fmt.Sprint(before) {
		t.Errorf("the stops changed the work folder")
	}
}
