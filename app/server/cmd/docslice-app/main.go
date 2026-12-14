// Command docslice-app is docslice's screen: a local web app that lists the documents it knows, takes new ones,
// reads how their runs of the docslice CLI went from each one's WORK/events.jsonl, and shows what the CLI left in each
// one's WORK for its pages, and keeps people's replies to it as a draft until they send them into WORK for the CLI to
// take in. It listens on 127.0.0.1 at a random port and prints the one URL that opens it; that URL carries a token made anew on every run. Uploaded files
// and their WORK folders are kept in the folder documents beside the database.
//
//	docslice-app [-db PATH]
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
	flag.Parse()
	if flag.NArg() > 0 {
		flag.Usage()
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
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

// run serves until ctx ends, after writing the URL to open on out.
func run(ctx context.Context, dbPath string, files fs.FS, out io.Writer) error {
	byDefault := dbPath == ""
	if byDefault {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("find where to keep the database (give one with -db): %w", err)
		}
		dbPath = filepath.Join(home, ".docslice", "app.db")
	}
	dbPath, err := filepath.Abs(dbPath)
	if err != nil {
		return fmt.Errorf("resolve the database path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
		return fmt.Errorf("make the database's folder: %w", err)
	}
	if byDefault { // the CLI keeps its cache there too, and may have made the folder first, open to others
		if err := os.Chmod(filepath.Dir(dbPath), 0o700); err != nil {
			return fmt.Errorf("keep the database's folder private: %w", err)
		}
	}
	st, err := store.Open(ctx, dbPath)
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
		Handler:           server.New(server.Config{Host: host, Token: token, Documents: st, Uploads: upload.New(filepath.Join(filepath.Dir(dbPath), "documents"), st), Feedback: st, Screen: files}),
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
