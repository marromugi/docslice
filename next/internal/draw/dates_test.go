package draw

import (
	"archive/zip"
	"bytes"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const fieldText = `<w:r><w:t>2020-01-02</w:t></w:r>`

// field is a field as Word writes it, its code given in pieces, around what it shows.
func field(shows string, code ...string) string {
	mark := func(kind string) string { return `<w:r><w:fldChar w:fldCharType="` + kind + `"/></w:r>` }
	all := mark("begin")
	for _, c := range code {
		all += `<w:r><w:instrText xml:space="preserve">` + c + `</w:instrText></w:r>`
	}
	return all + mark("separate") + shows + mark("end")
}

func simpleField(code, shows string) string {
	return `<w:fldSimple w:instr="` + code + `">` + shows + `</w:fldSimple>`
}

// dirty is inner with its fields marked to be brought up to date, ahead of what each tag is.
func dirty(inner string) string {
	return strings.ReplaceAll(inner, `<w:fldChar `, `<w:fldChar w:dirty="true" `)
}

// deleted is inner as a deletion that Word tracks.
func deleted(inner string) string {
	return `<w:del>` + strings.NewReplacer("<w:t>", "<w:delText>", "</w:t>", "</w:delText>", "w:instrText", "w:delInstrText").Replace(inner) + `</w:del>`
}

func body(inner string) string {
	return `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p>` + inner + `</w:p></w:body></w:document>`
}

// Only DATE and TIME stop being fields, with the text they show left; every other byte stays.
func TestDatesKept(t *testing.T) {
	const code = ` DATE \@ &quot;yyyy-MM-dd&quot; `
	empty := strings.Repeat(`<w:r></w:r>`, 2)
	const begin, end = `<w:r><w:fldChar w:fldCharType="begin"/></w:r>`, `<w:r><w:fldChar w:fldCharType="end"/></w:r>`
	inCode := func(inner string) string { // a field with another in its code
		return field(fieldText, "IF "+`</w:instrText></w:r>`+inner+`<w:r><w:instrText xml:space="preserve">`+" = 1")
	}
	for _, c := range []struct{ name, was, want string }{
		{"a date", "前" + field(fieldText, code) + "後", "前" + empty + `<w:r></w:r>` + fieldText + `<w:r></w:r>` + "後"},
		{"a time, its code in pieces and in small letters", field(fieldText, " ti", "me "), empty + empty + fieldText + `<w:r></w:r>`},
		{"a simple date", "前" + simpleField(code, fieldText) + "後", "前" + fieldText + "後"},
		{"a simple date with no text", `<w:fldSimple w:instr="DATE"/>`, ""},
		{"a date with no text", field("", "DATE") + field(`<w:r><w:t></w:t></w:r>`, "DATE") + begin + `<w:r><w:instrText>DATE</w:instrText></w:r>` + end, ""},
		{"a date with its text in two runs", field(fieldText+fieldText, "date"), empty + `<w:r></w:r>` + fieldText + fieldText + `<w:r></w:r>`},
		{"a date whose text is a space", simpleField("DATE", `<w:r><w:t> </w:t></w:r>`), `<w:r><w:t> </w:t></w:r>`},
		{"a date with more said of its field", `<w:fldSimple w:dirty="true" w:instr="DATE">` + fieldText + `</w:fldSimple>` + dirty(field(fieldText, "DATE")), fieldText + empty + `<w:r></w:r>` + fieldText + `<w:r></w:r>`},
		{"a field with no code", field(fieldText), ""},
		{"a field whose name only starts as one", field(fieldText, "DATEX") + field(fieldText, "TIMES 1"), ""},
		{"a date in a simple field", simpleField("PAGE", field(fieldText, "DATE")), simpleField("PAGE", empty+`<w:r></w:r>`+fieldText+`<w:r></w:r>`)},
		{"a date in the code of a field in a field's code", inCode(inCode(field(fieldText, "DATE"))), inCode(inCode(empty + `<w:r></w:r><w:r></w:r><w:r></w:r>`))},
		{"a date shown by a field in a field's code", inCode(field(field(fieldText, "DATE"), "PAGE")), inCode(field(empty+`<w:r></w:r><w:r></w:r><w:r></w:r>`, "PAGE"))},
		{"a date of two runs in a field's code", inCode(field(fieldText+fieldText, "DATE")), inCode(empty + `<w:r></w:r><w:r></w:r><w:r></w:r><w:r></w:r>`)},
		{"another field", field(fieldText, " PAGE ") + simpleField("SAVEDATE", fieldText), ""},
		{"a date another field shows", field(field(fieldText, "DATE"), "HYPERLINK x"), field(empty+`<w:r></w:r>`+fieldText+`<w:r></w:r>`, "HYPERLINK x")},
		{"a date in another field's code", inCode(field(fieldText, "DATE") + simpleField("DATE", fieldText)), inCode(empty + `<w:r></w:r><w:r></w:r><w:r></w:r>` + `<w:r></w:r>`)},
		{"another field in a field's code", inCode(field(fieldText, "PAGE")), ""},
		{"a date in another field's code, its text as code", inCode(field(`<w:r><w:instrText>2020-01-02</w:instrText></w:r>`, "DATE")), inCode(empty + `<w:r></w:r><w:r></w:r><w:r></w:r>`)},
		{"another field in a field's code, its text as code", inCode(field(`<w:r><w:instrText>7</w:instrText></w:r>`, "PAGE")), ""},
		{"a switch with no space before it", field(fieldText, `DATE\@ "yyyy"`) + simpleField(`TIME\* MERGEFORMAT`, fieldText), empty + `<w:r></w:r>` + fieldText + `<w:r></w:r>` + fieldText},
		{"a deleted date", deleted(field(fieldText, "DATE")), deleted(empty + `<w:r></w:r>` + fieldText + `<w:r></w:r>`)},
		{"a field's end alone", end, ""},
		{"an end alone in a simple date", simpleField("DATE", end+fieldText), end + fieldText},
		{"a field begun in a simple date and not ended", simpleField("DATE", fieldText+begin) + field(fieldText, "DATE"), fieldText + begin + empty + `<w:r></w:r>` + fieldText + `<w:r></w:r>`},
		{"no field", fieldText, ""},
	} {
		want := body(c.want)
		if c.want == "" { // left as it is
			want = body(c.was)
		}
		if got, err := datesKept([]byte(body(c.was))); err != nil || string(got) != want {
			t.Errorf("%s: %v\n got %s\nwant %s", c.name, err, got, want)
		}
	}
	if _, err := datesKept([]byte(`<w:p><w:fldSimple>`)); err == nil {
		t.Error("a part cut short is not an error")
	}
	other := `<?xml version="1.0" encoding="windows-1252"?><a>instructions</a>`
	if got, err := datesKept([]byte(other)); err != nil || string(got) != other {
		t.Errorf("a part with no field, in an encoding Go does not read: %s, %v", got, err)
	}
}

func partsOf(t *testing.T, path string) map[string]string {
	t.Helper()
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	parts := map[string]string{}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		parts[f.Name] = string(data)
	}
	return parts
}

