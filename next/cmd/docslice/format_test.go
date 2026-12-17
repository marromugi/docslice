package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// format and check write the document back with its tables whole, and tell which lines went and which rows are left out.
func TestFormatAndCheckJoinATableCutByAnEmptyLine(t *testing.T) {
	const cut = "| a | b |\n|---|---|\n| 1 | 2 |\n\n| 3 | 4 |\n\n| 5 |\n"
	const whole = "| a | b |\n|---|---|\n| 1 | 2 |\n| 3 | 4 |\n\n| 5 |\n"
	for _, argv := range [][]string{{"format"}, {"check", testFile(t, "book.xlsx")}} {
		doc := filepath.Join(t.TempDir(), "page.md")
		write(t, doc, cut)
		r := run(t, append(argv, doc)...)
		if r.stderr != "" {
			t.Fatalf("%s: %s", argv[0], r.stderr)
		}
		if got, err := os.ReadFile(doc); err != nil || string(got) != whole {
			t.Errorf("%s: the document is %q, %v", argv[0], got, err)
		}
		if !strings.Contains(r.stdout, "消した、何も無い行（書き換える前の行番号）: 1\n- 4\n") || !strings.Contains(r.stdout, "文字のまま出る行（書き換えた後の行番号）: 1\n- 6\n") {
			t.Errorf("%s said:\n%s", argv[0], r.stdout)
		}
	}
	doc := filepath.Join(t.TempDir(), "page.md")
	write(t, doc, whole)
	before, _ := os.Stat(doc)
	if r := run(t, "format", doc); r.code != 0 || !strings.Contains(r.stdout, "何も無い行（書き換える前の行番号）: 0\n") {
		t.Errorf("a whole table: %+v", r)
	}
	if after, _ := os.Stat(doc); !after.ModTime().Equal(before.ModTime()) {
		t.Error("a document with nothing to take out is written")
	}
}
