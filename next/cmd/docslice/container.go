package main

import (
	"errors"
	"fmt"
	"io/fs"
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

// notStarted are what docker and podman exit with when they could not start the container or the command in it:
// 125 for the container, 126 and 127 for a command that cannot be run or is not in the image.
func notStarted(code int) bool { return code >= 125 && code <= 127 }

// notThere says whether starting program failed with err because no such program is there: a name not found where
// programs are looked for, or a path nothing is at. One that is there and cannot be run is not.
func notThere(program string, err error) bool {
	if !strings.ContainsRune(program, filepath.Separator) {
		return errors.Is(err, exec.ErrNotFound)
	}
	_, err = os.Stat(program)
	return errors.Is(err, fs.ErrNotExist)
}

// inContainer runs the command line inside the image and returns what it exited with. Whatever keeps the container
// from running the command ends it here, with why a container is needed.
func inContainer(in container, command string, argv []string, a said) int {
	stop := func(code int, what any) int {
		fmt.Fprintf(os.Stderr, "docslice: %v; %s\n", what, in.why())
		return code
	}
	here, err := os.Getwd()
	if err != nil {
		return stop(1, err)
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
			return stop(1, err)
		}
		mount(folder, readWrite)
	}
	cache, err := draw.CacheDir()
	if err != nil {
		return stop(1, err)
	}
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return stop(1, err)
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
	case errors.As(err, &exited) && exited.ExitCode() < 0:
		return stop(1, fmt.Sprintf("%s ended without an exit code (%v)", program, err))
	case errors.As(err, &exited) && notStarted(exited.ExitCode()):
		return stop(exited.ExitCode(), program+" did not start the command in a container")
	case errors.As(err, &exited):
		return exited.ExitCode()
	case notThere(program, err):
		return stop(127, program+" was not found")
	}
	return stop(1, err)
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
	case (command == "join" || command == "leave") && len(s.places) > 0:
		return []string{s.places[0]}
	case (command == "answer" || command == "ask" || command == "format") && len(s.places) > 0:
		return []string{folderOf(s.places[0])}
	case command == "check" && len(s.places) > 1:
		return []string{folderOf(s.places[1])}
	}
	return nil
}
