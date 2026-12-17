package draw

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var notShown = regexp.MustCompile(`\sshow\s*=\s*["'](?:0|false)["']`)

// withEverySlideShown writes a copy of a pptx in which no slide is hidden, and reports whether one was; with none, no
// copy is written. An office program leaves a hidden slide out of its PDF, and page n would then not be slide n.
func withEverySlideShown(path, copied string) (bool, error) {
	other, err := rewritten(path, copied, func(name string, part []byte) ([]byte, error) {
		if !strings.HasPrefix(name, "ppt/slides/") {
			return part, nil
		}
		d := xml.NewDecoder(bytes.NewReader(part))
		for {
			from := d.InputOffset()
			tok, err := d.Token()
			if err != nil {
				return nil, fmt.Errorf("looking for hidden slides in %s of %s: %w", name, path, err)
			}
			if _, root := tok.(xml.StartElement); root {
				to := d.InputOffset()
				tag := notShown.ReplaceAll(part[from:to], nil)
				return append(append(append([]byte{}, part[:from]...), tag...), part[to:]...), nil
			}
		}
	})
	if errors.Is(err, zip.ErrFormat) { // what it cannot open, the office program says
		return false, nil
	}
	return other, err
}
