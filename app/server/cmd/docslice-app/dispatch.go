package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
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
	// The lock goes beside the file the path leads to, so two paths to one database take one lock.
	file, err := filepath.EvalSymlinks(dbPath)
	if err != nil {
		log.Printf("work is not handed to herdr: %v", err)
		return nil, func() {}, nil
	}
	lock, err := lockFile(file + ".dispatch.lock")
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
	d, err := dispatch.New(herdr.New(socket), st, dispatchConfig(cwd, opts, panesMode(ctx, cwd, opts)))
	if err != nil {
		lock.Close()
		return nil, nil, err
	}
	log.Printf("hands documents uploaded on the screen, and the comments sent on them, to herdr's session %s whenever herdr answers", opts.herdrSession)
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

// dispatchConfig is how the dispatcher runs its panes: in cwd, as opts say, with Claude Code in the permission mode.
func dispatchConfig(cwd string, opts options, mode string) dispatch.Config {
	return dispatch.Config{
		Panes:      opts.panes,
		CloseAfter: opts.closeAfter,
		Cwd:        cwd,
		Args:       []string{"--permission-mode", mode},
		Unanswered: func(work string) (string, int, error) {
			return review.Work(work).Unanswered()
		},
		Ended: ended,
		Now:   time.Now,
	}
}

// panesMode is the permission mode Claude Code's panes start in: the one opts names, else the one permissionMode finds.
func panesMode(ctx context.Context, cwd string, opts options) string {
	if opts.permissionMode != "" {
		return opts.permissionMode
	}
	return permissionMode(ctx, cwd)
}

// probeModel is a model no Claude Code knows, so the probe ends before it asks for anything that costs.
const probeModel = "docslice-probe-no-such-model"

// permissionMode is the permission mode Claude Code's panes start in: acceptEdits when Claude Code, asked for auto in
// cwd, writes a line whose permissionMode is not auto, and auto otherwise.
func permissionMode(ctx context.Context, cwd string) string {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "claude", "--permission-mode", "auto", "-p", "x", "--model", probeModel, "--output-format", "stream-json", "--verbose")
	cmd.Dir = cwd
	cmd.WaitDelay = time.Second // a child left holding its output would otherwise keep the probe waiting past ctx
	out, err := cmd.Output()
	var exit *exec.ExitError
	if ctx.Err() != nil || err != nil && !errors.As(err, &exit) { // the probe exits 1 on the model it doesn't know
		log.Printf("running claude to see whether it takes auto: %v", cmp.Or(ctx.Err(), err))
	}
	mode := modeFrom(out)
	if mode != "auto" {
		log.Print("Claude Code's panes start in acceptEdits: claude doesn't take auto here")
	}
	return mode
}

// modeFrom reads the permission mode from the stream-json lines of a Claude Code run asked for auto: acceptEdits when
// a line carries a permissionMode that is not auto, else auto.
func modeFrom(out []byte) string {
	for line := range bytes.Lines(out) {
		var l struct {
			PermissionMode *string `json:"permissionMode"`
		}
		if json.Unmarshal(line, &l) == nil && l.PermissionMode != nil && *l.PermissionMode != "auto" {
			return "acceptEdits"
		}
	}
	return "auto"
}

// errLocked is the error lockFile returns when another holds the lock.
var errLocked = errors.New("locked by another")

// lockError wraps an error from making or taking a lock.
func lockError(path string, err error) error {
	return fmt.Errorf("take the lock %s: %w", path, err)
}

// ended reports whether a run that started at since or later in the WORK folder work has ended: its last step,
// `docslice join`, writes WORK/document.md.
func ended(work string, since time.Time) (bool, error) {
	info, err := os.Stat(review.Work(work).Whole())
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return !info.ModTime().Before(since), nil
}
