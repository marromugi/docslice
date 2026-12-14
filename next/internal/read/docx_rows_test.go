package read_test

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

// Each cell's words are on the page that draws them, however the rows wrap and wherever the page ends, even where the
// next text is the last label again.
func TestDocxRowsAreOnThePagesThatDrawThem(t *testing.T) {
	for seed := range 150 {
		r := rand.New(rand.NewSource(int64(seed)))
		drawn := drawnAs{{}, {}}
		y, page, line, ends := 50.0, 0, 0, 2+r.Intn(5)
		draw := func(x float64, words []string) {
			for _, word := range words {
				width := 6 * float64(len(word))
				drawn[page].words = append(drawn[page].words, model.BoxText{Text: word, Box: model.Box{X: x, Y: y, W: width, H: 15}})
				x += width + 3
			}
		}
		rows, label := "", ""
		var want [2][][]string
		for range 2 + r.Intn(2) {
			var cells [2][]string
			for c := range cells {
				for range 1 + r.Intn(6) {
					n := r.Intn(200) // no letter that begins a word is inside another
					cells[c] = append(cells[c], fmt.Sprintf("%c%c%c", 'a'+n%8, 'i'+n/8%8, 'q'+n/64))
				}
			}
			var on [2][2][]string
			for from := 0; from < max(len(cells[0]), len(cells[1])); from += 2 {
				if line == ends {
					page, y = 1, 50
				}
				for c, words := range cells {
					words = words[min(from, len(words)):min(from+2, len(words))]
					draw(57+200*float64(c), words)
					on[page][c] = append(on[page][c], words...)
				}
				line, y = line+1, y+18
			}
			label = strings.Join(cells[0], " ")
			rows += row(cell(pars(label)), cell(pars(strings.Join(cells[1], " "))))
			for p, cells := range on {
				if len(cells[0])+len(cells[1]) > 0 {
					want[p] = append(want[p], []string{strings.Join(cells[0], " "), strings.Join(cells[1], " ")})
				}
			}
		}
		page, y = 1, y+30
		draw(50, strings.Fields(label))
		doc := openDocx(t, grid(rows)+pars(label), drawn, nil)
		for p := range want {
			var got [][]string
			for _, table := range pageOf(t, doc, p+1).Tables {
				got = append(got, table.Rows...)
			}
			same(t, fmt.Sprintf("seed %d, page %d", seed, p+1), got, want[p])
		}
	}
}
