package main

import (
	"archive/zip"
	"bytes"
	img "image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/document"
	"github.com/marromugi/docslice/internal/model"
)

func TestAMarkWithNoPageIsOnThePageBefore(t *testing.T) {
	for marks, want := range map[string][]string{
		"p7 O11, S9": {"p7 O11", "p7 S9"}, "p3s39, s26, p4 A1:B2, C3": {"p3s39", "p3s26", "p4 A1:B2", "p4 C3"}, "S9": {"S9"}, "p7, 題名": {"p7", "題名"},
	} {
		if got := document.Split(marks); !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", marks, got, want)
		}
	}
}

func picturesPage() *model.Page {
	return &model.Page{Number: 3, Width: 960, Height: 540, Shapes: []model.Shape{
		{ID: "a", Kind: model.KindPicture, Image: "image1.png", Box: model.Box{X: 10, Y: 10, W: 100, H: 100}},
		{ID: "b", Kind: model.KindPicture, Image: "image1.png", Crop: &model.Crop{Left: 0.5, Bottom: 0.25}, Box: model.Box{X: 10, Y: 300, W: 100, H: 100}},
		{ID: "c", Kind: model.KindPicture, Image: "image2.emf", Box: model.Box{X: 500, Y: 300, W: 100, H: 100}},
	}}
}

func TestPastedImagesAreWrittenAsTheFileHoldsThem(t *testing.T) {
	var held bytes.Buffer
	if err := png.Encode(&held, img.NewRGBA(img.Rect(0, 0, 40, 20))); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "a.pptx")
	out, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(out)
	for name, data := range map[string][]byte{"ppt/media/image1.png": held.Bytes(), "ppt/media/image2.emf": []byte("emf")} {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write(data)
	}
	z.Close()
	out.Close()
	drawn := 0
	lines, err := newView(picturesPage()).pictures(file, filepath.Join(dir, "images"), func(model.Box, string) error { drawn++; return nil })
	if err != nil || len(lines) != 3 || drawn != 1 || !strings.HasPrefix(lines[0], "![](images/p3s1.png) <!-- from: p3s1 -->") {
		t.Fatalf("%v, drawn %d, %q", err, drawn, lines)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "images/p3s1.png")); !bytes.Equal(got, held.Bytes()) {
		t.Error("the image is not as the file holds it")
	}
	got, _ := os.ReadFile(filepath.Join(dir, "images/p3s2.png"))
	if size, err := png.DecodeConfig(bytes.NewReader(got)); err != nil || size.Width != 20 || size.Height != 15 {
		t.Errorf("cropped to %d×%d, %v", size.Width, size.Height, err)
	}
}

func TestUnplacedImages(t *testing.T) {
	b := book{3, func(int) *model.Page { return picturesPage() }}
	for text, want := range map[string]int{
		"":                                     3,
		"![](images/p3.png) <!-- from: p3 -->": 3, // the whole page stands for no image
		"![](a.png) <!-- from: p3s1 -->":       2,
		"<!-- from: p3s1, s2 -->\n![](a.png)":  1,
		"<!-- from: p3s1 -->\n文":               3,
	} {
		if got := unplaced(text, b, []int{3}); len(got) != want {
			t.Errorf("%q: %q, want %d", text, got, want)
		}
	}
}
