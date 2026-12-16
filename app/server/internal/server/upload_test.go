package server

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/app/internal/upload"
)

// workbook returns the bytes of a zip that reads as an .xlsx.
func workbook(t *testing.T, marker string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, n := range []string{"xl/workbook.xml", marker} {
		if _, err := z.Create(n); err != nil {
			t.Fatalf("zip: %v", err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatalf("zip: %v", err)
	}
	return b.Bytes()
}

// form returns a multipart body with one part named field holding content as the file name.
func form(t *testing.T, field, name string, content []byte) (string, io.Reader) {
	t.Helper()
	var b bytes.Buffer
	m := multipart.NewWriter(&b)
	p, err := m.CreateFormFile(field, name)
	if err != nil {
		t.Fatalf("multipart: %v", err)
	}
	p.Write(content)
	if err := m.Close(); err != nil {
		t.Fatalf("multipart: %v", err)
	}
	return m.FormDataContentType(), &b
}

type app struct {
	h   http.Handler
	dir string
	st  *store.Store
}

func uploadApp(t *testing.T) app {
	t.Helper()
	base := t.TempDir()
	st, err := store.Open(context.Background(), filepath.Join(base, "app.db"))
	if err != nil {
		t.Fatalf("open the store: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	dir := filepath.Join(base, "documents")
	return app{New(Config{Host: host, Token: token, Documents: st, Uploads: upload.New(dir, st), Screen: screen}), dir, st}
}

func post(t *testing.T, h http.Handler, reqHost, path, contentType string, body io.Reader) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "http://"+reqHost+path, body)
	r.Header.Set("Content-Type", contentType)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

type added struct {
	Document map[string]any `json:"document"`
}

func decodeAdded(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var a added
	if err := json.Unmarshal(w.Body.Bytes(), &a); err != nil {
		t.Fatalf("decode %q: %v", w.Body.String(), err)
	}
	return a.Document
}

func folders(t *testing.T, dir string) int {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("read %s: %v", dir, err)
	}
	return len(es)
}

func TestUploadMakesTheFolderAndTheRow(t *testing.T) {
	a := uploadApp(t)
	content := workbook(t, "one")
	ct, sent := form(t, "file", "book.xlsx", content)
	w := post(t, a.h, host, "/"+token+"/api/documents", ct, sent)
	if w.Code != http.StatusCreated {
		t.Fatalf("POST a workbook: status %d %q, want 201", w.Code, w.Body.String())
	}
	doc := decodeAdded(t, w)
	file, _ := doc["file"].(string)
	work, _ := doc["work"].(string)
	if doc["name"] != "book.xlsx" || filepath.Base(file) != "book.xlsx" || filepath.Dir(filepath.Dir(file)) != a.dir || work != filepath.Join(filepath.Dir(file), "work") {
		t.Errorf("document = %v; want book.xlsx and work in one folder under %s", doc, a.dir)
	}
	if got, err := os.ReadFile(file); err != nil || !bytes.Equal(got, content) {
		t.Errorf("the copy differs from what was sent (err %v)", err)
	}
	if fi, err := os.Stat(work); err != nil || !fi.IsDir() {
		t.Errorf("WORK folder %s: %v", work, err)
	}
	docs, err := a.st.Documents(context.Background())
	if err != nil || len(docs) != 1 || docs[0].File != file || docs[0].Work != work {
		t.Errorf("recorded %#v, %v; want the uploaded document", docs, err)
	}

	res := get(t, a.h, host, "/"+token+"/api/documents")
	if b := body(t, res); !strings.Contains(b, `"name":"book.xlsx"`) {
		t.Errorf("the list after the upload = %s, want book.xlsx in it", b)
	}
}

// filed returns a multipart body with a folder part, then the file part.
func filed(t *testing.T, folder, name string, content []byte) (string, io.Reader) {
	t.Helper()
	var b bytes.Buffer
	m := multipart.NewWriter(&b)
	if err := m.WriteField("folder", folder); err != nil {
		t.Fatalf("multipart: %v", err)
	}
	p, err := m.CreateFormFile("file", name)
	if err != nil {
		t.Fatalf("multipart: %v", err)
	}
	p.Write(content)
	m.Close()
	return m.FormDataContentType(), &b
}

func TestUploadOfANameAlreadyInTheFolderAnswersTheDocumentThere(t *testing.T) {
	a := uploadApp(t)
	upload := func(folder, marker string) (int, map[string]any) {
		t.Helper()
		ct, body := filed(t, folder, "book.xlsx", workbook(t, marker))
		w := post(t, a.h, host, "/"+token+"/api/documents", ct, body)
		return w.Code, decodeAdded(t, w)
	}
	code, top := upload("", "one")
	if code != http.StatusCreated || top["folder"] != "" || top["kept"] != true {
		t.Fatalf("POST to no folder: %d %v, want 201 and a kept document in none", code, top)
	}
	code, first := upload(" 見積 ", "one")
	if code != http.StatusCreated || first["folder"] != "見積" || first["id"] == top["id"] {
		t.Fatalf("POST the same file to a folder: %d %v, want 201 and a new document in 見積", code, first)
	}
	if code, again := upload("見積", "two"); code != http.StatusOK || again["id"] != first["id"] {
		t.Errorf("POST the same name to the folder again: %d %v, want 200 and %v", code, again, first)
	}
	if n := folders(t, a.dir); n != 2 {
		t.Errorf("documents folder holds %d folders, want 2", n)
	}
}

func TestUploadRefusesABadFolderName(t *testing.T) {
	a := uploadApp(t)
	for _, folder := range []string{"a\tb", strings.Repeat("あ", maxFolderRunes+1), strings.Repeat(" ", maxFolderBody+1)} {
		ct, body := filed(t, folder, "book.xlsx", workbook(t, "one"))
		if w := post(t, a.h, host, "/"+token+"/api/documents", ct, body); w.Code != http.StatusBadRequest || w.Body.String() != badFolderName+"\n" {
			t.Errorf("folder of %d bytes: status %d %q, want 400 saying what a folder name is", len(folder), w.Code, w.Body)
		}
	}
	if n := folders(t, a.dir); n != 0 {
		t.Errorf("left %d folders behind", n)
	}
}

func TestDeleteTakesTheDocumentAndItsFolder(t *testing.T) {
	a := uploadApp(t)
	ct, sent := form(t, "file", "book.xlsx", workbook(t, "one"))
	if w := post(t, a.h, host, "/"+token+"/api/documents", ct, sent); w.Code != http.StatusCreated {
		t.Fatalf("POST: status %d", w.Code)
	}
	refused(t, a.h, "DELETE", "/api/documents/x", "", http.StatusNotFound, "no such document")
	refused(t, a.h, "DELETE", "/api/documents/2", "", http.StatusNotFound, "no such document")
	if n := folders(t, a.dir); n != 1 {
		t.Fatalf("after deleting no such document %d folders are left, want 1", n)
	}
	if w := call(t, a.h, "DELETE", host, "/"+token+"/api/documents/1", ""); w.Code != http.StatusNoContent || w.Body.Len() != 0 {
		t.Errorf("DELETE: status %d %q, want 204 and nothing", w.Code, w.Body)
	}
	if docs, err := a.st.Documents(context.Background()); err != nil || len(docs) != 0 || folders(t, a.dir) != 0 {
		t.Errorf("after DELETE: %v, %v, %d folders; want nothing", docs, err, folders(t, a.dir))
	}
	refused(t, a.h, "DELETE", "/api/documents/1", "", http.StatusNotFound, "no such document")
}

func TestDeleteRefusesFilesOutsideTheFolderForDocuments(t *testing.T) {
	a := uploadApp(t)
	elsewhere := t.TempDir()
	if _, _, err := a.st.Add(context.Background(), store.NewDocument{Name: "a.xlsx", File: filepath.Join(elsewhere, "a.xlsx"), Work: filepath.Join(elsewhere, "work"), SHA256: "aa"}); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(a.dir, 0o700); err != nil {
		t.Fatal(err)
	}
	refused(t, a.h, "DELETE", "/api/documents/1", "", http.StatusConflict, "nothing was deleted")
}

func TestUploadRefusesWhatItDoesNotTake(t *testing.T) {
	for what, c := range map[string]struct {
		field, name string
		content     []byte
		want        int
	}{
		"a text file":              {"file", "notes.txt", []byte("hello"), http.StatusUnsupportedMediaType},
		"a .docx":                  {"file", "letter.docx", []byte("PK"), http.StatusUnsupportedMediaType},
		"text named .xlsx":         {"file", "book.xlsx", []byte("a,b\n1,2\n"), http.StatusUnsupportedMediaType},
		"the file in another part": {"upload", "book.xlsx", nil, http.StatusBadRequest},
	} {
		t.Run(what, func(t *testing.T) {
			a := uploadApp(t)
			content := c.content
			if content == nil {
				content = workbook(t, "one")
			}
			ct, body := form(t, c.field, c.name, content)
			w := post(t, a.h, host, "/"+token+"/api/documents", ct, body)
			if w.Code != c.want {
				t.Errorf("status %d %q, want %d", w.Code, w.Body.String(), c.want)
			}
			if n := folders(t, a.dir); n != 0 {
				t.Errorf("left %d folders behind", n)
			}
		})
	}
}

func TestUploadRefusesABodyThatIsNotMultipart(t *testing.T) {
	a := uploadApp(t)
	for _, ct := range []string{"application/octet-stream", "application/json", ""} {
		w := post(t, a.h, host, "/"+token+"/api/documents", ct, bytes.NewReader(workbook(t, "one")))
		if w.Code != http.StatusBadRequest {
			t.Errorf("POST as %q: status %d, want 400", ct, w.Code)
		}
	}
}

func TestUploadTakesAFileOfTheLimit(t *testing.T) {
	a := uploadApp(t)
	content := workbook(t, "one")
	big := append(bytes.Repeat([]byte{0}, upload.MaxSize-len(content)), content...)
	var b bytes.Buffer
	m := multipart.NewWriter(&b)
	m.WriteField("name", "book.xlsx")
	p, _ := m.CreateFormFile("file", "book.xlsx")
	p.Write(big)
	m.Close()
	w := post(t, a.h, host, "/"+token+"/api/documents", m.FormDataContentType(), &b)
	if w.Code != http.StatusCreated {
		t.Errorf("POST %d bytes: status %d %q, want 201", len(big), w.Code, w.Body.String())
	}
}

func TestUploadRefusesAFileOverTheLimit(t *testing.T) {
	a := uploadApp(t)
	content := workbook(t, "one")
	big := append(bytes.Repeat([]byte{0}, upload.MaxSize+1-len(content)), content...)
	ct, body := form(t, "file", "book.xlsx", big)
	w := post(t, a.h, host, "/"+token+"/api/documents", ct, body)
	if w.Code != http.StatusRequestEntityTooLarge || w.Body.String() != "the file is larger than 100 MiB\n" {
		t.Errorf("POST %d bytes: status %d %q, want 413 saying the limit", len(big), w.Code, w.Body.String())
	}
	if n := folders(t, a.dir); n != 0 {
		t.Errorf("left %d folders behind", n)
	}
}

func TestUploadRefusesABodyPastTheLimitBeforeTheFile(t *testing.T) {
	a := uploadApp(t)
	var b bytes.Buffer
	m := multipart.NewWriter(&b)
	f, _ := m.CreateFormField("padding")
	f.Write(bytes.Repeat([]byte{'x'}, upload.MaxSize+multipartSlack))
	p, _ := m.CreateFormFile("file", "book.xlsx")
	p.Write(workbook(t, "one"))
	m.Close()
	w := post(t, a.h, host, "/"+token+"/api/documents", m.FormDataContentType(), &b)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("status %d, want 413", w.Code)
	}
}

func TestUploadRefusesABodyThatRunsPastTheLimitInTheFile(t *testing.T) {
	a := uploadApp(t)
	var b bytes.Buffer
	m := multipart.NewWriter(&b)
	f, _ := m.CreateFormField("padding")
	f.Write(bytes.Repeat([]byte{'x'}, multipartSlack))
	p, _ := m.CreateFormFile("file", "book.xlsx")
	content := workbook(t, "one")
	p.Write(append(bytes.Repeat([]byte{0}, upload.MaxSize-len(content)), content...))
	m.Close()
	w := post(t, a.h, host, "/"+token+"/api/documents", m.FormDataContentType(), &b)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("status %d %q, want 413", w.Code, w.Body.String())
	}
	if n := folders(t, a.dir); n != 0 {
		t.Errorf("left %d folders behind", n)
	}
}

