package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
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
	cmd := exec.Command(program, "grid", testFile(t, "slides.pptx"), t.TempDir())
	cmd.Dir = here
	cmd.Env = append(os.Environ(), "HOME="+link, "DOCSLICE_CACHE=", "DOCSLICE_IMAGE=image", "DOCSLICE_CONTAINER="+fake)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	cache := filepath.Join(real, ".docslice", "cache")
	for _, want := range []string{"DOCSLICE_CACHE=" + cache + "\n", cache + ":" + cache} {
		if !strings.Contains(string(out), want) {
			t.Errorf("the container is not given %q:\n%s", want, out)
		}
	}
}
