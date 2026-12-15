package flow

import (
	"reflect"
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

func TestALineJoinedFromPiecesRunsFromTheFirstToTheLast(t *testing.T) {
	a := &model.Line{ID: "p", Box: model.Box{X: 120, Y: 40, W: 80}, Ends: [2]model.Point{{X: 120, Y: 40}, {X: 200, Y: 40}},
		Path: []model.Point{{X: 120, Y: 40}, {X: 200, Y: 40}}, Arrow: [2]bool{true, false}, Group: "g1"}
	z := &model.Line{ID: "q", Box: model.Box{X: 200, Y: 40, W: 100, H: 100}, Ends: [2]model.Point{{X: 200, Y: 40}, {X: 300, Y: 140}},
		Path: []model.Point{{X: 200, Y: 40}, {X: 200, Y: 140}, {X: 300, Y: 140}}, Arrow: [2]bool{false, false}, Group: "g2"}
	b := &building{page: &model.Page{}, nodeOf: map[string]*node{}, joined: map[*model.Line]bool{}}
	got := b.nets([]*model.Line{a, z})
	if len(got) != 1 {
		t.Fatalf("%d lines, want one", len(got))
	}
	ln := got[0]
	path := []model.Point{{X: 120, Y: 40}, {X: 200, Y: 40}, {X: 200, Y: 140}, {X: 300, Y: 140}}
	if !reflect.DeepEqual(ln.Path, path) && !reflect.DeepEqual(ln.Path, reversed(path)) {
		t.Fatalf("path %v, want %v either way", ln.Path, path)
	}
	if ln.Ends != [2]model.Point{ln.Path[0], ln.Path[len(ln.Path)-1]} || ln.Box != model.Union([]model.Box{a.Box, z.Box}) || !b.joined[ln] {
		t.Errorf("%+v: ends not those of its path, box not both pieces', or not marked joined", ln)
	}
	from := 0
	if ln.Path[0] != path[0] {
		from = 1
	}
	if !ln.Arrow[from] || ln.Arrow[1-from] || ln.Group != map[int]string{0: "g1", 1: "g2"}[from] {
		t.Errorf("%+v: the arrow is not at the end of p, or the group is not that of the first piece", ln)
	}
}