// zipWithFolder is a docx with a date, and a folder that holds bytes, as Java's ZipOutputStream writes one.
func zipWithFolder(t *testing.T) []byte {
	t.Helper()
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for _, part := range [][2]string{{"word-", ""}, {"word/document.xml", body(simpleField("DATE", fieldText))}} {
		w, err := z.Create(part[0])
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, part[1]); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return bytes.ReplaceAll(out.Bytes(), []byte("word-"), []byte("word/")) // zip.Writer deflates no folder
}

// A docx with a date is copied with the other parts as they are; one with none is not copied.
func TestWithDatesKept(t *testing.T) {
	dir := t.TempDir()
	path, copied := filepath.Join(dir, "a.docx"), filepath.Join(dir, "b.docx")
	parts := maps.Clone(blankDocx)
	parts["word/media/a.png"], parts["word/header1.xml"] = "DATE instr", body(simpleField("PAGE", fieldText))
	if err := writeZip(path, parts); err != nil {
		t.Fatal(err)
	}
	if dated, err := withDatesKept(path, copied); dated || err != nil {
		t.Errorf("a docx without a date: %v, %v", dated, err)
	}
	if _, err := os.Stat(copied); err == nil {
		t.Error("a docx without a date was copied")
	}
	parts["word/header1.xml"], parts["word/footnotes.xml"] = body(simpleField("DATE", fieldText)), body(simpleField("TIME", fieldText))
	if err := writeZip(path, parts); err != nil {
		t.Fatal(err)
	}
	if dated, err := withDatesKept(path, copied); !dated || err != nil {
		t.Fatalf("a docx with a date in its header: %v, %v", dated, err)
	}
	parts["word/header1.xml"], parts["word/footnotes.xml"] = body(fieldText), body(fieldText)
	if got := partsOf(t, copied); !maps.Equal(got, parts) {
		t.Errorf("the copy holds %v, want %v", got, parts)
	}
	withFolder := filepath.Join(dir, "folder.docx")
	if err := os.WriteFile(withFolder, zipWithFolder(t), 0o644); err != nil {
		t.Fatal(err)
	}
	if dated, err := withDatesKept(withFolder, copied); !dated || err != nil {
		t.Errorf("a docx with a date and a deflated folder: %v, %v", dated, err)
	}
	if got, want := partsOf(t, copied), map[string]string{"word/document.xml": body(fieldText)}; !maps.Equal(got, want) {
		t.Errorf("the copy of one with a folder holds %v, want %v", got, want)
	}
	parts["word/header1.xml"] = `<w:p><w:fldSimple>`
	if err := writeZip(path, parts); err != nil {
		t.Fatal(err)
	}
	if _, err := withDatesKept(path, copied); err == nil || !strings.Contains(err.Error(), "word/header1.xml") {
		t.Errorf("a part cut short: %v; want it named", err)
	}
	none := filepath.Join(dir, "none.docx")
	if _, err := withDatesKept(none, copied); err == nil || !strings.Contains(err.Error(), none) {
		t.Errorf("a file that is not there: %v; want it named", err)
	}
}

