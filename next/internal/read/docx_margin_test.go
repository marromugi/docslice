package read_test

import (
	"strings"
	"testing"

	"github.com/marromugi/docslice/internal/model"
)

// field is a field written in runs, as Word writes one.
func field(code, result string) string {
	char := func(kind string) string { return `<w:r><w:fldChar w:fldCharType="` + kind + `"/></w:r>` }
	return char("begin") + `<w:r><w:instrText>` + code + `</w:instrText></w:r>` + char("separate") + run(result) + char("end")
}

func TestDocxFooterIsFoundWhateverItsFieldsCameTo(t *testing.T) {
	for _, c := range []struct {
		what, foot string
		words      []model.BoxText
		text       string
		number     model.Box
	}{
		{"alone", par(field(" PAGE ", "1")), []model.BoxText{w("12", 300, 770)}, "12", box(300, 770, 20, 16)},
		{"with a switch", par(field(`page \* MERGEFORMAT`, "1")), []model.BoxText{w("12", 300, 770)}, "12", box(300, 770, 20, 16)},
		{"with a switch beside it", par(field(`PAGE\* MERGEFORMAT`, "1")), []model.BoxText{w("12", 300, 770)}, "12", box(300, 770, 20, 16)},
		{"roman", par(field("PAGE", "i")), []model.BoxText{w("viii", 300, 770)}, "viii", box(300, 770, 40, 16)},
		{"of how many", par(field("PAGE", "1"), run(" / "), field("NUMPAGES", "9")), []model.BoxText{w("12", 300, 770), w("/", 330, 770), w("250", 350, 770)}, "12 / 250", box(300, 770, 80, 16)},
		{"with letters", par(run("第"), field("PAGE", "1"), run("頁")), []model.BoxText{w("第", 290, 770), w("12", 300, 770), w("頁", 320, 770)}, "第 12 頁", box(300, 770, 20, 16)},
		{"letters after", par(field("PAGE", "1"), run("(案)+")), []model.BoxText{w("12", 300, 770), w("(案)+", 320, 770)}, "12 (案)+", box(300, 770, 20, 16)},
		{"with a date", par(run("印刷日"), field("DATE", "1月1日"), run("版"), field("PAGE", "1")), []model.BoxText{w("印刷日", 50, 770), w("12月14日", 90, 770), w("版", 160, 770), w("3", 300, 770)}, "印刷日 12月14日 版 3", box(300, 770, 10, 16)},
		{"a field in another", par(field("IF "+`</w:instrText></w:r>`+field("PAGE", "1")+`<w:r><w:instrText>`, "業務の手引き"), run("の")), []model.BoxText{w("業務の手引きの", 50, 770)}, "業務の手引きの", model.Box{}},
	} {
		r := openDocx(t, par(run("最初の頁の本文")), drawnAs{{words: append([]model.BoxText{w("最初の頁の本文", 50, 100)}, c.words...)}}, map[string]string{"footer1": "ftr|" + c.foot})
		pg := pageOf(t, r, 1)
		if len(pg.BackdropTexts) != 1 || pg.BackdropTexts[0].Text != c.text {
			t.Errorf("%s: backdrop %+v, want %q", c.what, pg.BackdropTexts, c.text)
		}
		var want []model.Box
		if c.number.W > 0 {
			want = []model.Box{c.number}
		}
		same(t, c.what, pg.PageNumberBoxes, want)
	}
}

func TestDocxHeaderAndFooterAreEachLookedForAtTheirOwnEnd(t *testing.T) {
	head, foot := "hdr|"+par(run("業務の手引き")), "ftr|"+par(run("業務の手引き"))+par(run("総務省"))
	words := []model.BoxText{w("業務の手引き", 50, 20), w("最初の頁の本文", 50, 100), w("業務の手引き", 50, 750), w("総務省", 50, 775)}
	r := openDocx(t, par(run("最初の頁の本文")), drawnAs{{words: words}}, map[string]string{"header1": head, "header2": head, "footer1": foot})
	same(t, "both", pageOf(t, r, 1).BackdropTexts, []model.BoxText{{Box: box(50, 20, 60, 16), Text: "業務の手引き"}, {Box: box(50, 750, 60, 16), Text: "業務の手引き"}, {Box: box(50, 775, 30, 16), Text: "総務省"}})
	r = openDocx(t, par(run("最初の頁の本文")), drawnAs{{words: words[1:]}}, map[string]string{"header1": head})
	same(t, "a header's words at the foot", len(pageOf(t, r, 1).BackdropTexts), 0)
	same(t, "boxes", len(pageOf(t, r, 1).Backdrop), 0)
}

