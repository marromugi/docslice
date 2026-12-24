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

// written marks docs reviewed and starts a tidying of them that changed a page of the first, and one of each other.
func written(t *testing.T, s *Store, docs []Document) Tidy {
	t.Helper()
	ctx := context.Background()
	for _, d := range docs {
		if _, err := s.SetReviewed(ctx, d.ID, true); err != nil {
			t.Fatal(err)
		}
	}
	started, err := s.StartTidy(ctx, "帳票", ids(docs), "表だけ", Sonnet, tidyAt)
	if err != nil {
		t.Fatal(err)
	}
	if started.State != TidyWriting || started.Folder != "帳票" || started.Wish != "表だけ" || started.Model != Sonnet || len(started.Documents) != len(docs) {
		t.Fatalf("a tidying just started = %+v", started)
	}
	pages := []TidyPage{{Document: docs[0].ID, Page: 1, What: "見出しに", Look: []Look{{[]string{"a"}, "迷った"}}, Compared: []string{"減った"}}}
	for _, d := range docs {
		pages = append(pages, TidyPage{Document: d.ID, Page: 2, What: "x"})
	}
	got, err := s.Written(ctx, started.ID, pages, []Noticed{{Place{docs[0].ID, 1, []string{"a"}}, "合わない"}}, tidyAt)
	if err != nil {
		t.Fatal(err)
	}
	if p := got.Pages; got.State != TidyReview || len(p) != len(docs)+1 || p[1].N != 2 || p[0].What != "見出しに" || p[0].Look[0].Said != "迷った" || p[0].Compared[0] != "減った" || got.Noticed[0].Said != "合わない" {
		t.Fatalf("a tidying just written = %+v", got)
	}
	return got
}

func answers(said ...string) []Answer {
	out := []Answer{}
	for i, a := range said {
		out = append(out, Answer{N: i + 1, Answer: a, Said: map[string]string{AnswerChange: "直して"}[a]})
	}
	return out
}

func TestATidyingGoesFromStartToFinish(t *testing.T) {
	ctx, s := context.Background(), open(t, filepath.Join(t.TempDir(), "app.db"))
	docs := addNamed(t, s, "a.xlsx", "b.xlsx")
	id := written(t, s, docs).ID
	got, err := s.AnswerTidy(ctx, id, answers(AnswerChange, AnswerBack, AnswerChange), tidyAt)
	if err != nil {
		t.Fatal(err)
	}
	if p := got.Pages; got.State != TidyRedoing || p[0].Answer.Said != "直して" || p[1].Answer.Answer != AnswerBack {
		t.Fatalf("a tidying just answered = %+v", got)
	}
	if got, err = s.TidyResult(ctx, id, 1, "made", "", []string{"増えた"}, tidyAt); err != nil || got.State != TidyRedoing || got.Pages[0].Result != "made" || got.Pages[0].Compared[0] != "増えた" || got.Pages[0].What != "見出しに" {
		t.Fatalf("with one made of two = %+v, %v", got, err)
	}
	if got, err = s.TidyResult(ctx, id, 3, "undone", "言葉が落ちた", nil, tidyAt); err != nil || got.State != TidyFinished || got.Pages[2].Said != "言葉が落ちた" {
		t.Fatalf("with the last done = %+v, %v", got, err)
	}
	var state *TidyStateError
	if _, err := s.TidyResult(ctx, id, 1, "made", "", nil, tidyAt); !errors.As(err, &state) || state.State != TidyFinished {
		t.Errorf("a result after the end: %v", err)
	}
	if err := s.DropTidy(ctx, id, tidyAt); !errors.As(err, &state) {
		t.Errorf("dropping one finished: %v", err)
	}
}

func TestATidyingWithNothingLeftToMakeIsFinished(t *testing.T) {
	ctx, s := context.Background(), open(t, filepath.Join(t.TempDir(), "app.db"))
	docs := addNamed(t, s, "a.xlsx")
	first, err := s.StartTidy(ctx, "", ids(docs), "", Haiku, tidyAt)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.Written(ctx, first.ID, nil, nil, tidyAt); err != nil || got.State != TidyFinished || got.Noticed == nil {
		t.Errorf("with no page changed = %+v, %v", got, err)
	}
	id := written(t, s, docs).ID
	if got, err := s.AnswerTidy(ctx, id, answers(AnswerKeep, AnswerBack), tidyAt); err != nil || got.State != TidyFinished {
		t.Errorf("with nothing to change = %+v, %v", got, err)
	}
	if _, err := s.StartTidy(ctx, "", ids(docs), "", "opus", tidyAt); err == nil {
		t.Error("a model that writes no clean copy was taken")
	}
}

