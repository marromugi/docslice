// Package numfmt writes a number as a sheet shows it under its number format (ECMA-376 18.8.30, 18.8.31).
package numfmt

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/marromugi/docslice/internal/ooxml"
)

// builtIn are the number formats a workbook uses by id without writing their code, as the Japanese Excel has them.
// Those with a currency sign are left out: the id does not say which.
var builtIn = map[int]string{
	1: "0", 2: "0.00", 3: "#,##0", 4: "#,##0.00", 9: "0%", 10: "0.00%",
	18: "h:mm AM/PM", 19: "h:mm:ss AM/PM", 20: "h:mm", 21: "h:mm:ss", 45: "mm:ss", 46: "[h]:mm:ss",
	37: "#,##0;-#,##0", 38: "#,##0;[Red]-#,##0", 39: "#,##0.00;-#,##0.00", 40: "#,##0.00;[Red]-#,##0.00",
	41: `_ * #,##0_ ;_ * -#,##0_ ;_ * "-"_ ;_ @_ `, 43: `_ * #,##0.00_ ;_ * -#,##0.00_ ;_ * "-"??_ ;_ @_ `,
}

var (
	color = regexp.MustCompile(`(?i)^(black|blue|cyan|green|magenta|red|white|yellow|color ?\d+)$`)
	// currency is a sign and a locale, either of which may be missing. A longer locale number may ask for other digits.
	currency  = regexp.MustCompile(`^\$([^-]*)(-([0-9A-Fa-f]{1,4}|[A-Za-z]{2,3}(-[A-Za-z]+)*))?$`)
	condition = regexp.MustCompile(`^[<>=]`)
)

// Codes returns the number formats a workbook's styles define for its cells, by id. A numFmt of a dxf is that dxf's
// own, and its id may be one a cell uses for another format.
func Codes(styles *ooxml.Node) map[int]string {
	out := map[int]string{}
	for _, list := range ooxml.Chosen(styles) {
		if list.Local != "numFmts" {
			continue
		}
		for _, n := range ooxml.Chosen(list) {
			if n.Local == "numFmt" {
				out[ooxml.Int(n.Must("numFmtId"))] = n.AttrOr("formatCode", "")
			}
		}
	}
	return out
}

// Shown returns a number of the file as the sheet shows it under format id, which codes may define. It is not ok for
// a format that is not written here: General, a date, a part of a second, an exponent, a fraction, a condition, digits of another script.
func Shown(value string, id int, codes map[int]string) (text string, ok bool) {
	code, coded := codes[id]
	if !coded {
		code = builtIn[id]
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if code == "" || err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return "", false
	}
	if said, ok := clock(code, f); ok {
		return said, true
	}
	sections, ok := parse(code)
	if !ok {
		return "", false
	}
	sign, s := "", sections[0]
	switch {
	case f < 0 && len(sections) > 1:
		s = sections[1]
	case f < 0:
		sign = "-"
	case f == 0 && len(sections) > 2:
		s = sections[2]
	}
	if !s.known {
		return "", false
	}
	return sign + s.write(math.Abs(f)), true
}

var inSection = regexp.MustCompile(`"[^"]*"|\[[^\]]*\]|\\.|_.|\*.`)

// Hides reports whether format id, which codes may define, shows nothing of a text, or of any number: ";;;" for both.
func Hides(id int, codes map[int]string, text bool) bool {
	sections := strings.Split(inSection.ReplaceAllStringFunc(codes[id], func(s string) string { return strings.Repeat("x", len(s)) }), ";")
	if text {
		return len(sections) == 4 && sections[3] == ""
	}
	return len(sections) >= 3 && sections[0]+sections[1]+sections[2] == ""
}

var clockPart = regexp.MustCompile(`(?i)\[h+\]|AM/PM|h+|m+|s+|"[^"]*"|\\.|_.|[:\s時分秒]|;@$`)

