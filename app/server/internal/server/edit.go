package server

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"slices"

	"github.com/marromugi/docslice/app/internal/store"
	tidystart "github.com/marromugi/docslice/app/internal/tidying"
	"github.com/marromugi/docslice/internal/review"
)

// maxText is the largest body a page's document is read from.
const maxText = 8 << 20

type pageWords struct {
	Mark string `json:"mark"`
	Text string `json:"text"`
}

// pageText answers with a page's document as it is written, for a person to edit.
func pageText(w http.ResponseWriter, r *http.Request, from Documents) {
	doc, n, ok := pageNamed(w, r, from)
	if !ok {
		return
	}
	text, mark, err := review.Text(review.Work(doc.Work).Document(n))
	if errors.Is(err, fs.ErrNotExist) {
		http.Error(w, "the page has no document", http.StatusNotFound)
		return
	}
	if err != nil {
		unread(w, doc, err)
		return
	}
	writeJSON(w, http.StatusOK, pageWords{mark, text}, "the page's text")
}

// editPage puts what a person wrote in place of a page's document, joins the whole anew when there is one, and answers
// with the page and whether the whole was left as it was. Nothing is written while a tidying writes the document.
func editPage(w http.ResponseWriter, r *http.Request, from Documents, tidies Tidies, cli tidystart.CLI) {
	var in pageWords
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxText)).Decode(&in); err != nil {
		http.Error(w, "send the text as JSON of at most 8 MiB", http.StatusBadRequest)
		return
	}
	doc, n, ok := pageNamed(w, r, from)
	if !ok {
		return
	}
	if tidies != nil {
		all, err := tidies.Tidies(r.Context())
		if err != nil {
			log.Printf("edit page %d of document %d: %v", n, doc.ID, err)
			http.Error(w, "the tidyings could not be read from the database", http.StatusInternalServerError)
			return
		}
		if slices.ContainsFunc(all, func(t store.Tidy) bool {
			return (t.State == store.TidyWriting || t.State == store.TidyRedoing) && slices.ContainsFunc(t.Documents, func(d store.Document) bool { return d.ID == doc.ID })
		}) {
			http.Error(w, "the document is being tidied: save once that is done", http.StatusConflict)
			return
		}
	}
	work := review.Work(doc.Work)
	saying.Lock()
	err := review.Edit(work.Document(n), in.Mark, in.Text)
	saying.Unlock()
	switch {
	case errors.Is(err, review.ErrRewritten), errors.Is(err, fs.ErrNotExist):
		http.Error(w, "the document was rewritten meanwhile: copy what you wrote, cancel, and edit it anew", http.StatusConflict)
		return
	case errors.Is(err, review.ErrEmpty):
		http.Error(w, "a page's document can't be empty", http.StatusBadRequest)
		return
	case err != nil:
		log.Printf("edit page %d of document %d: %v", n, doc.ID, err)
		http.Error(w, "the text could not be written into the WORK folder", http.StatusInternalServerError)
		return
	}
	stale := false
	if _, err := os.Stat(work.Whole()); err == nil {
		if _, _, err := cli(r.Context(), "join", doc.Work); err != nil {
			log.Printf("document %d: edited, but not joined: %v", doc.ID, err)
			stale = true
		}
	}
	v, err := work.View(n)
	if err != nil {
		unread(w, doc, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		View  review.View `json:"view"`
		Stale bool        `json:"stale"`
	}{v, stale}, "the page edited")
}
