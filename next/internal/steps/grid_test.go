package steps

import (
	"archive/zip"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/work"
)

// wideBook is the reader's test workbook with a sheet first whose cells reach the last column, as wide as no
// browser prints, then the sheet Data and the chart sheet.
func wideBook(t *testing.T) string {
	t.Helper()
	replace := map[string]string{
		"xl/workbook.xml": `<?xml version="1.0" encoding="UTF-8"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><workbookPr/><sheets><sheet name="Wide" sheetId="2" r:id="rId2"/><sheet name="Data" sheetId="1" r:id="rId1"/><sheet name="Chart1" sheetId="3" r:id="rId3"/></sheets></workbook>`,
		"xl/worksheets/sheet2.xml": `<?xml version="1.0" encoding="UTF-8"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetFormatPr defaultRowHeight="15"/>
<cols><col min="1" max="16384" width="10" style="5"/></cols>
<sheetData><row r="1" spans="1:16384"><c r="A1"><v>1</v></c><c r="XFB1" s="2"/></row></sheetData></worksheet>`,
	}
	root := filepath.Join("..", "read", "testdata", "book")
	out := filepath.Join(t.TempDir(), "wide.xlsx")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if text, ok := replace[filepath.ToSlash(rel)]; ok {
			data = []byte(text)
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
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return out
}

// A sheet the browser cannot print is told as not drawn, and the sheets after it are drawn.
func TestGridGoesOnPastASheetItCannotDraw(t *testing.T) {
	if testing.Short() {
		t.Skip("runs a browser")
	}
	file := wideBook(t)
	needDrawer(t, file)
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	dir := t.TempDir()
	var made []GridPage
	err := Grid(GridAsk{File: file, Work: work.Folder(dir), Cols: 12}, func(Chosen) {}, func(p GridPage) { made = append(made, p) })
	if err != nil {
		t.Fatal(err)
	}
	if len(made) != 3 {
		t.Fatalf("made %d pages, want 3: %+v", len(made), made)
	}
	if wide := made[0]; wide.Name != "Wide" || !strings.HasPrefix(wide.NotDrawn, "sheet 1 could not be drawn") || len(wide.Files) != 0 {
		t.Errorf("the wide sheet: %+v; want not drawn, nothing kept", wide)
	}
	data := made[1]
	if data.Name != "Data" || data.NotDrawn != "" || !slices.Equal(data.Files, []string{"grid.png", "facts.md"}) {
		t.Errorf("the sheet after it: %+v; want grid.png and facts.md", data)
	}
	for _, name := range data.Files {
		if _, err := os.Stat(filepath.Join(dir, "p2", name)); err != nil {
			t.Error(err)
		}
	}
	if !made[2].ChartOnly {
		t.Errorf("the chart sheet: %+v", made[2])
	}
}
