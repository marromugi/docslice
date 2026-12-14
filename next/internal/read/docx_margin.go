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
	lettered bool // it has text of its own beyond the page number
	drawn    *regexp.Regexp
}

func (m docxMargin) same(o docxMargin) bool {
	return m.foot == o.foot && m.drawn.String() == o.drawn.String()
}

// counted is how a page's number, or how many there are, may be drawn.
const counted = `[\p{N}ivxlcdmIVXLCDM]{1,8}`

// marginOf returns what to look for, and false for a paragraph that draws no text.
func marginOf(p *docxPara, foot bool) (docxMargin, bool) {
	text, at := p.text(), 0
	m := docxMargin{foot: foot}
	var want strings.Builder
	literal := func(s string) {
		s = pytext.Squash(s)
		m.lettered = m.lettered || strings.ContainsFunc(s, unicode.IsLetter)
		want.WriteString(regexp.QuoteMeta(s))
	}
	numbered := false
	for _, f := range p.fields {
		if f.start < at { // inside the field before it
			continue
		}
		literal(text[at:f.start])
		code := strings.ToUpper(strings.TrimSpace(f.code))
		switch {
		case !numbered && (code == "PAGE" || strings.HasPrefix(code, "PAGE ")):
			want.WriteString("(" + counted + ")")
			numbered = true
		case strings.Contains(code, "PAGE"):
			want.WriteString(counted)
		default:
			want.WriteString(".{0,60}")
		}
		at = f.end
	}
	literal(text[at:])
	if want.Len() == 0 || !numbered && !m.lettered {
		return m, false
	}
	m.drawn = regexp.MustCompile(want.String())
	return m, true
}

// in looks for the paragraph among the words at the indexes free, and returns those that draw it, and those that draw
// its page number.
func (m docxMargin) in(words []model.BoxText, free []int) (whole, number []int) {
	var text strings.Builder
	var from []int // the word each byte comes from
	for _, w := range free {
		s := pytext.Squash(words[w].Text)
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
	if len(at) > 2 && at[2] >= 0 {
		number = span(at[2], at[3])
	}
	return span(at[0], at[1]), number
}
