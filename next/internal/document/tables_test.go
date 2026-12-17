package document

import (
	"reflect"
	"testing"
)

func TestTidyJoinsWhatAnEmptyLineCutsOutOfATable(t *testing.T) {
	const head = "| a | b |\n|---|---|\n| 1 | 2 |\n"
	for _, c := range []struct {
		name, text, want string
		removed, left    []int
	}{
		{"an empty line between rows", head + "\n| 3 | 4 |\n", head + "| 3 | 4 |\n", []int{4}, nil},
		{"spaces only, twice", head + "  \n\t\n| 3 | 4 |\n", head + "| 3 | 4 |\n", []int{4, 5}, nil},
		{"after the delimiter", "| a | b |\n|---|---|\n\n| 1 | 2 |\n", "| a | b |\n|---|---|\n| 1 | 2 |\n", []int{3}, nil},
		{"another number of cells after a joined row", head + "\n| 3 | 4 |\n\n| 5 |\n", head + "| 3 | 4 |\n\n| 5 |\n", []int{4}, []int{6}},
		{"a row of empty cells stays", head + "|   |   |\n| 3 | 4 |\n", head + "|   |   |\n| 3 | 4 |\n", nil, nil},
		{"a second table", head + "\n| c | d |\n|---|---|\n| 5 | 6 |\n", head + "\n| c | d |\n|---|---|\n| 5 | 6 |\n", nil, nil},
		{"another number of cells", head + "\n| 3 | 4 | 5 |\n", head + "\n| 3 | 4 | 5 |\n", nil, []int{5}},
		{"an escaped pipe is in a cell", head + "\n| a\\|b | 4 |\n", head + "| a\\|b | 4 |\n", []int{4}, nil},
		{"words after the table", head + "\n次の文\n", head + "\n次の文\n", nil, nil},
		{"rows without a table", "| 1 | 2 |\n\n| 3 | 4 |\n", "| 1 | 2 |\n\n| 3 | 4 |\n", nil, nil},
		{"a table in code", "```\n" + head + "\n| 3 | 4 |\n```\n", "```\n" + head + "\n| 3 | 4 |\n```\n", nil, nil},
		{"HTML between rows", "<table>\n<tr><td>1</td></tr>\n\n<tr><td>2</td></tr>\n</table>\n", "<table>\n<tr><td>1</td></tr>\n<tr><td>2</td></tr>\n</table>\n", []int{3}, nil},
		{"HTML before an indented line", "<table>\n  <tr>\n    <td>1</td>\n\n    <td>2</td>\n  </tr>\n</table>\n", "<table>\n  <tr>\n    <td>1</td>\n    <td>2</td>\n  </tr>\n</table>\n", []int{4}, nil},
		{"HTML next to words in a cell stays", "<table>\n<tr><td>\n1\n\nnext</td></tr>\n</table>\n", "<table>\n<tr><td>\n1\n\nnext</td></tr>\n</table>\n", nil, nil},
		{"Markdown in an HTML cell stays", "<table>\n<tr><td>\n\n**bold** and\n\n- one\n- two\n\n</td></tr>\n</table>\n", "<table>\n<tr><td>\n\n**bold** and\n\n- one\n- two\n\n</td></tr>\n</table>\n", nil, nil},
		{"HTML in indented code stays", "Example:\n\n    <table>\n    <tr><td>a</td></tr>\n\n    </table>\n\nend\n", "Example:\n\n    <table>\n    <tr><td>a</td></tr>\n\n    </table>\n\nend\n", nil, nil},
		{"a shorter fence in a fence stays code", "````md\n```\n" + head + "\n| 3 | 4 |\n````\n", "````md\n```\n" + head + "\n| 3 | 4 |\n````\n", nil, nil},
		{"tags escaped in words", "Start a table with \\<table>.\n\nA second paragraph.\n\nEnd it with \\</table>.\n", "Start a table with \\<table>.\n\nA second paragraph.\n\nEnd it with \\</table>.\n", nil, nil},
		{"a table named in a comment", "<!-- <table> -->\n\npara one\n\n<table>\n<tr><td>a</td></tr>\n\n<tr><td>b</td></tr>\n</table>\n", "<!-- <table> -->\n\npara one\n\n<table>\n<tr><td>a</td></tr>\n<tr><td>b</td></tr>\n</table>\n", []int{7}, nil},
		{"HTML in pre stays", "<table><tr><td><pre>\n<b>a</b>\n\n<b>b</b>\n</pre></td></tr>\n\n</table>\n", "<table><tr><td><pre>\n<b>a</b>\n\n<b>b</b>\n</pre></td></tr>\n</table>\n", []int{6}, nil},
		{"HTML without its close stays", "<table>\n<tr><td>1</td></tr>\n\n次の文\n", "<table>\n<tr><td>1</td></tr>\n\n次の文\n", nil, nil},
		{"HTML said in code stays", "`<table>`\n\n文\n\n`</table>`\n", "`<table>`\n\n文\n\n`</table>`\n", nil, nil},
		{"the empty line after a table stays", "<table>\n<tr><td>1</td></tr>\n</table>\n\n" + head, "<table>\n<tr><td>1</td></tr>\n</table>\n\n" + head, nil, nil},
		{"no newline at the end", "| a | b |\n|---|---|\n| 1 | 2 |", "| a | b |\n|---|---|\n| 1 | 2 |", nil, nil},
		{"a lone row at the end", "x\n| a |", "x\n| a |", nil, nil},
		{"a joined row at the end", head + "\n| 3 | 4 |", head + "| 3 | 4 |", []int{4}, nil},
		{"indented rows, short delimiters, spaces after the last pipe", "  | a | b |   \n  |-|:-:|\n  | 1 | 2\n\n  | 3 | 4 |\n", "  | a | b |   \n  |-|:-:|\n  | 1 | 2\n  | 3 | 4 |\n", []int{4}, nil},
		{"two rows left", head + "\n| x |\n\n| c | d |\n|---|---|\n| 1 | 2 |\n\n| y |\n", head + "\n| x |\n\n| c | d |\n|---|---|\n| 1 | 2 |\n\n| y |\n", nil, []int{5, 11}},
		{"a second table cut too", head + "\n| c | d |\n|---|---|\n| 5 | 6 |\n\n| 7 | 8 |\n", head + "\n| c | d |\n|---|---|\n| 5 | 6 |\n| 7 | 8 |\n", []int{8}, nil},
		{"words end the table", head + "words\n\n| 3 | 4 |\n", head + "words\n\n| 3 | 4 |\n", nil, nil},
		{"HTML in capitals", "<TABLE>\n<tr><td>1</td></tr>\n\n<tr><td>2</td></tr>\n</TABLE >\n", "<TABLE>\n<tr><td>1</td></tr>\n<tr><td>2</td></tr>\n</TABLE >\n", []int{3}, nil},
		{"two HTML tables, pre in the first", "x\n\n<table>\n<tr><td><pre>\n<b>a</b>\n\n<b>b</b>\n</pre></td></tr>\n</table>\n\n<table>\n<tr><td>1</td></tr>\n\n<tr><td>2</td></tr>\n</table>\n", "x\n\n<table>\n<tr><td><pre>\n<b>a</b>\n\n<b>b</b>\n</pre></td></tr>\n</table>\n\n<table>\n<tr><td>1</td></tr>\n<tr><td>2</td></tr>\n</table>\n", []int{13}, nil},
		{"pre in a table far down", "a\nb\nc\nd\ne\nf\n\n<table>\n<tr><td><pre>\n<b>x</b>\n\n<b>y</b>\n</pre></td></tr>\n</table>\n", "a\nb\nc\nd\ne\nf\n\n<table>\n<tr><td><pre>\n<b>x</b>\n\n<b>y</b>\n</pre></td></tr>\n</table>\n", nil, nil},
		{"HTML in fenced code", "```html\n<table>\n<tr><td>1</td></tr>\n\n<tr><td>2</td></tr>\n</table>\n```\n", "```html\n<table>\n<tr><td>1</td></tr>\n\n<tr><td>2</td></tr>\n</table>\n```\n", nil, nil},
		{"HTML in HTML", "<table>\n<tr><td><table>\n<tr><td>1</td></tr>\n</table></td></tr>\n\n<tr><td>2</td></tr>\n</table>\n", "<table>\n<tr><td><table>\n<tr><td>1</td></tr>\n</table></td></tr>\n<tr><td>2</td></tr>\n</table>\n", []int{5}, nil},
		{"a close without its open", "</table>\n\n<table>\n<tr><td>1</td></tr>\n\n<tr><td>2</td></tr>\n</table>\n", "</table>\n\n<table>\n<tr><td>1</td></tr>\n<tr><td>2</td></tr>\n</table>\n", []int{5}, nil},
		{"pre without its close runs to the table's end", "<table>\n<tr><td><pre>\n<b>a</b>\n\n</td></tr>\n</table>\n", "<table>\n<tr><td><pre>\n<b>a</b>\n\n</td></tr>\n</table>\n", nil, nil},
		{"Markdown after a tag in a cell stays", "<table>\n<tr><td>\n\n<b>Note:</b> see **this**\n\n<https://example.com> and *x*\n\n</td></tr>\n</table>\n", "<table>\n<tr><td>\n\n<b>Note:</b> see **this**\n\n<https://example.com> and *x*\n\n</td></tr>\n</table>\n", nil, nil},
		{"two empty lines between rows", "<table>\n<tr><td>1</td></tr>\n\n\n<tr><td>2</td></tr>\n</table>\n", "<table>\n<tr><td>1</td></tr>\n<tr><td>2</td></tr>\n</table>\n", []int{3, 4}, nil},
		{"a close in a comment inside a table", "<table>\n<tr><td>1</td></tr> <!-- </table> -->\n\n<tr><td>2</td></tr>\n</table>\n", "<table>\n<tr><td>1</td></tr> <!-- </table> -->\n<tr><td>2</td></tr>\n</table>\n", []int{3}, nil},
		{"an escaped close inside a table", "<table>\n<tr><td>\\</table></td></tr>\n\n<tr><td>2</td></tr>\n</table>\n", "<table>\n<tr><td>\\</table></td></tr>\n<tr><td>2</td></tr>\n</table>\n", []int{3}, nil},
		{"code inline at the start of a line is no fence", "```x``` is inline code.\n\n```\n" + head + "\n| 3 | 4 |\n```\n", "```x``` is inline code.\n\n```\n" + head + "\n| 3 | 4 |\n```\n", nil, nil},
		{"two backticks are no fence", "``x`` y\n\n" + head + "\n| 3 | 4 |\n", "``x`` y\n\n" + head + "| 3 | 4 |\n", []int{6}, nil},
		{"a fence of tildes, closed with spaces after", "text\n~~~\n" + head + "\n| 3 | 4 |\n~~~  \n" + head + "\n| 3 | 4 |\n", "text\n~~~\n" + head + "\n| 3 | 4 |\n~~~  \n" + head + "| 3 | 4 |\n", []int{12}, nil},
		{"a fence closes only with its own mark, no shorter, and nothing after", "```\n~~~\n```` js\n``\n" + head + "\n| 3 | 4 |\n```\n" + head + "\n| 3 | 4 |\n", "```\n~~~\n```` js\n``\n" + head + "\n| 3 | 4 |\n```\n" + head + "| 3 | 4 |\n", []int{14}, nil},
		{"a fence indented four is no fence", "    ```\n" + head + "\n| 3 | 4 |\n", "    ```\n" + head + "| 3 | 4 |\n", []int{5}, nil},
		{"a close between two comments", "<table>\n<tr><td>1</td></tr>\n\n<tr><td>2</td></tr>\n<!-- a --></table><!-- b -->\n", "<table>\n<tr><td>1</td></tr>\n<tr><td>2</td></tr>\n<!-- a --></table><!-- b -->\n", []int{3}, nil},
		{"two backticks alone are no fence", "``\n" + head + "\n| 3 | 4 |\n", "``\n" + head + "| 3 | 4 |\n", []int{5}, nil},
		{"an empty line before <pre> in a cell stays", "<table>\n<tr><td>\n\n<pre>\na\n\n**b**\n</pre>\n</td></tr>\n</table>\n", "<table>\n<tr><td>\n\n<pre>\na\n\n**b**\n</pre>\n</td></tr>\n</table>\n", nil, nil},
		{"rows in capitals", "<table>\n<TR><TD>1</TD></TR>\n\n<TR><TD>2</TD></TR>\n</table>\n", "<table>\n<TR><TD>1</TD></TR>\n<TR><TD>2</TD></TR>\n</table>\n", []int{3}, nil},
		{"a tag after words, or one that only begins like p", "<table>\n<tr><td>\n1 <td>\n\n<picture></picture>\n\n<tr><td>2</td></tr>\n</table>\n", "<table>\n<tr><td>\n1 <td>\n\n<picture></picture>\n\n<tr><td>2</td></tr>\n</table>\n", nil, nil},
		{"a backtick after tildes keeps the fence", "~~~ a`b\n" + head + "\n| 3 | 4 |\n~~~\n", "~~~ a`b\n" + head + "\n| 3 | 4 |\n~~~\n", nil, nil},
		{"a row holding a pre joins", "<table>\n<tr><td>1</td></tr>\n\n<tr><td><pre>x</pre></td></tr>\n</table>\n", "<table>\n<tr><td>1</td></tr>\n<tr><td><pre>x</pre></td></tr>\n</table>\n", []int{3}, nil},
		{"words before a tag in a cell stay apart", "<table>\n<tr><td>\nwords <td>\n\n<tr><td>2</td></tr>\n</table>\n", "<table>\n<tr><td>\nwords <td>\n\n<tr><td>2</td></tr>\n</table>\n", nil, nil},
	} {
		got := Tidy(c.text)
		if got.Text != c.want || !reflect.DeepEqual(got.Removed, c.removed) || !reflect.DeepEqual(got.Left, c.left) {
			t.Errorf("%s: got %q, removed %v, left %v; want %q, removed %v, left %v", c.name, got.Text, got.Removed, got.Left, c.want, c.removed, c.left)
		}
	}
}
