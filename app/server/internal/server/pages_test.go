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

	"github.com/marromugi/docslice/app/internal/store"
)

func workFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "work", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// withWork returns a handler over one document, id 7, whose WORK holds pages as the CLI leaves them:
//   - p1: built after PR #71, with page.md and page.png
//   - p2: not built
//   - p3: a chart and nothing else, built; only doubts.json says so
//   - p4: a chart and nothing else, not built; only grid says so
//   - p5: built before PR #71
//   - p6: a slide with a flow question
//   - p7: doubts.json as while build writes it again
func withWork(t *testing.T) http.Handler {
	t.Helper()
	dir := t.TempDir()
	for p, b := range map[string][]byte{
		"events.jsonl":   nil,
		"p1/doubts.json": workFixture(t, "sheet.json"),
		"p1/page.md":     []byte("見出し\n"),
		"p1/page.png":    []byte("\x89PNG\r\n\x1a\nthe picture"),
		"p1/area_2.png":  []byte("\x89PNG\r\n\x1a\narea two"),
		"p1/flow_2.svg":  []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`),
		"p1/notes.txt":   []byte("not a picture"),
		"p1/.x.png":      []byte("hidden"),
		"p1/photo.jpg":   []byte("a picture build does not write"),
		"p2/grid.png":    nil,
		"p3/doubts.json": workFixture(t, "chart.json"),
		"p3/page.md":     []byte("（グラフだけのシート。絵にできなかった）\n"),
		"p5/doubts.json": workFixture(t, "before-lines.json"),
		"p5/page.md":     []byte("old\n"),
		"p6/doubts.json": workFixture(t, "slide.json"),
		"p7/doubts.json": nil,
	} {
		full := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "p4"), 0o755); err != nil {
		t.Fatal(err)
	}
	return handler(documents{
		docs: []store.Document{{ID: 7, Name: "book.xlsx", File: "/d/book.xlsx", Work: dir}},
		grid: []store.GridPage{{Page: 1, Name: "Data"}, {Page: 2, Name: "Secret", Hidden: true}, {Page: 3}, {Page: 4, ChartOnly: true}, {Page: 9, Name: "Gone"}},
	})
}

func getJSON(t *testing.T, h http.Handler, path string) map[string]any {
	t.Helper()
	res := get(t, h, host, "/"+token+path)
	b := body(t, res)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: status %d, %s", path, res.StatusCode, b)
	}
	if ct := res.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("GET %s: Content-Type = %q, want application/json", path, ct)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(b), &got); err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	return got
}

// asJSON is want as it reads back from JSON, so that it compares with a decoded body.
func asJSON(t *testing.T, want string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(want), &v); err != nil {
		t.Fatalf("want is not JSON: %v", err)
	}
	return v
}

func TestDocumentListsItsPages(t *testing.T) {
	got := getJSON(t, withWork(t), "/api/documents/7")
	doc := got["document"].(map[string]any)
	if doc["id"] != 7.0 || doc["name"] != "book.xlsx" || doc["file"] != "/d/book.xlsx" {
		t.Errorf("document = %v, want document 7", doc)
	}
	want := asJSON(t, `[
		{"n": 1, "name": "Data", "hidden": false, "chartOnly": false, "built": true, "unreadable": false, "doubts": 2},
		{"n": 2, "name": "Secret", "hidden": true, "chartOnly": false, "built": false, "unreadable": false, "doubts": null},
		{"n": 3, "name": null, "hidden": false, "chartOnly": true, "built": true, "unreadable": false, "doubts": 1},
		{"n": 4, "name": null, "hidden": false, "chartOnly": true, "built": false, "unreadable": false, "doubts": null},
		{"n": 5, "name": null, "hidden": false, "chartOnly": false, "built": true, "unreadable": false, "doubts": 2},
		{"n": 6, "name": null, "hidden": false, "chartOnly": false, "built": true, "unreadable": false, "doubts": 1},
		{"n": 7, "name": null, "hidden": false, "chartOnly": false, "built": true, "unreadable": true, "doubts": null}
	]`)
	if !reflect.DeepEqual(got["pages"], want) {
		t.Errorf("pages = %v, want %v", got["pages"], want)
	}
}

func TestDocumentWithAnEmptyWorkHasNoPages(t *testing.T) {
	h := handler(documents{docs: []store.Document{{ID: 1, Name: "a.pptx", Work: t.TempDir()}}})
	if got := getJSON(t, h, "/api/documents/1"); !reflect.DeepEqual(got["pages"], []any{}) {
		t.Errorf("pages = %#v, want an empty list", got["pages"])
	}
}

func TestPageAnswersWhatBuildWrote(t *testing.T) {
	got := getJSON(t, withWork(t), "/api/documents/7/pages/1")
	want := asJSON(t, `{
		"n": 1, "built": true, "chartOnly": false, "picture": true, "linesKept": true,
		"size": [637.5, 411],
		"areas": [{"n": 1, "kind": "text", "label": "見出し", "box": [0, 0, 70, 60], "pageMdLines": [1, 3], "flow": false, "omitted": false}],
		"doubts": [
			{"id": "charts", "what": "グラフを絵にできなかった", "areas": [], "within": null, "options": null, "write": null, "choices": ["accept"], "note": null},
			{"id": "loose", "what": "橙の枠のものは、緑の枠のどの領域にも入っていません。どうしますか", "areas": [], "within": null, "options": null, "write": null, "choices": ["accept", "into", "omit"], "note": null}
		],
		"pageMdLinesInNoArea": [{"key": "note1", "lines": [5, 5]}, {"key": "note2", "lines": [7, 8]}, {"key": "note3", "lines": [10, 10]}, {"key": "loose", "lines": [12, 16]}],
		"markdown": "見出し\n", "markdownMark": "071361977f25a2288bd8dc161a7a41fce27dca1e981e65cbb30a6f285d4cfdc0", "handEdited": false, "textCheck": null
	}`)
	if !reflect.DeepEqual(any(got), want) {
		t.Errorf("page = %v\nwant %v", got, want)
	}
}

// What the CLI's check found is told with the page, and whether page.md is still the one checked.
func TestPageTellsWhichTextsAreMissing(t *testing.T) {
	dir := t.TempDir()
	h := handler(documents{docs: []store.Document{{ID: 7, Name: "book.xlsx", File: "/d/book.xlsx", Work: dir}}})
	for _, c := range []struct{ check, want string }{
		{`{"page_md": "071361977f25a2288bd8dc161a7a41fce27dca1e981e65cbb30a6f285d4cfdc0", "missing": [{"text": "受付", "now": 0, "built": 2}]}`,
			`{"missing": [{"text": "受付", "now": 0, "built": 2}], "current": true}`},
		{`{"page_md": "another", "missing": []}`, `{"missing": [], "current": false}`},
	} {
		for name, data := range map[string][]byte{"doubts.json": workFixture(t, "sheet.json"), "page.md": []byte("見出し\n"), "check.json": []byte(c.check)} {
			if err := os.MkdirAll(filepath.Join(dir, "p1"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "p1", name), data, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if got := getJSON(t, h, "/api/documents/7/pages/1")["textCheck"]; !reflect.DeepEqual(got, asJSON(t, c.want)) {
			t.Errorf("textCheck of %s = %v, want %s", c.check, got, c.want)
		}
	}
}

// Each case the screen tells apart: not built, a chart built or not, built before the lines were kept.
func TestPageTellsEachCaseApart(t *testing.T) {
	h := withWork(t)
	for n, want := range map[string]string{
		"2": `{"n": 2, "built": false, "chartOnly": false, "picture": false, "linesKept": false, "size": null, "areas": null, "doubts": null, "pageMdLinesInNoArea": null, "markdown": null, "markdownMark": null, "handEdited": false, "textCheck": null}`,
		"3": `{"n": 3, "built": true, "chartOnly": true, "picture": false, "linesKept": false, "size": null, "areas": null,
			"doubts": [{"id": "charts", "what": "グラフを絵にできなかった", "areas": [], "within": null, "options": null, "write": null, "choices": ["accept"], "note": null}],
			"pageMdLinesInNoArea": null, "markdown": "（グラフだけのシート。絵にできなかった）\n", "markdownMark": "6bc9e782522097c7e4065e84151fa6c65fe1edfeda6838b9eb575d1f4c021ea7", "handEdited": false, "textCheck": null}`,
		"4": `{"n": 4, "built": false, "chartOnly": true, "picture": false, "linesKept": false, "size": null, "areas": null, "doubts": null, "pageMdLinesInNoArea": null, "markdown": null, "markdownMark": null, "handEdited": false, "textCheck": null}`,
	} {
		if got := getJSON(t, h, "/api/documents/7/pages/"+n); !reflect.DeepEqual(any(got), asJSON(t, want)) {
			t.Errorf("page %s = %v\nwant %s", n, got, want)
		}
	}
	got := getJSON(t, h, "/api/documents/7/pages/5")
	areas, _ := got["areas"].([]any)
	if got["built"] != true || got["picture"] != false || got["linesKept"] != false || got["pageMdLinesInNoArea"] != nil ||
		len(areas) != 1 || areas[0].(map[string]any)["pageMdLines"] != nil || got["size"] == nil {
		t.Errorf("page 5 = %v, want built, with its areas and size but no picture or lines", got)
	}
}

func TestPageAnswersAFlowQuestion(t *testing.T) {
	got := getJSON(t, withWork(t), "/api/documents/7/pages/6")
	doubts, _ := got["doubts"].([]any)
	if len(doubts) != 1 {
		t.Fatalf("doubts = %v, want one", got["doubts"])
	}
	d := doubts[0].(map[string]any)
	options, _ := d["options"].([]any)
	if d["id"] != "flow-2-n2" || d["within"] != 2.0 || len(options) != 3 || d["write"] == nil ||
		!reflect.DeepEqual(options[0], asJSON(t, `{"says": "いまのまま（箱の名前 = 2「開始」、線 C のラベル = 1「請求」）", "value": "name=2 C=1"}`)) {
		t.Errorf("doubt = %v, want the flow question with its within, options and write", d)
	}
	if !reflect.DeepEqual(got["pageMdLinesInNoArea"], []any{}) || got["linesKept"] != true {
		t.Errorf("page = %v, want lines kept and none in no area", got)
	}
}

func TestPageBeingWrittenAgainIsAFailure(t *testing.T) {
	res := get(t, withWork(t), host, "/"+token+"/api/documents/7/pages/7")
	if b := body(t, res); res.StatusCode != http.StatusInternalServerError || b != "the page could not be read from the WORK folder; if build is running, ask again\n" {
		t.Errorf("status %d, body %q; want 500 asking to ask again", res.StatusCode, b)
	}
}

func TestPictureAnswersPagePng(t *testing.T) {
	res := get(t, withWork(t), host, "/"+token+"/api/documents/7/pages/1/picture")
	if b := body(t, res); res.StatusCode != http.StatusOK || b != "\x89PNG\r\n\x1a\nthe picture" {
		t.Errorf("status %d, body %q; want 200 with page.png", res.StatusCode, b)
	}
	if ct := res.Header.Get("Content-Type"); ct != "image/png" {
		t.Errorf("Content-Type = %q, want image/png", ct)
	}
}

func TestImageAnswersAPictureBesidePageMd(t *testing.T) {
	h := withWork(t)
	for name, want := range map[string]string{"area_2.png": "image/png", "flow_2.svg": "image/svg+xml"} {
		res := get(t, h, host, "/"+token+"/api/documents/7/pages/1/files/"+name)
		if b := body(t, res); res.StatusCode != http.StatusOK || b == "" {
			t.Errorf("%s: status %d, body %q; want 200 with the file", name, res.StatusCode, b)
		}
		if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, want) {
			t.Errorf("%s: Content-Type = %q, want %s", name, ct, want)
		}
		if csp := res.Header.Get("Content-Security-Policy"); csp != "sandbox; default-src 'none'; img-src data:; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'" {
			t.Errorf("%s: Content-Security-Policy = %q, want it sandboxed and framed nowhere", name, csp)
		}
	}
}

func TestImageIsOnlyAPictureInThePageFolder(t *testing.T) {
	h := withWork(t)
	for _, path := range []string{
		"/api/documents/7/pages/1/files/notes.txt",
		"/api/documents/7/pages/1/files/photo.jpg",
		"/api/documents/7/pages/1/files/page.md",
		"/api/documents/7/pages/1/files/missing.png",
		"/api/documents/7/pages/1/files/.x.png",
	} {
		res := get(t, h, host, "/"+token+path)
		if b := body(t, res); res.StatusCode != http.StatusNotFound || b != "the page has no such picture\n" {
			t.Errorf("GET %s: %d %q, want 404", path, res.StatusCode, b)
		}
	}
	if res := get(t, h, host, "/"+token+"/api/documents/7/pages/1/files/..%2Fp2%2Fgrid.png"); res.StatusCode == http.StatusOK {
		t.Errorf("a name leading out of the page's folder is answered")
	}
	res := get(t, h, host, "/"+token+"/api/documents/7/pages/9/files/area_2.png")
	if b := body(t, res); res.StatusCode != http.StatusNotFound || b != "there is no such page\n" {
		t.Errorf("page 9: %d %q, want 404 there is no such page", res.StatusCode, b)
	}
}

func TestPictureOfAPageWithoutOne(t *testing.T) {
	h := withWork(t)
	for path, want := range map[string]string{
		"/api/documents/7/pages/2/picture": "this page has no picture; build it again to make one\n",
		"/api/documents/7/pages/5/picture": "this page has no picture; build it again to make one\n",
		"/api/documents/7/pages/9/picture": "there is no such page\n",
	} {
		res := get(t, h, host, "/"+token+path)
		if b := body(t, res); res.StatusCode != http.StatusNotFound || b != want {
			t.Errorf("GET %s: %d %q, want 404 %q", path, res.StatusCode, b, want)
		}
	}
}

func TestNoSuchDocumentOrPage(t *testing.T) {
	h := withWork(t)
	for path, want := range map[string]string{
		"/api/documents/8":                              "there is no such document\n",
		"/api/documents/x":                              "there is no such document\n",
		"/api/documents/99999999999999999999":           "there is no such document\n",
		"/api/documents/8/pages/1":                      "there is no such document\n",
		"/api/documents/8/pages/1/picture":              "there is no such document\n",
		"/api/documents/8/pages/1/files/area_2.png":     "there is no such document\n",
		"/api/documents/7/pages/0/files/area_2.png":     "there is no such page\n",
		"/api/documents/7/pages/9":                      "there is no such page\n",
		"/api/documents/7/pages/0":                      "there is no such page\n",
		"/api/documents/7/pages/-1":                     "there is no such page\n",
		"/api/documents/7/pages/1.5":                    "there is no such page\n",
		"/api/documents/7/pages/p1":                     "there is no such page\n",
		"/api/documents/7/pages/99999999999999999999":   "there is no such page\n",
		"/api/documents/7/pages/0/picture":              "there is no such page\n",
		"/api/documents/7/pages/x/picture":              "there is no such page\n",
		"/api/documents/7/pages/%20/picture":            "there is no such page\n",
		"/api/documents/7/pages/1/picture/x":            "there is no such API\n",
		"/api/documents/7/pages":                        "there is no such API\n",
		"/api/documents/7/pages/1/doubts.json":          "there is no such API\n",
		"/api/documents/7/pages/events.jsonl":           "there is no such page\n",
		"/api/documents/7/pages/..%252f..%252fetc/x":    "there is no such API\n",
		"/api/documents/7/pages/1%252fpage.png/picture": "there is no such page\n",
	} {
		res := get(t, h, host, "/"+token+path)
		if b := body(t, res); res.StatusCode != http.StatusNotFound || b != want {
			t.Errorf("GET %s: %d %q, want 404 %q", path, res.StatusCode, b, want)
		}
	}
}

// The document itself also answers DELETE, and nothing but GET and DELETE.
func TestPageRoutesAnswerOnlyGET(t *testing.T) {
	h := withWork(t)
	for _, path := range []string{"/api/documents/7", "/api/documents/7/pages/1", "/api/documents/7/pages/1/picture", "/api/documents/7/pages/1/files/area_2.png"} {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
			if method == http.MethodDelete && path == "/api/documents/7" {
				continue
			}
			r := httptest.NewRequest(method, "http://"+host+"/"+token+path, nil)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code == http.StatusOK {
				t.Errorf("%s %s: status 200, want it refused", method, path)
			}
		}
	}
}

func TestPageRoutesRefuseAnotherTokenOrHost(t *testing.T) {
	h := withWork(t)
	for _, path := range []string{"/api/documents/7", "/api/documents/7/pages/1", "/api/documents/7/pages/1/picture"} {
		for _, p := range []string{path, "/WRONGTOKENWRONGTOKENWRONGT" + path, "/" + token[:len(token)-1] + path, "/" + escapedToken + path} {
			if res := get(t, h, host, p); res.StatusCode != http.StatusForbidden {
				t.Errorf("GET %s: status %d, want 403", p, res.StatusCode)
			}
		}
		for _, reqHost := range []string{"localhost:52817", "127.0.0.1:52818", "evil.example:52817"} {
			if res := get(t, h, reqHost, "/"+token+path); res.StatusCode != http.StatusForbidden {
				t.Errorf("GET %s with Host %s: status %d, want 403", path, reqHost, res.StatusCode)
			}
		}
		res := get(t, h, host, "/"+token+path)
		if res.StatusCode != http.StatusOK || res.Header.Get("Content-Security-Policy") == "" || res.Header.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("GET %s: status %d, headers %v; want 200 with the security headers", path, res.StatusCode, res.Header)
		}
	}
}

type failingGrid struct{ documents }

func (failingGrid) GridPages(context.Context, int64) ([]store.GridPage, error) {
	return nil, errors.New("disk I/O error at /secret/path")
}

func TestPageRoutesReportFailuresWithoutTheirCause(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "secret", "gone")
	broken := t.TempDir()
	if err := os.MkdirAll(filepath.Join(broken, "p1"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(broken, "p1", "doubts.json"), []byte("{secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	linked := t.TempDir()
	if err := os.Mkdir(filepath.Join(linked, "p1"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(broken, "p1", "doubts.json"), filepath.Join(linked, "p1", "doubts.json")); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		d    Documents
		path string
	}{
		"database":            {documents{err: errors.New("disk I/O error at /secret/path")}, "/api/documents/1"},
		"database, page":      {documents{err: errors.New("disk I/O error at /secret/path")}, "/api/documents/1/pages/1"},
		"no WORK":             {documents{docs: []store.Document{{ID: 1, Work: missing}}}, "/api/documents/1"},
		"no WORK, picture":    {documents{docs: []store.Document{{ID: 1, Work: missing}}}, "/api/documents/1/pages/1/picture"},
		"bad doubts.json":     {documents{docs: []store.Document{{ID: 1, Work: broken}}}, "/api/documents/1/pages/1"},
		"doubts.json outside": {documents{docs: []store.Document{{ID: 1, Work: linked}}}, "/api/documents/1/pages/1"},
		"grid":                {failingGrid{documents{docs: []store.Document{{ID: 1, Work: broken}}}}, "/api/documents/1"},
		"grid, page":          {failingGrid{documents{docs: []store.Document{{ID: 1, Work: broken}}}}, "/api/documents/1/pages/1"},
	} {
		res := get(t, New(Config{Host: host, Token: token, Documents: c.d, Screen: screen}), host, "/"+token+c.path)
		if b := body(t, res); res.StatusCode != http.StatusInternalServerError || strings.Contains(b, "secret") || strings.Contains(b, "{") {
			t.Errorf("%s: status %d, body %q; want 500 with only a message for people", name, res.StatusCode, b)
		} else if name != "bad doubts.json" && strings.Contains(b, "ask again") {
			t.Errorf("%s: body %q; only a doubts.json being written is asked again", name, b)
		}
	}
}
