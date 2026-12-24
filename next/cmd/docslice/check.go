package main

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/marromugi/docslice/internal/document"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/review"
)

var (
	source   = regexp.MustCompile(`^p(\d+)(?:s(\d+)|\s+(\S+)|([A-Z]{1,3}\d+))?$`) // p2, p2s12, p2 B2:H9, p2B2
	image    = regexp.MustCompile(`!\[([^\]]*)\]\([^)]*\)`)
	mermaid  = regexp.MustCompile("(?s)```mermaid\n(.*?)```")
	shown    = regexp.MustCompile(`"[^"]*"|\|[^|]*\||\[[^\]]*\]|\{[^}]*\}|\([^)]*\)`)
	arrow    = regexp.MustCompile(`\s*(?:<?(?:--+|==+|-\.+-?)[>ox]?)\s*`)
	noEdge   = regexp.MustCompile(`^(?:flowchart|graph|subgraph|end|direction|classDef|class|style|linkStyle|%%)`)
	keptText = regexp.MustCompile(`"([^"]*)"|\|([^|]*)\||\[([^\]]*)\]|\{([^}]*)\}`)
)

type place struct{ where, text string }

// edges returns the pairs of numbered boxes a chart joins.
func edges(chart string) map[[2]string]bool {
	out := map[[2]string]bool{}
	for _, line := range strings.Split(chart, "\n") {
		line = strings.TrimSpace(line)
		if noEdge.MatchString(line) {
			continue
		}
		parts := arrow.Split(shown.ReplaceAllString(line, " "), -1)
		for i := 0; i+1 < len(parts); i++ {
			for _, a := range document.NodeID.FindAllString(parts[i], -1) {
				for _, b := range document.NodeID.FindAllString(parts[i+1], -1) {
					out[[2]string{a, b}] = true
				}
			}
		}
	}
	return out
}

// book is the file a document is held against.
type book struct {
	count int
	page  func(int) *model.Page
}

// place finds what a mark names: a page, a range of it, or a shape.
func (b book) place(mark string) (v *view, shape int, err error) {
	s := source.FindStringSubmatch(mark)
	if s == nil {
		return nil, 0, fmt.Errorf("読めない書き方: %s", mark)
	}
	n, _ := strconv.Atoi(s[1])
	if n < 1 || n > b.count {
		return nil, 0, fmt.Errorf("無いページ: %s", mark)
	}
	v = newView(b.page(n))
	if s[2] != "" {
		shape, _ = strconv.Atoi(s[2])
		if shape < 1 || shape > len(v.shapes) {
			return nil, 0, fmt.Errorf("無い図形: %s", mark)
		}
	}
	if s[4] != "" {
		if _, _, ok := v.cell(mark); !ok {
			return nil, 0, fmt.Errorf("文字のあるセルでない: %s", mark)
		}
		s[3] = s[4]
	}
	if s[3] != "" {
		if err := v.narrow(s[3]); err != nil {
			return nil, 0, fmt.Errorf("読めない範囲: %s", mark)
		}
	}
	return v, shape, nil
}

// words are the texts a mark names.
func (b book) words(mark string) []line {
	v, shape, err := b.place(mark)
	if err != nil {
		return nil
	}
	if _, text, ok := v.cell(mark); ok {
		return []line{plainLine(text, true)}
	}
	if shape == 0 {
		return v.sources()
	}
	out := []line{plainLine(v.shapes[shape-1].Text, true)}
	for _, t := range v.shapes[shape-1].Plot.Texts() {
		out = append(out, plainLine(t, true))
	}
	return out
}

// worn says whether the words are the shape's own with those of shapes drawn over its edge or on it, a number in a circle for one, before or after them.
func (b book) worn(id, says string) bool {
	v, shape, err := b.place(id)
	return err == nil && shape > 0 && v.worn(shape, says)
}

