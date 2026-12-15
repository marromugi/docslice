package work

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/marromugi/docslice/internal/draw"
	"github.com/marromugi/docslice/internal/pyjson"
)

// DrawingFile keeps the mark of the drawing the folder's pages were made from.
const DrawingFile = "drawing.json"

// SayDrawn keeps the mark of the drawing the folder's pages are made from: its drawer and sum.
func (f Folder) SayDrawn(m draw.Mark) error {
	if err := os.MkdirAll(string(f), 0o755); err != nil {
		return err
	}
	return WriteJSON(filepath.Join(string(f), DrawingFile), pyjson.Object{{Key: "drawer", Value: m.Drawer}, {Key: "sum", Value: m.Sum}})
}

// DrawnSaid returns the mark of the drawing the folder's pages were made from; false for a folder that keeps none.
func (f Folder) DrawnSaid() (draw.Mark, bool, error) {
	path := filepath.Join(string(f), DrawingFile)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return draw.Mark{}, false, nil
	}
	if err != nil {
		return draw.Mark{}, false, err
	}
	var kept struct{ Drawer, Sum string }
	if err := json.Unmarshal(data, &kept); err != nil {
		return draw.Mark{}, false, fmt.Errorf("%s is not the mark of a drawing: %w", path, err)
	}
	if kept.Drawer == "" || kept.Sum == "" {
		return draw.Mark{}, false, fmt.Errorf("%s does not say which drawing the pages were made from", path)
	}
	return draw.Mark{Drawer: kept.Drawer, Sum: kept.Sum}, true, nil
}