// named returns a multipart body with a name part holding name, then the file part with filename sent.
func named(t *testing.T, name, sent string, content []byte) (string, io.Reader) {
	t.Helper()
	var b bytes.Buffer
	m := multipart.NewWriter(&b)
	if err := m.WriteField("name", name); err != nil {
		t.Fatalf("multipart: %v", err)
	}
	p, err := m.CreateFormFile("file", sent)
	if err != nil {
		t.Fatalf("multipart: %v", err)
	}
	p.Write(content)
	m.Close()
	return m.FormDataContentType(), &b
}

func TestUploadTakesTheNameFromTheNamePart(t *testing.T) {
	for _, name := range []string{`q"uote.xlsx`, "100%22.xlsx", `back\slash.xlsx`, "売上 表.xlsx"} {
		a := uploadApp(t)
		// Chrome's encoding of the filename: '"' as %22.
		ct, body := named(t, name, strings.ReplaceAll(name, `"`, "%22"), workbook(t, "one"))
		w := post(t, a.h, host, "/"+token+"/api/documents", ct, body)
		if w.Code != http.StatusCreated {
			t.Fatalf("POST %q: status %d %q, want 201", name, w.Code, w.Body.String())
		}
		doc := decodeAdded(t, w)
		if file, _ := doc["file"].(string); doc["name"] != name || filepath.Base(file) != name {
			t.Errorf("POST %q: document %v, want the name as sent in the name part", name, doc)
		}
	}
}

