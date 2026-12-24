package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/internal/review"
)

// TestMain keeps every test away from a real claude, which costs money, and from the person's own herdr: claude on
// PATH is a stand-in that says it runs in the mode asked for, and herdr's sockets are looked for in a folder of the tests' own.
func TestMain(m *testing.M) {
	if os.Getenv(asProgram) != "" {
		main()
		os.Exit(0)
	}
	if runtime.GOOS == "windows" { // the stand-in is a shell script, which windows would pass over for a real claude
		fmt.Println("skipped: the tests need a shell script for claude")
		os.Exit(0)
	}
	dir, err := os.MkdirTemp("", "docslice-app-test")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := writeClaude(bin, `echo "{\"type\":\"system\",\"subtype\":\"init\",\"permissionMode\":\"$2\"}"`); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	os.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// writeClaude writes a claude into bin that runs body in sh.
func writeClaude(bin, body string) error {
	return os.WriteFile(filepath.Join(bin, "claude"), []byte("#!/bin/sh\n"+body+"\n"), 0o755)
}

// defaults are the options the flags give when none is set.
func defaults(t *testing.T) options {
	t.Helper()
	fs := flag.NewFlagSet("docslice-app", flag.ContinueOnError)
	_, o := defineFlags(fs)
	if err := fs.Parse(nil); err != nil {
		t.Fatal(err)
	}
	return *o
}

func TestFlagDefaults(t *testing.T) {
	fs := flag.NewFlagSet("docslice-app", flag.ContinueOnError)
	db, o := defineFlags(fs)
	if err := fs.Parse(nil); err != nil {
		t.Fatal(err)
	}
	want := options{panes: 10, closeAfter: 10 * time.Minute, herdrSession: "docslice"}
	if *db != "" || *o != want {
		t.Errorf("defaults: -db %q, %+v; want -db \"\", %+v", *db, *o, want)
	}
	if err := fs.Parse([]string{"-panes", "3", "-permission-mode", "plan", "-close-after", "90s", "-herdr-session", "other"}); err != nil {
		t.Fatal(err)
	}
	want = options{panes: 3, permissionMode: "plan", closeAfter: 90 * time.Second, herdrSession: "other"}
	if *o != want {
		t.Errorf("set: %+v, want %+v", *o, want)
	}
}

func TestPanesFromEnv(t *testing.T) {
	for _, c := range []struct {
		env   string
		args  []string
		panes int
		ok    bool
	}{
		{"", nil, 10, true},
		{"4", nil, 4, true},
		{"4", []string{"-panes", "2"}, 2, true},
		{"x", []string{"-panes", "2"}, 2, true},
		{"4", []string{"-panes", "2", "-permission-mode", "plan"}, 2, true},
		{"1", nil, 1, true},
		{"0", nil, 0, false},
		{"-3", nil, 0, false},
		{"2.5", nil, 0, false},
		{"x", nil, 0, false},
		{" 4", nil, 0, false},
	} {
		t.Setenv("DOCSLICE_PANES", c.env)
		fs := flag.NewFlagSet("docslice-app", flag.ContinueOnError)
		_, o := defineFlags(fs)
		if err := fs.Parse(c.args); err != nil {
			t.Fatal(err)
		}
		err := o.panesFromEnv(fs)
		if (err == nil) != c.ok {
			t.Errorf("DOCSLICE_PANES=%q %q: %v, want ok %v", c.env, c.args, err, c.ok)
			continue
		}
		if err != nil {
			if !strings.Contains(err.Error(), "DOCSLICE_PANES is '"+c.env+"'") {
				t.Errorf("DOCSLICE_PANES=%q: %q doesn't name the variable and its value", c.env, err)
			}
			continue
		}
		if o.panes != c.panes {
			t.Errorf("DOCSLICE_PANES=%q %q: %d panes, want %d", c.env, c.args, o.panes, c.panes)
		}
	}
}

func TestPermissionModeFromEnv(t *testing.T) {
	for _, c := range []struct {
		env  string
		args []string
		want string
	}{
		{"", nil, ""},
		{"acceptEdits", nil, "acceptEdits"},
		{"acceptEdits", []string{"-permission-mode", "plan"}, "plan"},
		{"acceptEdits", []string{"-permission-mode", ""}, ""},
	} {
		t.Setenv("DOCSLICE_PERMISSION_MODE", c.env)
		fs := flag.NewFlagSet("docslice-app", flag.ContinueOnError)
		_, o := defineFlags(fs)
		if err := fs.Parse(c.args); err != nil {
			t.Fatal(err)
		}
		o.permissionModeFromEnv(fs)
		if o.permissionMode != c.want {
			t.Errorf("DOCSLICE_PERMISSION_MODE=%q %q: mode %q, want %q", c.env, c.args, o.permissionMode, c.want)
		}
	}
}

// A permission mode the person names is the panes' mode once claude takes it, and an error when claude refuses it;
// with none named, the probe for auto decides.
func TestPanesMode(t *testing.T) {
	takesAll := `echo "$@" >> SEEN; echo "{\"type\":\"system\",\"subtype\":\"init\",\"permissionMode\":\"$2\"}"; exit 1`
	refuses := `echo "$@" >> SEEN; echo "error: option '--permission-mode <mode>' argument '$2' is invalid." >&2; exit 1`
	for _, c := range []struct {
		name, claude, named, want, wantErr string
		probed                             string // the mode claude is asked for, or "" for none
	}{
		{"named and taken", takesAll, "plan", "plan", "", "plan"},
		{"named and refused", refuses, "acceptedits", "acceptedits", "'acceptedits' is invalid", "acceptedits"},
		{"named, claude says another", `echo '{"type":"system","subtype":"init","permissionMode":"default"}'; exit 1`, "plan", "plan", "doesn't take the permission mode 'plan'", ""},
		{"named, no claude", "", "plan", "plan", "", ""},
		{"none named", takesAll, "", "auto", "", "auto"},
	} {
		t.Run(c.name, func(t *testing.T) {
			bin := t.TempDir()
			if c.claude != "" {
				if err := writeClaude(bin, strings.ReplaceAll(c.claude, "SEEN", "'"+filepath.Join(bin, "seen")+"'")); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("PATH", bin)
			got, err := panesMode(context.Background(), t.TempDir(), options{permissionMode: c.named})
			if got != c.want {
				t.Errorf("mode %q, want %q", got, c.want)
			}
			if c.wantErr == "" && err != nil || c.wantErr != "" && (err == nil || !strings.Contains(err.Error(), c.wantErr)) {
				t.Errorf("error %v, want one holding %q", err, c.wantErr)
			}
			if c.probed == "" {
				return
			}
			b, err := os.ReadFile(filepath.Join(bin, "seen"))
			if err != nil {
				t.Fatal(err)
			}
			if want := "--permission-mode " + c.probed + " -p x --model " + probeModel + " --output-format stream-json --verbose\n"; string(b) != want {
				t.Errorf("claude ran as %q, want %q", b, want)
			}
		})
	}
}

func openTestStore(t *testing.T, dbPath string) *store.Store {
	t.Helper()
	st, err := store.Open(context.Background(), dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

// Only one app per database hands its work to herdr; the next one may once the first has stopped.
func TestASecondAppOnTheDatabaseRunsNoDispatcher(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "app.db")
	first, stopFirst, err := startDispatcher(ctx, dbPath, "", defaults(t), openTestStore(t, dbPath))
	if err != nil || first == nil {
		t.Fatalf("first app: %v, %v; want a dispatcher", first, err)
	}
	second, stopSecond, err := startDispatcher(ctx, dbPath, "", defaults(t), openTestStore(t, dbPath))
	if err != nil || second != nil {
		t.Fatalf("second app on the same database: %v, %v; want none", second, err)
	}
	stopSecond()

	other := filepath.Join(t.TempDir(), "app.db")
	another, stopAnother, err := startDispatcher(ctx, other, "", defaults(t), openTestStore(t, other))
	if err != nil || another == nil {
		t.Fatalf("an app on another database: %v, %v; want a dispatcher", another, err)
	}
	stopAnother()

	stopFirst()
	third, stopThird, err := startDispatcher(ctx, dbPath, "", defaults(t), openTestStore(t, dbPath))
	if err != nil || third == nil {
		t.Fatalf("an app after the first stopped: %v, %v; want a dispatcher", third, err)
	}
	stopThird()
}

// The app that hands the database's work to herdr says so, naming herdr's session; another one on the database doesn't.
func TestTheAppThatHandsWorkToHerdrSaysSo(t *testing.T) {
	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "app.db")
	o := defaults(t)
	o.herdrSession = "s"
	first, stopFirst, err := startDispatcher(ctx, dbPath, "", o, openTestStore(t, dbPath))
	if err != nil || first == nil {
		t.Fatalf("first app: %v, %v; want a dispatcher", first, err)
	}
	defer stopFirst()
	const says = "to herdr's session s whenever herdr answers"
	if n := strings.Count(logged.String(), says); n != 1 {
		t.Errorf("the first app logged %q, want %q once", logged.String(), says)
	}
	logged.Reset()
	_, stopSecond, err := startDispatcher(ctx, dbPath, "", o, openTestStore(t, dbPath))
	if err != nil {
		t.Fatal(err)
	}
	stopSecond()
	if strings.Contains(logged.String(), "hands documents") {
		t.Errorf("the second app logged %q, want nothing that says it hands documents", logged.String())
	}
}

// Two paths to one database, one through a link, take one lock.
func TestALinkToTheDatabaseTakesTheSameLock(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath, link := filepath.Join(dir, "app.db"), filepath.Join(dir, "link.db")
	st := openTestStore(t, dbPath)
	if err := os.Symlink("app.db", link); err != nil {
		t.Fatal(err)
	}
	first, stop, err := startDispatcher(ctx, dbPath, "", defaults(t), st)
	if err != nil || first == nil {
		t.Fatalf("first app: %v, %v; want a dispatcher", first, err)
	}
	defer stop()
	if _, err := os.Stat(dbPath + ".dispatch.lock"); err != nil {
		t.Errorf("the lock beside the database: %v", err)
	}
	second, stopSecond, err := startDispatcher(ctx, link, "", defaults(t), openTestStore(t, link))
	if err != nil || second != nil {
		t.Fatalf("second app through a link: %v, %v; want none", second, err)
	}
	stopSecond()
}

// A lock that can't be made, or a herdr whose socket can't be found, leaves the app running without a dispatcher, and
// the lock free.
func TestNoDispatcherWhenTheLockOrHerdrCantBeHad(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "app.db")
	st := openTestStore(t, dbPath)
	if err := os.Mkdir(dbPath+".dispatch.lock", 0o700); err != nil {
		t.Fatal(err)
	}
	if d, stop, err := startDispatcher(ctx, dbPath, "", defaults(t), st); err != nil || d != nil {
		t.Errorf("lock path is a folder: %v, %v; want no dispatcher and no error", d, err)
	} else {
		stop()
	}
	if err := os.Remove(dbPath + ".dispatch.lock"); err != nil {
		t.Fatal(err)
	}

	xdg := os.Getenv("XDG_CONFIG_HOME")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "")
	if d, stop, err := startDispatcher(ctx, dbPath, "", defaults(t), st); err != nil || d != nil {
		t.Errorf("no home for herdr's socket: %v, %v; want no dispatcher and no error", d, err)
	} else {
		stop()
	}
	t.Setenv("XDG_CONFIG_HOME", xdg)
	d, stop, err := startDispatcher(ctx, dbPath, "", defaults(t), st)
	if err != nil || d == nil {
		t.Fatalf("afterwards: %v, %v; want a dispatcher", d, err)
	}
	stop()
}