func (v *view) worn(shape int, says string) bool {
	on := v.shapes[shape-1]
	own := string(plainLine(on.Text, true).runes)
	if own == "" {
		return false
	}
	var over []string
	for i, s := range v.shapes {
		a, b := on.Box, s.Box
		if i != shape-1 && b.W*b.H < a.W*a.H && a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H {
			if t := string(plainLine(s.Text, true).runes); t != "" {
				over = append(over, t)
			}
		}
	}
	var made func(says string, left []string, had bool) bool
	made = func(says string, left []string, had bool) bool {
		if says == "" {
			return had
		}
		if !had && strings.HasPrefix(says, own) && made(says[len(own):], left, true) {
			return true
		}
		for i, t := range left {
			if strings.HasPrefix(says, t) && made(says[len(t):], slices.Delete(slices.Clone(left), i, i+1), had) {
				return true
			}
		}
		return false
	}
	return made(says, over, false)
}

// sentIn are the marks of the comments sent on the pages of the work folder that holds doc; none outside one.
func sentIn(doc string) map[string]bool {
	w, _, _, err := placeOf(doc)
	out := map[string]bool{}
	if must(w, err) == "" {
		return out
	}
	for _, p := range must(w.Pages()) {
		for _, c := range must(review.Comments(w.Document(p.N))) {
			if c.Sent {
				out[fmt.Sprintf("p%d comment %d", p.N, c.ID)] = true
			}
		}
	}
	return out
}

// report is what the file settles (places, copied, lines, unread) and what it does not (the rest).
type report struct {
	places, copied, lines, unread []string
	loose                         []string // closing tags of nothing
	drawn, left, pictures, signs  []string
	asked                         []string // words not in the file, of parts marked with a comment that asked for them
	typed                         []string // words not in the file that a person wrote by hand
	none, fewer                   []string
}

// unseen are the texts the pages hide.
func (b book) unseen(pages []int) (out []line) {
	for _, n := range pages {
		if c := b.page(n).Cells; c != nil {
			for _, k := range c.Unseen.Keys() {
				t, _ := c.Unseen.Get(k)
				out = append(out, plainLine(t, true))
			}
		}
	}
	return out
}

var (
	quoted = regexp.MustCompile("(?s)```.*?```|`[^`\n]*`|<!--.*?-->")
	tagged = regexp.MustCompile(`<(/?)([a-zA-Z][\w:-]*)[^<>]*>`)
)

// loose lists the closing tags of a document that close nothing, each with its line.
func loose(text string) (out []string) {
	text = quoted.ReplaceAllStringFunc(text, func(s string) string { return strings.Repeat("\n", strings.Count(s, "\n")) })
	open := map[string]int{}
	for i, l := range strings.Split(text, "\n") {
		for _, m := range tagged.FindAllStringSubmatch(l, -1) {
			name := strings.ToLower(m[2])
			if m[1] == "" {
				open[name]++
			} else if open[name]--; open[name] < 0 {
				open[name] = 0
				out = append(out, fmt.Sprintf("%4d 行目 %s", i+1, m[0]))
			}
		}
	}
	return out
}

func (r report) failed() int {
	return len(r.unread) + len(r.loose) + len(r.places) + len(r.copied) + len(r.lines)
}

