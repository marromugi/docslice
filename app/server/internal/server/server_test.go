package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/marromugi/docslice/app/internal/store"
)

const (
	host  = "127.0.0.1:52817"
	token = "TESTTOKENTESTTOKENTESTTOKEN"
	// escapedToken is token with its first letter percent-encoded.
	escapedToken = "%54" + "ESTTOKENTESTTOKENTESTTOKEN"
)

type documents struct {
	docs []store.Document
	err  error
}

func (d documents) Documents(context.Context) ([]store.Document, error) { return d.docs, d.err }

func (d documents) Document(_ context.Context, id int64) (store.Document, error) {
	if d.err != nil {
		return store.Document{}, d.err
	}
	for _, doc := range d.docs {
		if doc.ID == id {
			return doc, nil
		}
	}
	return store.Document{}, store.ErrNoDocument
}

var screen = fstest.MapFS{
	"index.html":       {Data: []byte("<!doctype html><head><title>docslice</title>")},
	"assets/index.js":  {Data: []byte("console.log(1)")},
	"assets/index.css": {Data: []byte("body{}")},
}

func handler(d documents) http.Handler {
	return New(Config{Host: host, Token: token, Documents: d, Screen: screen})
}

func get(t *testing.T, h http.Handler, reqHost, path string) *http.Response {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, "http://"+reqHost+path, nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Result()
}

func body(t *testing.T, res *http.Response) string {
	t.Helper()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return string(b)
}

func TestRefusesARequestWithoutTheToken(t *testing.T) {
	h := handler(documents{})
	for _, path := range []string{
		"/",
		"/index.html",
		"/api/documents",
		"/assets/index.js",
		"/WRONGTOKENWRONGTOKENWRONGT/",
		"/WRONGTOKENWRONGTOKENWRONGT/api/documents",
		"/" + token[:len(token)-1] + "/api/documents",
		"/" + token + "X/api/documents",
		"/" + token + "/..",
		"/" + token + "/../",
		"/" + token + "/../x",
		"/" + token + "/api/../../",
		"/" + token + "/%2e%2e/api/documents",
		"/" + escapedToken + "/",
		"/" + escapedToken + "/api/documents",
		"/" + token + "/../" + escapedToken + "/",
		"/" + token + "/../x/..%2f" + token,
		"/" + token + "/%2e%2e/" + escapedToken + "/.",
		"/" + token + "/" + token + "/%2e%2e",
		"/" + token + "/assets%2Findex.js",
		"/" + token + "/a%5Cb",
		"/" + token + `/a\b`,
		"/" + token + `/x/%2e%2e/"`,
		"/" + token + "/a%2fb/{",
		"/" + escapedToken + "/{",
		"/" + escapedToken + `/"/../api/documents`,
	} {
		res := get(t, h, host, path)
		if res.StatusCode != http.StatusForbidden {
			t.Errorf("GET %s: status %d, want 403", path, res.StatusCode)
		}
	}
}

func TestRefusesARequestWithAnotherHost(t *testing.T) {
	h := handler(documents{})
	for _, reqHost := range []string{"localhost:52817", "127.0.0.1:52818", "127.0.0.1", "evil.example:52817", "[::1]:52817"} {
		for _, path := range []string{"/" + token + "/", "/" + token + "/api/documents"} {
			res := get(t, h, reqHost, path)
			if res.StatusCode != http.StatusForbidden {
				t.Errorf("GET %s with Host %s: status %d, want 403", path, reqHost, res.StatusCode)
			}
		}
	}
}

func TestServesTheScreenUnderTheToken(t *testing.T) {
	h := handler(documents{})

	res := get(t, h, host, "/"+token+"/")
	if res.StatusCode != http.StatusOK || body(t, res) != index {
		t.Errorf("GET /TOKEN/: status %d, want 200 with index.html under <base href=\"/TOKEN/\">", res.StatusCode)
	}

	res = get(t, h, host, "/"+token+"/assets/index.js")
	if res.StatusCode != http.StatusOK || body(t, res) != "console.log(1)" {
		t.Errorf("GET /TOKEN/assets/index.js: status %d, want 200 with the file", res.StatusCode)
	}

	res = get(t, h, host, "/"+token+"/api/nothing")
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("GET /TOKEN/api/nothing: status %d, want 404", res.StatusCode)
	}
}

// index is the screen's index.html as served: with <base> at the token, so its relative URLs resolve there.
const index = `<!doctype html><head><base href="/` + token + `/"><title>docslice</title>`

