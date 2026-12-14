package draw

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/marromugi/docslice/internal/canvas"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pytext"
)

// pageDPI is how finely a page is drawn.
const pageDPI = 192

// pxPerPoint turns a PDF's points into the CSS pixels a model.Box is in.
const pxPerPoint = 96.0 / 72

// run returns what a program writes.
func run(name string, args ...string) ([]byte, error) {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return out, nil
}

// counted refuses a page number below 1, which pdftoppm and pdftotext take for every page.
func counted(number int) error {
	if number < 1 {
		return fmt.Errorf("no page %d: pages are counted from 1", number)
	}
	return nil
}

// pdfPicture returns the picture of a page of a PDF.
func pdfPicture(pdf string, number int, dpi float64) (*canvas.Canvas, error) {
	if err := counted(number); err != nil {
		return nil, err
	}
	n := strconv.Itoa(number)
	ppm, err := run("pdftoppm", "-f", n, "-l", n, "-r", strconv.FormatFloat(dpi, 'f', -1, 64), pdf)
	if err != nil {
		return nil, err
	}
	return canvas.FromPPM(ppm, dpi/96)
}

// pdfPages returns how many pages a PDF has.
func pdfPages(pdf string) (int, error) {
	out, err := run("pdfinfo", pdf)
	if err != nil {
		return 0, err
	}
	for _, line := range strings.Split(string(out), "\n") {
		if v, ok := strings.CutPrefix(line, "Pages:"); ok {
			n, err := strconv.Atoi(strings.TrimSpace(v))
			if err != nil {
				return 0, fmt.Errorf("pdfinfo %s wrote a page count that is not a number: %w", pdf, err)
			}
			return n, nil
		}
	}
	return 0, fmt.Errorf("pdfinfo %s wrote no page count", pdf)
}

// pdfSize returns a page's width and height in points, as it is shown: a page turned a quarter is as wide as it was tall.
func pdfSize(pdf string, number int) (w, h float64, err error) {
	n := strconv.Itoa(number)
	out, err := run("pdfinfo", "-f", n, "-l", n, pdf)
	if err != nil {
		return 0, 0, err
	}
	sized, turned := false, false
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) < 4 || f[0] != "Page" || f[1] != n {
			continue
		}
		switch f[2] {
		case "size:":
			if len(f) < 6 || f[4] != "x" {
				return 0, 0, fmt.Errorf("pdfinfo %s wrote an unknown size: %s", pdf, line)
			}
			if w, err = strconv.ParseFloat(f[3], 64); err != nil {
				return 0, 0, fmt.Errorf("pdfinfo %s wrote an unknown size: %s: %w", pdf, line, err)
			}
			if h, err = strconv.ParseFloat(f[5], 64); err != nil {
				return 0, 0, fmt.Errorf("pdfinfo %s wrote an unknown size: %s: %w", pdf, line, err)
			}
			sized = true
		case "rot:":
			turned = f[3] == "90" || f[3] == "270"
		}
	}
	if !sized {
		return 0, 0, fmt.Errorf("pdfinfo %s wrote no size of page %d", pdf, number)
	}
	if turned {
		w, h = h, w
	}
	return w, h, nil
}

// pictureZoom is how much pdftohtml is asked to enlarge a page: it writes whole numbers, so more loses less. It
// enlarges by at most 3, whatever it is asked, so the scale it used is measured from the page it writes.
const pictureZoom = 3

// pdfPictures returns where each raster picture lies on a page of a PDF, cut to the page. pdftohtml gives a
// picture cropped in the file at its size before the crop.
func pdfPictures(pdf string, number int) ([]model.Box, error) {
	w, h, err := pdfSize(pdf, number)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp(filepath.Dir(pdf), "pictures-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	n := strconv.Itoa(number)
	if _, err := run("pdftohtml", "-xml", "-q", "-f", n, "-l", n, "-zoom", strconv.Itoa(pictureZoom), pdf, filepath.Join(dir, "page")); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, "page.xml"))
	if err != nil {
		return nil, err
	}
	return htmlPictures(data, number, w, h)
}

