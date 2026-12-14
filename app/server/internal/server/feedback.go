package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/marromugi/docslice/app/internal/reply"
	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/app/internal/work"
)

// Feedback is where the server keeps each document's replies: a draft, then the sends it went out in.
type Feedback interface {
	Feedback(ctx context.Context, doc int64) ([]store.Reply, []store.Send, error)
	PutReply(ctx context.Context, doc int64, target string, reply json.RawMessage, at time.Time) (store.Reply, bool, error)
	DeleteReply(ctx context.Context, doc, id int64) error
	ClearDraft(ctx context.Context, doc int64) (int, error)
	SendDraft(ctx context.Context, doc int64, at time.Time, write func(n int, replies []json.RawMessage) (string, error)) (store.Send, []store.Reply, error)
}

// maxReplyBytes is the largest reply taken.
const maxReplyBytes = 1 << 20

type sendOut struct {
	N    int       `json:"n"`
	At   time.Time `json:"at"`
	File string    `json:"file"`
	Line string    `json:"line"`
}

type sentOut struct {
	N  int       `json:"n"`
	At time.Time `json:"at"`
}

type replyOut struct {
	ID        int64           `json:"id"`
	Target    string          `json:"target"`
	Reply     json.RawMessage `json:"reply"`
	UpdatedAt time.Time       `json:"updatedAt"`
	Sent      *sentOut        `json:"sent"`
}

func replyOf(r store.Reply) replyOut {
	out := replyOut{ID: r.ID, Target: r.Target, Reply: r.JSON, UpdatedAt: r.UpdatedAt}
	if r.Sent != nil {
		out.Sent = &sentOut{N: r.Sent.N, At: r.Sent.At}
	}
	return out
}

func sendOf(doc store.Document, s store.Send) sendOut {
	file := filepath.Join(doc.Work, filepath.FromSlash(s.File))
	return sendOut{N: s.N, At: s.At, File: file, Line: pasteLine(doc, file)}
}

// pasteLine is the line a person pastes into Claude Code to take in the replies sent to file: the slice skill's
// command for the document, as the list screen's sliceCommand writes it, followed by what to do with the file.
func pasteLine(doc store.Document, file string) string {
	return "/docslice:slice " + quote(doc.File) + " " + quote(doc.Work) + " 画面から送った指摘 " + quote(file) + " を docslice answer --from で取り込む"
}

var plainPath = regexp.MustCompile(`^[A-Za-z0-9_./-]+$`)

// quote quotes a path the way a shell reads it back, leaving one that needs no quoting as it is, as the screen's
// sliceCommand does.
func quote(p string) string {
	if plainPath.MatchString(p) {
		return p
	}
	return "'" + strings.ReplaceAll(p, "'", `'\''`) + "'"
}

// feedbackFailed answers a request whose call to Feedback failed with err; msg says for people what failed.
func feedbackFailed(w http.ResponseWriter, doc int64, msg string, err error) {
	if errors.Is(err, store.ErrNoDocument) {
		http.Error(w, "there is no such document", http.StatusNotFound)
		return
	}
	log.Printf("document %d: %s: %v", doc, msg, err)
	http.Error(w, msg, http.StatusInternalServerError)
}

// listFeedback answers with every reply of the document, the draft's and the sent, and its sends.
func listFeedback(w http.ResponseWriter, r *http.Request, from Documents, fb Feedback) {
	doc, ok := documentNamed(w, r, from)
	if !ok {
		return
	}
	replies, sends, err := fb.Feedback(r.Context(), doc.ID)
	if err != nil {
		feedbackFailed(w, doc.ID, "the document's feedback could not be read from the database", err)
		return
	}
	out := struct {
		Replies []replyOut `json:"replies"`
		Sends   []sendOut  `json:"sends"`
	}{make([]replyOut, len(replies)), make([]sendOut, len(sends))}
	for i, rp := range replies {
		out.Replies[i] = replyOf(rp)
	}
	for i, s := range sends {
		out.Sends[i] = sendOf(doc, s)
	}
	writeJSON(w, http.StatusOK, out, "a document's feedback")
}

