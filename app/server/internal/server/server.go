// Package server answers the browser: the screen's files and the API under it, to requests that name this run's
// address and token.
package server

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/marromugi/docslice/app/internal/dispatch"
	"github.com/marromugi/docslice/app/internal/store"
	tidystart "github.com/marromugi/docslice/app/internal/tidying"
	"github.com/marromugi/docslice/app/internal/upload"
)

// Documents is what the server reads the documents from.
type Documents interface {
	Documents(ctx context.Context) ([]store.Document, error)
	Document(ctx context.Context, id int64) (store.Document, error)
}

// Uploads is what the server hands an uploaded source file to, and what deletes a document.
type Uploads interface {
	Add(ctx context.Context, folder, name string, content io.Reader) (store.Document, bool, error)
	Delete(ctx context.Context, id int64) error
}

// Reviews is where the server keeps a person's mark that a document is reviewed.
type Reviews interface {
	SetReviewed(ctx context.Context, id int64, reviewed bool) (store.Document, error)
}

// Deliveries hands a document's work on to agents: a document uploaded anew, and the comments sent on one. BeforeSend
// comes before the comments are written into the WORK folder, and Sent after, once at least one was sent. Uploaded and
// Sent report whether the work was queued for an agent; when it was not, a person hands it on. Takes reports whether work
// could be queued now, and Tidy queues what there is to do for a tidying, its proposals or what was taken of them.
type Deliveries interface {
	Uploaded(ctx context.Context, d store.Document) (queued bool, err error)
	BeforeSend(ctx context.Context, d store.Document) error
	Sent(ctx context.Context, d store.Document) (queued bool, err error)
	Handoff(ctx context.Context, d store.Document) (dispatch.Handoff, error)
	Takes(ctx context.Context) (bool, error)
	Tidy(ctx context.Context, id int64) (queued bool, err error)
	TidyHandoff(ctx context.Context, id int64) (dispatch.Handoff, error)
}

// noDeliveries hands nothing on.
type noDeliveries struct{}

func (noDeliveries) Uploaded(context.Context, store.Document) (bool, error) { return false, nil }
func (noDeliveries) BeforeSend(context.Context, store.Document) error       { return nil }
func (noDeliveries) Sent(context.Context, store.Document) (bool, error)     { return false, nil }
func (noDeliveries) Handoff(context.Context, store.Document) (dispatch.Handoff, error) {
	return dispatch.Handoff{State: paneOff}, nil
}
func (noDeliveries) Takes(context.Context) (bool, error)       { return false, nil }
func (noDeliveries) Tidy(context.Context, int64) (bool, error) { return false, nil }
func (noDeliveries) TidyHandoff(context.Context, int64) (dispatch.Handoff, error) {
	return dispatch.Handoff{State: paneOff}, nil
}

// Config is what a Handler needs.
type Config struct {
	// Host is the exact Host header a request must carry: the address the app listens on, such as 127.0.0.1:52817.
	// Any other Host is refused, so a page on another name that resolves here can't reach the app.
	Host string
	// Token is this run's secret; every request's path starts with /Token/.
	Token     string
	Documents Documents
	Uploads   Uploads
	Folders   Folders
	Reviews   Reviews
	Tidies    Tidies
	// CLI runs docslice, to put back pages, compare them, and join them anew.
	CLI tidystart.CLI
	// Deliveries, when set, is told of uploads and sent comments, and the answer says whether it queued the work. Its
	// failures are logged and answered as nothing queued.
	Deliveries Deliveries
	// DB is the database's path, for the lines a person pastes; empty for the one docslice-app opens by itself.
	DB string
	// Screen holds the built SPA, with index.html at its root.
	Screen fs.FS
}

