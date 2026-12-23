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

type said struct {
	places    []string
	flags     map[string]bool
	values    map[string]string
	options   []string
	filled    []string
	unknown   []string
	also      []string // read besides what the line names
	valueless string   // an option that came last, with no value
}

func parse(argv []string) said {
	s := said{flags: map[string]bool{}, values: map[string]string{}}
	for i := 0; i < len(argv); i++ {
		switch a := argv[i]; a {
		case "-h":
			s.flags["--help"] = true
		case "--ids", "--grid", "--short", "--table", "--md", "--bare", "--boxed", "--wait", "--hidden", "--pictures", "--source":
			s.flags[a] = true
		case "-o", "--pages", "--filled", "--option", "--without":
			if i++; i >= len(argv) {
				s.valueless = a
				break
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
				s.flags[a] = true
				continue
			}
			if strings.HasPrefix(a, "--") {
				s.unknown = append(s.unknown, a)
				continue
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
		fmt.Println(usage())
		return
	}
	pytext.Emphasis = true
	s := parse(os.Args[2:])
	c, known := commandNamed(os.Args[1])
	if err := complete(os.Args[1], &s); err != nil {
		fail(err)
	}
	switch {
	case known && s.flags["--help"]:
		fmt.Println(c.help())
		return
	case known && s.valueless != "":
		fail(c.lacking("a value after " + s.valueless))
	case known && len(s.unknown) > 0:
		fail(fmt.Errorf("%s takes no %s\n%s", c.name, s.unknown[0], c.help()))
	case known && len(s.places) < len(c.places):
		// Which one was left out cannot be told from their number.
		fail(c.lacking(fmt.Sprintf("%s; it was given %d of %d", strings.Join(c.places, " "), len(s.places), len(c.places))))
	}
	withHidden = s.flags["--hidden"]
	if os.Args[1] != "rules" && os.Args[1] != "guide" {
		if in := must(containerSaid()); in.image != "" {
			os.Exit(inContainer(in, os.Args[1], os.Args[1:], s))
		}
	}
	switch os.Args[1] {
	case "pages":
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
		v := open(s.places[0], s.places[1], s.places[2:])
		fmt.Print(v.inspect())
	case "screenshot":
		v := open(s.places[0], s.places[1], nil)
		if len(s.places) > 2 && !v.holding(s.places[2]) {
			if err := v.narrow(s.places[2]); err != nil {
				fail(err)
			}
		}
		if s.values["-o"] == "" {
			fail(c.lacking("-o OUT.png"))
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
		v := open(s.places[0], s.places[1], s.places[2:])
		if s.values["-o"] == "" {
			fail(c.lacking("-o DIR"))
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
		relate(open(s.places[0], s.places[1], s.places[2:]), s.values["--filled"], s.values["-o"])
	case "find":
		r := must(openFile(s.places[0]))
		for n := 1; n <= must(r.Count()); n++ {
			find(must(r.Page(n)), s.places[1])
		}
	case "check":
		if len(s.places) < 2 { // DOC.md alone, and no work folder to tell the file
			if len(s.places) == 1 && !isDocument(s.places[0]) {
				fail(c.lacking("DOC.md"))
			}
			fail(c.lacking("FILE: DOC.md is in no WORK folder that records it"))
		}
		if _, err := strconv.Atoi(strings.TrimPrefix(s.places[1], "p")); err == nil {
			fail(c.lacking("DOC.md, not the page " + s.places[1] + "; a page goes after --pages"))
		}
		check(s.places[0], s.places[1], s.values["--pages"], s.filled)
	case "compare":
		compareFiles(s.places[0], s.places[1])
	case "format":
		format(s.places[0])
	case "render":
		render(s.places[0], s.values["-o"])
	case "join":
		out, err := joinPages(review.Work(s.places[0]))
		if err != nil {
			fail(err)
		}
		fmt.Println(out)
	case "pack":
		if s.values["-o"] == "" {
			fail(c.lacking("-o OUT.zip, or -o OUT for a folder"))
		}
		if err := pack(review.Work(s.places[0]), s.values["-o"], s.flags["--pictures"], s.flags["--source"], time.Now()); err != nil {
			fail(err)
		}
		fmt.Println(s.values["-o"])
		unwritten, err := unwrittenPages(review.Work(s.places[0]))
		if err != nil {
			fail(err)
		}
		for _, page := range unwritten {
			fmt.Println(page)
		}
	case "leave":
		n, err := strconv.Atoi(s.places[1])
		if err != nil {
			fail(c.lacking("PAGE as a number, not " + s.places[1]))
		}
		if err := review.Work(s.places[0]).Leave(n); err != nil {
			fail(err)
		}
	case "ask":
		n, err := review.Ask(s.places[0], s.places[1], strings.Join(s.places[2:], " "), s.options)
		if err != nil {
			fail(err)
		}
		fmt.Printf("質問 %d\n", n)
	case "comments":
		said, n, err := review.Work(s.places[0]).Unanswered()
		for s.flags["--wait"] && err == nil && n == 0 {
			time.Sleep(time.Second)
			said, n, err = review.Work(s.places[0]).Unanswered()
		}
		fmt.Print(must(said, err))
	case "answer":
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
		fmt.Print(must(guide(s.places[0])))
	case "doctor":
		if err := sayDoctor(); err == (missing{}) {
			os.Exit(1)
		} else if err != nil {
			fail(err)
		}
	case "--help", "-h", "help":
		fmt.Println(usage())
	default:
		fail(fmt.Errorf("unknown command %s\n%s", os.Args[1], usage()))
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
		fail(fmt.Errorf("page %s is not a number; the order is FILE PAGE [RANGE]", number))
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
	source, err := filepath.Abs(file)
	if err != nil {
		return err
	}
	if err := w.KeepSource(source); err != nil {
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
