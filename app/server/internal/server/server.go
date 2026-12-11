// Package server answers the browser: the screen's files and the API under it, to requests that name this run's
// address and token.
package server

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/marromugi/docslice/app/internal/store"
)

// Documents is what the server reads the document list from.
type Documents interface {
	Documents(ctx context.Context) ([]store.Document, error)
}

// Config is what a Handler needs.
type Config struct {
	// Host is the exact Host header a request must carry: the address the app listens on, such as 127.0.0.1:52817.
	// Any other Host is refused, so a page on another name that resolves here can't reach the app.
	Host string
	// Token is this run's secret; every request's path starts with /Token/.
	Token     string
	Documents Documents
	// Screen holds the built SPA, with index.html at its root.
	Screen fs.FS
}

// New returns the handler for everything the app serves.
func New(c Config) http.Handler {
	if c.Host == "" || c.Token == "" {
		panic("server: New needs a Host and a Token; without them every request would pass")
	}
	inner := http.NewServeMux()
	inner.HandleFunc("GET /api/documents", func(w http.ResponseWriter, r *http.Request) { listDocuments(w, r, c.Documents) })
	inner.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "there is no such API", http.StatusNotFound)
	})
	inner.Handle("/", http.FileServerFS(c.Screen))

	prefix := "/" + c.Token
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")

		if r.Host != c.Host {
			http.Error(w, "refused: this app answers only at the address it printed", http.StatusForbidden)
			return
		}
		token, rest, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
		if subtle.ConstantTimeCompare([]byte(token), []byte(c.Token)) != 1 {
			http.Error(w, "refused: open the URL the app printed, token included", http.StatusForbidden)
			return
		}
		if r.URL.Path == prefix {
			http.Redirect(w, r, prefix+"/", http.StatusPermanentRedirect)
			return
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/" + rest
		r2.URL.RawPath = ""
		inner.ServeHTTP(w, r2)
	})
}

type document struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Work      string    `json:"work"`
	CreatedAt time.Time `json:"createdAt"`
}

func listDocuments(w http.ResponseWriter, r *http.Request, from Documents) {
	docs, err := from.Documents(r.Context())
	if err != nil {
		log.Printf("list documents: %v", err)
		http.Error(w, "the document list could not be read from the database", http.StatusInternalServerError)
		return
	}
	out := struct {
		Documents []document `json:"documents"`
	}{Documents: make([]document, len(docs))}
	for i, d := range docs {
		out.Documents[i] = document{ID: d.ID, Name: d.Name, Work: d.Work, CreatedAt: d.CreatedAt}
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(out); err != nil {
		log.Printf("write the document list: %v", err)
	}
}