// clock returns a part of a day as the time a code of hours, minutes and seconds alone shows. An m with neither an hour nor a second is a month.
func clock(code string, f float64) (string, bool) {
	parts := clockPart.FindAllString(code, -1)
	if f < 0 || strings.Join(parts, "") != code {
		return "", false
	}
	seconds, half, timed := int(math.Round(f*86400)), false, false
	for _, p := range parts {
		p = strings.ToLower(p)
		half = half || p == "am/pm"
		timed = timed || strings.HasPrefix(p, "[h") || p[0] == 'h' || p[0] == 's'
	}
	if !timed {
		return "", false
	}
	out := ""
	for _, p := range parts {
		width, n := len(p), 0
		switch low := strings.ToLower(p); {
		case low == "am/pm":
			out += map[bool]string{true: "AM", false: "PM"}[seconds/3600%24 < 12]
			continue
		case strings.HasPrefix(low, "[h"):
			n, width = seconds/3600, width-2
		case low[0] == 'h':
			if n = seconds / 3600 % 24; half {
				n = (n+11)%12 + 1
			}
		case low[0] == 'm':
			n = seconds / 60 % 60
		case low[0] == 's':
			n = seconds % 60
		case p == ";@":
			continue
		case p[0] == '"':
			out += p[1 : len(p)-1]
			continue
		case p[0] == '\\':
			out += p[1:]
			continue
		case p[0] == '_':
			out += " "
			continue
		default:
			out += p
			continue
		}
		if width > 2 {
			return "", false
		}
		said := strconv.Itoa(n)
		for len(said) < width {
			said = "0" + said
		}
		out += said
	}
	return out, true
}

// token is a literal, or the place of a digit: '0', '#' or '?'.
type token struct {
	digit   rune
	literal string
}

// section is the part of a code for the positive, the negative or the zero.
type section struct {
	whole, fraction []token // before the decimal point and after it
	point           bool
	grouped         bool // thousands are set off by commas
	shift           int  // how many places the decimal point moves right before writing
	text            bool // the section is for text
	known           bool // everything in the section is written here
}

// parse returns the sections of a code that are for numbers, at least one.
func parse(code string) ([]section, bool) {
	var out []section
	s := section{known: true}
	commas := 0 // since the last digit: they group the digits when another follows, else each divides by a thousand
	in := []rune(code)
	literal := func(text string) {
		if s.point {
			s.fraction = append(s.fraction, token{literal: text})
		} else {
			s.whole = append(s.whole, token{literal: text})
		}
	}
	end := func() {
		s.shift -= 3 * commas
		out = append(out, s)
		s, commas = section{known: true}, 0
	}
	for i := 0; i < len(in); i++ {
		switch ch := in[i]; {
		case ch == ';':
			end()
		case ch == '0' || ch == '#' || ch == '?':
			if s.point {
				s.fraction = append(s.fraction, token{digit: ch})
				break
			}
			s.grouped = s.grouped || commas > 0
			commas = 0
			s.whole = append(s.whole, token{digit: ch})
		case ch == ',':
			s.known = s.known && s.hasDigit()
			commas++
		case ch == '.':
			s.known = s.known && !s.point
			s.point = true
			s.shift -= 3 * commas
			commas = 0
		case ch == '%':
			s.shift += 2
			literal("%")
		case ch == '@':
			s.text = true
		case ch == '"' || ch == '[':
			until := map[rune]rune{'"': '"', '[': ']'}[ch]
			n := strings.IndexRune(string(in[i+1:]), until)
			if n < 0 {
				return nil, false
			}
			inside := string(in[i+1:])[:n]
			i += len([]rune(inside)) + 1
			if ch == '"' {
				literal(inside)
				break
			}
			if condition.MatchString(inside) {
				return nil, false
			}
			if m := currency.FindStringSubmatch(inside); m != nil {
				literal(m[1])
			} else if !color.MatchString(inside) {
				s.known = false
			}
		case ch == '\\' || ch == '_' || ch == '*':
			i++
			if i == len(in) {
				return nil, false
			}
			switch ch {
			case '\\':
				literal(string(in[i]))
			case '_': // a space as wide as the character
				literal(" ")
			}
		case ch >= 0x80 || strings.ContainsRune(" $-+():!^&'~{}<>=", ch):
			literal(string(ch))
		default:
			s.known = false
		}
	}
	end()
	if last := len(out) - 1; last == 3 || out[last].text {
		out = out[:last]
	} else if last == 1 && strings.HasSuffix(code, ";") {
		out[1].known = false // a section left open, not one that shows nothing
	}
	for i := range out {
		out[i].known = out[i].known && !out[i].text
	}
	return out, 1 <= len(out) && len(out) <= 3
}

