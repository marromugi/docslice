// Package work reads a document's WORK folder as the docslice CLI leaves it: its page folders, what build made of a
// page, the page's picture and the pictures page.md links to; and writes into it the replies sent from the screen and
// the page.md edited there. Every file is opened through an os.Root at the folder, so nothing outside it is read or
// written.
package work

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The files of a page's folder the app reads, as the CLI names them (next/internal/work).
const (
	ReportFile  = "doubts.json"
	PageFile    = "page.md"
	PagePicture = "page.png"
	// PageMarkFile holds the PageMark of the page.md build last wrote; empty while build writes page.md.
	PageMarkFile = "page.md.sha256"
)

// ErrNoPage is returned for a page WORK has no folder for.
var ErrNoPage = errors.New("no such page")

// ErrMalformed is returned for a doubts.json or check.json that is not as the CLI writes it. It is so for a moment while
// the CLI writes the file again.
var ErrMalformed = errors.New("the file is not as the CLI writes it")

// ErrNoPicture is returned for a page whose folder has no page.png.
var ErrNoPicture = errors.New("the page has no picture")

// ErrNoImage is returned for a name that is not a picture file in the page's folder.
var ErrNoImage = errors.New("the page's folder has no such picture")

// imageKinds are the picture files build writes beside page.md, by their extension: area_N.png, flow_N.svg, chart.png.
var imageKinds = []string{".png", ".svg"}

// Folder is an open WORK folder.
type Folder struct {
	root *os.Root
}

// Open opens the WORK folder at dir.
func Open(dir string) (*Folder, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open the WORK folder %s: %w", dir, err)
	}
	return &Folder{root: root}, nil
}

// Close closes the folder.
func (f *Folder) Close() error {
	return f.root.Close()
}

// pageDir names page n's folder. n is a number, so the name holds no separator or dot segment.
func pageDir(n int) string {
	return "p" + strconv.Itoa(n)
}

var pageName = regexp.MustCompile(`^p([1-9][0-9]*)$`)

// A Page is what WORK holds of one page folder.
type Page struct {
	N          int
	Built      bool // doubts.json is there
	Unreadable bool // doubts.json is there but ErrMalformed; ChartOnly is then unknown
	ChartOnly  bool // build found a sheet that is a chart and nothing else
}

// Pages lists the page folders, in page order.
func (f *Folder) Pages() ([]Page, error) {
	entries, err := fs.ReadDir(f.root.FS(), ".")
	if err != nil {
		return nil, fmt.Errorf("list the WORK folder %s: %w", f.root.Name(), err)
	}
	pages := []Page{}
	for _, e := range entries {
		m := pageName.FindStringSubmatch(e.Name())
		if m == nil {
			continue
		}
		n, err := strconv.Atoi(m[1])
		if err != nil { // too large for an int: no page of the CLI's
			continue
		}
		switch err := f.hasPage(n); {
		case errors.Is(err, ErrNoPage):
			continue
		case err != nil:
			return nil, err
		}
		p := Page{N: n}
		switch r, err := f.report(n); {
		case errors.Is(err, ErrMalformed):
			p.Built, p.Unreadable = true, true
		case err != nil:
			return nil, err
		case r != nil:
			p.Built, p.ChartOnly = true, r.ChartOnly
		}
		pages = append(pages, p)
	}
	slices.SortFunc(pages, func(a, b Page) int { return a.N - b.N })
	return pages, nil
}

// A Report is what build made of a page, as far as the app tells it.
type Report struct {
	ChartOnly bool // build found a sheet that is a chart and nothing else
}

// A PageRead is what WORK holds of one page.
type PageRead struct {
	// Report is nil when the page is not built.
	Report *Report
	// Markdown is page.md; nil when it is not there.
	Markdown *string
	// HandEdited says page.md is not the one build last wrote. A page built before build kept a mark never is.
	HandEdited bool
	// Check is what `docslice check` last found of page.md; nil when it was not run since build wrote the page.
	Check *Check
	// Picture says page.png is there.
	Picture bool
}

// hasPage returns nil when WORK has a folder for page n, and ErrNoPage when it has not. A link to a folder inside WORK
// counts as a folder; one that leads outside is an error.
func (f *Folder) hasPage(n int) error {
	if n < 1 {
		return ErrNoPage
	}
	info, err := f.root.Stat(pageDir(n))
	if errors.Is(err, fs.ErrNotExist) || err == nil && !info.IsDir() {
		return ErrNoPage
	}
	if err != nil {
		return fmt.Errorf("look up page %d in %s: %w", n, f.root.Name(), err)
	}
	return nil
}

