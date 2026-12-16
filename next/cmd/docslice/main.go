// Command docslice turns an office file into Markdown and structure data for an agent. It reads the arguments,
// has a step do the work, and prints what the step returns.
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/marromugi/docslice/internal/draw"
	"github.com/marromugi/docslice/internal/events"
	"github.com/marromugi/docslice/internal/kinds"
	"github.com/marromugi/docslice/internal/pyjson"
	"github.com/marromugi/docslice/internal/steps"
	"github.com/marromugi/docslice/internal/work"
)

// command is a command's arguments: the names of the ones given by place, and the options it takes with a value.
type command struct {
	places  []string
	options []string
	maybe   int // how many of the last places may be left out
	run     func(a args) error
}

var commands = map[string]command{
	"pages":    {[]string{"file"}, nil, 0, pages},
	"grid":     {[]string{"file", "work"}, []string{"hidden", "pages", "cols"}, 0, grid},
	"document": {[]string{"file", "work"}, []string{"hidden"}, 0, document},
	"arrange":  {[]string{"what", "file", "work"}, nil, 0, arrange},
	"shape":    {[]string{"what", "file", "work", "piece"}, nil, 1, shape},
	"answer":   {[]string{"file", "work", "page", "doubt", "choice"}, []string{"from", "area", "kind"}, 3, answer},
	"rules":    {nil, nil, 0, rules},
	"doctor":   {nil, nil, 0, doctor},
	"build":    {[]string{"file", "work"}, append([]string{"hidden", "pages", "edited"}, kindNames()...), 0, build},
	"words":    {[]string{"file", "work"}, []string{"from"}, 0, words},
	"check":    {[]string{"file", "work", "page"}, []string{"followed"}, 0, check},
	"crop":     {[]string{"file", "work", "page", "what"}, []string{"cols"}, 0, crop},
	"look":     {[]string{"file", "page", "what"}, []string{"cols"}, 0, look},
	"find":     {[]string{"file", "page", "what"}, []string{"cols"}, 0, look},
}

// args is what a command line said: the command, and each argument by its name.
type args struct {
	command string
	said    map[string]string
	log     *events.Log // nil for a command whose runs are not recorded
}

// usage is a command line that cannot be read.
type usage struct{ why string }

func (u usage) Error() string { return u.why }

func (a args) number(name string, def int) (int, error) {
	v, ok := a.said[name]
	if !ok {
		return def, nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return 0, usage{fmt.Sprintf("argument %s: invalid int value: '%s'", name, v)}
	}
	return n, nil
}

func parse(argv []string) (args, error) {
	a := args{said: map[string]string{}}
	var cmd command
	places := 0
	option := func(name string, allowed []string) bool {
		for _, o := range allowed {
			if o == name {
				return true
			}
		}
		return false
	}
	for i := 0; i < len(argv); i++ {
		arg := argv[i]
		if strings.HasPrefix(arg, "--") && len(arg) > 2 {
			name, value, given := strings.Cut(arg[2:], "=")
			if !(name == "draw" && a.command == "") && !option(name, cmd.options) {
				return a, usage{"unrecognized arguments: " + arg}
			}
			if !given {
				if i++; i >= len(argv) {
					return a, usage{"argument --" + name + ": expected one argument"}
				}
				value = argv[i]
			}
			a.said[name] = value
			continue
		}
		if a.command == "" {
			var ok bool
			if cmd, ok = commands[arg]; !ok {
				return a, usage{"argument command: invalid choice: '" + arg + "'"}
			}
			a.command = arg
			continue
		}
		if places >= len(cmd.places) {
			return a, usage{"unrecognized arguments: " + arg}
		}
		a.said[cmd.places[places]] = arg
		places++
	}
	if a.command == "" {
		return a, usage{"the following arguments are required: command"}
	}
	if places < len(cmd.places)-cmd.maybe {
		return a, usage{"the following arguments are required: " + strings.Join(cmd.places[places:], ", ")}
	}
	if d, ok := a.said["draw"]; ok && !option(d, draw.Names) {
		return a, usage{"argument --draw: invalid choice: '" + d + "'"}
	}
	if h, ok := a.said["hidden"]; ok && h != work.HiddenInclude && h != work.HiddenSkip {
		return a, usage{"argument --hidden: invalid choice: '" + h + "'"}
	}
	if e, ok := a.said["edited"]; ok && e != steps.EditedOverwrite {
		return a, usage{"argument --edited: invalid choice: '" + e + "'"}
	}
	return a, nil
}

