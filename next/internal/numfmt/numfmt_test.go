package numfmt

import "testing"

func TestShown(t *testing.T) {
	const signed = `#,##0.0;"△"#,##0.0;"-"`
	const accounting = `_ * #,##0_ ;_ * \-#,##0_ ;_ * "-"??_ ;_ @_ `
	for _, c := range []struct{ what, code, value, want string }{
		{"whole", "0", "205349.6", "205350"},
		{"whole", "0", "0", "0"},
		{"decimals", "0.0", "90", "90.0"},
		{"spaces around the number", "0.0", " 90\n", "90.0"},
		{"decimals", "0.00", "-1.5", "-1.50"},
		{"decimals", "0.000", "0.0004", "0.000"},
		{"decimals", "0.000", "0.0005", "0.001"},
		{"a half rounds up, as it is written", "0.00", "2.675", "2.68"},
		{"a half rounds up, as it is written", "0", "0.5", "1"},
		{"below a half", "0", "0.4999", "0"},
		{"far below the last place", "0.0", "1E-20", "0.0"},
		{"rounding carries", "0.0", "999.95", "1000.0"},
		{"rounding carries", "0", "0.95", "1"},
		{"15 digits", "0.00", "2.2799999999999998", "2.28"},
		{"past 15 digits", "#,##0", "1e20", "100,000,000,000,000,000,000"},
		{"the sign of what rounds to zero stays, as in Excel", "0", "-0.4", "-0"},

		{"thousands", "#,##0", "205349", "205,349"},
		{"thousands", "#,##0", "999", "999"},
		{"thousands", "#,##0", "1000", "1,000"},
		{"thousands", "#,##0", "-1234567", "-1,234,567"},
		{"thousands with decimals", "#,##0.0", "1234.56", "1,234.6"},
		{"thousands over filled places", "0000,000", "5", "0,000,005"},

		{"nothing for a zero", "#", "0", ""},
		{"nothing for a zero", `#,###"円"`, "0", "円"},
		{"nothing for a zero", "0.0#", "1.5", "1.5"},
		{"nothing for a zero", "0.0#", "1.25", "1.25"},
		{"a zero before a digit is written", "0.##", "1.05", "1.05"},
		{"the point stays", "#.##", "5", "5."},
		{"no place before the point", ".00", "12.5", "12.50"},
		{"no place before the point", ".00", "0.5", ".50"},
		{"filled with zeros", "00000", "42", "00042"},
		{"filled with spaces", "??0.0?", "5", "  5.0 "},
		{"filled with spaces", "?,??0", "5", "    5"},

		{"percent", "0%", "0.125", "13%"},
		{"percent", "0.0%", "0.905", "90.5%"},
		{"percent", "0.0%", "-1.5", "-150.0%"},
		{"percent in a literal", `0"%"`, "5", "5%"},
		{"by the thousand", "#,##0,", "1234567", "1,235"},
		{"by the thousand", `#,##0.0,"千円"`, "1234567", "1,234.6千円"},
		{"by the million", `0.0,,"百万"`, "1234567", "1.2百万"},
		{"by the thousand, before the point", "0,.0", "1250", "1.3"},

		{"literals", `#,##0"千円"`, "2900", "2,900千円"},
		{"literals", `"a)"#,##0`, "71933", "a)71,933"},
		{"literals", `#,##0円`, "71933", "71,933円"},
		{"literals", `\#0\;`, "5", "#5;"},
		{"literals", `"a;b"0`, "5", "a;b5"},
		{"literals among the digits", `000\-0000`, "7370001", "737-0001"},
		{"literals among the digits", `0.0"x"0`, "1.25", "1.2x5"},
		{"an empty literal", `""0`, "5", "5"},
		{"literals only", `"-"`, "5", "-"},
		{"a space as wide as a character", "#,##0_ ", "303930", "303,930 "},
		{"a character that fills the cell", "* 0", "5", "5"},
		{"a color", "[Red]0.0", "5", "5.0"},
		{"a color by number", "[Color 10]0.0", "5", "5.0"},

		{"currency", `"¥"#,##0`, "1980", "¥1,980"},
		{"currency", `[$¥-411]#,##0`, "1980", "¥1,980"},
		{"currency", `[$€-2] #,##0.00`, "5", "€ 5.00"},
		{"currency", `[$USD]0`, "5", "USD5"},
		{"a locale only", `[$-ja-JP]0.0`, "5", "5.0"},
		{"currency", `"¥"#,##0`, "-5", "-¥5"},

		{"positive", signed, "90", "90.0"},
		{"negative", signed, "-1234", "△1,234.0"},
		{"zero", signed, "0", "-"},
		{"zero, with no section of its own", `0.0;"△"0.0`, "0", "0.0"},
		{"negative", `0_);\(0\)`, "-2", "(2)"},
		{"negative", "#,##0_ ;[Red]\\-#,##0\\ ", "-1234", "-1,234 "},
		{"a section for text", `0.0;"△"0.0;"-";@`, "-5", "△5.0"},
		{"a section for text", "0.0;@", "-5", "-5.0"},
		{"a fourth section", `0;0;"-";"x"`, "0", "-"},
		{"15 digits with their decimals", "0.00", "1234567890123", "1234567890123.00"},
		{"15 digits", "#,##0", "123456789012345", "123,456,789,012,345"},
		{"past 15 digits", "0", "12345678901234567", "12345678901234600"},
		{"a zero of the file with a sign", "0", "-0", "0"},
		{"thousands over filled places", "?,??0", "1234", "1,234"},
		{"percent twice", "0.0%%", "5", "50000.0%%"},
		{"by the billion", "0,,,", "1234567", "0"},
		{"by the billion", "0,,,", "123456789012345", "123457"},
		{"by the million, before the point", "0,,.0", "123456789012345", "123456789.0"},
		{"one section's commas are not the next's", "0,;0.0", "-1234", "1234.0"},
		{"one section's grouping is not the next's", "#,##0;0", "-1234", "1234"},
		{"one section's letters are not the next's", "a;0", "-5", "5"},
		{"a section of another kind is not used", "0;[h]", "5", "5"},
		{"a space as wide as a character", "0_)", "5", "5 "},
		{"characters shown as they are", "$+:!^&'~{}<>=0é±", "5", "$+:!^&'~{}<>=5é±"},
		{"literals only", `"x""y"`, "5", "xy"},
		{"literals only", `."x"`, "5", "x"},
		{"no digit and a point", ".", "5", ""},
		{"a literal, and no place before the point", `"x".00`, "5", "x5.00"},
		{"a point and no place after it", "0.", "5", "5."},
		{"no place before the point", "0;.0", "-5", "5.0"},
		{"accounting", accounting, "1234", " 1,234 "},
		{"accounting", accounting, "0", " -   "},
		{"nothing", ";;;", "5", ""},
		{"nothing", "0;;", "-5", ""},
		{"nothing", "#,##0;-#,##0;", "0", ""},
		{"a section of another kind is not used", "0.0;General", "5", "5.0"},
	} {
		if got, ok := Shown(c.value, 176, map[int]string{176: c.code}); !ok || got != c.want {
			t.Errorf("%s: Shown(%s) under %s = %q, %v; want %q", c.what, c.value, c.code, got, ok, c.want)
		}
	}
}

