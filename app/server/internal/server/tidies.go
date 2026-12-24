package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/marromugi/docslice/app/internal/dispatch"
	"github.com/marromugi/docslice/app/internal/store"
	tidystart "github.com/marromugi/docslice/app/internal/tidying"
	written "github.com/marromugi/docslice/internal/document"
	"github.com/marromugi/docslice/internal/review"
)

// Tidies is where the server reads what tidying wrote, and keeps what the person answers.
type Tidies interface {
	Tidies(ctx context.Context) ([]store.Tidy, error)
	Tidy(ctx context.Context, id int64) (store.Tidy, error)
	AnswerTidy(ctx context.Context, id int64, answers []store.Answer, now time.Time) (store.Tidy, error)
	StartTidy(ctx context.Context, folder string, docs []int64, wish, model string, now time.Time) (store.Tidy, error)
	DropTidy(ctx context.Context, id int64, now time.Time) error
}

// maxAnswersBody is the largest body the answers to a tidying are read from.
const maxAnswersBody = 1 << 20

type tidying struct {
	ID        int64            `json:"id"`
	Folder    string           `json:"folder"`
	Wish      string           `json:"wish"`
	Model     string           `json:"model"`
	State     store.TidyState  `json:"state"`
	StartedAt time.Time        `json:"startedAt"`
	Documents []document       `json:"documents"`
	Pages     []store.TidyPage `json:"pages"`
	Noticed   []store.Noticed  `json:"noticed"`
}

func tidyingOf(t store.Tidy) tidying {
	out := tidying{t.ID, t.Folder, t.Wish, t.Model, t.State, t.StartedAt, []document{}, []store.TidyPage{}, []store.Noticed{}}
	for _, d := range t.Documents {
		out.Documents = append(out.Documents, documentOf(d))
	}
	for _, p := range t.Pages {
		look := make([]store.Look, len(p.Look))
		for i, l := range p.Look {
			if look[i] = l; l.Words == nil {
				look[i].Words = []string{}
			}
		}
		if p.Look = look; p.Compared == nil {
			p.Compared = []string{}
		}
		out.Pages = append(out.Pages, p)
	}
	for _, n := range t.Noticed {
		if n.Words == nil {
			n.Words = []string{}
		}
		out.Noticed = append(out.Noticed, n)
	}
	return out
}

// listTidies answers with every tidying but those given up, the one started last first.
func listTidies(w http.ResponseWriter, r *http.Request, from Tidies) {
	all, err := from.Tidies(r.Context())
	if err != nil {
		log.Printf("list tidyings: %v", err)
		http.Error(w, "the tidyings could not be read from the database", http.StatusInternalServerError)
		return
	}
	out := []tidying{}
	for _, t := range all {
		if t.State != store.TidyDropped {
			out = append(out, tidyingOf(t))
		}
	}
	writeJSON(w, http.StatusOK, struct {
		Tidies []tidying `json:"tidies"`
	}{out}, "the tidyings")
}

// tidyAnswered answers with t, or with what err says of tidying id.
func tidyAnswered(w http.ResponseWriter, id int64, t store.Tidy, err error) {
	var state *store.TidyStateError
	var wrong *store.AnswerError
	switch {
	case errors.Is(err, store.ErrNoTidy):
		http.Error(w, "there is no such tidying", http.StatusNotFound)
	case errors.As(err, &state):
		http.Error(w, "this tidying is "+string(state.State)+" already", http.StatusConflict)
	case errors.As(err, &wrong):
		http.Error(w, wrong.What, http.StatusConflict)
	case err != nil:
		log.Printf("tidying %d: %v", id, err)
		http.Error(w, "the tidying could not be read or saved in the database", http.StatusInternalServerError)
	default:
		writeJSON(w, http.StatusOK, struct {
			Tidy tidying `json:"tidy"`
		}{tidyingOf(t)}, "the tidying")
	}
}

// tidyNamed returns the ID in the request's path; on false it has answered 404.
func tidyNamed(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "there is no such tidying", http.StatusNotFound)
	}
	return id, err == nil
}

