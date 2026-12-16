package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/marromugi/docslice/app/internal/work"
)

func put(h http.Handler, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodPut, "http://"+host+"/"+token+path, strings.NewReader(body)))
	return w
}

func edit(t *testing.T, markdown, was string) string {
	t.Helper()
	b, err := json.Marshal(map[string]string{"markdown": markdown, "was": was})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestAnEditAnswersWithThePageAsItNowIs(t *testing.T) {
	h := withWork(t)
	was := work.PageMark("見出し\n")
	w := put(h, "/api/documents/7/pages/1/markdown", edit(t, "直した\n", was))
	if w.Code != http.StatusOK {
		t.Fatalf("status %d, %s", w.Code, w.Body)
	}
	var answered map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &answered); err != nil {
		t.Fatal(err)
	}
	for what, page := range map[string]map[string]any{"the answer": answered, "the page read again": getJSON(t, h, "/api/documents/7/pages/1")} {
		if page["markdown"] != "直した\n" || page["handEdited"] != true || page["markdownMark"] != work.PageMark("直した\n") {
			t.Errorf("%s: markdown %q, handEdited %v, mark %v", what, page["markdown"], page["handEdited"], page["markdownMark"])
		}
	}

	if w := put(h, "/api/documents/7/pages/1/markdown", edit(t, "古い所から直した\n", was)); w.Code != http.StatusConflict {
		t.Errorf("an edit of the page.md before: status %d, want 409", w.Code)
	}
	if got := getJSON(t, h, "/api/documents/7/pages/1")["markdown"]; got != "直した\n" {
		t.Errorf("a refused edit left %q", got)
	}
}

func TestAnEditThatCannotBeTaken(t *testing.T) {
	h := withWork(t)
	good := edit(t, "x", work.PageMark("見出し\n"))
	for _, c := range []struct {
		what, path, body string
		status           int
	}{
		{"no such document", "/api/documents/8/pages/1/markdown", good, http.StatusNotFound},
		{"no such page", "/api/documents/7/pages/99/markdown", good, http.StatusNotFound},
		{"no page.md yet", "/api/documents/7/pages/2/markdown", good, http.StatusConflict},
		{"no was", "/api/documents/7/pages/1/markdown", `{"markdown": "x"}`, http.StatusBadRequest},
		{"no markdown", "/api/documents/7/pages/1/markdown", `{"was": "x"}`, http.StatusBadRequest},
		{"not JSON", "/api/documents/7/pages/1/markdown", `{`, http.StatusBadRequest},
	} {
		if w := put(h, c.path, c.body); w.Code != c.status {
			t.Errorf("%s: status %d, want %d", c.what, w.Code, c.status)
		}
	}
}
