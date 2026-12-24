package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

var tidyAt = time.Date(2026, 12, 24, 3, 0, 0, 0, time.UTC)

func ids(docs []Document) []int64 {
	out := []int64{}
	for _, d := range docs {
		out = append(out, d.ID)
	}
	return out
}

// proposed marks docs reviewed and starts a tidying of them with two proposals: one at two places, and one with two options.
func proposed(t *testing.T, s *Store, docs []Document) Tidy {
	t.Helper()
	ctx := context.Background()
	for _, d := range docs {
		if _, err := s.SetReviewed(ctx, d.ID, true); err != nil {
			t.Fatal(err)
		}
	}
	started, err := s.StartTidy(ctx, "帳票", ids(docs), "表だけ", tidyAt)
	if err != nil {
		t.Fatal(err)
	}
	if started.State != TidyLooking || started.Folder != "帳票" || started.Wish != "表だけ" || len(started.Documents) != len(docs) {
		t.Fatalf("a tidying just started = %+v", started)
	}
	place := Place{docs[0].ID, 1, []string{"a"}}
	got, err := s.Propose(ctx, started.ID, []Proposal{
		{What: "見出しに", Why: "w", Places: []Place{place, place}},
		{What: "揃える", Why: "w", Options: []Option{{Name: "A"}, {Name: "B"}}, Places: []Place{place}},
	}, []Noticed{{place, "合わない"}}, tidyAt)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != TidyProposed || len(got.Proposals) != 2 || got.Proposals[1].N != 2 || got.Proposals[1].Options[1].Name != "B" || got.Noticed[0].Said != "合わない" || got.Noticed[0].Words[0] != "a" {
		t.Fatalf("a tidying just proposed = %+v", got)
	}
	return got
}

func TestATidyingGoesFromStartToFinish(t *testing.T) {
	ctx, s := context.Background(), open(t, filepath.Join(t.TempDir(), "app.db"))
	docs := addNamed(t, s, "a.xlsx", "b.xlsx")
	id := proposed(t, s, docs).ID
	got, err := s.AnswerTidy(ctx, id, []Answer{{N: 1, Answer: AnswerMake, Except: []int{2}}, {N: 2, Answer: AnswerSkip}}, []Own{{Said: "題名も"}}, tidyAt)
	if err != nil {
		t.Fatal(err)
	}
	if p := got.Proposals; got.State != TidyMaking || len(p) != 3 || p[0].Answer.Except[0] != 2 || p[1].Answer.Answer != AnswerSkip || !p[2].Own || p[2].What != "題名も" || p[2].Answer.Answer != AnswerMake {
		t.Fatalf("a tidying just answered = %+v", got)
	}
	if got, err = s.TidyResult(ctx, id, 1, "made", "", tidyAt); err != nil || got.State != TidyMaking || got.Proposals[0].Result != "made" {
		t.Fatalf("with one made of two = %+v, %v", got, err)
	}
	if got, err = s.TidyResult(ctx, id, 3, "undone", "言葉が落ちた", tidyAt); err != nil || got.State != TidyFinished || got.Proposals[2].Said != "言葉が落ちた" {
		t.Fatalf("with the last done = %+v, %v", got, err)
	}
	var state *TidyStateError
	if _, err := s.TidyResult(ctx, id, 1, "made", "", tidyAt); !errors.As(err, &state) || state.State != TidyFinished {
		t.Errorf("a result after the end: %v", err)
	}
	if err := s.DropTidy(ctx, id, tidyAt); !errors.As(err, &state) {
		t.Errorf("dropping one finished: %v", err)
	}
}

func TestATidyingWithNothingToMakeIsFinished(t *testing.T) {
	ctx, s := context.Background(), open(t, filepath.Join(t.TempDir(), "app.db"))
	docs := addNamed(t, s, "a.xlsx")
	first, err := s.StartTidy(ctx, "", ids(docs), "", tidyAt)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.Propose(ctx, first.ID, nil, nil, tidyAt); err != nil || got.State != TidyFinished || got.Noticed == nil {
		t.Errorf("with no proposal = %+v, %v", got, err)
	}
	id := proposed(t, s, docs).ID
	if got, err := s.AnswerTidy(ctx, id, []Answer{{N: 1, Answer: AnswerSkip}, {N: 2, Answer: AnswerSkip}}, nil, tidyAt); err != nil || got.State != TidyFinished {
		t.Errorf("with all skipped = %+v, %v", got, err)
	}
}

