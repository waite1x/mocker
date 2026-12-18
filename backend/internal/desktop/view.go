package desktop

import (
	"fmt"
	"net"
	"strings"

	layout "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waite1x/mocker/internal/application"
	"github.com/waite1x/mocker/internal/mockapi"
)

func copyText(message *ui.Signal[string], value string) {
	ui.Current().WriteClipboardThen(value, func(err error) {
		if err != nil {
			message.Set(err.Error())
			return
		}
		message.Set(tr("已复制"))
	})
}

func mockAddress(config mockapi.Config, id string) string {
	host := config.Hostname
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	prefix := strings.Trim(config.MockPrefix, "/")
	if prefix == "" {
		prefix = "mock"
	}
	base := strings.Trim(config.BasePath, "/")
	if base != "" {
		base = "/" + base
	}
	return "http://" + net.JoinHostPort(host, config.Port) + base + "/" + prefix + "/" + id
}

func View(app *application.Application, applyTheme func(string)) {
	settings, err := app.Store.ListAppSettings()
	if err != nil {
		ui.Text(err.Error())
		return
	}
	selected := ui.NewSignal(settings["desktop-active-project"])
	source := settings["theme"]
	if source != "light" && source != "dark" {
		source = "system"
	}
	applyTheme(source)
	revision := ui.NewSignal(0)
	message := ui.NewSignal("")
	selectProject := func(id string) {
		if err := app.Store.PutAppSetting("desktop-active-project", id); err != nil {
			message.Set(err.Error())
			return
		}
		selected.Set(id)
	}
	page := ui.NewSignal("overview")
	width := ui.NewSignal(float32(215))
	locale := settings["locale"]
	if locale != "en" && locale != "zh-TW" {
		locale = "zh-CN"
	}
	language := ui.NewSignal(locale)
	refresh := func() { revision.Update(func(value int) int { return value + 1 }) }
	ui.DynamicOn(language.Get, func(lang string) {
		currentLanguage.Store(&lang)
		ui.Dynamic(func() {
			revision.Get()
			projects, err := app.Store.ListProjects()
			if err != nil {
				ui.Text(err.Error())
				return
			}
			active := projects[0]
			names := map[string]string{}
			var ids []string
			for _, p := range projects {
				ids = append(ids, p.ID)
				names[p.ID] = p.Name
				if p.ID == selected.Get() {
					active = p
				}
			}
			store, err := app.Store.ProjectStore(active.ID)
			if err != nil {
				ui.Text(err.Error())
				return
			}
			address := mockAddress(app.Config, active.ID)
			ui.Split(width, func() {
				ui.Column().Style(layout.Height(layout.Fill), layout.Width(layout.Fill), layout.Background(layout.Palette.Surface)).Children(func() {
					ui.Column().Style(layout.Padding(14), layout.Gap(8)).Children(func() {
						ui.Text("Mock API Studio").Style(layout.FontSize(18))
						project := ui.NewSignal(active.ID)
						ui.SelectNamed(project, ids, func(id string) string { return names[id] }).OnChange(func() { message.Set(""); selectProject(project.Peek()) }).Style(layout.Width(layout.Fill))
						projectActions(app, active, func(id string) { message.Set(""); selectProject(id); refresh() }, message)
					})
					ui.Divider()
					ui.Sidebar(page, func() {
						ui.SidebarSection("Mock Server", nil, func() {
							ui.SidebarItem("overview", overviewIcon, tr("概览"))
							ui.SidebarItem("mocks", routesIcon, tr("Mock 接口"))
							ui.SidebarItem("logs", logsIcon, tr("请求日志"))
						})
						ui.SidebarSection("HTTP Client", nil, func() {
							ui.SidebarItem("http", sendIcon, tr("HTTP 请求"))
							ui.SidebarItem("env", settingsIcon, tr("环境"))
						})
						ui.SidebarItem("help", helpIcon, tr("帮助")).Style(layout.Margin(10, 0))
					}).Style(layout.Grow(1), layout.Width(layout.Fill))
					ui.Divider()
					ui.Column().Style(layout.Padding(14), layout.Gap(6)).Children(func() {
						ui.Text(tr("语言"))
						choice := ui.NewSignal(lang)
						ui.SelectNamed(choice, []string{"zh-CN", "zh-TW", "en"}, func(key string) string {
							return map[string]string{"zh-CN": "简体中文", "zh-TW": "繁體中文", "en": "English"}[key]
						}).OnChange(func() {
							next := choice.Peek()
							if err := app.Store.PutAppSetting("locale", next); err != nil {
								choice.Set(lang)
								message.Set(err.Error())
								return
							}
							message.Set("")
							language.Set(next)
						})
						ui.Text(tr("主题"))
						theme := ui.NewSignal(source)
						ui.SelectNamed(theme, []string{"system", "light", "dark"}, func(value string) string {
							return map[string]string{"system": tr("跟随系统"), "light": tr("浅色"), "dark": tr("深色")}[value]
						}).OnChange(func() {
							next := theme.Peek()
							if err := app.Store.PutAppSetting("theme", next); err != nil {
								theme.Set(source)
								message.Set(err.Error())
								return
							}
							source = next
							applyTheme(next)
						})
					})
				})
			}, func() {
				ui.Column().Style(layout.Height(layout.Fill), layout.Width(layout.Fill)).Children(func() {
					ui.Toolbar(func() {
						ui.Text(active.Name).Style(layout.FontSize(16), layout.SingleLine(true))
						ui.Spacer()
						ui.Button(tr("复制 ID")).OnClick(func() { copyText(message, active.ID) })
						ui.Button(tr("复制 Mock 地址")).OnClick(func() { copyText(message, address) })
						ui.Button(tr("刷新")).OnClick(func() { message.Set(""); refresh() })
					}).Style(layout.Width(layout.Fill), layout.Padding(10, 16))
					ui.Divider()
					ui.Column().Style(layout.Grow(1), layout.Width(layout.Fill), layout.Padding(18), layout.Gap(12)).Children(func() {
						ui.DynamicOn(page.Get, func(id string) {
							switch id {
							case "overview":
								dashboard(store, page)
							case "mocks":
								mocks(store, message)
							case "logs":
								logs(store, message)
							case "http":
								requests(store, message)
							case "env":
								environments(store, message)
							case "help":
								showHelp(lang)
							}
						})
					})
					ui.Divider()
					ui.Row().Style(layout.Padding(7, 14), layout.Align(layout.Center), layout.Gap(12)).Children(func() {
						ui.Badge(tr("端口 ") + app.Config.Port)
						ui.Text(address).Style(layout.SingleLine(true), layout.TextColor(layout.Palette.TextMuted))
						ui.Spacer()
						ui.Text(message).Style(layout.SingleLine(true))
					})
				})
			}).Limits(ui.SplitLimits{FirstMin: 185, FirstMax: 310, SecondMin: 680}).Style(layout.Width(layout.Fill), layout.Height(layout.Fill))
		})
	})
}

