package work

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strconv"
)

// SentDir is the folder of WORK the replies sent from the screen are written in.
const SentDir = "sent"

// SentFile names the file send n is written to, relative to WORK, '/'-separated.
func SentFile(n int) string {
	return path.Join(SentDir, "replies-"+strconv.Itoa(n)+".json")
}

// WriteSent writes replies as the list `docslice answer FILE WORK --from` reads, to SentFile(n), and returns that
// name. The file appears whole or not at all: it is written beside and renamed into place, taking the place of a
// file of the same name.
func (f *Folder) WriteSent(n int, replies []json.RawMessage) (string, error) {
	data, err := json.MarshalIndent(replies, "", " ")
	if err != nil {
		return "", fmt.Errorf("write send %d: %w", n, err)
	}
	data = append(data, '\n')
	if err := f.root.MkdirAll(SentDir, 0o700); err != nil {
		return "", fmt.Errorf("make WORK's %s folder: %w", SentDir, err)
	}
	name := SentFile(n)
	part := path.Join(SentDir, ".replies-"+strconv.Itoa(n)+".json.part")
	out, err := f.root.OpenFile(part, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return "", fmt.Errorf("write %s in WORK: %w", name, err)
	}
	_, err = out.Write(data)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = f.root.Rename(part, name)
	}
	if err != nil {
		if rerr := f.root.Remove(part); rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {
			err = errors.Join(err, rerr)
		}
		return "", fmt.Errorf("write %s in WORK: %w", name, err)
	}
	return name, nil
}
