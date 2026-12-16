package steps

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/marromugi/docslice/internal/draw"
	"github.com/marromugi/docslice/internal/pyjson"
	"github.com/marromugi/docslice/internal/pytext"
	"github.com/marromugi/docslice/internal/read"
	"github.com/marromugi/docslice/internal/work"
)

// Piece is one piece of the document: an area of a page (p3-2), a note over a sheet's cells (p6-note1), or what lay
// in no area (p3-loose). No piece's text is changed by arranging.
type Piece struct {
	ID    string
	Page  int
	Kind  string
	Label string
	Text  string
	Shape *Shape // of an area whose areas.json keeps a comment on how it reads
	// Edited: the piece is the whole of a page whose page.md was changed by hand (p3-page). Its areas' texts are
	// build's, not the page's, so the page is one piece.
	Edited bool
}

// pieces returns the document's pieces in its order, from the pages that have areas, and the pages' titles.
func pieces(file string, folder work.Folder) ([]Piece, []string, error) {
	r, d, err := openBuilt("", file, folder)
	if err != nil {
		return nil, nil, err
	}
	defer r.Close()
	return piecesOf(r, d, file, folder)
}

// piecesOf is pieces of a file that is open, placed with what d reads of its pages.
func piecesOf(r read.Reader, d draw.Drawer, file string, folder work.Folder) ([]Piece, []string, error) {
	titles, err := r.Titles()
	if err != nil {
		return nil, nil, err
	}
	chosen, err := choose(r, folder, "")
	if err != nil {
		return nil, nil, err
	}
	var out []Piece
	for _, n := range chosen.Pages {
		dir := folder.Page(n)
		if !exists(filepath.Join(dir, work.AreasFile)) {
			text, err := os.ReadFile(filepath.Join(dir, work.PageFile))
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, nil, err
			}
			one := Piece{ID: fmt.Sprintf("p%d-1", n), Page: n, Kind: "figure", Text: strings.Trim(string(text), "\n")} // a page that needs no areas: a sheet that is a chart
			if titles != nil {
				one.Label = titles[n-1]
			}
			out = append(out, one)
			continue
		}
		edited, err := work.HandEdited(dir)
		if err != nil {
			return nil, nil, err
		}
		if edited {
			text, err := os.ReadFile(filepath.Join(dir, work.PageFile))
			if err != nil {
				return nil, nil, err
			}
			one := Piece{ID: editedID(fmt.Sprintf("p%d", n)), Page: n, Kind: "page", Label: "手で直したページの全体", Text: inFolder(strings.Trim(string(text), "\n"), n), Edited: true}
			out = append(out, one)
			continue
		}
		page, p, _, err := placePage(r, d, file, n, folder, func() (int, error) { return 0, nil })
		if err != nil {
			return nil, nil, err
		}
		for _, b := range p.blocks {
			one := Piece{ID: fmt.Sprintf("p%d-%s", n, b.key), Page: n, Kind: "in no area", Text: inFolder(b.markdown, n)}
			if strings.HasPrefix(b.key, "note") {
				one.Kind = "note"
			}
			for _, a := range p.areas {
				if strconv.Itoa(a.n) == b.key {
					one.Kind, one.Label = a.kind, a.label
					if a.reshape != "" {
						one.Shape = shapeAsked(page, n, a)
					}
				}
			}
			out = append(out, one)
		}
	}
	return out, titles, nil
}

// Listing is what listing the pieces made.
type Listing struct {
	Pieces, Pages int
	Path          string
}

// ListPieces writes WORK/blocks.md: every piece with its id, kind, label and first words.
func ListPieces(file string, folder work.Folder) (*Listing, error) {
	found, titles, err := pieces(file, folder)
	if err != nil {
		return nil, err
	}
	md, page, pages := []string{fmt.Sprintf("# %s のかたまり（%d 個）", filepath.Base(file), len(found)), ""}, 0, 0
	for _, b := range found {
		if b.Page != page {
			page, pages = b.Page, pages+1
			head := fmt.Sprintf("## ページ %d", page)
			if titles != nil {
				head += "（シートの名前: " + titles[page-1] + "）"
			}
			md = append(md, "", head)
		}
		lines := strings.Split(b.Text, "\n")
		first := lines[0]
		for _, ln := range lines {
			if pytext.Strip(ln) != "" && !strings.HasPrefix(ln, "![") {
				first = ln
				break
			}
		}
		md = append(md, fmt.Sprintf("- %s | %s | %d 行 | %s | 「%s」", b.ID, b.Kind, len(lines), b.Label, pytext.Cut(pytext.Spaced(first), 40)))
	}
	path := filepath.Join(string(folder), "blocks.md")
	return &Listing{len(found), pages, path}, os.WriteFile(path, []byte(strings.Join(md, "\n")+"\n"), 0o644)
}

