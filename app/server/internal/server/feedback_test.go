package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/marromugi/docslice/app/internal/clitest"
	"github.com/marromugi/docslice/app/internal/store"
)

type feedbackApp struct {
	h     http.Handler
	st    *store.Store
	doc   store.Document // id 1, its WORK a folder of its own
	plain store.Document // id 2, no copy of its file
}

func newFeedbackApp(t *testing.T) feedbackApp {
	t.Helper()
	base := t.TempDir()
	st, err := store.Open(context.Background(), filepath.Join(base, "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	add := func(name, file, work, sum string) store.Document {
		if err := os.MkdirAll(work, 0o700); err != nil {
			t.Fatal(err)
		}
		d, _, err := st.Add(context.Background(), store.NewDocument{Name: name, File: file, Work: work, SHA256: sum, CreatedAt: time.Now()})
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	doc := add("book.xlsx", filepath.Join(base, "doc-1", "book.xlsx"), filepath.Join(base, "doc-1", "work"), "a")
	plain := add("old.xlsx", "", filepath.Join(base, "doc-2", "work"), "b")
	h := New(Config{Host: host, Token: token, Documents: st, Feedback: st, Screen: screen})
	return feedbackApp{h, st, doc, plain}
}

func call(t *testing.T, h http.Handler, method, reqHost, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, "http://"+reqHost+path, strings.NewReader(body))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// answer calls the API and reads its JSON answer, failing unless the status is want.
func answer(t *testing.T, h http.Handler, method, path, body string, want int) map[string]any {
	t.Helper()
	w := call(t, h, method, host, "/"+token+path, body)
	if w.Code != want {
		t.Fatalf("%s %s: status %d, %s; want %d", method, path, w.Code, w.Body, want)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("%s %s: Content-Type = %q, want application/json", method, path, ct)
	}
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	return got
}

// refused calls the API and checks it answers status with a plain-text message holding said.
func refused(t *testing.T, h http.Handler, method, path, body string, status int, said string) {
	t.Helper()
	w := call(t, h, method, host, "/"+token+path, body)
	if w.Code != status || !strings.Contains(w.Body.String(), said) {
		t.Errorf("%s %s: %d %q; want %d holding %q", method, path, w.Code, w.Body, status, said)
	}
}

// without drops the members a test can't know beforehand: the times, at and updatedAt, written as text.
func without(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, e := range x {
			if _, isText := e.(string); !isText || k != "at" && k != "updatedAt" {
				out[k] = without(e)
			}
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = without(e)
		}
		return out
	}
	return v
}

func jsonOf(t *testing.T, s string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("%s: %v", s, err)
	}
	return v
}