// A dispatcher New refuses lets go of the lock.
func TestARefusedDispatcherLetsGoOfTheLock(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "app.db")
	st := openTestStore(t, dbPath)
	o := defaults(t)
	o.panes = 0
	if _, _, err := startDispatcher(context.Background(), dbPath, "", o, st); err == nil {
		t.Error("-panes 0: no error")
	}
	d, stop, err := startDispatcher(context.Background(), dbPath, "", defaults(t), st)
	if err != nil || d == nil {
		t.Fatalf("after a refused start: %v, %v; want a dispatcher", d, err)
	}
	stop()
}

// Bad flags stop the app, whether or not another app hands the database's work to herdr.
func TestRunRefusesBadFlags(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "app.db")
	d, stop, err := startDispatcher(context.Background(), dbPath, "", defaults(t), openTestStore(t, dbPath))
	if err != nil || d == nil {
		t.Fatalf("first app: %v, %v", d, err)
	}
	defer stop()
	for _, c := range []struct {
		name string
		set  func(*options)
		want string
	}{
		{"no panes", func(o *options) { o.panes = 0 }, "-panes"},
		{"close before finishing", func(o *options) { o.closeAfter = -time.Second }, "-close-after"},
	} {
		o := defaults(t)
		c.set(&o)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := run(ctx, dbPath, o, fstest.MapFS{}, io.Discard); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want an error naming %s", c.name, err, c.want)
		}
		fresh := filepath.Join(t.TempDir(), "new", "app.db")
		if err := run(ctx, fresh, o, fstest.MapFS{}, io.Discard); err == nil {
			t.Errorf("%s on a new database: no error", c.name)
		}
		if _, err := os.Stat(filepath.Dir(fresh)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: the database's folder was made (%v), want nothing made", c.name, err)
		}
	}
}

