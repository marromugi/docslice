package steps

import (
	"html"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/marromugi/docslice/internal/pytext"
)

// Unfounded is a text of a draft that no source holds: not the file, not the page.md before it, not the person's words.
type Unfounded struct {
	Text string
	Near string // the file's text most like it; "" when none is
}

// sources are the texts a draft may be made of, as unmarked leaves them.
type sources struct {
	all   string          // every one of them, apart from each other
	whole map[string]bool // those that may stand side by side in one line or cell
	ends  []int           // the lengths of those in whole, longest first
	file  []string        // the file's, as they are, to name one that is near
}

func sourcesOf(file []string, others ...string) *sources {
	s := &sources{whole: map[string]bool{}, file: file}
	var all []string
	lengths := map[int]bool{}
	add := func(t string) {
		if t = plainText(t); t != "" {
			all, s.whole[t], lengths[len(t)] = append(all, t), true, true
		}
	}
	for _, t := range file {
		add(t)
		for _, line := range strings.FieldsFunc(t, func(r rune) bool { return strings.ContainsRune("\n\v\r  ", r) }) {
			add(line)
		}
	}
	for _, t := range others {
		add(t)
	}
	for n := range lengths {
		s.ends = append(s.ends, n)
	}
	slices.SortFunc(s.ends, func(a, b int) int { return b - a })
	s.all = strings.Join(all, apart)
	return s
}

var (
	footnote   = regexp.MustCompile(`\[\^[^\]\s]+\]:?`)
	htmlTag    = regexp.MustCompile(`</?[a-zA-Z][^<>]*>`)
	breakTag   = regexp.MustCompile(`(?i)<br\s*/?>`)
	comment    = regexp.MustCompile(`(?s)<!--.*?-->`)
	link       = regexp.MustCompile(`(!?)\[([^\[\]]*)\]\(([^()\s]*)\)`)
	lineMarks  = regexp.MustCompile(`^\s*(?:#{1,6}[ \t]+|>[ \t]?|[-*+][ \t]+|[0-9]+[.)][ \t]+)`)
	tableRule  = regexp.MustCompile(`^\s*\|[ \t:|-]+$`)
	oneQuote   = strings.NewReplacer("”", `"`, "“", `"`)
	noEmphasis = strings.NewReplacer("`", "", "~~", "")
)

// plainText is a text as a draft's are compared with it.
func plainText(s string) string {
	s = footnote.ReplaceAllString(htmlTag.ReplaceAllString(breakTag.ReplaceAllString(s, " "), ""), "")
	return pytext.Strip(unmarked(noEmphasis.Replace(oneQuote.Replace(html.UnescapeString(s)))))
}

// unfounded returns what a draft writes that no source holds, each once, in its order.
func (s *sources) unfounded(draft string) []Unfounded {
	var out []Unfounded
	seen := map[string]bool{}
	for _, u := range unitsOf(draft) {
		for _, t := range s.strange(u) {
			if !seen[t] {
				seen[t] = true
				out = append(out, Unfounded{t, s.near(t)})
			}
		}
	}
	return out
}

// between is what may join two texts in one line: white space and punctuation, but not inside a number or a word.
const between = " \t　:：、，,・/／()（）「」"

// strange returns the parts of one line or cell no source holds.
func (s *sources) strange(unit string) []string {
	if s.holds(plainText(unit)) {
		return nil
	}
	var out []string
	runes := []rune(breakTag.ReplaceAllString(unit, "\n"))
	from := 0
	part := func(to int) {
		t := string(runes[from:to])
		if p := plainText(t); p != "" && !s.holds(p) {
			out = append(out, pytext.Strip(t))
		}
	}
	for i, r := range runes {
		if r != '\n' {
			if !strings.ContainsRune(between, r) {
				continue
			}
			if i > 0 && i+1 < len(runes) && latin(runes[i-1]) != 0 && latin(runes[i+1]) != 0 {
				continue
			}
		}
		part(i)
		from = i + 1
	}
	part(len(runes))
	return out
}