func TestServesTheScreenAtItsOwnURLs(t *testing.T) {
	h := handler(documents{})
	for _, p := range []string{"/documents", "/documents/", "/documents/1", "/documents/1/", "/documents/1?page=2", "/x/y/z", "/assets/missing.js"} {
		res := get(t, h, host, "/"+token+p)
		if got := body(t, res); res.StatusCode != http.StatusOK || got != index || res.Header.Get("Content-Type") != "text/html; charset=utf-8" {
			t.Errorf("GET /TOKEN%s: status %d, type %q, body %q; want 200 with index.html", p, res.StatusCode, res.Header.Get("Content-Type"), got)
		}
	}

	r := httptest.NewRequest(http.MethodHead, "http://"+host+"/"+token+"/documents/1", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "text/html; charset=utf-8" {
		t.Errorf("HEAD /TOKEN/documents/1: status %d, type %q; want 200 as index.html", w.Code, w.Header().Get("Content-Type"))
	}

	r = httptest.NewRequest(http.MethodPost, "http://"+host+"/"+token+"/documents/1", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code == http.StatusOK || strings.Contains(w.Body.String(), "<base") {
		t.Errorf("POST /TOKEN/documents/1: status %d with index.html, want it refused", w.Code)
	}
}

func TestReportsAScreenWithoutAHeadWithoutServingIt(t *testing.T) {
	h := New(Config{Host: host, Token: token, Documents: documents{}, Screen: fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>docslice</title>")}}})
	for _, p := range []string{"/", "/documents/1"} {
		res := get(t, h, host, "/"+token+p)
		if got := body(t, res); res.StatusCode != http.StatusInternalServerError || strings.Contains(got, "<title>") {
			t.Errorf("GET /TOKEN%s: status %d, body %q; want 500 without the page", p, res.StatusCode, got)
		}
	}
}

func TestServesANameThatOnlyLooksEncodedOnce(t *testing.T) {
	h := handler(documents{})
	for _, p := range []string{"/" + token + "/%252e%252e", "/" + token + "/%252f"} {
		if res := get(t, h, host, p); res.StatusCode == http.StatusForbidden {
			t.Errorf("GET %s: refused, want it looked up as a name under the token", p)
		}
	}
}

func TestRedirectsKeepTheToken(t *testing.T) {
	h := handler(documents{})
	for _, path := range []string{
		"/" + token,
		"/" + token + "/index.html",
		"/" + token + "/assets",
		"/" + token + "/api",
		"/" + token + "//api/documents",
		"/" + token + "/./api/documents",
		"/" + token + "/x/../api/documents",
	} {
		res := get(t, h, host, path)
		if res.StatusCode < 300 || res.StatusCode >= 400 {
			t.Errorf("GET %s: status %d, want a redirect", path, res.StatusCode)
			continue
		}
		loc := res.Header.Get("Location")
		target, err := url.Parse(loc)
		if err != nil {
			t.Fatalf("GET %s: Location %q: %v", path, loc, err)
		}
		next := (&url.URL{Path: path}).ResolveReference(target).Path
		if !strings.HasPrefix(next, "/"+token+"/") {
			t.Errorf("GET %s: redirects to %q, which leaves /TOKEN/", path, loc)
			continue
		}
		if again := get(t, h, host, next); again.StatusCode != http.StatusOK && again.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s: following %q gives status %d", path, loc, again.StatusCode)
		}
	}
}

func TestEveryResponseCarriesTheSecurityHeaders(t *testing.T) {
	want := map[string]string{
		"Content-Security-Policy": "default-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'",
		"Referrer-Policy":         "no-referrer",
		"X-Content-Type-Options":  "nosniff",
		"Cache-Control":           "no-store",
	}
	h := handler(documents{docs: []store.Document{}})
	for _, req := range []struct{ host, path string }{
		{host, "/" + token + "/"},
		{host, "/" + token + "/api/documents"},
		{host, "/"},
		{"localhost:52817", "/" + token + "/"},
	} {
		res := get(t, h, req.host, req.path)
		for k, v := range want {
			if got := res.Header.Get(k); got != v {
				t.Errorf("GET %s (Host %s): %s = %q, want %q", req.path, req.host, k, got, v)
			}
		}
	}
}

func TestListsDocumentsOnlyOnGET(t *testing.T) {
	h := handler(documents{docs: []store.Document{{ID: 1, Name: "a", Work: "/w"}}})
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		r := httptest.NewRequest(method, "http://"+host+"/"+token+"/api/documents", nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code == http.StatusOK {
			t.Errorf("%s /TOKEN/api/documents: status 200, want it not to list", method)
		}
	}
}

func TestListsDocuments(t *testing.T) {
	created := time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC)
	h := handler(documents{docs: []store.Document{{ID: 3, Name: "deck.pptx", File: "/d/deck.pptx", Work: "/w/deck", CreatedAt: created}}})

	res := get(t, h, host, "/"+token+"/api/documents")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET /TOKEN/api/documents: status %d, want 200", res.StatusCode)
	}
	if ct := res.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var got struct {
		Documents []map[string]any `json:"documents"`
	}
	if err := json.Unmarshal([]byte(body(t, res)), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	want := map[string]any{"id": 3.0, "name": "deck.pptx", "file": "/d/deck.pptx", "work": "/w/deck", "createdAt": "2026-12-11T08:00:00Z"}
	if len(got.Documents) != 1 {
		t.Fatalf("documents = %v, want one", got.Documents)
	}
	for k, v := range want {
		if got.Documents[0][k] != v {
			t.Errorf("documents[0][%q] = %v, want %v", k, got.Documents[0][k], v)
		}
	}
}

func TestListsNoDocumentsAsAnEmptyArray(t *testing.T) {
	res := get(t, handler(documents{docs: []store.Document{}}), host, "/"+token+"/api/documents")
	if got := body(t, res); got != "{\"documents\":[]}\n" {
		t.Errorf("body = %q, want an empty documents array", got)
	}
}

func TestReportsAFailedListWithoutItsCause(t *testing.T) {
	res := get(t, handler(documents{err: errors.New("disk I/O error at /secret/path")}), host, "/"+token+"/api/documents")
	if res.StatusCode != http.StatusInternalServerError {
		t.Errorf("status %d, want 500", res.StatusCode)
	}
	if b := body(t, res); b != "the document list could not be read from the database\n" {
		t.Errorf("body = %q, want the message for people only", b)
	}
}

func TestValidTokenTakesLettersAndDigitsOnly(t *testing.T) {
	for tok, want := range map[string]bool{"": false, "aZ09": true, "abcxyzABCXYZ0123456789": true, "a-b": false, "a/b": false, "{x}": false, "é": false} {
		if got := validToken(tok); got != want {
			t.Errorf("validToken(%q) = %v, want %v", tok, got, want)
		}
	}
}

func TestNewRefusesAnEmptyHostOrAMalformedToken(t *testing.T) {
	for _, c := range []Config{{Host: host}, {Token: token}, {Host: host, Token: "a/b"}, {Host: host, Token: "{x}"}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("New(%+v) did not panic", c)
				}
			}()
			New(Config{Host: c.Host, Token: c.Token, Documents: documents{}, Screen: screen})
		}()
	}
}

