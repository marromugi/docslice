// Package reply reads one reply a person wrote on the detail screen, as an element of the list that
// `docslice words FILE WORK --from` reads, and refuses one that list
// would not take.
package reply

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"strings"
	"unicode"
)

// A Refusal says, for people, why a reply is not one the pages write.
type Refusal struct{ Why string }

func (r Refusal) Error() string { return r.Why }

func refuse(format string, a ...any) error { return Refusal{fmt.Sprintf(format, a...)} }

// MaxBoxes is the most boxes one reply holds: the CLI letters boxes A to AZ (next/internal/slidefacts, ColName).
const MaxBoxes = 52

// MaxLines is the most pieces of page.md one reply writes of.
const MaxLines = 52

// wire is a reply as it comes: words on a page, on lines of its page.md, and on boxes drawn on its picture.
type wire struct {
	Page  *int    `json:"page"`
	Said  *string `json:"said"` // of the whole page
	Lines *[]struct {
		From *int    `json:"from"`
		To   *int    `json:"to"`
		Text *string `json:"text"`
		Said *string `json:"said"`
	} `json:"lines"`
	Boxes *[]struct {
		At   *[]*float64 `json:"at"`
		Said *string     `json:"said"`
	} `json:"boxes"`
}

// The reply as the CLI reads it, members in one order.
type (
	lines struct {
		From int    `json:"from"` // counted from 1
		To   int    `json:"to"`   // included
		Text string `json:"text"` // the lines as the person read them, joined by \n
		Said string `json:"said"`
	}
	place struct {
		At   [4]float64 `json:"at"`
		Said string     `json:"said"`
	}
	pageWords struct {
		Page  int     `json:"page"`
		Said  string  `json:"said"`
		Lines []lines `json:"lines"`
		Boxes []place `json:"boxes"`
	}
)

// Read reads one reply. It returns the reply as the CLI reads it, and the target it is on, its page ("p3 words"). Boxes
// with nothing written yet are a reply for the draft, which Wordless keeps from being sent. Every error is a Refusal.
func Read(data []byte) (json.RawMessage, string, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var w wire
	if err := dec.Decode(&w); err != nil {
		return nil, "", refuse("a reply is one JSON object of page, said, lines and boxes: %v", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, "", refuse("a reply is one JSON object, with nothing after it")
	}
	if w.Page == nil || *w.Page < 1 {
		return nil, "", refuse("page is a whole number from 1")
	}
	out, err := readWords(*w.Page, w)
	if err != nil {
		return nil, "", err
	}
	b, err := json.Marshal(out)
	if err != nil {
		panic(fmt.Sprintf("reply: a reply read could not be written back: %v", err))
	}
	return b, fmt.Sprintf("p%d words", out.Page), nil
}

// Wordless returns the page of a reply, as Read returned it, that has boxes and nothing written; 0 for any other.
func Wordless(kept json.RawMessage) (int, error) {
	var r pageWords
	if err := json.Unmarshal(kept, &r); err != nil {
		return 0, fmt.Errorf("read a reply kept: %w", err)
	}
	if r.Said != "" || len(r.Lines) > 0 || slices.ContainsFunc(r.Boxes, func(b place) bool { return b.Said != "" }) {
		return 0, nil
	}
	return r.Page, nil
}

func trimmed(s *string) string {
	if s == nil {
		return ""
	}
	return strip(*s)
}

// strip trims s as the CLI does (next/internal/pytext, Strip): Unicode white space and U+001C to U+001F.
func strip(s string) string {
	return strings.TrimFunc(s, func(r rune) bool { return unicode.IsSpace(r) || r >= 0x1c && r <= 0x1f })
}

func readWords(page int, w wire) (pageWords, error) {
	r := pageWords{Page: page, Said: trimmed(w.Said), Lines: []lines{}, Boxes: []place{}}
	if w.Lines != nil {
		if len(*w.Lines) > MaxLines {
			return r, refuse("a reply writes of at most %d pieces of page.md", MaxLines)
		}
		for i, l := range *w.Lines {
			if l.From == nil || l.To == nil || *l.From < 1 || *l.To < *l.From {
				return r, refuse("lines %d needs from and to, the first and last line of page.md, counted from 1", i+1)
			}
			if l.Text == nil || *l.Text == "" {
				return r, refuse("lines %d needs text, the lines of page.md as they were", i+1)
			}
			one := lines{*l.From, *l.To, *l.Text, trimmed(l.Said)}
			if one.Said == "" {
				return r, refuse("lines %d needs said, what was written of them", i+1)
			}
			r.Lines = append(r.Lines, one)
		}
	}
	if w.Boxes != nil {
		if len(*w.Boxes) > MaxBoxes {
			return r, refuse("a reply holds at most %d boxes", MaxBoxes)
		}
		for i, b := range *w.Boxes {
			if b.At == nil || len(*b.At) != 4 {
				return r, refuse("box %d needs at, four numbers: left, top, width, height", i+1)
			}
			one := place{Said: trimmed(b.Said)}
			for k, v := range *b.At {
				if v == nil || math.IsNaN(*v) || *v < 0 || *v > 1 {
					return r, refuse("box %d: at is four fractions of the page's picture, each from 0 to 1", i+1)
				}
				one.At[k] = *v
			}
			if one.At[2] == 0 || one.At[3] == 0 {
				return r, refuse("box %d has no width or no height", i+1)
			}
			r.Boxes = append(r.Boxes, one)
		}
	}
	if r.Said == "" && len(r.Lines) == 0 && len(r.Boxes) == 0 {
		return r, refuse("a reply on a page needs said, what was written of it, or lines of page.md, or a box drawn")
	}
	return r, nil
}