func TestDispatchConfig(t *testing.T) {
	o := options{panes: 3, closeAfter: 2 * time.Minute, herdrSession: "s"}
	c := dispatchConfig("/db", "", o, "acceptEdits")
	want := []string{"--permission-mode", "acceptEdits"}
	if c.Panes != 3 || c.CloseAfter != 2*time.Minute || c.Cwd != "/db" || !slices.Equal(c.Args, want) || c.Unanswered == nil || c.Ended == nil || c.Now == nil {
		t.Errorf("dispatchConfig: %+v; want Args %q", c, want)
	}
	work := t.TempDir()
	if got, err := c.Ended(work, time.Now().Add(-time.Hour)); got || err != nil {
		t.Errorf("Ended with no document.md = %v, %v; want false, nil", got, err)
	}
	if err := os.WriteFile(filepath.Join(work, "document.md"), []byte("# a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := c.Ended(work, time.Now().Add(-time.Hour)); !got || err != nil {
		t.Errorf("Ended with document.md joined since = %v, %v; want true, nil", got, err)
	}
}

func TestARunHasEndedOnceItJoinsTheDocumentAfterItStarted(t *testing.T) {
	work := t.TempDir()
	start := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	if got, err := ended(work, start); got || err != nil {
		t.Errorf("ended with no document.md = %v, %v; want false, nil", got, err)
	}
	whole := filepath.Join(work, "document.md")
	if err := os.WriteFile(whole, []byte("# a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		joined time.Time
		want   bool
	}{
		{start.Add(-time.Nanosecond), false}, // joined by an earlier run
		{start, true},
		{start.Add(20 * time.Second), true},
	} {
		if err := os.Chtimes(whole, c.joined, c.joined); err != nil {
			t.Fatal(err)
		}
		if got, err := ended(work, start); got != c.want || err != nil {
			t.Errorf("ended with document.md joined at %v = %v, %v; want %v, nil", c.joined, got, err, c.want)
		}
	}
	if _, err := ended(whole, start); err == nil {
		t.Error("ended with a WORK folder that is a file: no error")
	}
}

func TestOptionsCheck(t *testing.T) {
	for _, c := range []struct {
		o  options
		ok bool
	}{
		{options{panes: 1, closeAfter: 0}, true},
		{options{panes: 0, closeAfter: 0}, false},
		{options{panes: 1, closeAfter: -time.Nanosecond}, false},
	} {
		if err := c.o.check(); (err == nil) != c.ok {
			t.Errorf("%+v: %v, want ok %v", c.o, err, c.ok)
		}
	}
}

// Stopped while claude is asked about auto, the app prints no URL and ends without an error.
func TestRunStoppedDuringTheProbePrintsNoURL(t *testing.T) {
	bin := t.TempDir()
	if err := writeClaude(bin, `exec /bin/sleep 60`); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	var out bytes.Buffer
	if err := run(ctx, filepath.Join(t.TempDir(), "app.db"), defaults(t), fstest.MapFS{}, &out); err != nil || out.Len() > 0 {
		t.Errorf("run: %v, printed %q; want no error and nothing printed", err, out.String())
	}
}

// The panes' permission mode is acceptEdits when claude, asked for auto in the panes' folder, writes a line whose
// permissionMode is not auto, and auto otherwise.
func TestPermissionMode(t *testing.T) {
	for _, c := range []struct {
		name, claude, want string
	}{
		{"auto taken", `echo '{"type":"system","subtype":"init","permissionMode":"auto"}'; echo '{"type":"result","is_error":true}'; exit 1`, "auto"},
		{"auto not taken", `echo '{"type":"system","subtype":"init","permissionMode":"default"}'; exit 1`, "acceptEdits"},
		{"auto, then another", `echo '{"type":"system","permissionMode":"auto"}'; echo '{"type":"system","permissionMode":"acceptEdits"}'`, "acceptEdits"},
		{"past a line that is no JSON", `echo 'not json'; echo '{"type":"system","permissionMode":"default"}'`, "acceptEdits"},
		{"a line that is no JSON, then auto", `echo 'not json'; echo '{"type":"system","permissionMode":"auto"}'`, "auto"},
		{"another kind of line says another", `echo '{"type":"assistant","permissionMode":"default"}'`, "acceptEdits"},
		{"says nothing", `exit 1`, "auto"},
		{"exits 0 leaving a child on its output", `echo '{"type":"system","permissionMode":"default"}'; /bin/sleep 3 & exit 0`, "acceptEdits"},
	} {
		t.Run(c.name, func(t *testing.T) {
			bin, cwd := t.TempDir(), t.TempDir()
			seen := filepath.Join(bin, "seen")
			if err := writeClaude(bin, `pwd -P > '`+seen+`'; echo "$@" >> '`+seen+`'; `+c.claude); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", bin)
			if got := permissionMode(context.Background(), cwd); got != c.want {
				t.Errorf("mode %q, want %q", got, c.want)
			}
			b, err := os.ReadFile(seen)
			if err != nil {
				t.Fatal(err)
			}
			real, err := filepath.EvalSymlinks(cwd)
			if err != nil {
				t.Fatal(err)
			}
			wantSeen := real + "\n--permission-mode auto -p x --model " + probeModel + " --output-format stream-json --verbose\n"
			if string(b) != wantSeen {
				t.Errorf("claude ran as\n%s\nwant\n%s", b, wantSeen)
			}
		})
	}
	t.Run("no claude", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		if got := permissionMode(context.Background(), t.TempDir()); got != "auto" {
			t.Errorf("mode %q, want auto", got)
		}
	})
	t.Run("a claude that hangs after saying another", func(t *testing.T) {
		bin := t.TempDir()
		if err := writeClaude(bin, `echo '{"type":"system","permissionMode":"default"}'; exec /bin/sleep 60`); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin)
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		defer cancel()
		began := time.Now()
		if got := permissionMode(ctx, t.TempDir()); got != "acceptEdits" {
			t.Errorf("mode %q, want acceptEdits", got)
		}
		if took := time.Since(began); took > 5*time.Second {
			t.Errorf("took %v, want it to stop when ctx ends", took)
		}
	})
	t.Run("a claude that hangs is told of", func(t *testing.T) {
		bin := t.TempDir()
		if err := writeClaude(bin, `exec /bin/sleep 60`); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin)
		var logged bytes.Buffer
		log.SetOutput(&logged)
		defer log.SetOutput(os.Stderr)
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		defer cancel()
		permissionMode(ctx, t.TempDir())
		if !strings.Contains(logged.String(), "deadline exceeded") {
			t.Errorf("logged %q, want the timeout", logged.String())
		}
	})
}

