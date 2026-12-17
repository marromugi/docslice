package main

import (
	"fmt"
	"html"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"

	"github.com/marromugi/docslice/internal/document"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pytext"
	"github.com/marromugi/docslice/internal/sheetfacts"
)

// line is a text without its marks and spaces; cut[i] says the text may be parted before rune i.
type line struct {
	runes []rune
	cut   []bool
}

// raised are the marks the reader of a file puts around raised, lowered, bold and underlined letters; they are no part of the text.
var raised = regexp.MustCompile(`</?(?:su[pb]|b|u)>`)

// signs stand for what a file says without words: a circle around a choice, a filled cell.
const signs = "○◯◎△▲●■□☐☑✓✔"

const kept = signs + "%"

// plainLine drops marks and spaces. In a source, a space between two Latin words, or a word and a number, parts nothing: else any sentence could be made of its words.
func plainLine(s string, isSource bool) line {
	in := []rune(pytext.NFKC(html.UnescapeString(raised.ReplaceAllString(s, ""))))
	digit := func(i int) bool { return i >= 0 && i < len(in) && unicode.IsDigit(in[i]) }
	latin := func(r rune) bool { return r < 0x250 && (unicode.IsLetter(r) || unicode.IsDigit(r)) }
	l, parted := line{}, true
	last, onlySpace := rune(0), true
	for i, r := range in {
		inNumber := digit(i-1) && digit(i+1) && strings.ContainsRune(".~〜-−/:", r) || strings.ContainsRune("-−", r) && digit(i+1) && (i == 0 || unicode.IsSpace(in[i-1]))
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) && !strings.ContainsRune(kept, r) && !inNumber {
			if r == ',' && digit(i-1) && digit(i+1) {
				continue
			}
			parted = true
			onlySpace = onlySpace && r == ' '
			continue
		}
		parted = parted || strings.ContainsRune(signs, r) || strings.ContainsRune(signs, last)
		if isSource && parted && onlySpace && latin(last) && latin(r) && !(unicode.IsDigit(last) && unicode.IsDigit(r)) {
			parted = false
		}
		l.runes, l.cut = append(l.runes, unicode.ToLower(r)), append(l.cut, parted)
		last, parted, onlySpace = r, false, true
	}
	l.cut = append(l.cut, true)
	return l
}

func (l line) startsWith(at int, o line, from int) (ends []int) {
	for k := 0; at+k < len(l.runes) && from+k < len(o.runes) && l.runes[at+k] == o.runes[from+k]; k++ {
		if l.cut[at+k+1] && o.cut[from+k+1] {
			ends = append(ends, k+1)
		}
	}
	return ends
}

// times is how often l stands in o as a whole, parted at both ends.
func (l line) times(o line) int {
	n := 0
	for i := 0; len(l.runes) > 0 && i+len(l.runes) <= len(o.runes); i++ {
		if o.runes[i] == l.runes[0] && o.cut[i] && o.cut[i+len(l.runes)] && slices.Equal(o.runes[i:i+len(l.runes)], l.runes) {
			n++
		}
	}
	return n
}

// foreign returns the parts of a text that no source text holds.
func foreign(text string, sources []line) []string {
	l := plainLine(text, false)
	n := len(l.runes)
	type start struct{ source, at int }
	starts := map[rune][]start{} // where a word of the sources starts with each letter
	for i, s := range sources {
		for k, r := range s.runes {
			if s.cut[k] {
				starts[r] = append(starts[r], start{i, k})
			}
		}
	}
	cost, next, bad := make([]int, n+1), make([]int, n+1), make([]bool, n+1)
	for i := n - 1; i >= 0; i-- {
		if !l.cut[i] {
			continue
		}
		j := i + 1
		for !l.cut[j] {
			j++
		}
		cost[i], next[i], bad[i] = cost[j]+1000*(j-i), j, true
		try := func(size int) {
			if c := cost[i+size] + 1; c < cost[i] {
				cost[i], next[i], bad[i] = c, i+size, false
			}
		}
		for _, s := range starts[l.runes[i]] {
			for _, size := range l.startsWith(i, sources[s.source], s.at) {
				try(size)
			}
		}
	}
	var out []string
	for i := 0; i < n; i = next[i] {
		if bad[i] {
			out = append(out, string(l.runes[i:next[i]]))
		}
	}
	return out
}

