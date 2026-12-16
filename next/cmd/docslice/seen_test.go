package main

import (
	img "image"
	"image/color"
	"path/filepath"
	"testing"
)

func blank(w, h int) *img.RGBA {
	pic := img.NewRGBA(img.Rect(0, 0, w, h))
	for i := range pic.Pix {
		pic.Pix[i] = 255
	}
	return pic
}

func TestAPictureIsNoLargerThanAModelIsShown(t *testing.T) {
	for _, size := range [][2]int{{1782, 2328}, {4479, 1069}, {1000, 800}, {9000, 3}} {
		b := shrunk(blank(size[0], size[1])).Bounds()
		if b.Dx() > seenSide || b.Dy() > seenSide || b.Dx()*b.Dy() > seenArea || b.Dy() < 1 {
			t.Errorf("%v became %v", size, b)
		}
		if size[0] == 1000 && b.Dx() != 1000 {
			t.Errorf("a small picture became %v", b)
		}
	}
}

func TestATallPictureIsCutBetweenTexts(t *testing.T) {
	pic := blank(1200, 5000)
	for y := 2350; y < 2450; y++ { // a text where the cut would fall
		pic.SetRGBA(600, y, color.RGBA{0, 0, 0, 255})
	}
	path := filepath.Join(t.TempDir(), "page.png")
	if err := writePicture(path, pic); err != nil {
		t.Fatal(err)
	}
	names, err := parts(path)
	if err != nil {
		t.Fatal(err)
	}
	all := 0
	for i, name := range names {
		p, err := readPicture(name)
		if err != nil {
			t.Fatal(err)
		}
		all += p.Bounds().Dy()
		if i == 0 && p.Bounds().Dy() > 2350 {
			t.Errorf("the first part is %d tall and cuts the text", p.Bounds().Dy())
		}
	}
	if all != 5000 || len(names) != 3 {
		t.Errorf("%d parts, %d tall in all", len(names), all)
	}
}
