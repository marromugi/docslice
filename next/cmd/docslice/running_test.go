package main

import (
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

func TestADocumentsRunningTextIsToldAndHeldAgainst(t *testing.T) {
	page := &model.Page{Number: 1, Width: 600, Height: 800, Document: true, Paragraphs: []model.Paragraph{
		{Frame: model.Box{X: 50, Y: 50, W: 200, H: 20}, Text: "１．背景", Style: "heading 1"},
		{Frame: model.Box{X: 50, Y: 400, W: 500, H: 20}, Text: "申請は窓口で受け付ける。"},
		{Frame: model.Box{X: 50, Y: 600, W: 100, H: 20}, Text: "枠の中", Owner: "7"},
	}}
	said := newView(page).inspect()
	if !strings.Contains(said, `style="heading 1">１．背景</p>`) || !strings.Contains(said, "申請は窓口で受け付ける。</p>") {
		t.Errorf("inspect: %s", said)
	}
	if strings.Contains(said, "枠の中") {
		t.Error("a shape's own text is told of as running text")
	}
	b := book{1, func(int) *model.Page { return page }}
	r := judge("# 背景\n<!-- from: p1 A6:L12 -->\n申請は郵送で受け付ける。\n", "", b, []int{1}, []int{1}, nil)
	if len(r.copied) != 1 || !strings.Contains(r.copied[0], "郵送") {
		t.Errorf("a word the file does not hold: %v", r.copied)
	}
	if len(r.none) != 2 || !strings.Contains(r.none[1], "申請は窓口で受け付ける。") {
		t.Errorf("left out: %v", r.none)
	}
}