func TestShownDropsColorsAndLocales(t *testing.T) {
	for _, dropped := range []string{"Black", "Blue", "Cyan", "Green", "Magenta", "Red", "White", "Yellow", "blue", "Color1", "Color 10",
		"$-411", "$-F800", "$-f800", "$-ja-JP", "$-fil-PH", "$-zh-Hant-TW"} {
		if got, ok := Shown("5", 176, map[int]string{176: "[" + dropped + "]0"}); !ok || got != "5" {
			t.Errorf("[%s]0 writes 5 as %q, %v", dropped, got, ok)
		}
	}
	for _, other := range []string{"Infrared", "Reddish", "x$-9", "$-F8001", "h"} {
		if got, ok := Shown("5", 176, map[int]string{176: "[" + other + "]0"}); ok {
			t.Errorf("[%s]0 writes 5 as %q", other, got)
		}
	}
	if got, _ := Shown("5", 176, map[int]string{176: "[$<-409]0"}); got != "<5" {
		t.Errorf("a currency sign that a condition could begin with is written %q", got)
	}
}

func TestShownBuiltIn(t *testing.T) {
	for _, c := range []struct {
		id          int
		value, want string
	}{
		{1, "5.5", "6"}, {2, "5", "5.00"}, {3, "205349", "205,349"}, {4, "1234.5", "1,234.50"}, {9, "0.5", "50%"}, {10, "0.5", "50.00%"},
		{37, "1234", "1,234"}, {38, "1234", "1,234"}, {39, "5", "5.00"}, {40, "5", "5.00"}, {41, "1234", " 1,234 "}, {43, "-5", " -5.00 "},
		{37, "-1234", "-1,234"}, {38, "-1234", "-1,234"}, {39, "-1234", "-1,234.00"}, {40, "-1234", "-1,234.00"},
		{41, "-1234", " -1,234 "}, {41, "0", " - "}, {43, "1234", " 1,234.00 "}, {43, "0", " -   "},
	} {
		if got, ok := Shown(c.value, c.id, nil); !ok || got != c.want {
			t.Errorf("Shown(%s) under %d = %q, %v; want %q", c.value, c.id, got, ok, c.want)
		}
	}
	if got, _ := Shown("5", 3, map[int]string{3: "0.0"}); got != "5.0" {
		t.Errorf("a code the workbook gives a built-in id is not used: %q", got)
	}
}

