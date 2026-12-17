// Command docslice gives an agent the materials of an office file, for the document it writes of it, and checks that
// document against the file.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/marromugi/docslice/internal/draw"
	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/pytext"
	"github.com/marromugi/docslice/internal/review"
)

const usage = `docslice pages FILE [-o WORK]       the pages, and what each holds; with -o, kept in WORK with their pictures
docslice inspect FILE PAGE [RANGE]  what the file records there
docslice screenshot FILE PAGE [RANGE] -o OUT.png [--ids] [--grid]   how it looks
docslice picture FILE PAGE [RANGE] -o DIR       the images pasted there, each as the file holds it
docslice html FILE PAGE [RANGE] [--table | --short | --md] [--boxed] [--bare] [--without s3,L1,B2:C4] [-o OUT]   the cells there as a table; without a form, as they look
docslice extract FILE PAGE [RANGE] [--filled SHEET] [-o OUT]        the lines there, with what the file leaves open; with it filled in, all that is known
docslice find FILE TEXT                         where a text is, in the whole file
docslice check FILE DOC.md [--pages 1-3] [--filled SHEET]           where the document and the file differ
docslice format DOC.md                          takes out the empty lines inside the document's tables, which cut them; check does it too
docslice render DOC.md -o DIR                   the document, or a part of one, and each of its Mermaid charts as a PNG
docslice join WORK                              the documents of the pages as one, WORK/document.md, notes numbered anew, with their pictures
docslice ask DOC.md LINES QUESTION [--option X]...   ask the person of lines 4 or 4-6 of the document, or of all of it (0)
docslice comments WORK [--wait]                 what the person said that has no answer yet; with --wait, once there is any
docslice answer DOC.md N done|kept|asked [TEXT]      what was done about comment N, for that person
docslice guide deciding|writing                 how to decide the form of a page, and how to write it
docslice rules                                  the user's standing rules: the nearest DOCSLICE.md
docslice doctor                                 which outside programs are here, and what can be drawn with them
With --hidden, pages, inspect, html, extract, find and check also tell what hidden rows, columns and formats hold.
RANGE is cells of a sheet (B2:H9), or squares of any other page, 12 across (B2:H5); see them with --grid.`

type said struct {
	places  []string
	flags   map[string]bool
	values  map[string]string
	options []string
	filled  []string
}

func parse(argv []string) said {
	s := said{flags: map[string]bool{}, values: map[string]string{}}
	for i := 0; i < len(argv); i++ {
		switch a := argv[i]; a {
		case "--ids", "--grid", "--short", "--table", "--md", "--bare", "--boxed", "--wait", "--hidden":
			s.flags[a] = true
		case "-o", "--pages", "--filled", "--option", "--without":
			if i++; i >= len(argv) {
				fail(fmt.Errorf("%s needs a value", a))
			}
			if a == "--option" {
				s.options = append(s.options, argv[i])
			}
			if a == "--filled" {
				s.filled = append(s.filled, argv[i])
			}
			s.values[a] = argv[i]
		default:
			if a == "--help" {
				fmt.Println(usage)
				os.Exit(0)
			}
			if strings.HasPrefix(a, "--") {
				fail(fmt.Errorf("unknown option %s\n%s", a, usage))
			}
			s.places = append(s.places, a)
		}
	}
	return s
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "docslice:", err)
	os.Exit(1)
}

