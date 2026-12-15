package draw

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/marromugi/docslice/internal/canvas"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/read"
)

// LibreOffice turns the file into a PDF once; pictures and text positions are read from that PDF with poppler.
// A document's pages are the pages it draws, so it is also the document's Layout.
type LibreOffice struct{}

var _ read.Layout = (*LibreOffice)(nil)

// NewLibreOffice returns the drawer, or an error naming the program it lacks.
func NewLibreOffice() (*LibreOffice, error) {
	for _, tool := range []string{"soffice", "pdftoppm", "pdftotext", "pdfinfo"} {
		if _, err := exec.LookPath(tool); err != nil {
			return nil, fmt.Errorf("the libreoffice drawer needs `%s` on PATH (LibreOffice and poppler)", tool)
		}
	}
	return &LibreOffice{}, nil
}

// pdf returns the file as a PDF, made once for the file as it is now.
func (LibreOffice) pdf(path string) (string, error) {
	if ext := strings.ToLower(filepath.Ext(path)); ext != ".pptx" && ext != ".docx" {
		return "", fmt.Errorf("the libreoffice drawer handles .pptx and .docx only: a sheet's pages in the PDF do not map to sheets")
	}
	cache, err := CacheDir()
	if err != nil {
		return "", err
	}
	folder, err := fileCache(path)
	if err != nil {
		return "", err
	}
	out := filepath.Join(folder, strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))+".pdf")
	if _, err := os.Stat(out); err != nil {
		abs, err := filepath.Abs(path)
		if err != nil {
			return "", err
		}
		if strings.ToLower(filepath.Ext(path)) == ".docx" {
			dir := filepath.Join(folder, "dates") // always the same: a FILENAME field can show it
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return "", err
			}
			defer os.RemoveAll(dir)
			copied := filepath.Join(dir, filepath.Base(path)) // of the same name, for the PDF's and for a FILENAME field
			if dated, err := withDatesKept(path, copied); err != nil {
				return "", err
			} else if dated {
				abs = copied
			}
		}
		if err := office(cache, "--convert-to", "pdf", "--outdir", folder, abs); err != nil {
			return "", err
		}
		if _, err := os.Stat(out); errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("soffice made no PDF of %s; `docslice doctor` says what can be drawn here", path)
		} else if err != nil {
			return "", err
		}
	}
	return out, nil
}

func (l LibreOffice) Picture(path string, number int) (*canvas.Canvas, error) {
	pdf, err := l.pdf(path)
	if err != nil {
		return nil, err
	}
	return pdfPicture(pdf, number, pageDPI)
}

func (l LibreOffice) TextLines(path string, number int) ([]TextLine, error) {
	pdf, err := l.pdf(path)
	if err != nil {
		return nil, err
	}
	return pdfTextLines(pdf, number)
}

// Mark is taken of the file, and of the size of each page and each word with where it is drawn. Not of the PDF's
// bytes: those change each time the PDF is made. The words change with the file and the fonts at hand, and, where a
// slide shows today's date or the time, with when the PDF is made.
func (l LibreOffice) Mark(path string) (Mark, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return Mark{}, err
	}
	pdf, err := l.pdf(path)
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
	return Mark{"libreoffice", "the file, or the pages and the words LibreOffice draws of it with the fonts at hand,", sum([]byte(sum(file) + sum(o[start:])))}, nil
}

// Undrawn is always 0: LibreOffice draws a slide's charts.
func (LibreOffice) Undrawn(string, int) (int, error) { return 0, nil }

// ChartPicture is always "": a slide is never a chart and nothing else.
func (LibreOffice) ChartPicture(string, int) (string, error) { return "", nil }

func (l LibreOffice) Pages(path string) (int, error) {
	pdf, err := l.pdf(path)
	if err != nil {
		return 0, err
	}
	return pdfPages(pdf)
}

func (l LibreOffice) Size(path string, number int) (w, h float64, err error) {
	pdf, err := l.pdf(path)
	if err != nil {
		return 0, 0, err
	}
	return pdfSize(pdf, number)
}

func (l LibreOffice) Words(path string, number int) ([]model.BoxText, error) {
	pdf, err := l.pdf(path)
	if err != nil {
		return nil, err
	}
	return pdfWords(pdf, number)
}

func (l LibreOffice) Pictures(path string, number int) ([]model.Box, error) {
	pdf, err := l.pdf(path)
	if err != nil {
		return nil, err
	}
	return pdfPictures(pdf, number)
}
