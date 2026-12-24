package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// A TidyState is where a tidying stands.
type TidyState string

const (
	TidyWriting  TidyState = "writing" // the clean copy is being written
	TidyReview   TidyState = "review"  // it waits for the person's review
	TidyRedoing  TidyState = "redoing" // what the person asked for is being made
	TidyFinished TidyState = "finished"
	TidyDropped  TidyState = "dropped" // given up, or followed by another before it was reviewed
)

// The models a clean copy is written by.
const (
	Haiku  = "haiku"
	Sonnet = "sonnet"
)

// A Tidy is one tidying of the form of documents.
type Tidy struct {
	ID        int64
	Folder    string // the folder it was started for; empty when it was one document
	Wish      string // what the person asked of this one alone
	Model     string // the one that writes: Haiku or Sonnet
	State     TidyState
	StartedAt time.Time
	StoppedAt time.Time  // when Claude last had nothing more to do: it had written, all was made, or it was given up; zero before
	Documents []Document // those of it still in the database
	Noticed   []Noticed
	Pages     []TidyPage // those the clean copy changed
}

// A Place is where in a document something is: words as its page's document has them.
type Place struct {
	Document int64    `json:"document"`
	Page     int      `json:"page"`
	Words    []string `json:"words"`
}

// A Look is where the person should look, for the writer was in doubt: words of the clean copy, none for the whole page.
type Look struct {
	Words []string `json:"words"`
	Said  string   `json:"said"`
}

// A TidyPage is a page the clean copy changed, with what became of it.
type TidyPage struct {
	N        int      `json:"n"`
	Document int64    `json:"document"`
	Page     int      `json:"page"`
	What     string   `json:"what"`
	Look     []Look   `json:"look"`
	Compared []string `json:"compared"` // what it lost or gained since before, as docslice compare tells

	Answer *Answer `json:"answer"` // nil until the person answered
	Result string  `json:"result"` // made or undone, of what the person asked for; empty until then
	Said   string  `json:"said"`   // what goes with Result
}

// told is what of a TidyPage is kept as JSON.
type told struct {
	What     string   `json:"what"`
	Look     []Look   `json:"look"`
	Compared []string `json:"compared"`
}

// Noticed is something that looks wrong in the content.
type Noticed struct {
	Place
	Said string `json:"said"`
}

// What a person answers to a page.
const (
	AnswerKeep   = "keep"
	AnswerBack   = "back"   // as it was before the tidying
	AnswerChange = "change" // as Said tells
)

// An Answer is what the person decided on page N of the tidying.
type Answer struct {
	N      int    `json:"n"`
	Answer string `json:"answer"`
	Said   string `json:"said"`
}

// ErrNoTidy is returned for a tidying the database doesn't hold.
var ErrNoTidy = errors.New("no such tidying")

// A TidyStateError is returned when a tidying is not where what was asked needs it to be.
type TidyStateError struct {
	ID    int64
	State TidyState
}

func (e *TidyStateError) Error() string { return fmt.Sprintf("tidying %d is %s", e.ID, e.State) }

const tidyState = `CASE WHEN dropped_at IS NOT NULL THEN 'dropped' WHEN finished_at IS NOT NULL THEN 'finished'
	WHEN answered_at IS NOT NULL THEN 'redoing' WHEN proposed_at IS NOT NULL THEN 'review' ELSE 'writing' END`

