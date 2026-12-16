// Package reply reads one reply a person wrote on the detail screen, as an element of the list that
// `docslice answer FILE WORK --from` reads (next/internal/steps/answer.go, TakeReplies), and refuses one that list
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

// The answers that take one more value: "into" an area, and "kind" a kind (next/internal/kinds).
const (
	into    = "into"
	setKind = "kind"
)

// MaxBoxes is the most boxes one reply holds: the CLI letters boxes A to AZ (next/internal/slidefacts, ColName).
const MaxBoxes = 52

// wire holds the members of every kind of reply. One with an id is on a doubt, any other is words on a page.
type wire struct {
	Page *int `json:"page"`

	// on a doubt: an answer, with the area or kind it takes, or what a person wrote freely beside it
	ID     *string `json:"id"`
	Answer *string `json:"answer"`
	Area   *int    `json:"area"`
	Kind   *string `json:"kind"`
	Said   *string `json:"said"`
	What   *string `json:"what"` // the doubt as the person read it, with Said: the doubt may be closed when it is taken

	// on a page: what a person wrote of all of it, in Said, and the boxes drawn on it with what was written of each
	Boxes *[]struct {
		At   *[]*float64 `json:"at"`
		Said *string     `json:"said"`
	} `json:"boxes"`
}

// The replies as the CLI reads them, members in one order.
type (
	doubtAnswer struct {
		Page   int     `json:"page"`
		ID     string  `json:"id"`
		Answer string  `json:"answer"`
		Area   *int    `json:"area,omitempty"`
		Kind   *string `json:"kind,omitempty"`
	}
	doubtNote struct {
		Page int    `json:"page"`
		ID   string `json:"id"`
		Said string `json:"said"`
		What string `json:"what,omitempty"`
	}
	place struct {
		At   [4]float64 `json:"at"`
		Said string     `json:"said"`
	}
	pageWords struct {
		Page  int     `json:"page"`
		Said  string  `json:"said"`
		Boxes []place `json:"boxes"`
	}
)

// Read reads one reply. It returns the reply as the CLI reads it, and the target it is on: a doubt ("p3 doubt loose-9")
// or a page ("p3 words"). An answer to a doubt and a note beside it are on the same target, as the CLI keeps one of
// them. Boxes with nothing written yet are a reply for the draft, which Wordless keeps from being sent. Every error is
// a Refusal.
func Read(data []byte) (json.RawMessage, string, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var w wire
	if err := dec.Decode(&w); err != nil {
		return nil, "", refuse("a reply is one JSON object of page and id with answer or said, or page, said and boxes: %v", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, "", refuse("a reply is one JSON object, with nothing after it")
	}
	if w.Page == nil || *w.Page < 1 {
		return nil, "", refuse("page is a whole number from 1")
	}
	page := *w.Page
	var out any
	var target string
	var err error
	if w.ID != nil {
		if w.Boxes != nil {
			return nil, "", refuse("a reply on a doubt holds no boxes")
		}
		out, err = readDoubt(page, w)
		target = fmt.Sprintf("p%d doubt %s", page, strip(*w.ID))
	} else {
		out, err = readWords(page, w)
		target = fmt.Sprintf("p%d words", page)
	}
	if err != nil {
		return nil, "", err
	}
	b, err := json.Marshal(out)
	if err != nil {
		panic(fmt.Sprintf("reply: a reply read could not be written back: %v", err))
	}
	return b, target, nil
}

// Wordless returns the page of a reply, as Read returned it, that has boxes and nothing written; 0 for any other.
func Wordless(kept json.RawMessage) (int, error) {
	var r struct {
		pageWords
		ID string `json:"id"`
	}
	if err := json.Unmarshal(kept, &r); err != nil {
		return 0, fmt.Errorf("read a reply kept: %w", err)
	}
	if r.ID != "" || r.Said != "" || slices.ContainsFunc(r.Boxes, func(b place) bool { return b.Said != "" }) {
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

func readDoubt(page int, w wire) (any, error) {
	id := trimmed(w.ID)
	if id == "" {
		return nil, refuse("a reply on a doubt needs id, the doubt's id")
	}
	answer, said := trimmed(w.Answer), trimmed(w.Said)
	switch {
	case answer != "" && said != "":
		return nil, refuse("a reply on a doubt holds answer or said, not both")
	case said != "":
		if w.Answer != nil || w.Area != nil || w.Kind != nil {
			return nil, refuse("a note beside a doubt holds page, id, said and what only")
		}
		return doubtNote{page, id, said, trimmed(w.What)}, nil
	case answer == "" || answer == "?" || answer == "？":
		return nil, refuse("a reply on a doubt needs answer, or said for what was written freely; a doubt left open is not sent")
	}
	if w.What != nil {
		return nil, refuse("what goes with said, what was written freely beside the doubt")
	}
	r := doubtAnswer{Page: page, ID: id, Answer: answer}
	if w.Said != nil {
		return nil, refuse("a reply on a doubt holds answer or said, not both")
	}
	if w.Area != nil {
		if answer != into || *w.Area < 1 {
			return nil, refuse("area goes with the answer into, and is an area's number from 1")
		}
		r.Area = w.Area
	}
	if w.Kind != nil {
		kind := trimmed(w.Kind)
		if answer != setKind || kind == "" {
			return nil, refuse("kind goes with the answer kind, and names a kind")
		}
		r.Kind = &kind
	}
	return r, nil
}

func readWords(page int, w wire) (any, error) {
	if w.Answer != nil || w.Area != nil || w.Kind != nil || w.What != nil {
		return nil, refuse("words on a page are page, said and boxes; an answer needs id, the doubt's id")
	}
	r := pageWords{Page: page, Said: trimmed(w.Said), Boxes: []place{}}
	if w.Boxes != nil {
		if len(*w.Boxes) > MaxBoxes {
			return nil, refuse("a reply holds at most %d boxes", MaxBoxes)
		}
		for i, b := range *w.Boxes {
			if b.At == nil || len(*b.At) != 4 {
				return nil, refuse("box %d needs at, four numbers: left, top, width, height", i+1)
			}
			one := place{Said: trimmed(b.Said)}
			for k, v := range *b.At {
				if v == nil || math.IsNaN(*v) || *v < 0 || *v > 1 {
					return nil, refuse("box %d: at is four fractions of the page's picture, each from 0 to 1", i+1)
				}
				one.At[k] = *v
			}
			if one.At[2] == 0 || one.At[3] == 0 {
				return nil, refuse("box %d has no width or no height", i+1)
			}
			r.Boxes = append(r.Boxes, one)
		}
	}
	if r.Said == "" && len(r.Boxes) == 0 {
		return nil, refuse("a reply on a page needs said, what was written of it, or a box drawn")
	}
	return r, nil
}
