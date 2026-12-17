package server

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/internal/review"
)

// withReviews returns a handler over one document in a real store, its WORK the one withWork writes, and the store.
func withReviews(t *testing.T) (http.Handler, review.Work, *store.Store, int64) {
	t.Helper()
	_, w := withWork(t)
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	doc, _, err := st.Add(context.Background(), store.NewDocument{Name: "book.xlsx", File: "/d/book.xlsx", Work: string(w), SHA256: "x", CreatedAt: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	return New(Config{Host: host, Token: token, Documents: st, Reviews: st, Screen: screen}), w, st, doc.ID
}

func TestAReviewedMarkIsSavedListedAndTakenOff(t *testing.T) {
	h, _, _, id := withReviews(t)
	path := fmt.Sprintf("/api/documents/%d/reviewed", id)
	var marked struct{ Document document }
	if code := ask(t, h, "POST", path, `{"reviewed":true}`, &marked); code != http.StatusOK || !marked.Document.Reviewed {
		t.Fatalf("status %d, document %+v", code, marked.Document)
	}
	var list struct{ Documents []document }
	if ask(t, h, "GET", "/api/documents", "", &list); len(list.Documents) != 1 || !list.Documents[0].Reviewed {
		t.Errorf("listed %+v, want it marked reviewed", list.Documents)
	}
	if code := ask(t, h, "POST", path, `{"reviewed":false}`, &marked); code != http.StatusOK || marked.Document.Reviewed {
		t.Errorf("status %d, document %+v; want the mark off", code, marked.Document)
	}
}

func TestAReviewedMarkRefusesWhatItCannotTake(t *testing.T) {
	h, _, _, id := withReviews(t)
	for _, c := range []struct {
		path, body string
		want       int
	}{
		{fmt.Sprintf("/api/documents/%d/reviewed", id), `{}`, http.StatusBadRequest},
		{fmt.Sprintf("/api/documents/%d/reviewed", id), `{"reviewed":"yes"}`, http.StatusBadRequest},
		{"/api/documents/99/reviewed", `{"reviewed":true}`, http.StatusNotFound},
		{"/api/documents/x/reviewed", `{"reviewed":true}`, http.StatusNotFound},
	} {
		if code := ask(t, h, "POST", c.path, c.body, nil); code != c.want {
			t.Errorf("POST %s %s: status %d, want %d", c.path, c.body, code, c.want)
		}
	}
}

func TestSendingCommentsTakesTheReviewedMarkOff(t *testing.T) {
	h, _, st, id := withReviews(t)
	if _, err := st.SetReviewed(context.Background(), id, true); err != nil {
		t.Fatal(err)
	}
	base := fmt.Sprintf("/api/documents/%d", id)
	if ask(t, h, "POST", base+"/send", "", nil); !reviewed(t, st, id) {
		t.Error("sending no comments took the mark off")
	}
	var page struct{ View *review.View }
	if code := ask(t, h, "GET", base+"/pages/1", "", &page); code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	said := fmt.Sprintf(`{"mark":%q,"comments":[{"from":3,"to":3,"quote":"申込書","said":"日付も"}]}`, page.View.Mark)
	if code := ask(t, h, "PUT", base+"/pages/1/comments", said, nil); code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	if !reviewed(t, st, id) {
		t.Error("writing a comment took the mark off before it was sent")
	}
	if code := ask(t, h, "POST", base+"/send", "", nil); code != http.StatusOK || reviewed(t, st, id) {
		t.Errorf("status %d; want the mark off once a comment is sent", code)
	}
}

func reviewed(t *testing.T, st *store.Store, id int64) bool {
	t.Helper()
	d, err := st.Document(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return d.Reviewed
}
