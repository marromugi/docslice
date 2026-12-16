package main

import (
	"fmt"
	img "image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"strings"
)

// The largest picture a model is shown as it is; one past either is shrunk before it is seen.
const (
	seenSide = 2500
	seenArea = 3_500_000
	partTall = 2400 // of a document's picture, 1200 wide
)

func readPicture(path string) (*img.RGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	src, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	out := img.NewRGBA(img.Rect(0, 0, src.Bounds().Dx(), src.Bounds().Dy()))
	draw.Draw(out, out.Bounds(), src, src.Bounds().Min, draw.Src)
	return out, nil
}

func writePicture(path string, pic img.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, pic); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// shrunk is a picture no larger than a model is shown whole, each pixel the mean of those it stands for.
func shrunk(pic *img.RGBA) *img.RGBA {
	w, h := pic.Bounds().Dx(), pic.Bounds().Dy()
	by := min(1, seenSide/float64(max(w, h)), math.Sqrt(seenArea/float64(w*h)))
	if by == 1 {
		return pic
	}
	nw, nh := max(1, int(float64(w)*by)), max(1, int(float64(h)*by))
	out := img.NewRGBA(img.Rect(0, 0, nw, nh))
	for y := range nh {
		y0, y1 := y*h/nh, max(y*h/nh+1, (y+1)*h/nh)
		for x := range nw {
			x0, x1 := x*w/nw, max(x*w/nw+1, (x+1)*w/nw)
			var sum [3]int
			for yy := y0; yy < y1; yy++ {
				for xx := x0; xx < x1; xx++ {
					c := pic.RGBAAt(xx, yy)
					sum[0], sum[1], sum[2] = sum[0]+int(c.R), sum[1]+int(c.G), sum[2]+int(c.B)
				}
			}
			n := (y1 - y0) * (x1 - x0)
			out.SetRGBA(x, y, color.RGBA{uint8(sum[0] / n), uint8(sum[1] / n), uint8(sum[2] / n), 255})
		}
	}
	return out
}

// fit shrinks the picture in a file to what a model is shown whole.
func fit(path string) error {
	pic, err := readPicture(path)
	if err != nil {
		return err
	}
	if small := shrunk(pic); small != pic {
		return writePicture(path, small)
	}
	return nil
}

// parts cuts the tall picture of a document into ones that can be read, from the top, and returns their paths.
func parts(path string) ([]string, error) {
	pic, err := readPicture(path)
	if err != nil {
		return nil, err
	}
	w, h := pic.Bounds().Dx(), pic.Bounds().Dy()
	if h <= partTall {
		return []string{path}, fit(path)
	}
	var out []string
	for top := 0; top < h; {
		end := min(h, top+partTall)
		if end < h {
			end = quiet(pic, top+partTall*3/4, end)
		}
		name := fmt.Sprintf("%s_%d.png", strings.TrimSuffix(path, ".png"), len(out)+1)
		part := img.NewRGBA(img.Rect(0, 0, w, end-top))
		draw.Draw(part, part.Bounds(), pic, img.Pt(0, top), draw.Src)
		if err := writePicture(name, shrunk(part)); err != nil {
			return nil, err
		}
		out, top = append(out, name), end
	}
	return out, os.Remove(path)
}

// quiet is the lowest row from first to last that is one color across, so that no text is cut; last when there is none.
func quiet(pic *img.RGBA, first, last int) int {
	for y := last; y > first; y-- {
		one := pic.RGBAAt(0, y)
		x := 1
		for x < pic.Bounds().Dx() && pic.RGBAAt(x, y) == one {
			x++
		}
		if x == pic.Bounds().Dx() {
			return y
		}
	}
	return last
}
