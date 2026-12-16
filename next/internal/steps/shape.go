package steps

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/place"
	"github.com/marromugi/docslice/internal/pytext"
	"github.com/marromugi/docslice/internal/shape"
	"github.com/marromugi/docslice/internal/work"
)

// Shape is what is asked of a piece whose area keeps a comment on how it reads: its texts written in another form,
// after the document is made. The form is WORK/pN/shape_K.md, written by an agent; shape.Write says what one holds.
type Shape struct {
	Asked   string       // the comment, as areas.json keeps it
	Texts   []place.Text // every text of the area
	Box     model.Box    // what the area covers
	Picture string       // the line that places the area's picture; "" when it is shown as none
	Not     string       // why the piece is not shaped; "" when it can be
}

// ShapeNotUsed is a shape kept for a piece and not written, and why.
type ShapeNotUsed struct{ Piece, Why string }

const shapedMark = "<!-- 整えたもの（文字はファイルのまま） -->"

// shapeAsked returns what the comment of a slide's area asks for.
func shapeAsked(page *model.Page, number int, a area) *Shape {
	s := &Shape{Asked: a.reshape, Texts: a.texts}
	if a.box != nil {
		s.Box = *a.box
	}
	if a.picture != "" {
		s.Picture = inFolder(a.picture, number)
	}
	holds := false
	for _, t := range a.texts {
		holds = holds || pytext.Strip(t.Text) != ""
	}
	switch {
	case page.Document:
		s.Not = "it is on a document's page; only a slide's areas are shaped"
	case a.flow != nil:
		s.Not = "it is a flow"
	case !holds:
		s.Not = "it holds no text"
	}
	return s
}

// shapeFile is where a piece's shape is kept: beside its page's areas.json, under the area's number.
func shapeFile(folder work.Folder, b Piece) string {
	_, key, _ := strings.Cut(b.ID, "-")
	return filepath.Join(folder.Page(b.Page), "shape_"+key+".md")
}

// keptShape is the shape kept for a piece: the piece as it is written in it, or why it is not used.
type keptShape struct{ text, why string }

// shapeKept reads the shape kept for a piece; nil when none is.
func shapeKept(folder work.Folder, b Piece) (*keptShape, error) {
	data, err := os.ReadFile(shapeFile(folder, b))
	if errors.Is(err, os.ErrNotExist) || err == nil && pytext.Strip(string(data)) == "" {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	switch {
	case b.Shape == nil:
		return &keptShape{why: "areas.json keeps no comment (reshape) for a slide's area of this number"}, nil
	case b.Shape.Not != "":
		return &keptShape{why: b.Shape.Not}, nil
	}
	texts := make([]string, len(b.Shape.Texts))
	for i, t := range b.Shape.Texts {
		texts[i] = t.Text
	}
	written, err := shape.Write(string(data), texts)
	var not shape.NotKept
	if errors.As(err, &not) {
		return &keptShape{why: not.Why}, nil
	}
	if err != nil {
		return nil, err
	}
	md := []string{shapedMark, written}
	if b.Shape.Picture != "" {
		md = []string{b.Shape.Picture, "", shapedMark, written}
	}
	return &keptShape{text: strings.Join(md, "\n")}, nil
}

var shapeFileName = regexp.MustCompile(`^shape_(.+)\.md$`)

// shapesOfNoPiece returns the shapes kept in the pages' folders for pieces the document does not have, as an area
// whose number changed leaves them.
func shapesOfNoPiece(folder work.Folder, pieces map[string]Piece) ([]ShapeNotUsed, error) {
	pages, err := os.ReadDir(string(folder))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []ShapeNotUsed
	for _, page := range pages {
		if !page.IsDir() || !strings.HasPrefix(page.Name(), "p") {
			continue
		}
		files, err := os.ReadDir(filepath.Join(string(folder), page.Name()))
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			m := shapeFileName.FindStringSubmatch(f.Name())
			if m == nil {
				continue
			}
			id := page.Name() + "-" + m[1]
			if _, there := pieces[id]; there {
				continue
			}
			data, err := os.ReadFile(filepath.Join(string(folder), page.Name(), f.Name()))
			if err != nil {
				return nil, err
			}
			if pytext.Strip(string(data)) == "" {
				continue
			}
			why := "the document has no piece " + id
			if _, edited := pieces[editedID(page.Name())]; edited {
				why = page.Name() + "'s page.md was changed by hand, and is written as it is"
			}
			out = append(out, ShapeNotUsed{id, why})
		}
	}
	return out, nil
}

