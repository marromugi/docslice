package screen

import (
	"errors"
	"io/fs"
	"testing"
	"testing/fstest"
)

func TestFilesInServesTheBuildFromItsRoot(t *testing.T) {
	files, err := filesIn(fstest.MapFS{
		"build/.keep":                {},
		"build/dist/index.html":      {Data: []byte("<!doctype html>")},
		"build/dist/assets/index.js": {Data: []byte("1")},
	})
	if err != nil {
		t.Fatalf("filesIn: %v", err)
	}
	for _, name := range []string{"index.html", "assets/index.js"} {
		if _, err := fs.Stat(files, name); err != nil {
			t.Errorf("Stat(%s): %v", name, err)
		}
	}
}

func TestFilesInReportsAnUnbuiltScreen(t *testing.T) {
	if _, err := filesIn(fstest.MapFS{"build/.keep": {}}); !errors.Is(err, ErrNotBuilt) {
		t.Errorf("filesIn without a build: err = %v, want ErrNotBuilt", err)
	}
}