// New returns the handler for everything the app serves.
func New(c Config) http.Handler {
	if c.Host == "" || !validToken(c.Token) {
		panic("server: New needs a Host and a Token of letters and digits; without them every request would pass")
	}
	// Every route sits under /Token/, and the guard below lets through only paths that still start with /Token/ once
	// cleaned, so the mux's own redirects (cleaning a path, adding a trailing slash) stay under it.
	prefix := "/" + c.Token
	deliveries := c.Deliveries
	if deliveries == nil {
		deliveries = noDeliveries{}
	}
	routes := http.NewServeMux()
	routes.HandleFunc("GET "+prefix+"/api/documents", func(w http.ResponseWriter, r *http.Request) { listDocuments(w, r, c.Documents) })
	routes.HandleFunc("POST "+prefix+"/api/documents", func(w http.ResponseWriter, r *http.Request) { addDocument(w, r, c.Uploads, deliveries) })
	routes.HandleFunc("GET "+prefix+"/api/documents/{id}/progress", func(w http.ResponseWriter, r *http.Request) {
		documentProgress(w, r, c.Documents)
	})
	routes.HandleFunc("GET "+prefix+"/api/documents/{id}", func(w http.ResponseWriter, r *http.Request) { documentPages(w, r, c.Documents) })
	routes.HandleFunc("DELETE "+prefix+"/api/documents/{id}", func(w http.ResponseWriter, r *http.Request) { deleteDocument(w, r, c.Uploads) })
	routes.HandleFunc("GET "+prefix+"/api/documents/{id}/pages/{n}", func(w http.ResponseWriter, r *http.Request) { onePage(w, r, c.Documents) })
	routes.HandleFunc("GET "+prefix+"/api/documents/{id}/pages/{n}/before/{tidy}", func(w http.ResponseWriter, r *http.Request) { pageBefore(w, r, c.Documents) })
	routes.HandleFunc("GET "+prefix+"/api/documents/{id}/pages/{n}/text", func(w http.ResponseWriter, r *http.Request) { pageText(w, r, c.Documents) })
	routes.HandleFunc("PUT "+prefix+"/api/documents/{id}/pages/{n}/text", func(w http.ResponseWriter, r *http.Request) {
		editPage(w, r, c.Documents, c.Tidies, c.CLI)
	})
	routes.HandleFunc("PUT "+prefix+"/api/documents/{id}/pages/{n}/comments", func(w http.ResponseWriter, r *http.Request) {
		putComments(w, r, c.Documents)
	})
	routes.HandleFunc("GET "+prefix+"/api/documents/{id}/handoff", func(w http.ResponseWriter, r *http.Request) {
		documentHandoff(w, r, c.Documents, deliveries)
	})
	routes.HandleFunc("POST "+prefix+"/api/documents/{id}/handoff", func(w http.ResponseWriter, r *http.Request) {
		handAgain(w, r, c.Documents, deliveries)
	})
	routes.HandleFunc("POST "+prefix+"/api/documents/{id}/send", func(w http.ResponseWriter, r *http.Request) { sendComments(w, r, c.Documents, c.Reviews, deliveries) })
	routes.HandleFunc("POST "+prefix+"/api/documents/{id}/reviewed", func(w http.ResponseWriter, r *http.Request) {
		setReviewed(w, r, c.Reviews)
	})
	routes.HandleFunc("GET "+prefix+"/api/documents/{id}/pages/{n}/picture", func(w http.ResponseWriter, r *http.Request) {
		pageFile(w, r, c.Documents)
	})
	routes.HandleFunc("GET "+prefix+"/api/documents/{id}/pages/{n}/files/{path...}", func(w http.ResponseWriter, r *http.Request) {
		pageFile(w, r, c.Documents)
	})
	routes.HandleFunc("POST "+prefix+"/api/documents/{id}/folder", func(w http.ResponseWriter, r *http.Request) {
		setFolder(w, r, c.Folders)
	})
	routes.HandleFunc("POST "+prefix+"/api/folders/rename", func(w http.ResponseWriter, r *http.Request) {
		renameFolder(w, r, c.Folders)
	})
	routes.HandleFunc("GET "+prefix+"/api/tidies", func(w http.ResponseWriter, r *http.Request) { listTidies(w, r, c.Tidies) })
	routes.HandleFunc("GET "+prefix+"/api/tidies/{id}", func(w http.ResponseWriter, r *http.Request) { oneTidy(w, r, c.Tidies) })
	routes.HandleFunc("POST "+prefix+"/api/tidies/{id}/answers", func(w http.ResponseWriter, r *http.Request) { answerTidy(w, r, c.Tidies, c.CLI, deliveries) })
	routes.HandleFunc("POST "+prefix+"/api/tidies", func(w http.ResponseWriter, r *http.Request) {
		startTidy(w, r, c.Documents, c.Tidies, c.CLI, deliveries, c.DB)
	})
	routes.HandleFunc("GET "+prefix+"/api/tidies/{id}/handoff", func(w http.ResponseWriter, r *http.Request) { tidyHandoff(w, r, c.Tidies, deliveries, c.DB) })
	routes.HandleFunc("POST "+prefix+"/api/tidies/{id}/handoff", func(w http.ResponseWriter, r *http.Request) { handTidyAgain(w, r, c.Tidies, deliveries) })
	routes.HandleFunc("POST "+prefix+"/api/tidies/{id}/drop", func(w http.ResponseWriter, r *http.Request) { dropTidy(w, r, c.Tidies, c.CLI) })
	routes.HandleFunc(prefix+"/api/", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "there is no such API", http.StatusNotFound)
	})
	routes.Handle(prefix+"/", screenFiles(c.Screen, prefix))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")

		if r.Host != c.Host {
			http.Error(w, "refused: this app answers only at the address it printed", http.StatusForbidden)
			return
		}
		// The path as sent must start with /Token/ once cleaned, and hold no '\' and no percent-encoded '.', '/' or
		// '\'. Browsers read those as separators or dot segments where Go does not, and Go decodes %2f into a separator;
		// without them every reading of the path (decoded, re-escaped for the mux, a browser's) splits into the same
		// segments, so nothing routes or redirects outside /Token/.
		if sent := sentPath(r.URL); hasAmbiguousSeparator(sent) || !leads(path.Clean(sent), c.Token) {
			http.Error(w, "refused: open the URL the app printed, token included", http.StatusForbidden)
			return
		}
		routes.ServeHTTP(w, r)
	})
}

