// Package review keeps what a person and an agent say to each other of a document, in the document's work folder:
//
//	WORK/pages.json                 the file's pages, and where things lie on them
//	WORK/document.md               the pages' documents as one
//	WORK/pN/page.png                how page N looks
//	WORK/pN/document.md             what the agent wrote of it
//	WORK/pN/left                    there when the agent left the page out: nothing on it to write
//	WORK/pN/document.comments.json  what the person said of that; only the screen writes it
//	WORK/pN/document.questions.json what the agent asks the person; only the CLI writes it
//	WORK/pN/document.answers.json  what was done about each comment; only the CLI writes it
package review

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/sheetfacts"
	"github.com/marromugi/docslice/internal/slidefacts"
)

// Squares is how many squares a page that is no sheet is across, in the places the CLI names.
const Squares = 12

// Page is one page of the file: its size, and what a place on it is found with.
type Page struct {
	N      int          `json:"n"`
	Name   string       `json:"name,omitempty"` // a sheet's
	Hidden bool         `json:"hidden,omitempty"`
	Width  float64      `json:"width"`
	Height float64      `json:"height"`
	Shapes []model.Box  `json:"shapes,omitempty"` // shape k is numbered k+1
	Xs     []float64    `json:"xs,omitempty"`     // a sheet's columns and rows, each from one to the next
	Ys     []float64    `json:"ys,omitempty"`
	Merged []model.Span `json:"merged,omitempty"`
}

// Work is a work folder.
type Work string

// Dir is the folder of a page.
func (w Work) Dir(page int) string { return filepath.Join(string(w), fmt.Sprintf("p%d", page)) }

// Picture is the picture of a page.
func (w Work) Picture(page int) string { return filepath.Join(w.Dir(page), "page.png") }

// Document is what was written of a page.
func (w Work) Document(page int) string { return filepath.Join(w.Dir(page), "document.md") }

// Left is there when the page was left out of the document, for nothing on it is to be written.
func (w Work) Left(page int) string { return filepath.Join(w.Dir(page), "left") }

// Leave marks page n left out. A page with a document is not left out.
func (w Work) Leave(n int) error {
	pages, err := w.Pages()
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(pages, func(p Page) bool { return p.N == n }) {
		return fmt.Errorf("WORK にページ %d が無い", n)
	}
	if _, err := os.Stat(w.Document(n)); err == nil {
		return fmt.Errorf("ページ %d はもう書かれている: %s", n, w.Document(n))
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(w.Dir(n), 0o755); err != nil {
		return err
	}
	return os.WriteFile(w.Left(n), nil, 0o644)
}

// Whole is the documents of all pages as one.
func (w Work) Whole() string { return filepath.Join(string(w), "document.md") }

func (w Work) pages() string { return filepath.Join(string(w), "pages.json") }

// Keep writes the file's pages.
func (w Work) Keep(pages []Page) error { return keep(w.pages(), pages) }

// Pages reads the file's pages; none when the CLI has not opened the file into this folder.
func (w Work) Pages() ([]Page, error) {
	pages := []Page{}
	return pages, read(w.pages(), &pages)
}

// Spot is a place on a page's picture, in parts of its width and height.
type Spot struct {
	Page int     `json:"page"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	W    float64 `json:"w"`
	H    float64 `json:"h"`
}

var source = regexp.MustCompile(`^p(\d+)(?:s(\d+)|\s*([A-Za-z]{1,3}\d+\S*))$`) // p2s12, p2 B2:H9, p2B2

// SpotOf finds where a mark lies, and false for one that names a whole page or nothing.
func SpotOf(pages []Page, mark string) (Spot, bool) {
	m := source.FindStringSubmatch(mark)
	if m == nil {
		return Spot{}, false
	}
	n, _ := strconv.Atoi(m[1])
	if n < 1 || n > len(pages) || pages[n-1].Width <= 0 || pages[n-1].Height <= 0 {
		return Spot{}, false
	}
	p := pages[n-1]
	var box model.Box
	switch {
	case m[2] != "":
		k, _ := strconv.Atoi(m[2])
		if k < 1 || k > len(p.Shapes) {
			return Spot{}, false
		}
		box = p.Shapes[k-1]
	case len(p.Xs) > 1 && len(p.Ys) > 1:
		s, err := sheetfacts.CellRange(m[3])
		if err != nil {
			return Spot{}, false
		}
		for _, whole := range p.Merged {
			if s.Single() && whole.First() == s.First() {
				s = whole
			}
		}
		box = (&model.Cells{Xs: p.Xs, Ys: p.Ys}).Box(s)
	default:
		var err error
		if box, err = slidefacts.Range(&model.Page{Width: p.Width, Height: p.Height}, m[3], Squares); err != nil {
			return Spot{}, false
		}
	}
	return Spot{n, box.X / p.Width, box.Y / p.Height, box.W / p.Width, box.H / p.Height}, true
}

// read fills v from a file of JSON, and leaves it as it is when there is none.
func read(path string, v any) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// keep writes v so that another program never reads half of it.
func keep(path string, v any) error {
	data, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	return put(path, append(data, '\n'))
}

// put writes a file whole or not at all.
func put(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".half-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(f.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// SourceRecord is where the file the folder was opened from is recorded.
func (w Work) SourceRecord() string { return filepath.Join(string(w), "source.json") }

// KeepSource records the file whose pages are in this folder.
func (w Work) KeepSource(file string) error { return keep(w.SourceRecord(), file) }

// Source is that file, and "" when none is recorded.
func (w Work) Source() (string, error) {
	file := ""
	return file, read(w.SourceRecord(), &file)
}