// herdrAt is a stand-in for herdr's server for session in the tests' XDG_CONFIG_HOME, which lists no agents and
// records the params of each request but agent.list.
type herdrAt struct {
	mu       sync.Mutex
	requests map[string][]map[string]any
}

func newHerdrAt(t *testing.T, session string) *herdrAt {
	t.Helper()
	// macOS caps a socket's path near 104 bytes, and t.TempDir's is longer.
	xdg, err := os.MkdirTemp("", "x")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(xdg) })
	t.Setenv("XDG_CONFIG_HOME", xdg)
	socket := filepath.Join(xdg, "herdr", "sessions", session, "herdr.sock")
	if err := os.MkdirAll(filepath.Dir(socket), 0o700); err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	h := &herdrAt{requests: map[string][]map[string]any{}}
	answers := map[string]string{
		"agent.list":        `{"type":"agent_list","agents":[]}`,
		"workspace.create":  `{"type":"workspace_created","root_pane":{"pane_id":"w1:p1"}}`,
		"agent.start":       `{"type":"agent_started"}`,
		"pane.close":        `{"type":"ok"}`,
		"notification.show": `{"type":"notification_show","shown":false}`,
	}
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				line, err := bufio.NewReader(conn).ReadBytes('\n')
				if err != nil {
					return
				}
				var req struct {
					ID     string         `json:"id"`
					Method string         `json:"method"`
					Params map[string]any `json:"params"`
				}
				if json.Unmarshal(line, &req) != nil {
					return
				}
				h.mu.Lock()
				h.requests[req.Method] = append(h.requests[req.Method], req.Params)
				h.mu.Unlock()
				id, _ := json.Marshal(req.ID)
				fmt.Fprintf(conn, `{"id":%s,"result":%s}`+"\n", id, cmp.Or(answers[req.Method], `{"type":"unknown"}`))
			}()
		}
	}()
	return h
}