func TestDocxWordsAmongTheBodyAreNotTheHeaders(t *testing.T) {
	r := openDocx(t, par(run("最初の頁の本文"))+par(run("最後の頁の本文")), drawnAs{{words: []model.BoxText{w("最初の頁の本文", 50, 60), w("手引き", 400, 400), w("最後の頁の本文", 50, 700)}}},
		map[string]string{"header1": "hdr|" + par(run("手引き")), "footer1": "ftr|" + par(run("手引き"))})
	same(t, "backdrop", len(pageOf(t, r, 1).Backdrop), 0)
}

func TestDocxHeaderTextHiddenByItsStyleIsNotLookedFor(t *testing.T) {
	r := openDocx(t, par(run("最初の頁の本文")), drawnAs{{words: []model.BoxText{w("手引き", 50, 20), w("最初の頁の本文", 50, 100)}}}, map[string]string{
		"styles": "styles|" + styled("Hid", "", "", `<w:vanish/>`), "header1": "hdr|" + par(`<w:r><w:rPr><w:rStyle w:val="Hid"/></w:rPr><w:t>秘</w:t></w:r>`, run("手引き"))})
	same(t, "backdrop", len(pageOf(t, r, 1).BackdropTexts), 1)
}

func TestDocxPictureAtTheEdgeIsTheHeadersOnlyWhenOneHasAPicture(t *testing.T) {
	old := par(`<w:r><w:pict><v:shape style="width:75pt;height:30pt"><v:imagedata r:id="x"/></v:shape></w:pict></w:r>`)
	plain := "hdr|" + par(run("手引き"))
	for what, c := range map[string]struct {
		more map[string]string
		want int
	}{
		"none": {map[string]string{"header1": plain}, 0}, "older drawing": {map[string]string{"footer1": "ftr|" + old}, 1}, "one of two": {map[string]string{"header1": "hdr|" + old, "header2": plain}, 1},
	} {
		r := openDocx(t, par(run("最初の頁の本文")), drawnAs{{words: []model.BoxText{w("最初の頁の本文", 50, 100)}, pictures: []model.Box{box(50, 740, 100, 40), box(50, 300, 100, 40)}}}, c.more)
		got := pageOf(t, r, 1).Backdrop
		same(t, what, len(got), c.want)
		if c.want == 1 && got[0] != box(50, 740, 100, 40) {
			t.Errorf("%s: %+v", what, got)
		}
	}
	r := openDocx(t, par(run("最初の頁の本文"))+par(inline(100, 40, picture(""))), drawnAs{{words: []model.BoxText{w("最初の頁の本文", 50, 100)}, pictures: []model.Box{box(50, 740, 100, 40)}}}, map[string]string{"header1": "hdr|" + old})
	if got := pageOf(t, r, 1); len(got.Backdrop) != 0 || got.Shapes[0].Guessed {
		t.Errorf("the body's own picture: backdrop %+v, shapes %+v", got.Backdrop, got.Shapes)
	}
}

func TestDocxHeaderOfWordsApart(t *testing.T) {
	r := openDocx(t, par(run("最初の頁の本文")), drawnAs{{words: []model.BoxText{w("業務の", 50, 20), w("手引き", 100, 20), w("最初の頁の本文", 50, 100)}}}, map[string]string{"header1": "hdr|" + par(run(strings.Join([]string{"業務の", "手引き"}, "　")))})
	same(t, "backdrop", pageOf(t, r, 1).BackdropTexts, []model.BoxText{{Box: box(50, 20, 80, 16), Text: "業務の 手引き"}})
}
