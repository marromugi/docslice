package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	slash "path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/marromugi/docslice/internal/review"
)

// A package is what is handed on from a work folder: the joined document, the files it names, and about.md and
// docslice.json, which tell what the folder records of the file and of each page. What only the agents and the screen
// use stays behind.

// packed is docslice.json.
type packed struct {
	Source packedSource `json:"source"`
	Packed string       `json:"packed"`
	Pages  []packedPage `json:"pages"`
}

type packedSource struct {
	Name   string `json:"name"`
	Size   int64  `json:"size,omitempty"`
	SHA256 string `json:"sha256,omitempty"`
}

type packedPage struct {
	N        int    `json:"n"`
	Name     string `json:"name,omitempty"`
	Hidden   bool   `json:"hidden,omitempty"`
	Document bool   `json:"document"`
	Without  string `json:"without,omitempty"` // why there is no document, as the folder records it
}

// pack writes the package of a work folder to out: a zip when out ends in .zip, a folder otherwise. With pictures it
// holds how each page looks, and with source the file itself. It packs nothing while a comment has no answer, or while
// the joined document is older than what it was joined from.
func pack(w review.Work, out string, pictures, source bool, now time.Time) error {
	pages, err := w.Pages()
	if err != nil {
		return err
	}
	if len(pages) == 0 {
		return fmt.Errorf("%s に、ページの一覧が無い。docslice pages FILE -o WORK で開いた作業フォルダを渡す", w)
	}
	said, n, err := w.Unanswered()
	if err != nil {
		return err
	}
	if n > 0 {
		return fmt.Errorf("返事をしていないコメントが %d 件あるので、まとめない。どれにも docslice answer で返事を残し、docslice join WORK でつなぎ直してから、もう一度まとめる\n\n%s", n, said)
	}
	whole, err := os.Stat(w.Whole())
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s が無い。先に docslice join WORK でつなぐ", w.Whole())
	} else if err != nil {
		return err
	}
	files := map[string][]byte{}
	doc, err := os.ReadFile(w.Whole())
	if err != nil {
		return err
	}
	files["document.md"] = doc
	if err := named(string(w), string(doc), files); err != nil {
		return err
	}

	record := packed{Packed: now.UTC().Format(time.RFC3339)}
	for _, p := range pages {
		page := packedPage{N: p.N, Name: p.Name, Hidden: p.Hidden}
		for _, made := range []string{w.Document(p.N), w.Left(p.N)} {
			if at, err := os.Stat(made); err == nil && at.ModTime().After(whole.ModTime()) {
				return fmt.Errorf("%s は、つないだ後に変わった。docslice join WORK でつなぎ直してから、もう一度まとめる", made)
			} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
		if _, err := os.Stat(w.Document(p.N)); err == nil {
			page.Document = true
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		} else if page.Without, err = absence(w, p); err != nil {
			return err
		}
		record.Pages = append(record.Pages, page)
		if !pictures {
			continue
		}
		look, err := os.ReadFile(w.Picture(p.N))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		files[fmt.Sprintf("pages/p%d.png", p.N)] = look
	}

	file, err := w.Source()
	if err != nil {
		return err
	}
	if file == "" {
		return fmt.Errorf("%s に、元の資料の記録（source.json）が無い", w)
	}
	record.Source.Name = filepath.Base(file)
	data, err := os.ReadFile(file)
	switch {
	case err == nil:
		sum := sha256.Sum256(data)
		record.Source.Size, record.Source.SHA256 = int64(len(data)), hex.EncodeToString(sum[:])
		if source {
			files["source/"+record.Source.Name] = data
		}
	case source || !errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("元の資料 %s が読めない: %w", file, err)
	}

	files["about.md"] = []byte(about(record, files))
	if files["docslice.json"], err = json.MarshalIndent(record, "", "  "); err != nil {
		return err
	}
	files["docslice.json"] = append(files["docslice.json"], '\n')
	if strings.EqualFold(filepath.Ext(out), ".zip") {
		return packZip(out, strings.TrimSuffix(filepath.Base(out), filepath.Ext(out)), files, now)
	}
	return packFolder(out, files)
}

