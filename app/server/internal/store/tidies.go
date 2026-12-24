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
	TidyLooking  TidyState = "looking"  // proposals are being made
	TidyProposed TidyState = "proposed" // they wait for the person's answer
	TidyMaking   TidyState = "making"   // what the person took is being made
	TidyFinished TidyState = "finished"
	TidyDropped  TidyState = "dropped" // given up, or followed by another before it was answered
)

// A Tidy is one tidying of the form of documents.
type Tidy struct {
	ID        int64
	Folder    string // the folder it was started for; empty when it was one document
	Wish      string // what the person asked of this one alone
	State     TidyState
	StartedAt time.Time
	StoppedAt time.Time  // when Claude last had nothing more to do: it proposed, all was made, or it was given up; zero before
	Documents []Document // those of it still in the database
	Noticed   []Noticed
	Proposals []Proposal
}

// A Place is where in a document something is: words as its page's document has them.
type Place struct {
	Document int64    `json:"document"`
	Page     int      `json:"page"`
	Words    []string `json:"words"`
}

// An Option is one way to make a proposal that leaves the person a choice.
type Option struct {
	Name    string `json:"name"`
	Note    string `json:"note"` // what else comes with it, such as words there are fewer of; empty for none
	Example string `json:"example"`
}

// A Proposal is one change of form, wherever it is to be made, with what became of it.
type Proposal struct {
	N       int      `json:"n"`
	What    string   `json:"what"`
	Why     string   `json:"why"`
	Note    string   `json:"note"`    // as an Option's
	Example string   `json:"example"` // a few lines as they would be, in Markdown
	Options []Option `json:"options"`
	Places  []Place  `json:"places"`
	Own     bool     `json:"own"` // the person added it themselves

	Answer *Answer `json:"answer"` // nil until the person answered
	Result string  `json:"result"` // made or undone; empty until then, and for one skipped
	Said   string  `json:"said"`   // what goes with Result
}

// Noticed is something that looks wrong in the content.
type Noticed struct {
	Place
	Said string `json:"said"`
}

// What a person answers to a proposal.
const (
	AnswerMake   = "make"
	AnswerSkip   = "skip"
	AnswerChange = "change" // make it, but as Said tells
)

// An Answer is what the person decided on proposal N.
type Answer struct {
	N      int    `json:"n"`
	Answer string `json:"answer"`
	Option int    `json:"option"` // the option taken, from 1; 0 when there is none to take
	Except []int  `json:"except"` // the places to leave as they are, from 1
	Said   string `json:"said"`
}

