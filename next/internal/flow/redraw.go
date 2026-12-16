package flow

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/marromugi/docslice/internal/kinds"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pyjson"
	"github.com/marromugi/docslice/internal/pytext"
)

// LinesKey is the key of the question that has every line of a flow written out from its picture.
const LinesKey = "lines"

// linesSlot starts an answer that writes out every line: `lines=1>2 2>3:あり 3-4`. `a>b` is a line from a to b with
// an arrow at b, `a-b` one with no arrow; `:` puts a label on it. `lines=-` is a flow with no line.
const linesSlot = "lines="

// pick is what a number of the lines question stands for: a box, or a text no box holds.
type pick struct {
	n    *node
	text *model.Shape
}

func (p pick) box() model.Box {
	if p.n != nil {
		return p.n.box
	}
	return p.text.Box
}

func (p pick) name() string {
	if p.n != nil {
		return called(p.n, "")
	}
	return pytext.Bare(p.text.Text)
}

// numbered lists what the lines question numbers, by place: the boxes, the texts no box holds, and the lane headers
// the shapes give, so that the numbers are the same whatever the lanes question is answered.
func (b *building) numbered() []pick {
	var out []pick
	for _, n := range b.nodes {
		out = append(out, pick{n: n})
	}
	for _, f := range b.free {
		out = append(out, pick{text: f})
	}
	for _, s := range b.headed {
		out = append(out, pick{text: s})
	}
	sort.SliceStable(out, func(i, j int) bool { return byPlace(out[i].box(), out[j].box()) })
	return out
}

// written is one line of an answer that writes the lines out.
type written struct {
	from, to      int // 1-based, into numbered
	arrow, dashed bool
	label         string
}

