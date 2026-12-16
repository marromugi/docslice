package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
}

// The nearest DOCSLICE.md at or above the folder is the rules, stripped as str.strip strips; one that says nothing
// is no rules, also when one further up says something. A folder named DOCSLICE.md is passed over.
func TestRulesAreTheNearestFile(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, rulesFile), "　 上の決まり\n\n")
	writeFile(t, filepath.Join(root, "a", "b", rulesFile), " \n\t")
	writeFile(t, filepath.Join(root, "c", "d", "e", "keep"), "")
	if err := os.MkdirAll(filepath.Join(root, "c", "d", rulesFile), 0o755); err != nil {
		t.Fatal(err)
	}
	for start, want := range map[string][2]string{
		root:                                     {filepath.Join(root, rulesFile), "上の決まり"},
		filepath.Join(root, "a"):                 {filepath.Join(root, rulesFile), "上の決まり"},
		filepath.Join(root, "a", "b"):            {"", ""},
		filepath.Join(root, "c", "d", "e"):       {filepath.Join(root, rulesFile), "上の決まり"},
		filepath.Join(root, "a", "b", "missing"): {"", ""},
	} {
		path, text, err := rulesAt(start)
		if err != nil || path != want[0] || text != want[1] {
			t.Errorf("Rules(%s) = %q, %q, %v; want %q, %q", start, path, text, err, want[0], want[1])
		}
	}
	rel, err := filepath.Rel(mustGetwd(t), filepath.Join(root, "a"))
	if err != nil {
		t.Skip(err)
	}
	if path, _, err := rulesAt(rel); err != nil || path != filepath.Join(root, rulesFile) {
		t.Errorf("Rules of a relative folder = %q, %v", path, err)
	}
}

func mustGetwd(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return wd
}
