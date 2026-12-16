package main

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/marromugi/docslice/internal/document"
	"github.com/marromugi/docslice/internal/model"
)

// tie is a line of the page: what it runs from and to, as the file records it or as the reader of the picture settles it.
type tie struct {
	n        int    // the line's number
	by       string // the shape that draws it, when it is no line but an arrow-shaped shape
	ends     [2]string
	link     string // "->", "--", or "?" when the file marks both ends
	recorded bool   // the file settles all of it
	dashed   bool
	hint     string
}

// key is the number a tie goes by: its line's, or its shape's.
func (t tie) key() string {
	if t.by != "" {
		return t.by
	}
	return fmt.Sprintf("L%d", t.n)
}

// role is what a text that stands in no box is for.
type role struct {
	id, text string
	is, of   string // 箱, 名前 p3s62, 条件 L3, 説明 p3s39, 見出し, 囲み, 単独, 落とす
	hint     string
}

const open1 = "?"

var numbered = regexp.MustCompile(`(^|, )(\d+)`)

var roles = map[string]string{"名前": "s", "条件": "L", "説明": "sL", "見出し": "", "箱": "", "単独": "", "落とす": "", "囲み": ""}

func (v *view) id(n int) string { return fmt.Sprintf("p%ds%d", v.page.Number, n) }

func away(b model.Box, path []model.Point) float64 {
	best := math.Inf(1)
	for i := 0; i+1 < len(path); i++ {
		p, q := path[i], path[i+1]
		steps := int(math.Hypot(q.X-p.X, q.Y-p.Y)/3) + 1
		for k := 0; k <= steps; k++ {
			t := float64(k) / float64(steps)
			best = math.Min(best, gap(b, model.Point{X: p.X + (q.X-p.X)*t, Y: p.Y + (q.Y-p.Y)*t}))
		}
	}
	return best
}

func apart(a, b model.Box) float64 {
	return math.Hypot(math.Max(0, math.Max(a.X-b.Right(), b.X-a.Right())), math.Max(0, math.Max(a.Y-b.Bottom(), b.Y-a.Bottom())))
}

func path(ln model.Line) []model.Point {
	if len(ln.Path) > 1 {
		return ln.Path
	}
	return ln.Ends[:]
}

// onLines names the other lines that run by a point: an end may be on a line, between its ends.
func (v *view) onLines(but int, at model.Point) string {
	said := ""
	for j, ln := range v.page.Lines {
		if d := away(model.Box{X: at.X, Y: at.Y}, path(ln)); j != but && d <= 10 {
			said += fmt.Sprintf(", 線 L%d (%.0fpx)", j+1, d)
		}
	}
	return said
}

