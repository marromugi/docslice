package main

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// start runs the app on a database in a fresh folder and returns the URL it printed.
func start(t *testing.T, dbPath string) *url.URL {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	r, w := io.Pipe()
	done := make(chan error, 1)
	files := fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>docslice</title>")}}
	go func() { done <- run(ctx, dbPath, files, w) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("run after its context ended: %v", err)
		}
	})
	line, err := bufio.NewReader(r).ReadString('\n')
	if err != nil {
		t.Fatalf("read the printed URL: %v", err)
	}
	u, err := url.Parse(strings.TrimSuffix(line, "\n"))
	if err != nil {
		t.Fatalf("the printed line %q is no URL: %v", line, err)
	}
	return u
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
