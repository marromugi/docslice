package server

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/marromugi/docslice/app/internal/work"
)

// maxEditBody is the largest body an edit of a page.md is read from.
const maxEditBody = 16 << 20

// editMarkdown puts the page.md the body gives, as {"markdown": "…", "was": "the markdownMark it was edited from"}, in
// place of the page's, and answers with the page.
func editMarkdown(w http.ResponseWriter, r *http.Request, from Documents) {
	n, ok := pageNumber(w, r)
	if !ok {
		return
	}
	var in struct {
		Markdown *string `json:"markdown"`
		Was      *string `json:"was"`
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxEditBody))
	if err == nil {
		err = json.Unmarshal(body, &in)
	}
	if err != nil || in.Markdown == nil || in.Was == nil {
		http.Error(w, `send {"markdown": "…", "was": "…"} of at most 16 MB`, http.StatusBadRequest)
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
	switch err := folder.EditPage(n, *in.Was, *in.Markdown); {
	case errors.Is(err, work.ErrNoPage):
		http.Error(w, "there is no such page", http.StatusNotFound)
		return
	case errors.Is(err, work.ErrPageChanged):
		http.Error(w, "page.md changed after you began to edit it; copy what you wrote, reload, and edit it again", http.StatusConflict)
		return
	case err != nil:
		log.Printf("edit page %d of document %d: %v", n, doc.ID, err)
		http.Error(w, "page.md could not be written in the WORK folder", http.StatusInternalServerError)
		return
	}
	answerPage(w, folder, doc, n, grid)
}
