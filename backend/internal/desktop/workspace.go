package desktop

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	content   = s.Of(field, s.Grow(1), s.MinHeight(0), s.Padding(14, 16), s.Gap(10))
	actionRow = s.Of(field, s.Gap(8), s.Align(s.Center))

	flexible     = s.Of(s.Grow(1), s.MinWidth(0))
	itemName     = s.Of(flexible, s.SingleLine(true), s.FontWeight(s.Medium))
	panel        = s.Of(field, s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8), s.Padding(12), s.Gap(10))
	tableControl = s.Of(s.Width(s.Fill), s.MinWidth(0))
)

type destination struct {
	id, title string
	icon      *ui.SVG
	view      func(*app)
}

func lineIcon(path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="` + path + `"/></svg>`))
}

var projectIcon = lineIcon("M3 3H10V10H3Z M14 3H21V10H14Z M3 14H10V21H3Z M14 14H21V21H14Z")

var destinations = []destination{
	{"mocks", "管理 API", lineIcon("M8 6L2 12L8 18 M16 6L22 12L16 18 M14 3L10 21"), (*app).mocksView},
	{"history", "请求记录", lineIcon("M3 5H5 M9 5H21 M3 12H5 M9 12H21 M3 19H5 M9 19H21"), (*app).historyView},
	{"client", "发送请求", lineIcon("M2 10L22 2L14 22L10 14Z M10 14L22 2"), (*app).clientView},
	{"environments", "环境设置", lineIcon("M3 7H7 M11 7H21 M7 5H11V9H7Z M3 17H13 M17 17H21 M13 15H17V19H13Z"), (*app).environmentsView},
	{"projects", "项目", projectIcon, (*app).projectsView},
	{"help", "帮助", lineIcon("M12 6Q7 3 2 5V19Q7 17 12 20Q17 17 22 19V5Q17 3 12 6V20"), (*app).helpView},
	{"settings", "设置", lineIcon("M12 2L21 7V17L12 22L3 17V7Z M16 12A4 4 0 1 1 8 12A4 4 0 1 1 16 12"), (*app).settingsView},
}

func pageFor(id string) destination {
	for _, p := range destinations {
		if p.id == id {
			return p
		}
	}
	return destinations[0]
}

func (a *app) navigation() {
	ui.Column().Style(s.Width(210), s.Height(s.Fill), s.Background(s.Palette.Surface), s.NoShrink(true)).Children(func() {
		ui.Sidebar(a.page, func() {
			for _, group := range []struct {
				title string
				pages []destination
			}{{"Mock 服务器", destinations[:2]}, {"HTTP 请求", destinations[2:4]}} {
				ui.SidebarSection(a.tr(group.title), ui.NewSignal(true), func() {
					for _, p := range group.pages {
						ui.SidebarItem(p.id, p.icon, a.tr(p.title)).Style(s.Height(36))
					}
				})
			}
			for _, p := range destinations[4:] {
				ui.SidebarItem(p.id, p.icon, a.tr(p.title)).Style(s.Height(38))
			}
		}).Style(field, s.Grow(1), s.MinHeight(0))
		ui.Column().Style(field, s.Padding(16), s.Gap(6)).Children(func() {
			ui.Text(a.tr("Mock 服务入口")).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(12))
			ui.Text(a.servicePath).Style(field, s.Font("monospace"), s.FontSize(12)).Tooltip(a.tr("复制地址")).OnClick(func() {
				ui.Current().WriteClipboard(a.server + a.servicePath())
				a.message.Set(a.tr("已复制地址"))
			})
		})
	})
}

func (a *app) prompt(title, submit string, value *ui.Signal[string], fn func()) {
	a.promptTitle, a.promptLabel, a.promptValue, a.promptSubmit = title, submit, value, fn
	a.promptOpen.Set(true)
}

func (a *app) promptDialog() {
	ui.Dialog(a.promptOpen, func(box ui.Element) {
		submit := func() {
			if strings.TrimSpace(a.promptValue.Peek()) != "" {
				a.promptOpen.Set(false)
				a.promptSubmit()
			}
		}
		box.Style(s.Width(400), s.Padding(20), s.Gap(14)).Children(func() {
			ui.Text(a.promptTitle).Style(s.FontSize(17), s.FontWeight(s.Bold))
			ui.TextInput(a.promptValue).OnSubmit(submit).Style(field)
			ui.Row().Style(actionRow).Children(func() {
				ui.Spacer()
				ui.Button(a.tr("取消")).OnClick(func() { a.promptOpen.Set(false) })
				ui.PrimaryButton(a.promptLabel).Disabled(func() bool { return strings.TrimSpace(a.promptValue.Get()) == "" }).OnClick(submit)
			})
		})
	})
}

func heading(title string, actions func()) {
	ui.Row().Style(actionRow, s.Height(42)).Children(func() {
		ui.Text(title).Style(s.FontSize(21), s.FontWeight(s.Bold))
		ui.Spacer()
		if actions != nil {
			actions()
		}
	})
}

func emptyHint(label string) {
	ui.Text(label).Style(field, s.Padding(24, 12), s.TextColor(s.Palette.TextMuted))
}

func tableContentHeight(count func() int) s.Attr {
	return s.Dynamic(func() s.Attr {
		return s.Height(float32(max(count(), 0))*editableTableRowHeight + 33)
	})
}

const editableTableRowHeight float32 = 44
