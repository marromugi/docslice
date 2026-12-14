package steps

import (
	"archive/zip"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/work"
)

// openable writes slides.pptx as LibreOffice opens it, with the package parts the test file leaves out, under the
// name given; replace swaps text in its first slide.
func openable(t *testing.T, name string, replace map[string]string) string {
	t.Helper()
	in, err := zip.OpenReader(testFile(t, "slides.pptx"))
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	path := filepath.Join(t.TempDir(), name)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z := zip.NewWriter(f)
	put := func(part, text string) {
		w, err := z.Create(part)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, text); err != nil {
			t.Fatal(err)
		}
	}
	const xml = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`
	const pml = "application/vnd.openxmlformats-officedocument.presentationml."
	put("[Content_Types].xml", xml+`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">`+
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>`+
		`<Default Extension="xml" ContentType="application/xml"/><Default Extension="png" ContentType="image/png"/>`+
		`<Override PartName="/ppt/presentation.xml" ContentType="`+pml+`presentation.main+xml"/>`+
		`<Override PartName="/ppt/slides/slide1.xml" ContentType="`+pml+`slide+xml"/>`+
		`<Override PartName="/ppt/slides/slide2.xml" ContentType="`+pml+`slide+xml"/>`+
		`<Override PartName="/ppt/slideLayouts/slideLayout1.xml" ContentType="`+pml+`slideLayout+xml"/>`+
		`<Override PartName="/ppt/slideMasters/slideMaster1.xml" ContentType="`+pml+`slideMaster+xml"/></Types>`)
	put("_rels/.rels", xml+`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`+
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="ppt/presentation.xml"/></Relationships>`)
	for _, part := range in.File {
		r, err := part.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		if part.Name == "ppt/slides/slide1.xml" {
			for was, now := range replace {
				text = strings.ReplaceAll(text, was, now)
			}
		}
		put(part.Name, text)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

// cachedPDF returns the PDF LibreOffice made of the file in the cache.
func cachedPDF(t *testing.T, cache, name string) string {
	t.Helper()
	found, err := filepath.Glob(filepath.Join(cache, name+"-*", name+".pdf"))
	if err != nil || len(found) != 1 {
		t.Fatalf("the PDF of %s in the cache: %v %v", name, found, err)
	}
	return found[0]
}

// filesOf returns each file under dir with its content.
func filesOf(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		files[path] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	data, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// grid refused for its pages keeps no mark: the folder has no pages of any drawing.
func TestGridRefusedKeepsNoMark(t *testing.T) {
	t.Setenv("DOCSLICE_DRAW", "")
	file := testFile(t, "book.xlsx")
	needDrawer(t, file)
	folder := work.Folder(t.TempDir())
	if err := Grid(GridAsk{File: file, Work: folder, Pages: "99"}, func(Chosen) {}, func(GridPage) {}); err == nil {
		t.Fatal("grid of a page the book does not have")
	}
	if _, kept, err := folder.DrawnSaid(); kept || err != nil {
		t.Errorf("a refused grid kept a mark: %v", err)
	}
}

// A work folder keeps the drawing its pages were made from. Once the drawing differs — here the cached PDF is
// replaced by the drawing of a deck whose words differ — build, answer, answer --from, and grid into the folder stop
// before changing it, and say to start again from grid. The PDF made again of the same file is the same drawing.
// This draws with LibreOffice.
func TestBuildStopsWhenTheDrawingChanged(t *testing.T) {
	if testing.Short() {
		t.Skip("draws with LibreOffice")
	}
	if _, err := exec.LookPath("soffice"); err != nil {
		t.Skip("needs LibreOffice")
	}
	cache := t.TempDir()
	t.Setenv("DOCSLICE_CACHE", cache)
	file := openable(t, "deck.pptx", nil)
	needDrawer(t, file)
	folder := work.Folder(t.TempDir())
	if err := Grid(GridAsk{File: file, Work: folder, Pages: "1", Cols: 12, Draw: "libreoffice"}, func(Chosen) {}, func(GridPage) {}); err != nil {
		t.Fatal(err)
	}
	if _, kept, err := folder.DrawnSaid(); !kept || err != nil {
		t.Fatalf("grid kept no mark of the drawing: %v", err)
	}
	areas := `{"areas": [{"from": "A1", "to": "L2", "kind": "title", "label": "見出し"}, {"from": "A3", "to": "L8", "kind": "text", "label": "本文"}]}`
	if err := os.WriteFile(filepath.Join(folder.Page(1), work.AreasFile), []byte(areas), 0o644); err != nil {
		t.Fatal(err)
	}
	build := func() error {
		return Build(BuildAsk{File: file, Work: folder, Pages: "1", Draw: "libreoffice"}, func(Chosen) {}, func(BuiltPage) {})
	}
	if err := build(); err != nil {
		t.Fatalf("build on the drawing grid made: %v", err)
	}

	if err := os.RemoveAll(filepath.Dir(cachedPDF(t, cache, "deck"))); err != nil {
		t.Fatal(err)
	}
	if err := build(); err != nil {
		t.Errorf("build once the PDF is made again of the same file: %v", err)
	}

	other := openable(t, "other.pptx", map[string]string{"<a:t>Ann</a:t>": "<a:t>Ann Lee</a:t>"})
	if err := Grid(GridAsk{File: other, Work: work.Folder(t.TempDir()), Pages: "1", Cols: 12, Draw: "libreoffice"}, func(Chosen) {}, func(GridPage) {}); err != nil {
		t.Fatal(err)
	}
	copyFile(t, cachedPDF(t, cache, "other"), cachedPDF(t, cache, "deck"))
	stopped := func(what string, err error) {
		t.Helper()
		var refused Refusal
		if !errors.As(err, &refused) || !strings.Contains(err.Error(), "no longer fit the drawing: the file, or the pages and the words LibreOffice draws of it with the fonts at hand, changed since they were drawn by libreoffice") ||
			!strings.HasSuffix(err.Error(), "Start again from grid, in a new work folder") {
			t.Errorf("%s on a drawing changed under the folder: %v", what, err)
		}
	}
	before := filesOf(t, string(folder))
	stopped("build", build())
	_, err := Answer(AnswerAsk{File: file, Work: folder, Page: 1, Doubt: "d1", Choice: "1", Draw: "libreoffice"})
	stopped("answer", err)
	replies := `[{"page": 1, "id": "d1", "said": "a note"}, {"page": 1, "area": 2, "said": "on a flow"}]`
	_, err = TakeReplies(file, folder, "libreoffice", []byte(replies))
	stopped("answer --from", err)
	stopped("grid", Grid(GridAsk{File: file, Work: folder, Pages: "1", Cols: 12, Draw: "libreoffice"}, func(Chosen) {}, func(GridPage) {}))
	if after := filesOf(t, string(folder)); !reflect.DeepEqual(after, before) {
		t.Errorf("the stops changed the work folder: %v, was %v", after, before)
	}

	t.Setenv("DOCSLICE_DRAW", "own")
	if err := Build(BuildAsk{File: file, Work: folder, Pages: "1"}, func(Chosen) {}, func(BuiltPage) {}); err == nil ||
		!strings.Contains(err.Error(), "were drawn by libreoffice and are now drawn by own") {
		t.Errorf("build by another drawer: %v", err)
	}
	t.Setenv("DOCSLICE_DRAW", "")

	if err := os.Remove(filepath.Join(string(folder), work.DrawingFile)); err != nil {
		t.Fatal(err)
	}
	if err := build(); err != nil {
		t.Errorf("build on a folder made before marks were kept: %v", err)
	}
}

// A file docslice does not read is refused in the reader's words, not the drawer's.
func TestAFileOfAnotherFormatIsRefusedByTheReader(t *testing.T) {
	file := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(file, []byte("notes"), 0o644); err != nil {
		t.Fatal(err)
	}
	folder := work.Folder(t.TempDir())
	for what, err := range map[string]error{
		"grid":  Grid(GridAsk{File: file, Work: folder}, func(Chosen) {}, func(GridPage) {}),
		"build": Build(BuildAsk{File: file, Work: folder}, func(Chosen) {}, func(BuiltPage) {}),
	} {
		if err == nil || !strings.Contains(err.Error(), ".pptx, .xlsx, .xlsm") {
			t.Errorf("%s of a text file: %v", what, err)
		}
	}
}
