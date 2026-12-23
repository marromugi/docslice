package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marromugi/docslice/app/internal/store"
)

func TestListTellsWhichDocumentsOfAFolderAreReviewed(t *testing.T) {
	ctx, dir := context.Background(), t.TempDir()
	dbPath := filepath.Join(dir, "app.db")
	for _, name := range []string{"a", "b", "c"} {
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
	for i, folder := range []string{"ガイド", "手順"} { // the last added comes first: c, then b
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
	c, b, a := line("reviewed", "ガイド", "c"), line("not reviewed", "手順", "b"), line("not reviewed", "", "a")
	for _, ask := range []struct{ folder, want string }{
		{"", head + c + b + a},
		{"ガイド", head + c},
		{" 手順 ", head + b},
		{"カ\u3099イト\u3099", head + c}, // the same name, its marks written apart
	} {
		var out bytes.Buffer
		if err := list(ctx, dbPath, ask.folder, &out); err != nil || out.String() != ask.want {
			t.Errorf("list %q: %v\n%s\nwant\n%s", ask.folder, err, out.String(), ask.want)
		}
	}
	var out bytes.Buffer
	err = list(ctx, dbPath, "無い", &out)
	if err == nil || !strings.Contains(err.Error(), "ガイド, 手順") || out.Len() > 0 {
		t.Errorf("list of no such folder: %v, printed %q; want an error that names the folders", err, out.String())
	}
}
