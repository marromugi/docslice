package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const aChart = "```mermaid\nflowchart TD\n  p1s1[\"受付\"] -->|\"可\"| p1s2[\"検品\"]\n```\n"

// The words may be put in another order and another form.
func TestADocumentPutInAnotherFormIsTheSame(t *testing.T) {
	for _, c := range []struct{ name, before, after string }{
		{"rows as headings", "<table>\n<tr><td>経過<br>目安</td><td>6時間</td></tr>\n<tr><td colspan=\"2\">ガス</td></tr>\n</table>\n", "## 経過<br>目安\n\n6時間\n\n### ガス\n"},
		{"a table in Markdown", "<table>\n<tr><td>設備</td><td>策</td></tr>\n<tr><td>暖房&amp;給湯</td><td>●</td></tr>\n<tr><td></td><td>●</td></tr>\n</table>\n", "| 設備 | 策 |\n|:---|---:|\n| 暖房&給湯 | ● |\n|  | ● |\n"},
		{"a list", "<table><tr><td>甲</td></tr><tr><td>乙</td></tr></table>\n", "- 甲\n* 乙\n"},
		{"a numbered list", "- 甲\n- 乙\n", "1. 甲\n2) 乙\n"},
		{"numbers without a space", "<td>1.火葬</td>\n<td>2.</td>\n", "1. 火葬\n\n| 2. |\n"},
		{"a numbered heading, item and quote", "1. 甲\n1. 乙\n1. 丙\n1. 丁\n1. 戊\n", "# 1. 甲\n- 1. 乙\n> 1. 丙\n* 1. 丁\n+ 1. 戊\n"},
		{"a number and two spaces", "|  1. 甲 |\n", "1. 甲\n"},
		{"a note's address, slant, signs and picture", "甲[^1]\n\n[^1]: <https://e.com>*窓口*、朝。![図](a.png)\n", "甲[^1]\n\n[^1]: [https://e.com](https://e.com)窓口、<br>朝<img src=\"a.png\" alt=\"図\">\n"},
		{"notes that point to notes", "甲[^1]乙[^2]\n\n[^1]: 朝[^2]\n[^2]: 夜\n", "甲[^2]乙[^1]\n\n[^2]: 朝[^1]\n[^1]: 夜\n"},
		{"an address set off", "[**https://e.com**](https://e.com) <A HREF=\"https://e.com\"> <b>https://e.com</b> </A>\n", "https://e.com <https://e.com>\n"},
		{"a mail address", "[a@e.com](mailto:a@e.com) [mailto:a@e.com](mailto:a@e.com)\n", "<a@e.com> <mailto:a@e.com>\n"},
		{"a picture named as its file", "![a.png](a.png)\n", "<img src=\"a.png\" alt=\"a.png\">\n"},
		{"the sheet of a whole page of docslice html", "<style>\n.sheet td { padding: 2px; }\n</style>\n<table class=\"sheet\" style=\"width:90px\">\n<colgroup><col style=\"width:90.0px\"></colgroup>\n<tr><td>受付</td></tr>\n</table>\n", "# 受付\n"},
		{"a style in capitals, and one of a type", "<STYLE>\na\n</STYLE>\n<style type=\"text/css\">b</style>\n甲\n", "甲\n"},
		{"a note of two pictures", "甲[^1]\n\n[^1]: ![](b.png)<img src=\"a.png\">\n", "甲[^1]\n\n[^1]: <img src=\"b.png\">![](a.png)\n"},
		{"an item parted", "| 1.火葬場の<br>予約 |\n<td>2.<br>応援</td>\n| 3. 体制が<br>整うまで |\n", "1. 火葬場の予約\n## 2. 応援\n3. 体制が整うまで\n"},
		{"an item of two words", "1.甲（乙）\n", "1. 甲\n\n乙\n"},
		{"an item that starts with a sign", "1.&lt;甲\n", "1. ＜甲\n"},
		{"two items alike", "1.甲\n\n1.甲\n", "1. 甲\n\n1. 甲\n"},
		{"an item that ends in its number", "1. 甲 1\n", "1.甲\n\n1\n"},
		{"a number alone", "<td>1.</td>\n", "1. \n"},
		{"two items of one number", "1.甲\n\n1.乙\n", "1. 甲\n\n1. 乙\n"},
		{"an item before a word with a number", "1. 甲 1\n", "1.甲 1\n"},
		{"an item gone while a number stays", "1. 丙\n\n丁\n\n1.甲\n", "丙\n\n丁\n\n1.甲\n"},
		{"an indented note", "甲[^1]\n\n   [^1]: 朝\n", "甲[^1]\n\n[^1]: 朝\n"},
		{"a note of a picture", "甲[^1]\n\n[^1]: ![](a.png)\n", "甲[^1]\n\n[^1]: <img src=\"a.png\">\n"},
		{"a note of a sign", "甲[^1]\n\n[^1]: ※[^2]\n[^2]: 夜\n", "甲[^2]\n\n[^2]: ※[^1]\n\n[^1]: 夜\n"},
		{"a numbered cell", "|1|1. 甲|\n", "1\n\n1. 甲\n"},
		{"tags that part", "1\n2\n3\n4\n5\n6\n7\n8\n9\n", "<h2>1</h2><p>2</p><ul><li>3</li><li>4</li></ul><div>5<br/>6<hr>7</div><table><thead><tr><th>8</th></tr></thead><tbody><tr><td>9</td></tr></tbody></table>\n"},
		{"a note's form", "受付[^1]\n\n[^1]: **窓口**<br>の[甲](u)&amp;10~20\n", "受付[^1]\n\n[^1]: 窓口 の<a href=\"u\">甲</a>&10\\~20\n"},
		{"an address as a link", "<a href=\"https://example.com/?a&amp;b\">https://example.com/?a&amp;b</a> <a href='mailto:a@example.com'>a@example.com</a>\n", "<https://example.com/?a&b> [a@example.com](mailto:a@example.com)\n"},
		{"a destination escaped", "[甲](a?b&amp;c 'x') ![](d&amp;e)\n", "<a href = \"a?b&c\">甲</a><img src=\"d&e\">\n"},
		{"a picture's name in capitals", "1<IMG SRC='a.png' ALT='2'>3\n", "1\n\n![2](a.png)\n\n3\n"},
		{"a mark next to a word", "甲●乙\n", "甲\n\n●\n\n乙\n"},
		{"words repeated, then one parted", "甲\n甲\n乙<br>丙\n", "甲\n\n甲\n\n乙丙\n"},
		{"a fence left open", "甲\n```\n乙\n", "甲\n\n乙\n"},
		{"the language of a fence", "```sql\n甲\n```\n", "甲\n"},
		{"messages with other line ends", "```mermaid\r\nsequenceDiagram\r\n  A->>B: 依頼\r\n```\r\n", "```mermaid\nsequenceDiagram\n  A->>B: 依頼\n```\n"},
		{"a quote", "> - 甲\n", "甲\n"},
		{"a line parted", "什器　転倒を防ぐ対策\n", "## 什器\n\n転倒を\n\n防ぐ対策\n"},
		{"lines joined", "<td>応援体制が<br>整うまで<br>なし</td>\n", "応援体制が整うまでなし\n"},
		{"joined two ways", "<td>利用者<br>登録<br>画面</td>\n<td>利用者<br>登録</td>\n", "利用者登録、利用者登録画面\n"},
		{"the parts that are missing are taken first", "あい\nう\n\nあ\nいう\n", "あいう\n\nあ\n\nいう\n"},
		{"the ends of lines", "甲\n\n" + aChart, strings.ReplaceAll("甲\n\n"+aChart, "\n", "\r\n")},
		{"letters set off", "第<b>1</b>号、<STRONG>重</STRONG><i>要</i><em>な</em><u>事</u><s>項</s><del>を</del><ins>先</ins>に<sub>書</sub><sup>く</sup><span class=\"x\">欄</span><font>と</font><mark>印</mark><small>の</small><code>例</code><a id=\"x\">文</a>\n",
			"第1号、重要な事項を先に書く欄と印の例文\n"},
		{"letters set off in Markdown", "第**1**号と~~二~~号と*三*号\n", "第1号と二号と三号\n"},
		{"a sheet's link", "<a href=\"#'本文(自然災害BCP)'!A1\"><u>本文へ戻る</u></a>\n", "[本文へ戻る](#'本文(自然災害BCP)'!A1)\n"},
		{"a sheet's link with a space", "<a href=\"#'Sheet 1'!A1\">戻る</a>\n", "[戻る](<#'Sheet 1'!A1>)\n"},
		{"a link in single quotes", "<a href='u.html'>戻る</a>\n", "[戻る]( u.html \"題\" )\n"},
		{"a link's name in brackets", "<a href=\"#a\">[1] 本文</a>\n", "[[1] 本文](#a)\n"},
		{"a picture", "<img alt=\"構成図\" src=\"a(1).png\">\n", "![構成図](a(1).png)\n"},
		{"a picture that is a link", "<a href=\"b\"><img src=\"a.png\" alt=\"図\"></a>\n", "[![図](a.png)](b)\n"},
		{"an address", "https://example.com/x と a@example.com\n", "<https://example.com/x> と <a@example.com>\n"},
		{"signs escaped", "10~20、1.1、\\<甲\\>、[a](b)\n", "10\\~20、1\\.1、&lt;甲&gt;、[a](b)\n"},
		{"code", "&lt;name&gt; と **\n", "`<name>` と `**`\n"},
		{"a tag over two lines", "<td>甲</td><td>乙</td>\n", "<td\n style=\"color:red\">甲</td><td>乙</td>\n"},
		{"notes numbered anew", "受付[^1]と検品[^2]\n\n[^1]: 窓口\n[^2]: 外部\n", "受付[^b]と検品[^a]\n\n[^a]: 外部\n[^b]: 窓口\n"},
		{"a chart's note", strings.ReplaceAll(aChart, "受付", "受付[^1]") + "\n[^1]: 窓口\n", strings.ReplaceAll(aChart, "受付", "受付[^2]") + "\n[^2]: 窓口\n"},
	} {
		for _, p := range [][2]string{{c.before, c.after}, {c.after, c.before}} {
			if said, same := compare(p[0], p[1]); !same {
				t.Errorf("%s, from %q:\n%s", c.name, p[0], said)
			}
		}
	}
}