// texts are the texts of the range looked at, each with its place.
func (v *view) texts() []place {
	var out []place
	if c := v.page.Cells; c != nil {
		for _, k := range c.Text.Keys() {
			if e := c.Extent(k); v.holds(e) {
				t, _ := c.Text.Get(k)
				out = append(out, place{sheetfacts.RangeName(e), t})
			}
		}
	}
	for _, t := range v.page.Tables {
		for _, r := range t.Rows {
			for _, cell := range r {
				if v.in(t.Box) {
					out = append(out, place{v.at(t.Box), cell})
				}
			}
		}
	}
	for _, q := range running(v.page) {
		if v.in(q.Frame) {
			out = append(out, place{v.at(q.Frame), strings.TrimSpace(q.Label + "\n" + q.Text)})
		}
	}
	for i, s := range v.shapes {
		if v.in(s.Box) {
			out = append(out, place{fmt.Sprintf("%s 図形 %d", v.at(s.Box), i+1), s.Text})
			for _, t := range s.Plot.Texts() {
				out = append(out, place{fmt.Sprintf("%s 図形 %d", v.at(s.Box), i+1), t})
			}
		}
	}
	return out
}

// sources are the texts a document may copy here: each text, and texts the file holds in cells one after the other.
func (v *view) sources() []line {
	var out []line
	if v.page.Cells != nil {
		out = append(out, plainLine(v.page.Name, true))
	}
	for _, t := range v.texts() {
		out = append(out, plainLine(t.text, true))
	}
	for _, t := range v.page.BackdropTexts {
		if v.in(t.Box) {
			out = append(out, plainLine(t.Text, true))
		}
	}
	return append(out, v.runs()...)
}

// runs joins what the file parts between cells: one character to a cell along a row, with at most one column between, and
// a text that goes on in the cell right below.
func (v *view) runs() []line {
	c := v.page.Cells
	if c == nil {
		return nil
	}
	type cell struct {
		at   model.Span
		text string
	}
	var all []cell
	starts := map[model.Cell]string{}
	for _, k := range c.Text.Keys() {
		at := c.Extent(k)
		t, _ := c.Text.Get(k)
		if t = strings.TrimSpace(t); t != "" && v.holds(at) {
			all = append(all, cell{at, t})
			starts[at.First()] = t
		}
	}
	sort.Slice(all, func(i, j int) bool {
		a, b := all[i].at, all[j].at
		return a.R1 < b.R1 || a.R1 == b.R1 && a.C1 < b.C1
	})
	var out []line
	one := func(x cell) bool { return len([]rune(x.text)) == 1 }
	for i := 0; i < len(all); {
		j, said := i+1, all[i].text
		for j < len(all) && one(all[i]) && one(all[j]) && all[j].at.R1 == all[i].at.R1 && all[j].at.C1-all[j-1].at.C2 <= 2 {
			said += all[j].text
			j++
		}
		if j > i+1 {
			out = append(out, plainLine(said, true))
		}
		i = j
	}
	under := map[model.Cell]bool{} // a cell whose column goes on from the cell above
	for _, x := range all {
		if next := (model.Cell{Row: x.at.R2 + 1, Col: x.at.C1}); starts[next] != "" {
			under[next] = true
		}
	}
	const few = 6 // a name written over cells takes no more; a longer text is found within the whole column
	for _, x := range all {
		said, at, n := x.text, x.at, 1
		for ; n < few || !under[x.at.First()]; n++ {
			below, ok := starts[model.Cell{Row: at.R2 + 1, Col: at.C1}]
			if !ok {
				break
			}
			said += "\n" + below
			at = c.Extent(model.Cell{Row: at.R2 + 1, Col: at.C1})
			if n < few {
				out = append(out, plainLine(said, true))
			}
		}
		if n > few {
			out = append(out, plainLine(said, true))
		}
	}
	return out
}