// asked lists the lines and the loose texts of a slide, with "?" for what the file does not settle.
func (v *view) asked() ([]tie, []role) {
	units := v.units()
	var ties []tie
	for i, ln := range v.page.Lines {
		if !v.in(ln.Box) {
			continue
		}
		t := tie{n: i + 1, link: "->", dashed: ln.Dashed}
		var hints []string
		for k := range t.ends {
			said, near := v.tied(ln, k)
			t.ends[k] = open1
			if id := ln.Connects[k]; id != "" && v.number[id] > 0 {
				t.ends[k] = v.id(v.number[id])
			} else if said == "?" {
				hints = append(hints, []string{"始点", "終点"}[k]+"の近く: "+numbered.ReplaceAllString(near, fmt.Sprintf("${1}p%ds$2", v.page.Number))+v.onLines(i, ln.Ends[k])+v.cellsBy(ln.Ends[k]))
			}
		}
		switch {
		case ln.Arrow[0] && !ln.Arrow[1]:
			t.ends[0], t.ends[1] = t.ends[1], t.ends[0]
			for j := range hints {
				hints[j] = strings.NewReplacer("始点", "終点", "終点", "始点").Replace(hints[j])
			}
		case ln.Arrow[0] && ln.Arrow[1]:
			t.link = open1
			hints = append(hints, "両端に印がある。向きを絵で決める")
		case !ln.Arrow[0]:
			if !ln.Arrow[1] {
				t.link = "--"
			}
		}
		t.recorded = t.ends[0] != open1 && t.ends[1] != open1 && t.link != open1
		t.hint = strings.Join(hints, " / ")
		ties = append(ties, t)
	}
	tiedTo := map[string]bool{} // a text a line runs to is a thing of its own
	for _, t := range ties {
		tiedTo[t.ends[0]], tiedTo[t.ends[1]] = true, true
	}
	mayEnd := func(u unit) bool { // it stands at an end the file leaves open
		for _, ln := range v.page.Lines {
			for k, e := range ln.Ends {
				if ln.Connects[k] == "" && gap(u.box, e) <= 5 {
					return true
				}
			}
		}
		return false
	}
	var texts []role
	for _, u := range units {
		drawn := u.shape != "" || u.image != ""
		if !v.in(u.box) || tiedTo[v.id(u.n)] || drawn && u.text == "" && mayEnd(u) || !drawn && u.text == "" {
			continue
		}
		type near struct {
			name string
			d    float64
		}
		var all []near
		for _, o := range units {
			if o.n == u.n || o.shape == "" && o.image == "" {
				continue
			}
			name := v.id(o.n)
			if o.text != "" {
				name += "「" + strings.ReplaceAll(flat(o.text), "⏎", "") + "」"
			}
			if u.group != "" && u.group == o.group {
				name += "〔同じグループ〕"
			}
			d := apart(u.box, o.box)
			if d == 0 { // one lies over the other: how far it is from the sides
				d = edgeGap(o.box, u.box.Centre())
			}
			all = append(all, near{name, d})
		}
		for i, ln := range v.page.Lines {
			all = append(all, near{fmt.Sprintf("L%d", i+1), away(u.box, path(ln))})
		}
		sort.SliceStable(all, func(i, j int) bool { return all[i].d < all[j].d })
		var said []string
		for _, a := range all[:min(4, len(all))] {
			said = append(said, fmt.Sprintf("%s (%.0fpx)", a.name, a.d))
		}
		hint := "近く: " + strings.Join(said, ", ")
		if u.shape == "comment" {
			hint = v.at(u.box) + " に付いたコメント"
		}
		if u.shape != "" && u.shape != "shape" && u.shape != "rect" && u.shape != "comment" {
			hint = "形 " + u.shape + " / " + hint
		}
		texts = append(texts, role{id: v.id(u.n), text: flat(u.text), is: open1, hint: hint})
	}
	return ties, texts
}

func (v *view) sheetToAsk() string {
	ties, texts := v.asked()
	var b strings.Builder
	fmt.Fprintf(&b, "# %s: ファイルの記録では決まらない所（?）を絵で決める。# の後ろは測った距離\n\n## 線（始点 -> 終点）\n", strings.TrimSpace(fmt.Sprintf("p%d %s", v.page.Number, v.where)))
	for _, t := range ties {
		fmt.Fprintf(&b, "L%d %s %s %s", t.n, t.ends[0], t.link, t.ends[1])
		if t.hint != "" {
			b.WriteString("  # " + t.hint)
		}
		b.WriteString("\n")
	}
	b.WriteString("\n## 文字と、線につながっていない図形（「」）（= 箱 / 名前 図形 / 条件 線 / 説明 図形か線 / 矢印 図形 -> 図形 / 見出し / 囲み / 単独 / 落とす）\n")
	for _, t := range texts {
		fmt.Fprintf(&b, "%s「%s」 = ?  # %s\n", t.id, t.text, t.hint)
	}
	return b.String()
}

var (
	askedOf  = regexp.MustCompile(`^# p\d+ ([A-Z]+\d+(?::[A-Z]+\d+)?):`)
	dropLine = regexp.MustCompile(`^L(\d+)\s*=\s*落とす(\s+不確か)?\s*$`)
	tieLine  = regexp.MustCompile(`^L(\d+)\s+(\S+)\s+(->|<-|--|\?)\s+(\S+)(\s+不確か)?\s*$`)
	drawnTie = regexp.MustCompile(`^(p\d+s\d+)「.*」\s*=\s*矢印\s+(\S+)\s+(->|<-|--)\s+(\S+)(\s+不確か)?\s*$`)
	roleLine = regexp.MustCompile(`^(p\d+s\d+)「.*」\s*=\s*(\S+)(?:\s+(p\d+(?:s\d+|[A-Z]{1,3}\d+)|L\d+))?(\s+不確か)?\s*$`)
)