// judge takes the document, and the same document with its charts as Mermaid reads them; "" when one cannot be read.
// sent are the marks of the comments sent, which a part may take words from that the file does not hold. typed are the
// lines a person wrote by hand, whose words need not be in the file nor say where they come from.
func judge(text, plain string, b book, pages, asked []int, sent map[string]bool, typed ...string) report {
	var r report
	var hand []line
	for _, l := range typed {
		hand = append(hand, plainLine(document.Comment.ReplaceAllString(l, ""), true))
	}
	byHand := func(s string) bool { return len(hand) > 0 && len(foreign(s, hand)) == 0 }
	text = barred(text)
	seen := map[string]bool{}
	for _, m := range document.From.FindAllStringSubmatch(text, -1) {
		for _, mark := range document.Split(m[2]) {
			if document.Said.MatchString(mark) {
				if !sent[mark] && !seen[mark] {
					seen[mark] = true
					r.places = append(r.places, "送られていないコメント: "+mark)
				}
				continue
			}
			if _, _, err := b.place(mark); err != nil && !seen[mark] {
				seen[mark] = true
				r.places = append(r.places, err.Error())
			}
		}
	}
	parts := passagesOf(text)
	var everywhere []line
	for _, n := range pages {
		everywhere = append(everywhere, b.words(fmt.Sprintf("p%d", n))...)
	}
	known := map[string][]line{}
	for _, p := range parts {
		shown := []rune(flat(strings.TrimSpace(p.text)))
		if len(shown) > 60 {
			shown = append(shown[:60], '…')
		}
		at := fmt.Sprintf("%4d 行目 %s", p.line, string(shown))
		if len(p.marks) == 0 && p.kind != heading {
			if byHand(p.text) {
				r.typed = append(r.typed, at)
				continue
			}
			r.places = append(r.places, at+" → 出どころが無い")
			continue
		}
		if p.kind == picture {
			has := false
			for _, m := range p.marks {
				if v, k, err := b.place(m); err == nil {
					for i, s := range v.shapes {
						has = has || s.Kind == model.KindPicture && v.in(s.Box) && (k == 0 || k == i+1)
					}
				}
			}
			if !has {
				r.places = append(r.places, at+" → read-from-picture の範囲に画像が無い")
			}
			r.pictures = append(r.pictures, at)
			continue
		}
		var near []line
		for _, m := range p.marks {
			if _, ok := known[m]; !ok {
				known[m] = b.words(m)
			}
			near = append(near, known[m]...)
		}
		by := slices.DeleteFunc(slices.Clone(p.marks), func(m string) bool { return !sent[m] })
		if p.kind == heading || len(by) > 0 {
			near = everywhere
		}
		away := foreign(p.text, near)
		words := slices.DeleteFunc(slices.Clone(away), func(s string) bool { return strings.Trim(s, signs) == "" })
		if len(words) < len(away) {
			r.signs = append(r.signs, at)
		}
		if away = words; len(away) == 0 {
			continue
		}
		if len(by) > 0 {
			r.asked = append(r.asked, fmt.Sprintf("%s → 「%s」（%s）", at, strings.Join(away, "」「"), strings.Join(by, ", ")))
			continue
		}
		if !slices.ContainsFunc(away, func(s string) bool { return !byHand(s) }) {
			r.typed = append(r.typed, fmt.Sprintf("%s → 「%s」", at, strings.Join(away, "」「")))
			continue
		}
		why := "ファイルに無い"
		if len(foreign(p.text, everywhere)) == 0 {
			why = "ファイルにはあるが、示した場所（" + strings.Join(p.marks, ", ") + "）に無い"
		} else if len(foreign(p.text, append(b.unseen(pages), everywhere...))) == 0 {
			why = "、ファイルでは隠れた所にある"
		}
		r.copied = append(r.copied, fmt.Sprintf("%s → 「%s」が%s", at, strings.Join(away, "」「"), why))
	}
	if plain != "" {
		r.chart(barred(plain), b, pages, sent)
	}
	for _, n := range asked {
		none, fewer := unused(newView(b.page(n)), parts, b)
		r.none, r.fewer = append(r.none, none...), append(r.fewer, fewer...)
	}
	return r
}

