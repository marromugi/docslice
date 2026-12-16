package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/marromugi/docslice/app/internal/store"
)

// Folders is where the server files documents in folders on the screen. The folders are the app's own: nothing on
// disk moves.
type Folders interface {
	SetFolder(ctx context.Context, id int64, folder string) (store.Document, error)
	RenameFolder(ctx context.Context, from, to string) (int64, error)
}

// maxFolderRunes is the longest folder name taken.
const maxFolderRunes = 100

// maxFolderBody is the largest body a folder request is read from.
const maxFolderBody = 4096

// folderName returns the folder name s gives, its surrounding spaces trimmed, "" for none; false when it is too long or
// holds a control character.
func folderName(s string) (string, bool) {
	s = strings.TrimSpace(s)
	return s, utf8.RuneCountInString(s) <= maxFolderRunes && !strings.ContainsFunc(s, unicode.IsControl)
}

// readFolderBody reads the JSON object in the request's body into v. On false it has answered the request.
func readFolderBody(w http.ResponseWriter, r *http.Request, v any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxFolderBody))
	if err == nil {
		err = json.Unmarshal(body, v)
	}
	if err != nil {
		http.Error(w, "send a JSON object of at most 4096 bytes", http.StatusBadRequest)
		return false
	}
	return true
}

// nameTaken answers 409 when err is that a document of the same name is in the folder already, and reports whether it is.
func nameTaken(w http.ResponseWriter, err error) bool {
	var taken *store.NameTakenError
	if !errors.As(err, &taken) {
		return false
	}
	where := "the documents in no folder already include"
	if taken.Folder != "" {
		where = "the folder " + taken.Folder + " already holds"
	}
	http.Error(w, where+" a file named "+taken.Name, http.StatusConflict)
	return true
}

const badFolderName = "a folder name is at most 100 characters, with no control characters"

// setFolder files the document in the folder the body names, as {"folder": "name"}, "" taking it out of any, and
// answers with the document, or with 409 when that folder holds one of its name.
func setFolder(w http.ResponseWriter, r *http.Request, to Folders) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "there is no such document", http.StatusNotFound)
		return
	}
	var in struct {
		Folder *string `json:"folder"`
	}
	if !readFolderBody(w, r, &in) {
		return
	}
	if in.Folder == nil {
		http.Error(w, `name the folder as {"folder": "name"}, "" for none`, http.StatusBadRequest)
		return
	}
	folder, ok := folderName(*in.Folder)
	if !ok {
		http.Error(w, badFolderName, http.StatusBadRequest)
		return
	}
	doc, err := to.SetFolder(r.Context(), id, folder)
	if errors.Is(err, store.ErrNoDocument) {
		http.Error(w, "there is no such document", http.StatusNotFound)
		return
	}
	if nameTaken(w, err) {
		return
	}
	if err != nil {
		log.Printf("document %d: file in folder %q: %v", id, folder, err)
		http.Error(w, "the folder could not be saved in the database", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Document document `json:"document"`
	}{documentOf(doc)}, "the document filed")
}

// renameFolder files every document in folder from in folder to instead, the body being {"from": "a", "to": "b"},
// and answers with how many it moved, or with 409, moving none, when both folders hold a document of one name.
func renameFolder(w http.ResponseWriter, r *http.Request, to Folders) {
	var in struct {
		From *string `json:"from"`
		To   *string `json:"to"`
	}
	if !readFolderBody(w, r, &in) {
		return
	}
	if in.From == nil || in.To == nil {
		http.Error(w, `name both folders as {"from": "old", "to": "new"}`, http.StatusBadRequest)
		return
	}
	from, okFrom := folderName(*in.From)
	dest, okTo := folderName(*in.To)
	if !okFrom || !okTo {
		http.Error(w, badFolderName, http.StatusBadRequest)
		return
	}
	if from == "" {
		http.Error(w, "documents in no folder are moved one by one", http.StatusBadRequest)
		return
	}
	moved, err := to.RenameFolder(r.Context(), from, dest)
	if nameTaken(w, err) {
		return
	}
	if err != nil {
		log.Printf("rename folder %q to %q: %v", from, dest, err)
		http.Error(w, "the folder could not be renamed in the database", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Moved int64 `json:"moved"`
	}{moved}, "the folder renamed")
}
