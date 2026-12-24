package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
}

// The nearest DOCSLICE.md at or above the folder is the rules, stripped as str.strip strips; one that says nothing
// is no rules, also when one further up says something. A folder named DOCSLICE.md is passed over.
func TestRulesAreTheNearestFile(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, rulesFile), "　 上の決まり\n\n")
	writeFile(t, filepath.Join(root, "a", "b", rulesFile), " \n\t")
	writeFile(t, filepath.Join(root, "c", "d", "e", "keep"), "")
	if err := os.MkdirAll(filepath.Join(root, "c", "d", rulesFile), 0o755); err != nil {
		t.Fatal(err)
	}
	for start, want := range map[string][2]string{
		root:                                     {filepath.Join(root, rulesFile), "上の決まり"},
		filepath.Join(root, "a"):                 {filepath.Join(root, rulesFile), "上の決まり"},
		filepath.Join(root, "a", "b"):            {"", ""},
		filepath.Join(root, "c", "d", "e"):       {filepath.Join(root, rulesFile), "上の決まり"},
		filepath.Join(root, "a", "b", "missing"): {"", ""},
	} {
		path, text, err := rulesAt(start, rulesFile)
		if err != nil || path != want[0] || text != want[1] {
			t.Errorf("Rules(%s) = %q, %q, %v; want %q, %q", start, path, text, err, want[0], want[1])
		}
	}
	rel, err := filepath.Rel(mustGetwd(t), filepath.Join(root, "a"))
	if err != nil {
		t.Skip(err)
	}
	if path, _, err := rulesAt(rel, rulesFile); err != nil || path != filepath.Join(root, rulesFile) {
		t.Errorf("Rules of a relative folder = %q, %v", path, err)
	}
}

// Each file is looked for by itself, so one near does not hide the other further up; the rules for tidying come last, and
// only when asked for.
func TestRulesForTidyingComeAfterTheOthers(t *testing.T) {
	root := t.TempDir()
	near := filepath.Join(root, "a")
	writeFile(t, filepath.Join(root, "DOCSLICE.md"), "いつも\n")
	writeFile(t, filepath.Join(near, "DOCSLICE.tidy.md"), "\n整える時だけ\n")
	always := "rules " + filepath.Join(root, "DOCSLICE.md") + "\nいつも\n"
	tidying := "rules " + filepath.Join(near, "DOCSLICE.tidy.md") + "\n整える時だけ\n"
	for _, c := range []struct {
		start string
		names []string
		want  string
	}{
		{near, []string{rulesFile}, always},
		{near, []string{rulesFile, tidyRulesFile}, always + tidying},
		{root, []string{rulesFile, tidyRulesFile}, always},
		{near, []string{tidyRulesFile}, tidying},
		{root, []string{tidyRulesFile}, "no rules\n"},
	} {
		if got, err := rulesSaid(c.start, c.names...); err != nil || got != c.want {
			t.Errorf("rulesSaid(%s, %v) = %q, %v; want %q", c.start, c.names, got, err, c.want)
		}
	}
}

func TestRulesAsACommand(t *testing.T) {
	near := t.TempDir()
	writeFile(t, filepath.Join(near, "DOCSLICE.md"), "いつも")
	writeFile(t, filepath.Join(near, "DOCSLICE.tidy.md"), "整える時だけ")
	for _, c := range []struct {
		argv []string
		tidy bool
	}{{[]string{"rules"}, false}, {[]string{"rules", "--tidy"}, true}} {
		cmd := exec.Command(program, c.argv...)
		cmd.Dir = near
		out, err := cmd.Output()
		if err != nil || !strings.Contains(string(out), "いつも") || strings.Contains(string(out), "整える時だけ") != c.tidy {
			t.Errorf("%v: %v\n%s", c.argv, err, out)
		}
	}
}

func mustGetwd(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return wd
}