// StartTidy records a tidying of docs, and drops those of any of them not reviewed yet. One the person's changes are made in
// is not dropped: it comes back as a *TidyStateError, and nothing is recorded.
func (s *Store) StartTidy(ctx context.Context, folder string, docs []int64, wish, model string, now time.Time) (Tidy, error) {
	if len(docs) == 0 {
		return Tidy{}, errors.New("a tidying needs a document")
	}
	if model != Haiku && model != Sonnet {
		return Tidy{}, fmt.Errorf("no clean copy is written by %q; it is %s or %s", model, Haiku, Sonnet)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Tidy{}, fmt.Errorf("start a tidying: %w", err)
	}
	defer tx.Rollback()
	at := now.UTC().Format(time.RFC3339Nano)
	of := make([]any, len(docs))
	for i, d := range docs {
		of[i] = d
	}
	with := "id IN (SELECT tidy_id FROM tidy_documents WHERE document_id IN (?" + strings.Repeat(", ?", len(docs)-1) + "))"
	var busy int64
	err = tx.QueryRowContext(ctx, "SELECT id FROM tidies WHERE "+tidyState+" = 'redoing' AND "+with+" LIMIT 1", of...).Scan(&busy)
	if err == nil {
		return Tidy{}, &TidyStateError{busy, TidyRedoing}
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Tidy{}, fmt.Errorf("start a tidying: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "UPDATE tidies SET dropped_at = ? WHERE "+tidyState+" IN ('writing', 'review') AND "+with, append([]any{at}, of...)...); err != nil {
		return Tidy{}, fmt.Errorf("start a tidying: %w", err)
	}
	res, err := tx.ExecContext(ctx, "INSERT INTO tidies (folder, wish, model, noticed, started_at) VALUES (?, ?, ?, '[]', ?)", folder, wish, model, at)
	if err != nil {
		return Tidy{}, fmt.Errorf("start a tidying: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Tidy{}, fmt.Errorf("start a tidying: %w", err)
	}
	for _, d := range docs {
		if _, err := tx.ExecContext(ctx, "INSERT INTO tidy_documents (tidy_id, document_id) VALUES (?, ?)", id, d); err != nil {
			return Tidy{}, fmt.Errorf("start a tidying of document %d: %w", d, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return Tidy{}, fmt.Errorf("start a tidying: %w", err)
	}
	return s.Tidy(ctx, id)
}

// Tidy returns tidying id, or ErrNoTidy.
func (s *Store) Tidy(ctx context.Context, id int64) (Tidy, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Tidy{}, fmt.Errorf("read tidying %d: %w", id, err)
	}
	defer tx.Rollback()
	return tidyIn(ctx, tx, id)
}

func tidyIn(ctx context.Context, tx *sql.Tx, id int64) (Tidy, error) {
	bad := func(err error) (Tidy, error) { return Tidy{}, fmt.Errorf("read tidying %d: %w", id, err) }
	t := Tidy{ID: id, Documents: []Document{}, Pages: []TidyPage{}}
	var noticed, started, proposed, finished, dropped string
	err := tx.QueryRowContext(ctx, "SELECT folder, wish, model, noticed, started_at, coalesce(proposed_at, ''), coalesce(finished_at, ''), coalesce(dropped_at, ''), "+tidyState+" FROM tidies WHERE id = ?", id).
		Scan(&t.Folder, &t.Wish, &t.Model, &noticed, &started, &proposed, &finished, &dropped, &t.State)
	if errors.Is(err, sql.ErrNoRows) {
		return Tidy{}, ErrNoTidy
	}
	if err != nil {
		return bad(err)
	}
	if t.StartedAt, err = time.Parse(time.RFC3339Nano, started); err != nil {
		return bad(err)
	}
	for _, at := range []string{proposed, finished, dropped} {
		if at == "" {
			continue
		}
		stopped, err := time.Parse(time.RFC3339Nano, at)
		if err != nil {
			return bad(err)
		}
		if stopped.After(t.StoppedAt) {
			t.StoppedAt = stopped
		}
	}
	if err := json.Unmarshal([]byte(noticed), &t.Noticed); err != nil {
		return bad(err)
	}
	docs, err := tx.QueryContext(ctx, "SELECT "+documentColumns+" FROM documents WHERE id IN (SELECT document_id FROM tidy_documents WHERE tidy_id = ?) ORDER BY id", id)
	if err != nil {
		return bad(err)
	}
	defer docs.Close()
	for docs.Next() {
		d, err := scanDocument(docs)
		if err != nil {
			return bad(err)
		}
		t.Documents = append(t.Documents, d)
	}
	if err := docs.Err(); err != nil {
		return bad(err)
	}
	rows, err := tx.QueryContext(ctx, "SELECT n, document_id, page, told, answer, coalesce(result, ''), said FROM tidy_pages WHERE tidy_id = ? ORDER BY n", id)
	if err != nil {
		return bad(err)
	}
	defer rows.Close()
	for rows.Next() {
		var p TidyPage
		var body string
		var of told
		var answer sql.NullString
		if err := rows.Scan(&p.N, &p.Document, &p.Page, &body, &answer, &p.Result, &p.Said); err != nil {
			return bad(err)
		}
		if err := json.Unmarshal([]byte(body), &of); err != nil {
			return bad(err)
		}
		p.What, p.Look, p.Compared = of.What, of.Look, of.Compared
		if answer.Valid {
			if err := json.Unmarshal([]byte(answer.String), &p.Answer); err != nil {
				return bad(err)
			}
		}
		t.Pages = append(t.Pages, p)
	}
	if err := rows.Err(); err != nil {
		return bad(err)
	}
	return t, nil
}

// Tidies lists every tidying, the one started last first.
func (s *Store) Tidies(ctx context.Context) ([]Tidy, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, fmt.Errorf("list tidyings: %w", err)
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, "SELECT id FROM tidies ORDER BY id DESC")
	if err != nil {
		return nil, fmt.Errorf("list tidyings: %w", err)
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("list tidyings: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list tidyings: %w", err)
	}
	all := make([]Tidy, len(ids))
	for i, id := range ids {
		if all[i], err = tidyIn(ctx, tx, id); err != nil {
			return nil, err
		}
	}
	return all, nil
}

// change reads tidying id, which has to be in state from, lets do write what changes, and returns it as it then stands.
func (s *Store) change(ctx context.Context, id int64, from TidyState, do func(*sql.Tx, Tidy) error) (Tidy, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Tidy{}, fmt.Errorf("change tidying %d: %w", id, err)
	}
	defer tx.Rollback()
	t, err := tidyIn(ctx, tx, id)
	if err != nil {
		return Tidy{}, err
	}
	if t.State != from {
		return Tidy{}, &TidyStateError{id, t.State}
	}
	if err := do(tx, t); err != nil {
		return Tidy{}, err
	}
	if t, err = tidyIn(ctx, tx, id); err != nil {
		return Tidy{}, err
	}
	if err := tx.Commit(); err != nil {
		return Tidy{}, fmt.Errorf("change tidying %d: %w", id, err)
	}
	return t, nil
}

// Written records the pages that the clean copy of tidying id changed, numbered from 1 in the order given. With none it is
// finished. One of a document whose reviewed mark was taken off since is an *AnswerError.
func (s *Store) Written(ctx context.Context, id int64, pages []TidyPage, noticed []Noticed, now time.Time) (Tidy, error) {
	return s.change(ctx, id, TidyWriting, func(tx *sql.Tx, t Tidy) error {
		if noticed == nil {
			noticed = []Noticed{}
		}
		seen, err := json.Marshal(noticed)
		if err != nil {
			return err
		}
		for i, p := range pages {
			if err := stillReviewed(t, p.Document); err != nil {
				return err
			}
			body, err := json.Marshal(told{p.What, p.Look, p.Compared})
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO tidy_pages (tidy_id, n, document_id, page, told) VALUES (?, ?, ?, ?, ?)", id, i+1, p.Document, p.Page, string(body)); err != nil {
				return fmt.Errorf("record page %d of document %d: %w", p.Page, p.Document, err)
			}
		}
		at := now.UTC().Format(time.RFC3339Nano)
		var finished any
		if len(pages) == 0 {
			finished = at
		}
		_, err = tx.ExecContext(ctx, "UPDATE tidies SET noticed = ?, proposed_at = ?, finished_at = ? WHERE id = ?", string(seen), at, finished, id)
		return err
	})
}

