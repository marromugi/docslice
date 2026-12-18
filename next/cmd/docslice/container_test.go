package main

import (
	"archive/zip"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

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

// homeWith is a home folder whose config file says config; "" leaves the file out.
func homeWith(t *testing.T, config string) string {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if config != "" {
		write(t, filepath.Join(home, ".docslice", "config.json"), config)
	}
	return home
}

// started is a stand-in for docker that prints the arguments it was given.
func started(t *testing.T) string {
	t.Helper()
	fake := filepath.Join(t.TempDir(), "fake")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return fake
}

func runWith(t *testing.T, env []string, argv ...string) ran {
	t.Helper()
	cmd := exec.Command(program, argv...)
	cmd.Env, cmd.Dir = append(os.Environ(), env...), here
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil && cmd.ProcessState == nil {
		t.Fatal(err)
	}
	return ran{stdout.String(), stderr.String(), cmd.ProcessState.ExitCode()}
}

// The config file's image is the one a command runs in, whatever DOCSLICE_IMAGE says; with no image in the file,
// DOCSLICE_IMAGE names it, and with neither the command runs outside.
func TestTheConfigFilesImageHolds(t *testing.T) {
	fake := started(t)
	for _, c := range []struct{ name, config, env, image string }{
		{"the file alone", `{"image": "filed"}`, "", "filed"},
		{"the file over an emptied variable", `{"image": "filed"}`, "DOCSLICE_IMAGE=", "filed"},
		{"the file over another image", `{"image": "filed"}`, "DOCSLICE_IMAGE=other", "filed"},
		{"no file", "", "DOCSLICE_IMAGE=other", "other"},
		{"a file with no image", `{}`, "DOCSLICE_IMAGE=other", "other"},
		{"neither", "", "DOCSLICE_IMAGE=", ""},
	} {
		env := []string{"HOME=" + homeWith(t, c.config), "DOCSLICE_CONTAINER=" + fake}
		if c.env != "" {
			env = append(env, c.env)
		}
		r := runWith(t, env, "comments", here)
		if in := strings.Contains(r.stdout, "\n"+c.image+"\ncomments\n"+here+"\n"); c.image != "" && (!in || r.code != 0) {
			t.Errorf("%s: not started in %s: exit %d\n%s%s", c.name, c.image, r.code, r.stdout, r.stderr)
		}
		if c.image == "" && strings.Contains(r.stdout, "--network") {
			t.Errorf("%s: started a container:\n%s", c.name, r.stdout)
		}
	}
}

// A config file that does not say what it should stops the command, outside and in no container: one that is not a
// JSON object, one with a key other than "image" (a misspelt one would else pass for no image), and an image that is
// no name.
func TestABrokenConfigFileStopsTheCommand(t *testing.T) {
	fake := started(t)
	for _, config := range []string{`{"image": `, `["docslice"]`, `null`, `{"image": 1}`, `{"image": null}`, `{"image": ""}`, `{"image": " "}`,
		`{"image": ["a"]}`, `{"image": "--privileged"}`, `{"image": "-v"}`, `{"Image": "filed"}`, `{"image": "filed", "other": 1}`, `{"other": 1}`} {
		home := homeWith(t, config)
		r := runWith(t, []string{"HOME=" + home, "DOCSLICE_CONTAINER=" + fake, "DOCSLICE_IMAGE="}, "comments", here)
		if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, filepath.Join(home, ".docslice", "config.json")) {
			t.Errorf("%s: exit %d, said %q and %q; want exit 1 and the file named", config, r.code, r.stdout, r.stderr)
		}
	}
	// A wrong value is quoted up to 60 bytes, and a key up to 60 characters.
	for config, want := range map[string]string{
		`{"image": ["` + strings.Repeat("a", 500) + `"]}`: `"image" is ["` + strings.Repeat("a", 58) + `..., not`,
		`{"image": ["` + strings.Repeat("a", 56) + `"]}`:  `"image" is ["` + strings.Repeat("a", 56) + `"], not`,
		`{"` + strings.Repeat("k", 500) + `": 1}`:         `: "` + strings.Repeat("k", 60) + `" is not a key`,
	} {
		if r := runWith(t, []string{"HOME=" + homeWith(t, config), "DOCSLICE_CONTAINER=" + fake}, "comments", here); r.code != 1 || !strings.Contains(r.stderr, want) {
			t.Errorf("%.30s: exit %d, said %q; want exit 1 and %q", config, r.code, r.stderr, want)
		}
	}
	long := `{"image": "-` + strings.Repeat("あ", 200) + `"}`
	if r := runWith(t, []string{"HOME=" + homeWith(t, long), "DOCSLICE_CONTAINER=" + fake}, "comments", here); r.code != 1 || len(r.stderr) > 400 || !utf8.ValidString(r.stderr) {
		t.Errorf("a long wrong image: exit %d, said %q; want exit 1 and the value cut short between characters", r.code, r.stderr)
	}
}

