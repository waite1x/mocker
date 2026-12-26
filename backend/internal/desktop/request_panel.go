package desktop

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

func (w *workspace) emptyClient(cx *core.Scope) node {
	content := core.View{TestID: "http-empty-request", Style: core.Style{
		Direction: core.Column, FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0), MinHeight: core.Pt(0),
	}, Children: []node{
		row(grow(core.View{}), w.environmentPicker()),
		core.View{Style: core.Style{
			Direction: core.Column, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0), MinHeight: core.Pt(0), Gap: 12,
		}, Children: []node{
			core.Icon{SVGFunc: lucide.Send, Style: core.Style{Width: core.Pt(32), Height: core.Pt(32), Color: core.ColorTextMuted}},
			label(tr("没有活动请求")),
			ui.Button{Variant: ui.ButtonOutline, TestID: "http-new-request-empty", Text: tr("新建请求"), OnPress: func() { w.add(newTab().Request) }},
		}},
	}}
	return content
}

func (w *workspace) environmentPicker() node {
	envs, active, err := w.environments()
	if err != nil {
		return label(err.Error())
	}
	options := make([]ui.Option[string], 0, len(envs))
	for _, env := range envs {
		options = append(options, ui.Option[string]{Value: env.ID, Label: env.Name})
	}
	return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, MaxWidth: core.Pct(60), FlexShrink: core.Shrink(1)}, Children: []node{
		ui.Select[string]{Placement: core.PlaceBottom, TestID: "http-environment-select", Label: tr("环境"), Placeholder: tr("无环境"), Value: func() string {
			w.tick.Get()
			_, current, _ := w.environments()
			return current
		}, Options: options, Disabled: func() bool { return len(envs) == 0 }, Style: autoSelectStyle().Merge(core.Style{AlignSelf: core.AlignCenter, MaxWidth: core.Pt(200)}), OnChange: func(value string) {
			if value != "" && value != active {
				w.selectEnv(value)
			}
		}},
		ui.Button{TestID: "http-environment-settings", Variant: ui.ButtonGhost, Icon: lucide.Settings2, Label: tr("环境设置"), OnPress: func() { w.open("environments") }},
	}}
}

func (w *workspace) requestLibraryPanel(cx *core.Scope) node {
	return core.View{TestID: "http-request-library", Style: core.Style{Direction: core.Column, FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0), MinHeight: core.Pt(0)}, Children: []node{
		row(
			grow(ui.Tabs[string]{TestID: "http-panel-tabs", Variant: ui.TabsUnderline, Size: ui.SizeSmall, Equal: true, Label: tr("请求面板"), Value: func() string { return w.httpPanel }, Options: []ui.Option[string]{
				{Value: "collections", Label: tr("请求集合")}, {Value: "history", Label: tr("发送历史")},
			}, OnChange: func(value string) { w.httpPanel = value; w.clientHistoryPage = 1; w.redraw() }}),
			core.Dynamic(func(cx *core.Scope) node {
				w.tick.Get()
				if w.httpPanel != "history" {
					return core.View{}
				}
				var entries []json.RawMessage
				_ = json.Unmarshal([]byte(w.read("history")), &entries)
				return ui.Button{TestID: "http-history-clear", Variant: ui.ButtonGhost, Icon: lucide.Trash, Label: tr("清空历史记录"), Disabled: func() bool { return len(entries) == 0 }, OnPress: func() {
					w.confirmPrompt(tr("删除全部发送历史，包括筛选外的记录？"), func() { w.write("history", "[]") })
				}}
			}),
		),
		core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0), MinHeight: core.Pt(0)}, Children: []node{w.httpPanelContent(cx)}},
	}}
}

func (w *workspace) requestWorkspace(cx *core.Scope, pane, editor node) node {
	axis := base.Horizontal
	minLibrary := core.Points(256)
	collapsed := cx.Env().Window().Width < 860 && !w.compactLibraryOpen
	if cx.Env().Window().Width < 860 {
		toggle := ui.IconButton{TestID: "library-toggle", Icon: lucide.Folder, Label: tr("请求集合") + " / " + tr("发送历史"), OnPress: func() { w.compactLibraryOpen = !w.compactLibraryOpen; w.redraw() }}
		children := []node{toggle}
		if collapsed {
			minLibrary = 40
		} else {
			children = append(children, pane)
		}
		pane = core.View{Style: ui.FillRest, Children: children}
	}
	return ui.ResizablePanelGroup{TestID: "http-request-split", Axis: axis, HandleLabel: tr("调整请求库与编辑器分隔线"), Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), Height: core.Pct(100), MinHeight: core.Pt(0)}, OnResize: func(sizes []core.Points) {
		if len(sizes) > 0 && !collapsed {
			w.httpPanelWidth = sizes[0]
		}
	}, Panels: []base.ResizablePanel{
		{TestID: "http-request-library-panel", Size: func() core.Points {
			if collapsed {
				return minLibrary
			}
			return w.httpPanelWidth
		}, MinSize: minLibrary, Children: []node{pane}},
		{TestID: "http-request-editor-panel", MinSize: 600, Children: []node{editor}},
	}}
}

func (w *workspace) httpPanelContent(cx *core.Scope) node {
	if w.httpPanel == "history" {
		return scroll(w.httpHistoryPanel(cx)...)
	}
	return core.View{Style: core.Style{Direction: core.Column, FlexGrow: 1, FlexBasis: core.Pt(0), MinHeight: core.Pt(0), Gap: 8, Padding: core.All(10)}, Children: w.library(cx)}
}

