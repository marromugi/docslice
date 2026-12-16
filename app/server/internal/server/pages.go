package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/app/internal/work"
)

type pageItem struct {
	N         int     `json:"n"`
	Name      *string `json:"name"`
	Hidden    bool    `json:"hidden"`
	ChartOnly bool    `json:"chartOnly"`
	Built     bool    `json:"built"`
	// Unreadable: doubts.json is there but could not be read as build writes it, as while build writes it again.
	Unreadable bool `json:"unreadable"`
	Doubts     *int `json:"doubts"`
}

type documentWithPages struct {
	Document document   `json:"document"`
	Pages    []pageItem `json:"pages"`
}

type area struct {
	N           int         `json:"n"`
	Kind        string      `json:"kind"`
	Label       string      `json:"label"`
	Box         *[4]float64 `json:"box"`
	PageMdLines *[2]int     `json:"pageMdLines"`
	Flow        bool        `json:"flow"`
	Omitted     bool        `json:"omitted"`
}

type option struct {
	Says  string `json:"says"`
	Value string `json:"value"`
}

type doubt struct {
	ID      string   `json:"id"`
	What    string   `json:"what"`
	Areas   []int    `json:"areas"`
	Within  *int     `json:"within"`
	Options []option `json:"options"`
	Write   *string  `json:"write"`
	Choices []string `json:"choices"`
	Note    *string  `json:"note"`
}

type linesInNoArea struct {
	Key   string `json:"key"`
	Lines [2]int `json:"lines"`
}

type page struct {
	N                   int             `json:"n"`
	Built               bool            `json:"built"`
	ChartOnly           bool            `json:"chartOnly"`
	Picture             bool            `json:"picture"`
	LinesKept           bool            `json:"linesKept"`
	Size                *[2]float64     `json:"size"`
	Areas               []area          `json:"areas"`
	Doubts              []doubt         `json:"doubts"`
	PageMdLinesInNoArea []linesInNoArea `json:"pageMdLinesInNoArea"`
	Markdown            *string         `json:"markdown"`
	// MarkdownMark tells this page.md from another, for an edit of it to name; null when there is no page.md.
	MarkdownMark *string `json:"markdownMark"`
	HandEdited   bool    `json:"handEdited"`
	// TextCheck is what the CLI's check last found of page.md; null when it was not run since build wrote the page.
	TextCheck *textCheck `json:"textCheck"`
}

type textCheck struct {
	// Missing are the file's texts page.md holds fewer times than the one build wrote.
	Missing []work.Missing `json:"missing"`
	// Current: page.md is still the one checked.
	Current bool `json:"current"`
}

// documentNamed finds the document the request names. On false it has answered the request.
func documentNamed(w http.ResponseWriter, r *http.Request, from Documents) (store.Document, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "there is no such document", http.StatusNotFound)
		return store.Document{}, false
	}
	doc, err := from.Document(r.Context(), id)
	if errors.Is(err, store.ErrNoDocument) {
		http.Error(w, "there is no such document", http.StatusNotFound)
		return store.Document{}, false
	}
	if err != nil {
		log.Printf("document %d: %v", id, err)
		http.Error(w, "the document could not be read from the database", http.StatusInternalServerError)
		return store.Document{}, false
	}
	return doc, true
}

// openWork finds the document the request names and opens its WORK folder. On false it has answered the request.
func openWork(w http.ResponseWriter, r *http.Request, from Documents) (store.Document, *work.Folder, bool) {
	doc, ok := documentNamed(w, r, from)
	if !ok {
		return store.Document{}, nil, false
	}
	folder, err := work.Open(doc.Work)
	if err != nil {
		log.Printf("document %d: %v", doc.ID, err)
		http.Error(w, "the document's WORK folder could not be read", http.StatusInternalServerError)
		return store.Document{}, nil, false
	}
	return doc, folder, true
}

// pageNumber reads the page number the request names. On false it has answered the request.
func pageNumber(w http.ResponseWriter, r *http.Request) (int, bool) {
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || n < 1 {
		http.Error(w, "there is no such page", http.StatusNotFound)
		return 0, false
	}
	return n, true
}

// gridPages returns what grid said of each page, by number. On false it has answered the request.
func gridPages(ctx context.Context, w http.ResponseWriter, from Documents, doc int64) (map[int]store.GridPage, bool) {
	said, err := from.GridPages(ctx, doc)
	if err != nil {
		log.Printf("grid pages of document %d: %v", doc, err)
		http.Error(w, "what grid said of the document's pages could not be read from the database", http.StatusInternalServerError)
		return nil, false
	}
	out := make(map[int]store.GridPage, len(said))
	for _, g := range said {
		out[g.Page] = g
	}
	return out, true
}

// documentPages answers with the document and the pages its WORK folder has a folder for. A page's name, whether it
// is hidden, and whether it is a chart and nothing else come from what grid said of it; build's doubts.json tells a
// chart page too.
func documentPages(w http.ResponseWriter, r *http.Request, from Documents) {
	doc, folder, ok := openWork(w, r, from)
	if !ok {
		return
	}
	defer folder.Close()
	grid, ok := gridPages(r.Context(), w, from, doc.ID)
	if !ok {
		return
	}
	pages, err := folder.Pages()
	if err != nil {
		log.Printf("pages of document %d: %v", doc.ID, err)
		http.Error(w, "the document's WORK folder could not be read", http.StatusInternalServerError)
		return
	}
	out := documentWithPages{Document: documentOf(doc), Pages: make([]pageItem, len(pages))}
	for i, p := range pages {
		g := grid[p.N]
		item := pageItem{N: p.N, Hidden: g.Hidden, ChartOnly: p.ChartOnly || g.ChartOnly, Built: p.Built, Unreadable: p.Unreadable}
		if g.Name != "" {
			item.Name = &g.Name
		}
		if p.Built && !p.Unreadable {
			item.Doubts = &p.Doubts
		}
		out.Pages[i] = item
	}
	writeJSON(w, http.StatusOK, out, "a document's pages")
}