// chart holds the numbered boxes and lines of the document's charts against the shapes and the lines the file ties at both ends.
// A box of a chart marked with a comment sent may be named as the comment asked.
func (r *report) chart(text string, b book, pages []int, sent map[string]bool) {
	parts := passagesOf(text)
	joined := map[[2]string]bool{}
	key := func(id string) string { // the number inspect gives the shape
		v, k, err := b.place(id)
		if err != nil {
			return ""
		}
		if first, _, ok := v.cell(id); ok {
			return first
		}
		return fmt.Sprintf("p%ds%d", v.page.Number, k)
	}
	charted := map[int]bool{}
	boxes := map[string]bool{} // the shapes the charts hold
	for _, at := range mermaid.FindAllStringSubmatchIndex(text, -1) {
		m := []string{text[at[0]:at[1]], text[at[2]:at[3]]}
		first, last := strings.Count(text[:at[0]], "\n")+1, strings.Count(text[:at[1]], "\n")+1
		var by []string
		for _, p := range parts {
			for _, mark := range p.marks {
				if p.line > first && p.line < last && sent[mark] && !slices.Contains(by, mark) {
					by = append(by, mark)
				}
			}
		}
		named := map[string]bool{} // each chart is drawn alone: a name given in one does not show in the next
		for _, l := range labelled.FindAllStringSubmatch(m[1], -1) {
			id := l[1]
			named[id] = true
			v, _, err := b.place(id)
			if err != nil {
				continue // told of below
			}
			charted[v.page.Number] = true
			var own []string
			says := plainLine(tag.ReplaceAllString(l[2]+l[3], "\n"), false)
			same := false
			for _, t := range b.words(id) {
				if len(t.runes) > 0 {
					own = append(own, string(t.runes))
					same = same || string(t.runes) == string(says.runes) || cellID.MatchString(id) && t.times(says) > 0 // a box of cells holds more than one
				}
			}
			if len(own) > 0 && !same && !b.worn(id, string(says.runes)) {
				said := fmt.Sprintf("図の %s「%s」 → その図形の文字は「%s」", id, l[2]+l[3], strings.Join(own, "」「"))
				if len(by) > 0 {
					r.asked = append(r.asked, said+"（"+strings.Join(by, ", ")+"）")
				} else {
					r.copied = append(r.copied, said)
				}
			}
		}
		told := map[string]bool{}
		for _, id := range document.NodeID.FindAllString(m[1], -1) {
			if told[id] {
				continue
			}
			told[id] = true
			if _, _, err := b.place(id); err != nil {
				r.places = append(r.places, "図の "+err.Error())
				continue
			}
			boxes[key(id)] = true
			if !named[id] {
				r.places = append(r.places, "図の "+id+" に名前が無い（読み手に番号が見える）")
			}
		}
		for e := range edges(m[1]) {
			if x, y := key(e[0]), key(e[1]); x != "" && y != "" {
				joined[[2]string{x, y}] = true
			}
		}
	}
	var together []map[string]bool // shapes one line of the document is marked with: a row of a table says how they go together
	for _, p := range passagesOf(text) {
		set := map[string]bool{}
		for _, m := range p.marks {
			if document.NodeID.MatchString(m) {
				set[key(m)] = true
			}
		}
		if len(set) > 1 {
			together = append(together, set)
		}
	}
	recorded := map[[2]string]bool{}
	for _, n := range pages {
		if !charted[n] {
			continue
		}
		v := newView(b.page(n))
		for i, ln := range v.page.Lines {
			x, y := v.number[ln.Connects[0]], v.number[ln.Connects[1]]
			if x == 0 || y == 0 || x == y {
				continue
			}
			if ln.Arrow[0] && !ln.Arrow[1] {
				x, y = y, x
			}
			oneWay := ln.Arrow[0] != ln.Arrow[1]
			e := [2]string{fmt.Sprintf("p%ds%d", n, x), fmt.Sprintf("p%ds%d", n, y)}
			back := [2]string{e[1], e[0]}
			recorded[e], recorded[back] = true, true
			said := fmt.Sprintf("p%d の線 L%d %s → %s", n, i+1, v.name(x), v.name(y))
			if joined[e] || !oneWay && joined[back] {
				continue
			}
			if joined[back] {
				r.lines = append(r.lines, said+" が、図では逆向き")
				continue
			}
			held := false
			for _, set := range together {
				held = held || set[e[0]] && set[e[1]]
			}
			if held {
				continue
			}
			if boxes[e[0]] && boxes[e[1]] {
				r.lines = append(r.lines, said+" が無い（両端の箱は図にある）")
			} else {
				r.left = append(r.left, said)
			}
		}
	}
	for e := range joined {
		if recorded[e] {
			continue
		}
		v, _, _ := b.place(e[0])
		called := func(id string) string {
			v, n, _ := b.place(id)
			if _, text, ok := v.cell(id); ok {
				return id + "「" + text + "」"
			}
			return v.name(n)
		}
		r.drawn = append(r.drawn, fmt.Sprintf("p%d %s → %s", v.page.Number, called(e[0]), called(e[1])))
	}
}

