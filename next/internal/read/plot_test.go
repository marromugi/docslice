package read

import (
	"archive/zip"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/marromugi/docslice/internal/model"
	"github.com/marromugi/docslice/internal/ooxml"
)

// A chart's words and numbers are read as it shows them: under their formats, and scattered points as x and y.
func TestAChartIsReadFromWhatItsPartKeeps(t *testing.T) {
	const part = "xl/charts/chart1.xml"
	num := func(code string, values ...string) string {
		out := `<c:numRef><c:numCache><c:formatCode>` + code + `</c:formatCode>`
		for i, v := range values {
			out += `<c:pt idx="` + string(rune('0'+i)) + `"><c:v>` + v + `</c:v></c:pt>`
		}
		return out + `</c:numCache></c:numRef>`
	}
	for name, c := range map[string]struct {
		area string
		want *model.Plot
	}{
		"bars": {`<c:barChart><c:ser><c:tx><c:strRef><c:strCache><c:pt idx="0"><c:v>売上</c:v></c:pt></c:strCache></c:strRef></c:tx><c:cat>` + num("m/d", "46224", "46225") +
			`</c:cat><c:val>` + num("0%", "0.25", "0.5") + `</c:val></c:ser></c:barChart>`,
			&model.Plot{Title: "題", Series: []model.Series{{Kind: "bar", Name: "売上", Points: [][2]string{{"7/21", "25%"}, {"7/22", "50%"}}}}}},
		"points": {`<c:scatterChart><c:ser><c:xVal>` + num("General", "1") + `</c:xVal><c:yVal>` + num("General", "2.2799999999999998") + `</c:yVal></c:ser></c:scatterChart>`,
			&model.Plot{Title: "題", Series: []model.Series{{Kind: "scatter", Points: [][2]string{{"1", "2.28"}}}}}},
		"broken": {`<c:barChart>`, nil},
	} {
		text := `<c:chartSpace xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><c:chart>` +
			`<c:title><c:tx><c:rich><a:p><a:r><a:t>題</a:t></a:r></a:p></c:rich></c:tx></c:title><c:plotArea>` + c.area + `</c:plotArea></c:chart></c:chartSpace>`
		if got := plotOf(zipOf(t, map[string]string{part: text}), part); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, want %+v", name, got, c.want)
		}
	}
}

func zipOf(t *testing.T, parts map[string]string) *ooxml.Zip {
	t.Helper()
	path := filepath.Join(t.TempDir(), "a.zip")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	for name, text := range parts {
		p, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := p.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	z, err := ooxml.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { z.Close() })
	return z
}