func (w *workspace) httpHistoryPanel(cx *core.Scope) []node {
	var raw []json.RawMessage
	if err := json.Unmarshal([]byte(w.read("history")), &raw); err != nil {
		return []node{label(err.Error())}
	}
	f := &w.clientHistoryFilter
	methods := []ui.Option[string]{{Value: "all", Label: tr("全部方法")}}
	for _, method := range observedHistoryMethods(raw) {
		methods = append(methods, ui.Option[string]{Value: method, Label: method})
	}
	setFilter := func(update func()) {
		update()
		w.clientHistoryPage = 1
		w.redraw()
	}
	nodes := []node{
		ui.Input{TestID: "http-history-search", Placeholder: tr("搜索历史记录"), Value: func() string { w.tick.Get(); return f.query }, OnChange: func(value string) {
			f.query = value
			w.clientHistoryPage = 1
			w.redraw()
		}},
		row(
			grow(ui.Select[string]{Placement: core.PlaceBottom, Style: autoSelectStyle(), TestID: "http-history-method", Value: func() string { w.tick.Get(); return f.method }, Options: methods, OnChange: func(value string) { setFilter(func() { f.method = value }) }}),
			grow(ui.Select[string]{Placement: core.PlaceBottom, Style: autoSelectStyle(), TestID: "http-history-status", Value: func() string { w.tick.Get(); return f.status }, Options: []ui.Option[string]{
				{Value: "all", Label: tr("全部状态")}, {Value: "2xx", Label: "2xx"}, {Value: "3xx", Label: "3xx"}, {Value: "4xx", Label: "4xx"}, {Value: "5xx", Label: "5xx"},
			}, OnChange: func(value string) { setFilter(func() { f.status = value }) }}),
		),
		row(grow(ui.Select[string]{Placement: core.PlaceBottom, Style: autoSelectStyle(), TestID: "http-history-time", Value: func() string { w.tick.Get(); return f.period }, Options: []ui.Option[string]{
			{Value: "all", Label: tr("全部时间")}, {Value: "hour", Label: tr("最近一小时")}, {Value: "today", Label: tr("今天")}, {Value: "week", Label: tr("最近七天")}, {Value: "month", Label: tr("最近三十天")},
		}, OnChange: func(value string) { setFilter(func() { f.period = value }) }}),
			ui.Button{TestID: "http-history-reset", Variant: ui.ButtonGhost, Text: tr("重置"), Disabled: func() bool { return *f == defaultHistoryFilter() }, OnPress: func() { setFilter(func() { *f = defaultHistoryFilter() }) }}),
	}
	filtered := make([]historyEntry, 0, len(raw))
	now := time.Now()
	for _, data := range raw {
		var entry historyEntry
		if json.Unmarshal(data, &entry) == nil && f.matches(entry, now) {
			filtered = append(filtered, entry)
		}
	}
	pages := max(1, (len(filtered)+historyPageSize-1)/historyPageSize)
	if w.clientHistoryPage < 1 {
		w.clientHistoryPage = 1
	}
	if w.clientHistoryPage > pages {
		w.clientHistoryPage = pages
	}
	start := (w.clientHistoryPage - 1) * historyPageSize
	end := min(start+historyPageSize, len(filtered))
	for _, entry := range filtered[start:end] {
		d := entry.Request
		name := d.Name
		if name == "" {
			name = tr("新请求")
		}
		stamp := entry.CreatedAt
		if created, err := time.Parse(time.RFC3339Nano, stamp); err == nil {
			stamp = created.Local().Format("2006-01-02 15:04")
		}
		status := strconv.Itoa(entry.Response.Status)
		if entry.Response.StatusText != "" {
			status += " " + entry.Response.StatusText
		}
		statusVariant := ui.BadgeSuccess
		if entry.Response.Status >= 400 {
			statusVariant = ui.BadgeDanger
		}
		children := []node{
			row(
				mockMethodMark(d.Method),
				core.Text{Content: name, MaxLines: 1, Style: ui.TypeLabel.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)})},
				ui.Badge{TestID: "http-history-status-" + entry.ID, Text: status, Variant: statusVariant},
			),
			core.Text{Content: d.URL, MaxLines: 1, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})},
			core.Text{Content: stamp, MaxLines: 1, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})},
		}
		nodes = append(nodes, core.View{TestID: "http-history-entry-" + entry.ID, Label: d.Method + " " + name + " " + d.URL, OnPress: func(core.PressEvent) { w.openSaved(d, "", "", entry.ID, &entry.Response) }, Style: core.Style{
			Width: core.Pct(100), Direction: core.Column, AlignItems: core.AlignStretch, Gap: 6, Padding: core.All(9),
			CornerRadius: ui.RadiusControl, BorderWidth: 1, BorderColor: core.ColorBorder,
			Hover: &core.Style{Background: core.ColorSurfaceHover}, Active: &core.Style{Background: core.ColorSurfacePressed},
		}, Children: children})
	}
	if len(filtered) == 0 {
		message := tr("尚无发送历史")
		if len(raw) > 0 {
			message = tr("没有符合条件的发送历史")
		}
		nodes = append(nodes, core.Text{Content: message, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted, Padding: core.All(8)})})
	}
	if pages > 1 {
		nodes = append(nodes, core.View{Style: core.Style{AlignItems: core.AlignCenter}, Children: []node{ui.Pagination{
			TestID: "http-history-pagination", Page: func() int { return w.clientHistoryPage }, TotalPages: func() int { return pages }, VisiblePages: 3, Compact: func() bool { return true },
			Label: tr("历史记录分页"), PreviousLabel: tr("上一页"), NextLabel: tr("下一页"),
			Children: []node{label(fmt.Sprintf("%d / %d", w.clientHistoryPage, pages))}, OnChange: func(page int) { w.clientHistoryPage = page; w.redraw() },
		}}})
	}
	return nodes
}
