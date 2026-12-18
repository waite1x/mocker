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
	ui.DynamicOn(armed.Get, func(open bool) {
		if open {
			ui.Button(tr("确认") + label).OnClick(func() { armed.Set(false); run() })
			ui.Button(tr("取消")).OnClick(func() { armed.Set(false) })
		} else {
			ui.Button(label).OnClick(func() { armed.Set(true) })
		}
	})
}

func logs(store *mockapi.Store, message *ui.Signal[string]) {
	search, method, status := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	page := ui.NewSignal(1)
	revision := ui.NewSignal(0)
	row(func() {
		ui.TextInput(search).Placeholder(tr("路径或匹配规则")).Style(layout.Width(170))
		ui.SelectNamed(method, append([]string{""}, methods[1:]...), func(value string) string {
			if value == "" {
				return tr("全部方法")
			}
			return value
		})
		ui.SelectNamed(status, []string{"", "success", "error"}, func(value string) string {
			return map[string]string{"": tr("全部状态"), "success": tr("成功"), "error": tr("错误")}[value]
		})
		confirm(tr("清空日志"), func() {
			if err := store.ClearRequestLogs(); err != nil {
				message.Set(err.Error())
				return
			}
			page.Set(1)
			revision.Update(func(value int) int { return value + 1 })
		})
	})
	ui.Dynamic(func() {
		query, verb, filter := search.Get(), method.Get(), status.Get()
		revision.Get()
		ui.Dynamic(func() {
			current := page.Get()
			data, err := store.ListRequestLogs(query, verb, filter, current, 25)
			if err != nil {
				ui.Text(err.Error())
				return
			}
			total := data["total"].(int)
			row(func() {
				ui.Button(tr("首页")).Disabled(current == 1).OnClick(func() { page.Set(1) })
				ui.Button(tr("上一页")).Disabled(current == 1).OnClick(func() { page.Set(current - 1) })
				ui.Text(fmt.Sprintf(tr("第 %d 页 · 共 %d 条"), current, total))
				ui.Button(tr("下一页")).Disabled(current*25 >= total).OnClick(func() { page.Set(current + 1) })
			})
			ui.ScrollView().Style(layout.Grow(1), layout.Gap(8), layout.Width(layout.Fill)).Children(func() {
				for _, entry := range data["logs"].([]mockapi.RequestLog) {
					rule := tr("未匹配")
					if entry.MatchedRuleName != nil {
						rule = *entry.MatchedRuleName
					}
					row(func() {
						ui.Button(tr("复制路径")).OnClick(func() { copyText(message, entry.Path) })
						ui.Text(fmt.Sprintf("%s   %d   %s   %s   %d ms   %s", entry.CreatedAt.Local().Format("01-02 15:04:05"), entry.Status, entry.Method, entry.Path, entry.DurationMs, rule))
					})
				}
			})
		})
	})
}
