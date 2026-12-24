package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/marromugi/docslice/app/internal/dispatch"
	"github.com/marromugi/docslice/app/internal/places"
	"github.com/marromugi/docslice/app/internal/store"
	tidystart "github.com/marromugi/docslice/app/internal/tidying"
)

// Tidies is where the server reads what tidying proposes, and keeps what the person answers.
type Tidies interface {
	Tidies(ctx context.Context) ([]store.Tidy, error)
	Tidy(ctx context.Context, id int64) (store.Tidy, error)
	AnswerTidy(ctx context.Context, id int64, answers []store.Answer, own []store.Own, now time.Time) (store.Tidy, error)
	StartTidy(ctx context.Context, folder string, docs []int64, wish string, now time.Time) (store.Tidy, error)
	DropTidy(ctx context.Context, id int64, now time.Time) error
}

// maxAnswersBody is the largest body the answers to a tidying are read from.
const maxAnswersBody = 1 << 20

type tidying struct {
	ID        int64            `json:"id"`
	Folder    string           `json:"folder"`
	Wish      string           `json:"wish"`
	State     store.TidyState  `json:"state"`
	StartedAt time.Time        `json:"startedAt"`
	Documents []document       `json:"documents"`
	Proposals []store.Proposal `json:"proposals"`
	Noticed   []store.Noticed  `json:"noticed"`
}

func tidyingOf(t store.Tidy) tidying {
	out := tidying{t.ID, t.Folder, t.Wish, t.State, t.StartedAt, []document{}, []store.Proposal{}, []store.Noticed{}}
	for _, d := range t.Documents {
		out.Documents = append(out.Documents, documentOf(d))
	}
	for _, p := range t.Proposals {
		if p.Options == nil {
			p.Options = []store.Option{}
		}
		p.Places = withWords(p.Places)
		out.Proposals = append(out.Proposals, p)
	}
	for _, n := range t.Noticed {
		n.Place = withWords([]store.Place{n.Place})[0]
		out.Noticed = append(out.Noticed, n)
	}
	return out
}

// withWords returns places with an empty list for no words, so the screen always gets lists.
func withWords(places []store.Place) []store.Place {
	out := make([]store.Place, len(places))
	for i, p := range places {
		if p.Words == nil {
			p.Words = []string{}
		}
		out[i] = p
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

// answerTidy keeps what the person answers to every proposal, and what they ask for besides, as {"answers": [...],
// "own": [...]}, hands on what there is to make, and answers with the tidying as it then stands.
func answerTidy(w http.ResponseWriter, r *http.Request, to Tidies, deliveries Deliveries) {
	id, ok := tidyNamed(w, r)
	if !ok {
		return
	}
	var in struct {
		Answers []store.Answer `json:"answers"`
		Own     []store.Own    `json:"own"`
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxAnswersBody))
	if err == nil {
		err = json.Unmarshal(body, &in)
	}
	if err != nil {
		http.Error(w, `send the answers as {"answers": [...], "own": [...]}, of at most 1 MiB`, http.StatusBadRequest)
		return
	}
	t, err := to.Tidy(r.Context(), id)
	if err == nil {
		if wrong := places.CheckOwn(t.Documents, in.Own); wrong != nil {
			log.Printf("answers to tidying %d: %v", id, wrong)
			http.Error(w, "a page that a change of your own is for is not there any more", http.StatusConflict)
			return
		}
		t, err = to.AnswerTidy(r.Context(), id, in.Answers, in.Own, time.Now())
	}
	if err == nil && t.State == store.TidyMaking {
		handTidy(r.Context(), id, deliveries)
	}
	tidyAnswered(w, id, t, err)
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
func startTidy(w http.ResponseWriter, r *http.Request, from Documents, to Tidies, deliveries Deliveries, db string) {
	var in struct {
		Folder   string `json:"folder"`
		Document int64  `json:"document"`
		Wish     string `json:"wish"`
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxAnswersBody))
	if err == nil {
		err = json.Unmarshal(body, &in)
	}
	if err != nil || (in.Folder == "") == (in.Document == 0) {
		http.Error(w, `send what to tidy as {"folder": "...", "wish": "..."} or {"document": 7, "wish": "..."}`, http.StatusBadRequest)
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
		}{nil, dispatch.TidyLine(db, target, in.Wish)}, "that nothing was started")
		return
	}
	t, _, err := tidystart.Start(r.Context(), to, docs, in.Folder, in.Wish, time.Now())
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
	h = handoff{State: now.State, Note: now.Note, Left: t.State == store.TidyLooking || t.State == store.TidyMaking}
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
func dropTidy(w http.ResponseWriter, r *http.Request, to Tidies) {
	id, ok := tidyNamed(w, r)
	if !ok {
		return
	}
	err := to.DropTidy(r.Context(), id, time.Now())
	var t store.Tidy
	if err == nil {
		t, err = to.Tidy(r.Context(), id)
	}
	tidyAnswered(w, id, t, err)
}
