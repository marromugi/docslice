package draw

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/marromugi/docslice/internal/canvas"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/read"
)

// Printed has an office program turn the file into a PDF once; pictures and text positions are read from that PDF
// with poppler. A document's pages are the pages it draws, so it is also the document's Layout.
type Printed struct{ maker PDFMaker }

var _ read.Layout = (*Printed)(nil)

// pdf returns the file as a PDF, made once for the file as it is now.
func (p Printed) pdf(path string) (string, error) {
	if ext := strings.ToLower(filepath.Ext(path)); ext != ".pptx" && ext != ".docx" {
		return "", fmt.Errorf("the %s drawer handles .pptx and .docx only: a sheet's pages in the PDF do not map to sheets", p.maker.Name())
	}
	folder, err := fileCache(path, p.maker.Name())
	if err != nil {
		return "", err
	}
	out := filepath.Join(folder, strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))+".pdf")
	if _, err := os.Stat(out); err != nil {
		abs, err := filepath.Abs(path)
		if err != nil {
			return "", err
		}
		rewrite := withDatesKept
		if strings.ToLower(filepath.Ext(path)) == ".pptx" {
			rewrite = withEverySlideShown
		}
		dir := filepath.Join(folder, "dates") // always the same: a FILENAME field can show it
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
		defer os.RemoveAll(dir)
		copied := filepath.Join(dir, filepath.Base(path)) // of the same name, for the PDF's and for a FILENAME field
		if other, err := rewrite(path, copied); err != nil {
			return "", err
		} else if other {
			abs = copied
		}
		if err := p.maker.PDF(abs, out); errors.Is(err, ErrNoPDF) {
			return "", fmt.Errorf("%w of %s; `docslice doctor` says what can be drawn here", err, path)
		} else if err != nil {
			return "", err
		}
	}
	return out, nil
}

func (p Printed) Picture(path string, number int) (*canvas.Canvas, error) {
	pdf, err := p.pdf(path)
	if err != nil {
		return nil, err
	}
	return pdfPicture(pdf, number, pageDPI)
}

func (p Printed) TextLines(path string, number int) ([]TextLine, error) {
	pdf, err := p.pdf(path)
	if err != nil {
		return nil, err
	}
	return pdfTextLines(pdf, number)
}

// Mark is taken of the file, and of the size of each page and each word with where it is drawn. Not of the PDF's
// bytes: those change each time the PDF is made. The words change with the file and the fonts at hand, and, where a
// slide shows today's date or the time, with when the PDF is made.
func (p Printed) Mark(path string) (Mark, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return Mark{}, err
	}
	pdf, err := p.pdf(path)
	if err != nil {
		return Mark{}, err
	}
	o, err := run("pdftotext", "-bbox", pdf, "-")
	if err != nil {
		return Mark{}, err
	}
	start := bytes.Index(o, []byte("<doc>"))
	if start < 0 {
		return Mark{}, fmt.Errorf("pdftotext -bbox %s wrote no pages", pdf)
	}
	of := "the file, or the pages and the words " + p.maker.Product() + " draws of it with the fonts at hand,"
	return Mark{p.maker.Name(), of, sum([]byte(sum(file) + sum(o[start:])))}, nil
}

// Undrawn is always 0: the office program draws a slide's charts.
func (Printed) Undrawn(string, int) (int, error) { return 0, nil }

// ChartPicture is always "": a slide is never a chart and nothing else.
func (Printed) ChartPicture(string, int) (string, error) { return "", nil }

func (p Printed) Pages(path string) (int, error) {
	pdf, err := p.pdf(path)
	if err != nil {
		return 0, err
	}
	return pdfPages(pdf)
}

func (p Printed) Size(path string, number int) (w, h float64, err error) {
	pdf, err := p.pdf(path)
	if err != nil {
		return 0, 0, err
	}
	return pdfSize(pdf, number)
}

func (p Printed) Words(path string, number int) ([]model.BoxText, error) {
	pdf, err := p.pdf(path)
	if err != nil {
		return nil, err
	}
	return pdfWords(pdf, number)
}

func (p Printed) Pictures(path string, number int) ([]model.Box, error) {
	pdf, err := p.pdf(path)
	if err != nil {
		return nil, err
	}
	return pdfPictures(pdf, number)
}