// An Own is a change the person asks for that nothing proposed.
type Own struct {
	Said   string  `json:"said"`
	Places []Place `json:"places"` // with no words, a whole page; none when the person did not say where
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
	WHEN answered_at IS NOT NULL THEN 'making' WHEN proposed_at IS NOT NULL THEN 'proposed' ELSE 'looking' END`

// StartTidy records a tidying of docs, and drops those of any of them not answered yet. One whose changes are being made
// is not dropped: it comes back as a *TidyStateError, and nothing is recorded.
func (s *Store) StartTidy(ctx context.Context, folder string, docs []int64, wish string, now time.Time) (Tidy, error) {
	if len(docs) == 0 {
		return Tidy{}, errors.New("a tidying needs a document")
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
	err = tx.QueryRowContext(ctx, "SELECT id FROM tidies WHERE "+tidyState+" = 'making' AND "+with+" LIMIT 1", of...).Scan(&busy)
	if err == nil {
		return Tidy{}, &TidyStateError{busy, TidyMaking}
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Tidy{}, fmt.Errorf("start a tidying: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "UPDATE tidies SET dropped_at = ? WHERE "+tidyState+" IN ('looking', 'proposed') AND "+with, append([]any{at}, of...)...); err != nil {
		return Tidy{}, fmt.Errorf("start a tidying: %w", err)
	}
	res, err := tx.ExecContext(ctx, "INSERT INTO tidies (folder, wish, noticed, started_at) VALUES (?, ?, '[]', ?)", folder, wish, at)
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
	t := Tidy{ID: id, Documents: []Document{}, Proposals: []Proposal{}}
	var noticed, started, proposed, finished, dropped string
	err := tx.QueryRowContext(ctx, "SELECT folder, wish, noticed, started_at, coalesce(proposed_at, ''), coalesce(finished_at, ''), coalesce(dropped_at, ''), "+tidyState+" FROM tidies WHERE id = ?", id).
		Scan(&t.Folder, &t.Wish, &noticed, &started, &proposed, &finished, &dropped, &t.State)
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
	rows, err := tx.QueryContext(ctx, "SELECT n, proposal, answer, coalesce(result, ''), said FROM tidy_proposals WHERE tidy_id = ? ORDER BY n", id)
	if err != nil {
		return bad(err)
	}
	defer rows.Close()
	for rows.Next() {
		var p Proposal
		var n int
		var body, result, said string
		var answer sql.NullString
		if err := rows.Scan(&n, &body, &answer, &result, &said); err != nil {
			return bad(err)
		}
		if err := json.Unmarshal([]byte(body), &p); err != nil {
			return bad(err)
		}
		if answer.Valid {
			if err := json.Unmarshal([]byte(answer.String), &p.Answer); err != nil {
				return bad(err)
			}
		}
		p.N, p.Result, p.Said = n, result, said
		t.Proposals = append(t.Proposals, p)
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

func addProposal(ctx context.Context, tx *sql.Tx, id int64, p Proposal, answer *Answer) error {
	n := p.N
	p.N, p.Answer, p.Result, p.Said = 0, nil, "", ""
	body, err := json.Marshal(p)
	if err != nil {
		return err
	}
	var said any
	if answer != nil {
		b, err := json.Marshal(answer)
		if err != nil {
			return err
		}
		said = string(b)
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO tidy_proposals (tidy_id, n, proposal, answer) VALUES (?, ?, ?, ?)", id, n, string(body), said)
	return err
}

// Propose records what tidying id proposes, numbered from 1 in the order given. With no proposal it is finished.
// One for a document whose reviewed mark was taken off since is an *AnswerError.
func (s *Store) Propose(ctx context.Context, id int64, proposals []Proposal, noticed []Noticed, now time.Time) (Tidy, error) {
	return s.change(ctx, id, TidyLooking, func(tx *sql.Tx, t Tidy) error {
		if noticed == nil {
			noticed = []Noticed{}
		}
		seen, err := json.Marshal(noticed)
		if err != nil {
			return err
		}
		for i, p := range proposals {
			for _, place := range p.Places {
				if err := stillReviewed(t, place.Document); err != nil {
					return fmt.Errorf("proposal %d: %w", i+1, err)
				}
			}
			p.N, p.Own = i+1, false
			if err := addProposal(ctx, tx, id, p, nil); err != nil {
				return fmt.Errorf("record proposal %d: %w", p.N, err)
			}
		}
		at := now.UTC().Format(time.RFC3339Nano)
		var finished any
		if len(proposals) == 0 {
			finished = at
		}
		_, err = tx.ExecContext(ctx, "UPDATE tidies SET noticed = ?, proposed_at = ?, finished_at = ? WHERE id = ?", string(seen), at, finished, id)
		return err
	})
}

// AnswerTidy records what the person decided on every proposal of tidying id, and what they ask for besides, which is
// added as proposals taken. With nothing to make it is finished. A change to a document whose reviewed mark was taken off
// since is an *AnswerError.
func (s *Store) AnswerTidy(ctx context.Context, id int64, answers []Answer, own []Own, now time.Time) (Tidy, error) {
	return s.change(ctx, id, TidyProposed, func(tx *sql.Tx, t Tidy) error {
		if err := checkAnswers(t, answers); err != nil {
			return err
		}
		for _, a := range answers {
			p := t.Proposals[slices.IndexFunc(t.Proposals, func(p Proposal) bool { return p.N == a.N })]
			for i, place := range p.Places {
				if a.Answer != AnswerSkip && !slices.Contains(a.Except, i+1) {
					if err := stillReviewed(t, place.Document); err != nil {
						return err
					}
				}
			}
		}
		making := len(own) > 0
		for _, a := range answers {
			making = making || a.Answer != AnswerSkip
			b, err := json.Marshal(a)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "UPDATE tidy_proposals SET answer = ? WHERE tidy_id = ? AND n = ?", string(b), id, a.N); err != nil {
				return fmt.Errorf("record the answer to proposal %d: %w", a.N, err)
			}
		}
		for i, o := range own {
			if strings.TrimSpace(o.Said) == "" {
				return &AnswerError{"a change of the person's own says nothing"}
			}
			for _, p := range o.Places {
				if !slices.ContainsFunc(t.Documents, func(d Document) bool { return d.ID == p.Document }) {
					return &AnswerError{fmt.Sprintf("document %d is not in this tidying", p.Document)}
				}
				if err := stillReviewed(t, p.Document); err != nil {
					return err
				}
			}
			n := len(t.Proposals) + i + 1
			if err := addProposal(ctx, tx, id, Proposal{N: n, What: o.Said, Places: o.Places, Own: true}, &Answer{N: n, Answer: AnswerMake}); err != nil {
				return fmt.Errorf("record what the person asks for: %w", err)
			}
		}
		at := now.UTC().Format(time.RFC3339Nano)
		var finished any
		if !making {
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
			return &AnswerError{fmt.Sprintf("proposal %d is answered twice", a.N)}
		}
		byN[a.N] = a
	}
	for _, p := range t.Proposals {
		a, ok := byN[p.N]
		delete(byN, p.N)
		wrong := ""
		switch {
		case !ok:
			wrong = "has no answer"
		case a.Answer != AnswerMake && a.Answer != AnswerSkip && a.Answer != AnswerChange:
			wrong = fmt.Sprintf("is answered %q, not make, skip or change", a.Answer)
		case a.Answer == AnswerChange && strings.TrimSpace(a.Said) == "":
			wrong = "is to be changed, without saying how"
		case a.Option < 0 || a.Option > len(p.Options):
			wrong = fmt.Sprintf("has no option %d", a.Option)
		case a.Answer == AnswerMake && a.Option == 0 && len(p.Options) > 0:
			wrong = "needs one of its options"
		case slices.ContainsFunc(a.Except, func(i int) bool { return i < 1 || i > len(p.Places) }):
			wrong = "leaves out a place it does not have"
		case a.Answer != AnswerSkip && len(p.Places) > 0 && len(slices.Compact(slices.Sorted(slices.Values(a.Except)))) == len(p.Places):
			wrong = "leaves out every place; skip it instead"
		}
		if wrong != "" {
			return &AnswerError{fmt.Sprintf("proposal %d %s", p.N, wrong)}
		}
	}
	for n := range byN {
		return &AnswerError{fmt.Sprintf("there is no proposal %d", n)}
	}
	return nil
}

// TidyResult records what became of proposal n of tidying id, which the person took: made, or undone with why. With the
// last of them the tidying is finished.
func (s *Store) TidyResult(ctx context.Context, id int64, n int, result, said string, now time.Time) (Tidy, error) {
	return s.change(ctx, id, TidyMaking, func(tx *sql.Tx, t Tidy) error {
		i := slices.IndexFunc(t.Proposals, func(p Proposal) bool { return p.N == n })
		switch {
		case i < 0:
			return &AnswerError{fmt.Sprintf("there is no proposal %d", n)}
		case t.Proposals[i].Answer.Answer == AnswerSkip:
			return &AnswerError{fmt.Sprintf("proposal %d was skipped", n)}
		case result != "made" && result != "undone":
			return &AnswerError{fmt.Sprintf("%q is neither made nor undone", result)}
		case result == "undone" && strings.TrimSpace(said) == "":
			return &AnswerError{"undone needs why"}
		}
		if _, err := tx.ExecContext(ctx, "UPDATE tidy_proposals SET result = ?, said = ? WHERE tidy_id = ? AND n = ?", result, said, id, n); err != nil {
			return fmt.Errorf("record what became of proposal %d: %w", n, err)
		}
		for _, p := range t.Proposals {
			if p.N != n && p.Answer.Answer != AnswerSkip && p.Result == "" {
				return nil
			}
		}
		_, err := tx.ExecContext(ctx, "UPDATE tidies SET finished_at = ? WHERE id = ?", now.UTC().Format(time.RFC3339Nano), id)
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
