package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// configFile returns ~/.docslice/config.json, the file that says how docslice runs on this machine, or "" when the
// home folder is not known.
func configFile() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".docslice", "config.json")
}

// container says which image commands run in and what named it.
type container struct {
	image string
	file  string // the config file that names the image; "" when DOCSLICE_IMAGE does
}

// why says what makes the command run in a container, for a message about one that did not start.
func (c container) why() string {
	if c.file == "" {
		return "it is needed because " + imageSaid + " is set"
	}
	return fmt.Sprintf("%s names the image %q, so docslice runs only in a container and never as the program outside it", c.file, c.image)
}

// mostQuoted is how much of a wrong value a message quotes.
const mostQuoted = 60

// containerSaid returns the image of the config file's "image", else of DOCSLICE_IMAGE; no image means no container.
// The file's image holds whatever DOCSLICE_IMAGE says. Anything at the file's path that is not a file holding a JSON
// object with no key but "image" is an error, so a misspelt key or a link to nothing does not pass for no image.
func containerSaid() (container, error) {
	fromEnv := container{image: os.Getenv(imageSaid)}
	path := configFile()
	if path == "" {
		return fromEnv, nil
	}
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		// A folder that is a link to nothing may hold a config file where it leads.
		if _, err := os.Lstat(filepath.Dir(path)); err == nil {
			if _, err := os.Stat(filepath.Dir(path)); err != nil {
				return container{}, fmt.Errorf("read the config file: %w; docslice does not run without reading it", err)
			}
		}
		return fromEnv, nil
	}
	// Stat, not Lstat: a link to a file is that file, and one to nothing fails here.
	if info, err := os.Stat(path); err != nil {
		return container{}, fmt.Errorf("read the config file: %w; docslice does not run without reading it", err)
	} else if !info.Mode().IsRegular() {
		return container{}, fmt.Errorf("%s is not a file; docslice does not run until it is one, or is gone", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return container{}, fmt.Errorf("read the config file: %w; docslice does not run without reading it", err)
	}
	var said map[string]json.RawMessage
	if err := json.Unmarshal(data, &said); err != nil || said == nil {
		return container{}, fmt.Errorf("%s is not a JSON object like {\"image\": \"docslice\"}; docslice does not run until it is", path)
	}
	for key := range said {
		if key != "image" {
			return container{}, fmt.Errorf("%s: %.*q is not a key docslice knows (it knows \"image\"); docslice does not run until it is gone", path, mostQuoted, key)
		}
	}
	raw, ok := said["image"]
	if !ok {
		return fromEnv, nil
	}
	var image string
	// An image that starts with - would be read by the container program as one of its own options.
	if err := json.Unmarshal(raw, &image); err != nil || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) ||
		strings.TrimSpace(image) == "" || strings.HasPrefix(image, "-") {
		if raw = bytes.TrimSpace(raw); len(raw) > mostQuoted {
			raw = append(bytes.ToValidUTF8(raw[:mostQuoted], nil), "..."...)
		}
		return container{}, fmt.Errorf("%s: \"image\" is %s, not the name of an image; docslice does not run until it is", path, raw)
	}
	return container{image: image, file: path}, nil
}
