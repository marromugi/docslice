package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/review"
)

// withWork returns a handler over one document, id 7, and its WORK: page 1 written, page 2, a hidden sheet, not.
func withWork(t *testing.T) (http.Handler, review.Work) {
	t.Helper()
	dir := t.TempDir()
	w := review.Work(dir)
	for name, text := range map[string]string{
		"p1/document.md":        "# 受付 <!-- from: p1s1 -->\n\n申込書を出す[^1] <!-- from: p1s1 -->\n\n[^1]: 窓口へ <!-- from: p1s1 -->\n",
		"p1/page.png":           "\x89PNG\r\n\x1a\nthe picture",
		"p1/images/a b.png":     "\x89PNG\r\n\x1a\nanother",
		"p1/form.html":          "<p>form</p>",
		"p1/document.notes.txt": "not for the screen",
		"p1/.x.png":             "hidden",
		"p2/page.png":           "\x89PNG\r\n\x1a\ntwo",
	} {
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Keep([]review.Page{{N: 1, Width: 200, Height: 100, Shapes: []model.Box{{X: 20, Y: 10, W: 100, H: 50}}}, {N: 2, Name: "控え", Hidden: true, Width: 100, Height: 100}}); err != nil {
		t.Fatal(err)
	}
	return handler(documents{docs: []store.Document{{ID: 7, Name: "book.xlsx", File: "/d/book.xlsx", Work: dir}}}), w
}

// ask sends a request and reads the JSON answer into out, unless out is nil. It returns the status.
func ask(t *testing.T, h http.Handler, method, path, said string, out any) int {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, "http://"+host+"/"+token+path, strings.NewReader(said)))
	if out != nil && w.Code == http.StatusOK {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			t.Fatalf("%s %s: %v in %s", method, path, err, w.Body)
		}
	}
	return w.Code
}

func TestADocumentListsItsPagesAndWhereItStands(t *testing.T) {
	h, w := withWork(t)
	if _, err := review.Ask(w.Document(1), "3", "いつ出す?", nil); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Progress progress
		Pages    []pageItem
	}
	if code := ask(t, h, "GET", "/api/documents/7", "", &got); code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	if want := (progress{State: "written", Pages: 1, Written: 1, Questions: 1}); got.Progress != want {
		t.Errorf("progress %+v, want %+v", got.Progress, want)
	}
	want := []pageItem{{N: 1, Title: "受付", Ratio: 2, Written: true, Questions: 1}, {N: 2, Name: "控え", Hidden: true, Ratio: 1}}
	if len(got.Pages) != 2 || got.Pages[0] != want[0] || got.Pages[1] != want[1] {
		t.Errorf("pages %+v, want %+v", got.Pages, want)
	}
	var p progress
	if ask(t, h, "GET", "/api/documents/7/progress", "", &p); p != got.Progress {
		t.Errorf("progress on its own %+v, want %+v", p, got.Progress)
	}
}

func TestAPageLeftOutIsNotWaitedFor(t *testing.T) {
	h, w := withWork(t)
	pages, err := w.Pages()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Keep(append(pages, review.Page{N: 3, Width: 100, Height: 100})); err != nil {
		t.Fatal(err)
	}
	var p progress
	if ask(t, h, "GET", "/api/documents/7/progress", "", &p); p.State != "writing" || p.Pages != 2 {
		t.Errorf("before page 3 is left out %+v", p)
	}
	if err := w.Leave(3); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Progress progress
		Pages    []pageItem
	}
	ask(t, h, "GET", "/api/documents/7", "", &got)
	if got.Progress.State != "written" || got.Progress.Pages != 1 {
		t.Errorf("after %+v", got.Progress)
	}
	if len(got.Pages) != 3 || !got.Pages[2].Left || got.Pages[0].Left {
		t.Errorf("pages %+v", got.Pages)
	}
}

