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
		{"HTML in a cell and before an indented line", "<table>\n  <tr>\n    <td>\n1\n\nnext</td>\n\n    <td>2</td>\n  </tr>\n</table>\n", "<table>\n  <tr>\n    <td>\n1\nnext</td>\n    <td>2</td>\n  </tr>\n</table>\n", []int{5, 7}, nil},
		{"HTML in pre stays", "<table><tr><td><pre>\na\n\nb\n</pre></td></tr>\n\n</table>\n", "<table><tr><td><pre>\na\n\nb\n</pre></td></tr>\n</table>\n", []int{6}, nil},
		{"HTML without its close stays", "<table>\n<tr><td>1</td></tr>\n\n次の文\n", "<table>\n<tr><td>1</td></tr>\n\n次の文\n", nil, nil},
		{"HTML said in code stays", "`<table>`\n\n文\n\n`</table>`\n", "`<table>`\n\n文\n\n`</table>`\n", nil, nil},
		{"the empty line after a table stays", "<table>\n<tr><td>1</td></tr>\n</table>\n\n" + head, "<table>\n<tr><td>1</td></tr>\n</table>\n\n" + head, nil, nil},
	} {
		got := Tidy(c.text)
		if got.Text != c.want || !reflect.DeepEqual(got.Removed, c.removed) || !reflect.DeepEqual(got.Left, c.left) {
			t.Errorf("%s: got %q, removed %v, left %v; want %q, removed %v, left %v", c.name, got.Text, got.Removed, got.Left, c.want, c.removed, c.left)
		}
	}
}
