package main

import (
	"fmt"
	"html"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/marromugi/docslice/internal/document"
)

var (
	// inline are the marks that go around letters without parting them.
	inline = regexp.MustCompile(`(?i)</?(?:b|strong|i|em|u|s|del|ins|sub|sup|span|a|font|mark|small|code)(?:\s[^<>]*)?>|\*\*|~~`)
	// target is where a picture or a link of a document goes.
	target = regexp.MustCompile(`\]\(\s*<?([^)\s>]+)[^)]*\)|(?:src|href)="([^"]+)"|<(https?://[^\s>]+)>`)
)

// piece is one word of a document, or one thing it names, with the line it is on.
type piece struct {
	text string
	line int
}

// tally is how often two versions of a document hold each piece.
type tally struct {
	before, after           []piece
	countBefore, countAfter map[string]int
	lost, gained            map[string]int // how many fewer and how many more the second holds
}

func tallied(before, after []piece) tally {
	t := tally{before, after, counted(before), counted(after), map[string]int{}, map[string]int{}}
	for text, n := range t.countBefore {
		t.lost[text] = max(0, n-t.countAfter[text])
	}
	for text, n := range t.countAfter {
		t.gained[text] = max(0, n-t.countBefore[text])
	}
	return t
}

func counted(all []piece) map[string]int {
	n := map[string]int{}
	for _, p := range all {
		n[p.text]++
	}
	return n
}

// rejoin takes off what is only parted another way: a word of one version that is words of the other, one after the
// other.
func (t tally) rejoin() {
	joined(t.gained, t.before, t.lost)
	joined(t.lost, t.after, t.gained)
}

func joined(whole map[string]int, all []piece, parts map[string]int) {
	for i := range all {
		said := ""
		for j := i; j < len(all) && parts[all[j].text] > 0; j++ {
			said += all[j].text
			if j == i || whole[said] == 0 {
				continue
			}
			need := counted(all[i : j+1])
			enough := true
			for text, n := range need {
				enough = enough && parts[text] >= n
			}
			if enough {
				whole[said]--
				for text, n := range need {
					parts[text] -= n
				}
				break
			}
		}
	}
}

// fewer lists what the second version has lost, new what only it holds, and more what it holds more often. Pieces of
// the same lines and numbers are told of together.
func (t tally) fewer() []string {
	return t.told(t.before, "前", func(text string) bool { return t.lost[text] > 0 })
}

func (t tally) new() []string {
	return t.told(t.after, "後", func(text string) bool { return t.gained[text] > 0 && t.countBefore[text] == 0 })
}

func (t tally) more() []string {
	return t.told(t.after, "後", func(text string) bool { return t.gained[text] > 0 && t.countBefore[text] > 0 })
}

func (t tally) told(all []piece, side string, wanted func(string) bool) []string {
	var order []string
	lines := map[string][]string{}
	for _, p := range all {
		if !wanted(p.text) {
			continue
		}
		if lines[p.text] == nil {
			order = append(order, p.text)
		}
		if at := fmt.Sprint(p.line); !slices.Contains(lines[p.text], at) {
			lines[p.text] = append(lines[p.text], at)
		}
	}
	var out []string
	said, last := "", ""
	for _, text := range order {
		where := fmt.Sprintf(" 前に %d、後に %d（%sの %s 行目）", t.countBefore[text], t.countAfter[text], side, strings.Join(lines[text], "、"))
		if where != last && said != "" {
			out = append(out, said+last)
			said = ""
		}
		said, last = said+"「"+text+"」", where
	}
	if said != "" {
		out = append(out, said+last)
	}
	return out
}

// version is what one version of a document is compared by.
type version struct {
	words, targets, signs, marks []piece
}

// versionOf reads a document as its reader sees it: which marks put the words in a table, a list or a heading is left out.
func versionOf(text string) version {
	var v version
	text = strings.ReplaceAll(text, "\r\n", "\n")
	for i, l := range strings.Split(text, "\n") {
		for _, m := range document.From.FindAllStringSubmatch(l, -1) {
			for _, mark := range document.Split(m[2]) {
				v.marks = append(v.marks, piece{mark, i + 1})
			}
		}
	}
	text = document.Comment.ReplaceAllStringFunc(text, func(s string) string { return strings.Repeat("\n", strings.Count(s, "\n")) })
	text = document.WithoutNames(text)
	for i, l := range strings.Split(text, "\n") {
		for _, m := range target.FindAllStringSubmatch(l, -1) {
			v.targets = append(v.targets, piece{html.UnescapeString(m[1] + m[2] + m[3]), i + 1})
		}
	}
	text = inline.ReplaceAllString(link.ReplaceAllString(text, "$1"), "")
	for i, l := range strings.Split(text, "\n") {
		for _, r := range html.UnescapeString(tag.ReplaceAllString(l, " ")) {
			if r > unicode.MaxASCII && !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsSpace(r) && !strings.ContainsRune(kept, r) {
				v.signs = append(v.signs, piece{string(r), i + 1})
			}
		}
	}
	for _, p := range passagesOf(barred(text)) {
		l := plainLine(p.text, false)
		from := 0
		for k := 1; k <= len(l.runes); k++ {
			if l.cut[k] {
				v.words = append(v.words, piece{string(l.runes[from:k]), p.line})
				from = k
			}
		}
	}
	return v
}

// compare tells what the second version of a document lost of the first and what is new in it, and whether nothing is.
func compare(before, after string) (said string, same bool) {
	a, b := versionOf(before), versionOf(after)
	words, targets, signs, marks := tallied(a.words, b.words), tallied(a.targets, b.targets), tallied(a.signs, b.signs), tallied(a.marks, b.marks)
	words.rejoin()
	var out strings.Builder
	section := func(title string, list []string) {
		fmt.Fprintf(&out, "## %s: %d\n", title, len(list))
		for _, l := range list {
			out.WriteString("- " + l + "\n")
		}
	}
	lost, added := words.fewer(), words.new()
	gone, put := targets.fewer(), targets.new()
	n := len(lost) + len(added) + len(gone) + len(put)
	if n == 0 {
		out.WriteString("# 合格: 前の言葉も、絵とリンクの行き先も、全部残っていて、新しいものは無い\n")
	} else {
		fmt.Fprintf(&out, "# 不合格: 確かめる所 %d\n", n)
		section("前より減ったか、無くなった言葉", lost)
		section("前に無かった言葉", added)
		section("前より減ったか、無くなった、絵とリンクの行き先", gone)
		section("前に無かった、絵とリンクの行き先", put)
	}
	out.WriteString("\n# 知らせ（合否に入らない。見直す材料）\n")
	section("前より増えた言葉（見出しにも書いた時など）", words.more())
	section("前より増えた、絵とリンクの行き先", targets.more())
	section("前より減ったか、無くなった記号（、→※ など）", signs.fewer())
	section("前より増えたか、前に無かった記号", append(signs.more(), signs.new()...))
	section("前にあって、後に無い出どころ", marks.fewer())
	section("後にだけある出どころ", marks.new())
	out.WriteString("\n言葉がどの見出しや項目のものになったかは、比べていない。絵で確かめる。\n")
	return out.String(), n == 0
}

func compareFiles(before, after string) {
	said, same := compare(string(must(os.ReadFile(before))), string(must(os.ReadFile(after))))
	fmt.Print(said)
	if !same {
		os.Exit(1)
	}
}
