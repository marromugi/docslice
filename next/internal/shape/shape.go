// Package shape writes an area's texts in the form an agent gave them. The form is Markdown that holds every text of
// the area once, whole, and nothing beside them but marks; what is written is the form's marks around the area's own
// texts, so no character and no white space of a text is the agent's.
package shape

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/marromugi/docslice/internal/pytext"
)

// NotKept is a form that does not hold the area's texts as they are.
type NotKept struct{ Why string }

func (n NotKept) Error() string { return n.Why }

func notKept(format string, a ...any) error { return NotKept{fmt.Sprintf(format, a...)} }

// The marks a form may add inside a line: strong emphasis, and a line break.
var inner = []string{"**", "<br>"}

const lineBreak = "<br>"

var (
	lead    = regexp.MustCompile(`^(?:#{1,6}[ \t]+|>[ \t]?|[-*+][ \t]+|[0-9]+[.)][ \t]+)`) // a heading, a quote, a list item
	rule    = regexp.MustCompile(`^\|[ \t:|-]+$`)                                          // the line under a table's first row
	picture = regexp.MustCompile(`^!\[[^\]]*\]\(`)
)

// The headings a form may write are below the ones an outline gives the document.
const shallowest = 3

// breaks are the white space that ends a line.
const breaks = "\n\v\f\r\u0085\u2028\u2029"

// tries bounds how many readings of one line or cell are tried: texts that begin alike can be read in many ways.
const tries = 20000

func isSpace(r rune) bool { return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f) }

// text is one of the area's texts, and whether the form has written it.
type text struct {
	runes   []rune
	written bool
}

type writer struct {
	texts  []*text // as the area has them
	longer []*text // the longer first: a line that is one text is read as that text, not as shorter ones side by side
	tried  int
	broken bool // a reading failed at a line break the form writes inside a text that has none
}

// Write returns the form with each of the texts written in it as the text itself is. It returns NotKept when the
// form adds words, changes or leaves out a text, writes one twice or in part, or holds a picture.
func Write(form string, texts []string) (string, error) {
	w := &writer{}
	for _, t := range texts {
		if s := pytext.Strip(t); s != "" {
			w.texts = append(w.texts, &text{runes: []rune(s)})
		}
	}
	w.longer = append(w.longer, w.texts...)
	sort.SliceStable(w.longer, func(i, j int) bool { return len(w.longer[i].runes) > len(w.longer[j].runes) })
	var out []string
	rows := 0 // of the table the line before belongs to
	for _, line := range strings.Split(strings.ReplaceAll(form, "\r\n", "\n"), "\n") {
		line = strings.Map(func(r rune) rune { // a line of the form stays one line of what is written
			if strings.ContainsRune(breaks, r) {
				return ' '
			}
			return r
		}, line)
		indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
		rest := strings.TrimRightFunc(line[len(indent):], isSpace)
		if !strings.HasPrefix(rest, "|") {
			rows = 0
		}
		switch {
		case rest == "":
			out = append(out, "")
		case picture.MatchString(rest):
			return "", notKept("a picture is written in it; the area's picture is placed before it")
		case strings.HasPrefix(rest, "|"):
			if rows++; rows == 2 && rule.MatchString(rest) {
				out = append(out, indent+rest)
				continue
			}
			cells := cellsOf(rest)
			for i, c := range cells {
				written, err := w.unit([]rune(c), true)
				if err != nil {
					return "", err
				}
				cells[i] = written
			}
			out = append(out, indent+"| "+strings.Join(cells, " | ")+" |")
		default:
			written, err := w.line(rest)
			if err != nil {
				return "", err
			}
			out = append(out, indent+written)
		}
	}
	var left []string
	for _, t := range w.texts {
		if !t.written {
			left = append(left, string(t.runes))
		}
	}
	if len(left) > 0 {
		shown := make([]string, 0, 3)
		for _, t := range left[:min(3, len(left))] {
			shown = append(shown, fmt.Sprintf("%q", pytext.First(t, 30)))
		}
		return "", notKept("%d of the area's texts are left out: %s", len(left), strings.Join(shown, ", "))
	}
	return strings.Trim(strings.Join(out, "\n"), "\n"), nil
}

// cellsOf splits a table's row at its bars; a bar after a backslash is the cell's own.
func cellsOf(row string) []string {
	var cells []string
	var cell strings.Builder
	runes := []rune(row)
	for i := 1; i < len(runes); i++ { // the first bar opens the row
		switch {
		case runes[i] == '\\' && i+1 < len(runes) && runes[i+1] == '|':
			cell.WriteString(`\|`)
			i++
		case runes[i] == '|':
			cells = append(cells, cell.String())
			cell.Reset()
		default:
			cell.WriteRune(runes[i])
		}
	}
	if s := cell.String(); pytext.Strip(s) != "" { // a row its last bar does not close
		cells = append(cells, s)
	}
	return cells
}

// line writes a line that is no row of a table: the marks it leads with, then its texts. A text that begins as a
// mark does ("1. ", "- ") is read as the text first.
func (w *writer) line(rest string) (string, error) {
	numbered := false
	for at := 0; ; {
		written, err := w.unit([]rune(rest[at:]), false)
		if err == nil {
			return rest[:at] + written, nil
		}
		m := lead.FindString(rest[at:])
		switch {
		case m == "":
			return "", err // of the line without its marks
		case m[0] == '#' && strings.Count(m, "#") < shallowest:
			return "", notKept("a heading above %s is written: %q", strings.Repeat("#", shallowest), shown([]rune(rest)))
		case m[0] >= '0' && m[0] <= '9':
			if numbered || len(strings.TrimRight(m, " \t")) > 4 { // one number of a list, not figures
				return "", err
			}
			numbered = true
		}
		at += len(m)
	}
}