// putReply puts the reply the body holds in the document's draft. It answers 201 with the reply when the draft had
// none on its target, and 200 when it took the place of the one there.
func putReply(w http.ResponseWriter, r *http.Request, from Documents, fb Feedback) {
	doc, ok := documentNamed(w, r, from)
	if !ok {
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxReplyBytes))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		http.Error(w, "a reply is at most 1 MiB", http.StatusRequestEntityTooLarge)
		return
	}
	if err != nil {
		http.Error(w, "the reply could not be read", http.StatusBadRequest)
		return
	}
	written, target, err := reply.Read(body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	kept, created, err := fb.PutReply(r.Context(), doc.ID, target, written, time.Now())
	if err != nil {
		feedbackFailed(w, doc.ID, "the draft could not be saved in the database", err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, struct {
		Reply replyOut `json:"reply"`
	}{replyOf(kept)}, "the reply put")
}

// deleteReply takes one reply out of the document's draft.
func deleteReply(w http.ResponseWriter, r *http.Request, from Documents, fb Feedback) {
	doc, ok := documentNamed(w, r, from)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("reply"), 10, 64)
	if err == nil {
		err = fb.DeleteReply(r.Context(), doc.ID, id)
	} else {
		err = store.ErrNoReply
	}
	if errors.Is(err, store.ErrNoReply) {
		http.Error(w, "the draft has no such reply; a sent reply stays", http.StatusNotFound)
		return
	}
	if err != nil {
		feedbackFailed(w, doc.ID, "the draft could not be saved in the database", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// clearDraft takes every reply out of the document's draft, and answers how many it took.
func clearDraft(w http.ResponseWriter, r *http.Request, from Documents, fb Feedback) {
	doc, ok := documentNamed(w, r, from)
	if !ok {
		return
	}
	n, err := fb.ClearDraft(r.Context(), doc.ID)
	if err != nil {
		feedbackFailed(w, doc.ID, "the draft could not be saved in the database", err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Deleted int `json:"deleted"`
	}{n}, "the draft cleared")
}

// cannotSend says, for people, why a draft is not one the CLI would take in now.
type cannotSend struct{ why string }

func (c cannotSend) Error() string { return c.why }

// linksHold returns a cannotSend when a box in replies is linked to an area its page no longer has. The CLI refuses all
// of a page's boxes for one such link, so the boxes sent with it would not be taken in. A page that isn't built has no
// areas to hold a link to; its replies go as they are.
func linksHold(folder *work.Folder, replies []json.RawMessage) error {
	for _, r := range replies {
		links, err := reply.AreaLinks(r)
		if err != nil {
			return err
		}
		for _, l := range links {
			page, err := folder.Page(l.Page)
			switch {
			case errors.Is(err, work.ErrNoPage):
				continue
			case errors.Is(err, work.ErrMalformed):
				return cannotSend{fmt.Sprintf("page %d could not be read from the WORK folder; if build is running, send again once it is done", l.Page)}
			case err != nil:
				return err
			}
			if page.Report != nil && !slices.ContainsFunc(page.Report.Areas, func(a work.Area) bool { return a.N == l.Area }) {
				return cannotSend{fmt.Sprintf("on page %d, box %s is linked to area %d, which the page no longer has: link it to something else, or take the link or the box out, and send again", l.Page, l.Box, l.Area)}
			}
		}
	}
	return nil
}

// sendDraft writes the document's draft into its WORK folder as a file `docslice answer --from` reads, and answers
// with the send, the line to paste into Claude Code, and the replies sent.
func sendDraft(w http.ResponseWriter, r *http.Request, from Documents, fb Feedback) {
	doc, ok := documentNamed(w, r, from)
	if !ok {
		return
	}
	if doc.File == "" {
		http.Error(w, "the app has no copy of this document's file, which taking replies in needs: add the file again", http.StatusConflict)
		return
	}
	folder, err := work.Open(doc.Work)
	if err != nil {
		log.Printf("document %d: %v", doc.ID, err)
		http.Error(w, "the document's WORK folder could not be opened", http.StatusInternalServerError)
		return
	}
	defer folder.Close()
	var writeErr error
	sent, replies, err := fb.SendDraft(r.Context(), doc.ID, time.Now(), func(n int, replies []json.RawMessage) (string, error) {
		if writeErr = linksHold(folder, replies); writeErr != nil {
			return "", writeErr
		}
		file, err := folder.WriteSent(n, replies)
		writeErr = err
		return file, err
	})
	var cannot cannotSend
	switch {
	case errors.As(err, &cannot):
		http.Error(w, cannot.why, http.StatusConflict)
		return
	case errors.Is(err, store.ErrNothingToSend):
		http.Error(w, "the draft is empty: there is nothing to send", http.StatusConflict)
		return
	case writeErr != nil && errors.Is(err, writeErr):
		log.Printf("send the draft of document %d: %v", doc.ID, err)
		http.Error(w, "the replies could not be written into the document's WORK folder; nothing was sent", http.StatusInternalServerError)
		return
	case err != nil:
		feedbackFailed(w, doc.ID, "the send could not be recorded in the database", err)
		return
	}
	out := struct {
		Send    sendOut    `json:"send"`
		Replies []replyOut `json:"replies"`
	}{sendOf(doc, sent), make([]replyOut, len(replies))}
	for i, rp := range replies {
		out.Replies[i] = replyOf(rp)
	}
	writeJSON(w, http.StatusCreated, out, "the send")
}
