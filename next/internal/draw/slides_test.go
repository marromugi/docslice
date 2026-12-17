package draw

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestAHiddenSlideIsShownInTheCopyThatIsDrawn(t *testing.T) {
	dir := t.TempDir()
	write := func(name, root string) string {
		path := filepath.Join(dir, name)
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		z := zip.NewWriter(f)
		w, err := z.Create("ppt/slides/slide1.xml")
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(`<?xml version="1.0"?><p:sld xmlns:p="x"` + root + `><p:t show="0"/></p:sld>`))
		if err := z.Close(); err != nil {
			t.Fatal(err)
		}
		return path
	}
	copied := filepath.Join(dir, "copied.pptx")
	if other, err := withEverySlideShown(write("open.pptx", ` show="1"`), copied); other || err != nil {
		t.Errorf("a deck with nothing hidden: %v, %v; want no copy", other, err)
	}
	if other, err := withEverySlideShown(write("hidden.pptx", ` show="0"`), copied); !other || err != nil {
		t.Fatalf("a deck with a hidden slide: %v, %v; want a copy", other, err)
	}
	z, err := zip.OpenReader(copied)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	got, err := readPart(z.File[0])
	if want := `<?xml version="1.0"?><p:sld xmlns:p="x"><p:t show="0"/></p:sld>`; string(got) != want || err != nil {
		t.Errorf("%s, %v; want %s", got, err, want)
	}
}