func TestWhatADocumentLostOrGainedIsTold(t *testing.T) {
	const (
		lost, added = "前より減ったか、無くなった言葉", "前に無かった言葉"
		gone, put   = "前より減ったか、無くなった、リンクの行き先、絵、注釈の印", "前に無かった、リンクの行き先、絵、注釈の印"
	)
	for _, c := range []struct {
		name, before, after string
		says                map[string]string // what each part holds; any other part that decides holds nothing
	}{
		{"a word gone", "| 甲 | 乙 |\n\n丙\n", "丙\n\n乙\n", map[string]string{lost: "「甲」 前に 1、後に 0（前の 1 行目）"}},
		{"one of the same", "| 甲 | ● | ● |\n| 乙 | ● |\n", "| 甲 | ● | ● |\n| 乙 | |\n", map[string]string{lost: "「●」 前に 3、後に 2（前の 1、2 行目）"}},
		{"a cross", "| 甲 | × |\n", "| 甲 | |\n", map[string]string{lost: "「×」 前に 1、後に 0（前の 1 行目）"}},
		{"words of one line, and of another", "甲、乙\n丙\n", "\n", map[string]string{lost: "「甲」「乙」 前に 1、後に 0（前の 1 行目）\n- 「丙」 前に 1、後に 0（前の 2 行目）"}},
		{"a new word", "甲\n", "甲\n\n要約\n", map[string]string{added: "「要約」 前に 0、後に 1（後の 3 行目）"}},
		{"another case and width", "ABC\n①\n", "abc\n1\n", map[string]string{lost: "「ABC」 前に 1、後に 0（前の 1 行目）\n- 「①」 前に 1、後に 0（前の 2 行目）", added: "「abc」 前に 0、後に 1（後の 1 行目）\n- 「1」 前に 0、後に 1（後の 2 行目）"}},
		{"two numbers made one", "| 1 | 0 |\n", "| 10 |\n", map[string]string{lost: "「1」「0」 前に 1、後に 0（前の 1 行目）", added: "「10」 前に 0、後に 1（後の 1 行目）"}},
		{"a number parted", "| 12 |\n", "| 1 | 2 |\n", map[string]string{lost: "「12」 前に 1、後に 0（前の 1 行目）", added: "「1」「2」 前に 0、後に 1（後の 1 行目）"}},
		{"the signs of numbers", "1,234 -5 9:30 1.5\n", "1234 5 930 15\n", map[string]string{lost: "「1,234」「-5」「9:30」「1.5」 前に 1、後に 0（前の 1 行目）", added: "「1234」「5」「930」「15」 前に 0、後に 1（後の 1 行目）"}},
		{"a version", "| 3.x |\n", "| 4.x |\n", map[string]string{lost: "「3」 前に 1、後に 0（前の 1 行目）", added: "「4」 前に 0、後に 1（後の 1 行目）"}},
		{"a decimal at the start", "1.5\n", "2.5\n", map[string]string{lost: "「1.5」 前に 1、後に 0（前の 1 行目）", added: "「2.5」 前に 0、後に 1（後の 1 行目）"}},
		{"a number at the end of brackets", "1200)円\n", "円\n", map[string]string{lost: "「1200」 前に 1、後に 0（前の 1 行目）"}},
		{"a cell's number gone while a list is numbered", "| 1 |\n- 甲\n", "| |\n1. 甲\n", map[string]string{lost: "「1」 前に 1、後に 0（前の 1 行目）"}},
		{"one item numbered, two numbers gone", "1.甲\n1.乙\n", "1. 甲\n乙\n", map[string]string{lost: "「1」 前に 2、後に 1（前の 1、2 行目）"}},
		{"a number gone behind its item", "1. 甲 1\n", "1.甲\n", map[string]string{lost: "「1」 前に 2、後に 1（前の 1 行目）"}},
		{"a version gone while a list is numbered", "| 3.x系 |\n\n- 甲\n", "| x系 |\n\n3. 甲\n", map[string]string{lost: "「3」 前に 1、後に 0（前の 1 行目）"}},
		{"a number gone beside an item of its own", "1.x\n\n1. x\n", "x\n\n1. x\n", map[string]string{lost: "「1」 前に 1、後に 0（前の 1 行目）"}},
		{"a number new beside an item of its own", "x\n\n1. x\n", "1.x\n\n1. x\n", map[string]string{added: "「1」 前に 0、後に 1（後の 1 行目）"}},
		{"a cell gone while a number stays", "| 1 | 1.x |\n\n- x\n", "| | 1.x |\n\n1. x\n", map[string]string{lost: "「1」 前に 2、後に 1（前の 1 行目）"}},
		{"a cell gone beside a decimal", "| 1 | 1.5 |\n\n- 5\n", "| | (1.5) |\n\n1. 5\n", map[string]string{lost: "「1」 前に 1、後に 0（前の 1 行目）"}},
		{"a date in a cell", "| 2026. 12. 1 |\n", "| 2025. 12. 1 |\n", map[string]string{lost: "「2026」 前に 1、後に 0（前の 1 行目）", added: "「2025」 前に 0、後に 1（後の 1 行目）"}},
		{"a date in a cell of HTML", "<td>2026. 12. 1</td>\n", "<td>2025. 12. 1</td>\n", map[string]string{lost: "「2026」 前に 1、後に 0（前の 1 行目）", added: "「2025」 前に 0、後に 1（後の 1 行目）"}},
		{"a date in a row without outer bars", "2026. 12 | 甲\n", "2025. 12 | 甲\n", map[string]string{lost: "「2026」 前に 1、後に 0（前の 1 行目）", added: "「2025」 前に 0、後に 1（後の 1 行目）"}},
		{"a line after a style", "<style>\na\n</style>\n甲\n", "", map[string]string{lost: "「甲」 前に 1、後に 0（前の 4 行目）"}},
		{"a word between two styles", "<style>a</style>\n甲\n<style>b</style>\n", "", map[string]string{lost: "「甲」 前に 1、後に 0（前の 2 行目）"}},
		{"a word after a style in a comment", "<!-- <style> -->\n甲\n<style>a</style>\n", "", map[string]string{lost: "「甲」 前に 1、後に 0（前の 2 行目）"}},
		{"another note with a second link", "甲[^1]\n\n[^1]: [資](a)[料](b)\n[^2]: [資](a)[料](c)\n", "甲[^2]\n\n[^1]: [資](a)[料](b)\n[^2]: [資](a)[料](c)\n", map[string]string{gone: "「注釈: 資料 a b」 前に 1、後に 0（前の 1 行目）", put: "「注釈: 資料 a c」 前に 0、後に 1（後の 1 行目）"}},
		{"another note of the same words", "甲[^1]\n\n[^1]: [資料](a.md)\n[^2]: [資料](b.md)\n", "甲[^2]\n\n[^1]: [資料](a.md)\n[^2]: [資料](b.md)\n", map[string]string{gone: "「注釈: 資料 a.md」 前に 1、後に 0（前の 1 行目）", put: "「注釈: 資料 b.md」 前に 0、後に 1（後の 1 行目）"}},
		{"another note of a picture", "甲[^1]\n\n[^1]: ![](a.png)\n[^2]: ![](b.png)\n", "甲[^2]\n\n[^1]: ![](a.png)\n[^2]: ![](b.png)\n", map[string]string{gone: "「注釈: a.png」 前に 1、後に 0（前の 1 行目）", put: "「注釈: b.png」 前に 0、後に 1（後の 1 行目）"}},
		{"another sign in a note", "甲[^1]\n\n[^1]: ※\n", "甲[^1]\n\n[^1]: ＊\n", map[string]string{gone: "「注釈: ※」 前に 1、後に 0（前の 1 行目）", put: "「注釈: ＊」 前に 0、後に 1（後の 1 行目）"}},
		{"a line after a tag over two lines", "<td\n>甲</td>\n乙\n", "甲\n", map[string]string{lost: "「乙」 前に 1、後に 0（前の 3 行目）"}},
		{"a number after a word", "甲 1. 乙\n", "甲 乙\n", map[string]string{lost: "「1」 前に 1、後に 0（前の 1 行目）"}},
		{"code that is not bold", "`2**3`\n", "`23`\n", map[string]string{lost: "「2」「3」 前に 1、後に 0（前の 1 行目）", added: "「23」 前に 0、後に 1（後の 1 行目）"}},
		{"more signs of numbers", "1/2 1-2 −5 ✕ ✖\n", "12 5\n", map[string]string{lost: "「1/2」「1-2」「−5」「✕」「✖」 前に 1、後に 0（前の 1 行目）", added: "「12」「5」 前に 0、後に 1（後の 1 行目）"}},
		{"numbers joined before a word", "1\n2\n甲\n", "12甲\n", map[string]string{lost: "「1」 前に 1、後に 0（前の 1 行目）\n- 「2」 前に 1、後に 0（前の 2 行目）\n- 「甲」 前に 1、後に 0（前の 3 行目）", added: "「12甲」 前に 0、後に 1（後の 1 行目）"}},
		{"a word twice in a row", "甲\n甲\n", "甲甲\n甲\n", map[string]string{"前より増えた言葉（見出しにも書いた時など）": "「甲」 前に 2、後に 3（後の 2 行目）"}},
		{"words joined, one also a heading", "<td>利用者<br>登録</td>\n", "## 利用者\n\n利用者登録\n", map[string]string{"前より増えた言葉（見出しにも書いた時など）": "「利用者」 前に 1、後に 2（後の 1 行目）"}},
		{"words not one after the other", "甲\n丙\n乙\n", "甲乙\n丙\n", map[string]string{lost: "「甲」 前に 1、後に 0（前の 1 行目）\n- 「乙」 前に 1、後に 0（前の 3 行目）", added: "「甲乙」 前に 0、後に 1（後の 1 行目）"}},
		{"what is no tag", "甲 <A社> 乙\n", "甲 乙\n", map[string]string{lost: "「A社」 前に 1、後に 0（前の 1 行目）"}},
		{"code", "```\n<td>\n```\n`<br>`\n", "```\n```\n", map[string]string{lost: "「td」 前に 1、後に 0（前の 2 行目）\n- 「br」 前に 1、後に 0（前の 4 行目）"}},
		{"a word written twice", "甲\n", "# 甲\n\n甲\n", map[string]string{"前より増えた言葉（見出しにも書いた時など）": "「甲」 前に 1、後に 2（後の 1、3 行目）"}},
		{"a link", "[本文](#a)\n", "本文\n", map[string]string{gone: "「#a」 前に 1、後に 0（前の 1 行目）"}},
		{"another sheet", "[戻る](<#'Sheet 1'!A1>)\n", "[戻る](<#'Sheet 2'!A1>)\n", map[string]string{gone: "「#'Sheet 1'!A1」 前に 1、後に 0（前の 1 行目）", put: "「#'Sheet 2'!A1」 前に 0、後に 1（後の 1 行目）"}},
		{"a new picture", "甲\n", "甲\n\n<IMG SRC='a.png'>\n", map[string]string{put: "「a.png」 前に 0、後に 1（後の 3 行目）"}},
		{"what a picture shows", "<img src=\"a.png\" alt=\"構成図\">\n", "<img src=\"a.png\">\n", map[string]string{lost: "「構成図」 前に 1、後に 0（前の 1 行目）"}},
		{"a picture shown twice", "![](a.png)\n", "![](a.png)\n![](a.png)\n", map[string]string{"前より増えた、リンクの行き先、絵、注釈の印": "「a.png」 前に 1、後に 2（後の 1、2 行目）"}},
		{"a note no longer pointed to", "受付[^1]と検品\n\n[^1]: 窓口\n", "受付と検品\n\n[^1]: 窓口\n", map[string]string{gone: "「注釈: 窓口」 前に 1、後に 0（前の 1 行目）"}},
		{"a note pointed to before a colon", "受付[^1]: 朝\n\n[^1]: 窓口\n", "受付: 朝\n\n[^1]: 窓口\n", map[string]string{gone: "「注釈: 窓口」 前に 1、後に 0（前の 1 行目）"}},
		{"a picture named as its file", "![a.png](a.png)\n", "a.png\n", map[string]string{gone: "「a.png」 前に 1、後に 0（前の 1 行目）"}},
		{"a picture named as its address", "![https://e.com/a](https://e.com/a)\n", "https://e.com/a\n", map[string]string{gone: "「https://e.com/a」 前に 1、後に 0（前の 1 行目）"}},
		{"a file named as itself", "[a.md](a.md)\n", "a.md\n", map[string]string{gone: "「a.md」 前に 1、後に 0（前の 1 行目）"}},
		{"a note pointed to at the start", "[^1]甲\n\n[^1]: 窓口\n", "甲\n\n[^1]: 窓口\n", map[string]string{gone: "「注釈: 窓口」 前に 1、後に 0（前の 1 行目）"}},
		{"another picture", "![](<a 1.png>)\n![](<b 1.png>)\n", "![](<a 2.png>)\n![](<b 1.png>)\n", map[string]string{gone: "「a 1.png」 前に 1、後に 0（前の 1 行目）", put: "「a 2.png」 前に 0、後に 1（後の 1 行目）"}},
		{"a note without words", "受付[^1]\n", "受付\n", map[string]string{gone: "「注釈: 1」 前に 1、後に 0（前の 1 行目）"}},
		{"signs", "甲→乙 5+3 ※\n", "甲、乙 5 3\n", map[string]string{"前より減ったか、無くなった、記号と箇条書きの番号": "「→」「+」「※」 前に 1、後に 0（前の 1 行目）", "前より増えたか、前に無かった、記号と箇条書きの番号": "「、」 前に 0、後に 1（後の 1 行目）"}},
		{"more of a sign", "甲、乙\n", "甲、\n、乙\n", map[string]string{"前より増えたか、前に無かった、記号と箇条書きの番号": "「、」 前に 1、後に 2（後の 1、2 行目）"}},
		{"a list's number", "3. 甲\n", "甲\n", map[string]string{"前より減ったか、無くなった、記号と箇条書きの番号": "「3.」 前に 1、後に 0（前の 1 行目）"}},
		{"where it is from", "<!-- from: p1 A1, B2 -->\n甲\n<!-- read-from-picture: p2 -->\n", "<!-- from: p1 A1, C3 -->\n甲\n<!-- from: p2 -->\n", map[string]string{"前にあって、後に無い出どころ": "「p1 B2」 前に 1、後に 0（前の 1 行目）\n- 「read-from-picture: p2」 前に 1、後に 0（前の 3 行目）", "後にだけある出どころ": "「p1 C3」 前に 0、後に 1（後の 1 行目）\n- 「p2」 前に 0、後に 1（後の 3 行目）"}},
		{"a chart's word", "\n" + aChart, "\n" + strings.Replace(aChart, `|"可"|`, "", 1), map[string]string{lost: "「可」 前に 1、後に 0（前の 4 行目）"}},
		{"a chart's line", aChart, strings.Replace(aChart, "-->", "---", 1), map[string]string{"前にあって、後に無い図の行（線のつながりもここで見る）": "「p1s1[\"受付\"] -->|\"可\"| p1s2[\"検品\"]」 前に 1、後に 0（前の 3 行目）", "後にだけある図の行": "「p1s1[\"受付\"] ---|\"可\"| p1s2[\"検品\"]」 前に 0、後に 1（後の 3 行目）"}},
		{"a chart of messages", "```mermaid\nsequenceDiagram\n  A->>B: 依頼\n```\n", "```mermaid\nsequenceDiagram\n  A->>B: 回答\n```\n", map[string]string{lost: "「依頼」 前に 1、後に 0（前の 3 行目）", added: "「回答」 前に 0、後に 1（後の 3 行目）"}},
		{"what no reader sees", "<!-- 二行の\n覚え -->\n甲\n乙\n", "甲\n", map[string]string{lost: "「乙」 前に 1、後に 0（前の 4 行目）"}},
	} {
		said, same := compare(c.before, c.after)
		decided := 0
		for _, part := range []string{lost, added, gone, put} {
			if want := c.says[part]; want != "" {
				decided++
			} else if strings.Contains(said, "## "+part+": ") && !strings.Contains(said, "## "+part+": 0\n") {
				t.Errorf("%s: %s is not empty\n%s", c.name, part, said)
			}
		}
		if same != (decided == 0) || strings.HasPrefix(said, "# 合格") != same {
			t.Errorf("%s: same is %v\n%s", c.name, same, said)
		}
		for part, want := range c.says {
			_, list, _ := strings.Cut(said, "## "+part+": ")
			_, list, _ = strings.Cut(list, "\n")
			if !strings.HasPrefix(list, "- "+want+"\n") || strings.HasPrefix(strings.TrimPrefix(list, "- "+want+"\n"), "- ") {
				t.Errorf("%s: %s does not hold only %q\n%s", c.name, part, want, said)
			}
		}
	}
	if said, _ := compare("| 甲 | 乙 |\n|:---|---|\n| 丙 | 丁 |\n", "# 甲\n\n乙\n\n## 丙\n\n丁\n"); strings.Contains(said, "- 「") {
		t.Errorf("a table made headings lists its lines:\n%s", said)
	}
	if said, _ := compare("甲\n", "甲\n"); strings.Contains(said, "- 「") || !strings.HasSuffix(said, uncompared) {
		t.Errorf("a document and itself:\n%s", said)
	}
}

