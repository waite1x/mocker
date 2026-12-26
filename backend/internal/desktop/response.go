package desktop

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

func (c *composer) responseText() string {
	r := c.response
	if r == nil {
		return ""
	}
	if c.showHeaders {
		return pretty(r.Headers)
	}
	if !c.raw {
		for k, v := range r.Headers {
			if strings.EqualFold(k, "Content-Type") && strings.Contains(strings.ToLower(v), "json") {
				var buf bytes.Buffer
				if json.Indent(&buf, []byte(r.Body), "", "  ") == nil {
					return buf.String()
				}
			}
		}
	}
	return r.Body
}

func formatResponseSize(size int64) string {
	if size < 1024 {
		return fmt.Sprintf("%d B", size)
	}
	if size < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(size)/1024)
	}
	return fmt.Sprintf("%.2f MB", float64(size)/(1024*1024))
}

func (w *workspace) responseView(cx *core.Scope, c *composer) node {
	return localView(cx, func(cx *core.Scope, refresh func()) node { return w.responseContent(cx, c, refresh) })
}
func (w *workspace) responseContent(cx *core.Scope, c *composer, refresh func()) node {
	if c.sendError != "" {
		return scroll(row(label(tr("响应内容")), ui.Badge{Text: tr("发送失败"), Variant: ui.BadgeDanger}), core.Text{TestID: "http-response-error", Content: c.sendError, Selectable: core.SelectableOn})
	}
	r := c.response
	if r == nil {
		return core.View{TestID: "http-response-empty", Style: core.Style{Direction: core.Column, FlexGrow: 1, FlexBasis: core.Pt(0), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 8, MinHeight: core.Pt(0)}, Children: []node{
			core.Icon{SVGFunc: lucide.Activity, Style: core.Style{Width: core.Pt(32), Height: core.Pt(32), Color: core.ColorTextMuted}},
			core.Text{Content: tr("发送请求后，在此查看响应。"), Style: ui.TypeBody.Merge(core.Style{Color: core.ColorTextMuted})},
		}}
	}
	variant := ui.BadgeSuccess
	if r.Status >= 400 {
		variant = ui.BadgeDanger
	}
	status := ui.Badge{Text: fmt.Sprintf("%d %s", r.Status, r.StatusText), Variant: variant}
	muted := func(text string) node {
		return core.Text{Content: text, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})}
	}
	summary := row(label(tr("响应内容")), status, muted(fmt.Sprintf("%d ms", r.DurationMs)), muted(formatResponseSize(r.Size)))
	mode := tr("原始内容")
	if c.raw {
		mode = tr("格式化")
	}
	selected := "body"
	if c.showHeaders {
		selected = "headers"
	}
	tabs := ui.Tabs[string]{Variant: ui.TabsUnderline, Size: ui.SizeSmall, Label: tr("响应内容"), Options: []ui.Option[string]{{Value: "body", Label: tr("响应正文")}, {Value: "headers", Label: tr("响应头")}}, Value: func() string { return selected }, OnChange: func(v string) { c.showHeaders = v == "headers"; refresh() }}
	actions := []node{}
	text := c.responseText()
	var fields []bodyField
	data, filename := r.Body, "response.txt"
	copyLabel, copied, saveLabel, savedMessage := "复制正文", "响应正文已复制", "保存正文", "已保存响应正文"
	if c.showHeaders {
		data, filename = text, "headers.json"
		copyLabel, copied, saveLabel, savedMessage = "复制响应头", "响应头已复制", "保存响应头", "已保存响应头"
	} else {
		fields = bodyFields(r.Body)
		if len(fields) > 0 {
			toggle := "代码"
			if c.showCode || c.raw {
				toggle = "表格"
			}
			actions = append(actions, btn(tr(toggle), func() { c.showCode = !(c.showCode || c.raw); c.raw = false; refresh() }))
		}
		actions = append(actions, btn(mode, func() { c.raw = !c.raw; c.showCode = true; refresh() }))
	}
	actions = append(actions, btn(tr(copyLabel), func() { cx.SetClipboard(data); w.message.Set(tr(copied)) }), primaryBtn(tr(saveLabel), func() {
		cx.SaveFile(core.SaveOptions{Name: filename, Data: []byte(data)}, func(saved bool, _ string, err error) {
			if err != nil {
				w.message.Set(err.Error())
			} else if saved {
				w.message.Set(tr(savedMessage))
			}
		})
	}))
	toolbar := func(n node) node {
		return core.Scroll{Horizontal: true, HideIndicator: true, Style: core.Style{Height: core.Pt(34)}, Children: []node{n}}
	}
	nodes := []node{toolbar(summary), tabs, toolbar(row(actions...))}
	fill := core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinHeight: core.Pt(0), MinWidth: core.Pt(0)}
	if c.showHeaders {
		nodes = append(nodes, scroll(responseHeadersTable(r.Headers)))
	} else if len(fields) > 0 && !c.raw && !c.showCode {
		nodes = append(nodes, scroll(responseBodyTable(fields)))
	} else if text == "" {
		nodes = append(nodes, core.View{Style: fill, Children: []node{label(tr("响应正文为空"))}})
	} else {
		nodes = append(nodes, codeBlockLayout(cx, "response-content", text, fill))
	}
	if r.Truncated {
		nodes = append(nodes, label(tr("响应超出大小限制，当前内容已截断。")))
	}
	if r.FinalURL != "" {
		nodes = append(nodes, core.Text{Content: r.FinalURL, Selectable: core.SelectableOn, MaxLines: 2, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})})
	}
	fill.Direction = core.Column
	fill.Padding = core.All(10)
	fill.Gap = 6
	return core.View{Style: fill, Children: nodes}
}
