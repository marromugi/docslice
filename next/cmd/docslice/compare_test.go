package main

import (
	"path/filepath"
	"strings"
	"testing"
)

const earlier = "# 対策\n\n<!-- from: p1 A1:C9 -->\n<table>\n<tr><td>ガス</td><td colspan=\"2\"></td></tr>\n<tr><td>設備</td><td>代替策</td></tr>\n" +
	"<tr><td>暖房&amp;給湯</td><td>湯たんぽ、毛布<br>第<b>1</b>号</td></tr>\n<tr><td>無線機</td><td>●</td></tr>\n<tr><td>電話</td><td>●</td></tr>\n</table>\n\n什器　転倒を防ぐ\n"

// The words may be put in another order and another form: a table's row as a heading, one line as two and two as one.
func TestADocumentPutInAnotherFormIsTheSame(t *testing.T) {
	for name, after := range map[string]string{
		"itself": earlier,
		"another form": "# 対策\n\n## 什器\n\n転倒を防ぐ <!-- from: p1 C9 -->\n\n## ガス\n\n<!-- from: p1 A2:B5 -->\n\n| 設備 | 代替策 |\n|---|---|\n" +
			"| 電話 | ● |\n| 無線機 | ● |\n| 暖房&給湯 | 湯たんぽ、毛布 第**1**号 |\n",
		"lines joined": strings.ReplaceAll(earlier, "什器　転倒", "什器転倒"),
		"line ends":    strings.ReplaceAll(earlier, "\n", "\r\n"),
	} {
		if said, same := compare(earlier, after); !same {
			t.Errorf("%s:\n%s", name, said)
		}
	}
	if said, same := compare("什器転倒を防ぐ\n", "什器\n\n転倒を防ぐ\n"); !same {
		t.Errorf("a line parted:\n%s", said)
	}
}

func TestWhatADocumentLostOrGainedIsTold(t *testing.T) {
	for _, c := range []struct {
		name, before, after string
		same                bool
		says                []string
	}{
		{"a word gone", "| 甲 | 乙 |\n\n丙\n", "丙\n\n乙\n", false, []string{"# 不合格: 確かめる所 1\n", "無くなった言葉: 1\n- 「甲」 前に 1、後に 0（前の 1 行目）\n"}},
		{"one of the same words gone", "| 甲 | ● |\n| 乙 | ● |\n| 丙 | ● |\n", "| 甲 | ● |\n| 乙 | ● |\n| 丙 |  |\n", false, []string{"- 「●」 前に 3、後に 2（前の 1、2、3 行目）\n"}},
		{"words gone from one line", "甲、乙\n丙\n", "丙\n", false, []string{"無くなった言葉: 1\n- 「甲」「乙」 前に 1、後に 0（前の 1 行目）\n"}},
		{"a word of its own", "甲\n", "甲\n\n要約\n", false, []string{"前に無かった言葉: 1\n- 「要約」 前に 0、後に 1（後の 3 行目）\n"}},
		{"a word written twice", "甲\n", "# 甲\n\n甲\n", true, []string{"# 合格", "前より増えた言葉（見出しにも書いた時など）: 1\n- 「甲」 前に 1、後に 2（後の 1、3 行目）\n"}},
		{"a joined word that takes one too many", "甲\n乙\n", "甲乙\n甲乙\n", false, []string{"前に無かった言葉: 1\n- 「甲乙」"}},
		{"a word of two the same, of which there was one", "甲\n甲\n", "甲甲\n甲\n", false, []string{"前に無かった言葉: 1\n- 「甲甲」"}},
		{"a link's end", "[本文](#a)\n", "本文\n", false, []string{"無くなった、絵とリンクの行き先: 1\n- 「#a」 前に 1、後に 0"}},
		{"a link in HTML", "<a href=\"#&#39;a&#39;\">本文</a>\n", "[本文](#'a')\n", true, nil},
		{"another picture", "![絵](images/a.png)\n", "<img src=\"images/b.png\">絵\n", false, []string{"- 「images/a.png」 前に 1、後に 0", "前に無かった、絵とリンクの行き先: 1\n- 「images/b.png」 前に 0、後に 1"}},
		{"a bare address", "見る <https://example.com/x>\n", "見る\n", false, []string{"「https://example.com/x」"}},
		{"a picture shown twice", "![絵](a.png)\n", "![絵](a.png) ![](a.png)\n", true, []string{"前より増えた、絵とリンクの行き先: 1\n- 「a.png」 前に 1、後に 2"}},
		{"signs", "甲→乙※\n", "甲、乙\n", true, []string{"無くなった記号（、→※ など）: 1\n- 「→」「※」", "前に無かった記号: 1\n- 「、」"}},
		{"where it is from", "<!-- from: p1 A1, B2 -->\n甲\n", "<!-- from: p1 A1, C3 -->\n甲\n", true, []string{"後に無い出どころ: 1\n- 「p1 B2」", "後にだけある出どころ: 1\n- 「p1 C3」"}},
		{"a chart's words", "```mermaid\nflowchart TD\n  p1s1[\"受付\"] -->|\"可\"| p1s2[\"検品\"]\n```\n", "```mermaid\nflowchart TD\n  p1s1[\"受付\"] --> p1s2[\"検品\"]\n```\n", false, []string{"- 「可」 前に 1、後に 0（前の 3 行目）"}},
		{"a note", "受付[^1]\n\n[^1]: 窓口\n", "受付[^2]\n\n[^2]: 外部\n", false, []string{"- 「窓口」", "- 「外部」"}},
		{"what no reader sees", "甲\n<!-- 二行の\n覚え -->\n乙\n", "甲\n乙\n丙\n", false, []string{"確かめる所 1\n", "- 「丙」"}},
	} {
		said, same := compare(c.before, c.after)
		if same != c.same {
			t.Errorf("%s: same is %v\n%s", c.name, same, said)
		}
		for _, want := range c.says {
			if !strings.Contains(said, want) {
				t.Errorf("%s: no %q in\n%s", c.name, want, said)
			}
		}
	}
}

// compare ends as check does: 0 when nothing is lost or new, else 1. It leaves both files as they are.
func TestCompareEndsWithWhetherItIsTheSame(t *testing.T) {
	dir := t.TempDir()
	before, after := filepath.Join(dir, "before.md"), filepath.Join(dir, "after.md")
	write(t, before, "甲\n\n乙\n")
	write(t, after, "# 乙\n\n甲\n")
	if r := run(t, "compare", before, after); r.code != 0 || !strings.HasPrefix(r.stdout, "# 合格") {
		t.Errorf("the same words: %+v", r)
	}
	write(t, after, "甲\n")
	if r := run(t, "compare", before, after); r.code != 1 || !strings.HasPrefix(r.stdout, "# 不合格") {
		t.Errorf("a word gone: %+v", r)
	}
	if r := run(t, "compare", before, filepath.Join(dir, "none.md")); r.code != 1 || !strings.Contains(r.stderr, "none.md") {
		t.Errorf("no such file: %+v", r)
	}
}
