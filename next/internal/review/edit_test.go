package review

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestAnEditMovesWhatWasSaidWithItsLines(t *testing.T) {
	doc := filepath.Join(t.TempDir(), "document.md")
	if err := os.WriteFile(doc, []byte("# a\n\nb\n\nc\n\nd\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	comments := []Comment{{ID: 1, From: 0, To: 0}, {ID: 2, From: 1, To: 1}, {ID: 3, From: 5, To: 5}, {ID: 4, From: 7, To: 7}}
	if err := keep(beside(doc, "comments"), comments); err != nil {
		t.Fatal(err)
	}
	if err := keep(beside(doc, "questions"), []Question{{ID: 1, From: 5, To: 7}}); err != nil {
		t.Fatal(err)
	}
	_, mark, err := Text(doc)
	if err != nil {
		t.Fatal(err)
	}
	// b goes, c is rewritten over two lines
	if err := Edit(doc, mark, "# a\n\nc1\nc2\nc3\nc4\n\nd"); err != nil {
		t.Fatal(err)
	}
	got, err := Comments(doc)
	if err != nil {
		t.Fatal(err)
	}
	var lines [][2]int
	for _, c := range got {
		lines = append(lines, [2]int{c.From, c.To})
	}
	if want := [][2]int{{0, 0}, {1, 1}, {5, 5}, {8, 8}}; !reflect.DeepEqual(lines, want) {
		t.Errorf("comments at %v, want %v", lines, want)
	}
	asked, err := Questions(doc)
	if err != nil || asked[0].From != 5 || asked[0].To != 8 {
		t.Errorf("question %+v, %v", asked, err)
	}
	typed, err := Typed(doc)
	if want := []string{"c1", "c2", "c3", "c4"}; err != nil || !reflect.DeepEqual(typed, want) {
		t.Errorf("typed %q, want %q (%v)", typed, want, err)
	}
}