// readLines reads an answer that writes every line out, against how many things are numbered.
func readLines(value string, count int) ([]written, string) {
	rest, ok := strings.CutPrefix(strings.TrimSpace(value), linesSlot)
	if !ok {
		return nil, "an answer to the lines question starts with " + linesSlot
	}
	if strings.TrimSpace(rest) == "-" {
		return []written{}, ""
	}
	tokens, ok := lineTokens(rest)
	if !ok {
		return nil, "a quoted label is not closed"
	}
	var out []written
	for _, token := range tokens {
		pair, label, _ := strings.Cut(token, ":")
		if strings.HasPrefix(label, `"`) {
			label, _ = strconv.Unquote(label)
		}
		sep, arrow, dashed := "-", false, false
		switch {
		case strings.Contains(pair, "~>"):
			sep, arrow, dashed = "~>", true, true
		case strings.Contains(pair, ">"):
			sep, arrow = ">", true
		case strings.Contains(pair, "~"):
			sep, dashed = "~", true
		}
		a, z, ok := strings.Cut(pair, sep)
		from, errA := strconv.Atoi(a)
		to, errZ := strconv.Atoi(z)
		if !ok || errA != nil || errZ != nil {
			return nil, pytext.Repr(token) + " is not a>b, a-b, a~>b, a~b, or one of them with :label"
		}
		if from < 1 || to < 1 || from > count || to > count {
			return nil, fmt.Sprintf("%s names a number not from 1 to %d", pytext.Repr(token), count)
		}
		w := written{from, to, arrow, dashed, label}
		if !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	if len(out) == 0 {
		return nil, "an answer to the lines question writes at least one line, or lines=-"
	}
	return out, ""
}

// lineTokens splits an answer's lines at blanks, keeping a label in double quotes whole: 2>3:"OK 後で".
func lineTokens(s string) ([]string, bool) {
	var out []string
	var cur strings.Builder
	quoted := false
	for _, r := range s {
		switch {
		case r == '"' && (!quoted || !strings.HasSuffix(cur.String(), `\`)):
			quoted = !quoted
			cur.WriteRune(r)
		case !quoted && unicode.IsSpace(r):
			if cur.Len() > 0 {
				out, cur = append(out, cur.String()), strings.Builder{}
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out, !quoted
}

// redraw puts the lines an answer writes out in place of the lines read from the page, and reports whether it did.
// A text that a line runs to becomes a box; one that a label is written as is that label. The lines of the page
// become free of the flow: what they would have said is the answer's.
func (b *building) redraw(picks []pick) bool {
	given, own := b.answers[LinesKey]
	if !own || given == "" {
		return false
	}
	if given == kinds.Accept {
		b.applied = append(b.applied, LinesKey)
		b.linesSaid = true
		return false
	}
	lines, why := readLines(given, len(picks))
	for _, w := range lines {
		for _, k := range []int{w.from, w.to} {
			if p := picks[k-1]; why == "" && p.text != nil && slices.Contains(b.headed, p.text) {
				why = fmt.Sprintf("%d heads a lane, and a line does not end at a lane's header", k)
			}
		}
	}
	if why != "" {
		b.refused[LinesKey] = why
		return false
	}
	b.applied = append(b.applied, LinesKey)
	b.linesSaid, b.redrawn = true, true
	for key := range b.answers { // what an end or a label of the page's lines was answered is replaced by the lines written
		if key != LinesKey && (strings.HasPrefix(key, "e") || strings.HasPrefix(key, "t")) {
			b.refused[key] = "the lines written out replace it"
		}
	}
	boxOf := map[int]*node{}
	at := func(k int) *node {
		if n, ok := boxOf[k]; ok {
			return n
		}
		p := picks[k-1]
		n := p.n
		if n == nil {
			n = textNode(p.text, true)
			b.nodes = append(b.nodes, n)
			b.removeFree(p.text)
		}
		boxOf[k] = n
		return n
	}
	for i, w := range lines {
		from, to := at(w.from), at(w.to)
		a, z := from.box.Centre(), to.box.Centre()
		ln := &model.Line{ID: "answer-" + strconv.Itoa(i+1), Box: model.Union([]model.Box{{X: a.X, Y: a.Y}, {X: z.X, Y: z.Y}}),
			Ends: [2]model.Point{a, z}, Path: []model.Point{a, z}, Arrow: [2]bool{false, w.arrow}, Dashed: w.dashed}
		e := &edge{line: ln, ends: [2]end{{n: from}, {n: to}}}
		if w.label != "" {
			e.label = w.label
			if f := b.freeText(w.label); f != nil {
				b.removeFree(f)
			} else if !b.saidBy(picks, w.label) {
				b.written++
			}
		}
		b.edges, b.byLine[ln] = append(b.edges, e), e
	}
	return true
}

// saidBy reports whether a numbered text says a label.
func (b *building) saidBy(picks []pick, label string) bool {
	for _, p := range picks {
		if p.text != nil && pytext.Bare(p.text.Text) == pytext.Bare(label) {
			return true
		}
	}
	return false
}

// freeText returns the free text that says a label, or nil.
func (b *building) freeText(label string) *model.Shape {
	for _, f := range b.free {
		if pytext.Bare(f.Text) == pytext.Bare(label) {
			return f
		}
	}
	return nil
}

// unsure reports whether a line's end was found by position or not found.
func (b *building) unsure() bool {
	for _, e := range b.edges {
		for _, x := range e.ends {
			if x.n == nil || x.mark != "" {
				return true
			}
		}
	}
	return false
}

// linesQuestion asks for every line of the flow written out from its picture, when the page leaves any line in
// doubt: an end found by position or not found, a box no line reaches, or a text made a box.
func (b *building) linesQuestion(f *Flow) *Question {
	if b.linesSaid || b.answers[Every] == kinds.Accept || !b.unsure() && len(f.Alone)+len(f.Guessed) == 0 {
		return nil
	}
	number := map[*node]int{}
	q := Question{Key: LinesKey, Question: asked("フロー図の線を、絵のとおりに全部書き出してください。数字は箱と文字に付けた番号です"),
		Write: "lines= に続けて、線を 1 本ずつ空白で区切って書く。a>b は a から b への矢印、a-b は矢印のない線、点線は a~>b と a~b。ラベルは :ラベル で付け、空白を含むなら \"ラベル\" と囲む。" +
			"例: lines=1>2 2>3:はい 2>4:いいえ 4-5。線が 1 本もなければ lines=-"}
	var boxes []model.Box
	named := map[string]bool{} // texts the boxes took as their names
	for _, n := range b.nodes {
		if n.shape != "文字" { // a box made from a text keeps that text's number
			for id := range n.told {
				named[id] = true
			}
		}
	}
	for k, p := range b.picks {
		if p.text != nil && named[p.text.ID] {
			continue
		}
		name, box := strconv.Itoa(k+1), p.box()
		if p.n != nil {
			number[p.n] = k + 1
		}
		for _, n := range b.nodes { // a text a line's end made a box after the numbering
			if p.text != nil && n.ids[p.text.ID] && len(n.ids) == 1 {
				number[n] = k + 1
			}
		}
		boxes = append(boxes, box)
		q.Texts = append(q.Texts, pyjson.Member{Key: name, Value: asked(p.name())})
		q.Marks = append(q.Marks, Mark{Name: name, Box: &box})
	}
	var now []string
	for _, e := range b.edges {
		from, to, _, _ := e.run()
		if number[from] == 0 || number[to] == 0 {
			continue
		}
		sep := "-"
		if e.hasArrow() {
			sep = ">"
		}
		if e.line.Dashed {
			sep = "~" + strings.TrimPrefix(sep, "-")
		}
		w := strconv.Itoa(number[from]) + sep + strconv.Itoa(number[to])
		if label := strings.NewReplacer(byPosition, "", unsettled, "").Replace(e.label); label != "" {
			if strings.ContainsAny(label, " 　:\"") {
				label = strconv.Quote(label)
			}
			w += ":" + label
		}
		now = append(now, w)
	}
	value := linesSlot + "-"
	if len(now) > 0 {
		value = linesSlot + strings.Join(now, " ")
	}
	q.Options = append(q.Options, Option{asked("いまのまま。決まらない線の端は、端ごとの質問で答える"), kinds.Accept},
		Option{asked("書き出したとおり（" + strings.TrimPrefix(value, linesSlot) + "）。端の決まらない線は外す"), value})
	for _, ln := range b.links { // a line that loops round the boxes is in the picture too
		boxes = append(boxes, ln.Box)
	}
	q.Box = model.Union(boxes)
	return &q
}
