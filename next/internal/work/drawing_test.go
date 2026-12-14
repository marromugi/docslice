package work

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/draw"
)

func TestDrawnSaidIsWhatWasSaid(t *testing.T) {
	f := Folder(filepath.Join(t.TempDir(), "work"))
	if _, kept, err := f.DrawnSaid(); kept || err != nil {
		t.Errorf("a folder that keeps no mark: %v %v", kept, err)
	}
	said := draw.Mark{Drawer: "libreoffice", Sum: "abc"}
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
	if err := os.WriteFile(filepath.Join(string(f), DrawingFile), []byte(`{"drawer": `), 0o644); err != nil {
		t.Fatal(err)
	}
	var broken *json.SyntaxError
	if _, _, err := f.DrawnSaid(); !errors.As(err, &broken) || !strings.Contains(err.Error(), DrawingFile) {
		t.Errorf("a broken mark: %v", err)
	}
	if err := os.WriteFile(filepath.Join(string(f), DrawingFile), []byte(`{"sum": "abc"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.DrawnSaid(); err == nil {
		t.Error("a mark without its drawer is taken")
	}
	other := Folder(t.TempDir())
	if err := os.Mkdir(filepath.Join(string(other), DrawingFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := other.DrawnSaid(); err == nil {
		t.Error("a mark that cannot be read is taken as none")
	}
}
