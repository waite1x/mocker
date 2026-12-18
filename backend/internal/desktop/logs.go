package desktop

import (
	"fmt"

	layout "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waite1x/mocker/internal/mockapi"
)

var methods = []string{"ANY", "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}

func row(content func()) {
	ui.Row().Style(layout.Gap(8), layout.Align(layout.Center)).Children(content)
}

func confirm(label string, run func()) {
	armed := ui.NewSignal(false)
	ui.Button(label).OnClick(func() { armed.Set(true) })
	ui.AlertDialog(armed, label, tr("此操作无法撤销。"),
		ui.AlertButton{Label: tr("取消")},
		ui.AlertButton{Label: tr("确认") + label, Destructive: true, OnClick: run})
}

func logs(store *mockapi.Store, message *ui.Signal[string]) {
	search, method, status := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	revision := ui.NewSignal(0)
	ui.Toolbar(func() {
		ui.SearchField(search).Placeholder(tr("路径或匹配规则")).Style(layout.Width(225))
		ui.SelectNamed(method, append([]string{""}, methods[1:]...), func(value string) string {
			if value == "" {
				return tr("全部方法")
			}
			return value
		})
		ui.SelectNamed(status, []string{"", "success", "error"}, func(value string) string {
			return map[string]string{"": tr("全部状态"), "success": tr("成功"), "error": tr("错误")}[value]
		})
		ui.Spacer()
		confirm(tr("清空日志"), func() {
			if err := store.ClearRequestLogs(); err != nil {
				message.Set(err.Error())
				return
			}
			revision.Update(func(value int) int { return value + 1 })
		})
	}).Style(layout.Width(layout.Fill))
	ui.Dynamic(func() {
		query, verb, filter := search.Get(), method.Get(), status.Get()
		revision.Get()
		page := ui.NewSignal(1)
		ui.Dynamic(func() {
			current := page.Get()
			data, err := store.ListRequestLogs(query, verb, filter, current, 25)
			if err != nil {
				ui.Text(err.Error())
				return
			}
			total := data["total"].(int)
			requestTable(data["logs"].([]mockapi.RequestLog), message)
			ui.Toolbar(func() {
				ui.Spacer()
				ui.Button(tr("首页")).Disabled(current == 1).OnClick(func() { page.Set(1) })
				ui.Button(tr("上一页")).Disabled(current == 1).OnClick(func() { page.Set(current - 1) })
				ui.Text(fmt.Sprintf(tr("第 %d 页 · 共 %d 条"), current, total))
				ui.Button(tr("下一页")).Disabled(current*25 >= total).OnClick(func() { page.Set(current + 1) })
			}).Style(layout.Width(layout.Fill))
		})
	})
}

func requestTable(entries []mockapi.RequestLog, message *ui.Signal[string]) {
	if len(entries) == 0 {
		ui.Spacer()
		ui.Row().Style(layout.Width(layout.Fill)).Children(func() {
			ui.Spacer()
			ui.Text(tr("暂无请求")).Style(layout.TextColor(layout.Palette.TextMuted))
			ui.Spacer()
		})
		ui.Spacer()
		return
	}
	columns := []ui.TableColumn{
		{Title: tr("方法"), Width: 80, MinWidth: 65, Frozen: true},
		{Title: tr("路径"), MinWidth: 115},
		{Title: tr("状态码"), Width: 74, MinWidth: 65},
		{Title: tr("匹配规则"), Width: 115, MinWidth: 85},
		{Title: tr("耗时"), Width: 80, Align: layout.End},
		{Title: tr("时间"), Width: 165},
	}
	selected := ui.NewSignal(entries[0].ID)
	copyPath := func(entry mockapi.RequestLog) { copyText(message, entry.Path) }
	ui.Table(entries, func(entry mockapi.RequestLog) string { return entry.ID }, columns, func(entry mockapi.RequestLog, col int) {
		switch col {
		case 0:
			ui.Badge(entry.Method)
		case 1:
			ui.Text(entry.Path).Style(layout.SingleLine(true))
		case 2:
			ui.Text(fmt.Sprint(entry.Status))
		case 3:
			if entry.MatchedRuleName == nil {
				ui.Text(tr("未匹配")).Style(layout.TextColor(layout.Palette.TextMuted))
			} else {
				ui.Text(*entry.MatchedRuleName).Style(layout.SingleLine(true))
			}
		case 4:
			ui.Text(fmt.Sprintf("%d ms", entry.DurationMs))
		case 5:
			ui.Text(entry.CreatedAt.Local().Format("2006-01-02 15:04:05"))
		}
	}).RowHeight(35).Select(selected).OnActivate(copyPath).CellMenu(func(menu *ui.Menu, entry mockapi.RequestLog, _ int) {
		menu.Item(tr("复制路径")).OnClick(func() { copyPath(entry) })
	}).Label(tr("请求日志")).Style(layout.Width(layout.Fill), layout.Grow(1))
	ui.DynamicOn(selected.Get, func(id string) {
		for _, entry := range entries {
			if entry.ID != id {
				continue
			}
			ui.Toolbar(func() {
				ui.Button(tr("复制路径")).OnClick(func() { copyPath(entry) })
				ui.Text(entry.Path).Style(layout.SingleLine(true), layout.TextColor(layout.Palette.TextMuted))
			}).Style(layout.Width(layout.Fill))
			break
		}
	})
}