func pages(a args) error {
	count, hidden, err := steps.Pages(a.said["file"], a.said["draw"])
	if err != nil {
		return err
	}
	fmt.Println(count)
	for _, h := range hidden {
		fmt.Printf("hidden p%d %s\n", h.Number, h.Name)
	}
	return nil
}

func grid(a args) error {
	cols, err := a.number("cols", 12)
	if err != nil {
		return err
	}
	ask := steps.GridAsk{File: a.said["file"], Work: work.Folder(a.said["work"]), Pages: a.said["pages"], Cols: cols, Hidden: a.said["hidden"], Draw: a.said["draw"]}
	chosen := func(c steps.Chosen) {
		leftOut(c)
		a.log.Write(events.Start, startedOn(c))
	}
	err = steps.Grid(ask, chosen, func(p steps.GridPage) {
		fmt.Println(gridLine(p))
		a.log.Write(events.Page, gridPageOf(p))
	})
	if err != nil {
		return err
	}
	a.log.Write(events.Done, nil)
	return nil
}

// gridLine is the line grid prints for a page it made.
func gridLine(p steps.GridPage) string {
	switch {
	case p.ChartOnly:
		return fmt.Sprintf("p%d a chart and nothing else", p.Number)
	case p.Sheet:
		hidden := ""
		if p.Hidden {
			hidden = "(hidden)"
		}
		if p.NotDrawn != "" {
			name := p.Name
			if p.Hidden {
				name += " " + hidden
			}
			return fmt.Sprintf("p%d not drawn | %s | %s", p.Number, name, p.NotDrawn)
		}
		return fmt.Sprintf("p%d %s | %s %s", p.Number, strings.Join(p.Files, " "), p.Name, hidden)
	}
	return fmt.Sprintf("p%d %s", p.Number, strings.Join(p.Files, " "))
}

func kindNames() []string {
	names := make([]string, len(kinds.All))
	for i, k := range kinds.All {
		names[i] = k.Key
	}
	return names
}

// leftOut says which hidden sheets a command leaves out.
func leftOut(c steps.Chosen) {
	if len(c.LeftOut) > 0 {
		names := make([]string, len(c.LeftOut))
		for i, n := range c.LeftOut {
			names[i] = "p" + strconv.Itoa(n)
		}
		fmt.Println("hidden sheets left out:", strings.Join(names, " "))
	}
}

// orZero writes words joined by spaces, and 0 for none.
func orZero(words []string) string {
	if len(words) == 0 {
		return "0"
	}
	return strings.Join(words, " ")
}

func build(a args) error {
	ask := steps.BuildAsk{File: a.said["file"], Work: work.Folder(a.said["work"]), Pages: a.said["pages"], Hidden: a.said["hidden"], Draw: a.said["draw"], Edited: a.said["edited"]}
	for _, kind := range kindNames() {
		if words, ok := a.said[kind]; ok {
			ask.Forms = append(ask.Forms, work.Form{Kind: kind, Parts: []string{words}})
		}
	}
	chosen := func(c steps.Chosen) {
		leftOut(c)
		a.log.Write(events.Start, startedOn(c))
	}
	err := steps.Build(ask, chosen, func(p steps.BuiltPage) {
		switch {
		case p.ChartOnly && p.ChartDrawn:
			fmt.Printf("p%d a chart and nothing else \n", p.Number)
		case p.ChartOnly:
			fmt.Printf("p%d a chart and nothing else (not drawn)\n", p.Number)
		case p.NoAreas:
			fmt.Printf("p%d no areas.json\n", p.Number)
		default:
			fmt.Printf("p%d areas %d doubts %s\n", p.Number, p.Report.Areas, orZero(p.Report.DoubtIDs()))
		}
		a.log.Write(events.Page, builtPageOf(p))
	})
	if err != nil {
		return err
	}
	a.log.Write(events.Done, nil)
	return nil
}

