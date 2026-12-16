package ooxml

import (
	"strconv"
	"strings"
)

// CellImages returns the image part of each image placed in a cell, by the number a cell's vm attribute gives. Such a cell's own
// value is the error an older Excel shows.
func (z *Zip) CellImages() map[string]string {
	const metadata, rich = "xl/metadata.xml", "xl/richData/"
	out := map[string]string{}
	for _, part := range []string{metadata, rich + "rdrichvalue.xml", rich + "rdrichvaluestructure.xml", rich + "richValueRel.xml"} {
		if !z.Has(part) {
			return out
		}
	}
	named := func(n *Node, local string) (found []*Node) {
		for _, k := range n.Kids() {
			if k.Local == local {
				found = append(found, k)
			}
		}
		return found
	}
	number := func(list []*Node, at string) *Node {
		if i, err := strconv.Atoi(at); err == nil && i >= 0 && i < len(list) {
			return list[i]
		}
		return nil
	}
	meta := z.Tree(metadata)
	types := named(meta.Child("metadataTypes"), "metadataType")
	var future []*Node
	for _, f := range named(meta, "futureMetadata") {
		if f.AttrOr("name", "") == "XLRICHVALUE" {
			future = named(f, "bk")
		}
	}
	values := named(z.Tree(rich+"rdrichvalue.xml"), "rv")
	structures := named(z.Tree(rich+"rdrichvaluestructure.xml"), "s")
	pointers := named(z.Tree(rich+"richValueRel.xml"), "rel")
	rels := z.RelsOf(rich + "richValueRel.xml")
	for i, bk := range named(meta.Child("valueMetadata"), "bk") {
		for _, rc := range named(bk, "rc") {
			t, _ := strconv.Atoi(rc.AttrOr("t", "0"))
			if kind := number(types, strconv.Itoa(t-1)); kind == nil || kind.AttrOr("name", "") != "XLRICHVALUE" {
				continue
			}
			block := number(future, rc.AttrOr("v", ""))
			if block == nil {
				continue
			}
			var value *Node
			for _, ext := range named(block.Child("extLst"), "ext") {
				for _, rvb := range named(ext, "rvb") {
					value = number(values, rvb.AttrOr("i", ""))
				}
			}
			if value == nil {
				continue
			}
			fields := named(value, "v")
			for k, key := range named(number(structures, value.AttrOr("s", "")), "k") {
				if k >= len(fields) || !strings.HasSuffix(key.AttrOr("n", ""), "LocalImageIdentifier") {
					continue
				}
				if p := number(pointers, fields[k].Text); p != nil {
					id, _ := p.AttrNS(R, "id")
					if rel, ok := rels.ByID(id); ok {
						out[strconv.Itoa(i+1)] = rel.Target
					}
				}
			}
		}
	}
	return out
}