func TestUploadRefusesANameWithALineBreak(t *testing.T) {
	a := uploadApp(t)
	ct, body := named(t, "line\nbreak.xlsx", "line%0Abreak.xlsx", workbook(t, "one"))
	if w := post(t, a.h, host, "/"+token+"/api/documents", ct, body); w.Code != http.StatusUnsupportedMediaType {
		t.Errorf("status %d, want 415", w.Code)
	}
}

func TestUploadRefusesANamePartPastItsLimit(t *testing.T) {
	a := uploadApp(t)
	ct, body := named(t, strings.Repeat("a", maxNameBytes+1)+".xlsx", "a.xlsx", workbook(t, "one"))
	if w := post(t, a.h, host, "/"+token+"/api/documents", ct, body); w.Code != http.StatusBadRequest {
		t.Errorf("status %d, want 400", w.Code)
	}
	if n := folders(t, a.dir); n != 0 {
		t.Errorf("left %d folders behind", n)
	}
}

func TestUploadKeepsTheTokenAndHostCheck(t *testing.T) {
	a := uploadApp(t)
	for _, c := range []struct{ host, path string }{
		{host, "/api/documents"},
		{host, "/WRONGTOKENWRONGTOKENWRONGT/api/documents"},
		{host, "/" + escapedToken + "/api/documents"},
		{"localhost:52817", "/" + token + "/api/documents"},
		{"evil.example:52817", "/" + token + "/api/documents"},
	} {
		ct, body := form(t, "file", "book.xlsx", workbook(t, "one"))
		w := post(t, a.h, c.host, c.path, ct, body)
		if w.Code != http.StatusForbidden {
			t.Errorf("POST %s with Host %s: status %d, want 403", c.path, c.host, w.Code)
		}
	}
	if n := folders(t, a.dir); n != 0 {
		t.Errorf("a refused upload left %d folders", n)
	}
	if docs, _ := a.st.Documents(context.Background()); len(docs) != 0 {
		t.Errorf("a refused upload recorded %d documents", len(docs))
	}
}

