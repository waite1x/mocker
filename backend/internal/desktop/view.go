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
		message.Set("已复制")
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
	refresh := func() { revision.Update(func(value int) int { return value + 1 }) }
	ui.Column().Style(layout.Width(layout.Fill), layout.Height(layout.Fill), layout.Padding(20), layout.Gap(14)).Children(func() {
		ui.Row().Style(layout.Gap(12)).Children(func() {
			ui.Text("Mock API Studio").Style(layout.FontSize(22))
			ui.Text("端口 " + app.Config.Port)
			ui.Button("刷新").OnClick(refresh)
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
					ui.Text("项目")
					for _, project := range projects {
						ui.Button(project.Name).Disabled(project.ID == active.ID).OnClick(func() { selectProject(project.ID) })
					}
					name := ui.NewSignal("")
					ui.TextInput(name).Placeholder("项目名称")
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
						ui.PrimaryButton("新建").OnClick(func() { save("") })
						ui.Button("重命名").OnClick(func() { save(active.ID) })
					})
					ui.Text("主题")
					theme := ui.NewSignal(source)
					ui.SelectNamed(theme, []string{"system", "light", "dark"}, func(value string) string {
						return map[string]string{"system": "跟随系统", "light": "浅色", "dark": "深色"}[value]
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
						ui.Button("复制 ID").OnClick(func() { copyText(message, active.ID) })
						ui.Button("复制 Mock 地址").OnClick(func() { copyText(message, address) })
					})
					ui.Text(address)
					ui.Tabs(page, "概览", "Mock 接口", "请求日志", "HTTP 请求", "环境", "帮助")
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
							showHelp(settings["locale"])
						}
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
	ui.Text(fmt.Sprintf("接口 %d / %d 启用      响应 %d / %d 启用      请求 %d      错误 %d", stats.EnabledEndpoints, stats.Endpoints, stats.EnabledVariants, stats.Variants, stats.Requests, stats.Errors))
	ui.Text("最近请求").Style(layout.FontSize(18))
	if len(stats.Recent) == 0 {
		ui.Text("暂无请求")
	}
	for _, entry := range stats.Recent {
		ui.Text(fmt.Sprintf("%s    %d    %s    %s    %d ms", entry.CreatedAt.Local().Format("15:04:05"), entry.Status, entry.Method, entry.Path, entry.DurationMs))
	}
}