// said prints what joining the built pages made.
func said(d *steps.Document) {
	line := fmt.Sprintf("pages %d | not built %d", d.Pages, len(d.NotBuilt))
	if len(d.LeftOut) > 0 {
		line += fmt.Sprintf(" | hidden sheets left out %d", len(d.LeftOut))
	}
	line += fmt.Sprintf(" | doubts %d on %d pages", d.Doubts, d.DoubtPages)
	if d.Flows > 0 {
		line += fmt.Sprintf(" | flows %d", d.Flows)
	}
	fmt.Println(line)
	counts := make([]string, len(d.Text))
	for i, c := range d.Text {
		counts[i] = strings.ReplaceAll(c.What, "_", " ") + " " + strconv.Itoa(c.N)
	}
	fmt.Println("text " + strings.Join(counts, " | "))
	if len(d.WordsLeft) > 0 {
		left := make([]string, len(d.WordsLeft))
		for i, w := range d.WordsLeft {
			left[i] = fmt.Sprintf("p%d up to %d", w.Page, w.Last)
		}
		fmt.Println("words not followed yet: " + strings.Join(left, ", "))
	}
}

func document(a args) error {
	a.log.Write(events.Start, nil)
	d, err := steps.MakeDocument(a.said["file"], work.Folder(a.said["work"]), a.said["hidden"], a.said["draw"])
	if err != nil {
		return err
	}
	said(d)
	a.log.Write(events.Done, documentOf(d))
	return nil
}

func arrange(a args) error {
	folder := work.Folder(a.said["work"])
	switch a.said["what"] {
	case "list":
		a.log.Write(events.Start, nil)
		l, err := steps.ListPieces(a.said["file"], folder)
		if err != nil {
			return err
		}
		fmt.Printf("pieces %d on %d pages -> %s\n", l.Pieces, l.Pages, l.Path)
		a.log.Write(events.Done, listingOf(l))
	case "apply":
		a.log.Write(events.Start, nil)
		r, err := steps.Arrange(a.said["file"], folder)
		if err != nil {
			return err
		}
		fmt.Printf("pieces %d | placed %d | omitted %d | not in the outline %d | headings added %d | headings from pieces %d | pieces changed %d | problems %d | moved %d\n",
			r.Pieces, r.Placed, len(r.Omitted), len(r.NotInTheOutline), r.HeadingsAdded, r.HeadingsFromPieces, len(r.PiecesChanged), len(r.Problems), r.Moved)
		for i, p := range r.Problems {
			if i < 20 {
				fmt.Println("  " + p)
			}
		}
		if len(r.Shaped)+len(r.ShapesNotUsed) > 0 {
			fmt.Printf("shaped %d | shapes not used %d\n", len(r.Shaped), len(r.ShapesNotUsed))
			for _, n := range r.ShapesNotUsed {
				fmt.Printf("  the shape of %s is not used: %s\n", n.Piece, n.Why)
			}
		}
		a.log.Write(events.Done, arrangedOf(r))
	default:
		return usage{"argument what: invalid choice: '" + a.said["what"] + "' (choose from 'list', 'apply')"}
	}
	return nil
}

// shape lists the pieces whose areas keep a comment on how they read, or checks the shape written for one.
func shape(a args) error {
	folder, piece := work.Folder(a.said["work"]), a.said["piece"]
	switch a.said["what"] {
	case "list":
		if piece != "" {
			return usage{"unrecognized arguments: " + piece}
		}
		l, err := steps.ListShapes(a.said["file"], folder)
		if err != nil {
			return err
		}
		fmt.Printf("pieces to shape %d | with a comment and not shaped %d -> %s\n", l.Pieces, l.NotShaped, l.Path)
	case "check":
		if piece == "" {
			return usage{"the following arguments are required: piece"}
		}
		why, err := steps.CheckShape(a.said["file"], folder, piece)
		if err != nil {
			return err
		}
		if why != "" {
			fmt.Printf("%s: the shape is not used: %s\n", piece, why)
			return nil
		}
		fmt.Printf("%s: the shape holds every text of the piece once, as it is\n", piece)
	default:
		return usage{"argument what: invalid choice: '" + a.said["what"] + "' (choose from 'list', 'check')"}
	}
	return nil
}

func numbers(ns []int) string {
	words := make([]string, len(ns))
	for i, n := range ns {
		words[i] = strconv.Itoa(n)
	}
	return strings.Join(words, ",")
}