func oneTidy(w http.ResponseWriter, r *http.Request, from Tidies) {
	if id, ok := tidyNamed(w, r); ok {
		t, err := from.Tidy(r.Context(), id)
		tidyAnswered(w, id, t, err)
	}
}

// answerTidy keeps what the person answers to every page, as {"answers": [...]}, puts back what they want as it was, hands
// on what there is to make, and answers with the tidying as it then stands.
func answerTidy(w http.ResponseWriter, r *http.Request, to Tidies, cli tidystart.CLI, deliveries Deliveries) {
	id, ok := tidyNamed(w, r)
	if !ok {
		return
	}
	var in struct {
		Answers []store.Answer `json:"answers"`
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxAnswersBody))
	if err == nil {
		err = json.Unmarshal(body, &in)
	}
	if err != nil {
		http.Error(w, `send the answers as {"answers": [...]}, of at most 1 MiB`, http.StatusBadRequest)
		return
	}
	t, err := tidystart.Answer(r.Context(), to, cli, id, in.Answers, time.Now())
	if t.State == store.TidyRedoing {
		handTidy(r.Context(), id, deliveries)
	}
	if err != nil && t.ID != 0 { // recorded, and the pages not all put back
		log.Printf("tidying %d: %v", id, err)
		http.Error(w, "the answers were kept, but not every page could be put back; its earlier version is in the WORK folder, in pN/work", http.StatusInternalServerError)
		return
	}
	tidyAnswered(w, id, t, err)
}

// pageBefore answers with a page's document as it was before a tidying.
func pageBefore(w http.ResponseWriter, r *http.Request, from Documents) {
	doc, page, ok := pageNamed(w, r, from)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("tidy"), 10, 64)
	if err != nil {
		http.Error(w, "there is no such tidying", http.StatusNotFound)
		return
	}
	text, err := os.ReadFile(tidystart.Before(doc.Work, page, id))
	if errors.Is(err, fs.ErrNotExist) {
		http.Error(w, "the page was not kept before that tidying", http.StatusNotFound)
		return
	}
	if err != nil {
		unread(w, doc, err)
		return
	}
	n := written.ReadNotes(strings.ReplaceAll(string(text), "\r\n", "\n"))
	v := review.View{Written: true, Body: n.Body, Notes: []review.Note{}, Spots: [][]review.Spot{}, Places: map[string]review.Spot{}, Comments: []review.Comment{}, Asked: []review.Question{}}
	for _, name := range n.Names {
		v.Notes = append(v.Notes, review.Note{Line: n.At[name], Text: strings.TrimSpace(n.Said[name])})
	}
	writeJSON(w, http.StatusOK, struct {
		View review.View `json:"view"`
	}{v}, "a page before a tidying")
}

// handTidy hands on what there is to do for tidying id, and reports whether it was queued. A failure is logged: the
// screen shows that nothing is at work on it, and lets the person hand it on again.
func handTidy(ctx context.Context, id int64, deliveries Deliveries) bool {
	queued, err := deliveries.Tidy(ctx, id)
	if err != nil {
		log.Printf("tidying %d: hand it on: %v", id, err)
	}
	return queued && err == nil
}

