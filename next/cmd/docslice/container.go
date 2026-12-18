package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/marromugi/docslice/internal/draw"
)

// With an image named (containerSaid), a command runs inside a container of that image, with no network, and never
// outside it: a container that does not start ends the command. The folders the command reads and writes are mounted
// at the paths they have outside, so every path means the same thing on both sides: those it reads (read only), those
// it writes, the cache and the current folder. The home folder inside is the image's own, so the command inside reads
// no config file and starts no container.

const (
	imageSaid   = "DOCSLICE_IMAGE"
	programSaid = "DOCSLICE_CONTAINER" // docker by default; podman takes the same arguments

	readOnly, readWrite = "ro", "rw"
)

func realPath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real
	}
	return abs
}

// volumes returns the -v arguments for mounts, a folder's mode by its path, in the order of their paths. A read-only
// folder inside one mounted read-write is left out: mounted over it, it would take writing away from the command.
func volumes(mounts map[string]string) []string {
	folders := make([]string, 0, len(mounts))
	for folder, mode := range mounts {
		if mode == readOnly && withinWritable(folder, mounts) {
			continue
		}
		folders = append(folders, folder)
	}
	sort.Strings(folders)
	out := make([]string, 0, 2*len(folders))
	for _, folder := range folders {
		out = append(out, "-v", folder+":"+folder+":"+mounts[folder])
	}
	return out
}

// withinWritable says whether folder is inside, or is, a folder mounts has read-write.
func withinWritable(folder string, mounts map[string]string) bool {
	for other, mode := range mounts {
		if mode != readWrite {
			continue
		}
		if rel, err := filepath.Rel(other, folder); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

func folderOf(file string) string {
	abs, err := filepath.Abs(file)
	if err != nil {
		return filepath.Dir(file)
	}
	return filepath.Dir(abs)
}

// notStarted is what docker and podman exit with when they could not start the container.
const notStarted = 125

// inContainer runs the command line inside the image and returns what it exited with.
func inContainer(in container, command string, argv []string, a said) int {
	here, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	here = realPath(here)
	mounts := map[string]string{here: readWrite}
	mount := func(folder, mode string) {
		if folder = realPath(folder); mounts[folder] != readWrite {
			mounts[folder] = mode
		}
	}
	for _, path := range a.reads() {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			mount(path, readOnly)
		} else {
			mount(folderOf(path), readOnly)
		}
	}
	for _, folder := range a.writes(command) {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		mount(folder, readWrite)
	}
	cache, err := draw.CacheDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := os.MkdirAll(cache, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	cache = realPath(cache) // as mount names it inside
	mount(cache, readWrite)
	program := os.Getenv(programSaid)
	if program == "" {
		program = "docker"
	}
	line := []string{"run", "--rm", "--network", "none", "-w", here, "-e", "DOCSLICE_CACHE=" + cache, "--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid())}
	for _, said := range []string{"DOCSLICE_DRAW", "DOCSLICE_OFFICE"} {
		if value := os.Getenv(said); value != "" {
			line = append(line, "-e", said+"="+value)
		}
	}
	line = append(line, volumes(mounts)...)
	run := exec.Command(program, append(append(line, in.image), argv...)...)
	run.Stdin, run.Stdout, run.Stderr = os.Stdin, os.Stdout, os.Stderr
	err = run.Run()
	var exited *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &exited):
		if exited.ExitCode() == notStarted {
			fmt.Fprintf(os.Stderr, "docslice: %s did not start the container; %s\n", program, in.why())
		}
		return exited.ExitCode()
	case errors.Is(err, exec.ErrNotFound):
		fmt.Fprintf(os.Stderr, "docslice: %s was not found; %s\n", program, in.why())
		return 127
	}
	fmt.Fprintf(os.Stderr, "docslice: %v; %s\n", err, in.why())
	return 1
}

// reads are the files and folders a command line names to read.
func (s said) reads() []string {
	var out []string
	for _, p := range slices.Concat(s.places, s.filled, s.also) {
		if _, err := os.Stat(p); err == nil {
			out = append(out, p)
		}
	}
	return out
}

// writes are the folders a command writes in.
func (s said) writes(command string) []string {
	to := s.values["-o"]
	switch {
	case to != "" && (command == "pages" || command == "picture" || command == "render"):
		return []string{to}
	case to != "":
		return []string{folderOf(to)}
	case command == "join" && len(s.places) > 0:
		return []string{s.places[0]}
	case (command == "answer" || command == "ask" || command == "format") && len(s.places) > 0:
		return []string{folderOf(s.places[0])}
	case command == "check" && len(s.places) > 1:
		return []string{folderOf(s.places[1])}
	}
	return nil
}
