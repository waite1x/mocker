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
	page := ui.NewSignal(0)
	locale := settings["locale"]
	if locale != "en" && locale != "zh-TW" {
		locale = "zh-CN"
	}
	language := ui.NewSignal(locale)
	refresh := func() { revision.Update(func(value int) int { return value + 1 }) }
	ui.DynamicOn(language.Get, func(lang string) {
		currentLanguage.Store(&lang)
		ui.Column().Style(layout.Width(layout.Fill), layout.Height(layout.Fill), layout.Padding(20), layout.Gap(14)).Children(func() {
			ui.Row().Style(layout.Gap(12)).Children(func() {
				ui.Text("Mock API Studio").Style(layout.FontSize(22))
				ui.Text(tr("端口 ") + app.Config.Port)
				ui.Button(tr("刷新")).OnClick(refresh)
				ui.Text(message)
			})
			ui.Dynamic(func() {
				revision.Get()
				projects, err := app.Store.ListProjects()
				if err != nil {
					ui.Text(err.Error())
					return
				}
				active := projects[0]
				for _, project := range projects {
					if project.ID == selected.Get() {
						active = project
					}
				}
				ui.Row().Style(layout.Gap(24), layout.Grow(1), layout.Width(layout.Fill)).Children(func() {
					ui.ScrollView().Style(layout.Width(190), layout.Gap(8), layout.Height(layout.Fill)).Children(func() {
						ui.Text(tr("项目"))
						for _, project := range projects {
							ui.Button(project.Name).Disabled(project.ID == active.ID).OnClick(func() { selectProject(project.ID) })
						}
						name := ui.NewSignal("")
						ui.TextInput(name).Placeholder(tr("项目名称"))
						save := func(id string) {
							project, err := app.Store.SaveProject(id, name.Get())
							if err != nil {
								message.Set(err.Error())
								return
							}
							message.Set("")
							selectProject(project.ID)
							refresh()
						}
						ui.Row().Style(layout.Gap(8)).Children(func() {
							ui.PrimaryButton(tr("新建")).OnClick(func() { save("") })
							ui.Button(tr("重命名")).OnClick(func() { save(active.ID) })
						})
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
					store, err := app.Store.ProjectStore(active.ID)
					if err != nil {
						ui.Text(err.Error())
						return
					}
					ui.Column().Style(layout.Gap(12), layout.Grow(1), layout.Height(layout.Fill)).Children(func() {
						address := mockAddress(app.Config, active.ID)
						row(func() {
							ui.Text(active.Name).Style(layout.FontSize(20))
							ui.Button(tr("复制 ID")).OnClick(func() { copyText(message, active.ID) })
							ui.Button(tr("复制 Mock 地址")).OnClick(func() { copyText(message, address) })
						})
						ui.Text(address)
						ui.Tabs(page, tr("概览"), tr("Mock 接口"), tr("请求日志"), tr("HTTP 请求"), tr("环境"), tr("帮助"))
						ui.DynamicOn(page.Get, func(index int) {
							switch index {
							case 0:
								dashboard(store)
							case 1:
								mocks(store, message)
							case 2:
								logs(store, message)
							case 3:
								requests(store, message)
							case 4:
								environments(store, message)
							case 5:
								showHelp(lang)
							}
						})
					})
				})
			})
		})
	})
}

func dashboard(store *mockapi.Store) {
	stats, err := store.Dashboard()
	if err != nil {
		ui.Text(err.Error())
		return
	}
	ui.Text(fmt.Sprintf(tr("接口 %d / %d 启用      响应 %d / %d 启用      请求 %d      错误 %d"), stats.EnabledEndpoints, stats.Endpoints, stats.EnabledVariants, stats.Variants, stats.Requests, stats.Errors))
	ui.Text(tr("最近请求")).Style(layout.FontSize(18))
	if len(stats.Recent) == 0 {
		ui.Text(tr("暂无请求"))
	}
	for _, entry := range stats.Recent {
		ui.Text(fmt.Sprintf("%s    %d    %s    %s    %d ms", entry.CreatedAt.Local().Format("15:04:05"), entry.Status, entry.Method, entry.Path, entry.DurationMs))
	}
}