// LibreOffice draws a date as the file has it and not as today's, and leaves no copy of the file behind.
func TestLibreOfficeDrawsTheDateTheFileHas(t *testing.T) {
	if testing.Short() {
		t.Skip("runs LibreOffice")
	}
	for _, tool := range []string{"soffice", "pdftoppm", "pdftotext", "pdfinfo"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("no %s", tool)
		}
	}
	cache := t.TempDir()
	t.Setenv("DOCSLICE_CACHE", cache)
	path := filepath.Join(t.TempDir(), "dated.DOCX")
	parts := maps.Clone(blankDocx)
	parts["word/document.xml"] = body(field(fieldText, ` DATE \@ "yyyy-MM-dd" `))
	if err := writeZip(path, parts); err != nil {
		t.Fatal(err)
	}
	l, err := NewLibreOffice()
	if err != nil {
		t.Fatal(err)
	}
	lines, err := l.TextLines(path, 1)
	if err != nil || len(lines) != 1 || lines[0].Text != "2020-01-02" {
		t.Errorf("drew %+v, %v; want the date of the file", lines, err)
	}
	left, err := filepath.Glob(filepath.Join(cache, "dated.DOCX-*", "*"))
	if err != nil || len(left) != 1 {
		t.Fatalf("the cache holds %v, %v; want the PDF alone", left, err)
	}
	if err := os.Remove(left[0]); err != nil { // as a run that was stopped leaves it
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(filepath.Dir(left[0]), "dates"), 0o755); err != nil {
		t.Fatal(err)
	}
	if lines, err := l.TextLines(path, 1); err != nil || len(lines) != 1 {
		t.Errorf("after a run that was stopped: %+v, %v", lines, err)
	}

	broken := filepath.Join(t.TempDir(), "broken.docx")
	parts["word/header1.xml"] = `<w:p><w:fldSimple>`
	if err := writeZip(broken, parts); err != nil {
		t.Fatal(err)
	}
	if _, err := l.TextLines(broken, 1); err == nil || !strings.Contains(err.Error(), "word/header1.xml") {
		t.Errorf("a docx whose dates cannot be looked for: %v; want the part named", err)
	}
}