// A document with nothing left of it is told of at once, however long it was.
func TestALongDocumentIsCompared(t *testing.T) {
	var b strings.Builder
	for i := range 5000 {
		b.WriteString("項" + strings.Repeat("目", i%7+1) + string(rune('一'+i%2500)) + "\n")
	}
	start := time.Now()
	if _, same := compare(b.String(), "\n"); same {
		t.Error("nothing is left, and that is the same")
	}
	if _, same := compare(b.String(), strings.ReplaceAll(b.String(), "目", "日")); same {
		t.Error("other words are the same")
	}
	if took := time.Since(start); took > 20*time.Second {
		t.Errorf("it took %v", took)
	}
}

// compare ends as check does: 0 when nothing that decides is lost or new, else 1.
func TestCompareEndsWithWhetherItIsTheSame(t *testing.T) {
	dir := t.TempDir()
	before, after := filepath.Join(dir, "before.md"), filepath.Join(dir, "after.md")
	write(t, before, "甲\n\n乙\n")
	write(t, after, "# 乙\n\n甲\n")
	if r := run(t, "compare", before, after); r.code != 0 || !strings.HasPrefix(r.stdout, "# 合格") {
		t.Errorf("the same words: %+v", r)
	}
	write(t, after, "甲\n")
	if r := run(t, "compare", before, after); r.code != 1 || !strings.Contains(r.stdout, "「乙」 前に 1、後に 0") {
		t.Errorf("a word gone: %+v", r)
	}
	if r := run(t, "compare", before, filepath.Join(dir, "none.md")); r.code != 1 || !strings.Contains(r.stderr, "none.md") {
		t.Errorf("no such file: %+v", r)
	}
}
