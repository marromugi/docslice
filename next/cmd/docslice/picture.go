package main

import (
	"bytes"
	"fmt"
	img "image"
	"image/draw"
	_ "image/jpeg"
	"image/png"
	"os"
	paths "path"
	"path/filepath"
	"strings"

	"github.com/marromugi/docslice/internal/document"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/ooxml"
)

// pictures writes each image pasted in the range looked at as a file of its own, and returns the lines that place them in a document.
// drawn cuts a picture out of the drawn page, for an image of a kind a viewer does not show.
func (v *view) pictures(file, dir string, drawn func(box model.Box, to string) error) ([]string, error) {
	z, err := ooxml.Open(file)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	parts := map[string]string{}
	for _, name := range z.Names() {
		if strings.Contains(name, "media/") {
			parts[paths.Base(name)] = name
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	var lines []string
	for i, s := range v.shapes {
		if s.Kind != model.KindPicture && s.Image == "" || !v.in(s.Box) || v.without[shapeID(i)] {
			continue
		}
		id, ext, note := v.id(i+1), imageExt(s), ""
		var data []byte
		switch part := parts[s.Image]; {
		case part == "":
		case s.Crop != nil:
			data = cut(z.Read(part), *s.Crop)
		case ext == strings.ToLower(paths.Ext(s.Image)):
			data = z.Read(part)
		}
		if data == nil {
			note = "（元の形式は表示できないので、描いたページから切り抜いた）"
		}
		to := filepath.Join(dir, id+ext)
		if data == nil {
			err = drawn(s.Box, to)
		} else {
			err = os.WriteFile(to, data, 0o644)
		}
		if err != nil {
			return nil, err
		}
		lines = append(lines, fmt.Sprintf("![](%s) <!-- from: %s -->\t%s %.0f×%.0f%s", filepath.ToSlash(filepath.Join(filepath.Base(dir), id+ext)), id, v.at(s.Box), s.Box.W, s.Box.H, note))
	}
	return lines, nil
}

// imageExt is the kind of file an image is written as: its own when a viewer shows it whole, or a PNG.
func imageExt(s model.Shape) string {
	switch ext := strings.ToLower(paths.Ext(s.Image)); ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".svg":
		if s.Crop == nil {
			return ext
		}
	}
	return ".png"
}

// cut is an image without what a picture cuts off it, or nil when it cannot be read.
func cut(data []byte, c model.Crop) []byte {
	all, _, err := img.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	b := all.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	kept := img.Rect(b.Min.X+int(c.Left*w), b.Min.Y+int(c.Top*h), b.Max.X-int(c.Right*w), b.Max.Y-int(c.Bottom*h)).Intersect(b)
	if kept.Empty() {
		return nil
	}
	out := img.NewRGBA(img.Rect(0, 0, kept.Dx(), kept.Dy()))
	draw.Draw(out, out.Bounds(), all, kept.Min, draw.Src)
	var buf bytes.Buffer
	if png.Encode(&buf, out) != nil {
		return nil
	}
	return buf.Bytes()
}

// unplaced lists the pasted images of a page that the document shows nowhere: no image in it is marked with the picture, or with a range that holds it.
func unplaced(text string, b book, pages []int) (out []string) {
	placed := map[string]bool{}
	var now []string
	for _, l := range strings.Split(text, "\n") {
		marks := now
		if all := document.From.FindAllStringSubmatch(l, -1); all != nil {
			marks = nil
			for _, m := range all {
				marks = append(marks, document.Split(m[2])...)
			}
			if strings.TrimSpace(document.Comment.ReplaceAllString(l, "")) == "" {
				now = marks
				continue
			}
		}
		if !image.MatchString(l) {
			continue
		}
		for _, m := range marks {
			v, shape, err := b.place(m)
			if err != nil || shape == 0 && v.box == nil {
				continue
			}
			for i, s := range v.shapes {
				if shape == i+1 || shape == 0 && v.in(s.Box) {
					placed[v.id(i+1)] = true
				}
			}
		}
	}
	for _, n := range pages {
		v := newView(b.page(n))
		for i, s := range v.shapes {
			if (s.Kind == model.KindPicture || s.Image != "") && !placed[v.id(i+1)] {
				out = append(out, fmt.Sprintf("%s（%s、%.0f×%.0f）", v.id(i+1), v.at(s.Box), s.Box.W, s.Box.H))
			}
		}
	}
	return out
}
