package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// A Reply is one element of the list `docslice answer --from` reads, kept for a document: in its draft until sent,
// then with the send it went in.
type Reply struct {
	ID int64
	// Target names what the reply is on. The draft holds one reply per target; a reply put on a target the draft
	// already has takes the place of the one there.
	Target    string
	JSON      json.RawMessage
	UpdatedAt time.Time
	Sent      *Send // nil while in the draft
}

// A Send is one time a document's draft was written into its WORK folder.
type Send struct {
	N    int // the document's sends, counted from 1
	At   time.Time
	File string // the file written, relative to WORK, '/'-separated
}

var (
	// ErrNoReply is returned for a reply the document's draft doesn't hold.
	ErrNoReply = errors.New("no such reply in the draft")
	// ErrNothingToSend is returned for sending an empty draft.
	ErrNothingToSend = errors.New("the draft is empty")
)

func knownDocument(ctx context.Context, tx *sql.Tx, doc int64) error {
	var known bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM documents WHERE id = ?)", doc).Scan(&known); err != nil {
		return fmt.Errorf("look up document %d: %w", doc, err)
	}
	if !known {
		return ErrNoDocument
	}
	return nil
}

// Feedback returns document doc's replies, in the order they were first put, and its sends, oldest first; or
// ErrNoDocument.
func (s *Store) Feedback(ctx context.Context, doc int64) ([]Reply, []Send, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, nil, fmt.Errorf("start reading document %d's feedback: %w", doc, err)
	}
	defer tx.Rollback()
	if err := knownDocument(ctx, tx, doc); err != nil {
		return nil, nil, err
	}
	sends, err := querySends(ctx, tx, doc)
	if err != nil {
		return nil, nil, err
	}
	byID := map[int64]*Send{}
	for i := range sends {
		byID[sends[i].id] = &sends[i].Send
	}
	rows, err := tx.QueryContext(ctx, "SELECT id, target, reply, updated_at, send_id FROM feedback_replies WHERE document_id = ? ORDER BY id", doc)
	if err != nil {
		return nil, nil, fmt.Errorf("list document %d's replies: %w", doc, err)
	}
	defer rows.Close()
	replies := []Reply{}
	for rows.Next() {
		var r Reply
		var reply, updated string
		var send sql.NullInt64
		if err := rows.Scan(&r.ID, &r.Target, &reply, &updated, &send); err != nil {
			return nil, nil, fmt.Errorf("read a reply row: %w", err)
		}
		r.JSON = json.RawMessage(reply)
		if r.UpdatedAt, err = time.Parse(time.RFC3339Nano, updated); err != nil {
			return nil, nil, fmt.Errorf("reply %d has a malformed updated_at %q: %w", r.ID, updated, err)
		}
		if send.Valid {
			if r.Sent = byID[send.Int64]; r.Sent == nil {
				return nil, nil, fmt.Errorf("reply %d names send %d of another document", r.ID, send.Int64)
			}
		}
		replies = append(replies, r)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("list document %d's replies: %w", doc, err)
	}
	out := make([]Send, len(sends))
	for i, s := range sends {
		out[i] = s.Send
	}
	return replies, out, nil
}

type sendRow struct {
	id int64
	Send
}

func querySends(ctx context.Context, tx *sql.Tx, doc int64) ([]sendRow, error) {
	rows, err := tx.QueryContext(ctx, "SELECT id, n, at, file FROM feedback_sends WHERE document_id = ? ORDER BY n", doc)
	if err != nil {
		return nil, fmt.Errorf("list document %d's sends: %w", doc, err)
	}
	defer rows.Close()
	var sends []sendRow
	for rows.Next() {
		var s sendRow
		var at string
		if err := rows.Scan(&s.id, &s.N, &at, &s.File); err != nil {
			return nil, fmt.Errorf("read a send row: %w", err)
		}
		if s.At, err = time.Parse(time.RFC3339Nano, at); err != nil {
			return nil, fmt.Errorf("send %d has a malformed at %q: %w", s.id, at, err)
		}
		sends = append(sends, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list document %d's sends: %w", doc, err)
	}
	return sends, nil
}

// PutReply puts reply on target in document doc's draft and returns it, with true when the draft had no reply on
// target before; or ErrNoDocument. A reply that takes the place of another keeps that one's ID and place.
func (s *Store) PutReply(ctx context.Context, doc int64, target string, reply json.RawMessage, at time.Time) (Reply, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Reply{}, false, fmt.Errorf("start putting a reply on document %d: %w", doc, err)
	}
	defer tx.Rollback()
	if err := knownDocument(ctx, tx, doc); err != nil {
		return Reply{}, false, err
	}
	updated := at.UTC().Format(time.RFC3339Nano)
	var id int64
	err = tx.QueryRowContext(ctx, "SELECT id FROM feedback_replies WHERE document_id = ? AND target = ? AND send_id IS NULL", doc, target).Scan(&id)
	created := errors.Is(err, sql.ErrNoRows)
	switch {
	case created:
		err = tx.QueryRowContext(ctx, "INSERT INTO feedback_replies (document_id, target, reply, updated_at) VALUES (?, ?, ?, ?) RETURNING id",
			doc, target, string(reply), updated).Scan(&id)
	case err == nil:
		_, err = tx.ExecContext(ctx, "UPDATE feedback_replies SET reply = ?, updated_at = ? WHERE id = ?", string(reply), updated, id)
	}
	if err != nil {
		return Reply{}, false, fmt.Errorf("put a reply on %s of document %d: %w", target, doc, err)
	}
	if err := tx.Commit(); err != nil {
		return Reply{}, false, fmt.Errorf("put a reply on %s of document %d: %w", target, doc, err)
	}
	return Reply{ID: id, Target: target, JSON: reply, UpdatedAt: at.UTC()}, created, nil
}

