package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"
)

// start runs the app on the database at dbPath and returns the URL it printed.
func start(t *testing.T, dbPath string) *url.URL {
	t.Helper()
	u, stop := startRunWith(t, dbPath, defaults(t))
	t.Cleanup(func() {
		if err := stop(); err != nil {
			t.Errorf("run after its context ended: %v", err)
		}
	})
	return u
}

// startRunWith runs the app on the database at dbPath with opts and returns the URL it printed, and a func that ends
// run's context and returns what run returned.
func startRunWith(t *testing.T, dbPath string, opts options) (*url.URL, func() error) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	r, w := io.Pipe()
	done := make(chan error, 1)
	files := fstest.MapFS{"index.html": {Data: []byte("<!doctype html><head><title>docslice</title>")}}
	go func() { done <- run(ctx, dbPath, opts, files, w) }()
	stop := func() error {
		cancel()
		return <-done
	}
	line, err := bufio.NewReader(r).ReadString('\n')
	if err != nil {
		t.Fatalf("read the printed URL: %v", err)
	}
	u, err := url.Parse(strings.TrimSuffix(line, "\n"))
	if err != nil {
		t.Fatalf("the printed line %q is no URL: %v", line, err)
	}
	return u, stop
}

// With no -db, the database is ~/.docslice/app.db, and a home that is not known is an error naming the way out.
func TestRunKeepsTheDatabaseInHomeByDefault(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	folder := filepath.Join(home, ".docslice")
	if err := os.Mkdir(folder, 0o755); err != nil { // as the CLI makes it for its cache
		t.Fatal(err)
	}
	start(t, "")
	if _, err := os.Stat(filepath.Join(folder, "app.db")); err != nil {
		t.Error(err)
	}
	if info, err := os.Stat(folder); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("%s: %v, %v; want mode 700", folder, info.Mode(), err)
	}
	t.Setenv("HOME", "")
	files := fstest.MapFS{}
	if err := run(context.Background(), "", defaults(t), files, io.Discard); err == nil || !strings.Contains(err.Error(), "-db") {
		t.Errorf("no home: %v", err)
	}
}

func TestRunPrintsAURLOn127001WithAFreshToken(t *testing.T) {
	dir := t.TempDir()
	first := start(t, filepath.Join(dir, "a", "app.db"))
	second := start(t, filepath.Join(dir, "b", "app.db"))
	for _, u := range []*url.URL{first, second} {
		if u.Scheme != "http" || u.Hostname() != "127.0.0.1" || u.Port() == "" || u.Port() == "0" {
			t.Errorf("printed %s, want http://127.0.0.1:<port>/<token>/", u)
		}
		if parts := strings.Split(u.Path, "/"); len(parts) != 3 || parts[0] != "" || len(parts[1]) < 26 || parts[2] != "" {
			t.Errorf("printed path %q, want /<token>/ with a token of at least 26 characters", u.Path)
		}
	}
	if first.Path == second.Path {
		t.Errorf("two runs printed the same token %s", first.Path)
	}

	res, err := http.Get(first.String())
	if err != nil {
		t.Fatalf("GET the printed URL: %v", err)
	}
	io.Copy(io.Discard, res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Errorf("GET the printed URL: status %d, want 200", res.StatusCode)
	}

	req, err := http.NewRequest(http.MethodGet, first.String(), nil)
	if err != nil {
		t.Fatalf("make a request: %v", err)
	}
	req.Host = "localhost:" + first.Port()
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET with Host localhost: %v", err)
	}
	io.Copy(io.Discard, res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("GET with Host localhost: status %d, want 403", res.StatusCode)
	}
}

func TestRunMakesThePrivateDatabaseFolder(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "docslice")
	start(t, filepath.Join(folder, "app.db"))
	info, err := os.Stat(folder)
	if err != nil {
		t.Fatalf("stat the database folder: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o700 {
		t.Errorf("database folder mode %o, want 700", perm)
	}
	if _, err := os.Stat(filepath.Join(folder, "app.db")); err != nil {
		t.Errorf("the database was not created: %v", err)
	}
}

