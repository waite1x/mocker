package desktop

import (
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

func logHeaderRows(headers object) []headerRow {
	var rows []headerRow
	for _, key := range slices.Sorted(maps.Keys(headers)) {
		values, _ := headers[key].([]any)
		if len(values) == 0 {
			rows = append(rows, headerRow{key, ""})
		}
		for _, value := range values {
			rows = append(rows, headerRow{key, fmt.Sprint(value)})
		}
	}
	return rows
}

func logHeaders(headers object) string {
	var lines []string
	for _, h := range logHeaderRows(headers) {
		line := h.key + ":"
		if h.value != "" {
			line += " " + h.value
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func logBody(detail object, side string) string {
	if data := str(detail, side+"BodyBase64"); data != "" {
		return "Base64\n" + data
	}
	body := str(detail, side+"Body")
	if body == "" {
		return ""
	}
	if formatted, e := formatBody(body, "json"); e == nil {
		return formatted
	}
	return body
}

func hasCapturedLogDetails(detail object) bool {
	for _, key := range []string{"requestHeaders", "responseHeaders"} {
		if headers, ok := detail[key].(object); ok && len(headers) > 0 {
			return true
		}
	}
	for _, key := range []string{"requestBody", "requestBodyBase64", "responseBody", "responseBodyBase64"} {
		if str(detail, key) != "" {
			return true
		}
	}
	return false
}

func logStamp(log object) string {
	text := str(log, "createdAt")
	if t, err := time.Parse(time.RFC3339Nano, text); err == nil {
		return t.Local().Format("2006-01-02 15:04:05")
	}
	return text
}

func logColumns(method, path, rule, status, duration, stamp node) node {
	cell := func(width core.Points, child node) node {
		return core.View{Style: core.Style{Width: core.Pt(width), AlignItems: core.AlignStart}, Children: []node{child}}
	}
	return row(cell(56, method), path, rule, cell(54, status), cell(76, duration), cell(146, stamp))
}

func (w *workspace) logPage(cx *core.Scope) node {
	width := cx.Env().Window().Width
	if w.detail != nil && width < 1050 {
		return w.detail(cx)
	}
	entries := list(w.data["logs"])
	rows := make([]node, 0, len(entries))
	for _, entry := range entries {
		rows = append(rows, w.logRow(entry))
	}
	if len(rows) == 0 && w.data != nil {
		rows = append(rows, label(tr("没有请求记录")))
	}
	reload := ui.IconButton{TestID: "log-reload", Label: tr("刷新"), Icon: lucide.RefreshCw, OnPress: w.refresh}
	controls := []node{row(grow(label(tr("请求记录"))), reload), w.filterControls(cx)}
	if width >= 960 && w.detail == nil {
		title := func(s string) node {
			return core.Text{Content: tr(s), MaxLines: 1, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})}
		}
		controls = append(controls, core.View{Style: core.Style{Padding: core.Edges{Left: 8, Right: 44}}, Children: []node{logColumns(title("方法"), grow(title("路径")), grow(title("匹配规则")), title("状态"), title("耗时"), title("时间"))}})
	}
	header := stack(controls...)
	footer := core.Scroll{Horizontal: true, Style: core.Style{Height: core.Pt(46)}, Children: []node{stack(w.pages())}}
	table := core.View{TestID: "log-table", Style: core.Style{Direction: core.Column, FlexGrow: 1, FlexBasis: core.Pt(0), MinHeight: core.Pt(0), MinWidth: core.Pt(0)}, Children: []node{
		core.Scroll{TestID: "log-rows", Style: ui.FillRest, Children: []node{stack(rows...)}}, footer}}
	var content node = table
	if w.detail != nil {
		content = ui.ResizablePanelGroup{TestID: "log-split", Axis: base.Horizontal, HandleLabel: tr("调整宽度"), Style: ui.FillRest, Panels: []base.ResizablePanel{
			{MinSize: 380, Children: []node{table}}, {MinSize: 350, Children: []node{w.detail(cx)}},
		}}
	}
	return core.View{Style: core.Style{Direction: core.Column, FlexGrow: 1, FlexBasis: core.Pt(0), MinHeight: core.Pt(0)}, Children: []node{header, content}}
}

func (w *workspace) logRow(log object) node {
	rule := str(log, "matchedRuleName")
	if rule == "" {
		rule = str(log, "matchedRuleId")
	}
	path := str(log, "path")
	status, _ := strconv.Atoi(str(log, "status"))
	statusVariant := ui.BadgeSuccess
	if status >= 400 {
		statusVariant = ui.BadgeDanger
	}
	if rule == "" {
		rule = tr("未匹配")
	}
	id := str(log, "id")
	method := str(log, "method")
	pathText := grow(core.Text{Content: path, MaxLines: 1})
	ruleText := grow(core.Text{Content: rule, MaxLines: 1, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})})
	badge := ui.Badge{Text: str(log, "status"), Variant: statusVariant}
	duration, stamp := label(str(log, "durationMs")+" ms"), label(logStamp(log))
	lines := []node{logColumns(mockMethodMark(method), pathText, ruleText, badge, duration, stamp)}
	if w.detail != nil || w.cx.Env().Window().Width < 960 {
		lines = []node{row(mockMethodMark(method), pathText, badge), row(ruleText, duration, stamp)}
	}
	item := base.Button{TestID: "log-row-" + id, Label: method + " " + path, Selected: func() bool { return w.detail != nil && w.selectedLogID == id },
		Style: core.Style{Direction: core.Column, Padding: core.All(8), Gap: 6, CornerRadius: ui.RadiusControl,
			Hover: &core.Style{Background: core.ColorSurfaceHover}, Selected: &core.Style{Background: core.ColorAccent.Faded(.14)}},
		Children: lines, OnPress: func(core.PressEvent) {
			w.api("GET", w.base()+"/requests/"+url.PathEscape(id), nil, w.showLog)
		}}
	return row(grow(item), ui.IconButton{TestID: "log-copy-" + id, Icon: lucide.Copy, Label: tr("复制地址"), OnPress: func() {
		w.cx.SetClipboard(path)
		w.message.Set(tr("已复制地址"))
	}})
}