func (s *sources) holds(t string) bool {
	if strings.IndexFunc(t, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsSymbol(r) }) < 0 {
		return true // punctuation alone
	}
	return s.whole[t] || s.inOne(t) || s.joined(t)
}

// inOne says whether one source holds t, cut inside no number and no Latin word.
func (s *sources) inOne(t string) bool {
	runes := []rune(t)
	first, last := latin(runes[0]), latin(runes[len(runes)-1])
	for at := 0; ; {
		i := strings.Index(s.all[at:], t)
		if i < 0 {
			return false
		}
		i += at
		end := i + len(t)
		if (first == 0 || i == 0 || latin(rune(s.all[i-1])) != first) && (last == 0 || end == len(s.all) || latin(rune(s.all[end])) != last) {
			return true
		}
		at = i + 1
	}
}

// joined says whether t is whole sources side by side. One of a single character needs white space beside it, or any
// word could be put together from single ones.
func (s *sources) joined(t string) bool {
	reached := make([]bool, len(t)+1)
	reached[0] = true
	for i := range t {
		if !reached[i] {
			continue
		}
		at := i
		if i > 0 && t[i] == ' ' {
			at++
		}
		for _, n := range s.ends {
			end := at + n
			if end > len(t) || !s.whole[t[at:end]] {
				continue
			}
			if len([]rune(t[at:end])) == 1 && !((at == 0 || t[at-1] == ' ') && (end == len(t) || t[end] == ' ')) {
				continue
			}
			if at == i && i > 0 && latin(rune(t[i-1])) != 0 && latin(rune(t[i-1])) == latin(rune(t[i])) {
				continue
			}
			reached[end] = true
		}
	}
	return reached[len(t)]
}

// near returns the file's text that is the fewest changes away from t, when at least half of t is as it is there.
func (s *sources) near(t string) string {
	want := []rune(plainText(t))
	best, out := len(want)/2+1, ""
	for _, f := range s.file {
		have := []rune(plainText(f))
		if d := len(have) - len(want); len(have) == 0 || d >= best || -d >= best {
			continue
		}
		if d := changes(want, have); d < best {
			best, out = d, f
		}
	}
	return out
}

// changes counts the characters to put in, take out or change to make a from b.
func changes(a, b []rune) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i, x := range a {
		corner := row[0]
		row[0] = i + 1
		for j, y := range b {
			cost := corner
			if x != y {
				cost++
			}
			corner = row[j+1]
			row[j+1] = min(cost, row[j]+1, row[j+1]+1)
		}
	}
	return row[len(b)]
}

// unitsOf returns the texts of Markdown line by line, a table's cell by cell, and a Mermaid diagram's label by label.
func unitsOf(markdown string) []string {
	var out []string
	markdown = comment.ReplaceAllString(strings.ReplaceAll(markdown, "\r\n", "\n"), "")
	var mermaid []string
	fence, isMermaid := "", false
	for _, line := range strings.Split(markdown, "\n") {
		t := strings.TrimSpace(line)
		switch {
		case fence != "":
			switch {
			case strings.HasPrefix(t, fence) && strings.Trim(t, fence[:1]) == "":
				out, mermaid, fence = append(out, labels(mermaid)...), nil, ""
			case isMermaid:
				mermaid = append(mermaid, t)
			default:
				out = append(out, line)
			}
		case strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~"):
			fence, isMermaid = t[:3], strings.HasPrefix(strings.TrimLeft(t, "`~ "), "mermaid")
		case tableRule.MatchString(line) || strings.Trim(t, "-*_= ") == "":
		default:
			out = append(out, lineUnits(line)...)
		}
	}
	return append(out, labels(mermaid)...)
}