func answer(a args) error {
	file, folder := a.said["file"], work.Folder(a.said["work"])
	from, many := a.said["from"]
	if !many || from == "" {
		if a.said["page"] == "" || a.said["doubt"] == "" || a.said["choice"] == "" {
			return steps.Refusal{Why: "answer needs PAGE DOUBT CHOICE, or --from FILE"}
		}
		page, err := a.number("page", 0)
		if err != nil {
			return err
		}
		area, err := a.number("area", 0)
		if err != nil {
			return err
		}
		a.log.Write(events.Start, onPages{[]int{page}})
		done, err := steps.Answer(steps.AnswerAsk{File: file, Work: folder, Draw: a.said["draw"], Page: page, Doubt: a.said["doubt"], Choice: a.said["choice"], Area: area, Kind: a.said["kind"]})
		if err != nil {
			return err
		}
		fmt.Printf("p%d doubts %s | settled %s\n", done.Page, orZero(done.Doubts), orZero(done.Settled))
		a.log.Write(events.Done, answeredOf(done))
		return nil
	}
	a.log.Write(events.Start, nil)
	data, err := steps.ReadReplies(from)
	if err != nil {
		return err
	}
	t, err := steps.TakeReplies(file, folder, a.said["draw"], data)
	if err != nil {
		return err
	}
	said(t.Document)
	fmt.Printf("answers %d | taken %d | left open %d | refused %d\n",
		t.Replies, t.Answers, t.LeftOpen, len(t.Refused))
	for _, line := range t.Refused {
		fmt.Println("  " + line)
	}
	a.log.Write(events.Done, takenOf(t))
	return nil
}

// words keeps what a person wrote of pages. Its runs are not recorded: they change no page.
func words(a args) error {
	from := a.said["from"]
	if from == "" {
		return steps.Refusal{Why: "words needs --from FILE"}
	}
	data, err := steps.ReadReplies(from)
	if err != nil {
		return err
	}
	t, err := steps.TakeWords(a.said["file"], work.Folder(a.said["work"]), a.said["draw"], data)
	if err != nil {
		return err
	}
	fmt.Printf("words on pages %d | refused %d\n", len(t.Words), len(t.Refused))
	for _, line := range t.Refused {
		fmt.Println("  " + line)
	}
	tail := func(said string) string {
		if said == "" {
			return ""
		}
		return ": " + pyjson.Dump(said)
	}
	for _, w := range t.Words {
		fmt.Printf("p%d words %d%s\n", w.Page, w.N, tail(w.Said))
		for _, l := range w.Lines {
			fmt.Printf("  lines %d-%d%s\n", l.From, l.To, tail(l.Said))
		}
		for _, b := range w.Boxes {
			fmt.Printf("  %s %s%s\n", b.Letter, b.Range, tail(b.Said))
		}
	}
	return nil
}

func rules(args) error {
	path, text, err := steps.Rules(".")
	if err != nil {
		return err
	}
	if path == "" {
		fmt.Println("no rules")
		return nil
	}
	fmt.Printf("rules %s\n%s\n", path, text)
	return nil
}

// missing is a command that said why itself and ends with 1.
type missing struct{}

func (missing) Error() string { return "" }

func doctor(args) error {
	office, err := draw.Office()
	if err != nil {
		return err
	}
	h := steps.Doctor()
	lacking := false
	for _, p := range h.Programs {
		state, found := "ok     ", p.Found
		if found == "" {
			state, found, lacking = "missing", "not found ("+p.Want+")", true
		}
		fmt.Printf("%s  %s: %s  - for %s\n", state, p.Name, found, p.Use)
	}
	ready := map[bool]string{true: "ready", false: "not ready"}
	fmt.Println("slides (.pptx): " + ready[h.Slides])
	sheets := "sheets (.xlsx): " + ready[h.Sheets]
	switch {
	case office != "microsoft" && !h.Office:
		sheets += " (charts and EMF images are not drawn without soffice)"
	case office != "microsoft":
	case !h.Charts && !h.Office:
		sheets += " (a sheet with charts is not drawn without osascript, Microsoft Excel and pdfinfo; EMF images are not drawn without soffice)"
	case !h.Charts:
		sheets += " (a sheet with charts is not drawn without osascript, Microsoft Excel and pdfinfo)"
	case !h.Office:
		sheets += " (EMF images are not drawn without soffice)"
	}
	fmt.Println(sheets)
	documents := "documents (.docx): not ready"
	switch {
	case h.Documents:
		documents = "documents (.docx): ready"
	case errors.Is(h.Docx, draw.ErrNoWriter):
		documents += " (LibreOffice Writer is likely missing: soffice made no PDF of a .docx)"
	case errors.Is(h.Docx, steps.ErrNoPdftohtml):
		documents += " (pdftohtml (poppler) is not on PATH)"
	case errors.Is(h.Docx, draw.ErrNotTried):
		documents += " (no .docx could be written to try; check that the temporary folder, $TMPDIR, can be written to)"
	case h.Docx != nil && office == "microsoft":
		documents += " (" + h.Docx.Error() + ")"
	case h.Docx != nil:
		documents += " (LibreOffice could not draw a .docx; run `soffice --headless --convert-to pdf` on one to see why)"
	}
	fmt.Println(documents)
	if lacking {
		return missing{}
	}
	return nil
}

