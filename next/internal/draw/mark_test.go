package draw

import (
	"os"
	"path/filepath"
	"testing"
)

// LibreOffice's mark is of the file and of the pages and words pdftotext reads: what it writes before them, such as
// when the PDF was made, is not the drawing.
func TestLibreOfficeMarkIsOfTheFileAndThePagesAndWords(t *testing.T) {
	t.Setenv("DOCSLICE_CACHE", t.TempDir())
	deck := filepath.Join(t.TempDir(), "deck.pptx")
	if err := os.WriteFile(deck, []byte("a deck"), 0o644); err != nil {
		t.Fatal(err)
	}
	folder, err := fileCache(deck)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "deck.pdf"), []byte("a PDF"), 0o644); err != nil {
		t.Fatal(err)
	}
	mark := func(made, word string) Mark {
		t.Helper()
		fakePrograms(t, map[string]string{"pdftotext": `<head><meta name="CreationDate" content="` + made + `"/></head>` +
			`<body><doc><page width="960" height="540"><word xMin="1" yMin="2" xMax="3" yMax="4">` + word + `</word></page></doc></body>`})
		m, err := LibreOffice{}.Mark(deck)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	first := mark("2026-12-14T10:00:00", "Ann")
	if first.Drawer != "libreoffice" || first.Sum == "" {
		t.Errorf("mark = %+v", first)
	}
	if again := mark("2026-12-14T11:00:00", "Ann"); again != first {
		t.Errorf("the PDF made again with the same words: %+v, was %+v", again, first)
	}
	if other := mark("2026-12-14T10:00:00", "Anne"); other.Sum == first.Sum {
		t.Error("other words drawn give the same mark")
	}
	if err := os.WriteFile(deck, []byte("a deck with a picture moved"), 0o644); err != nil {
		t.Fatal(err)
	}
	folder, err = fileCache(deck)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "deck.pdf"), []byte("a PDF"), 0o644); err != nil {
		t.Fatal(err)
	}
	if moved := mark("2026-12-14T10:00:00", "Ann"); moved.Sum == first.Sum {
		t.Error("another file drawn with the same words gives the same mark")
	}
	fakePrograms(t, map[string]string{"pdftotext": "no pages"})
	if _, err := (LibreOffice{}).Mark(deck); err == nil {
		t.Error("a mark of pdftotext's output without pages")
	}
}

// The own drawer's mark is of the file.
func TestOwnMarkIsOfTheFile(t *testing.T) {
	book := filepath.Join(t.TempDir(), "book.xlsx")
	mark := func(data string) Mark {
		t.Helper()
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
	if first.Drawer != "own" || first != mark("a book") {
		t.Errorf("mark of the same file = %+v", first)
	}
	if mark("another book").Sum == first.Sum {
		t.Error("another file gives the same mark")
	}
}