// Something at the config file's path that is not a file stops the command; only nothing there is no config file. A
// link to a file is that file.
func TestWhatIsNotAFileAtTheConfigFilesPathStopsTheCommand(t *testing.T) {
	fake := started(t)
	for name, put := range map[string]func(path string) error{
		"a link to nothing":     func(path string) error { return os.Symlink(filepath.Join(filepath.Dir(path), "none"), path) },
		"a folder":              func(path string) error { return os.Mkdir(path, 0o755) },
		"a pipe":                func(path string) error { return exec.Command("mkfifo", path).Run() },
		"a file not to be read": func(path string) error { return os.WriteFile(path, []byte(`{"image": "filed"}`), 0) },
	} {
		home := homeWith(t, "")
		path := filepath.Join(home, ".docslice", "config.json")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := put(path); err != nil {
			t.Fatal(err)
		}
		r := runWith(t, []string{"HOME=" + home, "DOCSLICE_CONTAINER=" + fake, "DOCSLICE_IMAGE="}, "comments", here)
		if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, path) {
			t.Errorf("%s: exit %d, said %q and %q; want exit 1 and the path named", name, r.code, r.stdout, r.stderr)
		}
		if name == "a file not to be read" && !strings.Contains(r.stderr, "permission denied") {
			t.Errorf("%s: said %q; want what went wrong", name, r.stderr)
		}
		if name == "a folder" && !strings.Contains(r.stderr, "is not a file") {
			t.Errorf("%s: said %q; want that it is not a file", name, r.stderr)
		}
	}
	plain := homeWith(t, "")
	write(t, filepath.Join(plain, ".docslice"), "")
	if r := runWith(t, []string{"HOME=" + plain, "DOCSLICE_CACHE=" + t.TempDir(), "DOCSLICE_CONTAINER=" + fake, "DOCSLICE_IMAGE="}, "comments", here); r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, filepath.Join(plain, ".docslice")) {
		t.Errorf("a file where the folder is: exit %d, said %q and %q; want exit 1 and the path named", r.code, r.stdout, r.stderr)
	}
	nowhere := homeWith(t, "")
	if err := os.Symlink(filepath.Join(nowhere, "none"), filepath.Join(nowhere, ".docslice")); err != nil {
		t.Fatal(err)
	}
	if r := runWith(t, []string{"HOME=" + nowhere, "DOCSLICE_CONTAINER=" + fake, "DOCSLICE_IMAGE="}, "comments", here); r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, filepath.Join(nowhere, ".docslice")) {
		t.Errorf("a folder that is a link to nothing: exit %d, said %q and %q; want exit 1 and the folder named", r.code, r.stdout, r.stderr)
	}
	home := homeWith(t, "")
	write(t, filepath.Join(home, "kept.json"), `{"image": "filed"}`)
	if err := os.MkdirAll(filepath.Join(home, ".docslice"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(home, "kept.json"), filepath.Join(home, ".docslice", "config.json")); err != nil {
		t.Fatal(err)
	}
	if r := runWith(t, []string{"HOME=" + home, "DOCSLICE_CONTAINER=" + fake, "DOCSLICE_IMAGE="}, "comments", here); !strings.Contains(r.stdout, "\nfiled\ncomments\n") {
		t.Errorf("a link to a file: not started in filed: exit %d\n%s%s", r.code, r.stdout, r.stderr)
	}
}

// With no home known there is no config file: one in the current folder is not read in its place.
func TestNoHomeMeansNoConfigFile(t *testing.T) {
	dir := homeWith(t, `{"image": "filed"}`)
	cmd := exec.Command(program, "comments", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "HOME=", "DOCSLICE_IMAGE=", "DOCSLICE_CONTAINER="+started(t))
	if out, err := cmd.CombinedOutput(); err != nil || strings.Contains(string(out), "--network") {
		t.Errorf("%v\n%s", err, out)
	}
}