func (w *workspace) showLog(log object) {
	w.selectedLogID = str(log, "id")
	detail, _ := log["details"].(object)
	side := "request"
	showCode := false
	w.detail = func(cx *core.Scope) node {
		return localView(cx, func(cx *core.Scope, refresh func()) node {
			nodes := []node{row(grow(label(tr("访问详情"))), btn(tr("关闭"), w.closeDetail)),
				row(ui.Badge{Text: str(log, "method"), Variant: ui.BadgeAccent}, grow(label(str(log, "path"))))}
			status, _ := strconv.Atoi(str(log, "status"))
			statusVariant := ui.BadgeSuccess
			if status >= 400 {
				statusVariant = ui.BadgeDanger
			}
			nodes = append(nodes, row(ui.Badge{Text: str(log, "status"), Variant: statusVariant}, label(str(log, "durationMs")+" ms"), label(logStamp(log))))
			nodes = append(nodes, ui.Tabs[string]{
				Variant: ui.TabsUnderline,
				Size:    ui.SizeSmall,
				Label:   tr("访问详情"),
				TestID:  "log-tabs",
				Options: []ui.Option[string]{
					{Value: "request", Label: tr("请求"), TestID: "log-request"},
					{Value: "response", Label: tr("响应"), TestID: "log-response"},
					{Value: "match", Label: tr("匹配条件"), TestID: "log-match"},
				},
				Value: func() string { return side },
				OnChange: func(value string) {
					side = value
					refresh()
				},
			})
			if side == "match" {
				id := str(log, "matchedRuleId")
				if id == "" {
					nodes = append(nodes, label(tr("该请求没有匹配的 Mock 响应。")))
					if !hasCapturedLogDetails(detail) {
						nodes = append(nodes, label(tr("旧记录没有保存请求和响应详情。")))
					}
					return scroll(nodes...)
				}
				ruleName := str(log, "matchedRuleName")
				if ruleName == "" {
					ruleName = id
				}
				nodes = append(nodes, label(ruleName))
				if endpoint := str(detail, "matchedEndpointId"); endpoint != "" {
					nodes = append(nodes, btn(tr("打开匹配规则"), func() {
						w.treeSelectAfterRefresh = "variant:" + id
						w.open("tree")
					}))
				}
				conditions, _ := detail["matchConditions"].(object)
				for _, group := range []struct{ key, title string }{{"query", "查询"}, {"headers", "请求头"}, {"body", "请求体"}} {
					nodes = append(nodes, label(tr(group.title)))
					entries := list(conditions[group.key])
					if len(entries) == 0 {
						nodes = append(nodes, label("—"))
					}
					var rows [][]node
					for _, e := range entries {
						value := str(e, "value")
						if value == "" || str(e, "operator") == "exists" {
							value = "—"
						}
						rows = append(rows, []node{tableText(str(e, "key")), tableText(optionText(str(e, "operator"))), tableText(value)})
					}
					if len(rows) > 0 {
						nodes = append(nodes, dataTable("log-match-"+group.key, group.title, []tableColumn{{"名称", 0}, {"操作符", 0}, {"匹配值", 0}}, rows))
					}
				}
				if bodyFormat := str(conditions, "bodyFormat"); bodyFormat != "" {
					nodes = append(nodes, row(grow(label(tr("请求体格式"))), label(strings.ToUpper(bodyFormat))))
				}
				if !hasCapturedLogDetails(detail) {
					nodes = append(nodes, label(tr("旧记录没有保存请求和响应详情。")))
				}
			} else {
				headers, _ := detail[side+"Headers"].(object)
				h, b := tr("请求头"), tr("请求体")
				if side == "response" {
					h, b = tr("响应头"), tr("响应正文")
				}
				for _, block := range []struct{ name, text, id string }{{h, logHeaders(headers), "headers"}, {b, logBody(detail, side), "body"}} {
					if block.text == "" {
						nodes = append(nodes, row(label(block.name), label(tr("无数据"))))
						continue
					}
					id := "log-" + side + "-" + block.id
					actions := []node{grow(label(block.name)), btn(tr("复制内容"), func() { cx.SetClipboard(block.text) })}
					if block.id == "headers" {
						nodes = append(nodes, row(actions...), headerTable(id, h, logHeaderRows(headers)))
						continue
					}
					if fields := bodyFields(block.text); len(fields) > 0 {
						toggle := "代码"
						if showCode {
							toggle = "表格"
						}
						actions = append(actions, btn(tr(toggle), func() { showCode = !showCode; refresh() }))
						if !showCode {
							nodes = append(nodes, row(actions...), bodyTable(id, b, fields))
							continue
						}
					}
					height := core.Points(min(240, max(60, 42+18*strings.Count(block.text, "\n"))))
					nodes = append(nodes, row(actions...), codeBlock(cx, id, block.text, height))
				}
				if detail[side+"BodyTruncated"] == true {
					nodes = append(nodes, label(tr("内容已截断")))
				}
				if !hasCapturedLogDetails(detail) {
					nodes = append(nodes, label(tr("旧记录没有保存请求和响应详情。")))
				}
			}
			return scroll(nodes...)
		})
	}
	w.redraw()
}

