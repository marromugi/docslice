// Command docslice-app is docslice's screen: a local web app that lists the documents it knows, takes new ones,
// reads how their runs of the docslice CLI went from each one's WORK/events.jsonl, and shows what the CLI left in each
// one's WORK for its pages, and keeps people's replies to it as a draft until they send them into WORK for the CLI to
// take in. It listens on 127.0.0.1 at a random port and prints the one URL that opens it; that URL carries a token made anew on every run. Uploaded files
// and their WORK folders are kept in the folder documents beside the database.
//
// With add it only records FILE and the WORK folder it is sliced in, both left where they are, whether or not the app
// is running.
//
//	docslice-app [-db PATH]
//	docslice-app [-db PATH] add FILE WORK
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
	"syscall"
	"time"

	"github.com/marromugi/docslice/app/internal/events"
	"github.com/marromugi/docslice/app/internal/server"
	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/app/internal/upload"
	"github.com/marromugi/docslice/app/screen"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("docslice-app: ")
	dbFlag := flag.String("db", "", "the database file (default: ~/.docslice/app.db)")
	flag.Usage = func() {
		fmt.Fprint(flag.CommandLine.Output(), "usage: docslice-app [-db PATH]\n       docslice-app [-db PATH] add FILE WORK\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	adding := flag.NArg() == 3 && flag.Arg(0) == "add"
	if flag.NArg() > 0 && !adding {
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
	files, err := screen.Files()
	if err != nil {
		log.Print(err)
		os.Exit(1)
	}
	if err := run(ctx, *dbFlag, files, os.Stdout); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

// openStore opens the database at dbPath, or at ~/.docslice/app.db when it is empty, making its folder when missing.
// It returns the folder too, as an absolute path.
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
	return st, folder, nil
}

// add records file and the WORK folder it is sliced in, making the folder when missing, and says on out what it did.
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
	_, err = fmt.Fprintf(out, "%s %s\n", said, doc.Name)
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
func run(ctx context.Context, dbPath string, files fs.FS, out io.Writer) error {
	st, folder, err := openStore(ctx, dbPath)
	if err != nil {
		return err
	}
	defer st.Close()

	watching, stopWatching := context.WithCancel(ctx)
	watched := make(chan struct{})
	go func() {
		defer close(watched)
		(&events.Watcher{Records: st, Every: time.Second}).Run(watching)
	}()
	// Runs before st.Close: the database stays open until the watcher is done with it.
	defer func() { stopWatching(); <-watched }()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("listen on 127.0.0.1: %w", err)
	}
	host := ln.Addr().String()
	token := rand.Text()
	srv := &http.Server{
		Handler:           server.New(server.Config{Host: host, Token: token, Documents: st, Uploads: upload.New(filepath.Join(folder, "documents"), st), Feedback: st, Folders: st, Screen: files}),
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