func TestAFolderNothingWasOpenedInto(t *testing.T) {
	for state, name := range map[string]string{"none": "", "older": "p1/doubts.json"} {
		dir := t.TempDir()
		if name != "" {
			if err := os.Mkdir(filepath.Join(dir, "p1"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		h := handler(documents{docs: []store.Document{{ID: 1, Work: dir}, {ID: 2, Work: filepath.Join(dir, "gone")}}})
		var p progress
		if code := ask(t, h, "GET", "/api/documents/1/progress", "", &p); code != http.StatusOK || p.State != state {
			t.Errorf("status %d, state %q, want %q", code, p.State, state)
		}
		if code := ask(t, h, "GET", "/api/documents/2/progress", "", &p); code != http.StatusOK || p.State != "none" {
			t.Errorf("a folder gone: status %d, state %q", code, p.State)
		}
		if code := ask(t, h, "GET", "/api/documents/1/pages/1", "", nil); code != http.StatusNotFound {
			t.Errorf("a page of it: status %d", code)
		}
	}
}

func TestCommentsAreKeptSentAndAnswered(t *testing.T) {
	h, w := withWork(t)
	var page struct{ View *review.View }
	if code := ask(t, h, "GET", "/api/documents/7/pages/1", "", &page); code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	said := func(comments string) string {
		return fmt.Sprintf(`{"mark":%q,"comments":%s}`, page.View.Mark, comments)
	}
	if code := ask(t, h, "PUT", "/api/documents/7/pages/1/comments", said(`[{"from":3,"to":3,"quote":"申込書","said":"日付も"}]`), &page); code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	if c := page.View.Comments; len(c) != 1 || c[0].ID != 1 || c[0].Sent || len(c[0].Marks) != 1 || c[0].Marks[0] != "p1s1" {
		t.Fatalf("comments %+v", c)
	}
	if s := page.View.Places["p1s1"]; s != (review.Spot{Page: 1, X: .1, Y: .1, W: .5, H: .5}) {
		t.Errorf("place %+v", s)
	}
	var sent struct{ Sent int }
	if ask(t, h, "POST", "/api/documents/7/send", "", &sent); sent.Sent != 1 {
		t.Errorf("sent %d", sent.Sent)
	}
	var p progress
	if ask(t, h, "GET", "/api/documents/7/progress", "", &p); p.Waiting != 1 || p.Drafts != 0 {
		t.Errorf("after sending %+v", p)
	}
	if err := review.Answer(w.Document(1), "1", "asked", "どの日付?"); err != nil {
		t.Fatal(err)
	}
	p = progress{}
	if ask(t, h, "GET", "/api/documents/7/progress", "", &p); p.Waiting != 0 || p.Questions != 1 {
		t.Errorf("after being asked back %+v", p)
	}
	for body, want := range map[string]int{
		said(`[{"from":90,"to":90,"said":"x"}]`):                          http.StatusConflict,
		said(`[{"reply":9,"said":"x"}]`):                                  http.StatusConflict,
		`{"mark":"of another","comments":[{"from":3,"to":3,"said":"x"}]}`: http.StatusConflict,
		`{`: http.StatusBadRequest,
	} {
		if code := ask(t, h, "PUT", "/api/documents/7/pages/1/comments", body, nil); code != want {
			t.Errorf("%s: status %d, want %d", body, code, want)
		}
	}
	if code := ask(t, h, "PUT", "/api/documents/7/pages/2/comments", `{"mark":"","comments":[{"from":1,"to":1,"said":"x"}]}`, nil); code != http.StatusConflict {
		t.Errorf("on a line of a page not written: status %d", code)
	}
	var unwritten struct{ View *review.View }
	if code := ask(t, h, "PUT", "/api/documents/7/pages/2/comments", `{"mark":"","comments":[{"said":"これも書いて"}]}`, &unwritten); code != http.StatusOK {
		t.Fatalf("on a page not written: status %d", code)
	}
	if v := unwritten.View; v == nil || v.Written || len(v.Comments) != 1 || v.Comments[0].Said != "これも書いて" {
		t.Errorf("a page not written shows %+v", v)
	}
	p = progress{}
	if ask(t, h, "GET", "/api/documents/7/progress", "", &p); p.Drafts != 1 || p.Waiting != 0 {
		t.Errorf("a comment on a page not written is not counted as a draft: %+v", p)
	}
	for _, name := range []string{"comments", "questions"} {
		bad := filepath.Join(string(w), "p2", "document."+name+".json")
		if err := os.WriteFile(bad, []byte("{"), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{"/api/documents/7/progress", "/api/documents/7/pages/2"} {
			if code := ask(t, h, "GET", path, "", nil); code != http.StatusInternalServerError {
				t.Errorf("%s of a page whose %s cannot be read: status %d", path, name, code)
			}
		}
		if err := os.Remove(bad); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAnyCommentSentIsRepliedTo(t *testing.T) {
	h, w := withWork(t)
	for i, said := range []string{`{"said":"日付も"}`, `{"reply":1,"said":"年も"}`} {
		var page struct{ View *review.View }
		if code := ask(t, h, "PUT", "/api/documents/7/pages/1/comments", `{"comments":[`+said+`]}`, &page); code != http.StatusOK {
			t.Fatalf("%s: status %d", said, code)
		}
		if c := page.View.Comments; len(c) != i+1 || c[i].Reply != i {
			t.Fatalf("comments %+v", c)
		}
		ask(t, h, "POST", "/api/documents/7/send", "", nil)
	}
	// The question comes after the reply, so that does not answer it.
	if err := review.Answer(w.Document(1), "1", "asked", "どの日付?"); err != nil {
		t.Fatal(err)
	}
	var p progress
	if ask(t, h, "GET", "/api/documents/7/progress", "", &p); p.Waiting != 1 || p.Questions != 1 {
		t.Errorf("progress %+v", p)
	}
}

func TestOnlyAPagesPicturesAndHTMLAreServed(t *testing.T) {
	h, w := withWork(t)
	if err := os.Symlink(filepath.Join(string(w), "p2", "page.png"), filepath.Join(w.Dir(1), "link.png")); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]int{
		"picture":                     200,
		"files/images/a%20b.png":      200,
		"files/form.html":             200,
		"files/document.md":           404,
		"files/document.notes.txt":    404,
		"files/.x.png":                404,
		"files/images":                404,
		"files/link.png":              404,
		"files/document.answers.json": 404,
	} {
		res := get(t, h, host, "/"+token+"/api/documents/7/pages/1/"+path)
		if res.StatusCode != want {
			t.Errorf("%s: status %d, want %d", path, res.StatusCode, want)
		}
		if csp := res.Header.Get("Content-Security-Policy"); want == 200 && (!strings.HasPrefix(csp, "sandbox allow-same-origin;") || strings.Contains(csp, "script")) {
			t.Errorf("%s: policy %q", path, csp)
		}
	}
}

func TestADocumentLinkedFromElsewhereIsNotRead(t *testing.T) {
	h, w := withWork(t)
	out := filepath.Join(t.TempDir(), "secret.md")
	if err := os.WriteFile(out, []byte("# secret\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(out, w.Document(2)); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/documents/7", "/api/documents/7/pages/2"} {
		if code := ask(t, h, "GET", path, "", nil); code != http.StatusInternalServerError {
			t.Errorf("%s: status %d", path, code)
		}
	}
}
