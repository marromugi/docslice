package document

import (
	"regexp"
	"strings"
)

var (
	// From is a mark of where in the file a part comes from; read-from-picture is one whose words were read from a picture.
	From    = regexp.MustCompile(`<!--\s*(from|read-from-picture):\s*(.*?)\s*-->`)
	Comment = regexp.MustCompile(`(?s)<!--.*?-->`)
	// Said is a mark of words a person asked for in a comment: comment 2 of page 3 is "p3 comment 2".
	Said = regexp.MustCompile(`^p(\d+) comment (\d+)$`)
	// NodeID is the id of a box of a chart: a shape (p1s2) or a cell (p1B2).
	NodeID = regexp.MustCompile(`\bp\d+(?:s\d+|[A-Z]{1,3}\d+)\b`)

	onPage = regexp.MustCompile(`^p\d+`)
	noPage = regexp.MustCompile(`^(?:[A-Z]{1,3}\d+(?::[A-Z]{1,3}\d+)?|s\d+|comment \d+)$`)
)

// Split parts marks at their commas; one that names no page is on the page of the one before: "p7 O11, S9", "p3s39, s26",
// "p3s39, comment 2".
func Split(marks string) []string {
	var out []string
	page := ""
	for _, one := range strings.Split(marks, ",") {
		if one = strings.TrimSpace(one); one != "" {
			if p := onPage.FindString(one); p != "" {
				page = p
			} else if page != "" && noPage.MatchString(one) {
				if one[0] != 's' {
					one = " " + one
				}
				one = page + one
			}
			out = append(out, one)
		}
	}
	return out
}

// Sources is, for each line of a document, the marks that say where it comes from. A heading takes only a mark of
// its own or one right above it, and a chart's line the boxes it names; a chart that names none, as one read from a picture,
// comes from where it is said to.
func Sources(text string) [][]string {
	lines := strings.Split(text, "\n")
	out := make([][]string, len(lines))
	var now []string
	above, code, opened, named := -1, false, 0, false
	for i, l := range lines {
		var marks []string
		for _, m := range From.FindAllStringSubmatch(l, -1) {
			marks = append(marks, Split(m[2])...)
		}
		bare := strings.TrimSpace(Comment.ReplaceAllString(l, ""))
		switch {
		case Fence.MatchString(l):
			code = !code
			if code {
				opened, named = i, false
			} else if !named {
				for k := opened; k <= i; k++ {
					out[k] = now
				}
			}
		case code:
			out[i] = NodeID.FindAllString(l, -1)
			named = named || len(out[i]) > 0
		case len(marks) > 0 && bare == "":
			now, above = marks, i
		case len(marks) > 0:
			out[i] = marks
		case bare == "", strings.HasPrefix(bare, "#") && above != i-1:
		default:
			out[i] = now
		}
	}
	return out
}
