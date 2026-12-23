package main

import (
	"fmt"
	"html"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/marromugi/docslice/internal/document"
)

const (
	linkText = `\[((?:[^\[\]]|\[[^\[\]]*\])*)\]`
	linkEnd  = `\(\s*(?:<([^<>\n]*)>|((?:[^()\s]|\([^()]*\))+))(?:\s+(?:"[^"]*"|'[^']*'))?\s*\)`
)

var (
	codeSpanned = regexp.MustCompile("`+[^`\n]+`+")
	escaped     = regexp.MustCompile(`\\[!-/:-@\[-` + "`" + `{-~]`)
	address     = regexp.MustCompile(`<((?:https?://|mailto:)[^\s<>]+|[^\s<>@]+@[^\s<>@]+)>`)
	imageMark   = regexp.MustCompile(`!` + linkText + linkEnd)
	linkMark    = regexp.MustCompile(linkText + linkEnd)
	attribute   = regexp.MustCompile(`(?i)\s(src|href|alt)\s*=\s*(?:"([^"]*)"|'([^']*)')`)
	// around are the tags and marks that go around letters without parting them, and parting those that do.
	around     = regexp.MustCompile(`(?i)</?(?:b|strong|i|em|u|s|del|ins|sub|sup|span|a|font|mark|small|code)(?:\s[^<>]*)?>|\*\*|~~`)
	parting    = regexp.MustCompile(`(?i)</?(?:table|caption|colgroup|col|thead|tbody|tfoot|tr|td|th|br|hr|p|div|section|details|summary|ul|ol|li|dl|dt|dd|figure|figcaption|blockquote|pre|center|img|h[1-6])(?:\s[^<>]*)?/?>`)
	opening    = regexp.MustCompile(`^\s*(?:>\s*)*(?:#{1,6}\s+|[-*+]\s+)?`)
	divider    = regexp.MustCompile(`^\s*\|?\s*:?-+:?\s*(?:\|\s*:?-+:?\s*)*\|?\s*$`)
	ordinal    = regexp.MustCompile(`^\s*(\d+)([.)])(?:(\s+)|\D|$)`)
	defined    = regexp.MustCompile(`^(\s*\[\^[^\]]+\]):`)
	anchor     = regexp.MustCompile(`(?i)<a\s[^<>]*href\s*=\s*(?:"([^"]*)"|'([^']*)')[^<>]*>(.*?)</a>`)
	styleBlock = regexp.MustCompile(`(?is)<style[^<>]*>.*?</style>`)
	anyLink    = regexp.MustCompile(`!?` + linkText + linkEnd)
)

// parted stands where a cell, a line of a cell or another block of the document ends.
const parted = "\x00"

// marked are the signs that say something by themselves, each a word of its own.
const marked = kept + "×✕✖"

// piece is one word of a document, or one thing it names, with the line it is on.
type piece struct {
	text string
	line int
}

// version is what one version of a document is compared by.
type version struct {
	words   []piece
	targets []piece // where its links go, its pictures, and the notes it points to
	signs   []piece // what stands between the words, and the numbers of a list
	marks   []piece // where in the file it says it comes from
	charts  []piece // the lines of its charts
	items   []piece // the numbers of a list, each with the letter after it
	leading []piece // the numbers written before a word as an item's is, but as words, each with the letter after it
}