// answers reads a filled sheet back, and tells what is left open, names nothing on the page, or goes against the file.
func (v *view) answers(text string) (ties []tie, texts []role, unsure map[string]bool, wrong []string) {
	if m := askedOf.FindStringSubmatch(text); m != nil && v.box == nil { // the range the sheet was written for
		if err := v.narrow(m[1]); err != nil {
			return nil, nil, nil, []string{"読めない範囲: " + m[1]}
		}
	}
	ties, texts = v.asked()
	unsure = map[string]bool{}
	byLine, byText := map[int]int{}, map[string]int{}
	for i, t := range ties {
		byLine[t.n] = i
	}
	for i, t := range texts {
		byText[t.id] = i
	}
	there := func(id, kinds string) bool {
		if strings.HasPrefix(id, "L") {
			n, _ := strconv.Atoi(id[1:])
			return strings.Contains(kinds, "L") && n >= 1 && n <= len(v.page.Lines)
		}
		if _, _, ok := v.cell(id); ok {
			return strings.Contains(kinds, "s")
		}
		n, err := strconv.Atoi(strings.TrimPrefix(id, fmt.Sprintf("p%ds", v.page.Number)))
		return strings.Contains(kinds, "s") && err == nil && n >= 1 && n <= len(v.shapes)
	}
	var shaped []tie
	seen, gone := map[string]bool{}, map[string]bool{} // gone: the lines that tie nothing, such as a rule between parts of the page
	for _, l := range strings.Split(text, "\n") {
		l, _, _ = strings.Cut(l, "  #")
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if m := dropLine.FindStringSubmatch(l); m != nil {
			n, _ := strconv.Atoi(m[1])
			if i, ok := byLine[n]; !ok {
				wrong = append(wrong, "無い線: "+l)
			} else if ties[i].recorded {
				wrong = append(wrong, fmt.Sprintf("ファイルに両端の記録がある線（L%d %s %s %s）は落とせない: %s", n, ties[i].ends[0], ties[i].link, ties[i].ends[1], l))
			}
			seen["L"+m[1]], gone["L"+m[1]] = true, true
			continue
		}
		if m := tieLine.FindStringSubmatch(l); m != nil {
			n, _ := strconv.Atoi(m[1])
			i, ok := byLine[n]
			if !ok {
				wrong = append(wrong, "無い線: "+l)
				continue
			}
			seen["L"+m[1]] = true
			got := tie{n: n, ends: [2]string{m[2], m[4]}, link: m[3], dashed: ties[i].dashed, recorded: ties[i].recorded}
			if m[3] == open1 || m[2] == open1 || m[4] == open1 {
				wrong = append(wrong, "決まっていない: "+l)
				continue
			}
			was, against := ties[i], false
			for k := range was.ends {
				against = against || was.ends[k] != open1 && was.ends[k] != got.ends[k]
			}
			if against || was.link != open1 && was.link != got.link {
				wrong = append(wrong, fmt.Sprintf("ファイルの記録（L%d %s %s %s）と違う: %s", n, was.ends[0], was.link, was.ends[1], l))
				continue
			}
			if got.link == "<-" {
				got.ends[0], got.ends[1], got.link = got.ends[1], got.ends[0], "->"
			}
			for _, e := range got.ends {
				if !there(e, "sL") {
					wrong = append(wrong, "無い番号 "+e+": "+l)
				}
			}
			unsure["L"+m[1]] = m[5] != ""
			ties[i] = got
			continue
		}
		if m := drawnTie.FindStringSubmatch(l); m != nil {
			i, ok := byText[m[1]]
			if !ok {
				wrong = append(wrong, "一覧に無い文字: "+l)
				continue
			}
			got := tie{by: m[1], ends: [2]string{m[2], m[4]}, link: m[3]}
			if got.link == "<-" {
				got.ends[0], got.ends[1], got.link = got.ends[1], got.ends[0], "->"
			}
			for _, e := range got.ends {
				if !there(e, "sL") {
					wrong = append(wrong, "無い番号 "+e+": "+l)
				}
			}
			seen[m[1]], unsure[m[1]] = true, m[5] != ""
			shaped = append(shaped, got)
			if texts[i].is = "矢印"; texts[i].text != "" { // what is written on it is written on the tie
				texts[i].is, texts[i].of = "条件", m[1]
			}
			continue
		}
		if m := roleLine.FindStringSubmatch(l); m != nil {
			i, ok := byText[m[1]]
			if !ok {
				wrong = append(wrong, "一覧に無い文字: "+l)
				continue
			}
			seen[m[1]] = true
			kinds, known := roles[m[2]]
			switch {
			case m[2] == open1:
				wrong = append(wrong, "決まっていない: "+l)
			case !known:
				wrong = append(wrong, "無い種類 "+m[2]+": "+l)
			case kinds == "" && m[3] != "":
				wrong = append(wrong, "番号は要らない: "+l)
			case kinds != "" && !there(m[3], kinds):
				wrong = append(wrong, "番号が無いか、種類に合わない: "+l)
			}
			texts[i].is, texts[i].of = m[2], m[3]
			unsure[m[1]] = m[4] != ""
			continue
		}
		wrong = append(wrong, "読めない行: "+l)
	}
	dropped := map[string]bool{}
	for _, t := range texts {
		dropped[t.id] = t.is == "落とす"
	}
	for _, t := range texts {
		if (t.is == "名前" || t.is == "説明") && dropped[t.of] {
			wrong = append(wrong, fmt.Sprintf("落とすとした図形 %s を指している。その先でつながる図形か線を指す: %s「%s」 = %s %s", t.of, t.id, t.text, t.is, t.of))
		}
	}
	for _, t := range texts {
		if gone[t.of] {
			wrong = append(wrong, fmt.Sprintf("落とすとした線 %s を指している: %s「%s」 = %s %s", t.of, t.id, t.text, t.is, t.of))
		}
	}
	ties = slices.DeleteFunc(ties, func(t tie) bool {
		k := t.key()
		if !gone[k] && (gone[t.ends[0]] || gone[t.ends[1]]) {
			wrong = append(wrong, fmt.Sprintf("落とすとした線につないでいる: %s %s %s %s", k, t.ends[0], t.link, t.ends[1]))
		}
		return gone[k]
	})
	for _, t := range ties {
		if k := t.key(); !seen[k] {
			wrong = append(wrong, "行が無い: "+k)
		}
	}
	for _, t := range texts {
		if !seen[t.id] {
			wrong = append(wrong, "行が無い: "+t.id+"「"+t.text+"」")
		}
	}
	ties = append(ties, shaped...)
	return
}