func TestAnswersThatDoNotFitAreRefusedWhole(t *testing.T) {
	ctx, s := context.Background(), open(t, filepath.Join(t.TempDir(), "app.db"))
	id := written(t, s, addNamed(t, s, "a.xlsx")).ID
	keep := Answer{N: 1, Answer: AnswerKeep}
	for name, given := range map[string][]Answer{
		"one missing":       {keep},
		"one twice":         {keep, keep},
		"one not there":     append(answers(AnswerKeep, AnswerKeep), Answer{N: 3, Answer: AnswerKeep}),
		"no such answer":    {keep, {N: 2, Answer: "yes"}},
		"a change not told": {keep, {N: 2, Answer: AnswerChange, Said: " "}},
	} {
		var wrong *AnswerError
		if _, err := s.AnswerTidy(ctx, id, given, tidyAt); !errors.As(err, &wrong) {
			t.Errorf("%s: %v, want an AnswerError", name, err)
		}
	}
	if got, err := s.Tidy(ctx, id); err != nil || got.State != TidyReview || got.Pages[0].Answer != nil {
		t.Errorf("after refused answers = %+v, %v; want it as it was", got, err)
	}
	if _, err := s.AnswerTidy(ctx, id, answers(AnswerKeep, AnswerChange), tidyAt); err != nil {
		t.Error(err)
	}
	for _, c := range []struct {
		n            int
		result, said string
	}{{3, "made", ""}, {1, "made", ""}, {2, "done", ""}, {2, "undone", ""}} {
		var wrong *AnswerError
		if _, err := s.TidyResult(ctx, id, c.n, c.result, c.said, nil, tidyAt); !errors.As(err, &wrong) {
			t.Errorf("result %+v: %v, want an AnswerError", c, err)
		}
	}
}

// A comment sent meanwhile takes the mark off: that document's pages are left as they are, the rest are not.
func TestADocumentNoLongerReviewedIsNotChanged(t *testing.T) {
	ctx, s := context.Background(), open(t, filepath.Join(t.TempDir(), "app.db"))
	docs := addNamed(t, s, "a.xlsx", "b.xlsx")
	id := written(t, s, docs).ID
	if _, err := s.SetReviewed(ctx, docs[0].ID, false); err != nil {
		t.Fatal(err)
	}
	var wrong *AnswerError
	for _, a := range []string{AnswerBack, AnswerChange} {
		if _, err := s.AnswerTidy(ctx, id, answers(a, AnswerKeep, AnswerKeep), tidyAt); !errors.As(err, &wrong) {
			t.Errorf("%s: %v, want an AnswerError", a, err)
		}
	}
	if got, err := s.AnswerTidy(ctx, id, answers(AnswerKeep, AnswerKeep, AnswerChange), tidyAt); err != nil || got.State != TidyRedoing {
		t.Errorf("a change to the other = %+v, %v", got, err)
	}
	if all, err := s.Tidies(ctx); err != nil || len(all) != 1 || all[0].ID != id || len(all[0].Pages) != 3 {
		t.Errorf("Tidies = %+v, %v", all, err)
	}
}

// A new tidying takes the place of one not reviewed yet, but not of one being changed.
func TestANewTidyingOfTheSameDocument(t *testing.T) {
	ctx, s := context.Background(), open(t, filepath.Join(t.TempDir(), "app.db"))
	docs := addNamed(t, s, "a.xlsx", "b.xlsx", "c.xlsx")
	first, other := written(t, s, docs[:2]).ID, written(t, s, docs[2:]).ID
	second := written(t, s, docs[1:2]).ID
	if got, err := s.Tidy(ctx, first); err != nil || got.State != TidyDropped {
		t.Errorf("the one before = %+v, %v; want it dropped", got, err)
	}
	if got, err := s.Tidy(ctx, other); err != nil || got.State != TidyReview {
		t.Errorf("one of another document = %+v, %v; want it as it was", got, err)
	}
	if _, err := s.AnswerTidy(ctx, second, answers(AnswerChange, AnswerKeep), tidyAt); err != nil {
		t.Fatal(err)
	}
	var busy *TidyStateError
	if _, err := s.StartTidy(ctx, "", ids(docs), "", Haiku, tidyAt); !errors.As(err, &busy) || busy.ID != second || busy.State != TidyRedoing {
		t.Errorf("starting while one is changed: %v", err)
	}
	if got, _ := s.Tidy(ctx, other); got.State != TidyReview {
		t.Errorf("a refused start left one %s", got.State)
	}
	if err := s.DropTidy(ctx, second, tidyAt); err != nil {
		t.Fatal(err)
	}
	if _, err := s.StartTidy(ctx, "", ids(docs), "", Haiku, tidyAt); err != nil {
		t.Errorf("starting once it is given up: %v", err)
	}
}

func TestATidyingFollowsItsFolderAndDocuments(t *testing.T) {
	ctx, s := context.Background(), open(t, filepath.Join(t.TempDir(), "app.db"))
	docs := addNamed(t, s, "a.xlsx", "b.xlsx")
	if _, err := s.SetFolder(ctx, docs[0].ID, "帳票"); err != nil {
		t.Fatal(err)
	}
	id := written(t, s, docs).ID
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
	if _, err := s.StartTidy(ctx, "", []int64{docs[1].ID}, "", Haiku, tidyAt); err == nil {
		t.Error("a document not there was tidied")
	}
}
