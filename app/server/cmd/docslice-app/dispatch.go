package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/marromugi/docslice/app/internal/dispatch"
	"github.com/marromugi/docslice/app/internal/herdr"
	"github.com/marromugi/docslice/app/internal/server"
	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/internal/review"
)

var _ server.Deliveries = (*dispatch.Dispatcher)(nil)

// startDispatcher starts handing the work of the database at dbPath to herdr, in panes that start in the database's
// folder, and returns what the server tells of uploads and sent comments, and the func that stops it. When another app
// already does this for the database, or the lock that says so can't be made, it returns no Deliveries, and the app
// runs as it did before there was a dispatcher.
func startDispatcher(ctx context.Context, dbPath string, opts options, st *store.Store) (server.Deliveries, func(), error) {
	lock, err := lockFile(dbPath + ".dispatch.lock")
	if errors.Is(err, errLocked) {
		log.Print("another docslice-app hands this database's work to herdr; this one leaves it to you")
		return nil, func() {}, nil
	}
	if err != nil {
		log.Printf("work is not handed to herdr: %v", err)
		return nil, func() {}, nil
	}
	socket, err := herdr.SocketPath(opts.herdrSession)
	if err != nil {
		lock.Close()
		log.Printf("work is not handed to herdr: %v", err)
		return nil, func() {}, nil
	}
	cwd := filepath.Dir(dbPath)
	mode := permissionMode(ctx, cwd)
	d, err := dispatch.New(herdr.New(socket), st, dispatch.Config{
		Panes:      opts.panes,
		CloseAfter: opts.closeAfter,
		Cwd:        cwd,
		Args:       []string{"--permission-mode", mode},
		Unanswered: func(work string) (int, error) {
			_, n, err := review.Work(work).Unanswered()
			return n, err
		},
		Now: time.Now,
	})
	if err != nil {
		lock.Close()
		return nil, nil, err
	}
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		d.Run(runCtx)
	}()
	return d, func() {
		cancel()
		<-done
		lock.Close()
	}, nil
}

// probeModel is a model no Claude Code knows, so the probe ends before it asks for anything that costs.
const probeModel = "docslice-probe-no-such-model"

// permissionMode is the permission mode Claude Code's panes start in: auto, or acceptEdits where Claude Code in cwd
// doesn't take auto, or where that can't be told.
func permissionMode(ctx context.Context, cwd string) string {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "claude", "--permission-mode", "auto", "-p", "x", "--model", probeModel, "--output-format", "stream-json", "--verbose")
	cmd.Dir = cwd
	cmd.WaitDelay = time.Second // a child left holding its output would otherwise keep the probe waiting past ctx
	out, err := cmd.Output()
	var exit *exec.ExitError
	if ctx.Err() != nil || err != nil && !errors.As(err, &exit) {
		err = cmp.Or(ctx.Err(), err)
		log.Printf("Claude Code's panes start in acceptEdits: running claude to see whether it takes auto: %v", err)
		return "acceptEdits"
	}
	mode, told := modeFrom(out)
	switch {
	case !told:
		log.Print("Claude Code's panes start in acceptEdits: claude said nothing of its permission mode")
	case mode != "auto":
		log.Print("Claude Code's panes start in acceptEdits: claude doesn't take auto here")
	}
	return mode
}

// modeFrom reads the permission mode from the stream-json lines of a Claude Code run asked for auto: auto when a
// system line says auto and none says another, else acceptEdits. told is false when no system line said one.
func modeFrom(out []byte) (mode string, told bool) {
	for line := range bytes.Lines(out) {
		var l struct {
			Type           string  `json:"type"`
			PermissionMode *string `json:"permissionMode"`
		}
		if json.Unmarshal(line, &l) != nil || l.Type != "system" || l.PermissionMode == nil {
			continue
		}
		if *l.PermissionMode != "auto" {
			return "acceptEdits", true
		}
		told = true
	}
	if told {
		return "auto", true
	}
	return "acceptEdits", false
}

// errLocked is the error lockFile returns when another holds the lock.
var errLocked = errors.New("locked by another")

// lockError wraps an error from making or taking a lock.
func lockError(path string, err error) error {
	return fmt.Errorf("take the lock %s: %w", path, err)
}
