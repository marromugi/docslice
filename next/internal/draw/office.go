package draw

import (
	"context"
	"crypto/sha256"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var fontDirs = []string{"/System/Library/Fonts", "/System/Library/Fonts/Supplemental", "/Library/Fonts", "~/Library/Fonts",
	"/usr/share/fonts", "/usr/local/share/fonts"}

// standIns: fonts a Japanese office file names that a machine may lack, and the one to draw with instead.
var standIns = [][2]string{{"メイリオ", "Hiragino Sans"}, {"Meiryo", "Hiragino Sans"}, {"Meiryo UI", "Hiragino Sans"}, {"ＭＳ Ｐゴシック", "Hiragino Sans"},
	{"MS PGothic", "Hiragino Sans"}, {"ＭＳ ゴシック", "Hiragino Sans"}, {"MS Gothic", "Hiragino Sans"}, {"游ゴシック", "Hiragino Sans"},
	{"Yu Gothic", "Hiragino Sans"}, {"ＭＳ Ｐ明朝", "Hiragino Mincho ProN"}, {"ＭＳ 明朝", "Hiragino Mincho ProN"}, {"MS Mincho", "Hiragino Mincho ProN"}}

// elsewhere: what to draw with where a stand-in is not installed either.
var elsewhere = map[string]string{"Hiragino Sans": "Noto Sans CJK JP", "Hiragino Mincho ProN": "Noto Serif CJK JP"}

// CacheDir returns the folder that keeps what was made from files: $DOCSLICE_CACHE, else the current folder's own in
// ~/.docslice/cache. Runs in two folders share neither a file's pictures nor LibreOffice's profile, which only one run
// can hold at a time.
func CacheDir() (string, error) {
	dir := os.Getenv("DOCSLICE_CACHE")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find where to keep the cache (give one with DOCSLICE_CACHE): %w", err)
		}
		here, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("find which folder's cache to use (give one with DOCSLICE_CACHE): %w", err)
		}
		dir = filepath.Join(home, ".docslice", "cache", fmt.Sprintf("%x", sha256.Sum256([]byte(here)))[:12])
	}
	return filepath.Abs(dir)
}

// drawing is raised when the same file comes to be drawn otherwise, so pictures kept by an earlier version are not used.
const drawing = 2

// fileCache returns a folder for what is made from the file as it is now, made if it is not there.
func fileCache(path string) (string, error) {
	st, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	cache, err := CacheDir()
	if err != nil {
		return "", err
	}
	folder := filepath.Join(cache, fmt.Sprintf("%s-%d-%d-%d", filepath.Base(path), st.ModTime().Unix(), st.Size(), drawing))
	return folder, os.MkdirAll(folder, 0o755)
}

// fontsConf writes the font settings LibreOffice is run with and returns their path. Headless LibreOffice does
// not look in the system's font folders by itself; without them, Japanese text is not drawn.
func fontsConf(cache string) (string, error) {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0"?><!DOCTYPE fontconfig SYSTEM "fonts.dtd"><fontconfig>`)
	for _, d := range fontDirs {
		if strings.HasPrefix(d, "~/") {
			home, err := os.UserHomeDir()
			if err != nil {
				continue
			}
			d = filepath.Join(home, d[2:])
		}
		if st, err := os.Stat(d); err == nil && st.IsDir() {
			b.WriteString("<dir>" + d + "</dir>")
		}
	}
	b.WriteString("<cachedir>" + filepath.Join(cache, "fontconfig") + "</cachedir>")
	for _, s := range standIns {
		b.WriteString("<alias><family>" + html.EscapeString(s[0]) + "</family><prefer><family>" + s[1] + "</family><family>" + elsewhere[s[1]] + "</family></prefer></alias>")
	}
	b.WriteString("</fontconfig>")
	path := filepath.Join(cache, "fonts.conf")
	return path, os.WriteFile(path, []byte(b.String()), 0o644)
}

// inURL writes a path as a file URL holds it: LibreOffice fails or hangs on these characters left as they are.
var inURL = strings.NewReplacer("%", "%25", " ", "%20", "#", "%23", "?", "%3F")

// office runs LibreOffice with its own profile, so a conversion never touches the user's LibreOffice settings.
func office(cache string, args ...string) error {
	return officeWithin(600*time.Second, cache, args...)
}

// officeWithin is office, stopped after the limit.
func officeWithin(limit time.Duration, cache string, args ...string) error {
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return err
	}
	conf, err := fontsConf(cache)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, "soffice", append([]string{"-env:UserInstallation=file://" + inURL.Replace(filepath.Join(cache, "profile")), "--headless"}, args...)...)
	cmd.Env = append(os.Environ(), "FONTCONFIG_FILE="+conf)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("soffice %s: %w", strings.Join(args, " "), err)
	}
	return nil
}
