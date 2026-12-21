package server

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/marromugi/docslice/app/internal/store"
	written "github.com/marromugi/docslice/internal/document"
	"github.com/marromugi/docslice/internal/review"
)

// Where the writing of a document stands, by what its WORK folder holds.
const (
	stateNone    = "none"    // the file was not opened into it yet
	stateOlder   = "older"   // only what a version of docslice before page documents left there
	stateWriting = "writing" // some pages have no document
	stateWritten = "written"
)

type progress struct {
	State     string `json:"state"`
	Pages     int    `json:"pages"`
	Written   int    `json:"written"`
	Drafts    int    `json:"drafts"`    // comments the person has not sent
	Waiting   int    `json:"waiting"`   // comments sent that nothing was done about yet
	Questions int    `json:"questions"` // what the person is asked and has sent no answer to
	Handed    bool   `json:"handed"`    // its slicing is handed to herdr and not done yet
}

type pageItem struct {
	N         int     `json:"n"`
	Name      string  `json:"name"`  // a sheet's
	Title     string  `json:"title"` // the first heading of its document
	Hidden    bool    `json:"hidden"`
	Left      bool    `json:"left"`  // the agent left it out: nothing on it to write
	Ratio     float64 `json:"ratio"` // width over height
	Written   bool    `json:"written"`
	Drafts    int     `json:"drafts"`
	Questions int     `json:"questions"`
}

// saying is held while comments are written: two requests at once would lose one's.
var saying sync.Mutex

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

// unread answers a request whose WORK folder could not be read.
func unread(w http.ResponseWriter, doc store.Document, err error) {
	log.Printf("document %d: %v", doc.ID, err)
	http.Error(w, "the document's WORK folder could not be read", http.StatusInternalServerError)
}

// held reports whether WORK holds a regular file of page n of that name, reached through no link out of WORK.
func held(root *os.Root, n int, name string) (bool, error) {
	info, err := root.Stat("p" + strconv.Itoa(n) + "/" + name)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil && info.Mode().IsRegular(), err
}

var (
	heading = regexp.MustCompile(`(?m)^#{1,6}\s+(.*)$`)
	tag     = regexp.MustCompile(`(?s)<!--.*?-->|<[^>]*>`)
)

func titleOf(text string) string {
	m := heading.FindStringSubmatch(written.ReadNotes(text).Body)
	if m == nil {
		return ""
	}
	return strings.TrimSpace(tag.ReplaceAllString(m[1], ""))
}

// standing reads what WORK holds of each page, and where the whole stands.
func standing(doc store.Document) ([]pageItem, progress, error) {
	out, p := []pageItem{}, progress{State: stateNone, Handed: doc.Handed}
	root, err := os.OpenRoot(doc.Work)
	if err != nil {
		return nil, p, err
	}
	defer root.Close()
	work := review.Work(doc.Work)
	pages, err := work.Pages()
	if err != nil {
		return nil, p, err
	}
	if len(pages) == 0 {
		old, err := fs.Glob(root.FS(), "p*/doubts.json")
		if err != nil {
			return nil, p, err
		}
		if len(old) > 0 {
			p.State = stateOlder
		}
		return out, p, nil
	}
	for _, page := range pages {
		item := pageItem{N: page.N, Name: page.Name, Hidden: page.Hidden, Ratio: 1}
		if page.Width > 0 && page.Height > 0 {
			item.Ratio = page.Width / page.Height
		}
		if item.Written, err = held(root, page.N, "document.md"); err != nil {
			return nil, p, err
		}
		if item.Left, err = held(root, page.N, "left"); err != nil {
			return nil, p, err
		}
		if item.Written {
			text, err := os.ReadFile(work.Document(page.N))
			if err != nil {
				return nil, p, err
			}
			item.Title = titleOf(string(text))
			said, err := review.Comments(work.Document(page.N))
			if err != nil {
				return nil, p, err
			}
			asked, err := review.Questions(work.Document(page.N))
			if err != nil {
				return nil, p, err
			}
			p.Written++
			p.Waiting += count(said, func(c review.Comment) bool { return c.Sent && c.Result == "" })
			item.Drafts = count(said, func(c review.Comment) bool { return !c.Sent })
			item.Questions = open(said, asked)
		}
		p.Drafts += item.Drafts
		p.Questions += item.Questions
		out = append(out, item)
	}
	left := 0 // hidden pages and those the agent left out are not in the document, and nothing waits for them
	for _, item := range out {
		if (item.Hidden || item.Left) && !item.Written {
			left++
		}
	}
	p.Pages, p.State = len(pages)-left, stateWriting
	if p.Written == p.Pages && p.Written > 0 {
		p.State = stateWritten
	}
	return out, p, nil
}

