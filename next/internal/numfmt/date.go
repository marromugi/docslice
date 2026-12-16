package numfmt

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// eraFormats are the built-in formats of the Japanese locale that write the era.
var eraFormats = map[int]bool{27: true, 28: true, 29: true, 36: true, 50: true, 51: true, 54: true, 57: true, 58: true}

var eras = []struct {
	since time.Time
	name  string
}{
	{time.Date(2019, 5, 1, 0, 0, 0, 0, time.UTC), "令和"},
	{time.Date(1989, 1, 8, 0, 0, 0, 0, time.UTC), "平成"},
	{time.Date(1926, 12, 25, 0, 0, 0, 0, time.UTC), "昭和"},
}

var (
	quotedInFormat = regexp.MustCompile(`"[^"]*"|\[[^\]]*\]|\\.`)
	dateLetter     = regexp.MustCompile(`(?i)[ymdge]`)
)

// Date returns a date cell as the sheet shows it, and whether the format is a date's. The file keeps a number and a format.
func Date(serial string, format int, code string, coded bool, base time.Time) (string, bool) {
	bare := quotedInFormat.ReplaceAllString(code, "")
	builtIn := 14 <= format && format <= 17 || 27 <= format && format <= 31 || format == 36 || 50 <= format && format <= 58
	if !builtIn && !(coded && dateLetter.MatchString(bare)) {
		return "", false
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(serial), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || math.Abs(f) >= 1e9 {
		return "", false
	}
	d := base.AddDate(0, 0, int(f))
	if d.Year() < 1 || d.Year() > 9999 {
		return "", false
	}
	if strings.Contains(strings.ToLower(bare), "g") || eraFormats[format] {
		for _, era := range eras {
			if !d.Before(era.since) {
				return era.name + strconv.Itoa(d.Year()-era.since.Year()+1) + "年" + strconv.Itoa(int(d.Month())) + "月" + strconv.Itoa(d.Day()) + "日", true
			}
		}
	}
	return d.Format("2006-01-02"), true
}

// Epoch is the day a workbook counts its dates from.
func Epoch(date1904 bool) time.Time {
	if date1904 {
		return time.Date(1904, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	return time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
}