// Every path made of up to four of these segments either is refused, or is answered under /TOKEN/, or redirects to a
// path under /TOKEN/.
func TestNoPathIsAnsweredOrRedirectedOutsideTheToken(t *testing.T) {
	h := handler(documents{docs: []store.Document{}})
	pieces := []string{token, escapedToken, "..", "%2e%2e", "%2E.", ".", "", "x", "api", "documents", "..%2f" + token, "a%5cb", `a\b`, `"`, "{", "assets", "index.html"}
	var walk func(p string, depth int)
	walk = func(p string, depth int) {
		if depth > 0 {
			check(t, h, p)
		}
		if depth == 4 {
			return
		}
		for _, piece := range pieces {
			walk(p+"/"+piece, depth+1)
		}
	}
	walk("", 0)
}

func check(t *testing.T, h http.Handler, p string) {
	t.Helper()
	u, err := url.ParseRequestURI(p)
	if err != nil {
		t.Fatalf("GET %s: not a request path: %v", p, err)
	}
	r := httptest.NewRequest(http.MethodGet, "http://"+host+"/", nil)
	r.URL = u
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	under := func(q string) bool { return strings.HasPrefix(q, "/"+token+"/") || q == "/"+token }
	switch {
	case w.Code == http.StatusForbidden:
	case w.Code >= 300 && w.Code < 400:
		loc, err := url.Parse(w.Header().Get("Location"))
		if err != nil {
			t.Errorf("GET %s: unparsable Location %q", p, w.Header().Get("Location"))
			return
		}
		if next := r.URL.ResolveReference(loc).EscapedPath(); !under(next) {
			t.Errorf("GET %s: %d redirects to %s, outside /TOKEN/", p, w.Code, next)
		}
	default:
		if !under(path.Clean(sentPath(r.URL))) {
			t.Errorf("GET %s: status %d outside /TOKEN/", p, w.Code)
		}
	}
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