func count(said []review.Comment, is func(review.Comment) bool) int {
	n := 0
	for _, c := range said {
		if is(c) {
			n++
		}
	}
	return n
}

// open is how many of the agent's questions, asked on its own or back on a comment, have no answer sent.
func open(said []review.Comment, asked []review.Question) int {
	n := 0
	for _, thread := range review.Threads(said) {
		n += len(review.Open(thread))
	}
	for _, q := range asked {
		if !slices.ContainsFunc(said, func(a review.Comment) bool { return a.Sent && a.Ask == q.ID }) {
			n++
		}
	}
	return n
}

// documentPages answers with the document, its pages and where it stands.
func documentPages(w http.ResponseWriter, r *http.Request, from Documents) {
	doc, ok := documentNamed(w, r, from)
	if !ok {
		return
	}
	pages, p, err := standing(doc)
	if err != nil {
		unread(w, doc, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Document document   `json:"document"`
		Progress progress   `json:"progress"`
		Pages    []pageItem `json:"pages"`
	}{documentOf(doc), p, pages}, "a document's pages")
}

// documentProgress answers with where the document stands. A WORK folder gone from disk is one nothing was written in.
func documentProgress(w http.ResponseWriter, r *http.Request, from Documents) {
	doc, ok := documentNamed(w, r, from)
	if !ok {
		return
	}
	_, p, err := standing(doc)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		unread(w, doc, err)
		return
	}
	writeJSON(w, http.StatusOK, p, "a document's progress")
}

// pageNamed finds the document and the page the request names, and whether its document is written. On false it has
// answered the request.
func pageNamed(w http.ResponseWriter, r *http.Request, from Documents) (doc store.Document, n int, written, ok bool) {
	doc, ok = documentNamed(w, r, from)
	if !ok {
		return doc, 0, false, false
	}
	n, err := strconv.Atoi(r.PathValue("n"))
	pages, perr := review.Work(doc.Work).Pages()
	if perr != nil {
		unread(w, doc, perr)
		return doc, 0, false, false
	}
	if err != nil || n < 1 || n > len(pages) {
		http.Error(w, "there is no such page", http.StatusNotFound)
		return doc, 0, false, false
	}
	root, err := os.OpenRoot(doc.Work)
	if err == nil {
		defer root.Close()
		written, err = held(root, n, "document.md")
	}
	if err != nil {
		unread(w, doc, err)
		return doc, 0, false, false
	}
	return doc, n, written, true
}

// onePage answers with what was written of a page and what was said of that, null before anything was written.
func onePage(w http.ResponseWriter, r *http.Request, from Documents) {
	doc, n, written, ok := pageNamed(w, r, from)
	if !ok {
		return
	}
	out := struct {
		View *review.View `json:"view"`
	}{}
	if written {
		v, err := review.Work(doc.Work).View(n)
		if err != nil {
			unread(w, doc, err)
			return
		}
		out.View = &v
	}
	writeJSON(w, http.StatusOK, out, "a page")
}

// maxComments is the largest list of comments taken, in bytes.
const maxComments = 4 << 20

