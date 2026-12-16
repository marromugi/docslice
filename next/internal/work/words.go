package work

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// The files of a page's folder that a person's words on the page make.
const (
	WordsFile = "words.json"
	CheckFile = "check.json"    // what check last found of page.md
	DraftFile = "page.draft.md" // page.md as the agent wrote it again, until check takes it
)

// Place is a box a person drew, with what they wrote of what is in it.
type Place struct {
	Letter string     `json:"letter"`
	Box    [4]float64 `json:"box"`   // left, top, width and height, in page units
	Range  string     `json:"range"` // what crop, look and find take for it
	Said   string     `json:"said"`  // "" when nothing was written of the box itself

	Picture string `json:"picture"` // what is in the box, cut out of the page at its edges
}

// Passage is lines of page.md a person chose, with what they wrote of them.
type Passage struct {
	From int    `json:"from"` // from 1, as page.md was when they chose them
	To   int    `json:"to"`
	Text string `json:"text"` // the lines
	Said string `json:"said"`
}

// Words is what a person wrote of a built page, for the agent to follow in page.md.
type Words struct {
	N        int       `json:"n"`
	Said     string    `json:"said"` // of the whole page; "" when only lines or boxes have words
	Lines    []Passage `json:"lines"`
	Boxes    []Place   `json:"boxes"`
	Picture  string    `json:"picture,omitempty"` // the page with the boxes drawn on it
	Followed bool      `json:"followed"`
}

// PageWords returns every word kept of a page, in the order they came.
func PageWords(out string) ([]Words, error) {
	path := filepath.Join(out, WordsFile)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var kept []Words
	if err := json.Unmarshal(data, &kept); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return kept, nil
}

// KeepWords writes a page's words. A page.md with no mark is given one, so the agent's change of it is known from what
// build wrote.
func KeepWords(out string, words []Words) error {
	if err := writeWords(out, words); err != nil {
		return err
	}
	mark := filepath.Join(out, PageMarkFile)
	if _, err := os.Stat(mark); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	text, err := os.ReadFile(filepath.Join(out, PageFile))
	if err != nil {
		return err
	}
	return os.WriteFile(mark, []byte(PageMark(string(text))+"\n"), 0o644)
}

func writeWords(out string, words []Words) error {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(words); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, WordsFile), b.Bytes(), 0o644)
}

// WordsLeft returns the number of the last of a page's words not followed yet, 0 when every one is.
func WordsLeft(out string) (int, error) {
	kept, err := PageWords(out)
	last := 0
	for _, w := range kept {
		if !w.Followed {
			last = max(last, w.N)
		}
	}
	return last, err
}

// startOver is for a page.md build has written again: it holds nothing of what the words asked, and what check found
// was of another page.md.
func startOver(out string) error {
	for _, name := range []string{CheckFile, DraftFile} {
		if err := os.Remove(filepath.Join(out, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	kept, err := PageWords(out)
	if err != nil || kept == nil {
		return err
	}
	for i := range kept {
		kept[i].Followed = false
	}
	return writeWords(out, kept)
}