func must[T any](v T, err error) T {
	if err != nil {
		fail(err)
	}
	return v
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println(usage)
		return
	}
	pytext.Emphasis = true
	s := parse(os.Args[2:])
	withHidden = s.flags["--hidden"]
	if os.Getenv(imageSaid) != "" && os.Args[1] != "rules" && os.Args[1] != "guide" {
		os.Exit(inContainer(os.Args[1], os.Args[1:], s))
	}
	need := func(n int) {
		if len(s.places) < n {
			fail(fmt.Errorf("too few arguments\n%s", usage))
		}
	}
	switch os.Args[1] {
	case "pages":
		need(1)
		r := must(openFile(s.places[0]))
		hidden := map[int]bool{}
		for _, n := range must(r.Hidden()) {
			hidden[n] = true
		}
		var pages []*model.Page
		for n := 1; n <= must(r.Count()); n++ {
			pages = append(pages, must(r.Page(n)))
			fmt.Println(outline(pages[n-1], hidden[n]))
		}
		if work := s.values["-o"]; work != "" {
			if err := openWork(review.Work(work), s.places[0], pages, hidden); err != nil {
				fail(err)
			}
			said, n, err := review.Work(work).Unanswered()
			if err != nil {
				fail(err)
			}
			if n > 0 {
				fmt.Printf("\nこの WORK の文書には、人が送って、まだ返事をしていないコメントがある。\n%s", said)
			}
		}
	case "inspect":
		need(2)
		v := open(s.places[0], s.places[1], s.places[2:])
		fmt.Print(v.inspect())
	case "screenshot":
		need(2)
		v := open(s.places[0], s.places[1], nil)
		if len(s.places) > 2 && !v.holding(s.places[2]) {
			if err := v.narrow(s.places[2]); err != nil {
				fail(err)
			}
		}
		if s.values["-o"] == "" {
			fail(fmt.Errorf("screenshot needs -o OUT.png"))
		}
		d := must(draw.New("", s.places[0]))
		pic := must(d.Picture(s.places[0], v.page.Number))
		if err := v.screenshot(pic, s.flags["--ids"], s.flags["--grid"]).Save(s.values["-o"]); err != nil {
			fail(err)
		}
		if err := fit(s.values["-o"]); err != nil {
			fail(err)
		}
		fmt.Println(s.values["-o"])
	case "picture":
		need(2)
		v := open(s.places[0], s.places[1], s.places[2:])
		if s.values["-o"] == "" {
			fail(fmt.Errorf("picture needs -o DIR"))
		}
		lines, err := v.pictures(s.places[0], s.values["-o"], cutOut(v, s.places[0]))
		if err != nil {
			fail(err)
		}
		if len(lines) == 0 {
			fail(fmt.Errorf("この範囲に、貼られた画像が無い"))
		}
		fmt.Println(strings.Join(lines, "\n"))
	case "html":
		need(2)
		v := open(s.places[0], s.places[1], s.places[2:])
		if (s.flags["--table"] || s.flags["--short"] || s.flags["--boxed"] || s.flags["--md"]) && v.page.Cells == nil && len(v.grids()) == 0 {
			fail(fmt.Errorf("この範囲に表が無い"))
		}
		v.boxed = s.flags["--boxed"]
		if err := v.leave(s.values["--without"]); err != nil {
			fail(err)
		}
		said := ""
		switch {
		case s.flags["--md"]:
			said = v.markdown()
		case s.flags["--table"], s.flags["--short"], s.flags["--boxed"]:
			said = v.inDocument(shape{whole: !s.flags["--short"], bare: s.flags["--bare"]})
		default:
			said = v.formPage()
			if l := v.undrawn(); l != "" {
				fmt.Fprintln(os.Stderr, l)
			}
			if out := s.values["-o"]; out != "" && v.holdsImages() {
				if _, err := v.pictures(s.places[0], filepath.Join(filepath.Dir(out), "images"), cutOut(v, s.places[0])); err != nil {
					fail(err)
				}
			}
		}
		if out := s.values["-o"]; out != "" {
			if err := os.WriteFile(out, []byte(said), 0o644); err != nil {
				fail(err)
			}
			fmt.Println(out)
		} else {
			fmt.Print(said)
		}
	case "extract":
		need(2)
		relate(open(s.places[0], s.places[1], s.places[2:]), s.values["--filled"], s.values["-o"])
	case "find":
		need(2)
		r := must(openFile(s.places[0]))
		for n := 1; n <= must(r.Count()); n++ {
			find(must(r.Page(n)), s.places[1])
		}
	case "check":
		need(2)
		check(s.places[0], s.places[1], s.values["--pages"], s.filled)
	case "format":
		need(1)
		format(s.places[0])
	case "render":
		need(1)
		render(s.places[0], s.values["-o"])
	case "join":
		need(1)
		out, err := joinPages(review.Work(s.places[0]))
		if err != nil {
			fail(err)
		}
		fmt.Println(out)
	case "ask":
		need(3)
		n, err := review.Ask(s.places[0], s.places[1], strings.Join(s.places[2:], " "), s.options)
		if err != nil {
			fail(err)
		}
		fmt.Printf("質問 %d\n", n)
	case "comments":
		need(1)
		said, n, err := review.Work(s.places[0]).Unanswered()
		for s.flags["--wait"] && err == nil && n == 0 {
			time.Sleep(time.Second)
			said, n, err = review.Work(s.places[0]).Unanswered()
		}
		fmt.Print(must(said, err))
	case "answer":
		need(3)
		if err := review.Answer(s.places[0], s.places[1], s.places[2], strings.Join(s.places[3:], " ")); err != nil {
			fail(err)
		}
	case "rules":
		path, text, err := rulesAt(".")
		switch {
		case err != nil:
			fail(err)
		case path == "":
			fmt.Println("no rules")
		default:
			fmt.Printf("rules %s\n%s\n", path, text)
		}
	case "guide":
		need(1)
		fmt.Print(must(guide(s.places[0])))
	case "doctor":
		if err := sayDoctor(); err == (missing{}) {
			os.Exit(1)
		} else if err != nil {
			fail(err)
		}
	case "--help", "-h", "help":
		fmt.Println(usage)
	default:
		fail(fmt.Errorf("unknown command %s\n%s", os.Args[1], usage))
	}
}