func check(file, doc, only string, filled []string) {
	text := format(doc)
	noted := document.ReadNotes(text)
	text = document.WithoutNames(text)
	f := must(openFile(file))
	defer f.Close()
	held := map[int]*model.Page{}
	b := book{must(f.Count()), func(n int) *model.Page {
		if held[n] == nil {
			held[n] = must(f.Page(n))
		}
		return held[n]
	}}
	wanted, own := map[int]bool{}, map[int]bool{}
	for _, m := range document.From.FindAllStringSubmatch(text, -1) {
		for _, mark := range document.Split(m[2]) {
			if v, _, err := b.place(mark); err == nil {
				wanted[v.page.Number] = true
			}
		}
	}
	if only != "" {
		lo, hi, ok := strings.Cut(strings.ReplaceAll(only, "p", ""), "-")
		if !ok {
			hi = lo
		}
		from, errFrom := strconv.Atoi(lo)
		to, errTo := strconv.Atoi(hi)
		if errFrom != nil || errTo != nil {
			c, _ := commandNamed("check")
			fail(c.lacking("page numbers after --pages, as 4 or 1-3, not " + only))
		}
		for n := from; n <= to; n++ {
			wanted[n], own[n] = true, true
		}
	}
	var pages, asked []int // what it is held against, and what it is to tell of: a note may take its words from another page
	for n := range wanted {
		pages = append(pages, n)
		if own[n] || len(own) == 0 {
			asked = append(asked, n)
		}
	}
	sort.Ints(pages)
	sort.Ints(asked)
	var ties []tie
	var texts []role
	if len(filled) > 0 && len(asked) != 1 {
		fail(fmt.Errorf("--filled は 1 ページずつ"))
	}
	if len(filled) > 0 {
		seen := map[string]bool{}
		for _, f := range filled { // one for each range of the page
			some, said, _, wrong := newView(b.page(asked[0])).answers(string(must(os.ReadFile(f))))
			if len(wrong) > 0 {
				fail(fmt.Errorf("%s に直す所がある: %s", f, strings.Join(wrong, " / ")))
			}
			for _, t := range some {
				if k := t.key(); !seen[k] {
					seen[k], ties = true, append(ties, t)
				}
			}
			for _, t := range said {
				if !seen[t.id] {
					seen[t.id], texts = true, append(texts, t)
				}
			}
		}
		v := newView(b.page(asked[0]))
		text = v.withNames(text, texts)
	}
	charts := must(chartsOf(text))
	unread := broken(text, charts)
	redrawn := ""
	if len(unread) == 0 {
		redrawn = plain(text, charts)
	}
	linked, changed := forms(doc, text, b)
	r := judge(text+linked, redrawn, b, pages, asked, sentIn(doc), must(review.Typed(doc))...)
	r.unread = unread
	r.loose = loose(text)
	r.places = append(r.places, changed...)
	section := func(title string, list []string) {
		fmt.Printf("## %s: %d\n", title, len(list))
		for _, l := range list {
			fmt.Println("- " + l)
		}
	}
	var undrawn, odd, alone []string
	if len(unread) == 0 && len(asked) == 1 {
		alone = newView(b.page(asked[0])).alone(charts, ties, texts)
	}
	if len(unread) == 0 && len(filled) > 0 {
		v := newView(b.page(asked[0]))
		var off []string
		off, undrawn = v.against(redrawn, ties, texts)
		odd = v.oddities(redrawn, texts)
		undrawn = slices.DeleteFunc(undrawn, func(l string) bool { // told already, with the box
			return slices.ContainsFunc(alone, func(a string) bool {
				id := document.NodeID.FindString(a)
				return slices.Contains(document.NodeID.FindAllString(l, -1), id)
			})
		})
		section("抽出と違う（図の線、向き、実線と点線、条件、名前）", off)
	}
	if r.failed() == 0 {
		fmt.Printf("# 合格（比べたページ %v）\n", pages)
	} else {
		fmt.Printf("# 不合格: 直す所 %d（比べたページ %v）\n", r.failed(), pages)
		section("Mermaid が読めず、表示されない図（図のつながりは、直ってから比べる）", r.unread)
		section("開くタグの無い閉じタグ（文書のものでなければ消す）", r.loose)
		section("出どころや図形の番号が、ファイルに無いか、付いていない", r.places)
		section("文書の文字が、示した場所の文字と違う", r.copied)
		section("図に入れた箱どうしを結ぶ、ファイルに記録のある線が、無いか逆向き", r.lines)
	}
	fmt.Println("\n# 知らせ（合否に入らない。見直す材料）")
	if len(unread) == 0 {
		var empty []string
		for i, c := range charts {
			for _, box := range c.Boxes {
				if strings.TrimSpace(tag.ReplaceAllString(box.Text, "")) == "" {
					empty = append(empty, fmt.Sprintf("%d つ目の図の %s", i+1, box.ID))
				}
			}
		}
		section("図の中で、どこにもつながっていない箱", alone)
		section("図の中で、文字の無い箱", empty)
	}
	if len(noted.Missing)+len(noted.Idle)+len(noted.Stray) > 0 {
		section("注釈の番号だけあって、言葉が無い", noted.Missing)
		section("注釈の言葉だけあって、本文に番号が無い（表示されない）", noted.Idle)
		section("コードの中か、Mermaid の \"…\" の外にあって、注釈にならない番号", noted.Stray)
	}
	section("文書に置かれていない、資料に貼られた画像", unplaced(text+shownIn(doc, text), b, asked))
	if len(unread) > 0 {
	} else if len(filled) > 0 {
		section("どの Mermaid にも無い、抽出の線", undrawn)
		section("図の中で、重なっているか、離れているもの", odd)
	} else {
		section("図にあって、ファイルに両端の記録が無い線（絵で確かめる）", r.drawn)
	}
	section("ファイルに両端の記録があって、図にも、両方の番号を付けた行にも無い線（意味のあるものなら足す）", r.left)
	section("画像から読んだ文字（絵で確かめる）", r.pictures)
	section("人のコメントで足した、資料に無い言葉（コメントのとおりか確かめる）", r.asked)
	section("人が画面で手で書いた、資料に無い言葉（人が決めたもの。消さず、資料の言葉に戻さない）", r.typed)
	section("文書にあって、資料の文字には無い記号（丸や塗りを表したものか、絵で確かめる）", r.signs)
	section("資料の同じ行が、文書では別々の表に書かれている所", splitRows(text, b))
	section("書き落とし: 資料のその場所の文字が、その場所を示した所に無い（位置と内容。意味のあるものなら足す）", r.none)
	section("示した場所が広く、どれが抜けたか決まらないもの（出てくる数が資料より少ない）", r.fewer)
	if r.failed() > 0 {
		f.Close()
		os.Exit(1)
	}
}