// check says which texts of the file a page.md written again has lost, and keeps that for the screen. With --followed N
// the page's words up to N are marked followed.
func check(a args) error {
	page, err := a.number("page", 0)
	if err != nil {
		return err
	}
	followed, err := a.number("followed", 0)
	if err != nil {
		return err
	}
	c, err := steps.CheckPage(a.said["file"], work.Folder(a.said["work"]), a.said["draw"], page, followed)
	if err != nil {
		return err
	}
	fmt.Printf("p%d texts %d | missing %d | cut %d | not in the file %d\n", page, c.Texts, len(c.Missing), len(c.Cut), len(c.Unfounded))
	for _, m := range c.Missing {
		if m.Now > 0 {
			fmt.Printf("  missing: %s (written %d times, %d in page.md)\n", pyjson.Dump(m.Text), m.Now, m.Built)
			continue
		}
		fmt.Printf("  missing: %s\n", pyjson.Dump(m.Text))
	}
	for _, t := range c.Cut {
		fmt.Printf("  cut: %s\n", pyjson.Dump(t))
	}
	for _, u := range c.Unfounded {
		near := ""
		if u.Near != "" {
			near = "; the file has " + pyjson.Dump(u.Near)
		}
		fmt.Printf("  not in the file: %s%s\n", pyjson.Dump(u.Text), near)
	}
	if c.Taken {
		fmt.Println("the draft is page.md now")
	} else if followed > 0 {
		return steps.Refusal{Why: "page.md is as it was: the draft holds texts that are not in the file, in page.md or in the person's words"}
	}
	if c.WordsLeft > 0 {
		fmt.Printf("words not followed yet, up to %d\n", c.WordsLeft)
	}
	return nil
}

func look(a args) error {
	cols, err := a.number("cols", 12)
	if err != nil {
		return err
	}
	page, err := a.number("page", 0)
	if err != nil {
		return err
	}
	text := ""
	if a.command == "find" {
		text, err = steps.Find(a.said["file"], page, a.said["what"], cols, a.said["draw"])
	} else {
		text, err = steps.Look(a.said["file"], page, a.said["what"], cols, a.said["draw"])
	}
	fmt.Print(text)
	return err
}

func crop(a args) error {
	cols, err := a.number("cols", 12)
	if err != nil {
		return err
	}
	page, err := a.number("page", 0)
	if err != nil {
		return err
	}
	path, err := steps.Crop(a.said["file"], work.Folder(a.said["work"]), page, a.said["what"], cols, a.said["draw"])
	if err != nil {
		return err
	}
	fmt.Println(path)
	return nil
}

func main() {
	a, err := parse(os.Args[1:])
	if err == nil && os.Getenv(imageSaid) != "" && a.command != "rules" { // set outside the container only: the image does not carry it
		os.Exit(inContainer(os.Args[1:], a))
	}
	if err == nil {
		a.log = logged(a)
		err = commands[a.command].run(a)
	}
	var u usage
	switch {
	case err == nil:
	case errors.As(err, new(missing)):
		os.Exit(1)
	case errors.As(err, &u):
		said := "docslice: error: " + u.why
		a.log.Write(events.Failed, failure{said})
		fmt.Fprintln(os.Stderr, said)
		os.Exit(2)
	default:
		a.log.Write(events.Failed, failure{err.Error()})
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
