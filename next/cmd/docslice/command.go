package main

import (
	"fmt"
	"slices"
	"strings"
)

// command is one command as a caller writes it: the listing, the help, the errors and the guides are all made
// from this.
type command struct {
	name    string
	before  string   // what may come ahead of places
	places  []string // the arguments it cannot run without
	options string   // the rest of the line
	what    string
	example string
}

var commands = []command{
	{"pages", "", []string{"FILE"}, "[-o WORK]", "the pages, and what each holds; with -o, kept in WORK with their pictures", "pages book.xlsx -o WORK"},
	{"inspect", "", []string{"FILE", "PAGE"}, "[RANGE]", "what the file records there", "inspect book.xlsx 4 A1:F7"},
	{"screenshot", "", []string{"FILE", "PAGE"}, "[RANGE] -o OUT.png [--ids] [--grid]", "how it looks", "screenshot book.xlsx 4 A1:F7 -o WORK/p4/work/part.png"},
	{"picture", "", []string{"FILE", "PAGE"}, "[RANGE] -o DIR", "the images pasted there, each as the file holds it", "picture book.xlsx 4 -o WORK/p4/images"},
	{"html", "", []string{"FILE", "PAGE"}, "[RANGE] [--table | --short | --md] [--boxed] [--bare] [--without s3,L1,B2:C4] [-o OUT]", "the cells there as a table; without a form, as they look", "html book.xlsx 4 A1:F7 --table --bare"},
	{"extract", "", []string{"FILE", "PAGE"}, "[RANGE] [--filled SHEET] [-o OUT]", "the lines there, with what the file leaves open; with it filled in, all that is known", "extract book.xlsx 4 -o WORK/p4/work/sheet.txt"},
	{"find", "", []string{"FILE", "TEXT"}, "", "where a text is, in the whole file", "find book.xlsx 合計"},
	{"check", "[FILE]", []string{"DOC.md"}, "[--pages 1-3] [--filled SHEET]", "where the document and the file differ; FILE and --pages come from the WORK folder DOC.md is in", "check WORK/p4/document.md"},
	{"compare", "", []string{"BEFORE.md", "AFTER.md"}, "", "the words, links, pictures and notes a document has fewer of than an earlier version of it, and those new in it; their order and form are not compared", "compare before.md WORK/p4/document.md"},
	{"format", "", []string{"DOC.md"}, "", "takes out the empty lines inside the document's tables, which cut them; check does it too", "format WORK/p4/document.md"},
	{"render", "", []string{"DOC.md"}, "[-o DIR]", "the document, or a part of one, and each of its Mermaid charts as a PNG; without -o, into the render folder of its page", "render WORK/p4/document.md"},
	{"join", "", []string{"WORK"}, "", "the documents of the pages as one, WORK/document.md, notes numbered anew, with their pictures", "join WORK"},
	{"pack", "", []string{"WORK"}, "-o OUT[.zip] [--pictures] [--source]", "what is handed on: the joined document, the files it names, and what the folder records of each page; with the pages' looks, and the file itself", "pack WORK -o book.zip"},
	{"leave", "", []string{"WORK", "PAGE"}, "", "marks a page left out of the document, for nothing on it is to be written", "leave WORK 3"},
	{"ask", "", []string{"DOC.md", "LINES", "QUESTION"}, "[--option X]...", "ask the person of lines 4 or 4-6 of the document, or of all of it (0)", "ask WORK/document.md 4-6 'QUESTION' --option A --option B"},
	{"comments", "", []string{"WORK"}, "[--wait]", "what the person said that has no answer yet; with --wait, once there is any", "comments WORK"},
	{"answer", "", []string{"DOC.md", "N", "done|kept|asked"}, "[TEXT]", "what was done about comment N, for that person", "answer WORK/document.md 1 done 'TEXT'"},
	{"guide", "", []string{"deciding|writing"}, "", "how to decide the form of a page, and how to write it", "guide deciding"},
	// --tidy is told of in what, not in the form: the guides give the form to those who write pages, and it is not for them.
	{"rules", "", nil, "", "the user's standing rules: the nearest DOCSLICE.md; with --tidy, those for tidying alone after them, the nearest DOCSLICE.tidy.md", "rules"},
	{"doctor", "", nil, "", "which outside programs are here, and what can be drawn with them", "doctor"},
}

const usageNotes = `With --hidden, pages, inspect, html, extract, find and check also tell what hidden rows, columns and formats hold.
RANGE is cells of a sheet (B2:H9), or squares of any other page, 12 across (B2:H5); see them with --grid.`

// form is the command as written, without what it does.
func (c command) form() string {
	words := []string{"docslice", c.name}
	if c.before != "" {
		words = append(words, c.before)
	}
	words = append(words, c.places...)
	if c.options != "" {
		words = append(words, c.options)
	}
	return strings.Join(words, " ")
}

// help tells of this command alone.
func (c command) help() string {
	return fmt.Sprintf("%s\n  %s\nfor example: docslice %s", c.form(), c.what, c.example)
}

func commandNamed(name string) (command, bool) {
	i := slices.IndexFunc(commands, func(c command) bool { return c.name == name })
	if i < 0 {
		return command{}, false
	}
	return commands[i], true
}

// usage lists every command.
func usage() string {
	var out strings.Builder
	for _, c := range commands {
		fmt.Fprintf(&out, "%-49s  %s\n", c.form(), c.what)
	}
	return out.String() + usageNotes
}

// lacking says what a command line lacks, with how this command is written.
func (c command) lacking(what string) error {
	return fmt.Errorf("%s needs %s\n%s", c.name, what, c.help())
}
