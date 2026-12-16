package main

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// chart is what Mermaid itself reads in one of the document's charts.
type chart struct {
	Type   string
	Error  string
	Boxes  []struct{ ID, Text string }
	Edges  []edge
	Groups []struct {
		ID, Title string
		Holds     []string
	}
}

type edge struct {
	Start, End, Text string
	Hidden           bool // ~~~ places boxes and draws no line
	Dashed           bool
}

var aside = regexp.MustCompile(`(?m)^[ \t]*%%[^{\n][^\n]*$`)

const readCharts = `<!doctype html><meta charset=utf-8><pre id=o></pre><script src="file://%s"></script><script>
mermaid.initialize({startOnLoad:false,maxTextSize:200000});
(async()=>{const out=[];for(const t of %s){try{
const d=await mermaid.mermaidAPI.getDiagramFromText(t),c={Type:d.type};out.push(c);
if(!d.type.startsWith('flowchart'))continue;
c.Groups=d.db.getSubGraphs().map(g=>({ID:g.id,Title:g.title,Holds:g.nodes}));
const groups=new Set(c.Groups.map(g=>g.ID));
c.Boxes=[...d.db.getVertices().values()].filter(b=>!groups.has(b.id)).map(b=>({ID:b.id,Text:b.text??b.id}));
c.Edges=d.db.getEdges().map(e=>({Start:e.start,End:e.end,Text:e.text??'',Hidden:e.stroke==='invisible',Dashed:e.stroke==='dotted'}));
}catch(e){out.push({Error:e.message})}}o.textContent='READ'+JSON.stringify(out)})()</script>`

// chartsOf has Mermaid read every chart of a document.
func chartsOf(text string) ([]chart, error) {
	var sources []string
	for _, m := range mermaid.FindAllStringSubmatch(text, -1) {
		sources = append(sources, aside.ReplaceAllString(m[1], "")) // Mermaid drops these lines, and its line numbers shift
	}
	if len(sources) == 0 {
		return nil, nil
	}
	js, _, err := scripts()
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "docslice-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	list, err := json.Marshal(sources) // escapes < and >, so that a chart cannot close the script
	if err != nil {
		return nil, err
	}
	page := filepath.Join(dir, "charts.html")
	if err := os.WriteFile(page, fmt.Appendf(nil, readCharts, js, list), 0o600); err != nil {
		return nil, err
	}
	dom, err := browse(page, "--dump-dom")
	if err != nil {
		return nil, err
	}
	_, after, ok := strings.Cut(string(dom), `<pre id="o">READ`)
	said, _, closed := strings.Cut(after, "</pre>")
	if !ok || !closed {
		return nil, fmt.Errorf("mermaid gave no answer")
	}
	var charts []chart
	if err := json.Unmarshal([]byte(html.UnescapeString(said)), &charts); err != nil {
		return nil, err
	}
	if len(charts) != len(sources) {
		return nil, fmt.Errorf("mermaid read %d charts of %d", len(charts), len(sources))
	}
	return charts, nil
}

// broken tells of each chart Mermaid cannot draw, with the line of the document its answer points near.
func broken(text string, charts []chart) (out []string) {
	for i, at := range mermaid.FindAllStringSubmatchIndex(text, -1) {
		if charts[i].Error == "" {
			continue
		}
		where := ""
		if m := regexp.MustCompile(`line (\d+)`).FindStringSubmatch(charts[i].Error); m != nil {
			n := 0
			fmt.Sscan(m[1], &n)
			where = fmt.Sprintf("（文書の %d 行目か、その少し前）", strings.Count(text[:at[2]], "\n")+n)
		}
		out = append(out, fmt.Sprintf("%d つ目の図%s: %s", i+1, where, strings.ReplaceAll(charts[i].Error, "\n", "\n    ")))
	}
	return out
}

// plain writes the document's flowcharts again as Mermaid read them, a box or a line in each row.
func plain(text string, charts []chart) string {
	i := -1
	return mermaid.ReplaceAllStringFunc(text, func(whole string) string {
		i++
		c := charts[i]
		if c.Error != "" || !strings.HasPrefix(c.Type, "flowchart") {
			return whole
		}
		clean := strings.NewReplacer("\n", "<br>", `"`, "'")
		var b strings.Builder
		b.WriteString("```mermaid\nflowchart TD\n")
		names := map[string]string{}
		for _, x := range c.Boxes {
			names[x.ID] = x.ID
			if x.Text != x.ID {
				names[x.ID] = fmt.Sprintf(`%s["%s"]`, x.ID, clean.Replace(x.Text))
			}
		}
		groups, inside := map[string]int{}, map[string]bool{}
		for k, g := range c.Groups {
			groups[g.ID] = k
			for _, id := range g.Holds {
				inside[id] = true
			}
		}
		var open func(k int)
		open = func(k int) {
			g := c.Groups[k]
			fmt.Fprintf(&b, "subgraph %s[\"%s\"]\n", g.ID, clean.Replace(g.Title))
			for _, id := range g.Holds {
				if in, ok := groups[id]; ok {
					open(in)
				} else {
					b.WriteString(names[id] + "\n")
				}
			}
			b.WriteString("end\n")
		}
		for k, g := range c.Groups {
			if !inside[g.ID] {
				open(k)
			}
		}
		for _, x := range c.Boxes {
			if !inside[x.ID] {
				b.WriteString(names[x.ID] + "\n")
			}
		}
		for _, e := range c.Edges {
			if e.Hidden {
				continue
			}
			word := ""
			if e.Text != "" {
				word = `|"` + clean.Replace(e.Text) + `"|`
			}
			arrow := "-->"
			if e.Dashed {
				arrow = "-.->"
			}
			fmt.Fprintf(&b, "%s %s%s %s\n", e.Start, arrow, word, e.End)
		}
		b.WriteString("```")
		return b.String()
	})
}

// loose are the boxes of a flowchart no line touches; a line to a group touches all it holds.
func (c chart) loose() (out []struct{ ID, Text string }) {
	tied := map[string]bool{}
	for _, e := range c.Edges {
		if !e.Hidden {
			tied[e.Start], tied[e.End] = true, true
		}
	}
	for range c.Groups { // once for each depth a group can stand at
		for _, g := range c.Groups {
			for _, id := range g.Holds {
				tied[id] = tied[id] || tied[g.ID]
			}
		}
	}
	for _, b := range c.Boxes {
		if !tied[b.ID] {
			out = append(out, b)
		}
	}
	return out
}
