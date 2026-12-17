package main

import (
	"fmt"
	"os"

	"github.com/marromugi/docslice/internal/document"
)

// format takes the empty lines out of the tables of the document at doc, writes it back when that changes it, tells
// what it did, and returns the document as it is now.
func format(doc string) string {
	t := document.Tidy(string(must(os.ReadFile(doc))))
	if len(t.Removed) > 0 {
		if err := os.WriteFile(doc, []byte(t.Text), must(os.Stat(doc)).Mode().Perm()); err != nil {
			fail(err)
		}
	}
	fmt.Printf("## 表の途中にあって消した、何も無い行（書き換える前の行番号）: %d\n", len(t.Removed))
	for _, n := range t.Removed {
		fmt.Printf("- %d\n", n)
	}
	fmt.Printf("## 表の途中の何も無い行の後にあり、マスの数が違うので表から外れて文字のまま出る行（書き換えた後の行番号）: %d\n", len(t.Left))
	for _, n := range t.Left {
		fmt.Printf("- %d\n", n)
	}
	return t.Text
}
