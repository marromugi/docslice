// Package work reads a document's WORK folder as the docslice CLI leaves it: its page folders, what build made of a
// page, the page's picture and the pictures page.md links to; and writes into it the replies sent from the screen and
// the page.md edited there. Every file is opened through an os.Root at the folder, so nothing outside it is read or
// written.
package work

import (
	"bytes"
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
	Unreadable bool // doubts.json is there but ErrMalformed; ChartOnly and Doubts are then unknown
	ChartOnly  bool // doubts.json has no areas: build found a sheet that is a chart and nothing else
	Doubts     int  // the doubts in doubts.json; 0 when not built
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
			p.Built, p.ChartOnly, p.Doubts = true, r.Areas == nil, len(r.Doubts)
		}
		pages = append(pages, p)
	}
	slices.SortFunc(pages, func(a, b Page) int { return a.N - b.N })
	return pages, nil
}

// An Area is one area build made of a page.
type Area struct {
	N     int
	Kind  string
	Label string
	Box   *[4]float64 // x, y, width, height in page units; nil for an area with no place on the page
	// Lines is the first and last line of page.md written from the area, counted from 1; nil when nothing is
	// written from it, or when the page was built before build kept the lines.
	Lines *[2]int
	// Flow says build read the area as a flow with boxes and lines, so the CLI takes a reply on it as a flow.
	Flow bool
	// Omitted says nothing of the area is written in page.md: areas.json or an answer leaves it out.
	Omitted bool
}

// An Option is one answer a question offers.
type Option struct {
	Says  string
	Value string
}

// A Doubt is something build was unsure of on a page.
type Doubt struct {
	ID      string
	What    string
	Areas   []int
	Within  *int     // a flow question's area
	Options []Option // a flow question's answers; nil for other doubts
	Write   *string  // how a flow question's own answer is written
	Choices []string
	// Note is doubts.json's note: what a person wrote beside the doubt with answer, or, for a pointer doubt build
	// made, the start of the sheet's note it points from. A person's note takes the place of build's.
	Note *string
}

// Lines is where one piece that belongs to no area lies in page.md: loose, note1, note2, ….
type Lines struct {
	Key         string
	First, Last int
}