// A command's own help, and its word on a command line that is not whole, come before the config file is read.
func TestHelpComesBeforeTheConfigFile(t *testing.T) {
	env := []string{"HOME=" + homeWith(t, `{"image": `), "DOCSLICE_CONTAINER=" + started(t)}
	if r := runWith(t, env, "pages", "--help"); r.code != 0 || !strings.Contains(r.stdout, "pages") || r.stderr != "" {
		t.Errorf("pages --help: exit %d, said %q and %q", r.code, r.stdout, r.stderr)
	}
	if r := runWith(t, env, "pages"); r.code != 1 || strings.Contains(r.stderr, "config.json") {
		t.Errorf("pages: exit %d, said %q; want exit 1 and what pages needs", r.code, r.stderr)
	}
}

// rules and guide run outside whatever the config file says, also one that is broken.
func TestRulesAndGuideStayOutside(t *testing.T) {
	fake := started(t)
	for _, config := range []string{`{"image": "filed"}`, `{"image": `} {
		env := []string{"HOME=" + homeWith(t, config), "DOCSLICE_CONTAINER=" + fake}
		for _, argv := range [][]string{{"rules"}, {"guide", "writing"}} {
			if r := runWith(t, env, argv...); r.code != 0 || strings.Contains(r.stdout, "--network") {
				t.Errorf("%v with %s: exit %d\n%s%s", argv, config, r.code, r.stdout, r.stderr)
			}
		}
	}
}

// script is a program that runs text with sh.
func script(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "script")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+text+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// A container that cannot be started ends the command, and the message says the config file is why and that the
// program does not run outside: a container program that is not there, cannot be run, ends as docker and podman end
// when the container or the command in it did not start (125, 126, 127), or ends with no exit code.
func TestNoContainerMeansNoRun(t *testing.T) {
	notAProgram := filepath.Join(t.TempDir(), "plain")
	write(t, notAProgram, "")
	home := homeWith(t, `{"image": "filed"}`)
	path := filepath.Join(home, ".docslice", "config.json")
	refused, killed := "did not start the command in a container", "ended without an exit code (signal: killed)"
	for program, c := range map[string]struct {
		code int
		said string
	}{"docslice-no-such-program": {127, "was not found"}, "/no/such/docslice-program": {127, "was not found"}, notAProgram: {1, "permission denied"},
		script(t, "exit 125"): {125, refused}, script(t, "exit 126"): {126, refused}, script(t, "exit 127"): {127, refused}, script(t, "kill -KILL $$"): {1, killed}} {
		code := c.code
		r := runWith(t, []string{"HOME=" + home, "DOCSLICE_CONTAINER=" + program, "DOCSLICE_IMAGE="}, "comments", here)
		for _, want := range []string{"docslice: ", c.said, path, `names the image "filed"`, "only in a container", "never as the program outside"} {
			if r.code != code || r.stdout != "" || !strings.Contains(r.stderr, want) {
				t.Errorf("%s: exit %d, said %q and %q; want exit %d and %q", program, r.code, r.stdout, r.stderr, code, want)
			}
		}
	}
	if r := runWith(t, []string{"HOME=" + home, "DOCSLICE_CONTAINER=" + notAProgram}, "comments", here); !strings.Contains(r.stderr, "permission denied") {
		t.Errorf("a container program that cannot be run: said %q; want what went wrong", r.stderr)
	}
	if r := runWith(t, []string{"HOME=" + home, "DOCSLICE_CONTAINER=" + filepath.Join(home, "none")}, "comments", here); !strings.Contains(r.stderr, "none was not found") {
		t.Errorf("a container program that is not there: said %q", r.stderr)
	}
	noInterpreter := filepath.Join(t.TempDir(), "script")
	if err := os.WriteFile(noInterpreter, []byte("#!/no/such/docslice-interpreter\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if r := runWith(t, []string{"HOME=" + home, "DOCSLICE_CONTAINER=" + noInterpreter}, "comments", here); r.code != 1 || strings.Contains(r.stderr, "was not found") || !strings.Contains(r.stderr, path) {
		t.Errorf("a container program that is there and cannot be run: exit %d, said %q; want exit 1 and not that it was not found", r.code, r.stderr)
	}
	// One found by its name that cannot be run, and a path that goes through a file, are not "not found" either.
	bin := t.TempDir()
	write(t, filepath.Join(bin, "docslice-not-a-program"), "not a program")
	if err := os.Chmod(filepath.Join(bin, "docslice-not-a-program"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, program := range []string{"docslice-not-a-program", filepath.Join(notAProgram, "under")} {
		r := runWith(t, []string{"HOME=" + home, "DOCSLICE_CONTAINER=" + program, "PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH")}, "comments", here)
		if r.code != 1 || strings.Contains(r.stderr, "was not found") || !strings.Contains(r.stderr, path) {
			t.Errorf("%s: exit %d, said %q; want exit 1 and not that it was not found", program, r.code, r.stderr)
		}
	}
	// What the command inside exits with is passed on, with nothing added.
	for _, code := range []int{1, 2, 124, 128} {
		r := runWith(t, []string{"HOME=" + home, "DOCSLICE_CONTAINER=" + script(t, "exit "+strconv.Itoa(code))}, "comments", here)
		if r.code != code || r.stderr != "" {
			t.Errorf("a command inside that exits %d: exit %d, said %q", code, r.code, r.stderr)
		}
	}
	// A folder the command writes in that cannot be made ends it before any container, with the same words.
	blocked := filepath.Join(home, "plain")
	write(t, blocked, "")
	r := runWith(t, []string{"HOME=" + home, "DOCSLICE_CONTAINER=" + started(t)}, "pages", testFile(t, "slides.pptx"), "-o", filepath.Join(blocked, "work"))
	if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, path) {
		t.Errorf("a folder that cannot be made: exit %d, said %q and %q; want exit 1 and the config file named", r.code, r.stdout, r.stderr)
	}
	r = runWith(t, []string{"HOME=" + home, "DOCSLICE_CONTAINER=" + started(t), "DOCSLICE_CACHE=" + filepath.Join(blocked, "cache")}, "comments", here)
	if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, path) {
		t.Errorf("a cache that cannot be made: exit %d, said %q and %q; want exit 1 and the config file named", r.code, r.stdout, r.stderr)
	}
	r = runWith(t, []string{"HOME=" + homeWith(t, ""), "DOCSLICE_CONTAINER=docslice-no-such-program", "DOCSLICE_IMAGE=image"}, "comments", here)
	if r.code != 127 || !strings.Contains(r.stderr, "docslice-no-such-program was not found; it is needed because DOCSLICE_IMAGE is set") {
		t.Errorf("exit %d, said %q; want exit 127 and DOCSLICE_IMAGE named", r.code, r.stderr)
	}
}