// unit writes what stands in one line or one cell: whole texts not yet written, each once, with marks and white space
// around them.
func (w *writer) unit(said []rune, cell bool) (string, error) {
	w.tried, w.broken = 0, false
	if out, ok := w.read(said, 0, cell, false); ok {
		return strings.TrimFunc(out, isSpace), nil
	}
	switch {
	case w.tried > tries:
		return "", notKept("its texts can be read in too many ways: %q", shown(said))
	case w.broken:
		return "", notKept("a line break (%s) is written inside a text where the file has none: %q", lineBreak, shown(said))
	}
	for _, t := range w.texts {
		if !t.written && startOf(said, t.runes, cell) {
			return "", notKept("a paragraph is cut short: %q is all of %q that is written", shown(said), pytext.First(string(t.runes), 30))
		}
	}
	for _, t := range w.texts {
		if _, _, ok := take(said, skip(said, 0, t.runes[0]), t.runes, cell, new(reading)); ok && t.written {
			return "", notKept("text is written twice: %q", pytext.First(string(t.runes), 30))
		}
	}
	return "", notKept("text that is not the area's as it is: %q", shown(said))
}

func shown(said []rune) string { return pytext.First(pytext.Strip(string(said)), 30) }

// read writes said from i on as texts not yet written, and marks them written when all of it is read.
func (w *writer) read(said []rune, i int, cell, strong bool) (string, bool) {
	for k, t := range w.longer {
		if t.written || same(w.longer[:k], t) {
			continue
		}
		if w.tried++; w.tried > tries {
			return "", false
		}
		from := skip(said, i, t.runes[0])
		state := reading{strong: strong != (strings.Count(string(said[i:from]), "**")%2 == 1)}
		j, written, ok := take(said, from, t.runes, cell, &state)
		w.broken = w.broken || state.broken
		if !ok {
			continue
		}
		t.written = true
		if rest, ok := w.read(said, j, cell, state.strong); ok {
			return string(said[i:from]) + written + rest, true
		}
		t.written = false
	}
	if skip(said, i, 0) == len(said) { // after the texts: one that is a mark's characters is read as the text
		return string(said[i:]), true
	}
	return "", false
}

// reading is what reading a text keeps: whether strong emphasis is open, and whether it met a line break the form
// writes inside the text where the text has none.
type reading struct{ strong, broken bool }

// same reports whether a text not yet written, equal to t, stands before it: trying t again would read the same.
func same(before []*text, t *text) bool {
	for _, o := range before {
		if !o.written && string(o.runes) == string(t.runes) {
			return true
		}
	}
	return false
}

// mark returns the mark said has at i, "" for none.
func mark(said []rune, i int) string {
	for _, m := range inner {
		if strings.HasPrefix(string(said[i:min(len(said), i+len(m))]), m) {
			return m
		}
	}
	return ""
}

// skip returns where the marks and white space from i end; they end before a character that is next, which a text
// begins with. next 0 is no character.
func skip(said []rune, i int, next rune) int {
	for i < len(said) && said[i] != next {
		switch m := mark(said, i); {
		case m != "":
			i += len(m)
		case isSpace(said[i]):
			i++
		default:
			return i
		}
	}
	return i
}

// take reads one text from said at i and returns where it ends and the text as it is written: every character of
// the text and its own white space, a break in it as the mark of one, with the strong emphasis said has inside it.
// A character of the text is read before a mark that begins with it. The text's white space stays outside the
// emphasis.
func take(said []rune, i int, t []rune, cell bool, state *reading) (int, string, bool) {
	var out strings.Builder
	for k := 0; k < len(t); {
		space := k
		for isSpace(t[k]) { // a text ends with no white space
			k++
		}
		own := strings.ReplaceAll(string(t[space:k]), "\r\n", "\n")
		breaksOff := strings.ContainsAny(own, breaks)
		for _, b := range breaks {
			own = strings.ReplaceAll(own, string(b), lineBreak)
		}
		gap := skip(said, i, t[k])
		var closing, opening strings.Builder
		for j := i; j < gap; {
			m := mark(said, j)
			if m == "" {
				j++
				continue
			}
			j += len(m)
			switch {
			case m == lineBreak:
				if !breaksOff {
					state.broken = true
					return 0, "", false
				}
			case state.strong:
				state.strong = false
				closing.WriteString(m)
			default:
				state.strong = true
				opening.WriteString(m)
			}
		}
		out.WriteString(closing.String() + own + opening.String())
		i = gap
		switch {
		case cell && t[k] == '|' && i+1 < len(said) && said[i] == '\\' && said[i+1] == '|':
			out.WriteString(`\|`)
			i += 2
		case i < len(said) && said[i] == t[k] && !(cell && t[k] == '|'):
			out.WriteRune(t[k])
			i++
		default:
			return 0, "", false
		}
		k++
	}
	return i, out.String(), true
}

// startOf reports whether said is the start of the text and no more of it.
func startOf(said, t []rune, cell bool) bool {
	i, k := skip(said, 0, t[0]), 0
	for k < len(t) {
		if isSpace(t[k]) {
			k++
			continue
		}
		i = skip(said, i, t[k])
		if i == len(said) {
			return k > 0
		}
		if cell && t[k] == '|' && said[i] == '\\' {
			i++
		}
		if i == len(said) || said[i] != t[k] {
			return false
		}
		i, k = i+1, k+1
	}
	return false
}
