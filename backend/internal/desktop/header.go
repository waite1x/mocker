package desktop

import (
	"net/url"
	"runtime"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var flatButton = s.Of(s.Background(s.Transparent), s.BorderWidth(0), s.Hover(s.Background(s.Palette.SurfaceHover)), s.Padding(6, 8))

func (a *app) servicePath() string {
	return strings.TrimRight(a.mockPrefix.Get(), "/") + "/" + url.PathEscape(a.selected.Get())
}

func (a *app) preferenceMenus() {
	menu := func(title, key string, current *ui.Signal[string], options [][2]string) {
		ui.Button(a.tr(title)).Style(flatButton).PopoverMenuButton(func(m *ui.Menu) {
			for _, option := range options {
				m.Item(a.tr(option[1])).Checked(current.Peek() == option[0]).OnClick(func() {
					current.Set(option[0])
					a.savePreference(key, option[0])
				})
			}
		})
	}
	menu("语言", "locale", a.locale, [][2]string{{"en", "English"}, {"zh-CN", "简体中文"}, {"zh-TW", "繁體中文"}})
	a.accentSettings()
	menu("主题", "theme", a.theme, [][2]string{{"light", "浅色"}, {"dark", "深色"}, {"system", "跟随系统"}})
}

func (a *app) downloadButton() {
	open := ui.NewSignal(false)
	packages := ui.NewSignalFunc([]map[string]any{}, nil)
	ui.Button(a.tr("下载本地版")).Style(flatButton).OnClick(func() {
		a.async("GET", "/downloads", nil, func(result map[string]any, err error) {
			if err != nil {
				a.message.Set(err.Error())
				return
			}
			packages.Set(objects(result["data"]))
			open.Set(true)
		})
	})
	ui.Dialog(open, func(box ui.Element) {
		box.Style(s.Width(380), s.Padding(18), s.Gap(10)).Children(func() {
			ui.Text(a.tr("下载本地版")).Style(s.FontWeight(s.Bold))
			systems := []string{}
			archives := map[string][]map[string]any{}
			for _, pkg := range packages.Get() {
				os, file := text(pkg, "os"), text(pkg, "filename")
				if os == "windows" && !strings.HasSuffix(file, ".zip") || os != "windows" && !strings.HasSuffix(file, ".tar.gz") {
					continue
				}
				if len(archives[os]) == 0 {
					systems = append(systems, os)
				}
				archives[os] = append(archives[os], pkg)
			}
			if len(systems) == 0 {
				emptyHint(a.tr("当前服务未提供便携版压缩包。"))
			} else {
				preferred := runtime.GOOS
				if preferred == "darwin" {
					preferred = "macos"
				}
				if !slices.Contains(systems, preferred) {
					preferred = systems[0]
				}
				system := ui.NewSignal(preferred)
				ui.Field(a.tr("操作系统"), func() {
					ui.SelectNamed(system, systems, func(id string) string {
						return map[string]string{"windows": "Windows", "macos": "macOS", "linux": "Linux"}[id]
					}).Style(field)
				})
				ui.DynamicOn(system.Get, func(os string) {
					arches := []string{}
					for _, pkg := range archives[os] {
						if arch := text(pkg, "arch"); !slices.Contains(arches, arch) {
							arches = append(arches, arch)
						}
					}
					arch := ui.NewSignal(arches[0])
					if slices.Contains(arches, runtime.GOARCH) {
						arch.Set(runtime.GOARCH)
					}
					ui.Field(a.tr("处理器架构"), func() { ui.Select(arch, arches).Style(field) })
					ui.DynamicOn(arch.Get, func(cpu string) {
						for _, pkg := range archives[os] {
							if text(pkg, "arch") == cpu {
								ui.PrimaryButton(a.tr("下载便携版") + " v" + text(pkg, "version") + " · " + text(pkg, "format")).OnClick(func() {
									if err := mygo.Shell.OpenExternal(a.server + "/api/downloads/" + url.PathEscape(text(pkg, "filename"))); err != nil {
										a.message.Set(err.Error())
									}
								})
							}
						}
					})
				})
			}
			ui.Button(a.tr("关闭")).OnClick(func() { open.Set(false) })
		})
	})
}
