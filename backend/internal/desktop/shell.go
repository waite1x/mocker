package desktop

import (
	"fmt"
	"net/url"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) view() {
	a.notifications()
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
	ui.Shortcut(ui.Cmd, ui.KeyS, func() { a.saveEditor(false) })
	ui.Shortcut(ui.Cmd, ui.KeyR, a.refreshProjects)
	ui.Shortcut(0, ui.KeyF1, func() { a.page.Set("help") })
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() { a.page.Set("settings") })
	ui.Column().Style(frame).Children(func() {
		ui.DynamicOn(a.locale.Get, func(string) { a.toolbar() })
		ui.Divider()
		ui.Row().Style(field, s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Dynamic(func() {
				a.locale.Get()
				if !a.compact.Get() {
					a.navigation()
				}
			})
			ui.Column().Style(flexible, s.Height(s.Fill)).Children(func() {
				ui.Effect(func() {
					a.selected.Get()
					a.switchOpenTabs(a.server, a.selected.Peek())
					a.refreshProjectData()
					a.refreshEndpoints()
					a.refreshLogs()
				})
				ui.DynamicOn(a.locale.Get, func(string) {
					a.promptDialog()
					ui.DynamicOn(a.page.Get, func(page string) {
						pageFor(page).view(a)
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
	bar := ui.Current().TitleBar()
	ui.Row().DragWindow().Style(s.Dynamic(func() s.Attr {
		room := bar.Get()
		height := max(room.Height, 60)
		return s.Of(s.Width(s.Fill), s.MinWidth(0), s.Height(height), s.Padding(10, room.Right+12, 10, room.Left+12), s.Gap(6), s.Align(s.Center))
	})).Children(func() {
		ui.Dynamic(func() {
			if a.compact.Get() {
				ui.MenuButton("☰", func(m *ui.Menu) {
					for i, p := range destinations {
						if i == 2 || i == 4 {
							m.Separator()
						}
						m.Item(a.tr(p.title)).Checked(a.page.Peek() == p.id).OnClick(func() { a.page.Set(p.id) })
					}
				}).Label(a.tr("工作区"))
			} else {
				ui.Button("ReqMocker").Style(flatButton, s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.FontSize(16)).OnClick(func() { a.page.Set("mocks") })
			}
		})
		ui.Spacer()
		a.downloadButton()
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
		}).Label(a.tr("选择项目")).Style(s.Width(180)).OnChange(func() {
			id := a.selected.Peek()
			a.saveActiveProject(id)
			a.switchOpenTabs(a.server, id)
		})
	})
}

func (a *app) base() string { return "/projects/" + url.PathEscape(a.selected.Get()) }
