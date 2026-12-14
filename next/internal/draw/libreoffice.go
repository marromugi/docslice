package draw

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/marromugi/docslice/internal/canvas"
)

// LibreOffice turns the file into a PDF once; pictures and text positions are read from that PDF with poppler.
type LibreOffice struct{}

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
	if !strings.HasSuffix(strings.ToLower(path), ".pptx") {
		return "", fmt.Errorf("the libreoffice drawer handles .pptx only: a sheet's pages in the PDF do not map to sheets")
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
		if err := office(cache, "--convert-to", "pdf", "--outdir", folder, abs); err != nil {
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
// page shows today's date or the time, with when the PDF is made.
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
