package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/marromugi/docslice/internal/draw"
	"github.com/marromugi/docslice/internal/read"
	"github.com/marromugi/docslice/internal/webjs"
)

var errNoBrowser = errors.New("文書を絵にするには、Chrome か Chromium が要る（見つからない時は、DOCSLICE_BROWSER にその場所を書く）")

// browse runs the browser on a page without a window and returns what it wrote.
func browse(page string, args ...string) ([]byte, error) {
	browser := draw.Browser()
	if browser == "" {
		return nil, errNoBrowser
	}
	// Without --use-mock-keychain, Chrome on macOS asks for the login keychain.
	all := []string{"--headless", "--disable-gpu", "--use-mock-keychain", "--allow-file-access-from-files", "--virtual-time-budget=8000"}
	all = append(all, strings.Fields(os.Getenv("DOCSLICE_BROWSER_ARGS"))...)
	out, err := exec.Command(browser, append(append(all, args...), "file://"+page)...).Output()
	if err != nil {
		return out, errors.Join(errors.New("ブラウザが動かなかった"), err)
	}
	return out, nil
}

// scripts returns where the page finds Mermaid and marked.
func scripts() (mermaid, marked string, err error) {
	root, err := draw.CacheDir()
	if err != nil {
		return "", "", err
	}
	dir, err := webjs.Folder(root)
	return filepath.Join(dir, webjs.Mermaid), filepath.Join(dir, webjs.Marked), err
}

// openFile opens a file with its reader. A Word file has no pages of its own: it is read on those its drawer lays out.
func openFile(file string) (read.Reader, error) {
	if !read.IsDocument(file) {
		r, err := read.Open(file)
		if err != nil {
			return nil, err
		}
		return asShown{r}, nil
	}
	d, err := draw.New("", file)
	if err != nil {
		return nil, err
	}
	l, ok := d.(read.Layout)
	if !ok {
		return nil, errors.New("Word の資料をページに分けるには、LibreOffice か Microsoft Word が要る")
	}
	return read.OpenDocx(file, l)
}
