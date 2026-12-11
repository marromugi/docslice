// Package events appends what a command did to a work folder's events.jsonl: one JSON object a line, facts only.
// The command's own output does not depend on it: a line that cannot be written is lost, and the command goes on.
package events

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/marromugi/docslice/internal/work"
)

// File is the name of the file in the work folder.
const File = "events.jsonl"

// Version is the format of a line, written as v.
const Version = 1

// What happened in a run.
const (
	Start  = "start"
	Page   = "page"
	Done   = "done"
	Failed = "failed"
)

// Log is one run of a command over a work folder. A nil Log writes nothing.
type Log struct {
	path, run, cmd string
}

// For starts the log of a run of cmd over folder, with an id of its own.
func For(folder work.Folder, cmd string) *Log {
	id := make([]byte, 8)
	rand.Read(id)
	return &Log{filepath.Join(string(folder), File), hex.EncodeToString(id), cmd}
}

type common struct {
	V     int    `json:"v"`
	At    string `json:"at"`
	Run   string `json:"run"`
	Cmd   string `json:"cmd"`
	Event string `json:"event"`
}

// Write appends one line: the common fields, then the fields of facts, which is a struct or nil. Facts of a type JSON
// cannot write, or not written as a JSON object, are a bug, and stop the program. The line is lost when a value in the facts has no JSON form
// (an infinite number), when the work folder is not there, or when the file cannot be opened without waiting.
func (l *Log) Write(event string, facts any) {
	if l == nil {
		return
	}
	line, err := json.Marshal(common{Version, time.Now().UTC().Format("2006-01-02T15:04:05.000Z07:00"), l.run, l.cmd, event})
	if err != nil {
		panic(err)
	}
	if facts != nil {
		more, err := json.Marshal(facts)
		var noForm *json.UnsupportedValueError
		if errors.As(err, &noForm) {
			return
		}
		if err != nil {
			panic(err)
		}
		if len(more) < 2 || more[0] != '{' {
			panic(fmt.Sprintf("the facts of an event are not an object: %s", more))
		}
		if len(more) > 2 {
			line = append(append(line[:len(line)-1], ','), more[1:]...)
		}
	}
	line = append(line, '\n')
	f, err := os.OpenFile(l.path, os.O_WRONLY|os.O_APPEND|os.O_CREATE|syscall.O_NONBLOCK, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	f.Write(line) // one write to a file opened to append: lines of runs side by side do not mix
}