func TestAnswersThatDoNotFitAreRefusedWhole(t *testing.T) {
	ctx, s := context.Background(), open(t, filepath.Join(t.TempDir(), "app.db"))
	docs := addNamed(t, s, "a.xlsx", "b.xlsx")
	id := proposed(t, s, docs[:1]).ID
	ok1, ok2 := Answer{N: 1, Answer: AnswerMake}, Answer{N: 2, Answer: AnswerMake, Option: 1}
	for name, c := range map[string]struct {
		answers []Answer
		own     []Own
	}{
		"one missing":            {answers: []Answer{ok1}},
		"one twice":              {answers: []Answer{ok1, ok1, ok2}},
		"one not proposed":       {answers: []Answer{ok1, ok2, {N: 3, Answer: AnswerSkip}}},
		"no such answer":         {answers: []Answer{{N: 1, Answer: "yes"}, ok2}},
		"no option taken":        {answers: []Answer{ok1, {N: 2, Answer: AnswerMake}}},
		"no such option":         {answers: []Answer{ok1, {N: 2, Answer: AnswerMake, Option: 3}}},
		"a change not told":      {answers: []Answer{{N: 1, Answer: AnswerChange, Said: " "}, ok2}},
		"no such place":          {answers: []Answer{{N: 1, Answer: AnswerMake, Except: []int{3}}, ok2}},
		"every place left out":   {answers: []Answer{{N: 1, Answer: AnswerMake, Except: []int{2, 1, 1}}, ok2}},
		"one's own says nothing": {answers: []Answer{ok1, ok2}, own: []Own{{Said: ""}}},
		"one's own elsewhere":    {answers: []Answer{ok1, ok2}, own: []Own{{Said: "x", Places: []Place{{Document: docs[1].ID, Page: 1}}}}},
	} {
		var wrong *AnswerError
		if _, err := s.AnswerTidy(ctx, id, c.answers, c.own, tidyAt); !errors.As(err, &wrong) {
			t.Errorf("%s: %v, want an AnswerError", name, err)
		}
	}
	if got, err := s.Tidy(ctx, id); err != nil || got.State != TidyProposed || got.Proposals[0].Answer != nil || len(got.Proposals) != 2 {
		t.Errorf("after refused answers = %+v, %v; want it as it was", got, err)
	}
	if _, err := s.AnswerTidy(ctx, id, []Answer{ok1, ok2}, nil, tidyAt); err != nil {
		t.Error(err)
	}
	for _, c := range []struct {
		n            int
		result, said string
	}{{3, "made", ""}, {1, "done", ""}, {1, "undone", ""}} {
		var wrong *AnswerError
		if _, err := s.TidyResult(ctx, id, c.n, c.result, c.said, tidyAt); !errors.As(err, &wrong) {
			t.Errorf("result %+v: %v, want an AnswerError", c, err)
		}
	}
}

// A comment sent while the proposals wait takes the mark off: what lies in that document is not taken, the rest is.
func TestADocumentNoLongerReviewedIsNotTaken(t *testing.T) {
	ctx, s := context.Background(), open(t, filepath.Join(t.TempDir(), "app.db"))
	docs := addNamed(t, s, "a.xlsx", "b.xlsx")
	id := proposed(t, s, docs).ID
	if _, err := s.SetReviewed(ctx, docs[0].ID, false); err != nil {
		t.Fatal(err)
	}
	skip := []Answer{{N: 1, Answer: AnswerSkip}, {N: 2, Answer: AnswerSkip}}
	onA, onB := []Own{{Said: "x", Places: []Place{{Document: docs[0].ID, Page: 1}}}}, []Own{{Said: "x", Places: []Place{{Document: docs[1].ID, Page: 1}}}}
	var wrong *AnswerError
	if _, err := s.AnswerTidy(ctx, id, []Answer{{N: 1, Answer: AnswerMake}, skip[1]}, nil, tidyAt); !errors.As(err, &wrong) {
		t.Errorf("taking a change to it: %v, want an AnswerError", err)
	}
	if _, err := s.AnswerTidy(ctx, id, skip, onA, tidyAt); !errors.As(err, &wrong) {
		t.Errorf("asking for a change to it: %v, want an AnswerError", err)
	}
	if got, err := s.AnswerTidy(ctx, id, skip, onB, tidyAt); err != nil || got.State != TidyMaking {
		t.Errorf("a change to the other = %+v, %v", got, err)
	}
	if all, err := s.Tidies(ctx); err != nil || len(all) != 1 || all[0].ID != id || len(all[0].Proposals) != 3 {
		t.Errorf("Tidies = %+v, %v", all, err)
	}
}