func TestShownLeavesOtherFormats(t *testing.T) {
	for what, code := range map[string]string{
		"General": "General", "General with more": `General"人"`, "a date": "yyyy/m/d", "a date with a time": "m/d h:mm", "an exponent": "0.00E+00",
		"a fraction": "# ?/?", "a condition": "[>=1000]#,##0;0", "a condition below": "0;[<1]0", "a condition above": "0;[>1]0", "a condition of one": "0;[=1]0",
		"an open quote later": `0;0"x`, "an open bracket later": "0;[Red", "nothing after a later escape": `0;0\`, "five sections, the last for text": "0;0;0;0;@", "Japanese digits": "[DBNum1]0", "other digits": "[$-D07041E]0",
		"text": "@", "two points": "0.0.0", "a letter before thousands": "a#,##0", "a letter before decimals": "a0.0", "a comma before any digit": ",0", "no code": "", "an open quote": `0"円`, "an open bracket": "0[Red",
		"nothing after an escape": `0\`, "five sections": "0;0;0;0;0", "text before a number": "@;0",
	} {
		if got, ok := Shown("5", 176, map[int]string{176: code}); ok {
			t.Errorf("%s: %s is written %q", what, code, got)
		}
	}
	for _, c := range []struct {
		value string
		id    int
	}{{"5", 0}, {"5", 5}, {"5", 42}, {"5", 11}, {"5", 12}, {"5", 14}, {"5", 49}, {"x", 1}, {"nan", 1}, {"inf", 1}, {"-inf", 1}} {
		if got, ok := Shown(c.value, c.id, nil); ok {
			t.Errorf("%s under %d is written %q", c.value, c.id, got)
		}
	}
	if got, ok := Shown("5", 3, map[int]string{3: ""}); ok {
		t.Errorf("a built-in id the workbook gives no code is written %q", got)
	}
	if got, ok := Shown("-5", 176, map[int]string{176: "0;"}); ok {
		t.Errorf("a negative under a section left open is written %q", got)
	}
	if got, ok := Shown("-5", 176, map[int]string{176: "0.0;General"}); ok {
		t.Errorf("a negative under General is written %q", got)
	}
}
