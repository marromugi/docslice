package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marromugi/docslice/app/internal/store"
	"github.com/marromugi/docslice/internal/review"
)

type noTidies = Tidies

type tidiesOf struct {
	noTidies
	all []store.Tidy
}

func (t tidiesOf) Tidies(context.Context) ([]store.Tidy, error) { return t.all, nil }

func TestAPersonEditsAPage(t *testing.T) {
	_, work := withWork(t)
	docs := documents{docs: []store.Document{{ID: 7, Work: string(work)}}}
	joined, fails := 0, false
	h := func(all ...store.Tidy) http.Handler {
		return New(Config{Host: host, Token: token, Documents: docs, Tidies: tidiesOf{all: all}, Screen: screen, CLI: func(_ context.Context, args ...string) (string, int, error) {
			if strings.Join(args, " ") != "join "+string(work) {
				t.Errorf("ran docslice %q", args)
			}
			joined++
			if fails {
				return "", 0, errors.New("comments wait")
			}
			return "", 0, nil
		}})
	}
	const at = "/api/documents/7/pages/1/text"
	var was pageWords
	if ask(t, h(), "GET", at, "", &was); !strings.Contains(was.Text, "[^1]: 窓口へ") {
		t.Fatalf("read %q, want its footnotes with it", was.Text)
	}
	save := func(h http.Handler, mark, text string) (int, bool, string) {
		said, _ := json.Marshal(pageWords{mark, text})
		var got struct {
			View  review.View
			Stale bool
		}
		return ask(t, h, "PUT", at, string(said), &got), got.Stale, got.View.Mark
	}
	now := strings.Replace(was.Text, "申込書を出す", "申込書を郵送する", 1)
	for name, c := range map[string]struct {
		h          http.Handler
		mark, text string
		want       int
	}{
		"rewritten since": {h(), "old", now, http.StatusConflict},
		"nothing in it":   {h(), was.Mark, " \n", http.StatusBadRequest},
		"being tidied":    {h(store.Tidy{State: store.TidyWriting, Documents: docs.docs}), was.Mark, now, http.StatusConflict},
		"being changed":   {h(store.Tidy{State: store.TidyRedoing, Documents: docs.docs}), was.Mark, now, http.StatusConflict},
	} {
		if code, _, _ := save(c.h, c.mark, c.text); code != c.want {
			t.Errorf("%s: status %d, want %d", name, code, c.want)
		}
	}
	if text, _, _ := review.Text(work.Document(1)); text != was.Text {
		t.Fatalf("a refused edit wrote %q", text)
	}
	code, stale, mark := save(h(store.Tidy{State: store.TidyReview, Documents: docs.docs}), was.Mark, now)
	if text, _, _ := review.Text(work.Document(1)); code != http.StatusOK || stale || joined != 0 || text != now {
		t.Errorf("status %d, stale %t, joined %d, text %q", code, stale, joined, text)
	}
	if kept, _ := os.ReadFile(filepath.Join(work.Dir(1), "work", "before-edit.md")); string(kept) != was.Text {
		t.Errorf("kept %q", kept)
	}
	if err := os.WriteFile(work.Whole(), []byte("whole"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, stale, mark = save(h(), mark, was.Text); stale || joined != 1 {
		t.Errorf("stale %t, joined %d", stale, joined)
	}
	fails = true
	if code, stale, _ = save(h(), mark, now); code != http.StatusOK || !stale {
		t.Errorf("not joined: status %d, stale %t", code, stale)
	}
}