// params returns the params of the first request of method, waiting a few seconds for one.
func (h *herdrAt) params(t *testing.T, method string) map[string]any {
	t.Helper()
	for range 100 {
		h.mu.Lock()
		got := h.requests[method]
		h.mu.Unlock()
		if len(got) > 0 {
			return got[0]
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("no %s came to herdr", method)
	return nil
}

// A document uploaded on the screen goes to a pane in -herdr-session's herdr, started in the database's folder, which
// holds its WORK, with Claude Code in the mode claude said.
func TestRunHandsAnUploadToHerdr(t *testing.T) {
	h := newHerdrAt(t, "s")
	dir := t.TempDir()
	o := defaults(t)
	o.herdrSession = "s"
	u, stop := startRunWith(t, filepath.Join(dir, "app.db"), o)
	defer stop()
	_, work := uploadBook(t, u)

	cwd, _ := h.params(t, "workspace.create")["cwd"].(string)
	if cwd != dir {
		t.Errorf("workspace in %q, want the database's folder %q", cwd, dir)
	}
	if rel, err := filepath.Rel(cwd, work); err != nil || !filepath.IsLocal(rel) {
		t.Errorf("WORK %s is outside the panes' folder %s", work, cwd)
	}
	start := h.params(t, "agent.start")
	if args := fmt.Sprint(start["args"]); args != "[--permission-mode auto]" || start["kind"] != "claude" {
		t.Errorf("agent.start %v, want claude with [--permission-mode auto]", start)
	}
}

// With a permission mode named, the panes start in it, and claude is asked at startup only whether it takes that mode.
func TestRunHandsAnUploadToHerdrInTheNamedMode(t *testing.T) {
	bin := t.TempDir()
	seen := filepath.Join(bin, "seen")
	if err := writeClaude(bin, `echo "$@" >> '`+seen+`'; echo "{\"type\":\"system\",\"permissionMode\":\"$2\"}"`); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	h := newHerdrAt(t, "s")
	o := defaults(t)
	o.herdrSession = "s"
	o.permissionMode = "plan"
	u, stop := startRunWith(t, filepath.Join(t.TempDir(), "app.db"), o)
	defer stop()
	uploadBook(t, u)

	if args := fmt.Sprint(h.params(t, "agent.start")["args"]); args != "[--permission-mode plan]" {
		t.Errorf("agent.start args %s, want [--permission-mode plan]", args)
	}
	b, err := os.ReadFile(seen)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(b), "--permission-mode plan -p x ") || strings.Count(string(b), "\n") != 1 {
		t.Errorf("claude ran at startup as %q, want once, asked for plan", b)
	}
}

// A permission mode claude refuses stops the app at startup, naming the mode, before it prints its URL.
func TestRunStopsOnAModeClaudeRefuses(t *testing.T) {
	bin := t.TempDir()
	if err := writeClaude(bin, `echo "error: option '--permission-mode <mode>' argument '$2' is invalid." >&2; exit 1`); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	newHerdrAt(t, "s")
	o := defaults(t)
	o.herdrSession = "s"
	o.permissionMode = "acceptedits"
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var out bytes.Buffer
	err := run(ctx, filepath.Join(t.TempDir(), "app.db"), o, fstest.MapFS{}, &out)
	if err == nil || !strings.Contains(err.Error(), "'acceptedits'") || !strings.Contains(err.Error(), "is invalid") {
		t.Errorf("run: %v, want an error naming the mode and claude's answer", err)
	}
	if out.Len() > 0 {
		t.Errorf("printed %q, want nothing", out.String())
	}
}

// A document uploaded through a second app that reaches the database from another folder has its WORK outside the
// folder the first app's panes start in; comments sent on it through the first app reach a pane given that WORK with
// --add-dir.
func TestRunAddsWorkOutsideThePanesFolder(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	dbPath := filepath.Join(first, "app.db")
	h := newHerdrAt(t, "s")
	o := defaults(t)
	o.herdrSession = "s"
	u1, stop1 := startRunWith(t, dbPath, o)
	defer stop1()
	if err := os.Symlink(dbPath, filepath.Join(second, "app.db")); err != nil {
		t.Fatal(err)
	}
	u2, stop2 := startRunWith(t, filepath.Join(second, "app.db"), defaults(t))
	defer stop2()
	_, work := uploadBook(t, u2)

	w := review.Work(work)
	if err := w.Keep([]review.Page{{N: 1, Width: 1, Height: 1}}); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(w.Dir(1), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(w.Document(1), []byte("# a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	comments := `[{"id":1,"from":1,"to":1,"quote":"a","said":"fix","sent":false}]`
	if err := os.WriteFile(filepath.Join(w.Dir(1), "document.comments.json"), []byte(comments), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := http.Get(u1.String() + "api/documents")
	if err != nil {
		t.Fatal(err)
	}
	var list struct {
		Documents []struct {
			ID   int64
			Work string
		}
	}
	err = json.NewDecoder(res.Body).Decode(&list)
	res.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	var id int64
	for _, d := range list.Documents {
		if d.Work == work {
			id = d.ID
		}
	}
	res, err = http.Post(fmt.Sprintf("%sapi/documents/%d/send", u1, id), "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("send through the first app: status %d", res.StatusCode)
	}
	start := h.params(t, "agent.start")
	if args, want := fmt.Sprint(start["args"]), "[--permission-mode auto --add-dir "+work+"]"; args != want {
		t.Errorf("agent.start args %s, want %s", args, want)
	}
}
