// Package paging finds where a document's paragraphs were drawn: it looks for each paragraph's text among the words
// on the pages its drawer drew.
package paging

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pytext"
)

// Paragraph is one paragraph of the document, in document order.
type Paragraph struct {
	Text string
	// Float marks a paragraph drawn apart from the flow of body and tables: in a textbox, header, footer or footnote.
	// Flow paragraphs are looked for after the flow paragraph found before them first; floating ones anywhere.
	Float bool
}

// Found is where one paragraph was drawn.
type Found struct {
	Parts  []Part // one for each page it was found on, in page order; none when it was not found
	Hits   int    // characters found
	Length int    // characters looked for: the text folded by NFKC, without white space and leaders
}

// Ratio is the share of the paragraph's characters that were found; 0 for a paragraph with none to look for.
func (f Found) Ratio() float64 {
	if f.Length == 0 {
		return 0
	}
	return float64(f.Hits) / float64(f.Length)
}

// Part is the piece of a paragraph drawn on one page.
type Part struct {
	Page  int       // index into the pages given
	Words []int     // indexes into that page's words, ascending
	Box   model.Box // the words' boxes together
	// Start and End are the bytes of Paragraph.Text drawn on this page. The parts of a paragraph cover its text with
	// no gap: a character not found goes with the page of the character found before it. A character NFKC makes two
	// of, such as ﬁ, drawn across a page break goes with the later page, and leaves the earlier part no text.
	Start, End int
	Hits       int // characters found on this page
}

const (
	anchorLen  = 8  // characters a candidate start must match
	gap        = 40 // drawn characters skipped at most between two characters of the paragraph
	candidates = 30 // candidate starts tried for each anchor, nearest first
	flowShare  = 0.8
	backCost   = 50 // how much further a flow paragraph's candidate counts when it lies before the flow found so far
)

// drawn is one character of the drawn text, in reading order across all pages.
type drawn struct {
	r          rune
	page, word int
}

// Find looks for each paragraph among the words drawn on the pages, each page's words in reading order. Boxes are in
// whatever units the words are given in. Each paragraph is found once: a paragraph drawn on every page, such as a
// header's, is looked for on each page by calling Find with that page alone.
func Find(paragraphs []Paragraph, pages [][]model.BoxText) []Found {
	var chars []drawn
	for p, words := range pages {
		for w, word := range words {
			for _, r := range fold(word.Text) {
				chars = append(chars, drawn{r, p, w})
			}
		}
	}
	text := make([]rune, len(chars))
	at := map[rune][]int{}
	for i, c := range chars {
		text[i] = c.r
		at[c.r] = append(at[c.r], i)
	}
	out := make([]Found, len(paragraphs))
	cursor := 0
	for n, para := range paragraphs {
		d, from := clusters(para.Text)
		out[n].Length = len(d)
		if len(d) == 0 {
			continue
		}
		best, bestHits, bestSkips := []int(nil), 0, 0
		k := min(anchorLen, len(d))
	offsets:
		for _, o := range []int{0, len(d) / 2, len(d) - k} {
			for _, start := range anchors(text, at, d, o, cursor, para.Float) {
				hits, first, end := walk(text, d, start)
				if first < 0 {
					continue
				}
				n, skips := count(hits), end-first-count(hits)
				if n > bestHits || n == bestHits && skips < bestSkips {
					best, bestHits, bestSkips = hits, n, skips
				}
				if n == len(d) && skips == 0 {
					break offsets
				}
			}
		}
		if best == nil {
			continue
		}
		out[n].Hits = bestHits
		out[n].Parts = parts(best, from, len(para.Text), chars, pages)
		if !para.Float && float64(bestHits) >= flowShare*float64(len(d)) {
			cursor = last(best) + 1
		}
	}
	return out
}

// fold is the text as it is compared: NFKC, without white space and leaders.
func fold(s string) []rune {
	var out []rune
	for _, r := range pytext.NFKC(s) {
		if !unicode.IsSpace(r) && !leader(r) {
			out = append(out, r)
		}
	}
	return out
}

func leader(r rune) bool { return strings.ContainsRune(".…‥·・-_", r) }