// A Report is what build made of a page.
type Report struct {
	// Size is the page's pictures' size in page units; nil for a sheet that is a chart and nothing else.
	Size *[2]float64
	// Areas is nil for a sheet that is a chart and nothing else.
	Areas  []Area
	Doubts []Doubt
	// InNoArea is in page.md's order; nil when the page was built before build kept the lines.
	InNoArea []Lines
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
	if r != nil {
		for i := range r.Areas {
			a := &r.Areas[i]
			if a.Kind != "flow" {
				continue
			}
			switch _, err := f.root.Stat(fmt.Sprintf("%s/flow_%d.json", pageDir(n), a.N)); {
			case err == nil:
				a.Flow = true
			case !errors.Is(err, fs.ErrNotExist):
				return PageRead{}, fmt.Errorf("look up page %d's flow %d in %s: %w", n, a.N, f.root.Name(), err)
			}
		}
	}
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

func parseReport(data []byte) (*Report, error) {
	var kept struct {
		Size  []*float64 `json:"size"`
		Areas *[]struct {
			N       *int       `json:"n"`
			Kind    *string    `json:"kind"`
			Label   *string    `json:"label"`
			Box     []*float64 `json:"box"`
			Lines   []*int     `json:"page_md_lines"`
			Omitted bool       `json:"omitted"`
		} `json:"areas"`
		Doubts *[]struct {
			ID      *string `json:"id"`
			What    *string `json:"what"`
			Areas   []*int  `json:"areas"`
			Within  *int    `json:"within"`
			Options []*struct {
				Says  *string `json:"says"`
				Value *string `json:"value"`
			} `json:"options"`
			Write   *string   `json:"write"`
			Choices []*string `json:"choices"`
			Note    *string   `json:"note"`
		} `json:"doubts"`
		InNoArea json.RawMessage `json:"page_md_lines_in_no_area"`
	}
	if err := json.Unmarshal(data, &kept); err != nil {
		return nil, err
	}
	if kept.Doubts == nil {
		return nil, errors.New("it has no doubts")
	}
	r := &Report{Doubts: []Doubt{}}
	for _, d := range *kept.Doubts {
		if d.ID == nil || d.What == nil {
			return nil, errors.New("a doubt lacks its id or what")
		}
		one := Doubt{ID: *d.ID, What: *d.What, Within: d.Within, Write: d.Write, Note: d.Note}
		var ok bool
		if one.Areas, ok = present(d.Areas); !ok {
			return nil, fmt.Errorf("doubt %s has a null among its areas", one.ID)
		}
		if one.Choices, ok = present(d.Choices); !ok {
			return nil, fmt.Errorf("doubt %s has a null among its choices", one.ID)
		}
		if d.Options != nil {
			one.Options = []Option{}
			for _, o := range d.Options {
				if o == nil || o.Says == nil || o.Value == nil {
					return nil, fmt.Errorf("doubt %s has an option without its says or value", one.ID)
				}
				one.Options = append(one.Options, Option{Says: *o.Says, Value: *o.Value})
			}
		}
		r.Doubts = append(r.Doubts, one)
	}
	if kept.Areas == nil {
		return r, nil
	}
	size, ok := numbers(kept.Size, 2)
	if !ok {
		return nil, errors.New("it has areas but no size of two numbers")
	}
	r.Size = &[2]float64{size[0], size[1]}
	r.Areas = []Area{}
	for _, a := range *kept.Areas {
		if a.N == nil || a.Kind == nil || a.Label == nil {
			return nil, errors.New("an area lacks its n, kind or label")
		}
		one := Area{N: *a.N, Kind: *a.Kind, Label: *a.Label, Omitted: a.Omitted}
		if a.Box != nil {
			box, ok := numbers(a.Box, 4)
			if !ok {
				return nil, fmt.Errorf("area %d's box is not four numbers", one.N)
			}
			one.Box = &[4]float64{box[0], box[1], box[2], box[3]}
		}
		if a.Lines != nil {
			lines, ok := numbers(a.Lines, 2)
			if !ok {
				return nil, fmt.Errorf("area %d's page_md_lines is not two numbers", one.N)
			}
			one.Lines = &[2]int{lines[0], lines[1]}
		}
		r.Areas = append(r.Areas, one)
	}
	if len(kept.InNoArea) == 0 || bytes.Equal(kept.InNoArea, []byte("null")) {
		return r, nil
	}
	lines, err := inNoArea(kept.InNoArea)
	if err != nil {
		return nil, err
	}
	r.InNoArea = lines
	return r, nil
}

// inNoArea reads page_md_lines_in_no_area, an object whose members are in page.md's order.
func inNoArea(data []byte) ([]Lines, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, errors.New("page_md_lines_in_no_area is not an object")
	}
	out := []Lines{}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("page_md_lines_in_no_area: %w", err)
		}
		var raw []*int
		if err := dec.Decode(&raw); err != nil {
			return nil, fmt.Errorf("page_md_lines_in_no_area: %s: %w", t, err)
		}
		lines, ok := numbers(raw, 2)
		if !ok {
			return nil, fmt.Errorf("page_md_lines_in_no_area: %s is not two numbers", t)
		}
		out = append(out, Lines{Key: t.(string), First: lines[0], Last: lines[1]})
	}
	return out, nil
}

// numbers gives the n numbers of a JSON array, or false when it holds another count or a null.
func numbers[T int | float64](raw []*T, n int) ([]T, bool) {
	if len(raw) != n {
		return nil, false
	}
	return present(raw)
}

// present gives the values of a JSON array, empty for none, or false when it holds a null.
func present[T any](raw []*T) ([]T, bool) {
	out := make([]T, len(raw))
	for i, v := range raw {
		if v == nil {
			return nil, false
		}
		out[i] = *v
	}
	return out, true
}
