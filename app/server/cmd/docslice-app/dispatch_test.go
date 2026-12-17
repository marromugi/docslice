package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/marromugi/docslice/app/internal/store"
)

// TestMain keeps every test away from a real claude, which costs money, and from the person's own herdr: claude on
// PATH is a stand-in that says auto, and herdr's sockets are looked for in a folder of the tests' own.
func TestMain(m *testing.M) {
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
	if err := writeClaude(bin, `echo '{"type":"system","subtype":"init","permissionMode":"auto"}'`); err != nil {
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
	if err := fs.Parse([]string{"-panes", "3", "-close-after", "90s", "-herdr-session", "other"}); err != nil {
		t.Fatal(err)
	}
	want = options{panes: 3, closeAfter: 90 * time.Second, herdrSession: "other"}
	if *o != want {
		t.Errorf("set: %+v, want %+v", *o, want)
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
	first, stopFirst, err := startDispatcher(ctx, dbPath, defaults(t), openTestStore(t, dbPath))
	if err != nil || first == nil {
		t.Fatalf("first app: %v, %v; want a dispatcher", first, err)
	}
	second, stopSecond, err := startDispatcher(ctx, dbPath, defaults(t), openTestStore(t, dbPath))
	if err != nil || second != nil {
		t.Fatalf("second app on the same database: %v, %v; want none", second, err)
	}
	stopSecond()

	other := filepath.Join(t.TempDir(), "app.db")
	another, stopAnother, err := startDispatcher(ctx, other, defaults(t), openTestStore(t, other))
	if err != nil || another == nil {
		t.Fatalf("an app on another database: %v, %v; want a dispatcher", another, err)
	}
	stopAnother()

	stopFirst()
	third, stopThird, err := startDispatcher(ctx, dbPath, defaults(t), openTestStore(t, dbPath))
	if err != nil || third == nil {
		t.Fatalf("an app after the first stopped: %v, %v; want a dispatcher", third, err)
	}
	stopThird()
}

func TestStartDispatcherRefusesNoPanes(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "app.db")
	o := defaults(t)
	o.panes = 0
	if _, _, err := startDispatcher(context.Background(), dbPath, o, openTestStore(t, dbPath)); err == nil {
		t.Error("-panes 0: no error")
	}
	o.panes = 1 // the refused one let go of the lock
	d, stop, err := startDispatcher(context.Background(), dbPath, o, openTestStore(t, dbPath))
	if err != nil || d == nil {
		t.Fatalf("after a refused start: %v, %v; want a dispatcher", d, err)
	}
	stop()
}

// The panes' permission mode is auto only when claude, asked for auto in the panes' folder, says auto and nothing else.
func TestPermissionMode(t *testing.T) {
	for _, c := range []struct {
		name, claude, want string
	}{
		{"auto taken", `echo '{"type":"system","subtype":"init","permissionMode":"auto"}'; echo '{"type":"result","is_error":true}'; exit 1`, "auto"},
		{"auto not taken", `echo '{"type":"system","subtype":"init","permissionMode":"default"}'; exit 1`, "acceptEdits"},
		{"auto, then another", `echo 'not json'; echo '{"type":"system","permissionMode":"auto"}'; echo '{"type":"system","permissionMode":"acceptEdits"}'`, "acceptEdits"},
		{"only another kind of line says auto", `echo '{"type":"assistant","permissionMode":"auto"}'`, "acceptEdits"},
		{"says nothing", `exit 1`, "acceptEdits"},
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
		if got := permissionMode(context.Background(), t.TempDir()); got != "acceptEdits" {
			t.Errorf("mode %q, want acceptEdits", got)
		}
	})
	t.Run("a claude that hangs", func(t *testing.T) {
		bin := t.TempDir()
		if err := writeClaude(bin, `echo '{"type":"system","permissionMode":"auto"}'; exec /bin/sleep 60`); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin)
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()
		began := time.Now()
		if got := permissionMode(ctx, t.TempDir()); got != "acceptEdits" {
			t.Errorf("mode %q, want acceptEdits", got)
		}
		if took := time.Since(began); took > 5*time.Second {
			t.Errorf("took %v, want it to stop when ctx ends", took)
		}
	})
}

func TestModeFromSkipsLinesWithoutAMode(t *testing.T) {
	out := strings.Join([]string{`{"type":"system","subtype":"hook_started"}`, `{"type":"system","permissionMode":"auto"}`, ``}, "\n")
	if mode, told := modeFrom([]byte(out)); mode != "auto" || !told {
		t.Errorf("modeFrom: %q, %v; want auto, true", mode, told)
	}
}
