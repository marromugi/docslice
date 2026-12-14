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

// CacheDir returns the folder that keeps what was made from files: $DOCSLICE_CACHE, else ~/.docslice/cache.
func CacheDir() (string, error) {
	dir := os.Getenv("DOCSLICE_CACHE")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find where to keep the cache (give one with DOCSLICE_CACHE): %w", err)
		}
		dir = filepath.Join(home, ".docslice", "cache")
	}
	return filepath.Abs(dir)
}

// placeMark tells one path on the machine from another in a name in the cache, which every folder shares.
func placeMark(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(abs)))[:12], nil
}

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
	mark, err := placeMark(path)
	if err != nil {
		return "", err
	}
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	folder := filepath.Join(cache, fmt.Sprintf("%s-%d-%d-%s", name, st.ModTime().Unix(), st.Size(), mark))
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

// office runs LibreOffice with its own profile, so a conversion never touches the user's LibreOffice settings. The
// profile is the current folder's own: LibreOffice fails while another run holds the same one.
func office(cache string, args ...string) error {
	mark, err := placeMark(".")
	if err != nil {
		return err
	}
	cache = filepath.Join(cache, "office-"+mark)
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return err
	}
	conf, err := fontsConf(cache)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "soffice", append([]string{"-env:UserInstallation=file://" + filepath.Join(cache, "profile"), "--headless"}, args...)...)
	cmd.Env = append(os.Environ(), "FONTCONFIG_FILE="+conf)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("soffice %s: %w", strings.Join(args, " "), err)
	}
	return nil
}