// putComments takes the comments the person has written of a page and not sent, in place of those kept before, and
// answers with the page.
func putComments(w http.ResponseWriter, r *http.Request, from Documents) {
	var said struct {
		Mark     string           `json:"mark"` // the document's, as it was answered with
		Comments []review.Comment `json:"comments"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxComments)).Decode(&said); err != nil {
		http.Error(w, "send the comments as JSON of at most 4 MiB", http.StatusBadRequest)
		return
	}
	doc, n, written, ok := pageNamed(w, r, from)
	if !ok {
		return
	}
	if !written {
		http.Error(w, "nothing is written of this page yet", http.StatusConflict)
		return
	}
	saying.Lock()
	_, err := review.Take(review.Work(doc.Work).Document(n), said.Mark, said.Comments)
	saying.Unlock()
	switch {
	case errors.Is(err, review.ErrRewritten), errors.Is(err, review.ErrNoLine):
		http.Error(w, "the document was rewritten meanwhile. Your comment is now about the whole page: save it again, or cancel and choose its place anew", http.StatusConflict)
		return
	case errors.Is(err, review.ErrNotSent):
		http.Error(w, "the comment this replies to is not there any more", http.StatusConflict)
		return
	case errors.Is(err, review.ErrNotAsked):
		http.Error(w, "the question is no longer asked", http.StatusConflict)
		return
	case err != nil:
		log.Printf("comments on page %d of document %d: %v", n, doc.ID, err)
		http.Error(w, "the comments could not be written into the WORK folder", http.StatusInternalServerError)
		return
	}
	onePage(w, r, from)
}

// sendComments closes the comments written of the document, for the agent to act on, and answers how many there were
// and whether their answering was queued for an agent.
// Comments sent take off the document's reviewed mark: what they ask for is yet to be reviewed.
func sendComments(w http.ResponseWriter, r *http.Request, from Documents, reviews Reviews, deliveries Deliveries) {
	doc, ok := documentNamed(w, r, from)
	if !ok {
		return
	}
	if err := deliveries.BeforeSend(r.Context(), doc); err != nil {
		log.Printf("document %d: make ready to hand comments on: %v", doc.ID, err)
	}
	saying.Lock()
	n, err := review.Work(doc.Work).Send()
	saying.Unlock()
	if err != nil {
		log.Printf("send comments on document %d: %v", doc.ID, err)
		http.Error(w, "the comments could not be written into the WORK folder", http.StatusInternalServerError)
		return
	}
	queued := false
	if n > 0 {
		if queued, err = deliveries.Sent(r.Context(), doc); err != nil {
			log.Printf("document %d: hand the sent comments on: %v", doc.ID, err)
			queued = false
		}
	}
	if n > 0 && doc.Reviewed {
		if _, err := reviews.SetReviewed(r.Context(), doc.ID, false); err != nil {
			log.Printf("document %d: take off the reviewed mark: %v", doc.ID, err)
			http.Error(w, "the comments were sent, but the document is still marked reviewed: take the mark off", http.StatusInternalServerError)
			return
		}
	}
	writeJSON(w, http.StatusOK, struct {
		Sent   int  `json:"sent"`
		Queued bool `json:"queued"`
	}{n, queued}, "how many comments were sent")
}

// fileKinds are the files of a page's folder the screen loads: pictures, and a part of the page as HTML.
var fileKinds = []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".svg", ".html"}

// pageFile answers with a file of the page's folder: the one at {path}, or the page's picture.
func pageFile(w http.ResponseWriter, r *http.Request, from Documents) {
	doc, n, _, ok := pageNamed(w, r, from)
	if !ok {
		return
	}
	name := r.PathValue("path")
	if name == "" {
		name = "page.png"
	}
	hidden := slices.ContainsFunc(strings.Split(name, "/"), func(part string) bool { return strings.HasPrefix(part, ".") })
	if !fs.ValidPath(name) || hidden || !slices.Contains(fileKinds, strings.ToLower(path.Ext(name))) {
		http.Error(w, "there is no such file", http.StatusNotFound)
		return
	}
	root, err := os.OpenRoot(filepath.Dir(review.Work(doc.Work).Document(n)))
	if err != nil {
		http.Error(w, "there is no such file", http.StatusNotFound)
		return
	}
	defer root.Close()
	f, err := root.Open(name)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			log.Printf("page %d of document %d: %v", n, doc.ID, err)
		}
		http.Error(w, "there is no such file", http.StatusNotFound)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.Error(w, "there is no such file", http.StatusNotFound)
		return
	}
	// What these hold came from an office file: nothing in them runs. The screen measures the HTML it frames, so that
	// keeps this origin.
	w.Header().Set("Content-Security-Policy", "sandbox allow-same-origin; default-src 'none'; img-src 'self' data:; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'self'")
	http.ServeContent(w, r, path.Base(name), info.ModTime(), f)
}

// setReviewed marks the document reviewed, or takes the mark off, the body being {"reviewed": true} or false, and
// answers with the document.
func setReviewed(w http.ResponseWriter, r *http.Request, to Reviews) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "there is no such document", http.StatusNotFound)
		return
	}
	var in struct {
		Reviewed *bool `json:"reviewed"`
	}
	if !readJSONBody(w, r, &in) {
		return
	}
	if in.Reviewed == nil {
		http.Error(w, `say {"reviewed": true} or false`, http.StatusBadRequest)
		return
	}
	doc, err := to.SetReviewed(r.Context(), id, *in.Reviewed)
	if errors.Is(err, store.ErrNoDocument) {
		http.Error(w, "there is no such document", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("document %d: mark reviewed %t: %v", id, *in.Reviewed, err)
		http.Error(w, "the reviewed mark could not be saved in the database", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Document document `json:"document"`
	}{documentOf(doc)}, "the document marked")
}
