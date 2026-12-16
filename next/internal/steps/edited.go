package steps

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/marromugi/docslice/internal/pyjson"
)

// editedID is the id of the piece that is the whole of a page ("p3") changed by hand.
func editedID(page string) string { return page + "-page" }

// withEditedPages returns an outline's entries and omissions with each page changed by hand in the place of the pieces
// it had before: an outline written before the change names those. The page stands where the first of them stood, as a
// heading when that was one; the others go, with the headings put between two of them. The page is omitted when the
// outline placed none of its pieces and omitted one.
func withEditedPages(found []Piece, entries, omit []any) ([]any, []any) {
	edited := map[string]string{} // the id of the page's piece, by what its pieces' ids begin with
	for _, b := range found {
		if b.Edited {
			edited[fmt.Sprintf("p%d-", b.Page)] = b.ID
		}
	}
	pageOf := func(v any) string {
		id, _ := v.(string)
		at := strings.IndexByte(id, '-')
		return edited[id[:at+1]]
	}
	var out []any
	placed := map[string]bool{}
	last, held := "", []any(nil) // the page the last piece is of, and the headings since it
	for _, v := range entries {
		e, _ := v.(pyjson.Object)
		if _, isHeading := e.Get("heading"); isHeading {
			held = append(held, v)
			continue
		}
		page := pageOf(e.Lookup("block"))
		if page == "" || page != last {
			out = append(out, held...)
		}
		last, held = page, nil
		switch {
		case page == "":
			out = append(out, v)
		case !placed[page]:
			placed[page] = true
			out = append(out, e.Set("block", page))
		}
	}
	out = append(out, held...)
	var left []any
	for _, v := range omit {
		switch page := pageOf(v); {
		case page == "":
			left = append(left, v)
		case !placed[page]:
			placed[page] = true
			left = append(left, page)
		}
	}
	return out, left
}

var mdHeading = regexp.MustCompile(`^(#{1,6})([ \t].*)$`)

// headedAt returns Markdown with its headings moved together so that the shallowest is at level, none deeper than 6.
// A line in a code block is no heading.
func headedAt(text string, level int) string {
	lines := strings.Split(text, "\n")
	var at []int
	shallowest, fence := 7, ""
	for i, ln := range lines {
		t := strings.TrimSpace(ln)
		switch {
		case fence != "":
			if strings.HasPrefix(t, fence) && strings.Trim(t, fence[:1]) == "" {
				fence = ""
			}
		case strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~"):
			fence = t[:3]
		default:
			if m := mdHeading.FindStringSubmatch(ln); m != nil {
				at, shallowest = append(at, i), min(shallowest, len(m[1]))
			}
		}
	}
	for _, i := range at {
		m := mdHeading.FindStringSubmatch(lines[i])
		lines[i] = strings.Repeat("#", max(1, min(6, len(m[1])-shallowest+level))) + m[2]
	}
	return strings.Join(lines, "\n")
}