var drawnSize = regexp.MustCompile(`<svg[^>]*viewBox="\S+ \S+ (\S+) (\S+)"`)

// render draws the document, and each Mermaid chart alone, so that they can be held beside the page's picture.
func render(doc, out string) {
	if out == "" {
		c, _ := commandNamed("render")
		fail(c.lacking("-o DIR"))
	}
	if err := besideDocument(doc, out); err != nil {
		fail(err)
	}
	js, marked, err := scripts()
	if err != nil {
		fail(err)
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		fail(err)
	}
	whole(doc, out, js, marked)
	for i, m := range mermaid.FindAllStringSubmatch(document.ReadNotes(string(must(os.ReadFile(doc)))).Body, -1) {
		page := fmt.Sprintf(`<!doctype html><meta charset=utf-8><body style="margin:12px;background:#fff"><pre id=e></pre><div id=c></div>
<script src="file://%s"></script><script>mermaid.initialize({startOnLoad:false,maxTextSize:200000});
mermaid.render('x',%s).then(r=>{c.innerHTML=r.svg;document.title='ok'}).catch(x=>{e.textContent='MERMAID ERROR '+x.message})</script>`, js, strconv.Quote(m[1]))
		base := must(filepath.Abs(filepath.Join(out, fmt.Sprintf("chart_%d", i+1))))
		if err := os.WriteFile(base+".html", []byte(page), 0o644); err != nil {
			fail(err)
		}
		dom := must(browse(base+".html", "--dump-dom"))
		if k := strings.Index(string(dom), `<pre id="e">MERMAID ERROR`); k >= 0 {
			msg, _, _ := strings.Cut(string(dom)[k+12:], "</pre>")
			fmt.Printf("chart %d: %s\n", i+1, html.UnescapeString(msg))
			continue
		}
		size := "--window-size=1800,2600"
		if v := drawnSize.FindStringSubmatch(string(dom)); v != nil { // drawn no wider than the window, so its own size is the most it takes
			w, h := must(strconv.ParseFloat(v[1], 64)), must(strconv.ParseFloat(v[2], 64))
			size = fmt.Sprintf("--window-size=%d,%d", max(500, int(w)+40), int(h)+60)
		}
		if _, err := browse(base+".html", size, "--screenshot="+base+".png"); err != nil {
			fail(err)
		}
		if err := fit(base + ".png"); err != nil {
			fail(err)
		}
		fmt.Println(base + ".png")
	}
}

