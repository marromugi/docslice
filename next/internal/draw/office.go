package draw

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// An office program is asked for three things, each a role of its own: a program may play some and not the others.

// PDFMaker turns a .pptx or a .docx into a PDF.
type PDFMaker interface {
	// Name is the program's name as a drawer is asked for by: "libreoffice".
	Name() string
	// Product is the program's name as a person reads it: "LibreOffice".
	Product() string
	// PDF writes the PDF of the file at src, a whole path, to out. An error that wraps ErrNoPDF reads "<program> made
	// no PDF".
	PDF(src, out string) error
}

// ErrNoPDF is a program that ended well and made no PDF.
var ErrNoPDF = errors.New("made no PDF")

type ChartDrawer interface {
	// Name is the program's name, as PDFMaker's.
	Name() string
	// ChartPictures draws the workbook at book, in which each chart lies on a sheet of its own after the workbook's
	// own, and returns the files of the charts' pictures, written into the folder, in the order of those sheets. nil
	// when it made nothing of the workbook and may another time; a list that is not nil is kept, also an empty one, and
	// one not as long as the charts gives no chart a picture. The workbook is chartsAlone's, whose added parts are not
	// in its list of types.
	ChartPictures(book, folder string) ([]string, error)
}

// ChartPrinter is a ChartDrawer that draws a workbook's charts only by printing the workbook. The workbook it is
// given is chartsToPrint's: every part is in its list of types, and each chart's sheet prints on one page, where the
// mark frames the chart.
type ChartPrinter interface {
	ChartDrawer
	printsCharts()
}

type EMFDrawer interface {
	// Name is the program's name, as PDFMaker's.
	Name() string
	// EMFPictures returns {name: PNG file} for {name: the bytes of an EMF}, the files written into the folder at dpi
	// pixels to the inch. One it cannot draw is left out.
	EMFPictures(emfs map[string][]byte, folder string, dpi float64) (map[string]string, error)
}

// CacheDir returns the folder that keeps what was made from files: $DOCSLICE_CACHE, else the current folder's own in
// ~/.docslice/cache. Runs in two folders share neither a file's pictures nor LibreOffice's profile, which only one run
// can hold at a time.
func CacheDir() (string, error) {
	dir := os.Getenv("DOCSLICE_CACHE")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find where to keep the cache (give one with DOCSLICE_CACHE): %w", err)
		}
		here, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("find which folder's cache to use (give one with DOCSLICE_CACHE): %w", err)
		}
		dir = filepath.Join(home, ".docslice", "cache", fmt.Sprintf("%x", sha256.Sum256([]byte(here)))[:12])
	}
	return filepath.Abs(dir)
}

// drawing is raised when the same file comes to be drawn otherwise, so pictures kept by an earlier version are not used.
const drawing = 6

// fileCache returns a folder for what is made from the file as it is now with the office programs named, made if it
// is not there.
func fileCache(path, offices string) (string, error) {
	st, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	cache, err := CacheDir()
	if err != nil {
		return "", err
	}
	folder := filepath.Join(cache, fmt.Sprintf("%s-%d-%d-%d-%s", filepath.Base(path), st.ModTime().Unix(), st.Size(), drawing, offices))
	return folder, os.MkdirAll(folder, 0o755)
}
