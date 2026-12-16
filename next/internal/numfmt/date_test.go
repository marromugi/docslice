package numfmt

import (
	"testing"
	"time"
)

func TestDate(t *testing.T) {
	base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		serial string
		format int
		code   string
		coded  bool
		want   string
		isDate bool
	}{
		{"-1", 14, "", false, "1899/12/29", true},
		{"1e20", 14, "", false, "", false},
		{"60", 14, "", false, "1900/2/28", true},
		{"9.7", 22, "yyyy/m/d h:mm", true, "1900/1/8 16:48", true},
		{"9", 0, "", false, "", false},
		{"9", 176, "@", true, "", false},
		{"9", 176, "[Red]0", true, "", false},
		{"9", 176, `\d0`, true, "", false},
		{"9", 176, `0" days"`, true, "", false},
		{"43586", 28, "", false, "令和1年5月1日", true},
		{"43585", 28, "", false, "平成31年4月30日", true},
		{"32516", 28, "", false, "平成1年1月8日", true},
		{"32515", 28, "", false, "昭和64年1月7日", true},
		{"9856", 28, "", false, "昭和1年12月25日", true},
		{"9855", 27, "", false, "1926.12.24", true},
		{"43586", 176, `[$-ja-JP]ge.m.d`, true, "R1.5.1", true},
		{"43586", 14, "", false, "2019/5/1", true},
		{"46224", 176, "m/d", true, "7/21", true},
		{"46224", 176, `m"月"d"日"\(aaa\)`, true, "7月21日(火)", true},
		{"46224.5625", 176, "yyyy/mm/dd hh:mm;@", true, "2026/07/21 13:30", true},
		{"46224.5625", 176, "m/d h:mm AM/PM", true, "7/21 1:30 PM", true},
		{"46224", 176, "[$-409]d-mmm-yy;@", true, "21-Jul-26", true},
		{"46224", 176, "yyyy-mm-ddTzz", true, "2026-07-21", true},
		{"nan", 14, "", false, "", false},
	} {
		got, ok := Date(c.serial, c.format, c.code, c.coded, base)
		if got != c.want || ok != c.isDate {
			t.Errorf("Date(%q, %d, %q) = %q, %v; want %q, %v", c.serial, c.format, c.code, got, ok, c.want, c.isDate)
		}
	}
}