// besideDocument refuses to draw into the folder the document is in: page.png there is the picture of its page, and
// render writes its own page.png and takes it apart.
func besideDocument(doc, out string) error {
	d, err := filepath.Abs(filepath.Dir(doc))
	if err != nil {
		return err
	}
	o, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	if d == o {
		return fmt.Errorf("render の -o には、文書のあるフォルダ（%s）でない所を渡す。そこの page.png を書き換えて消してしまう", out)
	}
	return nil
}

// sizeOf is the width and height a page says it took, in its title.
var sizeOf = regexp.MustCompile(`<title>(\d+) (\d+)</title>`)

// whole draws a document, or a part of one, as a viewer of Markdown shows it.
func whole(doc, out, js, marked string) {
	text := string(must(os.ReadFile(doc)))
	base := must(filepath.Abs(filepath.Join(out, "page")))
	from := must(filepath.Abs(doc))
	page := ""
	const size = `document.title=Math.ceil(document.documentElement.scrollWidth)+' '+Math.ceil(document.documentElement.scrollHeight)`
	if strings.HasPrefix(text, "<!DOCTYPE") {
		page = text + "<script>" + size + "</script>"
	} else {
		page = fmt.Sprintf(`<!doctype html><meta charset=utf-8><title>x</title><base href="file://%s/">
<style>body{margin:24px;background:#fff;color:#1f2328;font:16px/1.5 sans-serif}table{border-collapse:collapse;margin:0 0 16px}td,th{border:1px solid #d1d9e0;padding:6px 13px}img{max-width:100%%}</style>
<body><div id=c></div><script src="file://%s"></script><script src="file://%s"></script><script>
c.innerHTML=marked.parse(%s);mermaid.initialize({startOnLoad:false,maxTextSize:200000});
(async()=>{let n=0;for(const e of document.querySelectorAll('code.language-mermaid')){try{e.parentNode.outerHTML=(await mermaid.render('x'+n++,e.textContent)).svg}catch(x){}}
await Promise.all([...document.images].map(i=>i.complete||new Promise(r=>i.onload=i.onerror=r)));%s})()</script>`, filepath.Dir(from), marked, js, strings.ReplaceAll(string(must(json.Marshal(document.ReadNotes(text).Shown()))), "</", `<\/`), size)
	}
	if err := os.WriteFile(base+".html", []byte(page), 0o644); err != nil {
		fail(err)
	}
	window := "--window-size=1200,800"
	dom := must(browse(base+".html", window, "--dump-dom"))
	if m := sizeOf.FindStringSubmatch(string(dom)); m != nil {
		w, h := must(strconv.Atoi(m[1])), must(strconv.Atoi(m[2]))
		window = fmt.Sprintf("--window-size=%d,%d", min(max(600, w), 4000), min(h+20, 12000))
	} else {
		fail(fmt.Errorf("%s を絵にできない", doc))
	}
	if _, err := browse(base+".html", window, "--hide-scrollbars", "--screenshot="+base+".png"); err != nil {
		fail(err)
	}
	for _, name := range must(parts(base + ".png")) {
		fmt.Println(name)
	}
}
