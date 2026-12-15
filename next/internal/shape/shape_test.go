package shape

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func TestWriteKeepsTheTextsAsTheyAre(t *testing.T) {
	cases := []struct {
		name  string
		texts []string
		form  string
		want  string
	}{
		{"a table of the texts", []string{"手法", "レベル 1", "対面", "郵送"}, "| 手法 | レベル 1 |\n| --- | --- |\n| 対面 | 郵送 |", "| 手法 | レベル 1 |\n| --- | --- |\n| 対面 | 郵送 |"},
		{"the text's white space, not the form's", []string{"住所　東京都 千代田区"}, "- 住所 東京都千代田区", "- 住所　東京都 千代田区"},
		{"white space the form adds inside a text", []string{"本人確認"}, "### 本人 確認", "### 本人確認"},
		{"nested lists, a heading, a quote", []string{"申請", "審査", "書類を見る", "注"}, "### 申請\n\n1. 審査\n   - 書類を見る\n\n> 注", "### 申請\n\n1. 審査\n   - 書類を見る\n\n> 注"},
		{"two texts in one cell", []string{"A", "B", "C"}, "| A<br>B | C |", "| A<br>B | C |"},
		{"two texts in one line", []string{"A", "B"}, "A B", "A B"},
		{"emphasis round a text", []string{"住所　東京", "x"}, "**住所 東京** x", "**住所　東京** x"},
		{"emphasis closing inside a text", []string{"住所　東京"}, "**住所** 東京", "**住所**　東京"},
		{"emphasis opening inside a text", []string{"住所　東京"}, "住所 **東京**", "住所　**東京**"},
		{"a line break of the text", []string{"一行目\n二行目"}, "- 一行目 二行目", "- 一行目<br>二行目"},
		{"a line break of the text the form writes", []string{"一行目\n二行目"}, "| 一行目<br>二行目 |", "| 一行目<br>二行目 |"},
		{"white space beside a line break of the text", []string{"住所\n　東京", "a \n b", "c\n\nd", "e\r\nf"}, "住所 東京\n\n| a b | c<br>d | e f |", "住所<br>　東京\n\n| a <br> b | c<br><br>d | e<br>f |"},
		{"a line break between two texts", []string{"A", "B"}, "- A<br>B", "- A<br>B"},
		{"one text read before two that spell it", []string{"Plan", "Do", "Plan Do", "x"}, "| Plan Do | x |\n| --- | --- |\n| Plan | Do |", "| Plan Do | x |\n| --- | --- |\n| Plan | Do |"},
		{"a cell that is a dash", []string{"項目", "値", "-", "-"}, "| 項目 | 値 |\n| --- | --- |\n| - | - |", "| 項目 | 値 |\n| --- | --- |\n| - | - |"},
		{"texts that are a mark's characters", []string{"**", "![a] b"}, "- **\n- ![a] b", "- **\n- ![a] b"},
		{"a break of the form's line between two texts", []string{"a", "b"}, "a\rb", "a b"},
		{"many texts", many(400), "- " + strings.Join(many(400), "\n- "), "- " + strings.Join(many(400), "\n- ")},
		{"a text that begins as a list does", []string{"1. 申請", "- 注"}, "- 1. 申請\n- - 注", "- 1. 申請\n- - 注"},
		{"a text that holds the marks", []string{"a**b", "c<br>d"}, "a**b\n\n**c<br>d**", "a**b\n\n**c<br>d**"},
		{"a bar in a cell", []string{"A|B", "C"}, `| A\|B | C |`, `| A\|B | C |`},
		{"a bar in a line", []string{"A|B"}, "- A|B", "- A|B"},
		{"the same text twice", []string{"同上", "同上", "x"}, "| 同上 | 同上 |\n| --- | --- |\n| x | |", "| 同上 | 同上 |\n| --- | --- |\n| x |  |"},
		{"texts that begin alike", []string{"本人", "本人確認", "本人確認書類"}, "- 本人確認書類\n- 本人\n- 本人確認", "- 本人確認書類\n- 本人\n- 本人確認"},
		{"texts that begin alike in one cell", []string{"ab", "a", "b"}, "| a ab b |", "| a ab b |"},
		{"blank texts are no texts", []string{"A", "", " 　 "}, "A", "A"},
		{"ends are tidied", []string{"A"}, "\n\n  - A  \r\n\n", "  - A"},
	}
	for _, c := range cases {
		got, err := Write(c.form, c.texts)
		if err != nil || got != c.want {
			t.Errorf("%s: %q, %v; want %q", c.name, got, err, c.want)
		}
	}
}