// onePage answers with what WORK holds of one page.
func onePage(w http.ResponseWriter, r *http.Request, from Documents) {
	n, ok := pageNumber(w, r)
	if !ok {
		return
	}
	doc, folder, ok := openWork(w, r, from)
	if !ok {
		return
	}
	defer folder.Close()
	grid, ok := gridPages(r.Context(), w, from, doc.ID)
	if !ok {
		return
	}
	answerPage(w, folder, doc, n, grid)
}

// answerPage answers with what folder holds of page n.
func answerPage(w http.ResponseWriter, folder *work.Folder, doc store.Document, n int, grid map[int]store.GridPage) {
	read, err := folder.Page(n)
	if errors.Is(err, work.ErrNoPage) {
		http.Error(w, "there is no such page", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("page %d of document %d: %v", n, doc.ID, err)
		msg := "the page could not be read from the WORK folder"
		if errors.Is(err, work.ErrMalformed) {
			msg += "; if build is running, ask again"
		}
		http.Error(w, msg, http.StatusInternalServerError)
		return
	}
	out := page{N: n, ChartOnly: grid[n].ChartOnly, Picture: read.Picture, Markdown: read.Markdown, HandEdited: read.HandEdited}
	if read.Markdown != nil {
		mark := work.PageMark(*read.Markdown)
		out.MarkdownMark = &mark
	}
	if c := read.Check; c != nil {
		out.TextCheck = &textCheck{append([]work.Missing{}, c.Missing...), c.Current}
	}
	if rep := read.Report; rep != nil {
		out.Built, out.Size = true, rep.Size
		out.ChartOnly = out.ChartOnly || rep.Areas == nil
		out.Doubts = make([]doubt, len(rep.Doubts))
		for i, d := range rep.Doubts {
			out.Doubts[i] = doubt{ID: d.ID, What: d.What, Areas: d.Areas, Within: d.Within, Write: d.Write, Choices: d.Choices, Note: d.Note}
			if d.Options != nil {
				out.Doubts[i].Options = make([]option, len(d.Options))
				for j, o := range d.Options {
					out.Doubts[i].Options[j] = option{Says: o.Says, Value: o.Value}
				}
			}
		}
		if rep.Areas != nil {
			out.Areas = make([]area, len(rep.Areas))
			for i, a := range rep.Areas {
				out.Areas[i] = area{N: a.N, Kind: a.Kind, Label: a.Label, Box: a.Box, PageMdLines: a.Lines, Flow: a.Flow, Omitted: a.Omitted}
			}
		}
		if rep.InNoArea != nil {
			out.LinesKept = true
			out.PageMdLinesInNoArea = make([]linesInNoArea, len(rep.InNoArea))
			for i, l := range rep.InNoArea {
				out.PageMdLinesInNoArea[i] = linesInNoArea{Key: l.Key, Lines: [2]int{l.First, l.Last}}
			}
		}
	}
	writeJSON(w, http.StatusOK, out, "a page")
}

// pagePicture answers with the page's page.png.
func pagePicture(w http.ResponseWriter, r *http.Request, from Documents) {
	n, ok := pageNumber(w, r)
	if !ok {
		return
	}
	doc, folder, ok := openWork(w, r, from)
	if !ok {
		return
	}
	defer folder.Close()
	f, err := folder.Picture(n)
	if errors.Is(err, work.ErrNoPage) {
		http.Error(w, "there is no such page", http.StatusNotFound)
		return
	}
	if errors.Is(err, work.ErrNoPicture) {
		http.Error(w, "this page has no picture; build it again to make one", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("picture of page %d of document %d: %v", n, doc.ID, err)
		http.Error(w, "the page's picture could not be read from the WORK folder", http.StatusInternalServerError)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		log.Printf("picture of page %d of document %d: %v", n, doc.ID, err)
		http.Error(w, "the page's picture could not be read from the WORK folder", http.StatusInternalServerError)
		return
	}
	http.ServeContent(w, r, work.PagePicture, info.ModTime(), f)
}

// pageImage answers a picture in the page's folder that page.md links to, such as area_2.png. An SVG runs nothing:
// the picture is answered sandboxed, with nothing to load but its own styles and the pictures inside it.
func pageImage(w http.ResponseWriter, r *http.Request, from Documents) {
	n, ok := pageNumber(w, r)
	if !ok {
		return
	}
	doc, folder, ok := openWork(w, r, from)
	if !ok {
		return
	}
	defer folder.Close()
	name := r.PathValue("name")
	f, err := folder.Image(n, name)
	if errors.Is(err, work.ErrNoPage) {
		http.Error(w, "there is no such page", http.StatusNotFound)
		return
	}
	if errors.Is(err, work.ErrNoImage) {
		http.Error(w, "the page has no such picture", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("picture %q of page %d of document %d: %v", name, n, doc.ID, err)
		http.Error(w, "the picture could not be read from the WORK folder", http.StatusInternalServerError)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		log.Printf("picture %q of page %d of document %d: %v", name, n, doc.ID, err)
		http.Error(w, "the picture could not be read from the WORK folder", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; img-src data:; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	http.ServeContent(w, r, name, info.ModTime(), f)
}
