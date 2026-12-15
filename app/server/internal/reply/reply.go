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
	"strconv"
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

// MaxBoxes is the most boxes one areas reply holds: the CLI letters boxes A to AZ (next/internal/slidefacts, ColName).
const MaxBoxes = 52

// wire holds the members of every kind of reply. Which ones are present tells the kind.
type wire struct {
	Page *int `json:"page"`

	// on a doubt: an answer, with the area or kind it takes, or what a person wrote freely beside it
	ID     *string `json:"id"`
	Answer *string `json:"answer"`
	Area   *int    `json:"area"`
	Kind   *string `json:"kind"`
	Said   *string `json:"said"`

	// on a flow: what a person wrote under it, in Said
	Flow *int `json:"flow"`

	// over a page's areas: the boxes drawn, and what a person wrote of the page, in Said; with no box, whether Said is
	// the screen's own words for everything taken back
	Boxes     *[]box `json:"boxes"`
	Ordered   *bool  `json:"ordered"`
	TakenBack *bool  `json:"takenBack"`
}

type box struct {
	Kind    *string         `json:"kind"`
	At      *[]*float64     `json:"at"`
	Said    *string         `json:"said"`
	Reshape *string         `json:"reshape"` // how the box's text is to be laid out, for the reshape of the area it becomes
	As      *string         `json:"as"`
	To      json.RawMessage `json:"to"`
	ToArea  *struct {
		Kind *string     `json:"kind"`
		Box  *[]*float64 `json:"box"`
	} `json:"toArea"`
}

// Area is an area as it was when a box was linked to it: its kind, and where it is on the page as build's report has
// it (left, top, width, height in page units). Areas cut again are numbered anew, so the number alone doesn't name one.
type Area struct {
	Kind string     `json:"kind"`
	Box  [4]float64 `json:"box"`
}

// The replies as the CLI reads them, members in one order, but for toArea and takenBack, which are the app's own and
// which ForCLI takes out.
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
	}
	onFlow struct {
		Page int    `json:"page"`
		Flow int    `json:"flow"`
		Said string `json:"said"`
	}
	drawn struct {
		Kind    string          `json:"kind"`
		At      [4]float64      `json:"at"`
		Said    string          `json:"said"`
		Reshape string          `json:"reshape,omitempty"`
		As      string          `json:"as,omitempty"`
		To      json.RawMessage `json:"to,omitempty"`
		ToArea  *Area           `json:"toArea,omitempty"`
	}
	overAreas struct {
		Page    int     `json:"page"`
		Boxes   []drawn `json:"boxes"`
		Said    string  `json:"said"`
		Ordered bool    `json:"ordered,omitempty"`
		// TakenBack tells the screen's own words in Said from a person's, whatever they are; nil in a reply from before
		// the screen said so.
		TakenBack *bool `json:"takenBack,omitempty"`
	}
)

