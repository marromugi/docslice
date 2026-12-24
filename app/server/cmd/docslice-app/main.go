// Command docslice-app is docslice's screen: a local web app that lists the documents it knows, takes new ones, shows
// what was written of each page beside the page, and keeps what the person says of it in the document's WORK folder,
// for the agent to act on. It listens on 127.0.0.1 at a random port and prints the one URL that opens it; that URL
// carries a token made anew on every run. Uploaded files and their WORK folders are kept in the folder documents beside
// the database.
//
// A document uploaded on the screen, and the comments sent on one, are handed to fresh Claude Code panes in herdr's named
// session given by -herdr-session, at most -panes at once (else $DOCSLICE_PANES, else 10), with Claude Code in the
// permission mode -permission-mode (else $DOCSLICE_PERMISSION_MODE, else auto, or acceptEdits where claude doesn't take
// auto). A pane's job finishes when the
// pane waits and its run has joined WORK/document.md, or has waited 10 minutes with no new turn and nothing joined. The
// pane closes -close-after after that, or sooner when comments are sent on its document, its document's next job starts,
// or another job needs its room. Only one app per database does this; another one on the same database, and any while herdr is not running, leaves it to the person.
//
// With add it only records FILE and the WORK folder its documents are written in, both left where they are, whether or not the app
// is running.
//
// With list it prints the documents recorded, or those filed in FOLDER on the screen, and which of them a person marked
// reviewed.
//
// With tidy it keeps a tidying of the form of reviewed documents: what was written, what the person decided, and what
// became of it. Each prints the tidying as JSON.
//
//	docslice-app [-db PATH] [-panes N] [-permission-mode MODE] [-close-after D] [-herdr-session NAME]
//	docslice-app [-db PATH] add FILE WORK
//	docslice-app [-db PATH] list [FOLDER]
//	docslice-app [-db PATH] tidy new|written|answer|result|show|list|drop ...
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/marromugi/docslice/app/internal/server"
	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/app/internal/tidying"
	"github.com/marromugi/docslice/app/internal/upload"
	"github.com/marromugi/docslice/app/screen"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("docslice-app: ")
	dbFlag, opts := defineFlags(flag.CommandLine)
	flag.Usage = func() {
		fmt.Fprint(flag.CommandLine.Output(), "usage: docslice-app [-db PATH] [-panes N] [-permission-mode MODE] [-close-after D] [-herdr-session NAME]\n       docslice-app [-db PATH] add FILE WORK\n       docslice-app [-db PATH] list [FOLDER]\n       docslice-app [-db PATH] tidy new|written|answer|result|show|list|drop ...\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	adding := flag.NArg() == 3 && flag.Arg(0) == "add"
	listing := flag.Arg(0) == "list" && flag.NArg() <= 2
	isTidy := flag.Arg(0) == "tidy"
	if flag.NArg() > 0 && !adding && !listing && !isTidy {
		flag.Usage()
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if adding {
		if err := add(ctx, *dbFlag, flag.Arg(1), flag.Arg(2), os.Stdout); err != nil {
			log.Print(err)
			os.Exit(1)
		}
		return
	}
	if listing {
		if err := list(ctx, *dbFlag, flag.Arg(1), os.Stdout); err != nil {
			log.Print(err)
			os.Exit(1)
		}
		return
	}
	if isTidy {
		if err := tidy(ctx, *dbFlag, tidying.Beside, flag.Args()[1:], os.Stdout); err != nil {
			log.Print(err)
			os.Exit(1)
		}
		return
	}
	if err := opts.panesFromEnv(flag.CommandLine); err != nil {
		log.Print(err)
		os.Exit(1)
	}
	opts.permissionModeFromEnv(flag.CommandLine)
	files, err := screen.Files()
	if err != nil {
		log.Print(err)
		os.Exit(1)
	}
	if err := run(ctx, *dbFlag, *opts, files, os.Stdout); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

// options are how the app hands work to herdr.
type options struct {
	panes          int           // the most panes open at once
	permissionMode string        // the permission mode Claude Code's panes start in; when empty, the one permissionMode finds
	closeAfter     time.Duration // how long a finished pane waits before it is closed
	herdrSession   string        // herdr's named session the panes open in
}

// check says what is wrong with o, as a flag the person can fix.
func (o options) check() error {
	switch {
	case o.panes < 1:
		return fmt.Errorf("-panes %d leaves no room for a pane; give 1 or more", o.panes)
	case o.closeAfter < 0:
		return fmt.Errorf("-close-after %v is before a pane finishes; give 0 or more", o.closeAfter)
	}
	return nil
}

// panesFromEnv sets o.panes from $DOCSLICE_PANES when -panes was not given on fs and the variable is not empty.
func (o *options) panesFromEnv(fs *flag.FlagSet) error {
	said := os.Getenv("DOCSLICE_PANES")
	if said == "" || given(fs, "panes") {
		return nil
	}
	n, err := strconv.Atoi(said)
	if err != nil || n < 1 {
		return fmt.Errorf("DOCSLICE_PANES is '%s'; give a whole number, 1 or more", said)
	}
	o.panes = n
	return nil
}

// permissionModeFromEnv sets o.permissionMode from $DOCSLICE_PERMISSION_MODE when -permission-mode was not given on fs.
func (o *options) permissionModeFromEnv(fs *flag.FlagSet) {
	if !given(fs, "permission-mode") {
		o.permissionMode = os.Getenv("DOCSLICE_PERMISSION_MODE")
	}
}

// given reports whether the flag name was set on fs's command line.
func given(fs *flag.FlagSet, name string) bool {
	found := false
	fs.Visit(func(f *flag.Flag) { found = found || f.Name == name })
	return found
}

// defineFlags defines the app's flags on fs and returns where their values go.
func defineFlags(fs *flag.FlagSet) (dbPath *string, o *options) {
	o = &options{}
	dbPath = fs.String("db", "", "the database file (default: ~/.docslice/app.db)")
	fs.IntVar(&o.panes, "panes", 10, "the most Claude Code panes open in herdr at once (when not given, $DOCSLICE_PANES)")
	fs.StringVar(&o.permissionMode, "permission-mode", "", "the permission mode Claude Code's panes start in, as claude --permission-mode takes it (when not given, $DOCSLICE_PERMISSION_MODE; else auto, or acceptEdits where claude doesn't take auto)")
	fs.DurationVar(&o.closeAfter, "close-after", 10*time.Minute, "how long a finished pane waits before it is closed")
	fs.StringVar(&o.herdrSession, "herdr-session", "docslice", "herdr's named session the panes open in")
	return dbPath, o
}

// openStore opens the database at dbPath, or at ~/.docslice/app.db when it is empty, making its folder when missing.
// It returns the database's absolute path too.
func openStore(ctx context.Context, dbPath string) (*store.Store, string, error) {
	byDefault := dbPath == ""
	if byDefault {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, "", fmt.Errorf("find where to keep the database (give one with -db): %w", err)
		}
		dbPath = filepath.Join(home, ".docslice", "app.db")
	}
	dbPath, err := filepath.Abs(dbPath)
	if err != nil {
		return nil, "", fmt.Errorf("resolve the database path: %w", err)
	}
	folder := filepath.Dir(dbPath)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return nil, "", fmt.Errorf("make the database's folder: %w", err)
	}
	if byDefault { // the CLI keeps its cache there too, and may have made the folder first, open to others
		if err := os.Chmod(folder, 0o700); err != nil {
			return nil, "", fmt.Errorf("keep the database's folder private: %w", err)
		}
	}
	st, err := store.Open(ctx, dbPath)
	if err != nil {
		return nil, "", err
	}
	return st, dbPath, nil
}

// add records file and the WORK folder its documents are written in, making the folder when missing, and says on out what it did,
// and whether the document was uploaded on the screen.
func add(ctx context.Context, dbPath, file, work string, out io.Writer) error {
	file, err := filepath.Abs(file)
	if err != nil {
		return fmt.Errorf("resolve the file's path: %w", err)
	}
	info, err := os.Stat(file)
	if err != nil {
		return fmt.Errorf("find the file to add: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a file", file)
	}
	if work, err = filepath.Abs(work); err != nil {
		return fmt.Errorf("resolve the WORK folder's path: %w", err)
	}
	if err := os.MkdirAll(work, 0o755); err != nil {
		return fmt.Errorf("make the WORK folder: %w", err)
	}
	st, _, err := openStore(ctx, dbPath)
	if err != nil {
		return err
	}
	defer st.Close()
	if work, err = recordedPath(ctx, st, work); err != nil {
		return err
	}
	doc, added, err := st.Register(ctx, file, work, time.Now())
	if err != nil {
		return err
	}
	said := "added"
	if !added {
		said = "already added"
	}
	said += " " + doc.Name
	if doc.Kept { // its comments may go to herdr, not to whoever added it
		said += ", uploaded on the screen"
	}
	_, err = fmt.Fprintln(out, said)
	return err
}

// list prints on out one line per document, its fields parted by tabs: whether a person marked it reviewed, its folder on
// the screen, its name, its WORK folder, and its file. A field that holds a control character is quoted as in Go, so that
// no name can end its line or pass for another field. With a folder it lists only the documents filed there, and fails when
// there is none.
func list(ctx context.Context, dbPath, folder string, out io.Writer) error {
	st, _, err := openStore(ctx, dbPath)
	if err != nil {
		return err
	}
	defer st.Close()
	docs, err := st.Documents(ctx)
	if err != nil {
		return err
	}
	folder = norm.NFC.String(strings.TrimSpace(folder))
	var lines strings.Builder
	var folders []string
	for _, d := range docs {
		in := norm.NFC.String(d.Folder) // the screen keeps a folder's name as it was typed
		if in != "" {
			folders = append(folders, in)
		}
		if folder != "" && in != folder {
			continue
		}
		mark := "not reviewed"
		if d.Reviewed {
			mark = "reviewed"
		}
		fields := []string{mark, d.Folder, d.Name, d.Work, d.File}
		for i, f := range fields {
			if strings.ContainsFunc(f, unicode.IsControl) {
				fields[i] = strconv.Quote(f)
			}
		}
		lines.WriteString(strings.Join(fields, "\t") + "\n")
	}
	if folder != "" && lines.Len() == 0 {
		slices.Sort(folders)
		return fmt.Errorf("no document is in the folder %q; the folders are: %s", folder, strings.Join(slices.Compact(folders), ", "))
	}
	_, err = fmt.Fprint(out, "mark\tfolder\tname\tWORK\tFILE\n"+lines.String())
	return err
}

// recordedPath returns the path a document already records for the folder at work, which may reach it through a link,
// or else work.
func recordedPath(ctx context.Context, st *store.Store, work string) (string, error) {
	here, err := os.Stat(work)
	if err != nil {
		return "", fmt.Errorf("find the WORK folder: %w", err)
	}
	docs, err := st.Documents(ctx)
	if err != nil {
		return "", err
	}
	for _, d := range docs {
		if there, err := os.Stat(d.Work); err == nil && os.SameFile(here, there) {
			return d.Work, nil
		}
	}
	return work, nil
}

// run serves until ctx ends, after writing the URL to open on out.
func run(ctx context.Context, dbPath string, opts options, files fs.FS, out io.Writer) error {
	if err := opts.check(); err != nil {
		return err
	}
	named := dbPath != ""
	st, dbPath, err := openStore(ctx, dbPath)
	if err != nil {
		return err
	}
	defer st.Close()
	folder := filepath.Dir(dbPath)
	db := "" // for the lines that Claude Code runs docslice-app by
	if named {
		db = dbPath
	}
	deliveries, stopDispatch, err := startDispatcher(ctx, dbPath, db, opts, st)
	if err != nil {
		return err
	}
	defer stopDispatch()
	if ctx.Err() != nil { // stopped while the dispatcher started
		return nil
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("listen on 127.0.0.1: %w", err)
	}
	host := ln.Addr().String()
	token := rand.Text()
	srv := &http.Server{
		Handler:           server.New(server.Config{Host: host, Token: token, Documents: st, Uploads: upload.New(filepath.Join(folder, "documents"), st), Folders: st, Reviews: st, Tidies: st, CLI: tidying.Beside, Deliveries: deliveries, DB: db, Screen: files}),
		ReadHeaderTimeout: 10 * time.Second,
		// OPTIONS * would otherwise be answered by net/http itself, without the Host and token check.
		DisableGeneralOptionsHandler: true,
	}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	if _, err := fmt.Fprintf(out, "http://%s/%s/\n", host, token); err != nil {
		srv.Close()
		return fmt.Errorf("print the URL: %w", err)
	}

	select {
	case err := <-served:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}
	// Shutdown lets requests in flight finish, but waits seconds on a connection the browser opened ahead and never
	// used; past the grace period every connection is closed.
	shutdown, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); errors.Is(err, context.DeadlineExceeded) {
		if err := srv.Close(); err != nil {
			return fmt.Errorf("stop serving: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("stop serving: %w", err)
	}
	return nil
}