// DeleteReply takes reply id out of document doc's draft; ErrNoDocument, or ErrNoReply when the draft doesn't hold
// it, sent replies included.
func (s *Store) DeleteReply(ctx context.Context, doc, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("start deleting reply %d of document %d: %w", id, doc, err)
	}
	defer tx.Rollback()
	if err := knownDocument(ctx, tx, doc); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, "DELETE FROM feedback_replies WHERE id = ? AND document_id = ? AND send_id IS NULL", id, doc)
	if err != nil {
		return fmt.Errorf("delete reply %d of document %d: %w", id, doc, err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("delete reply %d of document %d: %w", id, doc, err)
	} else if n == 0 {
		return ErrNoReply
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("delete reply %d of document %d: %w", id, doc, err)
	}
	return nil
}

// ClearDraft takes every reply out of document doc's draft and says how many it took; or ErrNoDocument. Sent
// replies stay.
func (s *Store) ClearDraft(ctx context.Context, doc int64) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("start clearing document %d's draft: %w", doc, err)
	}
	defer tx.Rollback()
	if err := knownDocument(ctx, tx, doc); err != nil {
		return 0, err
	}
	res, err := tx.ExecContext(ctx, "DELETE FROM feedback_replies WHERE document_id = ? AND send_id IS NULL", doc)
	if err != nil {
		return 0, fmt.Errorf("clear document %d's draft: %w", doc, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("clear document %d's draft: %w", doc, err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("clear document %d's draft: %w", doc, err)
	}
	return int(n), nil
}

// SendDraft hands document doc's draft, in order, to write as send n, and records the send and the file write says
// it wrote. The database stays locked while write runs, so two sends never share a number, and nothing is recorded
// when write fails. It returns ErrNoDocument, or ErrNothingToSend for an empty draft, without calling write.
func (s *Store) SendDraft(ctx context.Context, doc int64, at time.Time, write func(n int, replies []json.RawMessage) (file string, err error)) (Send, []Reply, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Send{}, nil, fmt.Errorf("start sending document %d's draft: %w", doc, err)
	}
	defer tx.Rollback()
	if err := knownDocument(ctx, tx, doc); err != nil {
		return Send{}, nil, err
	}
	rows, err := tx.QueryContext(ctx, "SELECT id, target, reply, updated_at FROM feedback_replies WHERE document_id = ? AND send_id IS NULL ORDER BY id", doc)
	if err != nil {
		return Send{}, nil, fmt.Errorf("read document %d's draft: %w", doc, err)
	}
	var draft []Reply
	for rows.Next() {
		var r Reply
		var reply, updated string
		if err := rows.Scan(&r.ID, &r.Target, &reply, &updated); err != nil {
			rows.Close()
			return Send{}, nil, fmt.Errorf("read a reply row: %w", err)
		}
		r.JSON = json.RawMessage(reply)
		if r.UpdatedAt, err = time.Parse(time.RFC3339Nano, updated); err != nil {
			rows.Close()
			return Send{}, nil, fmt.Errorf("reply %d has a malformed updated_at %q: %w", r.ID, updated, err)
		}
		draft = append(draft, r)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return Send{}, nil, fmt.Errorf("read document %d's draft: %w", doc, err)
	}
	rows.Close()
	if len(draft) == 0 {
		return Send{}, nil, ErrNothingToSend
	}

	sent := Send{At: at.UTC()}
	if err := tx.QueryRowContext(ctx, "SELECT coalesce(max(n), 0) + 1 FROM feedback_sends WHERE document_id = ?", doc).Scan(&sent.N); err != nil {
		return Send{}, nil, fmt.Errorf("number document %d's send: %w", doc, err)
	}
	replies := make([]json.RawMessage, len(draft))
	for i, r := range draft {
		replies[i] = r.JSON
	}
	if sent.File, err = write(sent.N, replies); err != nil {
		return Send{}, nil, err
	}
	var id int64
	if err := tx.QueryRowContext(ctx, "INSERT INTO feedback_sends (document_id, n, at, file) VALUES (?, ?, ?, ?) RETURNING id",
		doc, sent.N, sent.At.Format(time.RFC3339Nano), sent.File).Scan(&id); err != nil {
		return Send{}, nil, fmt.Errorf("record send %d of document %d: %w", sent.N, doc, err)
	}
	if _, err := tx.ExecContext(ctx, "UPDATE feedback_replies SET send_id = ? WHERE document_id = ? AND send_id IS NULL", id, doc); err != nil {
		return Send{}, nil, fmt.Errorf("record send %d of document %d: %w", sent.N, doc, err)
	}
	if err := tx.Commit(); err != nil {
		return Send{}, nil, fmt.Errorf("record send %d of document %d: %w", sent.N, doc, err)
	}
	for i := range draft {
		draft[i].Sent = &sent
	}
	return sent, draft, nil
}