// A folder given with -db keeps the permissions its owner chose.
func TestRunLeavesAGivenFolderAsItIs(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "shared")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	start(t, filepath.Join(folder, "app.db"))
	if info, err := os.Stat(folder); err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("%s: %v, %v; want mode 755", folder, info.Mode(), err)
	}
}

func TestRunStopsPromptlyWithAnUnfinishedRequestOpen(t *testing.T) {
	u, stop := startRunWith(t, filepath.Join(t.TempDir(), "app.db"), defaults(t))
	c, err := net.Dial("tcp", u.Host)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer c.Close()
	// Half a request, and time for the server to take the connection, so Shutdown has a connection to wait on.
	if _, err := io.WriteString(c, "GET / HTTP/1.1\r\n"); err != nil {
		t.Fatalf("write: %v", err)
	}
	time.Sleep(200 * time.Millisecond)
	began := time.Now()
	if err := stop(); err != nil {
		t.Errorf("run after its context ended with an unfinished request open: %v", err)
	}
	if took := time.Since(began); took > 3*time.Second {
		t.Errorf("run took %v to stop, want about a second at most", took)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

func TestRunStopsWhenItCannotPrintTheURL(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := run(ctx, filepath.Join(t.TempDir(), "app.db"), defaults(t), fstest.MapFS{}, failingWriter{})
	if err == nil || !strings.Contains(err.Error(), "print the URL") {
		t.Errorf("run with an output that fails: err = %v, want one about printing the URL", err)
	}
}

func TestRunRefusesOptionsStar(t *testing.T) {
	u := start(t, filepath.Join(t.TempDir(), "app.db"))
	c, err := net.Dial("tcp", u.Host)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer c.Close()
	if _, err := io.WriteString(c, "OPTIONS * HTTP/1.1\r\nHost: "+u.Host+"\r\nConnection: close\r\n\r\n"); err != nil {
		t.Fatalf("write: %v", err)
	}
	res, err := http.ReadResponse(bufio.NewReader(c), nil)
	if err != nil {
		t.Fatalf("read the answer: %v", err)
	}
	io.Copy(io.Discard, res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("OPTIONS *: status %d, want 403", res.StatusCode)
	}
}

func TestRunKeepsUploadsInTheDocumentsFolderBesideTheDatabase(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	u := start(t, filepath.Join("data", "app.db"))

	file, work := uploadBook(t, u)
	documents := filepath.Join(dir, "data", "documents")
	for _, p := range []string{file, work} {
		if !filepath.IsAbs(p) || filepath.Dir(filepath.Dir(p)) != documents {
			t.Errorf("recorded %s, want an absolute path in a folder under %s", p, documents)
		}
	}
}

var books atomic.Int64

// uploadBook uploads a workbook to the app at u and returns the file and WORK folder it recorded.
func uploadBook(t *testing.T, u *url.URL) (file, work string) {
	t.Helper()
	var zipped bytes.Buffer
	z := zip.NewWriter(&zipped)
	if _, err := z.Create("xl/workbook.xml"); err != nil {
		t.Fatal(err)
	}
	z.Close()
	var body bytes.Buffer
	m := multipart.NewWriter(&body)
	p, _ := m.CreateFormFile("file", fmt.Sprintf("book%d.xlsx", books.Add(1))) // a name not taken yet
	p.Write(zipped.Bytes())
	m.Close()
	res, err := http.Post(u.String()+"api/documents", m.FormDataContentType(), &body)
	if err != nil {
		t.Fatalf("POST a workbook: %v", err)
	}
	defer res.Body.Close()
	var got struct {
		Document struct{ File, Work string } `json:"document"`
	}
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil || res.StatusCode != http.StatusCreated {
		t.Fatalf("POST a workbook: status %d, %v; want 201 with the document", res.StatusCode, err)
	}
	return got.Document.File, got.Document.Work
}