func projectActions(app *application.Application, active mockapi.Project, done func(string), message *ui.Signal[string]) {
	mode := ui.NewSignal("")
	ui.DynamicOn(mode.Get, func(action string) {
		if action == "" {
			ui.Toolbar(func() {
				ui.Button(tr("新建")).OnClick(func() { mode.Set("create") })
				ui.Button(tr("重命名")).OnClick(func() { mode.Set("rename") })
			})
			return
		}
		id, initial := "", ""
		if action == "rename" {
			id, initial = active.ID, active.Name
		}
		name := ui.NewSignal(initial)
		save := func() {
			project, err := app.Store.SaveProject(id, name.Peek())
			if err != nil {
				message.Set(err.Error())
				return
			}
			done(project.ID)
		}
		ui.TextInput(name).Placeholder(tr("项目名称")).OnSubmit(save).Style(layout.Width(layout.Fill))
		row(func() {
			ui.PrimaryButton(tr("保存")).OnClick(save)
			ui.Button(tr("取消")).OnClick(func() { mode.Set("") })
		})
	})
}

func dashboard(store *mockapi.Store, page *ui.Signal[string]) {
	stats, err := store.Dashboard()
	if err != nil {
		ui.Text(err.Error())
		return
	}
	ui.Text(tr("概览")).Style(layout.FontSize(23))
	ui.Row().Style(layout.Width(layout.Fill), layout.Gap(12)).Children(func() {
		metric := func(label, value string) {
			ui.Column().Style(layout.Grow(1), layout.Width(0), layout.Padding(16), layout.Gap(10), layout.Background(layout.Palette.Surface), layout.Radius(9)).Children(func() {
				ui.Text(label).Style(layout.TextColor(layout.Palette.TextMuted))
				ui.Text(value).Style(layout.FontSize(24))
			})
		}
		metric(tr("已启用接口"), fmt.Sprintf("%d / %d", stats.EnabledEndpoints, stats.Endpoints))
		metric(tr("已启用响应"), fmt.Sprintf("%d / %d", stats.EnabledVariants, stats.Variants))
		metric(tr("请求总数"), fmt.Sprint(stats.Requests))
		metric(tr("错误"), fmt.Sprint(stats.Errors))
	})
	ui.Divider()
	ui.Toolbar(func() {
		ui.Text(tr("最近请求")).Style(layout.FontSize(18))
		ui.Spacer()
		ui.Button(tr("查看全部")).OnClick(func() { page.Set("logs") })
	}).Style(layout.Width(layout.Fill))
	if len(stats.Recent) == 0 {
		ui.Spacer()
		ui.Column().Style(layout.Width(layout.Fill), layout.Align(layout.Center), layout.Gap(14)).Children(func() {
			ui.Icon(sendIcon).Style(layout.Width(34), layout.Height(34), layout.TextColor(layout.Palette.Accent))
			ui.Text(tr("暂无请求")).Style(layout.FontSize(18))
			ui.Text(tr("访问项目的 Mock 地址后，请求记录会显示在这里。")).Style(layout.TextColor(layout.Palette.TextMuted))
			row(func() {
				ui.PrimaryButton(tr("管理接口")).OnClick(func() { page.Set("mocks") })
				ui.Button(tr("打开请求工具")).OnClick(func() { page.Set("http") })
			})
		})
		ui.Spacer()
		return
	}
	ui.ScrollView().Style(layout.Width(layout.Fill), layout.Grow(1), layout.Gap(10)).Children(func() {
		for _, entry := range stats.Recent {
			ui.Row().Style(layout.Width(layout.Fill), layout.Align(layout.Center), layout.Gap(16)).Children(func() {
				ui.Text(entry.CreatedAt.Local().Format("15:04:05")).Style(layout.TextColor(layout.Palette.TextMuted))
				ui.Badge(fmt.Sprint(entry.Status))
				ui.Text(entry.Method).Style(layout.Width(70))
				ui.Text(entry.Path).Style(layout.SingleLine(true), layout.Grow(1))
				ui.Text(fmt.Sprintf("%d ms", entry.DurationMs))
			})
			ui.Divider()
		}
	})
}
