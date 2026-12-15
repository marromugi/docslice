package draw

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// LibreOffice is the office program run as `soffice`. It plays every role.
type LibreOffice struct {
	profile string        // the folder its PDFs are made with the profile and font settings of; "" for the cache
	limit   time.Duration // how long making a PDF may take; 0 for as long as any run
}

var (
	_ PDFMaker    = LibreOffice{}
	_ ChartDrawer = LibreOffice{}
	_ EMFDrawer   = LibreOffice{}
)

// NewLibreOffice returns the drawer of LibreOffice's PDF, or an error naming the program it lacks.
func NewLibreOffice() (*Printed, error) {
	for _, tool := range []string{"soffice", "pdftoppm", "pdftotext", "pdfinfo"} {
		if _, err := exec.LookPath(tool); err != nil {
			return nil, fmt.Errorf("the libreoffice drawer needs `%s` on PATH (LibreOffice and poppler)", tool)
		}
	}
	return &Printed{LibreOffice{}}, nil
}

func (LibreOffice) Name() string { return "libreoffice" }

func (LibreOffice) Product() string { return "LibreOffice" }

func (l LibreOffice) PDF(src, out string) error {
	cache, limit := l.profile, l.limit
	if cache == "" {
		var err error
		if cache, err = CacheDir(); err != nil {
			return err
		}
	}
	if limit == 0 {
		limit = running
	}
	folder := filepath.Dir(out)
	if err := officeWithin(limit, cache, "--convert-to", "pdf", "--outdir", folder, src); err != nil {
		return err
	}
	made := filepath.Join(folder, strings.TrimSuffix(filepath.Base(src), filepath.Ext(src))+".pdf") // soffice names it after the file
	if _, err := os.Stat(made); errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("soffice %w", ErrNoPDF)
	} else if err != nil {
		return err
	}
	if made != out {
		return os.Rename(made, out)
	}
	return nil
}

// ChartPictures has LibreOffice write the workbook as a web page, whose pictures are the charts': it names no chart
// in what it writes, and the page keeps the order of the sheets.
func (LibreOffice) ChartPictures(book, folder string) ([]string, error) {
	cache, err := CacheDir()
	if err != nil {
		return nil, err
	}
	office(cache, "--convert-to", "html", "--outdir", folder, book) // no page made is no chart drawn, seen just below
	text, err := os.ReadFile(filepath.Join(folder, strings.TrimSuffix(filepath.Base(book), filepath.Ext(book))+".html"))
	if err != nil {
		return nil, nil
	}
	files := []string{}
	for _, name := range webPictures(strings.ToValidUTF8(string(text), "")) {
		files = append(files, filepath.Join(folder, name))
	}
	return files, nil
}

var fontDirs = []string{"/System/Library/Fonts", "/System/Library/Fonts/Supplemental", "/Library/Fonts", "~/Library/Fonts",
	"/usr/share/fonts", "/usr/local/share/fonts"}

// standIns: fonts a Japanese office file names that a machine may lack, and the one to draw with instead.
var standIns = [][2]string{{"メイリオ", "Hiragino Sans"}, {"Meiryo", "Hiragino Sans"}, {"Meiryo UI", "Hiragino Sans"}, {"ＭＳ Ｐゴシック", "Hiragino Sans"},
	{"MS PGothic", "Hiragino Sans"}, {"ＭＳ ゴシック", "Hiragino Sans"}, {"MS Gothic", "Hiragino Sans"}, {"游ゴシック", "Hiragino Sans"},
	{"Yu Gothic", "Hiragino Sans"}, {"ＭＳ Ｐ明朝", "Hiragino Mincho ProN"}, {"ＭＳ 明朝", "Hiragino Mincho ProN"}, {"MS Mincho", "Hiragino Mincho ProN"}}

// elsewhere: what to draw with where a stand-in is not installed either.
var elsewhere = map[string]string{"Hiragino Sans": "Noto Sans CJK JP", "Hiragino Mincho ProN": "Noto Serif CJK JP"}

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

// running is how long one run of LibreOffice is given.
const running = 600 * time.Second

// office runs LibreOffice with its own profile, so a conversion never touches the user's LibreOffice settings.
func office(cache string, args ...string) error {
	return officeWithin(running, cache, args...)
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
