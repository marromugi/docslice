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
	d, from := clusters("ｶﾞ１ A")
	if string(d) != "ガ1A" || !reflect.DeepEqual(from, []int{0, 6, 10}) {
		t.Errorf("%q %v", string(d), from)
	}
}