func lineUnits(line string) []string {
	var out []string
	line = link.ReplaceAllStringFunc(line, func(l string) string {
		m := link.FindStringSubmatch(l)
		if m[1] == "" { // a link's address is a text too; a picture's is a file's name
			out = append(out, m[3])
			return m[2]
		}
		if m[2] != "図" && m[2] != "絵" && m[2] != "表" {
			out = append(out, m[2])
		}
		return "\n"
	})
	if strings.HasPrefix(strings.TrimSpace(line), "|") {
		return append(out, strings.Split(strings.ReplaceAll(line, `\|`, "／"), "|")...)
	}
	for _, part := range strings.Split(strings.ReplaceAll(line, "<t", "\n<t"), "\n") {
		for {
			mark := lineMarks.FindString(part)
			if mark == "" {
				break
			}
			part = part[len(mark):]
		}
		out = append(out, part)
	}
	return out
}

var (
	quoted     = regexp.MustCompile(`"([^"]*)"`)
	edgeLabel  = regexp.MustCompile(`\|([^|]*)\|`)
	edgeText   = regexp.MustCompile(`(?:--|==|-\.)\s+([^-=.|>\s][^|>]*?)\s+(?:-{2,}|={2,}|\.+-)[>ox]?`)
	nodeLabel  = regexp.MustCompile(`([\p{L}\p{N}_]+)?\s*(?:[\[({]+[/\\]?|>)([^\[\](){}]*)[/\\]?[\])}]+`)
	nodeName   = regexp.MustCompile(`[\p{L}\p{N}_]+(?:[ \t]+[\p{L}\p{N}_]+)*`)
	classOf    = regexp.MustCompile(`:::[\w-]+`)
	arrow      = regexp.MustCompile(`[<ox]?(?:-{2,}|={2,}|-\.+-?|~{3,})[>ox]?\s`)
	noLabel    = regexp.MustCompile(`^(?:flowchart|graph|direction|classDef|class|style|linkStyle|click|end|%%)(?:\s|$|%)`)
	diagramTop = regexp.MustCompile(`^(?:flowchart|graph)(?:\s|$)`)
)

// labels returns what a flowchart shows: the labels of its boxes, lines and groups, and the name of a box with none.
// Any other diagram is taken line by line.
func labels(lines []string) []string {
	first := slices.IndexFunc(lines, func(l string) bool { return l != "" && !strings.HasPrefix(l, "%%") })
	if first < 0 {
		return nil
	}
	if !diagramTop.MatchString(lines[first]) {
		return lines[first+1:]
	}
	var out, names []string
	labelled := map[string]bool{}
	for _, line := range lines[first+1:] {
		if noLabel.MatchString(line) {
			continue
		}
		line, isGroup := strings.CutPrefix(line, "subgraph ")
		take := func(re *regexp.Regexp, with func(m []string) string) {
			line = re.ReplaceAllStringFunc(line, func(s string) string { return with(re.FindStringSubmatch(s)) })
		}
		var said []string // a quoted label's place is held, so that what is in it is not read as marks
		take(quoted, func(m []string) string {
			said = append(said, m[1])
			return "\x01"
		})
		out = append(out, said...)
		label := func(s string) {
			if strings.Trim(s, "\x01 ") != "" {
				out = append(out, strings.ReplaceAll(s, "\x01", ""))
			}
		}
		line = classOf.ReplaceAllString(line, "")
		take(edgeLabel, func(m []string) string { label(m[1]); return " " })
		take(nodeLabel, func(m []string) string {
			labelled[m[1]] = true
			label(m[2])
			return " "
		})
		take(edgeText, func(m []string) string { label(m[1]); return " --> " })
		if isGroup {
			label(line)
			continue
		}
		names = append(names, nodeName.FindAllString(arrow.ReplaceAllString(line+" ", " & "), -1)...)
	}
	for _, n := range names {
		if !labelled[n] {
			out = append(out, n)
		}
	}
	return out
}