func (s section) hasDigit() bool {
	for _, t := range append(append([]token{}, s.whole...), s.fraction...) {
		if t.digit != 0 {
			return true
		}
	}
	return false
}

// write writes a number that is not negative.
func (s section) write(f float64) string {
	if !s.hasDigit() {
		text := ""
		for _, t := range append(append([]token{}, s.whole...), s.fraction...) {
			text += t.literal
		}
		return text
	}
	places := 0
	for _, t := range s.fraction {
		if t.digit != 0 {
			places++
		}
	}
	whole, fraction := rounded(f, s.shift, places)
	out := s.writeWhole(whole)
	if s.point {
		out += "."
	}
	for _, t := range s.fraction {
		if t.digit == 0 {
			out += t.literal
			continue
		}
		switch significant := strings.Trim(fraction, "0") != ""; {
		case significant || t.digit == '0':
			out += fraction[:1]
		case t.digit == '?':
			out += " "
		}
		fraction = fraction[1:]
	}
	return out
}

// writeWhole lays the digits over their places from the right; the leftmost place takes those left over.
func (s section) writeWhole(digits string) string {
	out, written := "", 0
	put := func(ch string) {
		if s.grouped && written > 0 && written%3 == 0 {
			if ch == " " {
				ch = "  "
			} else {
				ch += ","
			}
		}
		out = ch + out
		written++
	}
	take := func() {
		put(digits[len(digits)-1:])
		digits = digits[:len(digits)-1]
	}
	first := -1
	for i, t := range s.whole {
		if t.digit != 0 {
			first = i
			break
		}
	}
	for i := len(s.whole) - 1; i >= 0; i-- {
		switch t := s.whole[i]; {
		case t.digit == 0:
			out = t.literal + out
		case digits != "":
			take()
		case t.digit == '0':
			put("0")
		case t.digit == '?':
			put(" ")
		}
		for i == first && digits != "" {
			take()
		}
	}
	if first < 0 { // ".00" has no place for them
		out += digits
	}
	return out
}

// rounded returns the digits of f, its decimal point moved shift places right, before the point and after it, with
// that many places after it. f is taken to the 15 digits Excel keeps, and a half is rounded up. Zero has no digits
// before the point.
func rounded(f float64, shift, places int) (whole, fraction string) {
	mantissa, exponent, _ := strings.Cut(strconv.FormatFloat(f, 'e', 14, 64), "e")
	digits := strings.Replace(mantissa, ".", "", 1)
	e, _ := strconv.Atoi(exponent)
	point := e + 1 + shift
	if point < 0 {
		digits, point = strings.Repeat("0", -point)+digits, 0
	}
	if keep := point + places; keep < len(digits) {
		up := digits[keep] >= '5'
		kept := []byte("0" + digits[:keep])
		for i := len(kept) - 1; up; i-- {
			if up = kept[i] == '9'; up {
				kept[i] = '0'
			} else {
				kept[i]++
			}
		}
		digits, point = string(kept), point+1
	} else {
		digits += strings.Repeat("0", keep-len(digits))
	}
	return strings.TrimLeft(digits[:point], "0"), digits[point:]
}
