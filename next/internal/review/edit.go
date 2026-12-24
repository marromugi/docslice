package review

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// ErrEmpty is a document a person would leave with nothing in it.
var ErrEmpty = errors.New("文書が空")

// Text reads a page's document whole, footnotes and all, and its Mark.
func Text(doc string) (text, mark string, err error) {
	data, err := os.ReadFile(doc)
	if err != nil {
		return "", "", err
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n"), markOf(data), nil
}

// Edit puts text a person wrote in place of a page's document. mark is the Mark of the one they had before them: when
// it was rewritten since, nothing is written. The version before is kept in work/before-edit.md, the lines they wrote
// are recorded for Typed, and comments and questions move with their lines.
func Edit(doc, mark, text string) error {
	before, is, err := Text(doc)
	if err != nil {
		return err
	}
	if is != mark {
		return ErrRewritten
	}
	if text = strings.ReplaceAll(text, "\r\n", "\n"); strings.TrimSpace(text) == "" {
		return ErrEmpty
	}
	if text = strings.TrimRight(text, "\n") + "\n"; text == before {
		return nil
	}
	old, now := strings.Split(before, "\n"), strings.Split(text, "\n")
	comments, asked := []Comment{}, []Question{}
	typed, err := Typed(doc)
	if err := errors.Join(err, read(beside(doc, "comments"), &comments), read(beside(doc, "questions"), &asked)); err != nil {
		return err
	}
	at := moved(old, now)
	for i := range comments {
		comments[i].From, comments[i].To = at(comments[i].From, comments[i].To)
	}
	for i := range asked {
		asked[i].From, asked[i].To = at(asked[i].From, asked[i].To)
	}
	for _, l := range now {
		if l = strings.TrimSpace(l); l != "" && !slices.ContainsFunc(old, func(o string) bool { return strings.TrimSpace(o) == l }) && !slices.Contains(typed, l) {
			typed = append(typed, l)
		}
	}
	kept := filepath.Join(filepath.Dir(doc), "work", "before-edit.md")
	if err := os.MkdirAll(filepath.Dir(kept), 0o755); err != nil {
		return err
	}
	if err := errors.Join(put(kept, []byte(before)), keep(beside(doc, "typed"), typed), put(doc, []byte(text))); err != nil {
		return err
	}
	if len(comments) > 0 {
		err = keep(beside(doc, "comments"), comments)
	}
	if len(asked) > 0 {
		err = errors.Join(err, keep(beside(doc, "questions"), asked))
	}
	return err
}

// Typed are the lines a person wrote into a page's document by hand.
func Typed(doc string) ([]string, error) {
	lines := []string{}
	return lines, read(beside(doc, "typed"), &lines)
}

// moved tells where lines from to to of old lie in now, taking what differs as one stretch. Lines inside it stay within
// it; 0, the whole document, stays 0.
func moved(old, now []string) func(from, to int) (int, int) {
	top := 0
	for top < len(old) && top < len(now) && old[top] == now[top] {
		top++
	}
	end := 0
	for end < len(old)-top && end < len(now)-top && old[len(old)-1-end] == now[len(now)-1-end] {
		end++
	}
	one := func(n int) int {
		switch {
		case n <= top:
			return n
		case n > len(old)-end:
			return n + len(now) - len(old)
		}
		return max(1, min(n, len(now)-end))
	}
	return func(from, to int) (int, int) {
		from, to = one(from), one(to)
		return from, max(from, to)
	}
}
