package numfmt

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// builtInDates are the date formats a workbook uses by id without writing their code, as the Japanese Excel has them.
var builtInDates = map[int]string{14: "yyyy/m/d", 15: "d-mmm-yy", 16: "d-mmm", 17: "mmm-yy", 22: "yyyy/m/d h:mm",
	27: "ge.m.d", 28: `ggge"年"m"月"d"日"`, 29: `ggge"年"m"月"d"日"`, 30: "m/d/yy", 31: `yyyy"年"m"月"d"日"`, 36: "ge.m.d",
	50: "ge.m.d", 51: `ggge"年"m"月"d"日"`, 52: `yyyy"年"m"月"`, 53: `m"月"d"日"`, 54: `ggge"年"m"月"d"日"`, 55: `yyyy"年"m"月"`,
	56: `m"月"d"日"`, 57: "ge.m.d", 58: `ggge"年"m"月"d"日"`}

var eras = []struct {
	since        time.Time
	name, letter string
}{
	{time.Date(2019, 5, 1, 0, 0, 0, 0, time.UTC), "令和", "R"},
	{time.Date(1989, 1, 8, 0, 0, 0, 0, time.UTC), "平成", "H"},
	{time.Date(1926, 12, 25, 0, 0, 0, 0, time.UTC), "昭和", "S"},
}

var (
	quotedInFormat = regexp.MustCompile(`"[^"]*"|\[[^\]]*\]|\\.`)
	dateLetter     = regexp.MustCompile(`(?i)[ymdge]`)
	datePart       = regexp.MustCompile(`(?i)\[[^\]]*\]|AM/PM|y+|m+|d+|g+|e+|a+|h+|s+|"[^"]*"|\\.|_.|\*.|;.*$|[^a-z"\\\[]`)
)

// Date returns a date cell as the sheet shows it, and whether the format is a date's. The file keeps a number and a format.
func Date(serial string, format int, code string, coded bool, base time.Time) (string, bool) {
	if !coded {
		code = builtInDates[format]
	}
	if strings.Contains(strings.ToLower(code), "general") || !dateLetter.MatchString(quotedInFormat.ReplaceAllString(code, "")) {
		return "", false
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(serial), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || math.Abs(f) >= 1e9 {
		return "", false
	}
	at := base.AddDate(0, 0, int(math.Floor(f))).Add(time.Duration(math.Round((f-math.Floor(f))*86400)) * time.Second)
	if at.Year() < 1 || at.Year() > 9999 {
		return "", false
	}
	if said, ok := dated(code, at); ok {
		return said, true
	}
	return at.Format("2006-01-02"), true
}

// dated writes a time under a date's code; not ok for a code that holds what is not written here.
func dated(code string, at time.Time) (string, bool) {
	parts := datePart.FindAllString(code, -1)
	if strings.Join(parts, "") != code {
		return "", false
	}
	half := false
	for _, p := range parts {
		half = half || strings.EqualFold(p, "AM/PM")
	}
	era, year := -1, at.Year()
	for i, e := range eras {
		if !at.Before(e.since) {
			era, year = i, at.Year()-e.since.Year()+1
			break
		}
	}
	letters := func(p string) byte { return strings.ToLower(p)[0] }
	minutes := func(i int) bool { // an m after an hour, or before a second, is a minute
		for k := i - 1; k >= 0; k-- {
			if c := letters(parts[k]); strings.IndexByte("ymdgeahs", c) >= 0 {
				if c == 'h' {
					return true
				}
				break
			}
		}
		for k := i + 1; k < len(parts); k++ {
			if c := letters(parts[k]); strings.IndexByte("ymdgeahs", c) >= 0 {
				return c == 's'
			}
		}
		return false
	}
	var b strings.Builder
	number := func(n, width int) {
		said := strconv.Itoa(n)
		b.WriteString(strings.Repeat("0", max(0, width-len(said))) + said)
	}
	for i, p := range parts {
		n := len(p)
		switch c := letters(p); {
		case strings.EqualFold(p, "AM/PM"):
			b.WriteString(at.Format("PM"))
		case c == 'y' && n <= 2:
			number(at.Year()%100, 2)
		case c == 'y':
			number(at.Year(), 4)
		case c == 'g' && era >= 0:
			b.WriteString([]string{eras[era].letter, string([]rune(eras[era].name)[:1]), eras[era].name}[min(n, 3)-1])
		case c == 'g':
		case c == 'e':
			number(year, min(n, 2))
		case c == 'm' && n <= 2 && minutes(i):
			number(at.Minute(), n)
		case c == 'm' && n <= 2:
			number(int(at.Month()), n)
		case c == 'm' && n == 5:
			b.WriteString(at.Format("Jan")[:1])
		case c == 'm':
			b.WriteString(at.Format(map[bool]string{true: "Jan", false: "January"}[n == 3]))
		case c == 'd' && n <= 2:
			number(at.Day(), n)
		case c == 'd':
			b.WriteString(at.Format(map[bool]string{true: "Mon", false: "Monday"}[n == 3]))
		case c == 'a' && (n == 3 || n == 4):
			b.WriteString(string([]rune("日月火水木金土")[at.Weekday()]) + map[bool]string{true: "曜日"}[n == 4])
		case c == 'h':
			h := at.Hour()
			if half {
				h = (h+11)%12 + 1
			}
			number(h, n)
		case c == 's':
			number(at.Second(), n)
		case c == ';': // the sections after the first are for what is no date
		case c == '"':
			b.WriteString(p[1 : n-1])
		case c == '\\':
			b.WriteString(p[1:])
		case c == '[':
			if l := strings.ToLower(p); strings.Trim(l, "[hms]") == "" {
				return "", false // a length of time, not a date
			}
		case c == '_':
			b.WriteString(" ")
		case c == '*':
		case c == 'a':
			return "", false
		default:
			b.WriteString(p)
		}
	}
	return strings.TrimSpace(b.String()), true
}

// Epoch is the day a workbook counts its dates from.
func Epoch(date1904 bool) time.Time {
	if date1904 {
		return time.Date(1904, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	return time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
}