func (w *workspace) filterControls(cx *core.Scope) node {
	apply := func() {
		w.number = 1
		w.detail = nil
		w.refresh()
	}
	selection := func(p *string, hint, values string) node {
		opts := []ui.Option[string]{{Label: hint, Value: ""}}
		for _, v := range strings.Fields(values) {
			opts = append(opts, ui.Option[string]{Label: optionText(v), Value: v})
		}
		return ui.Select[string]{Placement: core.PlaceBottom, Style: selectStyle(136), Options: opts, Value: func() string { return *p }, OnChange: func(v string) { *p = v; apply() }}
	}
	choices, status := methods, "success error"
	if w.page == "endpoints" {
		choices = "ANY " + methods
		status = "true false"
	}
	search := core.NewSignal(cx, w.search)
	return row(grow(desktopInput{TestID: "log-search", Placeholder: tr("搜索请求路径或匹配规则"), Value: search.Get, OnChange: func(v string) {
		w.search = v
		search.Set(v)
		if w.page == "requests" {
			if w.stopLogSearch != nil {
				w.stopLogSearch()
			}
			w.cx.Run(func() { w.stopLogSearch = w.cx.AfterFunc(220*time.Millisecond, apply) })
		}
	}, OnSubmit: func(string) { apply() }}),
		selection(&w.method, tr("全部方法"), choices), selection(&w.status, tr("全部状态"), status), btn(tr("搜索"), apply),
		btn(tr("重置"), func() { w.method = ""; w.search = ""; w.status = ""; apply() }))
}

func (w *workspace) pages() node {
	total, _ := strconv.Atoi(str(w.data, "total"))
	limit, _ := strconv.Atoi(str(w.data, "limit"))
	if limit < 1 {
		limit = 25
	}
	last := max(1, (total+limit-1)/limit)
	goTo := func(page int) { w.number = max(1, min(page, last)); w.detail = nil; w.refresh() }
	return row(label(fmt.Sprintf(tr("第 %d 页 · 共 %s 条"), w.number, strconv.Itoa(total))),
		ui.Button{Text: "«", Variant: ui.ButtonOutline, Disabled: func() bool { return w.number <= 1 }, OnPress: func() { goTo(1) }},
		ui.Button{Text: tr("上一页"), Variant: ui.ButtonOutline, Disabled: func() bool { return w.number <= 1 }, OnPress: func() { goTo(w.number - 1) }},
		ui.Button{Text: tr("下一页"), Variant: ui.ButtonOutline, Disabled: func() bool { return w.number >= last }, OnPress: func() { goTo(w.number + 1) }},
		ui.Button{Text: "»", Variant: ui.ButtonOutline, Disabled: func() bool { return w.number >= last }, OnPress: func() { goTo(last) }},
		ui.Button{Text: tr("清空记录"), Variant: ui.ButtonOutline, Disabled: func() bool { return total == 0 }, OnPress: func() { w.remove(w.base()+"/requests", tr("所有日志")) }})
}
