package document

import (
	"regexp"
	"strings"
)

var (
	tableStart = regexp.MustCompile(`(?i)^ {0,3}<table\b`)
	tableOpen  = regexp.MustCompile(`(?i)<table\b`)
	tableClose = regexp.MustCompile(`(?i)</table\s*>`)
	preOpen    = regexp.MustCompile(`(?i)<pre\b`)
	preStart   = regexp.MustCompile(`(?i)^\s*<pre\b`)
	preClose   = regexp.MustCompile(`(?i)</pre\s*>`)
	codeSpan   = regexp.MustCompile("`[^`]*`")
	unread     = regexp.MustCompile(`<!--.*?-->|\\<`) // a comment, and an escaped <, hold no tag
	fence      = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")
	// blockTag begins a block of HTML, inside which Markdown is not read.
	blockTag  = regexp.MustCompile(`(?i)^\s*</?(?:table|caption|colgroup|col|thead|tbody|tfoot|tr|td|th|div|p|pre|ul|ol|li|dl|dt|dd|section|details|summary|figure|figcaption|blockquote|hr|h[1-6])\b`)
	delimiter = regexp.MustCompile(`^\s*\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)*\|?\s*$`)
	pipeRow   = regexp.MustCompile(`^ {0,3}\|`)
)

// Tidied is a document with the empty lines inside its tables taken out. Lines are counted from 1.
type Tidied struct {
	Text    string
	Removed []int // in the text given
	// Left are rows after an empty line in a Markdown table that hold another number of cells than the table, in Text:
	// the table ends at the empty line, and the row is read as words.
	Left []int
}

// Tidy takes out the empty lines that end a table for a viewer of Markdown: between two rows of a Markdown table of as
// many cells, and between two lines that begin a block of HTML inside a <table> that begins a line and its </table>,
// outside <pre>. An empty line next to anything else in a cell stays, for Markdown there is read as Markdown. Fenced
// code is left as it is, and so is a <table> without its </table>.
func Tidy(text string) Tidied {
	lines := strings.Split(text, "\n")
	code := fenced(lines)
	blank := func(i int) bool { return strings.TrimSpace(lines[i]) == "" }
	tag := func(i int) bool { return blockTag.MatchString(lines[i]) }
	drop := make([]bool, len(lines))
	var t Tidied
	for _, r := range closed(lines, code, tableStart, tableOpen, tableClose, false) {
		kept := closed(lines[r[0]:r[1]+1], code[r[0]:r[1]+1], preOpen, preOpen, preClose, true)
		for i := r[0] + 1; i < r[1]; i++ {
			if !blank(i) || within(kept, i-r[0]) {
				continue
			}
			prev, next := i, i
			for blank(prev) {
				prev--
			}
			for blank(next) {
				next++
			}
			drop[i] = tag(prev) && tag(next) && !preStart.MatchString(lines[next]) // <pre> holds empty lines only where it begins a block
		}
	}
	cells := 0 // of the Markdown table the last line is in, or 0 out of one
	for i := 0; i < len(lines); i++ {
		switch {
		case code[i] || drop[i]:
			cells = 0
		case cells == 0 && pipeRow.MatchString(lines[i]) && i+1 < len(lines) && delimiter.MatchString(lines[i+1]) && count(lines[i]) == count(lines[i+1]):
			cells = count(lines[i])
			i++
		case cells > 0 && blank(i):
			next := i
			for next < len(lines) && blank(next) {
				next++
			}
			switch {
			case next == len(lines) || code[next] || drop[next] || !pipeRow.MatchString(lines[next]):
				cells = 0
			case next+1 < len(lines) && delimiter.MatchString(lines[next+1]):
				cells = 0
			case count(lines[next]) != cells:
				t.Left = append(t.Left, next+1)
				cells = 0
			default:
				for j := i; j < next; j++ {
					drop[j] = true
				}
			}
			i = next - 1
		case cells > 0 && !pipeRow.MatchString(lines[i]):
			cells = 0
		}
	}
	var out []string
	moved := make([]int, len(lines)) // where each line kept is in out, from 1
	for i, l := range lines {
		if drop[i] {
			t.Removed = append(t.Removed, i+1)
			continue
		}
		out = append(out, l)
		moved[i] = len(out)
	}
	for k, n := range t.Left {
		t.Left[k] = moved[n-1]
	}
	t.Text = strings.Join(out, "\n")
	return t
}

// fenced are the lines of fenced code, its fences with it. A fence is closed by one of its own mark, as long or longer.
func fenced(lines []string) []bool {
	code := make([]bool, len(lines))
	mark := ""
	for i, l := range lines {
		m := fence.FindStringSubmatch(l)
		switch {
		case mark == "" && m != nil && !(m[1][0] == '`' && strings.Contains(m[2], "`")): // a backtick after ``` makes code of a line
			mark = m[1]
		case mark != "" && m != nil && m[1][0] == mark[0] && len(m[1]) >= len(mark) && strings.TrimSpace(m[2]) == "":
			code[i], mark = true, ""
			continue
		}
		code[i] = mark != ""
	}
	return code
}

// closed are the outermost spans of lines from a line that starts one to the line that closes it, outside code. One left
// open runs to the end when open is true, and is not a span when it is false.
func closed(lines []string, code []bool, starts, opens, closes *regexp.Regexp, open bool) (spans [][2]int) {
	depth, from := 0, 0
	for i, l := range lines {
		if code[i] {
			continue
		}
		l = unread.ReplaceAllString(codeSpan.ReplaceAllString(l, ""), "")
		if depth == 0 {
			if !starts.MatchString(l) {
				continue
			}
			from = i
		}
		depth += len(opens.FindAllString(l, -1)) - len(closes.FindAllString(l, -1))
		if depth <= 0 {
			if depth == 0 && (opens.MatchString(l) || closes.MatchString(l)) {
				spans = append(spans, [2]int{from, i})
			}
			depth = 0
		}
	}
	if depth > 0 && open {
		spans = append(spans, [2]int{from, len(lines) - 1})
	}
	return spans
}

func within(spans [][2]int, i int) bool {
	for _, s := range spans {
		if s[0] <= i && i <= s[1] {
			return true
		}
	}
	return false
}

// count is the number of cells in a row of a Markdown table.
func count(row string) int {
	row = strings.TrimPrefix(strings.TrimSpace(row), "|")
	n, escaped := 1, false
	for i, r := range row {
		switch {
		case escaped:
			escaped = false
		case r == '\\':
			escaped = true
		case r == '|' && i < len(row)-1:
			n++
		}
	}
	return n
}