// Read reads one reply. It returns the reply as the app keeps it, which ForCLI makes what the CLI reads, and the target it is on: a doubt
// ("p3 doubt loose-9"), a flow ("p3 flow 2"), or a page's areas ("p3 areas"). An answer to a doubt and a note
// beside it are on the same target, as the CLI keeps one of them. Every error is a Refusal: the reply is not one
// the pages write. The CLI takes some of those (onlyReadRefuses in reply_test.go).
func Read(data []byte) (json.RawMessage, string, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var w wire
	if err := dec.Decode(&w); err != nil {
		return nil, "", refuse("a reply is one JSON object of page and id with answer or said, page, flow and said, or page, boxes and said: %v", err)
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
	switch {
	case w.Boxes != nil:
		if w.ID != nil || w.Answer != nil || w.Area != nil || w.Kind != nil || w.Flow != nil {
			return nil, "", refuse("a reply with boxes holds page, boxes, said and ordered only, and takenBack when there is no box")
		}
		r, err := readBoxes(page, *w.Boxes, w.Said, w.Ordered)
		if err != nil {
			return nil, "", err
		}
		if w.TakenBack != nil && len(r.Boxes) > 0 {
			return nil, "", refuse("takenBack goes with no box")
		}
		r.TakenBack = w.TakenBack
		out, target = r, fmt.Sprintf("p%d areas", page)
	case w.TakenBack != nil:
		return nil, "", refuse("takenBack goes with boxes, when there are none")
	case w.Flow != nil:
		if w.ID != nil || w.Answer != nil || w.Area != nil || w.Kind != nil || w.Ordered != nil {
			return nil, "", refuse("a reply on a flow holds page, flow and said only")
		}
		if *w.Flow < 1 {
			return nil, "", refuse("flow is the number of the flow's area, a whole number from 1")
		}
		said := trimmed(w.Said)
		if said == "" {
			return nil, "", refuse("a reply on a flow needs said, what was written under it")
		}
		out, target = onFlow{page, *w.Flow, said}, fmt.Sprintf("p%d flow %d", page, *w.Flow)
	default:
		if w.Ordered != nil {
			return nil, "", refuse("ordered goes with boxes")
		}
		r, err := readDoubt(page, w)
		if err != nil {
			return nil, "", err
		}
		out, target = r, fmt.Sprintf("p%d doubt %s", page, strip(*w.ID))
	}
	b, err := json.Marshal(out)
	if err != nil {
		panic(fmt.Sprintf("reply: a reply read could not be written back: %v", err))
	}
	return b, target, nil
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
			return nil, refuse("a note beside a doubt holds page, id and said only")
		}
		return doubtNote{page, id, said}, nil
	case answer == "" || answer == "?" || answer == "？":
		return nil, refuse("a reply on a doubt needs answer, or said for what was written freely; a doubt left open is not sent")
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

func readBoxes(page int, boxes []box, said *string, ordered *bool) (*overAreas, error) {
	r := &overAreas{Page: page, Said: trimmed(said), Boxes: make([]drawn, len(boxes))}
	if len(boxes) == 0 && r.Said == "" {
		return nil, refuse("a reply over a page's areas needs a box drawn or said written")
	}
	if len(boxes) > MaxBoxes {
		return nil, refuse("a reply holds at most %d boxes", MaxBoxes)
	}
	if ordered != nil && *ordered {
		if len(boxes) < 2 {
			return nil, refuse("ordered needs two boxes or more to read in their order")
		}
		r.Ordered = true
	}
	letters := make(map[string]int, len(boxes))
	for i := range boxes {
		letters[letter(i)] = i
	}
	for i, b := range boxes {
		name := "box " + letter(i)
		if b.Kind == nil || strip(*b.Kind) == "" {
			return nil, refuse("%s needs kind; ? when none was chosen", name)
		}
		d := drawn{Kind: strip(*b.Kind), Said: trimmed(b.Said), Reshape: trimmed(b.Reshape)}
		if b.At == nil || len(*b.At) != 4 {
			return nil, refuse("%s needs at, four numbers: left, top, width, height", name)
		}
		for k, v := range *b.At {
			if v == nil || math.IsNaN(*v) || *v < 0 || *v > 1 {
				return nil, refuse("%s: at is four fractions of the page's picture, each from 0 to 1", name)
			}
			d.At[k] = *v
		}
		if d.At[2] == 0 || d.At[3] == 0 {
			return nil, refuse("%s has no width or no height", name)
		}
		hasAs, hasTo := b.As != nil, len(b.To) > 0 && string(b.To) != "null"
		if hasAs != hasTo {
			return nil, refuse("%s: as and to go together", name)
		}
		if hasAs {
			if *b.As != "on" && *b.As != "refer" {
				return nil, refuse("%s: as is on or refer", name)
			}
			d.As = *b.As
			var to any
			dec := json.NewDecoder(bytes.NewReader(b.To))
			dec.UseNumber()
			if err := dec.Decode(&to); err != nil {
				return nil, refuse("%s: to is another box's letter or an area's number", name)
			}
			switch t := to.(type) {
			case string:
				if k, there := letters[t]; !there || k == i {
					return nil, refuse("%s: to names no other box on this page", name)
				}
				d.To, _ = json.Marshal(t)
			case json.Number:
				n, err := strconv.Atoi(t.String())
				if err != nil || n < 1 {
					return nil, refuse("%s: to is another box's letter or an area's number from 1", name)
				}
				d.To, _ = json.Marshal(n)
			default:
				return nil, refuse("%s: to is another box's letter or an area's number", name)
			}
		}
		if b.ToArea != nil {
			if _, ok := areaNumber(d.To); !ok {
				return nil, refuse("%s: toArea goes with a link to an area's number", name)
			}
			if trimmed(b.ToArea.Kind) == "" || b.ToArea.Box == nil || len(*b.ToArea.Box) != 4 {
				return nil, refuse("%s: toArea holds the area's kind and its box, four numbers: left, top, width, height", name)
			}
			d.ToArea = &Area{Kind: trimmed(b.ToArea.Kind)}
			for k, v := range *b.ToArea.Box {
				if v == nil || k >= 2 && *v < 0 {
					return nil, refuse("%s: toArea's box is left, top, width and height, in page units", name)
				}
				d.ToArea.Box[k] = *v
			}
		}
		r.Boxes[i] = d
	}
	return r, nil
}

// areaNumber reads to as an area's number; false for a box's letter, or no link.
func areaNumber(to json.RawMessage) (int, bool) {
	n, err := strconv.Atoi(string(to))
	return n, err == nil
}

// AreaLink is a box of a page's reply linked to an area.
type AreaLink struct {
	Page int
	Box  string // the box's letter
	Area int    // the area's number when the box was linked
	As   *Area  // the area as it was then; nil in a reply from before the app kept it
}

// ForCLI turns a reply as Read returned it into what the CLI reads: each link to an area is to the number now gives
// for it, and the app's own members are left out. An error from now is returned as it is.
func ForCLI(kept json.RawMessage, now func(AreaLink) (int, error)) (json.RawMessage, error) {
	var r overAreas
	if err := json.Unmarshal(kept, &r); err != nil {
		return nil, fmt.Errorf("read the links of a reply: %w", err)
	}
	if r.Boxes == nil {
		return kept, nil
	}
	r.TakenBack = nil
	for i := range r.Boxes {
		b := &r.Boxes[i]
		linked, ok := areaNumber(b.To)
		if !ok {
			continue
		}
		n, err := now(AreaLink{r.Page, letter(i), linked, b.ToArea})
		if err != nil {
			return nil, err
		}
		b.To, b.ToArea = json.RawMessage(strconv.Itoa(n)), nil
	}
	out, err := json.Marshal(r)
	if err != nil {
		return nil, fmt.Errorf("write a reply for the CLI: %w", err)
	}
	return out, nil
}

// letter is the letter the CLI gives box i of a page, for i below MaxBoxes: A, …, Z, AA, …, AZ.
func letter(i int) string {
	s := ""
	for n := i + 1; n > 0; n = (n - 1) / 26 {
		s = string(rune('A'+(n-1)%26)) + s
	}
	return s
}