func TestWriteRefusesAFormThatIsNotTheTexts(t *testing.T) {
	texts := []string{"申請", "審査する人が書類を見る", "発行"}
	cases := []struct{ name, form, why string }{
		{"words added in a line of their own", "- 申請\n- まとめ\n- 審査する人が書類を見る\n- 発行", "not the area's"},
		{"words added beside a text", "- 申請 →\n- 審査する人が書類を見る\n- 発行", "not the area's"},
		{"a character changed", "- 申請\n- 審査する人が書類をみる\n- 発行", "not the area's"},
		{"a text left out", "- 申請\n- 発行", "1 of the area's texts are left out"},
		{"a text written twice", "- 申請\n- 申請\n- 審査する人が書類を見る\n- 発行", "written twice"},
		{"a paragraph cut over two lines", "- 申請\n- 審査する人が\n- 書類を見る\n- 発行", "cut short"},
		{"a paragraph cut over two cells", "| 申請 | 審査する人が | 書類を見る | 発行 |", "cut short"},
		{"a paragraph cut and left", "- 申請\n- 審査\n- 発行", "cut short"},
		{"a picture", "![図](area_1.png)\n\n- 申請\n- 審査する人が書類を見る\n- 発行", "a picture"},
		{"a comment", "<!-- 注 -->\n- 申請\n- 審査する人が書類を見る\n- 発行", "not the area's"},
		{"nothing", "", "3 of the area's texts are left out"},
		{"a line break inside a text that has none", "- 申請\n- 審査する人が<br>書類を見る\n- 発行", "a line break"},
		{"figures before a text", "2025. 12. 15. 申請\n- 審査する人が書類を見る\n- 発行", "not the area's"},
		{"a long number before a text", "- 12345) 申請\n- 審査する人が書類を見る\n- 発行", "not the area's"},
		{"a heading the outline's levels are for", "# 申請\n- 審査する人が書類を見る\n- 発行", "a heading above ###"},
		{"a second heading level", "## 申請\n- 審査する人が書類を見る\n- 発行", "a heading above ###"},
		{"a bar of a text left as a cell's end", "| 申請 | 審査する人が書類を見る | 発行 | A|B |", "not the area's"},
	}
	for _, c := range cases {
		got, err := Write(c.form, texts)
		var not NotKept
		if !errors.As(err, &not) || !strings.Contains(not.Why, c.why) || got != "" {
			t.Errorf("%s: %q, %v; want it refused with %q", c.name, got, err, c.why)
		}
	}
}

func many(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("項目%04d", n-i)
	}
	return out
}

func TestWriteGivesUpOnTooManyReadings(t *testing.T) {
	var texts []string
	for i := 1; i <= 40; i++ {
		texts = append(texts, strings.Repeat("a", i))
	}
	_, err := Write(strings.Repeat("a", 400)+"b", texts)
	var not NotKept
	if !errors.As(err, &not) || !strings.Contains(not.Why, "too many ways") {
		t.Errorf("%v; want it refused for too many readings", err)
	}
}

var (
	letters = []rune("あ住所東京ab1.-|*<br>#>~")
	spaces  = []string{" ", "　", "\t", "  ", "\n", " \n"}
)

func someText(r *rand.Rand) string {
	var b strings.Builder
	for n := 1 + r.Intn(4); n > 0; n-- {
		for k := 1 + r.Intn(4); k > 0; k-- {
			b.WriteRune(letters[r.Intn(len(letters))])
		}
		if n > 1 {
			b.WriteString(spaces[r.Intn(len(spaces))])
		}
	}
	return b.String()
}

