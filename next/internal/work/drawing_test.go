package work

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/marromugi/docslice/internal/draw"
)

func TestDrawnSaidIsWhatWasSaid(t *testing.T) {
	f := Folder(filepath.Join(t.TempDir(), "work"))
	if _, kept, err := f.DrawnSaid(); kept || err != nil {
		t.Errorf("a folder that keeps no mark: %v %v", kept, err)
	}
	said := draw.Mark{Drawer: "libreoffice", Of: "the pages", When: "fonts change", Sum: "abc"}
	if err := f.SayDrawn(said); err != nil {
		t.Fatal(err)
	}
	if got, kept, err := f.DrawnSaid(); got != said || !kept || err != nil {
		t.Errorf("DrawnSaid = %+v %v %v; want %+v", got, kept, err, said)
	}
	if err := os.WriteFile(filepath.Join(string(f), DrawingFile), []byte(`{"drawer": "own"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.DrawnSaid(); err == nil {
		t.Error("a mark without its sum is taken")
	}
}