type brokenUploads struct{}

func (brokenUploads) Add(context.Context, string, string, io.Reader) (store.Document, bool, error) {
	return store.Document{}, false, os.ErrPermission
}

func (brokenUploads) Delete(context.Context, int64) error { return os.ErrPermission }

func TestUploadReportsAFailureWithoutItsCause(t *testing.T) {
	h := New(Config{Host: host, Token: token, Documents: documents{}, Uploads: brokenUploads{}, Screen: screen})
	ct, body := form(t, "file", "book.xlsx", workbook(t, "one"))
	w := post(t, h, host, "/"+token+"/api/documents", ct, body)
	if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "permission") {
		t.Errorf("status %d %q; want 500 without the cause", w.Code, w.Body.String())
	}
}

func TestDeleteReportsAFailureWithoutItsCause(t *testing.T) {
	h := New(Config{Host: host, Token: token, Documents: documents{}, Uploads: brokenUploads{}, Screen: screen})
	w := call(t, h, "DELETE", host, "/"+token+"/api/documents/1", "")
	if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "permission") {
		t.Errorf("status %d %q; want 500 without the cause", w.Code, w.Body.String())
	}
}

func TestDeleteNamesTheDocumentThatUsesItsFolder(t *testing.T) {
	a := uploadApp(t)
	ct, sent := form(t, "file", "book.xlsx", workbook(t, "one"))
	doc := decodeAdded(t, post(t, a.h, host, "/"+token+"/api/documents", ct, sent))
	file, _ := doc["file"].(string)
	if _, _, err := a.st.Register(context.Background(), file, "/w/other", time.Now()); err != nil {
		t.Fatal(err)
	}
	refused(t, a.h, "DELETE", "/api/documents/1", "", http.StatusConflict, "another book.xlsx in the list, the one with its WORK at /w/other, is kept with it; delete that one first")
}
