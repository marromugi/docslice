package webjs

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestTheScriptsAreWrittenOnceAndWhole(t *testing.T) {
	root := t.TempDir()
	dir, err := Folder(root)
	if err != nil {
		t.Fatal(err)
	}
	for name, has := range map[string]string{Mermaid: `"12.4.1"`, Marked: "marked v16.4.2"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !bytes.Contains(data, []byte(has)) {
			t.Errorf("%s: %d bytes, %v; want %s in it", name, len(data), err, has)
		}
	}
	again, err := Folder(root)
	files, _ := os.ReadDir(dir)
	if err != nil || again != dir || len(files) != 2 {
		t.Errorf("again: %s %v, %d files", again, err, len(files))
	}
}