// literal writes the signs of a text so that none is read as a mark.
func literal(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < unicode.MaxASCII && (unicode.IsPunct(r) || unicode.IsSymbol(r)) {
			fmt.Fprintf(&b, "&#%d;", r)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// lineBreaks are the ends of lines in s: what takes its place keeps every later line where it is.
func lineBreaks(s string) string { return strings.Repeat("\n", strings.Count(s, "\n")) }

// unlessItself is a link, or only its text when that is the web or mail address it goes to.
func unlessItself(link, text, to string) string {
	to = html.UnescapeString(to)
	shown := strings.TrimSpace(html.UnescapeString(around.ReplaceAllString(text, "")))
	bare := strings.TrimPrefix(to, "mailto:")
	if shown == to && strings.Contains(to, "://") || bare != to && (shown == bare || shown == to) {
		return text
	}
	return link
}

// unformed is a text without its links, pictures and tags, with a mark where one of them parts it.
func unformed(text string) string {
	text = linkMark.ReplaceAllString(imageMark.ReplaceAllString(text, " $1 "), "$1")
	text = around.ReplaceAllString(text, "")
	return parting.ReplaceAllStringFunc(text, func(t string) string {
		alt := ""
		for _, m := range attribute.FindAllStringSubmatch(t, -1) {
			if strings.EqualFold(m[1], "alt") {
				alt = m[2] + m[3]
			}
		}
		return parted + alt + parted + lineBreaks(t)
	})
}

// wording is the words of a note written as one, or its signs when it has none, and where its links and pictures go.
func wording(said string) string {
	var v version
	said = document.WithoutNames(said)
	v.read(html.UnescapeString(unformed(said)), 0)
	v.name(said, 0)
	all := v.words
	if len(all) == 0 {
		all = v.signs
	}
	words := ""
	for _, p := range all {
		words += p.text
	}
	slices.SortFunc(v.targets, func(a, b piece) int { return strings.Compare(a.text, b.text) })
	for _, p := range v.targets {
		words += " " + p.text
	}
	return strings.TrimSpace(words)
}

// versionOf reads a document without what gives it its form: headings, lists, tables, and tags.
func versionOf(text string) version {
	var v version
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		if !document.Fence.MatchString(lines[i]) {
			continue
		}
		start := i
		for i++; i < len(lines) && !document.Fence.MatchString(lines[i]); i++ {
		}
		drawn := strings.HasPrefix(strings.TrimSpace(lines[start]), "```mermaid")
		if drawn {
			v.chart(lines[start:i], start)
		}
		for k := start; k <= i && k < len(lines); k++ {
			if drawn || k == start || k == i {
				lines[k] = ""
			} else {
				lines[k] = literal(lines[k])
			}
		}
	}
	text = strings.Join(lines, "\n")
	text = codeSpanned.ReplaceAllStringFunc(text, func(s string) string { return literal(strings.Trim(s, "`")) })
	text = escaped.ReplaceAllStringFunc(text, func(s string) string { return literal(s[1:]) })
	for i, l := range strings.Split(text, "\n") {
		for _, m := range document.From.FindAllStringSubmatch(l, -1) {
			for _, mark := range document.Split(m[2]) {
				if m[1] != "from" {
					mark = m[1] + ": " + mark
				}
				v.marks = append(v.marks, piece{mark, i + 1})
			}
		}
	}
	text = document.Comment.ReplaceAllStringFunc(text, lineBreaks)
	text = styleBlock.ReplaceAllStringFunc(text, lineBreaks)
	text = address.ReplaceAllString(text, "$1")
	text = anchor.ReplaceAllStringFunc(text, func(s string) string {
		m := anchor.FindStringSubmatch(s)
		return unlessItself(s, m[3], m[1]+m[2])
	})
	text = anyLink.ReplaceAllStringFunc(text, func(s string) string {
		if s[0] == '!' {
			return s
		}
		m := linkMark.FindStringSubmatch(s)
		return unlessItself(s, m[1], m[2]+m[3])
	})
	notes := document.ReadNotes(text).Said
	for i, l := range strings.Split(text, "\n") {
		v.name(document.WithoutNames(l), i+1)
		for _, m := range document.NoteMark.FindAllStringSubmatch(defined.ReplaceAllString(l, ""), -1) {
			said, ok := notes[m[1]]
			if !ok {
				said = m[1]
			}
			v.targets = append(v.targets, piece{"注釈: " + wording(said), i + 1})
		}
	}
	text = unformed(document.WithoutNames(text))
	for i, l := range strings.Split(text, "\n") {
		if divider.MatchString(l) {
			continue
		}
		l = opening.ReplaceAllString(l, "")
		cells := strings.Split(strings.ReplaceAll(l, "|", parted), parted)
		for j, s := range cells {
			if m := ordinal.FindStringSubmatch(s); m != nil {
				after := strings.TrimLeft(s, " \t")[len(m[1]+m[2]):]
				var next version
				next.read(html.UnescapeString(after+parted+strings.Join(cells[j+1:], parted)), 0)
				key := m[1] + parted
				if len(next.words) > 0 {
					first, _ := utf8.DecodeRuneInString(next.words[0].text)
					key += string(first)
				}
				if j == 0 && m[3] != "" && !strings.Contains(l, "|") {
					v.signs = append(v.signs, piece{m[1] + m[2], i + 1})
					v.items = append(v.items, piece{key, i + 1})
					s = after
				} else {
					v.leading = append(v.leading, piece{key, i + 1})
				}
			}
			v.read(html.UnescapeString(s), i+1)
		}
	}
	return v
}

// chart reads the lines of a chart, its fence the first, at being how many lines are above it.
func (v *version) chart(lines []string, at int) {
	for i, l := range lines[1:] {
		if l = strings.Join(strings.Fields(l), " "); l != "" {
			v.charts = append(v.charts, piece{l, at + i + 2})
		}
	}
	text := document.WithoutNames(strings.Join(lines, "\n") + "\n```")
	for _, p := range passagesOf(barred(around.ReplaceAllString(text, ""))) {
		v.read(html.UnescapeString(p.text), at+p.line)
	}
}

// name takes down where the links and pictures of a line go.
func (v *version) name(l string, line int) {
	for _, m := range imageMark.FindAllStringSubmatch(l, -1) {
		v.targets = append(v.targets, piece{html.UnescapeString(m[2] + m[3]), line})
	}
	l = imageMark.ReplaceAllString(l, "$1")
	for _, m := range linkMark.FindAllStringSubmatch(l, -1) {
		v.targets = append(v.targets, piece{html.UnescapeString(m[2] + m[3]), line})
	}
	for _, m := range attribute.FindAllStringSubmatch(l, -1) {
		if !strings.EqualFold(m[1], "alt") {
			v.targets = append(v.targets, piece{html.UnescapeString(m[2] + m[3]), line})
		}
	}
}

// read parts a text into its words and the signs between them. A sign within a number is part of it, and so is the
// minus before one.
func (v *version) read(text string, line int) {
	in := []rune(text)
	digit := func(i int) bool { return i >= 0 && i < len(in) && unicode.IsDigit(in[i]) }
	letter := func(i int) bool {
		return i >= 0 && (unicode.IsLetter(in[i]) || unicode.IsNumber(in[i]) || unicode.IsMark(in[i]))
	}
	word := ""
	end := func() {
		if word != "" {
			v.words = append(v.words, piece{word, line})
		}
		word = ""
	}
	for i, r := range in {
		switch {
		case letter(i),
			digit(i-1) && digit(i+1) && strings.ContainsRune(".,:/-−", r),
			!letter(i-1) && digit(i+1) && strings.ContainsRune("-−", r):
			word += string(r)
		case strings.ContainsRune(marked, r):
			end()
			v.words = append(v.words, piece{string(r), line})
		default:
			end()
			if (unicode.IsPunct(r) || unicode.IsSymbol(r)) && !strings.ContainsRune("*`\\", r) {
				v.signs = append(v.signs, piece{string(r), line})
			}
		}
	}
	end()
}

// tally is how often two versions of a document hold each piece.
type tally struct {
	before, after           []piece
	countBefore, countAfter map[string]int
}

func tallied(before, after []piece) tally {
	count := func(all []piece) map[string]int {
		n := map[string]int{}
		for _, p := range all {
			n[p.text]++
		}
		return n
	}
	return tally{before, after, count(before), count(after)}
}

// numbered counts a number written before a word as there still when it is now an item's, before the same
// letter: the word itself may be parted another way.
func (t tally) numbered(leading, items tally) {
	taken(t.countAfter, leading.countBefore, leading.countAfter, items.countBefore, items.countAfter)
	taken(t.countBefore, leading.countAfter, leading.countBefore, items.countAfter, items.countBefore)
}

// taken adds to the words of there the numbers that are words here and items there.
func taken(there, leadingHere, leadingThere, itemsHere, itemsThere map[string]int) {
	for key := range leadingHere {
		n, _, _ := strings.Cut(key, parted)
		there[n] += max(0, min(leadingHere[key]-leadingThere[key], itemsThere[key]-itemsHere[key]))
	}
}

// rejoin counts a word that the other version writes as several, one after the other, as those.
func (t tally) rejoin() {
	asRuns(t.after, t.countAfter, t.before, t.countBefore)
	asRuns(t.before, t.countBefore, t.after, t.countAfter)
}

// asRuns takes the words that count holds more of than others does, and counts each as the run of words of other it is
// made of.
func asRuns(words []piece, count map[string]int, other []piece, others map[string]int) {
	var b strings.Builder
	starts := map[int]int{} // which word of other starts at each byte of them all written as one
	for i, p := range other {
		starts[b.Len()] = i
		b.WriteString(p.text)
	}
	starts[b.Len()] = len(other)
	all := b.String()
	seen := map[string]bool{}
	for _, w := range words {
		if seen[w.text] {
			continue
		}
		seen[w.text] = true
		var runs [][]piece
		if count[w.text] > others[w.text] {
			runs = runsOf(w.text, all, starts, other)
		}
		for len(runs) > 0 && count[w.text] > others[w.text] {
			best, most := runs[0], -1
			for _, run := range runs { // the one that accounts for the most words missing here
				n := 0
				for _, p := range run {
					if others[p.text] > count[p.text] {
						n++
					}
				}
				if n > most {
					best, most = run, n
				}
			}
			count[w.text]--
			for _, p := range best {
				count[p.text]++
			}
		}
	}
}

// runsOf finds where a word is written as two or more, one after the other, each way of parting it once. Two numbers
// do not make one.
func runsOf(word, all string, starts map[int]int, other []piece) [][]piece {
	var out [][]piece
	seen := map[string]bool{}
	for at := 0; ; {
		i := strings.Index(all[at:], word)
		if i < 0 {
			return out
		}
		from, begins := starts[at+i]
		to, ends := starts[at+i+len(word)]
		_, size := utf8.DecodeRuneInString(all[at+i:])
		at += i + size
		if !begins || !ends || to-from < 2 {
			continue
		}
		run, key, numbers := other[from:to], "", false
		for k, p := range run {
			if k > 0 {
				last, _ := utf8.DecodeLastRuneInString(run[k-1].text)
				first, _ := utf8.DecodeRuneInString(p.text)
				numbers = numbers || unicode.IsDigit(last) && unicode.IsDigit(first)
			}
			key += p.text + parted
		}
		if !numbers && !seen[key] {
			seen[key] = true
			out = append(out, run)
		}
	}
}

// fewer lists what the second version holds less often or not at all, added what only it holds, and more what it holds
// more often.
func (t tally) fewer() []string {
	return t.told(t.before, "前", func(text string) bool { return t.countAfter[text] < t.countBefore[text] })
}

func (t tally) added() []string {
	return t.told(t.after, "後", func(text string) bool { return t.countBefore[text] == 0 && t.countAfter[text] > 0 })
}

func (t tally) more() []string {
	return t.told(t.after, "後", func(text string) bool {
		return t.countBefore[text] > 0 && t.countAfter[text] > t.countBefore[text]
	})
}

// told lists the pieces wanted with their numbers and lines; those of the same numbers and lines, one after the other,
// together.
func (t tally) told(all []piece, side string, wanted func(string) bool) []string {
	var order []string
	lines := map[string][]string{}
	for _, p := range all {
		if !wanted(p.text) {
			continue
		}
		at := fmt.Sprint(p.line)
		if lines[p.text] == nil {
			order = append(order, p.text)
		}
		if n := len(lines[p.text]); n == 0 || lines[p.text][n-1] != at {
			lines[p.text] = append(lines[p.text], at)
		}
	}
	var out []string
	last := ""
	for _, text := range order {
		where := fmt.Sprintf(" 前に %d、後に %d（%sの %s 行目）", t.countBefore[text], t.countAfter[text], side, strings.Join(lines[text], "、"))
		if n := len(out); where == last {
			out[n-1] = strings.TrimSuffix(out[n-1], where) + "「" + text + "」" + where
		} else {
			out = append(out, "「"+text+"」"+where)
		}
		last = where
	}
	return out
}

const uncompared = `
比べていないこと:
- 言葉がどの見出しや項目のものになったか。
- 同じ言葉が、ある所で消えて別の所で増えたこと（数が同じになる）。
`

// compare tells what the second version of a document lost of the first and what is new in it, and whether there is no
// such word, link, picture or note.
func compare(before, after string) (said string, same bool) {
	a, b := versionOf(before), versionOf(after)
	words, targets := tallied(a.words, b.words), tallied(a.targets, b.targets)
	signs, marks, charts := tallied(a.signs, b.signs), tallied(a.marks, b.marks), tallied(a.charts, b.charts)
	words.numbered(tallied(a.leading, b.leading), tallied(a.items, b.items))
	words.rejoin()
	var out strings.Builder
	section := func(title string, list []string) {
		fmt.Fprintf(&out, "## %s: %d\n", title, len(list))
		for _, l := range list {
			out.WriteString("- " + l + "\n")
		}
	}
	lost, added := words.fewer(), words.added()
	gone, put := targets.fewer(), targets.added()
	n := len(lost) + len(added) + len(gone) + len(put)
	if n == 0 {
		out.WriteString("# 合格: 言葉、リンクの行き先、絵、注釈の印に、減ったものも新しいものも無い\n")
	} else {
		fmt.Fprintf(&out, "# 不合格: 確かめる所 %d\n", n)
		section("前より減ったか、無くなった言葉", lost)
		section("前に無かった言葉", added)
		section("前より減ったか、無くなった、リンクの行き先、絵、注釈の印", gone)
		section("前に無かった、リンクの行き先、絵、注釈の印", put)
	}
	out.WriteString("\n# 知らせ（合否に入らない。見直す材料）\n")
	section("前より増えた言葉（見出しにも書いた時など）", words.more())
	section("前より増えた、リンクの行き先、絵、注釈の印", targets.more())
	section("前より減ったか、無くなった、記号と箇条書きの番号", signs.fewer())
	section("前より増えたか、前に無かった、記号と箇条書きの番号", slices.Concat(signs.more(), signs.added()))
	section("前にあって、後に無い図の行（線のつながりもここで見る）", charts.fewer())
	section("後にだけある図の行", charts.added())
	section("前にあって、後に無い出どころ", marks.fewer())
	section("後にだけある出どころ", marks.added())
	out.WriteString(uncompared)
	return out.String(), n == 0
}

func compareFiles(before, after string) {
	said, same := compare(string(must(os.ReadFile(before))), string(must(os.ReadFile(after))))
	fmt.Print(said)
	if !same {
		os.Exit(1)
	}
}