// The command inside has the image's home, not the one outside: the container is given no HOME and no
// DOCSLICE_IMAGE, and the image sets a HOME of its own. So the command inside finds no config file and starts no
// container of its own, also when the folder the config file is in is the current one and so is mounted.
func TestTheCommandInsideStartsNoContainer(t *testing.T) {
	home := homeWith(t, `{"image": "filed"}`)
	r := runWith(t, []string{"HOME=" + home, "DOCSLICE_CONTAINER=" + started(t)}, "comments", here)
	if r.code != 0 || !strings.Contains(r.stdout, "\nfiled\n") {
		t.Fatalf("exit %d\n%s%s", r.code, r.stdout, r.stderr)
	}
	for _, line := range strings.Split(r.stdout, "\n") {
		if strings.HasPrefix(line, "HOME=") || strings.HasPrefix(line, imageSaid+"=") {
			t.Errorf("the container is given %q", line)
		}
	}
	image, err := os.ReadFile(filepath.Join("..", "..", "..", "Dockerfile"))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`(?m)^(ENV| ) +HOME=/tmp$`).Match(image) {
		t.Error("the image sets no HOME of its own")
	}

	// A stand-in for docker that runs the command as the image does: the same program, with the image's HOME and
	// what it was given with -e, and with a docker of its own that tells when it is called.
	again := filepath.Join(t.TempDir(), "again")
	inside := script(t, `export HOME=`+t.TempDir()+` DOCSLICE_IMAGE= DOCSLICE_CONTAINER=`+script(t, "touch "+again)+`
while [ "$1" != filed ]; do
	if [ "$1" = -e ]; then export "$2"; fi
	shift
done
shift
exec `+program+` "$@"`)
	cmd := exec.Command(program, "comments", ".")
	cmd.Dir = filepath.Join(home, ".docslice")
	cmd.Env = append(os.Environ(), "HOME="+home, "DOCSLICE_CONTAINER="+inside)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
	if _, err := os.Stat(again); err == nil {
		t.Error("the command inside started a container of its own")
	}
}