// clusters folds the text as fold does, and gives for each folded character the byte in s it comes from. A character
// is folded together with the marks after it and with what NFKC joins it to, such as a half-width kana's sound mark.
func clusters(s string) (folded []rune, from []int) {
	for start := 0; start < len(s); {
		_, size := utf8.DecodeRuneInString(s[start:])
		end := start + size
		for end < len(s) {
			r, size := utf8.DecodeRuneInString(s[end:])
			next := pytext.NFKC(string(r))
			mark, _ := utf8.DecodeRuneInString(next)
			if !unicode.Is(unicode.M, mark) && pytext.NFKC(s[start:end+size]) == pytext.NFKC(s[start:end])+next {
				break
			}
			end += size
		}
		for _, r := range fold(s[start:end]) {
			folded = append(folded, r)
			from = append(from, start)
		}
		start = end
	}
	return folded, from
}

// anchors returns where in the drawn text the paragraph may start, found by its characters from offset on, nearest
// the cursor first. A start found past the paragraph's head is set back to leave room for what is drawn differently
// before it.
func anchors(text []rune, at map[rune][]int, d []rune, offset, cursor int, float bool) []int {
	k := min(anchorLen, len(d)-offset)
	var all []int
	for _, i := range at[d[offset]] {
		if i+k > len(text) || !equal(text[i:i+k], d[offset:offset+k]) {
			continue
		}
		start := i
		if offset > 0 {
			start = max(0, i-offset-gap/4)
		}
		all = append(all, start)
	}
	dist := func(i int) int {
		switch {
		case i >= cursor:
			return i - cursor
		case float:
			return cursor - i
		default:
			return (cursor - i) * backCost
		}
	}
	sort.SliceStable(all, func(a, b int) bool { return dist(all[a]) < dist(all[b]) })
	return all[:min(len(all), candidates)]
}

func equal(a, b []rune) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// walk follows the paragraph's characters through the drawn text from start. It returns, for each character, where
// it was found, or -1; where the first was found, or -1; and where the walk ended.
func walk(text, d []rune, start int) (hits []int, first, end int) {
	hits = make([]int, len(d))
	j, first := start, -1
	for i, r := range d {
		hits[i] = -1
		for k := j; k < len(text) && k-j < gap; k++ { // drawn after characters the paragraph does not have
			if text[k] == r {
				hits[i], j = k, k+1
				if first < 0 {
					first = k
				}
				break
			}
		}
	}
	return hits, first, j
}

func count(hits []int) int {
	n := 0
	for _, h := range hits {
		if h >= 0 {
			n++
		}
	}
	return n
}

func last(hits []int) int {
	for i := len(hits) - 1; i >= 0; i-- {
		if hits[i] >= 0 {
			return hits[i]
		}
	}
	return -1
}

// parts splits a found paragraph by page. A part's text starts at the first character found on its page.
func parts(hits, from []int, size int, chars []drawn, pages [][]model.BoxText) []Part {
	var out []Part
	for i, h := range hits {
		if h < 0 {
			continue
		}
		c := chars[h]
		if len(out) == 0 || out[len(out)-1].Page != c.page {
			if len(out) > 0 {
				out[len(out)-1].End = from[i]
			}
			out = append(out, Part{Page: c.page, Start: from[i]})
		}
		p := &out[len(out)-1]
		p.Hits++
		if len(p.Words) == 0 || p.Words[len(p.Words)-1] != c.word {
			p.Words = append(p.Words, c.word)
		}
	}
	out[0].Start = 0
	out[len(out)-1].End = size
	for i := range out {
		sort.Ints(out[i].Words)
		out[i].Words = unique(out[i].Words)
		boxes := make([]model.Box, len(out[i].Words))
		for k, w := range out[i].Words {
			boxes[k] = pages[out[i].Page][w].Box
		}
		out[i].Box = model.Union(boxes)
	}
	return out
}

func unique(s []int) []int {
	out := s[:0]
	for i, v := range s {
		if i == 0 || v != s[i-1] {
			out = append(out, v)
		}
	}
	return out
}