// screenFiles serves the screen's files under prefix, and its index.html for the root and for any GET of a name it
// doesn't hold, so each of the screen's own URLs (such as documents/1?page=2) loads it. index.html is served with
// <base href="prefix/">, so its relative URLs and the screen's API requests resolve under the token from any path.
func screenFiles(screen fs.FS, prefix string) http.Handler {
	files := http.StripPrefix(prefix, http.FileServerFS(screen))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A trailing slash names the same thing: documents/1/ is documents/1.
		name := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, prefix+"/"), "/")
		if name != "" {
			_, err := fs.Stat(screen, name)
			if err == nil || !fs.ValidPath(name) || r.Method != http.MethodGet && r.Method != http.MethodHead {
				files.ServeHTTP(w, r)
				return
			}
		}
		page, err := fs.ReadFile(screen, "index.html")
		if err == nil && !strings.Contains(string(page), "<head>") {
			err = errors.New("it has no <head> to put <base> in")
		}
		if err != nil {
			log.Printf("serve the screen's index.html: %v", err)
			http.Error(w, "the screen could not be served; rebuild docslice-app", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if _, err := io.WriteString(w, strings.Replace(string(page), "<head>", `<head><base href="`+prefix+`/">`, 1)); err != nil {
			log.Printf("write the screen's index.html: %v", err)
		}
	})
}

// leads reports whether p's first segment is token, comparing in constant time.
func leads(p, token string) bool {
	first, _, _ := strings.Cut(strings.TrimPrefix(p, "/"), "/")
	return subtle.ConstantTimeCompare([]byte(first), []byte(token)) == 1
}

// sentPath returns u's path as the request sent it. EscapedPath does only while that form is one Go would produce.
func sentPath(u *url.URL) string {
	if u.RawPath != "" {
		return u.RawPath
	}
	return u.EscapedPath()
}

// hasAmbiguousSeparator reports whether a path as sent holds '\' or percent-encodes '.', '/' or '\'.
func hasAmbiguousSeparator(sent string) bool {
	lower := strings.ToLower(sent)
	return strings.ContainsRune(lower, '\\') || strings.Contains(lower, "%2e") || strings.Contains(lower, "%2f") || strings.Contains(lower, "%5c")
}

func validToken(t string) bool {
	if t == "" {
		return false
	}
	for _, c := range t {
		if !('A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9') {
			return false
		}
	}
	return true
}

type document struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	File      string    `json:"file"`
	Work      string    `json:"work"`
	Folder    string    `json:"folder"`
	Kept      bool      `json:"kept"`
	Reviewed  bool      `json:"reviewed"`
	CreatedAt time.Time `json:"createdAt"`
}

func documentOf(d store.Document) document {
	return document{ID: d.ID, Name: d.Name, File: d.File, Work: d.Work, Folder: d.Folder, Kept: d.Kept, Reviewed: d.Reviewed, CreatedAt: d.CreatedAt}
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
		out.Documents[i] = documentOf(d)
	}
	writeJSON(w, http.StatusOK, out, "the document list")
}

// multipartSlack is what a multipart body may hold beyond the file: its boundaries and part headers.
const multipartSlack = 1 << 20

