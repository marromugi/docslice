package main

import (
	"archive/zip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/review"
)

// The cache the container is told of is one it has, also when its path outside goes through a link.
func TestTheContainersCacheIsMounted(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	real, link, fake := filepath.Join(dir, "real"), filepath.Join(dir, "link"), filepath.Join(dir, "fake")
	if err := os.Mkdir(real, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(program, "pages", testFile(t, "slides.pptx"), "-o", t.TempDir())
	cmd.Dir = here
	cmd.Env = append(os.Environ(), "HOME="+link, "DOCSLICE_CACHE=", "DOCSLICE_IMAGE=image", "DOCSLICE_CONTAINER="+fake)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	made, err := filepath.Glob(filepath.Join(real, ".docslice", "cache", "*"))
	if err != nil || len(made) != 1 {
		t.Fatalf("made the caches %v, %v; want one", made, err)
	}
	for _, want := range []string{"DOCSLICE_CACHE=" + made[0] + "\n", made[0] + ":" + made[0]} {
		if !strings.Contains(string(out), want) {
			t.Errorf("the container is not given %q:\n%s", want, out)
		}
	}
}

// A command writes where it says it writes, and the file's folder stays read only.
func TestTheContainerWritesWhereItIsToldTo(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	from, work, fake := filepath.Join(dir, "doc"), filepath.Join(dir, "doc", "work"), filepath.Join(dir, "fake")
	page := filepath.Join(work, "p1")
	file, doc := filepath.Join(from, "book.xlsx"), filepath.Join(page, "document.md")
	write(t, file, "")
	write(t, doc, "")
	write(t, fake, "#!/bin/sh\nprintf '%s\\n' \"$@\"\n")
	if err := os.Chmod(fake, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := review.Work(work).KeepSource(file); err != nil { // check takes FILE from here when given DOC.md alone
		t.Fatal(err)
	}
	for _, c := range []struct{ argv, want []string }{
		{[]string{"pages", file, "-o", work}, []string{from + ":ro", work + ":rw"}},
		{[]string{"screenshot", file, "1", "-o", filepath.Join(page, "a.png")}, []string{from + ":ro", page + ":rw"}},
		{[]string{"check", file, doc}, []string{from + ":ro", page + ":rw"}},
		{[]string{"check", doc}, []string{from + ":ro", page + ":rw"}},
		{[]string{"format", doc}, []string{page + ":rw"}},
		{[]string{"answer", doc, "1", "done"}, []string{page + ":rw"}},
		{[]string{"ask", doc, "0", "?"}, []string{page + ":rw"}},
		{[]string{"comments", work}, []string{work + ":ro"}},
	} {
		cmd := exec.Command(program, c.argv...)
		cmd.Dir = here
		cmd.Env = append(os.Environ(), "HOME="+dir, "DOCSLICE_IMAGE=image", "DOCSLICE_CONTAINER="+fake)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		for _, want := range c.want {
			if folder, _, _ := strings.Cut(want, ":"); !strings.Contains(string(out), folder+":"+want+"\n") {
				t.Errorf("%v: the container is not given %q:\n%s", c.argv, want, out)
			}
		}
	}
}

// With no home to keep the cache in, no container is started, and the message names the way out.
func TestNoContainerWithoutACache(t *testing.T) {
	cmd := exec.Command(program, "doctor")
	cmd.Dir = here
	cmd.Env = append(os.Environ(), "HOME=", "DOCSLICE_CACHE=", "DOCSLICE_IMAGE=image", "DOCSLICE_CONTAINER=true")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Run(); cmd.ProcessState.ExitCode() != 1 || !strings.Contains(stderr.String(), "DOCSLICE_CACHE") {
		t.Errorf("%v, %q; want exit 1 and DOCSLICE_CACHE named", err, stderr.String())
	}
}

// Drawing leaves nothing in the folder it runs in, whichever drawer draws.
func TestDrawingLeavesTheCurrentFolderAsItWas(t *testing.T) {
	bin := t.TempDir()
	for _, name := range []string{"soffice", "pdftoppm", "pdftotext", "pdfinfo"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for drawer, file := range map[string]string{"own": withAChart(t), "libreoffice": testFile(t, "slides.pptx")} {
		dir, home := t.TempDir(), t.TempDir()
		cmd := exec.Command(program, "pages", file, "-o", t.TempDir())
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "HOME="+home, "DOCSLICE_CACHE=", "DOCSLICE_IMAGE=", "DOCSLICE_DRAW="+drawer,
			"DOCSLICE_BROWSER=/usr/bin/false", "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		out, _ := cmd.CombinedOutput() // the stand-ins draw nothing: only where the cache went is looked at
		if made, err := filepath.Glob(filepath.Join(home, ".docslice", "cache", "*", "fonts.conf")); err != nil || len(made) != 1 {
			t.Errorf("%s: the cache was not used: %v, %v\n%s", drawer, made, err, out)
		}
		if left, err := os.ReadDir(dir); err != nil || len(left) != 0 {
			t.Errorf("%s: left %v, %v", drawer, left, err)
		}
	}
}

// withAChart is a copy of book.xlsx with a chart in it, which the own drawer has LibreOffice draw.
func withAChart(t *testing.T) string {
	t.Helper()
	book, err := zip.OpenReader(testFile(t, "book.xlsx"))
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	path := filepath.Join(t.TempDir(), "chart.xlsx")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := zip.NewWriter(f)
	for _, part := range book.File {
		if err := w.Copy(part); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := w.Create("xl/charts/chart1.xml"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}
