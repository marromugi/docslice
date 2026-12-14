package read

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pytext"
)

// docxMargin is a paragraph of a header or footer, as it is looked for on a page: its fields are worked out anew for
// each page, so only what stands round them is known.
type docxMargin struct {
	foot     bool
	lettered bool           // it has text of its own beyond the page number
	drawn    *regexp.Regexp // its first group is the paragraph, its second the page number; wordEnd is where a word ends
}

func (m docxMargin) same(o docxMargin) bool {
	return m.foot == o.foot && m.drawn.String() == o.drawn.String()
}

// counted is how a page's number, or how many there are, may be drawn.
const counted = `[\p{N}ivxlcdmIVXLCDM]{1,8}`

// formula is a field that works out a number from the page's, as {={PAGE}-1} where a cover has none.
var formula = regexp.MustCompile(`(?i)^\s*=.*\bPAGE\b`)

// wordEnd stands between the words a page draws.
const wordEnd = "\x00"

// marginOf returns what to look for, and false for a paragraph that draws no text.
func marginOf(p *docxPara, foot bool) (docxMargin, bool) {
	text, at := p.text(), 0
	m := docxMargin{foot: foot}
	var want strings.Builder
	literal := func(s string) {
		s = pytext.Squash(s)
		m.lettered = m.lettered || strings.ContainsFunc(s, unicode.IsLetter)
		for _, r := range s {
			want.WriteString(regexp.QuoteMeta(string(r)) + wordEnd + "?")
		}
	}
	numbered := false
	for _, f := range p.fields {
		if f.start < at { // inside the field before it
			continue
		}
		literal(text[at:f.start])
		name := strings.ToUpper(strings.TrimSpace(f.code))
		if end := strings.IndexFunc(name, func(r rune) bool { return !unicode.IsLetter(r) }); end >= 0 {
			name = name[:end]
		}
		switch {
		case !numbered && (name == "PAGE" || formula.MatchString(f.code)):
			want.WriteString("(" + counted + ")" + wordEnd + "?")
			numbered = true
		case strings.Contains(name, "PAGE"):
			want.WriteString(counted + wordEnd + "?")
		default:
			want.WriteString(".{0,60}")
		}
		at = f.end
	}
	literal(text[at:])
	if want.Len() == 0 || !numbered && !m.lettered {
		return m, false
	}
	pattern := "(" + want.String() + ")"
	if !m.lettered { // a number alone is whole words, not the start of 「2024年」
		pattern = "(?:^|" + wordEnd + ")" + pattern + "(?:" + wordEnd + "|$)"
	}
	m.drawn = regexp.MustCompile(pattern)
	return m, true
}

// in looks for the paragraph among the words at the indexes free, and returns those that draw it, and those that draw
// its page number.
func (m docxMargin) in(words []model.BoxText, free []int) (whole, number []int) {
	var text strings.Builder
	var from []int // the word each byte comes from
	for _, w := range free {
		s := pytext.Squash(words[w].Text) + wordEnd
		text.WriteString(s)
		for range len(s) {
			from = append(from, w)
		}
	}
	at := m.drawn.FindStringSubmatchIndex(text.String())
	if at == nil {
		return nil, nil
	}
	span := func(a, b int) (out []int) {
		for _, w := range from[a:b] {
			if len(out) == 0 || out[len(out)-1] != w {
				out = append(out, w)
			}
		}
		return out
	}
	if len(at) > 4 && at[4] >= 0 {
		number = span(at[4], at[5])
	}
	return span(at[2], at[3]), number
}