// respaced writes a text as an agent may: its white space changed, dropped, or added between its characters.
func respaced(r *rand.Rand, text string, cell bool) string {
	var b strings.Builder
	runes := []rune(text)
	for i, c := range runes {
		switch {
		case isSpace(c):
			if r.Intn(2) == 0 {
				b.WriteString(" ")
			}
			continue
		case c == '|' && cell:
			b.WriteString(`\|`)
		default:
			b.WriteRune(c)
		}
		if i+1 < len(runes) && r.Intn(6) == 0 {
			b.WriteString([]string{" ", "　"}[r.Intn(2)])
		}
	}
	return b.String()
}

// unmarked takes away every character Write may leave beside the texts: those of its marks, of a table, and white space.
func unmarked(s string) string {
	return strings.Map(func(c rune) rune {
		if isSpace(c) || strings.ContainsRune(`\|<br>*#-`, c) {
			return -1
		}
		return c
	}, s)
}

// Whatever white space a form writes its texts with, each text comes out with its own: every text is in what is
// written, whole, and nothing else is but marks.
func TestWriteWritesEachTextAsItIs(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	written := 0
	defer func() {
		if written < 1500 {
			t.Errorf("%d of 3000 forms were written; the texts are to be mostly ones a form can hold", written)
		}
	}()
	for round := 0; round < 3000; round++ {
		texts := make([]string, 1+r.Intn(5))
		for i := range texts {
			texts[i] = someText(r)
		}
		order := r.Perm(len(texts))
		table := r.Intn(2) == 0
		var form []string
		for _, i := range order {
			if table {
				form = append(form, "| "+respaced(r, texts[i], true)+" |")
			} else {
				form = append(form, []string{"- ", "### ", "> ", "", "  - "}[r.Intn(5)]+respaced(r, texts[i], false), "")
			}
		}
		got, err := Write(strings.Join(form, "\n"), texts)
		if err != nil {
			// a text that reads as another's start, or as a mark, can make a form no reading fits: refusing is allowed
			continue
		}
		written++
		for _, text := range texts {
			want := strings.NewReplacer("\n", "<br>").Replace(text)
			if table {
				want = strings.ReplaceAll(want, "|", `\|`)
			}
			if !strings.Contains(got, want) {
				t.Fatalf("round %d: %q is not in %q as it is (form %q)", round, want, got, strings.Join(form, "\n"))
			}
		}
		want := ""
		for _, i := range order {
			want += unmarked(texts[i])
		}
		if left := unmarked(got); left != want {
			t.Fatalf("round %d: %q holds %q, and the texts are %q (form %q)", round, got, left, want, strings.Join(form, "\n"))
		}
	}
}

// A form that drops a character of a text, or adds one, is refused whatever the text is.
func TestWriteRefusesAChangedCharacter(t *testing.T) {
	r := rand.New(rand.NewSource(2))
	for round := 0; round < 3000; round++ {
		texts := []string{someText(r), someText(r)}
		runes := []rune(texts[0])
		var at []int
		for i, c := range runes {
			if !isSpace(c) {
				at = append(at, i)
			}
		}
		i := at[r.Intn(len(at))]
		changed := string(runes[:i]) + string(runes[i+1:])
		if r.Intn(2) == 0 {
			changed = string(runes[:i]) + "変" + string(runes[i:])
		}
		form := "| " + strings.ReplaceAll(changed, "\n", " ") + " |\n| " + strings.ReplaceAll(texts[1], "\n", " ") + " |"
		got, err := Write(form, texts)
		if err == nil {
			// dropping a character can leave marks alone (a "*" of "**"), or the other text: what is written is still the texts
			for _, text := range texts {
				want := strings.NewReplacer("\n", "<br>", "|", `\|`).Replace(text)
				if !strings.Contains(got, want) {
					t.Fatalf("round %d: form %q of %q passed as %q", round, form, texts, got)
				}
			}
		}
	}
}
