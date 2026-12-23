package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/marromugi/docslice/app/internal/store"
)

func TestListTellsWhichDocumentsOfAFolderAreReviewed(t *testing.T) {
	ctx, dir := context.Background(), t.TempDir()
	dbPath := filepath.Join(dir, "app.db")
	for _, name := range []string{"a", "b", "c", "d"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
		mustAdd(t, dbPath, bookIn(t, filepath.Join(dir, name)), filepath.Join(dir, name, "work"), "added book.xlsx\n")
	}
	st, err := store.Open(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	docs, err := st.Documents(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for i, folder := range []string{"手順", "カ\u3099イト\u3099", "ガイド"} { // the last added comes first: d, c, b, then a
		if _, err := st.SetFolder(ctx, docs[i].ID, folder); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.SetReviewed(ctx, docs[0].ID, true); err != nil {
		t.Fatal(err)
	}
	st.Close()

	const head = "mark\tfolder\tname\tWORK\tFILE\n"
	line := func(mark, folder, in string) string {
		return strings.Join([]string{mark, folder, "book.xlsx", filepath.Join(dir, in, "work"), filepath.Join(dir, in, "book.xlsx")}, "\t") + "\n"
	}
	d, c := line("reviewed", "手順", "d"), line("not reviewed", "カ\u3099イト\u3099", "c") // its marks written apart
	b, a := line("not reviewed", "ガイド", "b"), line("not reviewed", "", "a")
	for _, ask := range []struct{ folder, want string }{
		{"", head + d + c + b + a},
		{" 手順 ", head + d},
		{"ガイド", head + c + b},
		{"カ\u3099イト\u3099", head + c + b},
	} {
		var out bytes.Buffer
		if err := list(ctx, dbPath, ask.folder, &out); err != nil || out.String() != ask.want {
			t.Errorf("list %q: %v\n%s\nwant\n%s", ask.folder, err, out.String(), ask.want)
		}
	}
	var out bytes.Buffer
	err = list(ctx, dbPath, "無い", &out)
	if err == nil || !strings.HasSuffix(err.Error(), "the folders are: ガイド, 手順") || out.Len() > 0 {
		t.Errorf("list of no such folder: %v, printed %q; want an error that names the folders", err, out.String())
	}
}

func TestListQuotesAFieldThatWouldBreakItsLine(t *testing.T) {
	for _, odd := range []struct{ name, quoted string }{
		{"n\nreviewed", `n\nreviewed`},
		{"資\t料", `資\t料`},
	} {
		dir := t.TempDir()
		dbPath, book := filepath.Join(dir, "app.db"), filepath.Join(dir, odd.name+".xlsx")
		if err := os.Rename(bookIn(t, dir), book); err != nil {
			t.Fatal(err)
		}
		if err := add(context.Background(), dbPath, book, filepath.Join(dir, odd.name), &bytes.Buffer{}); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if err := list(context.Background(), dbPath, "", &out); err != nil {
			t.Fatal(err)
		}
		want := "mark\tfolder\tname\tWORK\tFILE\nnot reviewed\t\t\"" + odd.quoted + ".xlsx\"\t\"" + dir + "/" + odd.quoted + "\"\t\"" + dir + "/" + odd.quoted + ".xlsx\"\n"
		if out.String() != want {
			t.Errorf("list printed\n%s\nwant\n%s", out.String(), want)
		}
	}
}

// asProgram names the variable that has the test binary run main instead of the tests.
const asProgram = "DOCSLICE_APP_AS_PROGRAM"

func TestListAsACommand(t *testing.T) {
	dir := t.TempDir()
	dbPath, work := filepath.Join(dir, "app.db"), filepath.Join(dir, "work")
	const head = "mark\tfolder\tname\tWORK\tFILE\n"
	run := func(args ...string) (stdout, stderr string, code int) {
		ctx, stop := context.WithTimeout(context.Background(), 20*time.Second) // were list not known, the server would start and stay
		defer stop()
		cmd := exec.CommandContext(ctx, os.Args[0], append([]string{"-db", dbPath}, args...)...)
		cmd.Env = append(os.Environ(), asProgram+"=1", "HOME="+dir)
		var out, errs bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errs
		if err := cmd.Run(); cmd.ProcessState == nil {
			t.Fatal(err)
		}
		return out.String(), errs.String(), cmd.ProcessState.ExitCode()
	}
	if out, errs, code := run("list"); out != head || errs != "" || code != 0 {
		t.Errorf("list of nothing: %q, %q, exit %d", out, errs, code)
	}
	book := bookIn(t, dir)
	mustAdd(t, dbPath, book, work, "added book.xlsx\n")
	if out, errs, code := run("list"); out != head+"not reviewed\t\tbook.xlsx\t"+work+"\t"+book+"\n" || errs != "" || code != 0 {
		t.Errorf("list: %q, %q, exit %d", out, errs, code)
	}
	if out, errs, code := run("list", "無い"); out != "" || !strings.Contains(errs, `"無い"`) || code != 1 {
		t.Errorf("list of no such folder: %q, %q, exit %d", out, errs, code)
	}
	if err := os.WriteFile(filepath.Join(dir, "no.db"), []byte("no database, only words that say so"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, errs, code := run("-db", filepath.Join(dir, "no.db"), "list"); out != "" || errs == "" || code != 1 {
		t.Errorf("list of what is no database: %q, %q, exit %d", out, errs, code)
	}
	for _, args := range [][]string{{"list", "a", "b"}, {"lists"}} {
		if out, errs, code := run(args...); out != "" || !strings.Contains(errs, "list [FOLDER]") || code != 2 {
			t.Errorf("%q: %q, %q, exit %d; want the usage", args, out, errs, code)
		}
	}
}
