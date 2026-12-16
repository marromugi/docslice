package steps

import (
	"errors"
	"os"

	"github.com/marromugi/docslice/internal/pyjson"
	"github.com/marromugi/docslice/internal/pytext"
)

// notFound says a file is not there, in the words the first implementation's refusals use.
func notFound(path string) error {
	return refuse("[Errno 2] No such file or directory: %s", pytext.Repr(path))
}

func readFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, notFound(path)
	}
	return data, err
}

func shown(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case nil:
		return "None"
	}
	return pyjson.Dump(v)
}
