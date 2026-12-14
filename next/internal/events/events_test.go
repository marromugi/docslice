package events_test

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/marromugi/docslice/internal/events"
	"github.com/marromugi/docslice/internal/work"
)

// Runs side by side append whole lines: none is cut into or mixed with another.
func TestRunsSideBySideKeepTheirLinesWhole(t *testing.T) {
	dir := t.TempDir()
	const runs, each = 8, 200
	long := strings.Repeat("x", 4000)
	var wg sync.WaitGroup
	for i := 0; i < runs; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			log := events.For(work.Folder(dir), "answer")
			for j := 0; j < each; j++ {
				log.Write(events.Page, struct {
					N    int    `json:"n"`
					Long string `json:"long"`
				}{j, long})
			}
		}()
	}
	wg.Wait()
	data, err := os.ReadFile(filepath.Join(dir, events.File))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(lines) != runs*each {
		t.Fatalf("%d lines; want %d", len(lines), runs*each)
	}
	seen := map[string]int{}
	for _, l := range lines {
		var got struct {
			Run  string
			N    int
			Long string
		}
		if err := json.Unmarshal([]byte(l), &got); err != nil || got.Long != long || got.N != seen[got.Run] {
			t.Fatalf("%v: %.80s", err, l)
		}
		seen[got.Run]++
	}
	if len(seen) != runs {
		t.Errorf("%d run ids; want %d", len(seen), runs)
	}
}

func TestALineWithNoFactsHasTheCommonFields(t *testing.T) {
	dir := t.TempDir()
	events.For(work.Folder(dir), "arrange list").Write(events.Start, nil)
	data, err := os.ReadFile(filepath.Join(dir, events.File))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 5 || got["v"] != 1.0 || got["cmd"] != "arrange list" || got["event"] != "start" {
		t.Errorf("%s", data)
	}
}

func TestANilLogWritesNothing(t *testing.T) {
	var log *events.Log
	log.Write(events.Done, nil)
}

// Facts that are not an object are a bug in the command that writes them.
func TestFactsThatAreNotAnObjectStop(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	events.For(work.Folder(t.TempDir()), "grid").Write(events.Start, []int{1})
}

// at is written in UTC with milliseconds, whatever the local zone.
func TestAtIsUTCWithMilliseconds(t *testing.T) {
	local := time.Local
	time.Local = time.FixedZone("UTC+9", 9*60*60)
	defer func() { time.Local = local }()
	dir := t.TempDir()
	log := events.For(work.Folder(dir), "grid")
	for range 3 { // lines written in a millisecond that ends in 0 too, so trailing zeros can't be trimmed unseen
		for time.Now().Nanosecond()/1e6%10 != 0 {
		}
		log.Write(events.Done, nil)
		log.Write(events.Done, nil)
	}
	data, err := os.ReadFile(filepath.Join(dir, events.File))
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		var got struct{ At string }
		if err := json.Unmarshal([]byte(text), &got); err != nil {
			t.Fatal(err)
		}
		if !regexp.MustCompile(`^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}Z$`).MatchString(got.At) {
			t.Errorf("at %q", got.At)
		}
	}
}

// Facts of a type JSON cannot write are a bug in the command that writes them.
func TestFactsOfATypeWithNoJSONFormStop(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	events.For(work.Folder(t.TempDir()), "grid").Write(events.Start, struct{ C chan int }{})
}

// A value with no JSON form loses the line, and the run goes on.
func TestFactsWithNoJSONFormLoseTheLine(t *testing.T) {
	dir := t.TempDir()
	events.For(work.Folder(dir), "answer").Write(events.Done, struct{ Box [4]float64 }{[4]float64{0, 0, math.Inf(1), 1}})
	if _, err := os.Stat(filepath.Join(dir, events.File)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("%s: %v", events.File, err)
	}
}

func TestEmptyFactsAddNothing(t *testing.T) {
	dir := t.TempDir()
	events.For(work.Folder(dir), "grid").Write(events.Done, struct{}{})
	data, err := os.ReadFile(filepath.Join(dir, events.File))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil || len(got) != 5 {
		t.Errorf("%v: %s", err, data)
	}
}

// The work folder is not made for a line: with no folder, the line is lost.
func TestNoFolderNoLine(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "not made")
	events.For(work.Folder(dir), "document").Write(events.Start, nil)
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("%s: %v", dir, err)
	}
}
