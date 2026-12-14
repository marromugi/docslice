package paging

import (
	"reflect"
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

// line lays words out left to right on one line at y, each 10 wide.
func line(y float64, words ...string) []model.BoxText {
	out := make([]model.BoxText, len(words))
	for i, w := range words {
		out[i] = model.BoxText{Box: model.Box{X: float64(i * 10), Y: y, W: 10, H: 10}, Text: w}
	}
	return out
}

func page(lines ...[]model.BoxText) []model.BoxText {
	var out []model.BoxText
	for _, l := range lines {
		out = append(out, l...)
	}
	return out
}

func TestAParagraphAcrossAPageBreakIsSplitWhereThePageTurns(t *testing.T) {
	text := "住民の異動を届け出る時は、窓口で本人であることを確かめる。"
	pages := [][]model.BoxText{
		page(line(0, "届出の受付"), line(20, "住民の異動を届け出る時は、"), line(800, "1", "/", "2")),
		page(line(0, "住民記録", "標準仕様書"), line(20, "窓口で本人であることを確かめる。")),
	}
	got := Find([]Paragraph{{Text: "届出の受付"}, {Text: text}}, pages)[1]
	if got.Hits != got.Length {
		t.Fatalf("found %d of %d", got.Hits, got.Length)
	}
	if len(got.Parts) != 2 {
		t.Fatalf("parts %+v, want one on each page", got.Parts)
	}
	first, second := got.Parts[0], got.Parts[1]
	if first.Page != 0 || second.Page != 1 {
		t.Errorf("pages %d, %d", first.Page, second.Page)
	}
	if text[first.Start:first.End] != "住民の異動を届け出る時は、" || text[second.Start:second.End] != "窓口で本人であることを確かめる。" {
		t.Errorf("split as %q | %q", text[first.Start:first.End], text[second.Start:second.End])
	}
	if !reflect.DeepEqual(first.Words, []int{1}) || !reflect.DeepEqual(second.Words, []int{2}) {
		t.Errorf("words %v, %v: the page number and the header are not the paragraph's", first.Words, second.Words)
	}
	if first.Hits != 13 || second.Hits != 16 {
		t.Errorf("hits %d, %d", first.Hits, second.Hits)
	}
	if first.Box != (model.Box{X: 0, Y: 20, W: 10, H: 10}) {
		t.Errorf("box on the first page %+v", first.Box)
	}
}

func TestTableOfContentsLeadersAreNotLookedFor(t *testing.T) {
	pages := [][]model.BoxText{page(line(0, "第1章", "総則", "……………………", "3"), line(20, "1.1", "目的", "........", "3"))}
	got := Find([]Paragraph{{Text: "第1章 総則\t3"}, {Text: "1.1 目的\t3"}}, pages)
	for i, f := range got {
		if f.Hits != f.Length || len(f.Parts) != 1 {
			t.Errorf("entry %d: found %d of %d in %d parts", i, f.Hits, f.Length, len(f.Parts))
		}
	}
	if w := got[1].Parts[0].Words; !reflect.DeepEqual(w, []int{4, 5, 7}) {
		t.Errorf("second entry's words %v, want its number, title and page number, not the leaders", w)
	}
}

func TestAListNumberOnlyTheDrawingHasIsLeftOut(t *testing.T) {
	pages := [][]model.BoxText{page(line(0, "2.2.1", "住民記録の範囲"), line(20, "（1）", "対象とする者"))}
	got := Find([]Paragraph{{Text: "住民記録の範囲"}, {Text: "対象とする者"}}, pages)
	if got[0].Ratio() != 1 || got[1].Ratio() != 1 {
		t.Fatalf("ratios %v, %v", got[0].Ratio(), got[1].Ratio())
	}
	if !reflect.DeepEqual(got[0].Parts[0].Words, []int{1}) || !reflect.DeepEqual(got[1].Parts[0].Words, []int{3}) {
		t.Errorf("words %v, %v: the numbers are the drawer's, not the paragraphs'", got[0].Parts[0].Words, got[1].Parts[0].Words)
	}
}

func TestAFigureNumberTheDrawerCountedAgainIsFoundAllButTheNumber(t *testing.T) {
	text := "図 ２１ 業務の流れ"
	pages := [][]model.BoxText{page(line(0, "図２-4", "業務の流れ"), line(20, "次の手順で行う。"))}
	got := Find([]Paragraph{{Text: text}, {Text: "次の手順で行う。"}}, pages)
	if got[0].Length != 8 || got[0].Hits != 7 {
		t.Errorf("found %d of %d, want all but the number counted again", got[0].Hits, got[0].Length)
	}
	if !reflect.DeepEqual(got[0].Parts[0].Words, []int{0, 1}) {
		t.Errorf("words %v", got[0].Parts[0].Words)
	}
	if got[1].Ratio() != 1 || got[1].Parts[0].Words[0] != 2 {
		t.Errorf("the paragraph after it: %+v", got[1])
	}
}

func TestTableCellsDrawnInAnotherOrderAreEachFound(t *testing.T) {
	// The docx reads the row's cells left to right; the drawing reads the taller right cell first.
	pages := [][]model.BoxText{page(line(0, "異動の届出を受け付けた日"), line(10, "届出日"), line(30, "本文はここから続く。"))}
	paras := []Paragraph{{Text: "届出日"}, {Text: "異動の届出を受け付けた日"}, {Text: "本文はここから続く。"}}
	got := Find(paras, pages)
	for i, want := range []int{1, 0, 2} {
		if got[i].Ratio() != 1 || !reflect.DeepEqual(got[i].Parts[0].Words, []int{want}) {
			t.Errorf("paragraph %d: %+v, want word %d", i, got[i], want)
		}
	}
}

// Two floating paragraphs with the same short text are found at the same words: nothing tells them apart. Flow
// paragraphs are told apart by their order.
func TestTwoIdenticalShortTextsKnownLimit(t *testing.T) {
	pages := [][]model.BoxText{page(line(0, "実装しないとした要求"), line(20, "説明"), line(40, "実装しないとした要求"))}
	float := Find([]Paragraph{{Text: "実装しないとした要求", Float: true}, {Text: "実装しないとした要求", Float: true}}, pages)
	if !reflect.DeepEqual(float[0].Parts, float[1].Parts) {
		t.Errorf("floating: %+v and %+v; if these now differ, the limit is gone and this test should say so", float[0].Parts, float[1].Parts)
	}
	flow := Find([]Paragraph{{Text: "実装しないとした要求"}, {Text: "説明"}, {Text: "実装しないとした要求"}}, pages)
	if flow[0].Parts[0].Words[0] != 0 || flow[2].Parts[0].Words[0] != 2 {
		t.Errorf("flow: %+v and %+v", flow[0].Parts, flow[2].Parts)
	}
}

func TestATextNotDrawnHasNoParts(t *testing.T) {
	pages := [][]model.BoxText{page(line(0, "別の文"))}
	got := Find([]Paragraph{{Text: "描かれていない段落"}, {Text: " \t"}}, pages)
	if got[0].Parts != nil || got[0].Hits != 0 || got[0].Length != 9 {
		t.Errorf("not drawn: %+v", got[0])
	}
	if got[1].Parts != nil || got[1].Length != 0 || got[1].Ratio() != 0 {
		t.Errorf("only white space: %+v", got[1])
	}
}

func TestCharactersNFKCJoinsMapBackToTheBytesTheyCameFrom(t *testing.T) {
	for _, c := range []struct {
		text, folded string
		from         []int
	}{
		{"ｶﾞ１ A", "ガ1A", []int{0, 6, 10}},
		{"xb\u0301\u0323y", "xḅ\u0301y", []int{0, 1, 1, 6}}, // the later mark joins the letter, the earlier stays after it
		{"n\u0302\u0323", "ṇ\u0302", []int{0, 0}},
		{"ﾊ\u0301\u3099", "バ\u0301", []int{0, 0}},
		{"a\xffb", "a\uFFFDb", []int{0, 1, 2}},
	} {
		d, from := clusters(c.text)
		if string(d) != c.folded || string(d) != string(fold(c.text)) || !reflect.DeepEqual(from, c.from) {
			t.Errorf("%q: %q %v, want %q %v", c.text, string(d), from, c.folded, c.from)
		}
	}
}

func TestAHeaderIsFoundOnEachPageWhenEachPageIsGivenAlone(t *testing.T) {
	header := []Paragraph{{Text: "住民記録標準仕様書", Float: true}}
	pages := [][]model.BoxText{page(line(0, "住民記録", "標準仕様書"), line(20, "本文")), page(line(0, "住民記録", "標準仕様書"), line(20, "続き"))}
	if got := Find(header, pages)[0].Parts; len(got) != 1 {
		t.Errorf("all pages at once: %+v, want the header once", got)
	}
	for i := range pages {
		got := Find(header, pages[i:i+1])[0]
		if got.Ratio() != 1 || !reflect.DeepEqual(got.Parts[0].Words, []int{0, 1}) {
			t.Errorf("page %d alone: %+v", i, got)
		}
	}
}

func TestTextThatIsNotUTF8IsLookedForWithoutAPanic(t *testing.T) {
	for _, text := range []string{"\xff", "ab\xff", "住民\xe4"} {
		Find([]Paragraph{{Text: text}}, [][]model.BoxText{line(0, "abc")})
	}
}

func TestTheHeadOfAParagraphNotFoundStaysInItsFirstPart(t *testing.T) {
	text := "※注記：届出は本人が行う。"
	got := Find([]Paragraph{{Text: text}}, [][]model.BoxText{page(line(0, "届出は本人が行う。"))})[0]
	if len(got.Parts) != 1 || got.Parts[0].Start != 0 || got.Parts[0].End != len(text) {
		t.Errorf("%+v, want one part over the whole text", got.Parts)
	}
}

func TestAOneCharacterParagraphIsFoundAtTheFirstWord(t *testing.T) {
	got := Find([]Paragraph{{Text: "A"}}, [][]model.BoxText{page(line(0, "A", "B"))})[0]
	if got.Ratio() != 1 || len(got.Parts) != 1 || !reflect.DeepEqual(got.Parts[0].Words, []int{0}) {
		t.Errorf("%+v", got)
	}
}

// A character not drawn is looked for only so far ahead: the 1 of a figure number counted again is not taken from a
// later paragraph.
func TestACharacterNotDrawnIsNotTakenFromFarAhead(t *testing.T) {
	pages := [][]model.BoxText{page(line(0, "図２-4", "業務の流れ"), line(20, "住民基本台帳の事務は市区町村が行い、届出の受付から証明書の交付までを含む。"), line(40, "第1項"))}
	got := Find([]Paragraph{{Text: "図 ２１ 業務の流れ"}}, pages)[0]
	if got.Hits != 7 || !reflect.DeepEqual(got.Parts[0].Words, []int{0, 1}) {
		t.Errorf("%+v", got)
	}
}

// A flow paragraph found only in small part does not move where the next flow paragraph is looked for.
func TestAFlowParagraphFoundInSmallPartLeavesTheFlowWhereItWas(t *testing.T) {
	pages := [][]model.BoxText{page(line(0, "次の文"), line(20, "説明"), line(40, "あいうえおかきく"), line(60, "次の文"))}
	got := Find([]Paragraph{{Text: "あいうえおかきくけこさしすせそたちつてとなにぬねのはひふ"}, {Text: "次の文"}}, pages)
	if got[0].Ratio() >= flowShare {
		t.Fatalf("first paragraph found %v", got[0].Ratio())
	}
	if got[1].Parts[0].Words[0] != 0 {
		t.Errorf("next paragraph at word %d, want 0", got[1].Parts[0].Words[0])
	}
}
