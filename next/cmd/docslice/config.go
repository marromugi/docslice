package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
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
		return imageSaid + " is set"
	}
	return fmt.Sprintf("%s names the image %q, so docslice runs only in a container and never as the program outside it", c.file, c.image)
}

// containerSaid returns the image of the config file's "image", else of DOCSLICE_IMAGE; no image means no container.
// The file's image holds whatever DOCSLICE_IMAGE says. A file that cannot be read as that is an error.
func containerSaid() (container, error) {
	fromEnv := container{image: os.Getenv(imageSaid)}
	path := configFile()
	if path == "" {
		return fromEnv, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return fromEnv, nil
	}
	if err != nil {
		return container{}, fmt.Errorf("read the config file: %w; docslice does not run without reading it", err)
	}
	var said map[string]json.RawMessage
	if err := json.Unmarshal(data, &said); err != nil || said == nil {
		return container{}, fmt.Errorf("%s is not a JSON object like {\"image\": \"docslice\"}; docslice does not run until it is", path)
	}
	raw, ok := said["image"]
	if !ok {
		return fromEnv, nil
	}
	var image string
	if err := json.Unmarshal(raw, &image); err != nil || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) || image == "" {
		return container{}, fmt.Errorf("%s: \"image\" is %s, not the name of an image; docslice does not run until it is", path, bytes.TrimSpace(raw))
	}
	return container{image: image, file: path}, nil
}