// Page reads page n, or returns ErrNoPage. A doubts.json build is writing at that moment gives ErrMalformed.
func (f *Folder) Page(n int) (PageRead, error) {
	if err := f.hasPage(n); err != nil {
		return PageRead{}, err
	}
	r, err := f.report(n)
	if err != nil {
		return PageRead{}, err
	}
	out := PageRead{Report: r}
	md, err := fs.ReadFile(f.root.FS(), pageDir(n)+"/"+PageFile)
	switch {
	case err == nil:
		s := string(md)
		out.Markdown = &s
		mark, err := f.pageMark(n)
		if err != nil {
			return PageRead{}, err
		}
		out.HandEdited = mark != "" && mark != PageMark(s)
		if out.Check, err = f.check(n, s); err != nil {
			return PageRead{}, err
		}
	case !errors.Is(err, fs.ErrNotExist):
		return PageRead{}, fmt.Errorf("read page %d's %s in %s: %w", n, PageFile, f.root.Name(), err)
	}
	switch info, err := f.root.Stat(pageDir(n) + "/" + PagePicture); {
	case err == nil:
		out.Picture = info.Mode().IsRegular()
	case !errors.Is(err, fs.ErrNotExist):
		return PageRead{}, fmt.Errorf("look up page %d's %s in %s: %w", n, PagePicture, f.root.Name(), err)
	}
	return out, nil
}

// Picture opens page n's page.png. It returns ErrNoPage when WORK has no folder for the page, and ErrNoPicture when
// the folder has no page.png.
func (f *Folder) Picture(n int) (*os.File, error) {
	if err := f.hasPage(n); err != nil {
		return nil, err
	}
	file, err := f.root.Open(pageDir(n) + "/" + PagePicture)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNoPicture
	}
	if err != nil {
		return nil, fmt.Errorf("open page %d's %s in %s: %w", n, PagePicture, f.root.Name(), err)
	}
	if info, err := file.Stat(); err != nil || !info.Mode().IsRegular() {
		file.Close()
		if err != nil {
			return nil, fmt.Errorf("look up page %d's %s in %s: %w", n, PagePicture, f.root.Name(), err)
		}
		return nil, ErrNoPicture
	}
	return file, nil
}

// Image opens a picture file directly in page n's folder, such as an area's area_2.png that page.md links to. The
// name is a file name, without a folder, and the file is a file of its own there, not a link. It returns ErrNoPage when WORK has no folder for the page, and ErrNoImage
// when the name is not a picture there.
func (f *Folder) Image(n int, name string) (*os.File, error) {
	if err := f.hasPage(n); err != nil {
		return nil, err
	}
	// a name the file system can't hold is one no file there has
	if name == "" || len(name) > 255 || strings.ContainsRune(name, 0) || name[0] == '.' || path.Base(name) != name || !slices.Contains(imageKinds, strings.ToLower(path.Ext(name))) {
		return nil, ErrNoImage
	}
	at := pageDir(n) + "/" + name
	link, err := f.root.Lstat(at)
	if errors.Is(err, fs.ErrNotExist) || err == nil && !link.Mode().IsRegular() {
		return nil, ErrNoImage
	}
	if err != nil {
		return nil, fmt.Errorf("look up page %d's %s in %s: %w", n, name, f.root.Name(), err)
	}
	file, err := f.root.Open(at)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNoImage
	}
	if err != nil {
		return nil, fmt.Errorf("open page %d's %s in %s: %w", n, name, f.root.Name(), err)
	}
	// the name may have become a link between looking it up and opening it
	if info, err := file.Stat(); err != nil || !os.SameFile(info, link) {
		file.Close()
		if err != nil {
			return nil, fmt.Errorf("look up page %d's %s in %s: %w", n, name, f.root.Name(), err)
		}
		return nil, ErrNoImage
	}
	return file, nil
}

// report reads page n's doubts.json; nil when it is not there.
func (f *Folder) report(n int) (*Report, error) {
	path := pageDir(n) + "/" + ReportFile
	data, err := fs.ReadFile(f.root.FS(), path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s in %s: %w", path, f.root.Name(), err)
	}
	r, err := parseReport(data)
	if err != nil {
		return nil, fmt.Errorf("%s in %s: %w: %v", path, f.root.Name(), ErrMalformed, err)
	}
	return r, nil
}

// parseReport reads a doubts.json: one without areas is of a sheet that is a chart and nothing else.
func parseReport(data []byte) (*Report, error) {
	var kept struct {
		Areas  *[]json.RawMessage `json:"areas"`
		Doubts *[]json.RawMessage `json:"doubts"`
	}
	if err := json.Unmarshal(data, &kept); err != nil {
		return nil, err
	}
	if kept.Doubts == nil {
		return nil, errors.New("it has no doubts")
	}
	return &Report{ChartOnly: kept.Areas == nil}, nil
}