type kind int

const (
	body    kind = iota // held against the places its marks name
	heading             // a heading, a text of a chart (a numbered box is held against its shape besides), or the first row of a table: held against every page compared
	picture             // read from a picture
)

// passage is a part of a document with the places it is from.
type passage struct {
	text  string
	line  int
	kind  kind
	marks []string // "p2", "p2 B2:H9", "p2s12"
}

var (
	rule      = regexp.MustCompile(`^\s*\|?[\s:|-]+\|?\s*$`)
	bullet    = regexp.MustCompile(`^\s*(?:>\s*)*(?:[-*+]\s+)?`)
	tag       = regexp.MustCompile(`</?[a-zA-Z][^>]*>`)
	link      = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	spelled   = regexp.MustCompile(`([^!-])--\s+"?([^-|>"]+?)"?\s+--+>`) // -- Yes -->
	dotted    = regexp.MustCompile(`-\.\s+"?([^|">]+?)"?\s+\.-+>`)       // -. Yes .->
	thick     = regexp.MustCompile(`([^!=])==\s+"?([^=|">]+?)"?\s+==+>`) // == Yes ==>
	labelled  = regexp.MustCompile(`\b(p\d+(?:s\d+|[A-Z]{1,3}\d+))\s*[\[({>]+/?\s*(?:"([^"]*)"|([^"\])}]*))`)
	subtitled = regexp.MustCompile(`^subgraph\s+([^\[]+)$`)
)

// passagesOf parts a document. A mark on a line of its own holds until the next one; a mark within a line is for that line alone.
func passagesOf(text string) []passage {
	var out []passage
	var now, here []string
	fromPicture, herePicture, fence, chart, since := false, false, false, false, 0
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		here, herePicture = now, fromPicture
		if all := document.From.FindAllStringSubmatch(l, -1); all != nil {
			var marks []string
			for _, m := range all {
				marks = append(marks, document.Split(m[2])...)
			}
			read := all[0][1] != "from"
			if strings.TrimSpace(document.Comment.ReplaceAllString(l, "")) == "" {
				now, fromPicture, since = marks, read, i+1
				continue
			}
			here, herePicture = marks, read
		}
		l = strings.TrimSpace(document.Comment.ReplaceAllString(l, ""))
		if l == "" && fromPicture && !fence && len(out) > 0 && out[len(out)-1].kind == picture && out[len(out)-1].line >= since {
			now, fromPicture = nil, false // what is read from a picture ends at the first empty line: nothing after it goes unheld
		}
		add := func(t string, k kind) {
			if len(plainLine(t, false).runes) == 0 {
				return
			}
			if herePicture && (k != heading || chart) {
				k = picture
			}
			out = append(out, passage{t, i + 1, k, here})
		}
		switch {
		case strings.HasPrefix(l, "```"):
			fence = !fence
			chart = fence && strings.HasPrefix(l, "```mermaid")
		case chart:
			if strings.HasPrefix(l, "%%") && !strings.HasPrefix(l, "%%{") { // not shown, but read by the next reader
				add(strings.TrimLeft(l, "% "), heading)
			} else if m := subtitled.FindStringSubmatch(l); m != nil {
				add(m[1], heading)
			} else if !noEdge.MatchString(l) || strings.HasPrefix(l, "subgraph") {
				for _, m := range keptText.FindAllStringSubmatch(l, -1) {
					add(tag.ReplaceAllString(strings.Join(m[1:], " "), " "), heading)
				}
			}
		case strings.HasPrefix(l, "#"):
			add(strings.TrimLeft(l, "# "), heading)
		case rule.MatchString(l):
		default:
			l = link.ReplaceAllString(image.ReplaceAllString(l, " $1 "), " $1 ")
			l = tag.ReplaceAllString(l, "\n")
			if !strings.HasPrefix(l, "|") {
				add(bullet.ReplaceAllString(l, ""), body)
				continue
			}
			k := body
			if i+1 < len(lines) && rule.MatchString(lines[i+1]) && strings.Contains(lines[i+1], "-") {
				if k = heading; herePicture {
					k = picture
				}
			}
			for _, c := range strings.Split(strings.ReplaceAll(l, `\|`, " "), "|") {
				add(c, k)
			}
		}
	}
	return out
}

