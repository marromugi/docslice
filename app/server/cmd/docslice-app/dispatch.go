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
// folder, their lines naming db when it is not empty, and returns what the server tells of uploads and sent comments, and the func that stops it. When another app
// already does this for the database, or the lock that says so can't be made, it returns no Deliveries, and the app
// runs as it did before there was a dispatcher.
func startDispatcher(ctx context.Context, dbPath, db string, opts options, st *store.Store) (server.Deliveries, func(), error) {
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
	mode, err := panesMode(ctx, cwd, opts)
	if err != nil {
		lock.Close()
		return nil, nil, err
	}
	d, err := dispatch.New(herdr.New(socket), st, dispatchConfig(cwd, db, opts, mode))
	if err != nil {
		lock.Close()
		return nil, nil, err
	}
	log.Printf("hands documents uploaded on the screen, the comments sent on them, and tidying to herdr's session %s whenever herdr answers", opts.herdrSession)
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
func dispatchConfig(cwd, db string, opts options, mode string) dispatch.Config {
	return dispatch.Config{
		Panes:      opts.panes,
		CloseAfter: opts.closeAfter,
		Cwd:        cwd,
		DB:         db,
		Args:       []string{"--permission-mode", mode},
		Unanswered: func(work string) (string, int, error) {
			return review.Work(work).Unanswered()
		},
		Ended: ended,
		Now:   time.Now,
	}
}

// panesMode is the permission mode Claude Code's panes start in: the one opts names, once claude in cwd takes it, else
// the one permissionMode finds. It returns an error when claude refuses the named one.
func panesMode(ctx context.Context, cwd string, opts options) (string, error) {
	if opts.permissionMode == "" {
		return permissionMode(ctx, cwd), nil
	}
	return opts.permissionMode, takes(ctx, cwd, opts.permissionMode)
}

// probeModel is a model no Claude Code knows, so the probe ends before it asks for anything that costs.
const probeModel = "docslice-probe-no-such-model"

// probe runs claude in cwd asked for mode, and returns the stream-json lines and the error output it wrote. err is set
// when claude could not be run to its end: not found, or past the probe's time.
func probe(ctx context.Context, cwd, mode string) (out, errOut []byte, err error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "claude", "--permission-mode", mode, "-p", "x", "--model", probeModel, "--output-format", "stream-json", "--verbose")
	cmd.Dir = cwd
	cmd.WaitDelay = time.Second // a child left holding its output would otherwise keep the probe waiting past ctx
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err = cmd.Output()
	var exit *exec.ExitError
	if ctx.Err() != nil || err != nil && !errors.As(err, &exit) { // the probe exits 1 on the model it doesn't know
		return out, stderr.Bytes(), cmp.Or(ctx.Err(), err)
	}
	return out, stderr.Bytes(), nil
}

// permissionMode is the permission mode the panes start in when none is named: acceptEdits when Claude Code, asked for
// auto in cwd, writes a line whose permissionMode is not auto, and auto otherwise.
func permissionMode(ctx context.Context, cwd string) string {
	out, _, err := probe(ctx, cwd, "auto")
	if err != nil {
		log.Printf("running claude to see whether it takes auto: %v", err)
	}
	mode := modeFrom(out)
	if mode != "auto" {
		log.Print("Claude Code's panes start in acceptEdits: claude doesn't take auto here")
	}
	return mode
}

// takes returns an error when claude in cwd, asked for mode and run to its end, writes no line whose permissionMode is
// mode. When claude can't be run to its end, it says so in the log and returns nil.
func takes(ctx context.Context, cwd, mode string) error {
	out, errOut, err := probe(ctx, cwd, mode)
	if err != nil {
		log.Printf("running claude to see whether it takes %s: %v", mode, err)
		return nil
	}
	for line := range bytes.Lines(out) {
		var l struct {
			PermissionMode *string `json:"permissionMode"`
		}
		if json.Unmarshal(line, &l) == nil && l.PermissionMode != nil && *l.PermissionMode == mode {
			return nil
		}
	}
	return fmt.Errorf("claude doesn't take the permission mode '%s' that -permission-mode or DOCSLICE_PERMISSION_MODE names: %s", mode, bytes.TrimSpace(errOut))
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
