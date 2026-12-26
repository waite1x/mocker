package desktop

import (
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

func logHeaders(headers object) string {
	lines := []string{}
	for _, key := range slices.Sorted(maps.Keys(headers)) {
		values, _ := headers[key].([]any)
		if len(values) == 0 {
			lines = append(lines, key+":")
		}
		for _, v := range values {
			lines = append(lines, key+": "+fmt.Sprint(v))
		}
	}
	if len(lines) == 0 {
		return tr("无数据")
	}
	return strings.Join(lines, "\n")
}

func logBody(detail object, side string) string {
	if data := str(detail, side+"BodyBase64"); data != "" {
		return "Base64\n" + data
	}
	body := str(detail, side+"Body")
	if body == "" {
		return tr("无数据")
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
	return row(ui.Badge{Text: str(log, "method"), Variant: ui.BadgeAccent},
		grow(btn(path, func() {
			w.detail = nil
			w.redraw()
			w.api("GET", w.base()+"/requests/"+url.PathEscape(str(log, "id")), nil, w.showLog)
		})), grow(label(rule)), ui.Badge{Text: str(log, "status"), Variant: statusVariant}, label(str(log, "durationMs")+" ms"), label(logStamp(log)), ui.Button{Variant: ui.ButtonGhost, Icon: lucide.Copy, Label: tr("复制地址"), OnPress: func() {
			w.cx.SetClipboard(path)
			w.message.Set(tr("已复制地址"))
		}})
}

func (w *workspace) showLog(log object) {
	detail, _ := log["details"].(object)
	side := "request"
	w.detail = func(cx *core.Scope) node {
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
				w.redraw()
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
				for _, e := range entries {
					value := str(e, "value")
					if value == "" || str(e, "operator") == "exists" {
						value = "—"
					}
					nodes = append(nodes, row(grow(label(str(e, "key"))), label(optionText(str(e, "operator"))), grow(label(value))))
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
					nodes = append(nodes, label(block.name+"    —"))
					continue
				}
				nodes = append(nodes, row(grow(label(block.name)), btn(tr("复制内容"), func() { cx.SetClipboard(block.text) })), codeBlock(cx, "log-"+side+"-"+block.id, block.text, 168))
			}
			if detail[side+"BodyTruncated"] == true {
				nodes = append(nodes, label(tr("内容已截断")))
			}
			if !hasCapturedLogDetails(detail) {
				nodes = append(nodes, label(tr("旧记录没有保存请求和响应详情。")))
			}
		}
		return scroll(nodes...)
	}
	w.redraw()
}

func (w *workspace) filterControls(cx *core.Scope) node {
	apply := func() { w.number = 1; w.detail = nil; w.refresh() }
	selection := func(p *string, hint, values string) node {
		opts := []ui.Option[string]{{Label: hint, Value: ""}}
		for _, v := range strings.Fields(values) {
			opts = append(opts, ui.Option[string]{Label: optionText(v), Value: v})
		}
		return ui.Select[string]{Placement: core.PlaceBottom, Style: autoSelectStyle(), Options: opts, Value: func() string { return *p }, OnChange: func(v string) { *p = v; apply() }}
	}
	choices, status := methods, "success error"
	if w.page == "endpoints" {
		choices = "ANY " + methods
		status = "true false"
	}
	search := core.NewSignal(cx, w.search)
	return row(grow(ui.Input{Placeholder: tr("搜索请求路径或匹配规则"), Value: search.Get, OnChange: func(v string) { w.search = v; search.Set(v) }, OnSubmit: func(string) { apply() }}),
		grow(selection(&w.method, tr("全部方法"), choices)), grow(selection(&w.status, tr("全部状态"), status)), btn(tr("搜索"), apply),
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
