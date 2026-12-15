package draw

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// drawnDeck writes a deck of this content whose PDF is in the cache.
func drawnDeck(t *testing.T, content string) string {
	t.Helper()
	deck := filepath.Join(t.TempDir(), "deck.pptx")
	if err := os.WriteFile(deck, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	folder, err := fileCache(deck, "libreoffice")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "deck.pdf"), []byte("a PDF"), 0o644); err != nil {
		t.Fatal(err)
	}
	return deck
}

// LibreOffice's mark is of the file, wherever it lies, and of the pages and words pdftotext reads: what it writes
// before them, such as when the PDF was made, is not the drawing.
func TestLibreOfficeMarkIsOfTheFileAndThePagesAndWords(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	const read = `<head><meta name="CreationDate" content="10:00"/></head>` +
		`<body><doc><page width="960" height="540"><word xMin="1" yMin="2" xMax="3" yMax="4">Ann</word></page></doc></body>`
	mark := func(content, was, now string) Mark {
		t.Helper()
		deck := drawnDeck(t, content)
		fakePrograms(t, map[string]string{"pdftotext": strings.Replace(read, was, now, 1)})
		m, err := Printed{LibreOffice{}}.Mark(deck)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	first := mark("a deck", "", "")
	if first.Drawer != "libreoffice" || first.Of == "" || len(first.Sum) != 64 {
		t.Errorf("mark = %+v", first)
	}
	if again := mark("a deck", "10:00", "11:00"); again != first {
		t.Errorf("the PDF of the file in another folder, made later: %+v, was %+v", again, first)
	}
	for what, change := range map[string][2]string{
		"another word": {"Ann", "Anne"}, "a word moved": {`xMin="1"`, `xMin="9"`}, "a page of another size": {`width="960"`, `width="720"`},
	} {
		if other := mark("a deck", change[0], change[1]); other.Sum == first.Sum {
			t.Errorf("%s gives the same mark", what)
		}
	}
	if moved := mark("a deck with a picture moved", "", ""); moved.Sum == first.Sum {
		t.Error("another file drawn with the same words gives the same mark")
	}
}

func TestLibreOfficeMarkFailsWithoutADrawing(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	deck := drawnDeck(t, "a deck")
	fakePrograms(t, map[string]string{"pdftotext": "no pages"})
	fails := func(what, path, words string) {
		t.Helper()
		if m, err := (Printed{LibreOffice{}}).Mark(path); err == nil || m != (Mark{}) || !strings.Contains(err.Error(), words) {
			t.Errorf("%s: %+v, %v; want %q", what, m, err, words)
		}
	}
	fails("a PDF with no pages", deck, "wrote no pages")
	fails("a file that is not there", filepath.Join(t.TempDir(), "none.pptx"), "none.pptx")
	book := filepath.Join(t.TempDir(), "book.xlsx")
	if err := os.WriteFile(book, []byte("a book"), 0o644); err != nil {
		t.Fatal(err)
	}
	fails("a file LibreOffice does not draw", book, "the libreoffice drawer handles")
	t.Setenv("PATH", t.TempDir())
	fails("pdftotext that does not run", deck, "pdftotext")
}

// The own drawer's mark is of the file, wherever it lies.
func TestOwnMarkIsOfTheFile(t *testing.T) {
	mark := func(data string) Mark {
		t.Helper()
		book := filepath.Join(t.TempDir(), "book.xlsx")
		if err := os.WriteFile(book, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
		m, err := (&Own{}).Mark(book)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	first := mark("a book")
	if first.Drawer != "own" || first.Of == "" || len(first.Sum) != 64 || first != mark("a book") {
		t.Errorf("mark of the same file = %+v", first)
	}
	if mark("another book").Sum == first.Sum {
		t.Error("another file gives the same mark")
	}
	if m, err := (&Own{}).Mark(filepath.Join(t.TempDir(), "none.xlsx")); err == nil || m != (Mark{}) {
		t.Errorf("a file that is not there: %+v, %v", m, err)
	}
}

// The own drawer's mark is also of who draws the charts and the EMF images: the same file drawn with another program,
// or with none, is another drawing, and the words say who draws them now.
func TestOwnMarkIsOfWhoDrawsChartsAndEMFImages(t *testing.T) {
	book := filepath.Join(t.TempDir(), "book.xlsx")
	if err := os.WriteFile(book, []byte("a book"), 0o644); err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for who, own := range map[string]*Own{
		"none, none":               {},
		"libreoffice, libreoffice": {chart: LibreOffice{}, emf: LibreOffice{}},
		"microsoft, libreoffice":   {chart: Microsoft{}, emf: LibreOffice{}},
		"microsoft, none":          {chart: Microsoft{}},
		"none, libreoffice":        {emf: LibreOffice{}},
	} {
		m, err := own.Mark(book)
		if err != nil {
			t.Fatal(err)
		}
		chart, emf, _ := strings.Cut(who, ", ")
		if want := "the file, or the programs that draw its charts (" + chart + ") and its EMF images (" + emf + "),"; m.Drawer != "own" || m.Of != want {
			t.Errorf("%s: the mark is by %q of %q, want %q", who, m.Drawer, m.Of, want)
		}
		if other, ok := seen[m.Sum]; ok {
			t.Errorf("%s gives the mark of %s", who, other)
		}
		seen[m.Sum] = who
	}
}
