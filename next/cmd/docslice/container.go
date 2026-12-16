package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/marromugi/docslice/internal/draw"
)

// With DOCSLICE_IMAGE set, a command runs inside a container of that image, with no network. The folders the command
// reads and writes are mounted at the paths they have outside, so every path means the same thing on both sides:
// the file's folder (read only), the work folder, the cache and the current folder.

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

// inContainer runs the command line inside the image and returns what it exited with.
func inContainer(argv []string, a args) int {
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
	if file := a.said["file"]; file != "" {
		mount(folderOf(file), readOnly)
	}
	if work := a.said["work"]; work != "" {
		if err := os.MkdirAll(work, 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		mount(work, readWrite)
	}
	replies := a.said["from"]
	if replies != "" && replies != "-" {
		mount(folderOf(replies), readOnly)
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
	command := []string{"run", "--rm", "--network", "none", "-w", here, "-e", "DOCSLICE_CACHE=" + cache, "--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid())}
	if replies == "-" {
		command = append(command, "-i")
	}
	for _, said := range []string{"DOCSLICE_DRAW", "DOCSLICE_OFFICE"} {
		if value := os.Getenv(said); value != "" {
			command = append(command, "-e", said+"="+value)
		}
	}
	command = append(command, volumes(mounts)...)
	run := exec.Command(program, append(append(command, os.Getenv(imageSaid)), argv...)...)
	run.Stdin, run.Stdout, run.Stderr = os.Stdin, os.Stdout, os.Stderr
	err = run.Run()
	var exited *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &exited):
		return exited.ExitCode()
	case errors.Is(err, exec.ErrNotFound):
		fmt.Fprintf(os.Stderr, "%s was not found; it is needed because %s is set\n", program, imageSaid)
		return 127
	}
	fmt.Fprintln(os.Stderr, err)
	return 1
}