// htmlPictures reads the pictures of a page w by h points from what pdftohtml -xml writes.
func htmlPictures(data []byte, number int, w, h float64) ([]model.Box, error) {
	d := xml.NewDecoder(bytes.NewReader(bytes.ToValidUTF8(data, []byte("�"))))
	d.Strict = false
	d.Entity = xml.HTMLEntity
	var page *model.Box // as pdftohtml writes it
	var out []model.Box
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("pdftohtml: %w", err)
		}
		t, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch t.Name.Local {
		case "page":
			at, err := attrFloat(t, "number")
			if err != nil {
				return nil, err
			}
			page = nil
			if int(at) == number {
				b, err := htmlBox(t)
				if err != nil {
					return nil, err
				}
				if b.W <= 0 || b.H <= 0 {
					return nil, fmt.Errorf("pdftohtml wrote page %d with no size", number)
				}
				page = &b
			}
		case "image":
			if page == nil {
				continue
			}
			b, err := htmlBox(t)
			if err != nil {
				return nil, err
			}
			if cut, ok := within(b, *page); ok {
				sx, sy := w/page.W*pxPerPoint, h/page.H*pxPerPoint
				out = append(out, model.Box{X: cut.X * sx, Y: cut.Y * sy, W: cut.W * sx, H: cut.H * sy})
			}
		}
	}
	return out, nil
}

// htmlBox reads the box pdftohtml writes on a <page> or <image>. On a turned page it writes a picture from its far
// edge, with a width or height below 0.
func htmlBox(t xml.StartElement) (model.Box, error) {
	var e [4]float64
	for i, a := range []string{"left", "top", "width", "height"} {
		v, err := attrFloat(t, a)
		if err != nil {
			return model.Box{}, err
		}
		e[i] = v
	}
	b := model.Box{X: e[0], Y: e[1], W: e[2], H: e[3]}
	if b.W < 0 {
		b.X, b.W = b.X+b.W, -b.W
	}
	if b.H < 0 {
		b.Y, b.H = b.Y+b.H, -b.H
	}
	return b, nil
}

// within returns the part of b inside the page, and whether any of it is.
func within(b, page model.Box) (model.Box, bool) {
	x, y := max(b.X, page.X), max(b.Y, page.Y)
	right, bottom := min(b.Right(), page.Right()), min(b.Bottom(), page.Bottom())
	if right <= x || bottom <= y {
		return model.Box{}, false
	}
	return model.Box{X: x, Y: y, W: right - x, H: bottom - y}, true
}

// pdfTextLines returns where each line of text is drawn on a page of a PDF.
func pdfTextLines(pdf string, number int) ([]TextLine, error) {
	l, err := pdfLayout(pdf, number)
	if err != nil {
		return nil, err
	}
	return l.out, nil
}

// pdfWords returns each word drawn on a page of a PDF, in the order pdftotext gives them.
func pdfWords(pdf string, number int) ([]model.BoxText, error) {
	l, err := pdfLayout(pdf, number)
	if err != nil {
		return nil, err
	}
	return l.drawn, nil
}

// pdfLayout reads the lines and words pdftotext finds on a page of a PDF.
func pdfLayout(pdf string, number int) (*bboxLayout, error) {
	if err := counted(number); err != nil {
		return nil, err
	}
	n := strconv.Itoa(number)
	o, err := run("pdftotext", "-bbox-layout", "-f", n, "-l", n, pdf, "-")
	if err != nil {
		return nil, err
	}
	d := xml.NewDecoder(bytes.NewReader(bytes.ToValidUTF8(o, []byte("�"))))
	d.Strict = false
	d.Entity = xml.HTMLEntity
	var l bboxLayout
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("pdftotext %s: %w", pdf, err)
		}
		if err := l.take(tok); err != nil {
			return nil, err
		}
	}
	return &l, nil
}

// bboxLayout gathers the lines of what pdftotext -bbox-layout writes, a token at a time.
type bboxLayout struct {
	out            []TextLine
	drawn          []model.BoxText // every word of the page
	words          []word          // of the line being read
	edges          [4]float64      // of the line being read: left, top, right, bottom
	inLine         bool
	inWord         bool
	wordHasNoChild bool
}

