// Package screen embeds the built screen, the Vite + React SPA in app/screen, which builds into build/dist here.
// build/.keep is committed so the embed compiles before the SPA is built.
package screen

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
)

//go:embed all:build
var build embed.FS

// ErrNotBuilt is returned when the binary was compiled before the SPA was built.
var ErrNotBuilt = errors.New("the screen was not built into this binary: build it with app/build.sh")

// Files returns the built SPA, with index.html at its root.
func Files() (fs.FS, error) {
	return filesIn(build)
}

func filesIn(fsys fs.FS) (fs.FS, error) {
	dist, err := fs.Sub(fsys, "build/dist")
	if err != nil {
		panic(fmt.Sprintf("screen: build/dist is a valid path: %v", err))
	}
	if _, err := fs.Stat(dist, "index.html"); errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotBuilt
	} else if err != nil {
		panic(fmt.Sprintf("screen: the embedded files are readable: %v", err))
	}
	return dist, nil
}