// AnswerTidy records what the person decided on every page of tidying id. With nothing to change it is finished. A page
// to put back or to change, of a document whose reviewed mark was taken off since, is an *AnswerError.
func (s *Store) AnswerTidy(ctx context.Context, id int64, answers []Answer, now time.Time) (Tidy, error) {
	return s.change(ctx, id, TidyReview, func(tx *sql.Tx, t Tidy) error {
		if err := checkAnswers(t, answers); err != nil {
			return err
		}
		redoing := false
		for _, a := range answers {
			redoing = redoing || a.Answer == AnswerChange
			b, err := json.Marshal(a)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "UPDATE tidy_pages SET answer = ? WHERE tidy_id = ? AND n = ?", string(b), id, a.N); err != nil {
				return fmt.Errorf("record the answer to %d: %w", a.N, err)
			}
		}
		at := now.UTC().Format(time.RFC3339Nano)
		var finished any
		if !redoing {
			finished = at
		}
		_, err := tx.ExecContext(ctx, "UPDATE tidies SET answered_at = ?, finished_at = ? WHERE id = ?", at, finished, id)
		return err
	})
}

// An AnswerError says what is wrong with the answers to a tidying.
type AnswerError struct{ What string }

func (e *AnswerError) Error() string { return e.What }

// stillReviewed is an *AnswerError when document id of t lost its reviewed mark. One deleted is passed over.
func stillReviewed(t Tidy, id int64) error {
	for _, d := range t.Documents {
		if d.ID == id && !d.Reviewed {
			return &AnswerError{fmt.Sprintf("%s is no longer marked reviewed", d.Name)}
		}
	}
	return nil
}

