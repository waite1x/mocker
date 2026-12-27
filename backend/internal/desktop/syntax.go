package desktop

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"io"
	"regexp"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/editor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
	nseditor "github.com/nsgo-dev/nsgo/ui/editor"
)

var jsonToken = regexp.MustCompile(`"(?:[^"\\]|\\.)*"[ \t]*:?|\b(?:true|false|null)\b|-?[0-9]+(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?`)
var xmlToken = regexp.MustCompile(`(?s)<!--.*?-->|<!\[CDATA\[.*?\]\]>|</?[a-zA-Z_:][\w:.-]*|[\w:.-]+\s*=|"[^"]*"|'[^']*'|/?>`)

func formatBody(value, kind string) (string, error) {
	var buf bytes.Buffer
	if kind == "json" {
		if e := json.Indent(&buf, []byte(value), "", "  "); e != nil {
			return value, e
		}
		return buf.String(), nil
	}
	// Keep original escaping, namespaces, comments and CDATA. Formatting
	// inserts whitespace only between adjacent markup tokens.
	decoder := xml.NewDecoder(strings.NewReader(value))
	depth := 0
	text := false
	for {
		start := decoder.InputOffset()
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return value, err
		}
		raw := value[start:decoder.InputOffset()]
		if _, ok := token.(xml.CharData); ok {
			if strings.TrimSpace(raw) != "" || strings.HasPrefix(raw, "<![CDATA[") {
				buf.WriteString(raw)
				text = true
			}
			continue
		}
		_, close := token.(xml.EndElement)
		if close {
			depth--
		}
		if raw == "" {
			continue
		}
		if buf.Len() > 0 && !text {
			buf.WriteByte('\n')
			buf.WriteString(strings.Repeat("  ", min(64, max(0, depth))))
		}
		buf.WriteString(raw)
		text = false
		if _, ok := token.(xml.StartElement); ok {
			depth++
		}
	}
	return buf.String(), nil
}

func (w *workspace) formatButton(kind string, p *string) node {
	return btn(tr("格式化")+" "+strings.ToUpper(kind), func() {
		value, err := formatBody(*p, kind)
		if err != nil {
			w.message.Set(err.Error())
			return
		}
		*p = value
		w.message.Set("")
		w.redrawDetail()
	})
}

func editorWithFormat(editor, format node) node {
	return core.View{Style: core.Style{Direction: core.Column, Width: core.Pct(100), MinWidth: core.Pt(0), Gap: 4}, Children: []node{
		row(grow(core.View{}), format),
		editor,
	}}
}

func syntaxSpans(value string, dark bool) []core.Span {
	trimmed := strings.TrimSpace(value)
	re := jsonToken
	isXML := strings.HasPrefix(trimmed, "<")
	if isXML {
		re = xmlToken
	} else if !json.Valid([]byte(trimmed)) {
		return nil
	}
	colors := []uint32{0x174d90, 0x176738, 0x8c369c, 0x8b4713}
	if dark {
		colors = []uint32{0x86c1ff, 0x8ed6a2, 0xe6a6fa, 0xffb277}
	}
	matches := re.FindAllStringIndex(value, 4001)
	if len(matches) > 4000 {
		return nil
	}
	var spans []core.Span
	last := 0
	for _, pos := range matches {
		if pos[0] > last {
			spans = append(spans, core.Span{Content: value[last:pos[0]]})
		}
		token := value[pos[0]:pos[1]]
		role := 3
		switch {
		case strings.HasSuffix(token, ":") || strings.HasPrefix(token, "<"):
			role = 0
		case token[0] == '"' || token[0] == 39:
			role = 1
		case strings.HasSuffix(token, "=") || token == "true" || token == "false" || token == "null":
			role = 2
		}
		spans = append(spans, core.Span{Content: token, Style: core.Style{Color: core.RGB(colors[role])}})
		last = pos[1]
	}
	if last < len(value) {
		spans = append(spans, core.Span{Content: value[last:]})
	}
	return spans
}

func codeBlock(cx *core.Scope, id, value string, height core.Points) node {
	return codeBlockLayout(cx, id, value, core.Style{Height: core.Pt(height)})
}

func codeBlockLayout(cx *core.Scope, id, value string, layout core.Style) node {
	style := core.Style{FontFamily: "monospace", FontSize: inputFontSize, LineHeight: inputLineHeight}
	if len(value) <= 256<<10 {
		if spans := syntaxSpans(value, cx.Env().Dark()); len(spans) > 0 {
			style.Padding = core.All(10)
			layout.Background = cx.Palette().Surface
			return core.Scroll{TestID: id + "-scroll", Style: layout, Children: []node{
				core.Text{TestID: id, Selectable: core.SelectableOn, Style: style, Spans: spans},
			}}
		}
	}
	style = style.Merge(layout)
	return desktopInput{TestID: id, Multiline: true, Readonly: true, Value: func() string { return value }, Style: style}
}

func codeEditor(value *string, label, language, testID string, rows int) node {
	if rows < 1 {
		rows = 8
	}
	return codeEditorRange(value, label, language, testID, rows, rows+6)
}

func codeEditorRange(value *string, label, language, testID string, minRows, maxRows int) node {
	code := nseditor.Editor{
		Styles:     editor.Styles{Caret: core.Style{Background: core.ColorText, Width: core.Pt(1)}},
		FontSize:   inputFontSize,
		LineHeight: inputLineHeight,
		Label:      label,
		Language:   language,
		Value:      func() string { return *value },
		OnChange:   func(text string) { *value = text },
		MinRows:    minRows,
		MaxRows:    maxRows,
		SoftWrap:   true,
		TestID:     testID,
	}
	return core.Dynamic(func(cx *core.Scope) node {
		theme := ui.ScrollbarTheme(cx)
		theme.Mode = base.ScrollbarAlways
		base.SetScrollbarTheme(cx, theme)
		return code
	})
}