// noteOf is, for each shape with no text of its own, the texts that explain it: a bracket and the note it holds.
func (v *view) noteOf(texts []role) map[string][]role {
	own := map[string]bool{}
	units := v.units()
	for _, u := range units {
		own[v.id(u.n)] = strings.TrimSpace(u.text) != ""
	}
	for _, t := range texts {
		own[v.key(t.of)] = own[v.key(t.of)] || t.is == "名前"
	}
	out := map[string][]role{}
	for _, t := range texts {
		if k := v.key(t.of); t.is == "説明" && !strings.HasPrefix(k, "L") && !own[k] {
			out[k] = append(out[k], t)
		}
	}
	return out
}

// withNames adds, to each mark of a document that points at a shape, the texts the extraction gives that shape: its name, or the note its bracket holds.
func (v *view) withNames(text string, texts []role) string {
	of := map[string][]string{}
	for _, t := range texts {
		if t.is == "名前" {
			of[v.key(t.of)] = append(of[v.key(t.of)], t.id)
		}
	}
	for k, notes := range v.noteOf(texts) {
		for _, t := range notes {
			of[k] = append(of[k], t.id)
		}
	}
	return document.From.ReplaceAllStringFunc(text, func(c string) string {
		return document.NodeID.ReplaceAllStringFunc(c, func(id string) string {
			return strings.Join(append([]string{id}, of[v.key(id)]...), ", ")
		})
	})
}

// key is the number inspect gives the shape an id names; a line's is its own.
func (v *view) key(id string) string {
	if first, _, ok := v.cell(id); ok {
		return first
	}
	n, err := strconv.Atoi(strings.TrimPrefix(id, fmt.Sprintf("p%ds", v.page.Number)))
	if err != nil || n < 1 || n > len(v.shapes) {
		return id
	}
	return v.id(n)
}

// around are the shapes with a name whose box has all of the box of one with no text, the smallest first.
func (v *view) around(id string, named map[string]bool) (out []string) {
	n, err := strconv.Atoi(strings.TrimPrefix(id, fmt.Sprintf("p%ds", v.page.Number)))
	if err != nil || n < 1 || n > len(v.shapes) || named[id] {
		return nil
	}
	for _, u := range v.holders(n) {
		if named[v.id(u.n)] {
			out = append(out, v.id(u.n))
		}
	}
	return out
}

// named are the shapes with a text, of their own or given them by the extraction.
func (v *view) named(texts []role) map[string]bool {
	out := map[string]bool{}
	for id := range v.cellNames() {
		out[id] = true
	}
	units := v.units()
	for _, u := range units {
		out[v.id(u.n)] = strings.TrimSpace(u.text) != ""
	}
	for _, t := range texts {
		if t.is == "名前" {
			out[v.key(t.of)] = true
		}
	}
	for k := range v.noteOf(texts) {
		out[k] = true
	}
	return out
}

