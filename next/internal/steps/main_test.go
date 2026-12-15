package steps

import (
	"os"
	"testing"
)

// A test that chooses no office program means LibreOffice, whatever the shell it runs in chose.
func TestMain(m *testing.M) {
	os.Unsetenv("DOCSLICE_OFFICE")
	os.Exit(m.Run())
}
