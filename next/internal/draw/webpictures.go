package draw

import (
	"html"
	"strings"
)

// webPictures returns the files of the pictures in a web page, in the page's order.
func webPictures(page string) []string {
	var found []string
	for pos := 0; pos < len(page); {
		lt := strings.IndexByte(page[pos:], '<')
		if lt < 0 {
			break
		}
		pos += lt
		if strings.HasPrefix(page[pos:], "<!--") {
			end := strings.Index(page[pos:], "-->")
			if end < 0 {
				break
			}
			pos += end + 3
			continue
		}
		tag, attrs, next, ok := startTag(page, pos)
		if !ok {
			pos++
			continue
		}
		pos = next
		switch tag {
		case "script", "style": // what they hold is not markup
			end := strings.Index(strings.ToLower(page[pos:]), "</"+tag)
			if end < 0 {
				return found
			}
			pos += end
		case "img":
			found = append(found, attrs["src"])
		}
	}
	return found
}

func isLetter(b byte) bool { return 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z' }

func isBlank(b byte) bool { return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f' }

// startTag reads the start tag at pos: its name and attributes in lower case, and where it ends.
func startTag(page string, pos int) (tag string, attrs map[string]string, next int, ok bool) {
	i := pos + 1
	if i >= len(page) || !isLetter(page[i]) {
		return "", nil, 0, false
	}
	start := i
	for i < len(page) && !isBlank(page[i]) && page[i] != '/' && page[i] != '>' {
		i++
	}
	tag, attrs = strings.ToLower(page[start:i]), map[string]string{}
	for {
		for i < len(page) && (isBlank(page[i]) || page[i] == '/') {
			i++
		}
		if i >= len(page) {
			return "", nil, 0, false
		}
		if page[i] == '>' {
			return tag, attrs, i + 1, true
		}
		start = i
		for i < len(page) && !isBlank(page[i]) && page[i] != '=' && page[i] != '>' && page[i] != '/' {
			i++
		}
		if i == start { // a stray "="
			i++
			continue
		}
		name, value := strings.ToLower(page[start:i]), ""
		for i < len(page) && isBlank(page[i]) {
			i++
		}
		if i < len(page) && page[i] == '=' {
			i++
			for i < len(page) && isBlank(page[i]) {
				i++
			}
			if i < len(page) && (page[i] == '"' || page[i] == '\'') {
				end := strings.IndexByte(page[i+1:], page[i])
				if end < 0 {
					return "", nil, 0, false
				}
				value, i = page[i+1:i+1+end], i+end+2
			} else {
				start = i
				for i < len(page) && !isBlank(page[i]) && page[i] != '>' {
					i++
				}
				value = page[start:i]
			}
		}
		attrs[name] = html.UnescapeString(value)
	}
}
