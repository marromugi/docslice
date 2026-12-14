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
// name.
func (f *Folder) WriteSent(n int, replies []json.RawMessage) (string, error) {
	data, err := json.MarshalIndent(replies, "", " ")
	if err != nil {
		return "", fmt.Errorf("write send %d: %w", n, err)
	}
	name := SentFile(n)
	return name, f.writeInSent(name, append(data, '\n'))
}

// AreaPlaces is where areas are on their pages, by the page's number and then the area's: left, top, width, height in
// the page's units.
type AreaPlaces map[int]map[int][4]float64

// placesFile names the file that holds where the areas linked to in send n were then.
func placesFile(n int) string {
	return path.Join(SentDir, "areas-"+strconv.Itoa(n)+".json")
}

// WriteAreaPlaces keeps beside send n where the areas its boxes are linked to are; for none it writes no file.
func (f *Folder) WriteAreaPlaces(n int, places AreaPlaces) error {
	if len(places) == 0 {
		return nil
	}
	data, err := json.Marshal(places)
	if err != nil {
		return fmt.Errorf("write the areas of send %d: %w", n, err)
	}
	return f.writeInSent(placesFile(n), append(data, '\n'))
}

// AreaPlaces reads what WriteAreaPlaces kept beside send n; nil when it kept nothing.
func (f *Folder) AreaPlaces(n int) (AreaPlaces, error) {
	data, err := fs.ReadFile(f.root.FS(), placesFile(n))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s in WORK: %w", placesFile(n), err)
	}
	var places AreaPlaces
	if err := json.Unmarshal(data, &places); err != nil {
		return nil, fmt.Errorf("%s in WORK: %w", placesFile(n), err)
	}
	return places, nil
}

// writeInSent writes data to name, a file of SentDir. The file appears whole or not at all: it is written beside and
// renamed into place, taking the place of a file or link of the same name. No link in WORK is written through.
func (f *Folder) writeInSent(name string, data []byte) error {
	if err := f.root.MkdirAll(SentDir, 0o700); err != nil {
		return fmt.Errorf("make WORK's %s folder: %w", SentDir, err)
	}
	part := path.Join(SentDir, "."+path.Base(name)+".part")
	// A part left behind, or a link put in its place, is removed rather than written through.
	if err := f.root.Remove(part); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("write %s in WORK: %w", name, err)
	}
	out, err := f.root.OpenFile(part, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("write %s in WORK: %w", name, err)
	}
	_, err = out.Write(data)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = f.root.Rename(part, name)
	}
	if err != nil {
		if rerr := f.root.Remove(part); rerr != nil {
			err = errors.Join(err, rerr)
		}
		return fmt.Errorf("write %s in WORK: %w", name, err)
	}
	return nil
}