// unused lists, with its place, each text of a page that no part of the document marked with that place holds; and the texts
// the document holds fewer times than the page does, which a wide mark hides.
func unused(v *view, parts []passage, b book) (none, fewer []string) {
	type spot struct {
		box   model.Box
		shape int
		row   int         // of a sheet, else -1
		cells *model.Span // of a sheet, else nil
		name  string
		text  string
	}
	var spots []spot
	if c := v.page.Cells; c != nil {
		for _, k := range c.Text.Keys() {
			at := c.Extent(k)
			t, _ := c.Text.Get(k)
			spots = append(spots, spot{c.Box(at), 0, at.R1, &at, sheetfacts.RangeName(at), t})
		}
	}
	for _, t := range v.page.Tables {
		rows := t.Plain // a list may be numbered in the document its own way
		if rows == nil {
			rows = t.Rows
		}
		for _, r := range rows {
			for _, cell := range r {
				spots = append(spots, spot{t.Box, 0, -1, nil, v.at(t.Box), cell})
			}
		}
	}
	for _, q := range running(v.page) {
		spots = append(spots, spot{q.Frame, 0, -1, nil, v.at(q.Frame), q.Text})
	}
	for i, s := range v.shapes {
		spots = append(spots, spot{s.Box, i + 1, -1, nil, fmt.Sprintf("%s（図形 p%ds%d）", v.at(s.Box), v.page.Number, i+1), s.Text})
	}
	type said struct {
		l        line
		covers   []*view
		shapes   map[int]bool
		anywhere bool
	}
	var doc []said
	for _, p := range parts {
		d := said{l: plainLine(p.text, false), shapes: map[int]bool{}, anywhere: p.kind == heading}
		for _, m := range p.marks {
			w, shape, err := b.place(m)
			if err != nil || w.page.Number != v.page.Number {
				continue
			}
			if shape > 0 {
				d.shapes[shape] = true
			} else {
				d.covers = append(d.covers, w)
			}
		}
		if d.anywhere || len(d.covers)+len(d.shapes) > 0 {
			doc = append(doc, d)
		}
	}
	var names []line // a name written over two cells
	for _, l := range v.sources() {
		names = append(names, plainLine(string(l.runes), false))
	}
	type hit struct{ at, n int }
	found := map[string][]hit{}
	hits := func(l line) []hit { // where the document holds a text, looked for once
		key := string(l.runes)
		all, ok := found[key]
		if !ok {
			for i, d := range doc {
				if n := l.times(d.l); n > 0 {
					all = append(all, hit{i, n})
				}
			}
			found[key] = all
		}
		return all
	}
	times := func(l line, s spot, here bool) int {
		n := 0
		for _, h := range hits(l) {
			d := doc[h.at]
			ok := !here || d.anywhere || s.shape > 0 && d.shapes[s.shape]
			for _, w := range d.covers {
				ok = ok || s.cells != nil && w.holds(*s.cells) || s.cells == nil && w.in(s.box)
			}
			if ok {
				n += h.n
			}
		}
		return n
	}
	rows := map[int][]string{}
	var order []int
	total, held, where := map[string]int{}, map[string]int{}, map[string][]string{}
	shown := map[string]string{}
	for _, s := range spots {
		whole := plainLine(s.text, false)
		for _, part := range strings.FieldsFunc(s.text, func(r rune) bool { return r == '\n' || r == '\v' || r == '\r' }) {
			l := plainLine(part, false)
			if len(l.runes) == 0 {
				continue
			}
			key := string(l.runes)
			ways := []line{l, whole}
			for _, n := range names {
				if len(n.runes) > len(l.runes) && strings.Contains(string(n.runes), key) {
					ways = append(ways, n)
				}
			}
			here, all := 0, 0
			for _, w := range ways {
				here = max(here, times(w, s, true))
			}
			if _, ok := held[key]; !ok {
				for _, w := range ways {
					all = max(all, times(w, s, false))
				}
				held[key] = all
			}
			text := strings.TrimSpace(part)
			total[key]++
			shown[key] = text
			where[key] = append(where[key], s.name)
			if here > 0 {
				continue
			}
			total[key]-- // told of with its place
			if s.row < 0 {
				none = append(none, fmt.Sprintf("p%d %s「%s」", v.page.Number, s.name, text))
				continue
			}
			if rows[s.row] == nil {
				order = append(order, s.row)
			}
			rows[s.row] = append(rows[s.row], fmt.Sprintf("%s「%s」", s.name, text))
		}
	}
	for i, shape := range v.shapes { // a chart is told of once, with what of it is left out
		var out []string
		texts := shape.Plot.Texts()
		for _, t := range texts {
			if l := plainLine(t, false); len(l.runes) > 0 && times(l, spot{box: shape.Box, shape: i + 1}, true) == 0 {
				out = append(out, t)
			}
		}
		if len(out) > 0 {
			few := out[:min(8, len(out))]
			none = append(none, fmt.Sprintf("p%d %s（グラフ p%ds%d） 題名、項目、値 %d 個のうち %d 個「%s」", v.page.Number, v.at(shape.Box), v.page.Number, i+1, len(texts), len(out), strings.Join(few, "」「")))
		}
	}
	sort.Ints(order)
	for _, r := range order { // what one row leaves out is told of together
		none = append(none, fmt.Sprintf("p%d %s", v.page.Number, strings.Join(rows[r], " ")))
	}
	for key, n := range total {
		if held[key] < n {
			fewer = append(fewer, fmt.Sprintf("p%d「%s」 資料に %d、文書に %d: %s", v.page.Number, shown[key], len(where[key]), held[key], strings.Join(where[key], "、")))
		}
	}
	sort.Strings(fewer)
	return none, fewer
}