// A new tidying takes the place of one not answered yet, but not of one being made.
func TestANewTidyingOfTheSameDocument(t *testing.T) {
	ctx, s := context.Background(), open(t, filepath.Join(t.TempDir(), "app.db"))
	docs := addNamed(t, s, "a.xlsx", "b.xlsx", "c.xlsx")
	first, other := proposed(t, s, docs[:2]).ID, proposed(t, s, docs[2:]).ID
	second := proposed(t, s, docs[1:2]).ID
	if got, err := s.Tidy(ctx, first); err != nil || got.State != TidyDropped {
		t.Errorf("the one before = %+v, %v; want it dropped", got, err)
	}
	if got, err := s.Tidy(ctx, other); err != nil || got.State != TidyProposed {
		t.Errorf("one of another document = %+v, %v; want it as it was", got, err)
	}
	if _, err := s.AnswerTidy(ctx, second, []Answer{{N: 1, Answer: AnswerMake}, {N: 2, Answer: AnswerSkip}}, nil, tidyAt); err != nil {
		t.Fatal(err)
	}
	var busy *TidyStateError
	if _, err := s.StartTidy(ctx, "", ids(docs), "", tidyAt); !errors.As(err, &busy) || busy.ID != second || busy.State != TidyMaking {
		t.Errorf("starting while one is made: %v", err)
	}
	if got, _ := s.Tidy(ctx, other); got.State != TidyProposed {
		t.Errorf("a refused start left one %s", got.State)
	}
	if err := s.DropTidy(ctx, second, tidyAt); err != nil {
		t.Fatal(err)
	}
	if _, err := s.StartTidy(ctx, "", ids(docs), "", tidyAt); err != nil {
		t.Errorf("starting once it is given up: %v", err)
	}
}

func TestATidyingFollowsItsFolderAndDocuments(t *testing.T) {
	ctx, s := context.Background(), open(t, filepath.Join(t.TempDir(), "app.db"))
	docs := addNamed(t, s, "a.xlsx", "b.xlsx")
	if _, err := s.SetFolder(ctx, docs[0].ID, "帳票"); err != nil {
		t.Fatal(err)
	}
	id := proposed(t, s, docs).ID
	if _, err := s.RenameFolder(ctx, "帳票", "様式"); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, docs[1].ID); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Tidy(ctx, id); err != nil || got.Folder != "様式" || len(got.Documents) != 1 || got.Documents[0].ID != docs[0].ID {
		t.Errorf("after a rename and a delete = %+v, %v", got, err)
	}
	if _, err := s.Tidy(ctx, id+1); !errors.Is(err, ErrNoTidy) {
		t.Errorf("no such tidying: %v", err)
	}
	if _, err := s.StartTidy(ctx, "", []int64{docs[1].ID}, "", tidyAt); err == nil {
		t.Error("a document not there was tidied")
	}
}

func TestNothingIsProposedForADocumentNoLongerReviewed(t *testing.T) {
	ctx, s := context.Background(), open(t, filepath.Join(t.TempDir(), "app.db"))
	docs := addNamed(t, s, "a.xlsx", "b.xlsx")
	for _, d := range docs {
		if _, err := s.SetReviewed(ctx, d.ID, true); err != nil {
			t.Fatal(err)
		}
	}
	started, err := s.StartTidy(ctx, "", ids(docs), "", tidyAt)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetReviewed(ctx, docs[0].ID, false); err != nil {
		t.Fatal(err)
	}
	about := func(id int64) []Proposal {
		return []Proposal{{What: "x", Places: []Place{{Document: id, Page: 1}}}}
	}
	var wrong *AnswerError
	if _, err := s.Propose(ctx, started.ID, about(docs[0].ID), nil, tidyAt); !errors.As(err, &wrong) {
		t.Errorf("proposing for it: %v, want an AnswerError", err)
	}
	if got, err := s.Propose(ctx, started.ID, about(docs[1].ID), nil, tidyAt); err != nil || got.State != TidyProposed {
		t.Errorf("proposing for the other = %+v, %v", got, err)
	}
}