// cutOut cuts a box out of the drawn page.
func cutOut(v *view, file string) func(box model.Box, to string) error {
	return func(box model.Box, to string) error {
		d := must(draw.New("", file))
		w := *v
		w.box = &box
		return w.screenshot(must(d.Picture(file, v.page.Number)), false, false).Save(to)
	}
}

func open(file, number string, where []string) *view {
	n, err := strconv.Atoi(strings.TrimPrefix(number, "p"))
	if err != nil {
		fail(fmt.Errorf("page %s is not a number", number))
	}
	r := must(openFile(file))
	defer r.Close()
	v := newView(must(r.Page(n)))
	if len(where) > 0 {
		if err := v.narrow(where[0]); err != nil {
			fail(err)
		}
	}
	return v
}

// openWork keeps the file's pages in a work folder, then draws each.
func openWork(w review.Work, file string, pages []*model.Page, hidden map[int]bool) error {
	var kept []review.Page
	for _, p := range pages {
		one := review.Page{N: p.Number, Name: p.Name, Hidden: hidden[p.Number], Width: p.Width, Height: p.Height}
		for _, s := range newView(p).shapes {
			box := s.Box
			if s.Turned != nil {
				box = *s.Turned
			}
			one.Shapes = append(one.Shapes, box)
		}
		if c := p.Cells; c != nil {
			one.Xs, one.Ys = c.Xs, c.Ys
			for _, cell := range c.InMerges() {
				if whole := c.Extent(cell); whole.First() == cell {
					one.Merged = append(one.Merged, whole)
				}
			}
		}
		kept = append(kept, one)
		if err := os.MkdirAll(w.Dir(p.Number), 0o755); err != nil {
			return err
		}
	}
	if err := w.Keep(kept); err != nil {
		return err
	}
	d, err := draw.New("", file)
	if err != nil {
		return err
	}
	for _, p := range pages {
		pic, err := d.Picture(file, p.Number)
		if err != nil {
			return fmt.Errorf("page %d: %w", p.Number, err)
		}
		if err := pic.Save(w.Picture(p.Number)); err != nil {
			return err
		}
	}
	return nil
}