// shaped is a box written with its shape by name: p1s2@{ shape: doc, label: "Form" }.
var shaped = regexp.MustCompile(`\b(p\d+(?:s\d+|[A-Z]{1,3}\d+))@\{([^}\n]*)\}`)
var shapeLabel = regexp.MustCompile(`\blabel:\s*"([^"]*)"`)

var (
	someone = regexp.MustCompile(`^(?:create\s+)?(?:participant|actor)\s+(\S+)(?:\s+as\s+(.+))?$`)
	message = regexp.MustCompile(`^([^\s:]+?)\s*(<<)?(--?)(?:>>|>|x|\))\s*[+-]?\s*([^\s:]+)\s*:\s*(.*)$`)
	remark  = regexp.MustCompile(`^(?i:note)\s+(?:over|left of|right of)\s+[^:]+:\s*(.*)$`)
	framed  = regexp.MustCompile(`^(?:alt|else|opt|loop|par|and|critical|option|break|box)\s+(.+)$`)
	status  = regexp.MustCompile(`^state\s+"([^"]*)"\s+as\s+(\S+)`)
	told    = regexp.MustCompile(`^([^\s:]+)\s*:\s*(.+)$`)
	moves   = regexp.MustCompile(`^(\S+)\s*-->\s*([^\s:]+)\s*:\s*(.+)$`)
	column  = regexp.MustCompile(`^[^\s"|]+\s+([^\s"|]+)(?:\s+(?:PK|FK|UK)(?:\s*,\s*(?:PK|FK|UK))*)?(?:\s+"([^"]*)")?$`)
	related = regexp.MustCompile(`^(\S+)\s+[|}o]{2}(--|\.\.)[|{o]{2}\s+(\S+)\s*:\s*(.*)$`)
	trimmed = strings.NewReplacer(`"`, "", "<br>", "\n", "<br/>", "\n")
)

