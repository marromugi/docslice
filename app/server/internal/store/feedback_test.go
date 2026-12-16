package store

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func withDocuments(t *testing.T, n int) *Store {
	t.Helper()
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	for i := range n {
		if _, _, err := s.Add(context.Background(), NewDocument{Name: string(rune('a'+i)) + ".xlsx", File: "/f", Work: "/w/" + string(rune('a'+i)), SHA256: string(rune('a' + i)),
			CreatedAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func put(t *testing.T, s *Store, doc int64, target, reply string) (Reply, bool) {
	t.Helper()
	r, created, err := s.PutReply(context.Background(), doc, target, json.RawMessage(reply), time.Now())
	if err != nil {
		t.Fatalf("PutReply(%d, %s): %v", doc, target, err)
	}
	return r, created
}

func feedback(t *testing.T, s *Store, doc int64) ([]Reply, []Send) {
	t.Helper()
	replies, sends, err := s.Feedback(context.Background(), doc)
	if err != nil {
		t.Fatalf("Feedback(%d): %v", doc, err)
	}
	return replies, sends
}

// summary is what a test compares of the replies: target, JSON, and the send each went in (0 for the draft).
func summary(replies []Reply) [][3]any {
	out := make([][3]any, len(replies))
	for i, r := range replies {
		n := 0
		if r.Sent != nil {
			n = r.Sent.N
		}
		out[i] = [3]any{r.Target, string(r.JSON), n}
	}
	return out
}

func writes(files *[][]string) func(int, []json.RawMessage) (string, error) {
	return func(n int, replies []json.RawMessage) (string, error) {
		got := make([]string, len(replies))
		for i, r := range replies {
			got[i] = string(r)
		}
		*files = append(*files, got)
		return "sent/replies-" + string(rune('0'+n)) + ".json", nil
	}
}

func TestADraftHoldsOneReplyPerTargetInTheOrderFirstPut(t *testing.T) {
	s := withDocuments(t, 2)
	first, created := put(t, s, 1, "p1 doubt a", `{"a":1}`)
	if !created {
		t.Error("the first reply on a target: created = false")
	}
	put(t, s, 1, "p1 flow 2", `{"f":1}`)
	put(t, s, 2, "p1 doubt a", `{"other":1}`)
	again, created := put(t, s, 1, "p1 doubt a", `{"a":2}`)
	if created || again.ID != first.ID {
		t.Errorf("a reply on a target the draft has: ID %d, created %v; want ID %d, false", again.ID, created, first.ID)
	}
	replies, sends := feedback(t, s, 1)
	if want := [][3]any{{"p1 doubt a", `{"a":2}`, 0}, {"p1 flow 2", `{"f":1}`, 0}}; !reflect.DeepEqual(summary(replies), want) {
		t.Errorf("Feedback(1) replies = %v, want %v", summary(replies), want)
	}
	if sends == nil || len(sends) != 0 {
		t.Errorf("Feedback(1) sends = %#v, want an empty, non-nil list", sends)
	}
}

func TestTimesAreKeptInUTC(t *testing.T) {
	s := withDocuments(t, 1)
	at := time.Date(2026, 12, 12, 9, 0, 0, 5, time.FixedZone("JST", 9*60*60))
	r, _, err := s.PutReply(context.Background(), 1, "p1 doubt a", json.RawMessage(`{}`), at)
	if err != nil {
		t.Fatal(err)
	}
	sent, _, err := s.SendDraft(context.Background(), 1, at, writes(new([][]string)))
	if err != nil {
		t.Fatal(err)
	}
	replies, sends := feedback(t, s, 1)
	for what, got := range map[string]time.Time{"PutReply": r.UpdatedAt, "SendDraft": sent.At, "a reply read": replies[0].UpdatedAt, "a send read": sends[0].At} {
		if !got.Equal(at) || got.Location() != time.UTC {
			t.Errorf("%s: time %v, want %v in UTC", what, got, at)
		}
	}
}

func TestSendingNumbersTheSendsAndLeavesAnEmptyDraft(t *testing.T) {
	s := withDocuments(t, 2)
	ctx := context.Background()
	put(t, s, 1, "p1 doubt a", `{"a":1}`)
	put(t, s, 1, "p2 areas", `{"b":1}`)
	put(t, s, 2, "p1 doubt a", `{"other":1}`)
	var files [][]string
	sent, replies, err := s.SendDraft(ctx, 1, time.Now(), writes(&files))
	if err != nil {
		t.Fatalf("SendDraft: %v", err)
	}
	if sent.N != 1 || sent.File != "sent/replies-1.json" {
		t.Errorf("the first send = %+v, want n 1 and the file write named", sent)
	}
	if want := [][3]any{{"p1 doubt a", `{"a":1}`, 1}, {"p2 areas", `{"b":1}`, 1}}; !reflect.DeepEqual(summary(replies), want) {
		t.Errorf("SendDraft replies = %v, want %v", summary(replies), want)
	}
	if _, _, err := s.SendDraft(ctx, 1, time.Now(), writes(&files)); !errors.Is(err, ErrNothingToSend) {
		t.Errorf("SendDraft of an empty draft: %v, want ErrNothingToSend", err)
	}

	again, created := put(t, s, 1, "p1 doubt a", `{"a":2}`)
	if !created || again.ID == replies[0].ID {
		t.Errorf("a reply on a target sent before: ID %d, created %v; want a new reply in the draft", again.ID, created)
	}
	if sent, _, err = s.SendDraft(ctx, 1, time.Now(), writes(&files)); err != nil || sent.N != 2 {
		t.Errorf("the second send: %+v, %v; want n 2", sent, err)
	}
	put(t, s, 1, "p1 doubt a", `{"a":3}`)
	if sent, _, err = s.SendDraft(ctx, 1, time.Now(), writes(&files)); err != nil || sent.N != 3 {
		t.Errorf("the third send: %+v, %v; want n 3", sent, err)
	}
	if sent, _, err = s.SendDraft(ctx, 2, time.Now(), writes(&files)); err != nil || sent.N != 1 {
		t.Errorf("another document's first send: %+v, %v; want n 1", sent, err)
	}
	if want := [][]string{{`{"a":1}`, `{"b":1}`}, {`{"a":2}`}, {`{"a":3}`}, {`{"other":1}`}}; !reflect.DeepEqual(files, want) {
		t.Errorf("written = %v, want %v", files, want)
	}
	all, sends := feedback(t, s, 1)
	if want := [][3]any{{"p1 doubt a", `{"a":1}`, 1}, {"p2 areas", `{"b":1}`, 1}, {"p1 doubt a", `{"a":2}`, 2}, {"p1 doubt a", `{"a":3}`, 3}}; !reflect.DeepEqual(summary(all), want) {
		t.Errorf("Feedback(1) replies = %v, want %v", summary(all), want)
	}
	if len(sends) != 3 || sends[0].N != 1 || sends[1].N != 2 || sends[2].N != 3 || sends[1].File != "sent/replies-2.json" {
		t.Errorf("Feedback(1) sends = %+v, want sends 1, 2 and 3", sends)
	}
}

func TestAFailedWriteSendsNothing(t *testing.T) {
	s := withDocuments(t, 1)
	put(t, s, 1, "p1 doubt a", `{"a":1}`)
	failed := errors.New("disk full")
	_, _, err := s.SendDraft(context.Background(), 1, time.Now(), func(int, []json.RawMessage) (string, error) { return "", failed })
	if !errors.Is(err, failed) {
		t.Errorf("SendDraft with a failing write: %v, want the write's error", err)
	}
	replies, sends := feedback(t, s, 1)
	if len(sends) != 0 || len(replies) != 1 || replies[0].Sent != nil {
		t.Errorf("after a failed write: replies %v, sends %v; want the draft as it was and no send", summary(replies), sends)
	}
	sent, _, err := s.SendDraft(context.Background(), 1, time.Now(), writes(new([][]string)))
	if err != nil || sent.N != 1 {
		t.Errorf("the send after a failed one: %+v, %v; want n 1", sent, err)
	}
}

func TestAnEmptyDraftIsNotWritten(t *testing.T) {
	s := withDocuments(t, 1)
	called := false
	_, _, err := s.SendDraft(context.Background(), 1, time.Now(), func(int, []json.RawMessage) (string, error) { called = true; return "x", nil })
	if !errors.Is(err, ErrNothingToSend) || called {
		t.Errorf("SendDraft of an empty draft: %v, write called %v; want ErrNothingToSend and no write", err, called)
	}
}

func TestDeletingTakesOnlyFromTheDraft(t *testing.T) {
	s := withDocuments(t, 2)
	ctx := context.Background()
	sentOne, _ := put(t, s, 1, "p1 doubt a", `{"a":1}`)
	if _, _, err := s.SendDraft(ctx, 1, time.Now(), writes(new([][]string))); err != nil {
		t.Fatal(err)
	}
	draftOne, _ := put(t, s, 1, "p1 doubt b", `{"b":1}`)
	put(t, s, 1, "p1 doubt c", `{"c":1}`)
	others, _ := put(t, s, 2, "p1 doubt a", `{"other":1}`)

	for _, id := range []int64{sentOne.ID, others.ID, 999} {
		if err := s.DeleteReply(ctx, 1, id); !errors.Is(err, ErrNoReply) {
			t.Errorf("DeleteReply(1, %d): %v, want ErrNoReply", id, err)
		}
	}
	if err := s.DeleteReply(ctx, 1, draftOne.ID); err != nil {
		t.Errorf("DeleteReply of a reply in the draft: %v", err)
	}
	replies, _ := feedback(t, s, 1)
	if want := [][3]any{{"p1 doubt a", `{"a":1}`, 1}, {"p1 doubt c", `{"c":1}`, 0}}; !reflect.DeepEqual(summary(replies), want) {
		t.Errorf("after DeleteReply: %v, want %v", summary(replies), want)
	}

	if n, err := s.ClearDraft(ctx, 1); err != nil || n != 1 {
		t.Errorf("ClearDraft = %d, %v; want 1", n, err)
	}
	replies, _ = feedback(t, s, 1)
	if want := [][3]any{{"p1 doubt a", `{"a":1}`, 1}}; !reflect.DeepEqual(summary(replies), want) {
		t.Errorf("after ClearDraft: %v, want %v", summary(replies), want)
	}
	if n, err := s.ClearDraft(ctx, 1); err != nil || n != 0 {
		t.Errorf("ClearDraft of an empty draft = %d, %v; want 0", n, err)
	}
	if replies, _ := feedback(t, s, 2); len(replies) != 1 {
		t.Errorf("another document's draft: %v, want it untouched", summary(replies))
	}
}

func TestFeedbackOfNoSuchDocument(t *testing.T) {
	s := withDocuments(t, 1)
	ctx := context.Background()
	called := false
	write := func(int, []json.RawMessage) (string, error) { called = true; return "x", nil }
	_, _, errFeedback := s.Feedback(ctx, 2)
	_, _, errPut := s.PutReply(ctx, 2, "p1 doubt a", json.RawMessage(`{}`), time.Now())
	errDelete := s.DeleteReply(ctx, 2, 1)
	_, errClear := s.ClearDraft(ctx, 2)
	_, _, errSend := s.SendDraft(ctx, 2, time.Now(), write)
	for what, err := range map[string]error{"Feedback": errFeedback, "PutReply": errPut, "DeleteReply": errDelete, "ClearDraft": errClear, "SendDraft": errSend} {
		if !errors.Is(err, ErrNoDocument) {
			t.Errorf("%s of no such document: %v, want ErrNoDocument", what, err)
		}
	}
	if called {
		t.Error("SendDraft of no such document called write")
	}
}

func TestDeletingADocumentDeletesItsFeedback(t *testing.T) {
	s := withDocuments(t, 1)
	put(t, s, 1, "p1 doubt a", `{"a":1}`)
	if _, _, err := s.SendDraft(context.Background(), 1, time.Now(), writes(new([][]string))); err != nil {
		t.Fatal(err)
	}
	put(t, s, 1, "p1 doubt a", `{"a":2}`)
	if _, err := s.db.Exec("DELETE FROM documents WHERE id = 1"); err != nil {
		t.Fatalf("delete the document: %v", err)
	}
	var n int
	if err := s.db.QueryRow("SELECT (SELECT count(*) FROM feedback_replies) + (SELECT count(*) FROM feedback_sends)").Scan(&n); err != nil || n != 0 {
		t.Errorf("rows left = %d, %v; want 0", n, err)
	}
}

func TestFeedbackFailsOnAClosedDatabase(t *testing.T) {
	s := withDocuments(t, 1)
	s.Close()
	ctx := context.Background()
	write := func(int, []json.RawMessage) (string, error) { return "x", nil }
	_, _, errFeedback := s.Feedback(ctx, 1)
	_, _, errPut := s.PutReply(ctx, 1, "p1 doubt a", json.RawMessage(`{}`), time.Now())
	errDelete := s.DeleteReply(ctx, 1, 1)
	_, errClear := s.ClearDraft(ctx, 1)
	_, _, errSend := s.SendDraft(ctx, 1, time.Now(), write)
	for what, err := range map[string]error{"Feedback": errFeedback, "PutReply": errPut, "DeleteReply": errDelete, "ClearDraft": errClear, "SendDraft": errSend} {
		if err == nil || errors.Is(err, ErrNoDocument) || errors.Is(err, ErrNoReply) || errors.Is(err, ErrNothingToSend) {
			t.Errorf("%s on a closed database: %v, want a failure", what, err)
		}
	}
}