// startTidy starts tidying the documents of a folder, {"folder": "...", "wish": "..."}, or one document, {"document": 7,
// "wish": ""}, and hands it on. It answers with the tidying, or, when herdr takes no work, with
// null and the line the person starts it with in Claude Code: nothing is started then.
func startTidy(w http.ResponseWriter, r *http.Request, from Documents, to Tidies, cli tidystart.CLI, deliveries Deliveries, db string) {
	var in struct {
		Folder   string `json:"folder"`
		Document int64  `json:"document"`
		Wish     string `json:"wish"`
		Model    string `json:"model"`
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxAnswersBody))
	if err == nil {
		err = json.Unmarshal(body, &in)
	}
	if in.Model == "" {
		in.Model = store.Haiku
	}
	if err != nil || (in.Folder == "") == (in.Document == 0) || in.Model != store.Haiku && in.Model != store.Sonnet {
		http.Error(w, `send what to tidy as {"folder": "...", "wish": "..."} or {"document": 7, "wish": "..."}, with "model": "haiku" or "sonnet"`, http.StatusBadRequest)
		return
	}
	docs, err := from.Documents(r.Context())
	if err != nil {
		tidyAnswered(w, 0, store.Tidy{}, err)
		return
	}
	docs = slices.DeleteFunc(slices.Clone(docs), func(d store.Document) bool {
		return in.Folder != "" && d.Folder != in.Folder || in.Document != 0 && d.ID != in.Document
	})
	if len(docs) == 0 {
		http.Error(w, "there is no such folder or document any more", http.StatusNotFound)
		return
	}
	takes, err := deliveries.Takes(r.Context())
	if err != nil {
		log.Printf("ask whether herdr takes a tidying: %v", err)
	}
	if !takes {
		target := in.Folder
		if target == "" {
			target = docs[0].Work
		}
		writeJSON(w, http.StatusOK, struct {
			Tidy    *tidying `json:"tidy"`
			Command string   `json:"command"`
		}{nil, dispatch.TidyLine(db, target, in.Wish, in.Model)}, "that nothing was started")
		return
	}
	t, _, err := tidystart.Start(r.Context(), to, cli, docs, in.Folder, in.Wish, in.Model, time.Now())
	var none *tidystart.NoneError
	if errors.As(err, &none) {
		http.Error(w, none.Error(), http.StatusConflict)
		return
	}
	var busy *store.TidyStateError
	if errors.As(err, &busy) {
		http.Error(w, "one of these documents is in a tidying whose changes are being made; let it finish, or give it up on its page", http.StatusConflict)
		return
	}
	if err == nil {
		handTidy(r.Context(), t.ID, deliveries)
	}
	tidyAnswered(w, t.ID, t, err)
}

// tidyHandoffOf reads where the tidying the request names stands with herdr. On false it has answered the request.
func tidyHandoffOf(w http.ResponseWriter, r *http.Request, from Tidies, deliveries Deliveries) (id int64, h handoff, ok bool) {
	id, ok = tidyNamed(w, r)
	if !ok {
		return 0, handoff{}, false
	}
	t, err := from.Tidy(r.Context(), id)
	if err != nil {
		tidyAnswered(w, id, t, err)
		return 0, handoff{}, false
	}
	now, err := deliveries.TidyHandoff(r.Context(), id)
	if err != nil {
		log.Printf("tidying %d: read its pane: %v", id, err)
		http.Error(w, "herdr could not be asked about the tidying's pane", http.StatusBadGateway)
		return 0, handoff{}, false
	}
	h = handoff{State: now.State, Note: now.Note, Left: t.State == store.TidyWriting || t.State == store.TidyRedoing}
	h.Again = h.Left && !h.State.Busy() && h.State != dispatch.PaneAway && h.State != paneOff
	return id, h, true
}

func tidyHandoff(w http.ResponseWriter, r *http.Request, from Tidies, deliveries Deliveries, db string) {
	if id, h, ok := tidyHandoffOf(w, r, from, deliveries); ok {
		writeJSON(w, http.StatusOK, struct {
			handoff
			Command string `json:"command"` // the line that carries it on in a Claude Code of the person's
		}{h, dispatch.TidyOnLine(db, id)}, "the tidying's pane")
	}
}

// handTidyAgain hands a tidying on once more, when Claude has something to do for it and no job of it is on its way.
func handTidyAgain(w http.ResponseWriter, r *http.Request, from Tidies, deliveries Deliveries) {
	id, h, ok := tidyHandoffOf(w, r, from, deliveries)
	if !ok {
		return
	}
	if !h.Again {
		http.Error(w, "there is nothing to hand to herdr again", http.StatusConflict)
		return
	}
	if !handTidy(r.Context(), id, deliveries) {
		http.Error(w, "herdr did not take the tidying; see that it is running", http.StatusConflict)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Queued bool `json:"queued"`
	}{true}, "that the tidying was handed on")
}

// dropTidy gives a tidying up.
func dropTidy(w http.ResponseWriter, r *http.Request, to Tidies, cli tidystart.CLI) {
	id, ok := tidyNamed(w, r)
	if !ok {
		return
	}
	t, err := tidystart.Drop(r.Context(), to, cli, id, time.Now())
	tidyAnswered(w, id, t, err)
}