type word struct {
	x, y, right, bottom float64
	text                string
}

func (l *bboxLayout) take(tok xml.Token) error {
	switch t := tok.(type) {
	case xml.StartElement:
		return l.start(t)
	case xml.CharData:
		if l.inWord && l.wordHasNoChild {
			l.words[len(l.words)-1].text += string(t)
		}
	case xml.EndElement:
		switch t.Name.Local {
		case "word":
			if l.inWord {
				l.endWord()
			}
			l.inWord = false
		case "line":
			l.inLine = false
			l.endLine()
		}
	}
	return nil
}

func (l *bboxLayout) start(t xml.StartElement) error {
	switch {
	case t.Name.Local == "line":
		l.inLine, l.words = true, nil
		for i, a := range []string{"xMin", "yMin", "xMax", "yMax"} {
			v, err := attrFloat(t, a)
			if err != nil {
				return err
			}
			l.edges[i] = v
		}
	case t.Name.Local == "word" && l.inLine:
		var e [4]float64
		for i, a := range []string{"xMin", "yMin", "xMax", "yMax"} {
			v, err := attrFloat(t, a)
			if err != nil {
				return err
			}
			e[i] = v
		}
		l.words, l.inWord, l.wordHasNoChild = append(l.words, word{x: e[0], y: e[1], right: e[2], bottom: e[3]}), true, true
	case l.inWord:
		l.wordHasNoChild = false
	}
	return nil
}

// endWord adds the word just read to the page's words, unless it has no text.
func (l *bboxLayout) endWord() {
	w := l.words[len(l.words)-1]
	if s := strings.Map(dropPrivateUse, w.text); s != "" {
		k := pxPerPoint
		l.drawn = append(l.drawn, model.BoxText{Box: model.Box{X: w.x * k, Y: w.y * k, W: w.right*k - w.x*k, H: w.bottom*k - w.y*k}, Text: s})
	}
}

// endLine adds the line just read, unless it has no text or no size.
func (l *bboxLayout) endLine() {
	k := pxPerPoint
	s := lineText(l.words)
	e := l.edges
	b := model.Box{X: e[0] * k, Y: e[1] * k, W: e[2]*k - e[0]*k, H: e[3]*k - e[1]*k}
	if s != "" && e[2]*k > e[0]*k && e[3]*k > e[1]*k {
		l.out = append(l.out, TextLine{Box: b, Text: s})
	}
}

// lineText returns the text of a line's words, left to right.
func lineText(words []word) string {
	sort.Slice(words, func(i, j int) bool {
		if words[i].x != words[j].x {
			return words[i].x < words[j].x
		}
		return words[i].text < words[j].text
	})
	s := ""
	for _, w := range words {
		last, _ := utf8.DecodeLastRuneInString(s)
		first, size := utf8.DecodeRuneInString(w.text)
		if s != "" && isASCII(last) && (size == 0 || isASCII(first)) { // Japanese is written without spaces
			s += " "
		}
		s += w.text
	}
	return pytext.Strip(strings.Map(dropPrivateUse, s))
}

// dropPrivateUse is for strings.Map: a private-use character, which a font draws as its own sign, is not text.
func dropPrivateUse(r rune) rune {
	if isPrivateUse(r) {
		return -1
	}
	return r
}

func isASCII(r rune) bool { return r < 0x80 }

func isPrivateUse(r rune) bool { return r >= 0xe000 && r <= 0xf8ff }

// attrFloat reads a number poppler writes on an element.
func attrFloat(t xml.StartElement, name string) (float64, error) {
	for _, a := range t.Attr {
		if a.Name.Local == name {
			v, err := strconv.ParseFloat(strings.TrimSpace(a.Value), 64)
			if err != nil {
				return 0, fmt.Errorf("poppler wrote <%s %s=%q>, not a number: %w", t.Name.Local, name, a.Value, err)
			}
			return v, nil
		}
	}
	return 0, fmt.Errorf("poppler wrote a <%s> without %s", t.Name.Local, name)
}