// extract writes all that is known of a page, each thing with its number: what the next writer works from.
func (v *view) extract(ties []tie, texts []role, unsure map[string]bool) string {
	units := v.units()
	names := map[string][]string{}
	for id, t := range v.cellNames() {
		names[id] = []string{t}
	}
	for _, u := range units {
		if u.text != "" {
			names[v.id(u.n)] = []string{flat(u.text)}
		}
	}
	for _, t := range texts {
		if t.is == "名前" {
			k := v.key(t.of)
			names[k] = append(names[k], t.text)
		}
	}
	notes, named := v.noteOf(texts), v.named(texts)
	called := func(id string) string {
		if strings.HasPrefix(id, "L") {
			return id
		}
		if n := names[v.key(id)]; len(n) > 0 {
			return id + "「" + strings.Join(n, " ") + "」"
		}
		if n := notes[v.key(id)]; len(n) > 0 {
			var said []string
			for _, t := range n {
				said = append(said, t.id+"「"+t.text+"」")
			}
			return id + "（文字なし。説明は " + strings.Join(said, "、") + "）"
		}
		if in := v.around(v.key(id), named); len(in) > 0 {
			var said []string
			for _, o := range in {
				said = append(said, o+"「"+strings.Join(names[o], " ")+"」")
			}
			return id + "（文字なし。" + strings.Join(said, "、") + " の範囲の中にある）"
		}
		return id + "（文字なし）"
	}
	mark := func(key string, recorded bool) string {
		switch {
		case unsure[key]:
			return " [絵・不確か]"
		case recorded:
			return ""
		}
		return " [絵]"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s の抽出。[絵] は絵から決めたもの。ほかはファイルの記録\n\n## 見出しとページの文字\n", strings.TrimSpace(fmt.Sprintf("p%d %s", v.page.Number, v.where)))
	for _, t := range texts {
		if t.is == "見出し" {
			fmt.Fprintf(&b, "- %s「%s」%s\n", t.id, t.text, mark(t.id, false))
		}
	}
	for _, t := range v.page.BackdropTexts {
		fmt.Fprintf(&b, "- %s「%s」\n", v.at(t.Box), flat(t.Text))
	}
	if v.page.Cells != nil {
		b.WriteString("\n## 文字のあるセル\n")
		for _, l := range v.cellFacts(true) {
			b.WriteString("- " + l + "\n")
		}
	}
	for _, t := range v.page.Tables {
		fmt.Fprintf(&b, "\n## 表 %s\n", v.at(t.Box))
		for _, r := range t.Rows {
			var cells []string
			for _, c := range r {
				cells = append(cells, flat(c))
			}
			b.WriteString("| " + strings.Join(cells, " | ") + " |\n")
		}
	}
	b.WriteString("\n## 図形の位置（位置は左上からのピクセルで x,y 幅x高さ。「中」は範囲の全部が入る図形）\n")
	for _, u := range units {
		if !v.in(u.box) {
			continue
		}
		in := ""
		for _, h := range v.holders(u.n) {
			in += " " + v.id(h.n)
		}
		if in != "" {
			in = " 中:" + in
		}
		fmt.Fprintf(&b, "- %s %s %.0f,%.0f %.0fx%.0f%s\n", called(v.id(u.n)), v.at(u.box), u.box.X, u.box.Y, u.box.W, u.box.H, in)
	}
	on := map[string][]role{}
	for _, t := range texts {
		if t.is == "条件" || t.is == "説明" {
			on[t.of] = append(on[t.of], t)
		}
	}
	joins := map[string][]string{}
	for _, t := range ties {
		for k, e := range t.ends {
			if strings.HasPrefix(e, "L") {
				joins[e] = append(joins[e], fmt.Sprintf("%s（%s）", called(t.ends[1-k]), t.key()))
			}
		}
	}
	for _, dashed := range []bool{false, true} {
		b.WriteString(map[bool]string{false: "\n## 実線\n", true: "\n## 点線\n"}[dashed])
		for _, t := range ties {
			if t.dashed != dashed {
				continue
			}
			key := t.key()
			fmt.Fprintf(&b, "- %s: %s %s %s%s", key, called(t.ends[0]), t.link, called(t.ends[1]), mark(key, t.recorded))
			for _, r := range on[key] {
				fmt.Fprintf(&b, "、%s %s%s", r.is, called(r.id), mark(r.id, false))
			}
			for _, j := range joins[key] {
				fmt.Fprintf(&b, "、途中につながる %s", j)
			}
			b.WriteString("\n")
		}
	}
	b.WriteString("\n## 図形への説明\n")
	for _, t := range texts {
		if t.is == "説明" && !strings.HasPrefix(t.of, "L") {
			fmt.Fprintf(&b, "- %s → %s%s\n", called(t.id), called(t.of), mark(t.id, false))
		}
	}
	for _, k := range []string{"囲み", "単独", "落とす"} {
		b.WriteString("\n## " + k + "\n")
		for _, t := range texts {
			if t.is == k {
				fmt.Fprintf(&b, "- %s%s\n", called(t.id), mark(t.id, false))
			}
		}
	}
	return b.String()
}

var linked = regexp.MustCompile(`(p\d+(?:s\d+|[A-Z]{1,3}\d+))|(--+|-\.+-?|==+)[>ox]?\s*(?:\x01(\d+)\x01)?`)

// stroke is how a chart draws a line: the words on it, and whether it is dashed.
type stroke struct {
	word   string
	dashed bool
}

// labelledEdges are the lines of a chart.
func labelledEdges(chart string) map[[2]string]stroke {
	out := map[[2]string]stroke{}
	piped := regexp.MustCompile(`\|"?([^"|]*)"?\|`)
	for _, l := range strings.Split(chart, "\n") {
		if l = strings.TrimSpace(l); noEdge.MatchString(l) {
			continue
		}
		var words []string
		l = piped.ReplaceAllStringFunc(l, func(m string) string {
			words = append(words, piped.FindStringSubmatch(m)[1])
			return fmt.Sprintf("\x01%d\x01", len(words)-1)
		})
		from, by, joined := "", stroke{}, false
		for _, m := range linked.FindAllStringSubmatch(shown.ReplaceAllString(l, " "), -1) {
			if m[1] == "" {
				by, joined = stroke{by.word, by.dashed || strings.Contains(m[2], ".")}, true
				if m[3] != "" {
					k, _ := strconv.Atoi(m[3])
					by.word = words[k]
				}
				continue
			}
			if joined && from != "" {
				out[[2]string{from, m[1]}] = by
			}
			from, by, joined = m[1], stroke{}, false
		}
	}
	return out
}

// oddities lists what a chart draws twice, or apart from what it stands in.
func (v *view) oddities(text string, texts []role) (out []string) {
	named := v.named(texts)
	for _, m := range mermaid.FindAllStringSubmatch(barred(text), -1) {
		times, held := map[[2]string]int{}, map[string]bool{}
		for _, l := range strings.Split(m[1], "\n") {
			for e := range labelledEdges(l) {
				times[e]++
			}
			if !noEdge.MatchString(strings.TrimSpace(l)) {
				for _, id := range document.NodeID.FindAllString(l, -1) {
					held[v.key(id)] = true
				}
			}
		}
		for e, n := range times {
			if n > 1 && !strings.HasPrefix(strings.TrimSpace(m[1]), "sequenceDiagram") { // two messages are not a line twice
				out = append(out, fmt.Sprintf("同じ線が %d 本: %s -> %s", n, e[0], e[1]))
			}
		}
		for id := range held {
			for _, in := range v.around(id, named) {
				if held[in] {
					out = append(out, fmt.Sprintf("%s の範囲は、資料では %s の範囲の中。図では別の箱", id, in))
					break
				}
			}
		}
	}
	sort.Strings(out)
	return out
}

// alone lists the boxes a chart ties to nothing, with what the page ties them to.
func (v *view) alone(charts []chart, ties []tie, texts []role) (out []string) {
	names := v.cellNames()
	units := v.units()
	for _, u := range units {
		names[v.id(u.n)] = flat(u.text)
	}
	for _, t := range texts {
		if t.is == "名前" {
			names[v.key(t.of)] += t.text
		}
	}
	byLine := map[string]tie{}
	for _, t := range ties {
		byLine[t.key()] = t
	}
	called := func(id string) string {
		if t, ok := byLine[id]; ok {
			return fmt.Sprintf("%s（%s「%s」 %s %s「%s」）の途中", id, t.ends[0], names[v.key(t.ends[0])], t.link, t.ends[1], names[v.key(t.ends[1])])
		}
		return id + "「" + names[v.key(id)] + "」"
	}
	for i, c := range charts {
		for _, box := range c.loose() {
			id, text := box.ID, flat(tag.ReplaceAllString(box.Text, ""))
			if !document.NodeID.MatchString(id) {
				out = append(out, fmt.Sprintf("%d つ目の図の「%s」（番号なし）", i+1, text))
				continue
			}
			if len(ties) == 0 {
				out = append(out, fmt.Sprintf("%d つ目の図の %s「%s」", i+1, id, text))
				continue
			}
			var to []string
			for _, t := range ties {
				for k := range t.ends {
					if v.key(t.ends[k]) == v.key(id) {
						to = append(to, called(t.ends[1-k]))
					}
				}
			}
			for _, t := range texts {
				if t.id == id && t.of != "" {
					to = append(to, called(t.of))
				}
			}
			said := "資料でも線は無い"
			if len(to) > 0 {
				said = "資料では " + strings.Join(to, "、") + " につながる"
			}
			out = append(out, fmt.Sprintf("%d つ目の図の %s「%s」。%s", i+1, id, text, said))
		}
	}
	return out
}

// written tells whether a name stands in one of the texts: a paper that joins a line may be written on it.
func written(texts []line, name string) bool {
	for _, l := range texts {
		if plainLine(name, false).times(l) > 0 {
			return true
		}
	}
	return false
}

// against lists where the charts of a document and the extraction of a page differ.
func (v *view) against(text string, ties []tie, texts []role) (out, undrawn []string) {
	text = barred(text)
	words := map[string][]string{}
	for _, t := range texts {
		if t.is == "条件" {
			words[t.of] = append(words[t.of], t.text)
		}
	}
	holds := map[string]string{} // a note stands for the bracket it is written in
	for shape, notes := range v.noteOf(texts) {
		for _, t := range notes {
			holds[v.key(t.id)] = shape
		}
	}
	named := v.named(texts)
	key := func(id string) string {
		if shape, ok := holds[v.key(id)]; ok {
			return shape
		}
		return v.key(id)
	}
	known := map[[2]string]tie{}
	for _, t := range ties {
		known[[2]string{key(t.ends[0]), key(t.ends[1])}] = t
	}
	drawn, paired := map[[2]string]bool{}, map[[2]string]bool{}
	byLine := map[string]tie{}
	for _, t := range ties {
		byLine[t.key()] = t
	}
	beside := func(line, shape string) bool { // what joins a line on its way, drawn to one of that line's ends
		t, ok := byLine[line]
		return ok && (paired[[2]string{shape, key(t.ends[0])}] || paired[[2]string{shape, key(t.ends[1])}])
	}
	through := func(t tie, from, to string) bool { // drawn as two lines, by way of what joins it
		for _, j := range ties {
			for k, end := range j.ends {
				on := key(j.ends[1-k])
				if end == t.key() && paired[[2]string{from, on}] && paired[[2]string{on, to}] {
					return true
				}
			}
		}
		return false
	}
	onLine := map[string][]line{} // the words the charts write on each line
	for _, m := range mermaid.FindAllStringSubmatch(text, -1) {
		for e, by := range labelledEdges(m[1]) {
			word := by.word
			e = [2]string{key(e[0]), key(e[1])}
			back := [2]string{e[1], e[0]}
			said := e[0] + " -> " + e[1]
			t, ok := known[e]
			if !ok {
				if _, turned := known[back]; turned {
					drawn[back] = true
					if known[back].link != "--" {
						out = append(out, "逆向き: "+said)
					}
				}
				paired[e], paired[back] = true, true
				continue
			}
			drawn[e] = true
			if by.dashed != t.dashed {
				out = append(out, fmt.Sprintf("資料では%s: %s（文書では%s）", map[bool]string{false: "実線", true: "点線"}[t.dashed], said, map[bool]string{false: "実線", true: "点線"}[by.dashed]))
			}
			onLine[t.key()] = append(onLine[t.key()], plainLine(tag.ReplaceAllString(word, "\n"), true))
			want := words[t.key()]
			said1 := plainLine(word, false)
			off := false
			if strings.HasPrefix(strings.TrimSpace(m[1]), "sequenceDiagram") {
				continue // each message has its own words
			}
			for _, w := range want {
				off = off || plainLine(w, true).times(said1) == 0
			}
			for _, others := range words { // the condition of another line
				for _, w := range others {
					off = off || !slices.Contains(want, w) && string(plainLine(w, true).runes) == string(said1.runes)
				}
			}
			if off {
				out = append(out, fmt.Sprintf("条件が違う: %s（抽出「%s」、文書「%s」）", said, strings.Join(want, " "), word))
			}
		}
	}
	names := v.cellNames()
	units := v.units()
	for _, u := range units {
		names[v.id(u.n)] = flat(u.text)
	}
	for _, t := range texts {
		if t.is == "名前" {
			names[key(t.of)] += t.text
		}
	}
	for _, m := range mermaid.FindAllStringSubmatch(text, -1) {
		for _, l := range labelled.FindAllStringSubmatch(m[1], -1) {
			id, says := l[1], tag.ReplaceAllString(l[2]+l[3], "")
			if want := names[v.key(id)]; want != "" && !cellID.MatchString(id) && string(plainLine(says, false).runes) != string(plainLine(want, true).runes) && !(book{v.page.Number, func(int) *model.Page { return v.page }}).worn(id, string(plainLine(says, false).runes)) {
				out = append(out, fmt.Sprintf("名前が違う: %s（抽出「%s」、文書「%s」）", id, want, says))
			}
		}
	}
	for _, t := range ties {
		if e := [2]string{key(t.ends[0]), key(t.ends[1])}; !drawn[e] && !written(onLine[t.ends[0]], names[e[1]]) && !written(onLine[t.ends[1]], names[e[0]]) &&
			!beside(t.ends[0], e[1]) && !beside(t.ends[1], e[0]) && !through(t, e[0], e[1]) {
			near := func(id string) []string { return append([]string{id}, v.around(id, named)...) }
			if slices.ContainsFunc(near(e[0]), func(a string) bool { // drawn from the shape the end lies in
				return slices.ContainsFunc(near(e[1]), func(b string) bool { return paired[[2]string{a, b}] })
			}) {
				continue
			}
			if bare := func(id string) bool { return !strings.HasPrefix(id, "L") && !named[id] }; t.link == "--" && (bare(e[0]) || bare(e[1])) {
				continue // a bracket with nothing to say
			}
			called := func(id string) string {
				if on, ok := byLine[id]; ok {
					return fmt.Sprintf("%s（「%s」 %s 「%s」）の途中", id, names[key(on.ends[0])], on.link, names[key(on.ends[1])])
				}
				return id + "「" + names[id] + "」"
			}
			undrawn = append(undrawn, fmt.Sprintf("%s %s %s %s", t.key(), called(e[0]), t.link, called(e[1])))
		}
	}
	sort.Strings(out)
	return out, undrawn
}

// unnamed lists what a filled sheet leaves without a partner: shapes a line ends on that nothing names, and texts called boxes that no line ends on.
func (v *view) unnamed(ties []tie, texts []role) (shapes, boxes []string) {
	named, notes := v.named(texts), v.noteOf(texts)
	told := map[string]bool{} // what a note or a condition is tied to
	for _, t := range texts {
		if t.is == "説明" || t.is == "条件" {
			told[v.key(t.of)] = true
		}
	}
	at, used := map[string][]string{}, map[string]bool{}
	for _, t := range ties {
		for k, end := range t.ends {
			used[v.key(end)] = true
			bracket := t.link == "--" && (told[t.key()] || !strings.HasPrefix(t.ends[1-k], "L") && told[v.key(t.ends[1-k])]) // its words are tied past it
			if !strings.HasPrefix(end, "L") && !bracket {
				at[v.key(end)] = append(at[v.key(end)], fmt.Sprintf("%s の相手 %s", t.key(), t.ends[1-k]))
			}
		}
	}
	said := map[string]bool{}
	for _, t := range texts {
		said[v.key(t.id)] = said[v.key(t.id)] || t.is != "落とす"
		if t.of != "" {
			used[v.key(t.of)] = true
		}
	}
	for id, with := range at {
		if !named[id] && !said[id] && len(notes[id]) == 0 {
			shapes = append(shapes, id+"（"+strings.Join(with, "、")+"）")
		}
	}
	for _, t := range texts {
		if t.is == "箱" && !used[v.key(t.id)] {
			boxes = append(boxes, t.id+"「"+flat(t.text)+"」")
		}
	}
	sort.Strings(shapes)
	return shapes, boxes
}

// relate writes the sheet to fill; with one filled, it tells what is wrong with it, or writes the extraction.
func relate(v *view, filled, out string) {
	said := ""
	if filled == "" {
		said = v.sheetToAsk()
	} else {
		ties, texts, unsure, wrong := v.answers(string(must(os.ReadFile(filled))))
		if len(wrong) > 0 {
			fmt.Printf("# 直す所 %d\n- %s\n", len(wrong), strings.Join(wrong, "\n- "))
			os.Exit(1)
		}
		said = v.extract(ties, texts, unsure)
		shapes, boxes := v.unnamed(ties, texts)
		for _, l := range []struct {
			title string
			list  []string
		}{{"線につながるのに、名前の無い図形。近くの文字がその名前でないか、絵で確かめる", shapes}, {"「箱」なのに、線につながらない文字。近くの図形の名前でないか、絵で確かめる", boxes}} {
			if len(l.list) > 0 {
				fmt.Fprintf(os.Stderr, "# 知らせ（直す所とは限らない）: %s: %d\n- %s\n", l.title, len(l.list), strings.Join(l.list, "\n- "))
			}
		}
	}
	if out == "" {
		fmt.Print(said)
		return
	}
	if err := os.WriteFile(out, []byte(said), 0o644); err != nil {
		fail(err)
	}
	fmt.Println(out)
}
