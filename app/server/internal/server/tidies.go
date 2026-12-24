package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/marromugi/docslice/app/internal/places"
	"github.com/marromugi/docslice/app/internal/store"
)

// Tidies is where the server reads what tidying proposes, and keeps what the person answers.
type Tidies interface {
	Tidies(ctx context.Context) ([]store.Tidy, error)
	Tidy(ctx context.Context, id int64) (store.Tidy, error)
	AnswerTidy(ctx context.Context, id int64, answers []store.Answer, own []store.Own, now time.Time) (store.Tidy, error)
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
// "own": [...]}, and answers with the tidying as it then stands.
func answerTidy(w http.ResponseWriter, r *http.Request, to Tidies) {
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
	tidyAnswered(w, id, t, err)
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
