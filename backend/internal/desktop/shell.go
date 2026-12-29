package desktop

import (
	"fmt"
	"net/url"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) view() {
	ui.Shortcut(ui.Cmd, ui.KeyT, func() { a.addRequestTab(); a.page.Set("client") })
	ui.Shortcut(ui.Cmd, ui.KeyW, func() {
		if d := a.activeTab.Peek(); d != nil && a.page.Peek() == "client" {
			a.closeRequestTab(d)
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyEnter, func() {
		if d := a.activeTab.Peek(); d != nil && a.page.Peek() == "client" {
			a.sendRequest(d)
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyS, func() {
		if a.page.Peek() == "client" {
			a.saveRequestToCollection()
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyR, a.refreshProjects)
	ui.Shortcut(0, ui.KeyF1, func() { a.page.Set("help") })
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() { a.page.Set("settings") })
	ui.Column().Style(frame).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0))).Children(func() {
			ui.Dynamic(func() {
				a.locale.Get()
				if a.compact.Get() {
					return
				}
				ui.Sidebar(a.page, func() {
					ui.SidebarSection(a.tr("工作区"), ui.NewSignal(true), func() {
						ui.SidebarItem("projects", nil, a.tr("项目"))
						ui.SidebarItem("mocks", nil, a.tr("Mock 接口"))
						ui.SidebarItem("collections", nil, a.tr("请求集合"))
						ui.SidebarItem("client", nil, a.tr("HTTP 请求"))
						ui.SidebarItem("environments", nil, a.tr("环境变量"))
						ui.SidebarItem("history", nil, a.tr("访问日志"))
						ui.SidebarItem("help", nil, a.tr("使用指南"))
					})
					ui.SidebarSection(a.tr("应用设置"), ui.NewSignal(true), func() {
						ui.SidebarItem("settings", nil, a.tr("偏好设置"))
					})
				}).Style(s.Of(s.Width(220), s.MinWidth(200), s.Height(s.Fill)))
			})
			ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Height(s.Fill))).Children(func() {
				ui.Effect(func() {
					a.selected.Get()
					a.switchOpenTabs(a.server, a.selected.Peek())
					a.refreshProjectData()
					a.refreshEndpoints()
					a.refreshLogs()
				})
				ui.DynamicOn(a.locale.Get, func(string) {
					a.toolbar()
					ui.Divider()
					ui.DynamicOn(a.page.Get, func(page string) {
						switch page {
						case "projects":
							a.projectsView()
						case "mocks":
							a.mocksView()
						case "collections":
							a.collectionsView()
						case "client":
							a.clientView()
						case "environments":
							a.environmentsView()
						case "history":
							a.historyView()
						case "settings":
							a.settingsView()
						case "help":
							a.helpView()
						default:
							a.projectsView()
						}
					})
				})
			})
		})
		ui.DynamicOn(a.locale.Get, func(string) {
			ui.AlertDialog(a.deleteOpen,
				func() string { return fmt.Sprintf(a.tr("删除%s %q？"), a.deleteKind.Get(), a.deleteName.Get()) }, a.tr("此操作不可撤销。"), ui.AlertButton{Label: a.tr("取消")},
				ui.AlertButton{Label: a.tr("删除"), Destructive: true, OnClick: a.confirmDelete},
			)
		})
	})
}

func (a *app) toolbar() {
	ui.Row().Style(s.Of(s.Width(s.Fill), s.MinWidth(0), s.Height(48), s.Padding(10, 14), s.Gap(12), s.Align(s.Center))).Children(func() {
		ui.Dynamic(func() {
			if a.compact.Get() {
				ui.SelectNamed(a.page, []string{"projects", "mocks", "collections", "client", "environments", "history", "help", "settings"}, func(id string) string {
					return a.tr(map[string]string{"projects": "项目", "mocks": "Mock 接口", "collections": "请求集合", "client": "HTTP 请求", "environments": "环境变量", "history": "访问日志", "help": "使用指南", "settings": "偏好设置"}[id])
				}).Style(s.Width(190))
			} else {
				ui.Text("ReqMocker").Style(s.FontWeight(s.Bold))
			}
		})
		ui.Spacer()
		ui.SelectNamed(a.selected, func() []string {
			ids := make([]string, 0, len(a.projects.Get()))
			for _, p := range a.projects.Get() {
				ids = append(ids, p.ID)
			}
			return ids
		}, func(id string) string {
			for _, p := range a.projects.Get() {
				if p.ID == id {
					return p.Name
				}
			}
			return a.tr("选择项目")
		}).Label(a.tr("项目")).Style(s.Width(240)).OnChange(func() {
			id := a.selected.Peek()
			a.saveActiveProject(id)
			a.switchOpenTabs(a.server, id)
		})
		ui.Button(a.tr("刷新")).OnClick(a.refreshProjects)
	})
}

func (a *app) base() string { return "/projects/" + url.PathEscape(a.selected.Get()) }
