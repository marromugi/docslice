// Package document reads what docslice writes: Markdown with its footnotes, and the marks that say where in the file
// each part comes from.
package document

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	noteSaid = regexp.MustCompile(`^ {0,3}\[\^([^\]\s]+)\]:[ \t]*`)
	// NoteMark is a footnote where it is pointed from.
	NoteMark  = regexp.MustCompile(`\[\^([^\]\s]+)\]`)
	Fence     = regexp.MustCompile("^ {0,3}(?:```|~~~)")
	htmlStart = regexp.MustCompile(`(?i)^ {0,3}</?(?:table|thead|tbody|tr|td|th|div|p|ul|ol|li|dl|dt|dd|section|details|summary|figure|figcaption|blockquote|h[1-6])\b`)
)

// Notes is a document's footnotes as a viewer of Markdown takes them: what is left once they are taken out, with each
// mark drawn as its number; the notes under their names, in the order of their first marks; and the names that do not
// meet, a mark without a note, a note without a mark, and a mark where none is read: code, and a chart outside the
// quotes of a name, where it breaks the chart. A mark in HTML is drawn as its number like any other; a note is not said
// there.
type Notes struct {
	Body                 string
	Names                []string
	Said                 map[string]string
	At                   map[string]int // the line each note begins on
	Missing, Idle, Stray []string
}

func ReadNotes(text string) Notes {
	n := Notes{Said: map[string]string{}, At: map[string]int{}}
	var body []string
	code, drawn, html, name := false, false, false, ""
	var raw []bool
	chart := map[int]bool{} // the lines of the body a chart is written on
	for i, l := range strings.Split(text, "\n") {
		blank := strings.TrimSpace(l) == ""
		m := noteSaid.FindStringSubmatch(l)
		switch {
		case Fence.MatchString(l):
			code, name = !code, ""
			drawn = code && strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(l), "`~")) == "mermaid"
		case code:
			chart[len(body)] = drawn && !strings.HasPrefix(strings.TrimSpace(l), "%%")
		case blank:
			html = false
		case html:
		case htmlStart.MatchString(l):
			html, name = true, ""
		case m != nil:
			name = m[1]
			n.Said[name], n.At[name] = strings.TrimPrefix(l, m[0]), i+1
			body, raw = append(body, ""), append(raw, false) // every other line stays where it is
			continue
		case name != "" && (strings.HasPrefix(l, "    ") || !strings.HasSuffix(n.Said[name], "\n")):
			n.Said[name] += "\n" + strings.TrimSpace(l)
			body, raw = append(body, ""), append(raw, false)
			continue
		default:
			name = ""
		}
		if blank && name != "" {
			n.Said[name] += "\n"
		}
		body, raw = append(body, l), append(raw, code || Fence.MatchString(l))
	}
	seen := map[string]int{}
	for i, l := range body {
		if raw[i] && !chart[i] {
			for _, m := range NoteMark.FindAllStringSubmatch(l, -1) {
				n.Stray = append(n.Stray, m[0])
			}
			continue
		}
		seek := 0
		body[i] = NoteMark.ReplaceAllStringFunc(l, func(mark string) string {
			at := seek + strings.Index(l[seek:], mark)
			seek = at + len(mark)
			if chart[i] && strings.Count(l[:at], `"`)%2 == 0 {
				n.Stray = append(n.Stray, mark)
				return mark
			}
			name := NoteMark.FindStringSubmatch(mark)[1]
			if _, ok := n.Said[name]; !ok {
				n.Missing = append(n.Missing, mark)
				return mark
			}
			if seen[name] == 0 {
				n.Names = append(n.Names, name)
				seen[name] = len(n.Names)
			}
			return fmt.Sprintf("<sup>[%d]</sup>", seen[name])
		})
	}
	for _, l := range strings.Split(text, "\n") {
		if m := noteSaid.FindStringSubmatch(l); m != nil && seen[m[1]] == 0 {
			if _, ok := n.Said[m[1]]; ok {
				n.Idle = append(n.Idle, "[^"+m[1]+"]")
			}
		}
	}
	n.Body = strings.Join(body, "\n")
	return n
}

// Shown is the document with its notes at the end, for a reader of Markdown that knows no footnotes.
func (n Notes) Shown() string {
	if len(n.Names) == 0 {
		return n.Body
	}
	out := n.Body + "\n\n---\n"
	for i, name := range n.Names {
		out += fmt.Sprintf("\n%d. %s\n", i+1, strings.ReplaceAll(strings.TrimSpace(n.Said[name]), "\n", "\n   "))
	}
	return out
}

// WithoutNames takes the names of footnotes out of a document, each line staying where it is.
func WithoutNames(text string) string {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		lines[i] = NoteMark.ReplaceAllString(noteSaid.ReplaceAllString(l, ""), "")
	}
	return strings.Join(lines, "\n")
}