// unwrittenPages say, for each page with no document, what join put in its place, without the comment's marks.
func unwrittenPages(w review.Work) ([]string, error) {
	pages, err := w.Pages()
	if err != nil {
		return nil, err
	}
	var out []string
	for _, p := range pages {
		if _, err := os.Stat(w.Document(p.N)); err == nil {
			continue
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		mark, err := unwritten(w, p)
		if err != nil {
			return nil, err
		}
		out = append(out, strings.TrimSuffix(strings.TrimPrefix(mark, "<!-- "), " -->"))
	}
	return out, nil
}

// named reads the files a text names, and those an HTML file among them names, from where the text lies.
func named(dir, text string, files map[string][]byte) error {
	for _, m := range fileLink.FindAllStringSubmatch(text, -1) {
		u, err := url.Parse(m[2] + m[5])
		if err != nil || u.Scheme != "" || u.Host != "" || u.Path == "" || slash.IsAbs(u.Path) || !filepath.IsLocal(filepath.FromSlash(u.Path)) {
			continue
		}
		name := slash.Clean(u.Path)
		if _, ok := files[name]; ok {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("文書が示すファイル %s が無い。docslice join WORK でつなぎ直す", name)
		} else if err != nil {
			return err
		}
		files[name] = data
		if strings.EqualFold(slash.Ext(name), ".html") {
			if err := named(dir, string(data), files); err != nil {
				return err
			}
		}
	}
	return nil
}

// about is about.md: what the package holds, and what the work folder records of the file and its pages.
func about(r packed, files map[string][]byte) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", r.Source.Name)
	b.WriteString("- `document.md`: 資料を読み取ってまとめた文書\n")
	b.WriteString("- `docslice.json`: この about.md の中身を、機械で読める形にしたもの\n")
	if hasPrefix(files, "pages/") {
		b.WriteString("- `pages/`: 元のページの見た目\n")
	}
	if hasPrefix(files, "source/") {
		fmt.Fprintf(&b, "- `source/%s`: 元の資料\n", r.Source.Name)
	}
	b.WriteString("\n")
	if r.Source.SHA256 != "" {
		fmt.Fprintf(&b, "元の資料: %s（%d バイト、SHA-256 %s）\n\n", r.Source.Name, r.Source.Size, r.Source.SHA256)
	} else {
		fmt.Fprintf(&b, "元の資料: %s（まとめた時に、元の場所に無かった）\n\n", r.Source.Name)
	}
	fmt.Fprintf(&b, "まとめた日時: %s\n\n", r.Packed)
	b.WriteString("## ページ\n\n| ページ | 名前 | 文書 |\n|---|---|---|\n")
	for _, p := range r.Pages {
		state := "あり"
		if !p.Document {
			state = "なし"
			if p.Without != "" {
				state += "（" + p.Without + "）"
			}
		} else if p.Hidden {
			state += "（非表示のページ）"
		}
		fmt.Fprintf(&b, "| p%d | %s | %s |\n", p.N, strings.ReplaceAll(p.Name, "|", `\|`), state)
	}
	b.WriteString("\n文書の無いページは、`document.md` のその位置に `<!-- pN …: 文書なし -->` が入っている。\n")
	b.WriteString("文書の中の `<!-- from: p1 B3:F4 -->` は、その言葉を取った元の資料の場所（ページと、シートならセルの番地）。\n")
	return b.String()
}

func hasPrefix(files map[string][]byte, prefix string) bool {
	for name := range files {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// packFolder writes the files into a folder that is not there yet, or is empty.
func packFolder(out string, files map[string][]byte) error {
	if have, err := os.ReadDir(out); err == nil && len(have) > 0 {
		return fmt.Errorf("%s はもうあって、空でない。別の場所にする", out)
	}
	for name, data := range files {
		at := filepath.Join(out, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(at, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// packZip writes the files into a zip, under one folder named top, and puts it at out only once it is whole.
func packZip(out, top string, files map[string][]byte, now time.Time) error {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, name := range names {
		f, err := z.CreateHeader(&zip.FileHeader{Name: top + "/" + name, Method: zip.Deflate, Modified: now})
		if err != nil {
			return err
		}
		if _, err := f.Write(files[name]); err != nil {
			return err
		}
	}
	if err := z.Close(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(out), ".pack-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(buf.Bytes()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), out)
}
