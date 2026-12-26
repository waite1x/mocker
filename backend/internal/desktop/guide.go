package desktop

import (
	"regexp"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/waite1x/mocker/help"
)

var inlineMarkup = regexp.MustCompile("\\*\\*[^*]+\\*\\*|\x60[^\x60]+\x60")

func guideLine(cx *core.Scope, line string) node {
	var spans []core.Span
	last := 0
	for _, pair := range inlineMarkup.FindAllStringIndex(line, -1) {
		if pair[0] > last {
			spans = append(spans, core.Span{Content: line[last:pair[0]]})
		}
		text := line[pair[0]:pair[1]]
		if strings.HasPrefix(text, "**") {
			spans = append(spans, core.Span{Content: text[2 : len(text)-2], Style: core.Style{FontWeight: core.FontWeightSemibold}})
		} else {
			spans = append(spans, core.Span{Content: text[1 : len(text)-1], Style: core.Style{FontFamily: "monospace", Background: cx.Palette().SurfaceHover}})
		}
		last = pair[1]
	}
	if last < len(line) {
		spans = append(spans, core.Span{Content: line[last:]})
	}
	return core.Text{Spans: spans, Selectable: core.SelectableOn, Style: core.Style{FontSize: 14, LineHeight: 22}}
}

func (w *workspace) guide(cx *core.Scope) node {
	var nodes []node
	var code []string
	fenced := false
	for _, line := range strings.Split(help.Guide(w.prefs.locale), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.HasPrefix(line, "\x60\x60\x60") {
			if fenced {
				text := strings.Join(code, "\n")
				nodes = append(nodes, codeBlock(cx, "", text, core.Points(24+18*len(code))))
				code = nil
			}
			fenced = !fenced
			continue
		}
		if fenced {
			code = append(code, line)
			continue
		}
		switch {
		case strings.TrimSpace(line) == "":
			continue
		case strings.HasPrefix(line, "#"):
			level := len(line) - len(strings.TrimLeft(line, "#"))
			size := core.Points(24)
			if level > 1 {
				size = core.Points(19)
			}
			nodes = append(nodes, core.Text{Content: strings.TrimSpace(strings.TrimLeft(line, "#")), Style: ui.TypeHeading.Merge(core.Style{FontSize: size})})
		case strings.HasPrefix(line, "|"):
			if strings.Contains(line, "---") {
				continue
			}
			var cells []node
			for _, cell := range strings.Split(strings.Trim(line, "|"), "|") {
				cells = append(cells, grow(guideLine(cx, strings.TrimSpace(cell))))
			}
			nodes = append(nodes, core.View{Style: core.Style{Direction: core.Row, Gap: 8, Padding: core.All(6), BorderWidth: 1, BorderColor: cx.Palette().Border}, Children: cells})
		case strings.HasPrefix(strings.TrimSpace(line), "- "):
			item := strings.TrimSpace(line)[2:]
			nodes = append(nodes, core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignStart, Gap: 8, Padding: core.All(8)}, Children: []node{
				core.Text{Content: "•", Style: ui.TypeBody.Merge(core.Style{Color: cx.Palette().Accent})},
				guideLine(cx, item),
			}})
		default:
			nodes = append(nodes, guideLine(cx, line))
		}
	}
	return scroll(nodes...)
}