// Arranged is what putting the pieces in the outline's order made: what WORK/arranged.json keeps.
type Arranged struct {
	Pieces, Placed     int
	Omitted            []string
	NotInTheOutline    []string
	HeadingsAdded      int
	HeadingsFromPieces int
	PiecesChanged      []string
	Problems           []string
	Moved              int
	Shaped             []string       // the pieces written in the shape kept for them
	ShapesNotUsed      []ShapeNotUsed // the shapes kept for a piece and not written; the piece is written as it was
}

var (
	headingMarks = regexp.MustCompile(`^#+ `)
	title        = regexp.MustCompile(`(?m)^# `)
	asCopied     = regexp.MustCompile(`(?m)^#+ |[ \t]+$`) // a line made a heading loses its marks and the two spaces that end a line
)

func shownValue(v any) string {
	switch x := v.(type) {
	case string:
		return pytext.Repr(x)
	case nil:
		return "None"
	}
	return pyjson.Dump(v)
}

func among(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// Arrange writes WORK/arranged.md, the pieces in the order and under the headings WORK/outline.json says, and
// WORK/arranged.json. Every piece is placed once or omitted; one neither placed nor omitted is written at the end.
// A heading is at most one level deeper than the one before it; a piece made a heading is a single line of text.
func Arrange(file string, folder work.Folder) (*Arranged, error) {
	found, _, err := pieces(file, folder)
	if err != nil {
		return nil, err
	}
	return arrangePieces(found, folder)
}

func arrangePieces(found []Piece, folder work.Folder) (*Arranged, error) {
	byID, shapes := map[string]Piece{}, map[string]*keptShape{}
	for _, b := range found {
		byID[b.ID] = b
		kept, err := shapeKept(folder, b)
		if err != nil {
			return nil, err
		}
		shapes[b.ID] = kept
	}
	data, err := os.ReadFile(filepath.Join(string(folder), "outline.json"))
	if err != nil {
		return nil, err
	}
	parsed, err := pyjson.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("outline.json: %w", err)
	}
	said, _ := parsed.(pyjson.Object)
	out := &Arranged{Pieces: len(found), Omitted: []string{}, NotInTheOutline: []string{}, PiecesChanged: []string{}, Problems: []string{}, Shaped: []string{}}
	entries, omit := withEditedPages(found, said.List("outline"), said.List("omit"))
	for _, v := range omit {
		if id, ok := v.(string); ok {
			if _, there := byID[id]; there {
				out.Omitted = append(out.Omitted, id)
			}
		}
	}
	var md, used []string
	level := 0
	// place returns a piece as it is written: in the shape kept for it, when that holds its texts as they are
	written := map[string]string{}
	place := func(b Piece, asHeading bool) string {
		text := b.Text
		switch kept := shapes[b.ID]; {
		case kept == nil:
		case kept.why != "":
			out.ShapesNotUsed = append(out.ShapesNotUsed, ShapeNotUsed{b.ID, kept.why})
		case asHeading:
			out.ShapesNotUsed = append(out.ShapesNotUsed, ShapeNotUsed{b.ID, "the outline makes the piece a heading"})
		default:
			text = kept.text
			out.Shaped = append(out.Shaped, b.ID)
		}
		written[b.ID] = text
		return text
	}
	problem := func(format string, a ...any) { out.Problems = append(out.Problems, fmt.Sprintf(format, a...)) }
	for k, v := range entries {
		e, _ := v.(pyjson.Object)
		_, isHeading := e.Get("heading")
		madeHeading := e.Lookup("as") == "heading"
		if madeHeading {
			out.HeadingsFromPieces++
		}
		deep, isLevel := e.Int("level")
		if isHeading || madeHeading {
			switch {
			case !isLevel || deep < 1 || deep > 6:
				problem("entry %d: a heading needs a level from 1 to 6", k+1)
				deep = max(level, 1)
			case deep > level+1:
				problem("entry %d: level %d follows level %d", k+1, deep, level)
			}
			level = deep
		}
		if isHeading {
			words, isText := e.Lookup("heading").(string)
			if !isText {
				words = shownValue(e.Lookup("heading"))
			}
			md = append(md, strings.Repeat("#", deep)+" "+pytext.Strip(words), "")
			out.HeadingsAdded++
			continue
		}
		id, _ := e.Lookup("block").(string)
		b, ok := byID[id]
		if !ok {
			problem("entry %d: no piece %s", k+1, shownValue(e.Lookup("block")))
			continue
		}
		if among(used, b.ID) || among(out.Omitted, b.ID) {
			problem("entry %d: %s is placed twice, or placed and omitted", k+1, b.ID)
			continue
		}
		used = append(used, b.ID)
		if b.Edited {
			switch {
			case madeHeading:
				b.Text = headedAt(b.Text, deep)
			case title.MatchString(b.Text):
				level = 1
			}
			md = append(md, "<!-- "+b.ID+" -->", place(b, false), "")
			continue
		}
		text := place(b, madeHeading)
		if !madeHeading && title.MatchString(b.Text) { // a title placed as it is
			level = 1
		}
		if madeHeading {
			var one []string // a title is a heading already; its level is the one said here
			for _, ln := range strings.Split(text, "\n") {
				if pytext.Strip(ln) != "" {
					one = append(one, headingMarks.ReplaceAllString(pytext.Strip(ln), ""))
				}
			}
			plain := len(one) == 1
			for _, mark := range []string{"|", "!", "<", ">", "[^"} {
				plain = plain && !strings.HasPrefix(one[0], mark)
			}
			if plain {
				text = strings.Repeat("#", deep) + " " + one[0]
			} else {
				problem("entry %d: %s is not one line of text; it is written as it is", k+1, b.ID)
			}
		}
		md = append(md, "<!-- "+b.ID+" -->", text, "")
	}
	var left, inOrder []string
	for _, b := range found {
		switch {
		case among(used, b.ID):
			inOrder = append(inOrder, b.ID)
		case !among(out.Omitted, b.ID):
			left = append(left, b.ID)
		}
	}
	if len(left) > 0 { // nothing goes missing by being forgotten
		md = append(md, "<!-- 並べ方に無かったもの -->", "")
		for _, id := range left {
			md = append(md, "<!-- "+id+" -->", place(byID[id], false), "")
		}
		out.NotInTheOutline = left
	}
	for _, id := range out.Omitted { // a shape that is kept and not written is said, wherever it is
		if shapes[id] != nil {
			out.ShapesNotUsed = append(out.ShapesNotUsed, ShapeNotUsed{id, "the outline omits the piece"})
		}
	}
	strays, err := shapesOfNoPiece(folder, byID)
	if err != nil {
		return nil, err
	}
	out.ShapesNotUsed = append(out.ShapesNotUsed, strays...)
	doc := strings.TrimRight(strings.Join(md, "\n"), "\n") + "\n"
	// the pieces are copied, not rewritten: each placed piece's lines are in the document as they were
	copied := asCopied.ReplaceAllString(doc, "")
	for _, id := range append(append([]string(nil), used...), left...) {
		if !strings.Contains(copied, asCopied.ReplaceAllString(written[id], "")) {
			out.PiecesChanged = append(out.PiecesChanged, id)
		}
	}
	for i, id := range used {
		if id != inOrder[i] {
			out.Moved++
		}
	}
	out.Placed = len(used)
	if err := os.WriteFile(filepath.Join(string(folder), "arranged.md"), []byte(doc), 0o644); err != nil {
		return nil, err
	}
	kept := pyjson.Object{{Key: "pieces", Value: out.Pieces}, {Key: "placed", Value: out.Placed},
		{Key: "omitted", Value: out.Omitted}, {Key: "not_in_the_outline", Value: out.NotInTheOutline}, {Key: "headings_added", Value: out.HeadingsAdded},
		{Key: "headings_from_pieces", Value: out.HeadingsFromPieces}, {Key: "pieces_changed", Value: out.PiecesChanged}, {Key: "problems", Value: out.Problems},
		{Key: "moved", Value: out.Moved}}
	if len(out.Shaped)+len(out.ShapesNotUsed) > 0 { // a work folder that keeps no shape has the file it always had
		notUsed := make([]any, len(out.ShapesNotUsed))
		for i, n := range out.ShapesNotUsed {
			notUsed[i] = pyjson.Object{{Key: "piece", Value: n.Piece}, {Key: "why", Value: n.Why}}
		}
		kept = append(kept, pyjson.Member{Key: "shaped", Value: out.Shaped}, pyjson.Member{Key: "shapes_not_used", Value: notUsed})
	}
	return out, work.WriteJSON(filepath.Join(string(folder), "arranged.json"), kept)
}