// maxNameBytes is the longest file name taken in a name part.
const maxNameBytes = 4096

// addDocument takes one source file, sent as multipart/form-data in a part named "file". Its name is the text of a
// part named "name" before it, or else the part's filename: browsers percent-encode '"', CR and LF in a filename,
// and a text part carries the name as it is. A part named "folder" before the file names the folder to file it in, none
// when it is missing. It answers 201 with the document made, or 200 with the one of that name already in the folder.
// Only a document made is handed on, and queued says whether its slicing was queued for an agent.
func addDocument(w http.ResponseWriter, r *http.Request, to Uploads, deliveries Deliveries) {
	r.Body = http.MaxBytesReader(w, r.Body, upload.MaxSize+multipartSlack)
	mr, err := r.MultipartReader()
	if err != nil {
		http.Error(w, "send the file as multipart/form-data, in a part named file", http.StatusBadRequest)
		return
	}
	var part io.Reader
	name, named, folder := "", false, ""
	for part == nil {
		p, err := mr.NextPart()
		var tooLarge *http.MaxBytesError
		switch {
		case errors.As(err, &tooLarge):
			http.Error(w, upload.ErrTooLarge.Error(), http.StatusRequestEntityTooLarge)
			return
		case err != nil:
			http.Error(w, "send the file as multipart/form-data, in a part named file", http.StatusBadRequest)
			return
		case p.FormName() == "name":
			b, err := io.ReadAll(io.LimitReader(p, maxNameBytes+1))
			if err != nil || len(b) > maxNameBytes {
				http.Error(w, "send the file's name as text of at most 4096 bytes, in a part named name", http.StatusBadRequest)
				return
			}
			name, named = string(b), true
		case p.FormName() == "folder":
			b, err := io.ReadAll(io.LimitReader(p, maxFolderBody+1))
			if err != nil || len(b) > maxFolderBody {
				http.Error(w, badFolderName, http.StatusBadRequest)
				return
			}
			var ok bool
			if folder, ok = folderName(string(b)); !ok {
				http.Error(w, badFolderName, http.StatusBadRequest)
				return
			}
		case p.FormName() == "file":
			part = p
			if !named {
				name = p.FileName()
			}
		}
	}
	doc, created, err := to.Add(r.Context(), folder, name, part)
	var tooLarge *http.MaxBytesError
	switch {
	case errors.Is(err, upload.ErrTooLarge) || errors.As(err, &tooLarge):
		http.Error(w, upload.ErrTooLarge.Error(), http.StatusRequestEntityTooLarge)
		return
	case errors.Is(err, upload.ErrUnsupported):
		http.Error(w, upload.ErrUnsupported.Error(), http.StatusUnsupportedMediaType)
		return
	case err != nil:
		log.Printf("add document %q: %v", name, err)
		http.Error(w, "the file could not be added", http.StatusInternalServerError)
		return
	}
	status, queued := http.StatusCreated, false
	if !created {
		status = http.StatusOK
	} else if queued, err = deliveries.Uploaded(r.Context(), doc); err != nil {
		log.Printf("document %d: hand the upload on: %v", doc.ID, err)
		queued = false
	}
	writeJSON(w, status, struct {
		Document document `json:"document"`
		Queued   bool     `json:"queued"`
	}{documentOf(doc), queued}, "the added document")
}

// deleteDocument deletes the document, and the app's copy of its file and its WORK when the app keeps them, and answers
// 204.
func deleteDocument(w http.ResponseWriter, r *http.Request, from Uploads) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "there is no such document", http.StatusNotFound)
		return
	}
	err = from.Delete(r.Context(), id)
	var used *upload.InUseError
	switch {
	case errors.As(err, &used):
		http.Error(w, "the file or WORK folder of "+used.By.Name+", the document in the list with its WORK at "+used.By.Work+", is kept with it; delete that one first", http.StatusConflict)
	case errors.Is(err, store.ErrNoDocument):
		http.Error(w, "there is no such document", http.StatusNotFound)
	case errors.Is(err, upload.ErrElsewhere):
		log.Printf("delete document %d: %v", id, err)
		http.Error(w, "its files are not in the app's folder for documents, so nothing was deleted", http.StatusConflict)
	case err != nil:
		log.Printf("delete document %d: %v", id, err)
		http.Error(w, "the document could not be deleted whole; delete it again once the cause the app's terminal shows is gone", http.StatusInternalServerError)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any, what string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write %s: %v", what, err)
	}
}
