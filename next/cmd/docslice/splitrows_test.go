package main

import (
	"reflect"
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

// Tables written under their own marks are told when they hold the same rows of a sheet; a passage that is no table is not.
func TestTablesThatSplitRowsAreTold(t *testing.T) {
	page := sheetWithBoxes().page
	b := book{1, func(int) *model.Page { return page }}
	doc := "<!-- from: p1 A3 -->\n<table><tr><td>番号</td></tr></table>\n\n" +
		"<!-- from: p1 B3:D3 -->\n<!-- 注 -->\n| 7 |\n|---|\n\n" +
		"<!-- from: p1 A1:D1 -->\n<table><tr><td>申請書</td></tr></table>\n\n" +
		"<!-- from: p1 C3 -->\n文\n"
	if got, want := splitRows(doc, b), []string{"p1 A3 と p1 B3:D3（行 3）"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// render draws beside a document only into another folder, so the picture of its page is kept.
func TestRenderKeepsThePictureBesideTheDocument(t *testing.T) {
	if besideDocument("w/p4/document.md", "w/p4/") == nil || besideDocument("w/p4/document.md", "w/p4/work/render") != nil {
		t.Error("render is let into the document's folder, or kept out of another")
	}
}