// asFlow writes a chart of who sends what, of states, or of what belongs to what the way a flowchart is written, line for line.
func asFlow(chart string) string {
	lines := strings.Split(chart, "\n")
	first := 1 // after ```mermaid
	for first < len(lines) && (strings.TrimSpace(lines[first]) == "" || strings.HasPrefix(strings.TrimSpace(lines[first]), "%%")) {
		first++
	}
	if first >= len(lines) {
		return chart
	}
	kind := strings.TrimSpace(lines[first])
	if kind != "sequenceDiagram" && kind != "erDiagram" && !strings.HasPrefix(kind, "stateDiagram") {
		return chart
	}
	box := func(id, text string) string {
		return id + `["` + strings.ReplaceAll(trimmed.Replace(text), "\n", "<br>") + `"]`
	}
	for i := first + 1; i < len(lines); i++ {
		l := strings.TrimSpace(lines[i])
		if strings.HasPrefix(l, "%%") {
			continue
		}
		switch {
		case kind == "sequenceDiagram":
			if m := someone.FindStringSubmatch(l); m != nil && m[2] != "" {
				l = box(m[1], m[2])
			} else if m != nil {
				l = box("x", m[1])
			} else if m := remark.FindStringSubmatch(l); m != nil {
				l = box("x", m[1])
			} else if m := framed.FindStringSubmatch(l); m != nil {
				l = box("x", m[1])
			} else if m := message.FindStringSubmatch(l); m != nil {
				l = m[1] + map[string]string{"-": " -->", "--": " -.->"}[m[3]] + `|"` + trimmed.Replace(m[5]) + `"| ` + m[4]
			}
		case strings.HasPrefix(kind, "stateDiagram"):
			if m := status.FindStringSubmatch(l); m != nil {
				l = box(m[2], m[1])
			} else if m := moves.FindStringSubmatch(l); m != nil {
				l = m[1] + ` -->|"` + trimmed.Replace(m[3]) + `"| ` + m[2]
			} else if m := told.FindStringSubmatch(l); m != nil {
				l = box(m[1], m[2])
			}
		case kind == "erDiagram":
			if m := related.FindStringSubmatch(l); m != nil {
				l = m[1] + map[string]string{"--": " ---", "..": " -.-"}[m[2]] + `|"` + trimmed.Replace(m[4]) + `"| ` + m[3]
			} else if m := column.FindStringSubmatch(l); m != nil {
				l = box("x", m[1]) + box("x", m[2])
			}
		}
		lines[i] = l
	}
	return strings.Join(lines, "\n")
}

// barred writes the words of a chart the one way the rest reads them: those on its lines as -->|Yes|, and a box as p1s2["Form"].
func barred(text string) string {
	text = mermaid.ReplaceAllStringFunc(text, func(chart string) string {
		return shaped.ReplaceAllStringFunc(asFlow(chart), func(box string) string {
			m := shaped.FindStringSubmatch(box)
			if l := shapeLabel.FindStringSubmatch(m[2]); l != nil {
				return m[1] + `["` + l[1] + `"]`
			}
			return m[1]
		})
	})
	text = spelled.ReplaceAllString(text, "$1-->|$2|")
	text = dotted.ReplaceAllString(text, "-.->|$1|")
	return thick.ReplaceAllString(text, "$1==>|$2|")
}