// ShapeListing is what listing the pieces to shape made.
type ShapeListing struct {
	Pieces    int // the pieces to shape
	NotShaped int // the pieces whose comment is kept and that are not shaped
	Path      string
}

// where says where a text starts in its area: in hundredths from the area's left and top, or by its cell.
func where(t place.Text, in model.Box) string {
	switch {
	case t.Row > 0:
		return fmt.Sprintf("表の %d 行 %d 列", t.Row, t.Col)
	case in.W > 0 && in.H > 0:
		return fmt.Sprintf("左から %.0f%% 上から %.0f%%", (t.Box.X-in.X)/in.W*100, (t.Box.Y-in.Y)/in.H*100)
	}
	return "位置は分からない"
}

// ListShapes writes WORK/shapes.md: each piece whose area keeps a comment, with what whoever shapes it reads: the
// comment, the pictures, the file to write, every text of the area as it is with where it starts, and the piece as
// it is written now.
func ListShapes(file string, folder work.Folder) (*ShapeListing, error) {
	found, _, err := pieces(file, folder)
	if err != nil {
		return nil, err
	}
	return listShapes(found, file, folder)
}

func listShapes(found []Piece, file string, folder work.Folder) (*ShapeListing, error) {
	out := &ShapeListing{Path: filepath.Join(string(folder), "shapes.md")}
	var md, not []string
	for _, b := range found {
		s := b.Shape
		if s == nil {
			continue
		}
		asked := pytext.Spaced(pytext.Strip(s.Asked))
		if s.Not != "" {
			out.NotShaped++
			not = append(not, fmt.Sprintf("- %s | %s | %s | コメント: %s | 整えない理由: %s", b.ID, b.Kind, b.Label, asked, s.Not))
			continue
		}
		out.Pieces++
		page := fmt.Sprintf("p%d", b.Page)
		md = append(md, fmt.Sprintf("## %s | %s | %s", b.ID, b.Kind, b.Label), "", "コメント: "+asked, "")
		if s.Picture != "" {
			md = append(md, "領域の絵: "+s.Picture[strings.LastIndex(s.Picture, "(")+1:len(s.Picture)-1])
		}
		md = append(md, "ページの絵: "+page+"/"+work.PagePicture, "領域の箱と番号の入ったページの絵: "+page+"/"+work.AreasPicture,
			"整形を書くファイル: "+page+"/"+filepath.Base(shapeFile(folder, b)), "",
			"文字（1 行が 1 つ。〔〕の中は領域の中で始まる位置で、文字ではない。`<br>` は文字の中の改行）:", "")
		for _, t := range s.Texts {
			if text := pytext.Strip(t.Text); text != "" {
				md = append(md, "- 〔"+where(t, s.Box)+"〕 "+strings.ReplaceAll(text, "\n", "<br>"))
			}
		}
		md = append(md, "", "今の書かれ方:", "")
		for _, ln := range strings.Split(b.Text, "\n") {
			md = append(md, strings.TrimRight("    "+ln, " "))
		}
		md = append(md, "")
	}
	head := []string{fmt.Sprintf("# %s の整える領域（%d 個）", filepath.Base(file), out.Pieces), ""}
	if len(not) > 0 {
		md = append(append(md, "コメントがあり、整えない領域:", ""), append(not, "")...)
	}
	return out, os.WriteFile(out.Path, []byte(strings.Join(append(head, md...), "\n")), 0o644)
}

// CheckShape says why the shape kept for a piece is not used: "" when it holds the piece's texts as they are.
func CheckShape(file string, folder work.Folder, id string) (string, error) {
	found, _, err := pieces(file, folder)
	if err != nil {
		return "", err
	}
	return checkShape(found, folder, id)
}

func checkShape(found []Piece, folder work.Folder, id string) (string, error) {
	for _, b := range found {
		if b.ID != id {
			continue
		}
		kept, err := shapeKept(folder, b)
		switch {
		case err != nil:
			return "", err
		case kept == nil:
			return "no shape is written at " + shapeFile(folder, b), nil
		}
		return kept.why, nil
	}
	return "", refuse("no piece %s", id)
}