func checkAnswers(t Tidy, answers []Answer) error {
	byN := map[int]Answer{}
	for _, a := range answers {
		if _, twice := byN[a.N]; twice {
			return &AnswerError{fmt.Sprintf("%d is answered twice", a.N)}
		}
		byN[a.N] = a
	}
	for _, p := range t.Pages {
		a, ok := byN[p.N]
		delete(byN, p.N)
		switch {
		case !ok:
			return &AnswerError{fmt.Sprintf("%d has no answer", p.N)}
		case a.Answer != AnswerKeep && a.Answer != AnswerBack && a.Answer != AnswerChange:
			return &AnswerError{fmt.Sprintf("%d is answered %q, not keep, back or change", p.N, a.Answer)}
		case a.Answer == AnswerChange && strings.TrimSpace(a.Said) == "":
			return &AnswerError{fmt.Sprintf("%d is to be changed, without saying how", p.N)}
		}
		if a.Answer != AnswerKeep {
			if err := stillReviewed(t, p.Document); err != nil {
				return err
			}
		}
	}
	for n := range byN {
		return &AnswerError{fmt.Sprintf("there is no %d", n)}
	}
	return nil
}

// TidyResult records what became of the change the person asked for on page n of tidying id: made, or undone with why; and
// what the page as it now is lost or gained. With the last of them the tidying is finished.
func (s *Store) TidyResult(ctx context.Context, id int64, n int, result, said string, compared []string, now time.Time) (Tidy, error) {
	return s.change(ctx, id, TidyRedoing, func(tx *sql.Tx, t Tidy) error {
		i := slices.IndexFunc(t.Pages, func(p TidyPage) bool { return p.N == n })
		switch {
		case i < 0:
			return &AnswerError{fmt.Sprintf("there is no %d", n)}
		case t.Pages[i].Answer.Answer != AnswerChange:
			return &AnswerError{fmt.Sprintf("no change was asked for on %d", n)}
		case result != "made" && result != "undone":
			return &AnswerError{fmt.Sprintf("%q is neither made nor undone", result)}
		case result == "undone" && strings.TrimSpace(said) == "":
			return &AnswerError{"undone needs why"}
		}
		p := t.Pages[i]
		body, err := json.Marshal(told{p.What, p.Look, compared})
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE tidy_pages SET told = ?, result = ?, said = ? WHERE tidy_id = ? AND n = ?", string(body), result, said, id, n); err != nil {
			return fmt.Errorf("record what became of %d: %w", n, err)
		}
		for _, p := range t.Pages {
			if p.N != n && p.Answer.Answer == AnswerChange && p.Result == "" {
				return nil
			}
		}
		_, err = tx.ExecContext(ctx, "UPDATE tidies SET finished_at = ? WHERE id = ?", now.UTC().Format(time.RFC3339Nano), id)
		return err
	})
}

// DropTidy gives up tidying id. One finished or dropped already is a *TidyStateError.
func (s *Store) DropTidy(ctx context.Context, id int64, now time.Time) error {
	t, err := s.Tidy(ctx, id)
	if err != nil {
		return err
	}
	if t.State == TidyFinished || t.State == TidyDropped {
		return &TidyStateError{id, t.State}
	}
	_, err = s.change(ctx, id, t.State, func(tx *sql.Tx, _ Tidy) error {
		_, err := tx.ExecContext(ctx, "UPDATE tidies SET dropped_at = ? WHERE id = ?", now.UTC().Format(time.RFC3339Nano), id)
		return err
	})
	return err
}