func TestADraftIsKeptThenSentIntoWORK(t *testing.T) {
	a := newFeedbackApp(t)
	const fb = "/api/documents/1/feedback"
	answer(t, a.h, "POST", fb, `{"page":1,"said":"まず"}`, http.StatusCreated)
	answer(t, a.h, "POST", fb, `{"page":2,"said":"線が違う","boxes":[{"at":[0,0,0.5,0.5],"said":"表"}]}`, http.StatusCreated)
	got := answer(t, a.h, "POST", fb, `{"page":1,"lines":[{"from":3,"to":4,"text":"a\nb","said":"思ったこと"}]}`, http.StatusOK)
	if want := jsonOf(t, `{"reply":{"id":1,"target":"p1 words","reply":{"page":1,"said":"","lines":[{"from":3,"to":4,"text":"a\nb","said":"思ったこと"}],"boxes":[]},"sent":null}}`); !reflect.DeepEqual(without(got), want) {
		t.Errorf("a reply that takes the place of another = %v, want %v", without(got), want)
	}
	if _, err := time.Parse(time.RFC3339Nano, got["reply"].(map[string]any)["updatedAt"].(string)); err != nil {
		t.Errorf("updatedAt: %v", err)
	}

	got = answer(t, a.h, "GET", fb, "", http.StatusOK)
	draft := `[{"id":1,"target":"p1 words","reply":{"page":1,"said":"","lines":[{"from":3,"to":4,"text":"a\nb","said":"思ったこと"}],"boxes":[]},"sent":null},
		{"id":2,"target":"p2 words","reply":{"page":2,"said":"線が違う","lines":[],"boxes":[{"at":[0,0,0.5,0.5],"said":"表"}]},"sent":null}]`
	if want := jsonOf(t, `{"replies":`+draft+`,"sends":[]}`); !reflect.DeepEqual(without(got), want) {
		t.Errorf("GET feedback = %v, want %v", without(got), want)
	}

	got = answer(t, a.h, "POST", fb+"/send", "", http.StatusCreated)
	file := filepath.Join(a.doc.Work, "sent", "replies-1.json")
	line := "/docslice:slice " + a.doc.File + " " + a.doc.Work + " 画面から送った指摘 " + file + " を docslice words --from で取り込む"
	sent := strings.ReplaceAll(draft, `"sent":null`, `"sent":{"n":1}`)
	sendJSON, _ := json.Marshal(map[string]any{"n": 1, "file": file, "line": line})
	if want := jsonOf(t, `{"send":`+string(sendJSON)+`,"replies":`+sent+`}`); !reflect.DeepEqual(without(got), want) {
		t.Errorf("send = %v, want %v", without(got), want)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if want := jsonOf(t, `[{"page":1,"said":"","lines":[{"from":3,"to":4,"text":"a\nb","said":"思ったこと"}],"boxes":[]},{"page":2,"said":"線が違う","lines":[],"boxes":[{"at":[0,0,0.5,0.5],"said":"表"}]}]`); !reflect.DeepEqual(jsonOf(t, string(data)), want) {
		t.Errorf("the file sent holds %s", data)
	}

	at := got["send"].(map[string]any)["at"]
	for _, r := range got["replies"].([]any) {
		if sentAt := r.(map[string]any)["sent"].(map[string]any)["at"]; sentAt != at {
			t.Errorf("a reply sent at %v, want the send's %v", sentAt, at)
		}
	}
	refused(t, a.h, "POST", fb+"/send", "", http.StatusConflict, "nothing to send")
	answer(t, a.h, "POST", fb, `{"page":1,"said":"次"}`, http.StatusCreated)
	got = answer(t, a.h, "POST", fb+"/send", "", http.StatusCreated)
	if s := got["send"].(map[string]any); s["n"] != 2.0 || s["file"] != filepath.Join(a.doc.Work, "sent", "replies-2.json") {
		t.Errorf("the second send = %v", s)
	}
	got = answer(t, a.h, "GET", fb, "", http.StatusOK)
	if r, s := got["replies"].([]any), got["sends"].([]any); len(r) != 0 || len(s) != 2 || s[0].(map[string]any)["line"] != line {
		t.Errorf("GET feedback after two sends = %v", got)
	}
}

func TestADraftIsDeletedReplyByReplyOrWhole(t *testing.T) {
	a := newFeedbackApp(t)
	const fb = "/api/documents/1/feedback"
	answer(t, a.h, "POST", fb, `{"page":1,"said":"a"}`, http.StatusCreated)
	answer(t, a.h, "POST", fb+"/send", "", http.StatusCreated)
	answer(t, a.h, "POST", fb, `{"page":2,"said":"b"}`, http.StatusCreated)
	answer(t, a.h, "POST", fb, `{"page":3,"said":"c"}`, http.StatusCreated)
	answer(t, a.h, "POST", "/api/documents/2/feedback", `{"page":1,"said":"d"}`, http.StatusCreated)

	for _, id := range []string{"1", "4", "99", "x", "-1"} {
		refused(t, a.h, "DELETE", fb+"/"+id, "", http.StatusNotFound, "the draft has no such reply")
	}
	if w := call(t, a.h, "DELETE", host, "/"+token+fb+"/2", ""); w.Code != http.StatusNoContent || w.Body.Len() != 0 {
		t.Errorf("DELETE a reply in the draft: %d %q, want 204 and no body", w.Code, w.Body)
	}
	if got := answer(t, a.h, "DELETE", fb, "", http.StatusOK); got["deleted"] != 1.0 {
		t.Errorf("DELETE the draft = %v, want deleted 1", got)
	}
	got := answer(t, a.h, "GET", fb, "", http.StatusOK)
	if r, s := got["replies"].([]any), got["sends"].([]any); len(r) != 0 || len(s) != 1 {
		t.Errorf("after deleting: %v, want no reply and the send", got)
	}
	if got := answer(t, a.h, "GET", "/api/documents/2/feedback", "", http.StatusOK); len(got["replies"].([]any)) != 1 {
		t.Errorf("another document's draft: %v, want it untouched", got)
	}
}

func TestAReplyTheCLIWouldNotTakeIsRefused(t *testing.T) {
	a := newFeedbackApp(t)
	const fb = "/api/documents/1/feedback"
	refused(t, a.h, "POST", fb, `{"page":1}`, http.StatusBadRequest, "needs said")
	refused(t, a.h, "POST", fb, `not json`, http.StatusBadRequest, "one JSON object")
	sized := func(n int) string {
		const around = `{"page":1,"said":""}`
		return `{"page":1,"said":"` + strings.Repeat("x", n-len(around)) + `"}`
	}
	refused(t, a.h, "POST", fb, sized(maxReplyBytes+1), http.StatusRequestEntityTooLarge, "at most 1 MiB")
	if got := answer(t, a.h, "GET", fb, "", http.StatusOK); len(got["replies"].([]any)) != 0 {
		t.Errorf("after refused replies the draft holds %v", got["replies"])
	}
	answer(t, a.h, "POST", fb, sized(maxReplyBytes), http.StatusCreated)
}

func TestFeedbackOfNoSuchDocument(t *testing.T) {
	a := newFeedbackApp(t)
	for _, id := range []string{"3", "x"} {
		fb := "/api/documents/" + id + "/feedback"
		refused(t, a.h, "GET", fb, "", http.StatusNotFound, "there is no such document")
		refused(t, a.h, "POST", fb, `{"page":1,"said":"x"}`, http.StatusNotFound, "there is no such document")
		refused(t, a.h, "DELETE", fb, "", http.StatusNotFound, "there is no such document")
		refused(t, a.h, "DELETE", fb+"/1", "", http.StatusNotFound, "there is no such document")
		refused(t, a.h, "POST", fb+"/send", "", http.StatusNotFound, "there is no such document")
	}
}

func TestSendingNeedsTheFileAndAWORKToWriteIn(t *testing.T) {
	a := newFeedbackApp(t)
	answer(t, a.h, "POST", "/api/documents/2/feedback", `{"page":1,"said":"a"}`, http.StatusCreated)
	refused(t, a.h, "POST", "/api/documents/2/feedback/send", "", http.StatusConflict, "add the file again")

	answer(t, a.h, "POST", "/api/documents/1/feedback", `{"page":1,"said":"a"}`, http.StatusCreated)
	if err := os.WriteFile(filepath.Join(a.doc.Work, "sent"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	refused(t, a.h, "POST", "/api/documents/1/feedback/send", "", http.StatusInternalServerError, "nothing was sent")
	if err := os.Remove(filepath.Join(a.doc.Work, "sent")); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(a.doc.Work, a.doc.Work+".gone"); err != nil {
		t.Fatal(err)
	}
	refused(t, a.h, "POST", "/api/documents/1/feedback/send", "", http.StatusInternalServerError, "WORK folder could not be opened")
	got := answer(t, a.h, "GET", "/api/documents/1/feedback", "", http.StatusOK)
	if r, s := got["replies"].([]any), got["sends"].([]any); len(r) != 1 || r[0].(map[string]any)["sent"] != nil || len(s) != 0 {
		t.Errorf("after failed sends: %v, want the draft as it was and no send", got)
	}
}

// What is written on a page reaches the CLI's words.json; a send keeps the words of the one before it.
func TestWhatIsSentIsWhatTheCLIKeeps(t *testing.T) {
	built := clitest.Build(t).BuildBook(t)
	a := newFeedbackApp(t)
	if err := os.CopyFS(a.doc.Work, os.DirFS(built.Work)); err != nil {
		t.Fatal(err)
	}
	built.Work = a.doc.Work
	for i, reply := range []string{
		`{"page":1,"said":"表を分ける","boxes":[{"at":[0,0,0.5,0.5],"said":"これは表"},{"at":[0.5,0.5,0.5,0.5],"said":""}]}`,
		`{"page":1,"said":"","lines":[{"from":1,"to":1,"text":"見出し","said":"題にする"}],"boxes":[{"at":[0,0,1,1],"said":"線の文字を別にする"}]}`,
	} {
		answer(t, a.h, "POST", "/api/documents/1/feedback", reply, http.StatusCreated)
		sent := answer(t, a.h, "POST", "/api/documents/1/feedback/send", "", http.StatusCreated)["send"].(map[string]any)["file"].(string)
		if got, err := built.TakeWords(t, sent); err != nil || got.Refused != 0 || len(got.Words) != 1 {
			t.Fatalf("the CLI did not take %s: %v\n%s", reply, err, got.Printed)
		}
		if kept := built.PageWords(t, 1); len(kept) != i+1 {
			t.Fatalf("after send %d words.json holds %+v", i+1, kept)
		}
	}
	kept := built.PageWords(t, 1)
	if a, b := kept[0], kept[1]; a.Said != "表を分ける" || len(a.Boxes) != 2 || a.Boxes[0].Said != "これは表" || a.Boxes[1].Said != "" ||
		b.Said != "" || len(b.Boxes) != 1 || b.Boxes[0].Said != "線の文字を別にする" ||
		len(a.Lines) != 0 || len(b.Lines) != 1 || b.Lines[0] != (clitest.Lines{From: 1, To: 1, Text: "見出し", Said: "題にする"}) {
		t.Errorf("words.json holds %+v", kept)
	}
}

// A page with boxes and nothing written keeps the whole draft from being sent.
func TestBoxesWithNothingWrittenAreNotSent(t *testing.T) {
	a := newFeedbackApp(t)
	const fb = "/api/documents/1/feedback"
	answer(t, a.h, "POST", fb, `{"page":1,"said":"x"}`, http.StatusCreated)
	answer(t, a.h, "POST", fb, `{"page":2,"said":"","boxes":[{"at":[0,0,1,1],"said":""}]}`, http.StatusCreated)
	refused(t, a.h, "POST", fb+"/send", "", http.StatusConflict, "page 2 has boxes and no words")
	if got := answer(t, a.h, "GET", fb, "", http.StatusOK); len(got["replies"].([]any)) != 2 || len(got["sends"].([]any)) != 0 {
		t.Errorf("after the refused send: %v, want the draft as it was", got)
	}
	answer(t, a.h, "POST", fb, `{"page":2,"said":"","boxes":[{"at":[0,0,1,1],"said":"y"}]}`, http.StatusOK)
	answer(t, a.h, "POST", fb+"/send", "", http.StatusCreated)
}

func TestTheLineQuotesPathsAsTheListScreenDoes(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"/d/doc-1/book_v2.xlsx", "/d/doc-1/book_v2.xlsx"},
		{"/d/my book.xlsx", "'/d/my book.xlsx'"},
		{"/d/it's.xlsx", `'/d/it'\''s.xlsx'`},
		{"/d/見積.xlsx", "'/d/見積.xlsx'"},
	} {
		if got := quote(c.in); got != c.want {
			t.Errorf("quote(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	doc := store.Document{File: "/d/my book.xlsx", Work: "/d/my work"}
	if got, want := pasteLine(doc, "/d/my work/sent/replies-1.json"), "/docslice:slice '/d/my book.xlsx' '/d/my work' 画面から送った指摘 '/d/my work/sent/replies-1.json' を docslice words --from で取り込む"; got != want {
		t.Errorf("pasteLine = %q, want %q", got, want)
	}
}

func TestFeedbackRoutesKeepTheTokenHostAndHeaders(t *testing.T) {
	a := newFeedbackApp(t)
	answer(t, a.h, "POST", "/api/documents/1/feedback", `{"page":1,"said":"a"}`, http.StatusCreated)
	for _, c := range []struct{ method, path, body string }{
		{"GET", "/api/documents/1/feedback", ""},
		{"POST", "/api/documents/1/feedback", `{"page":2,"said":"b"}`},
		{"DELETE", "/api/documents/1/feedback/1", ""},
		{"POST", "/api/documents/1/feedback/send", ""},
		{"DELETE", "/api/documents/1/feedback", ""},
	} {
		for _, bad := range []struct{ host, path string }{
			{host, "/WRONGTOKEN" + c.path},
			{host, c.path},
			{"localhost:52817", "/" + token + c.path},
			{host, "/" + token + strings.Replace(c.path, "/feedback", "/x/%2e%2e/feedback", 1)},
		} {
			w := call(t, a.h, c.method, bad.host, bad.path, c.body)
			if w.Code != http.StatusForbidden {
				t.Errorf("%s %s on %s: status %d, want 403", c.method, bad.path, bad.host, w.Code)
			}
			if w.Header().Get("Content-Security-Policy") == "" {
				t.Errorf("%s %s on %s: no Content-Security-Policy", c.method, bad.path, bad.host)
			}
		}
		w := call(t, a.h, c.method, host, "/"+token+c.path, c.body)
		if w.Code >= 300 {
			t.Errorf("%s %s with the token: status %d %s", c.method, c.path, w.Code, w.Body)
		}
		for _, h := range []string{"Content-Security-Policy", "X-Content-Type-Options", "Referrer-Policy", "Cache-Control"} {
			if w.Header().Get(h) == "" {
				t.Errorf("%s %s: no %s", c.method, c.path, h)
			}
		}
	}
	got := answer(t, a.h, "GET", "/api/documents/1/feedback", "", http.StatusOK)
	if r, s := got["replies"].([]any), got["sends"].([]any); len(r) != 0 || len(s) != 1 {
		t.Errorf("after the refused calls and the passed ones: %v, want one send and an empty draft", got)
	}
}

func TestFeedbackRoutesAnswerTheirMethodsOnly(t *testing.T) {
	a := newFeedbackApp(t)
	for _, c := range []struct{ method, path string }{
		{"PUT", "/api/documents/1/feedback"},
		{"GET", "/api/documents/1/feedback/send"},
		{"DELETE", "/api/documents/1/feedback/send/x"},
		{"GET", "/api/documents/1/feedback/1"},
	} {
		if w := call(t, a.h, c.method, host, "/"+token+c.path, ""); w.Code < 400 {
			t.Errorf("%s %s: status %d, want it refused", c.method, c.path, w.Code)
		}
	}
}

// failingFeedback answers every call with err.
type failingFeedback struct{ err error }

func (f failingFeedback) Feedback(context.Context, int64) ([]store.Reply, []store.Send, error) {
	return nil, nil, f.err
}

func (f failingFeedback) PutReply(context.Context, int64, string, json.RawMessage, time.Time) (store.Reply, bool, error) {
	return store.Reply{}, false, f.err
}

func (f failingFeedback) DeleteReply(context.Context, int64, int64) error { return f.err }

func (f failingFeedback) ClearDraft(context.Context, int64) (int, error) { return 0, f.err }

func (f failingFeedback) SendDraft(context.Context, int64, time.Time, func(int, []json.RawMessage) (string, error)) (store.Send, []store.Reply, error) {
	return store.Send{}, nil, f.err
}

func TestFeedbackRoutesReportFailuresWithoutTheirCause(t *testing.T) {
	docs := documents{docs: []store.Document{{ID: 1, Name: "book.xlsx", File: "/d/book.xlsx", Work: t.TempDir()}}}
	routes := []struct{ method, path, body, said string }{
		{"GET", "/api/documents/1/feedback", "", "could not be read from the database"},
		{"POST", "/api/documents/1/feedback", `{"page":1,"said":"x"}`, "could not be saved"},
		{"DELETE", "/api/documents/1/feedback/1", "", "could not be saved"},
		{"DELETE", "/api/documents/1/feedback", "", "could not be saved"},
		{"POST", "/api/documents/1/feedback/send", "", "could not be recorded"},
	}
	cause := errors.New("disk I/O error at /secret/path")
	failing := New(Config{Host: host, Token: token, Documents: docs, Feedback: failingFeedback{cause}, Screen: screen})
	gone := New(Config{Host: host, Token: token, Documents: docs, Feedback: failingFeedback{store.ErrNoDocument}, Screen: screen})
	brokenDocs := New(Config{Host: host, Token: token, Documents: documents{err: cause}, Feedback: failingFeedback{}, Screen: screen})
	for _, c := range routes {
		w := call(t, failing, c.method, host, "/"+token+c.path, c.body)
		if w.Code != http.StatusInternalServerError || !strings.Contains(w.Body.String(), c.said) || strings.Contains(w.Body.String(), "secret") {
			t.Errorf("%s %s with the database failing: %d %q; want 500 holding %q, without the cause", c.method, c.path, w.Code, w.Body, c.said)
		}
		refused(t, gone, c.method, c.path, c.body, http.StatusNotFound, "there is no such document")
		w = call(t, brokenDocs, c.method, host, "/"+token+c.path, c.body)
		if w.Code != http.StatusInternalServerError || w.Body.String() != "the document could not be read from the database\n" {
			t.Errorf("%s %s with the documents failing: %d %q; want 500 saying only that", c.method, c.path, w.Code, w.Body)
		}
	}
}

type failingBody struct{}

func (failingBody) Read([]byte) (int, error) { return 0, errors.New("connection reset") }

func TestAReplyThatCanNotBeReadIsRefused(t *testing.T) {
	a := newFeedbackApp(t)
	r := httptest.NewRequest("POST", "http://"+host+"/"+token+"/api/documents/1/feedback", failingBody{})
	w := httptest.NewRecorder()
	a.h.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "could not be read") {
		t.Errorf("a body that fails: %d %q, want 400", w.Code, w.Body)
	}
}
