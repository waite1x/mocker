package desktop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
)

func (a *app) environmentsView() {
	ui.Column().Style(content).Children(func() {
		ui.Text(a.tr("环境变量")).Style(s.FontSize(22), s.FontWeight(s.Bold))
		ui.Text(a.tr("环境及其变量保存在当前项目的请求数据中。"))
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.Text(a.tr("当前环境")).Style(s.TextColor(s.Palette.TextMuted))
			ui.For(a.environments, func(v namedItem) string { return v.ID }, func(v namedItem) {
				ui.Button(func() string {
					if a.activeEnvironment.Get() == v.ID {
						return v.Name + " ✓"
					}
					return v.Name
				}).OnClick(func() { a.activateEnvironment(v) })
			})
			ui.Spacer()
			ui.Button(a.tr("添加变量")).Disabled(func() bool { return a.activeEnvironment.Get() == "" }).OnClick(a.addVariable)
			ui.Button(a.tr("导入 JSON")).OnClick(a.importEnvironment)
			ui.Button(a.tr("导出 JSON")).Disabled(func() bool { return a.activeEnvironment.Get() == "" }).OnClick(a.exportEnvironment)
		})
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.SelectNamed(a.sendLocation, func() []string { return []string{"browser", "server"} }, func(value string) string {
				if value == "browser" {
					return a.tr("本机发送")
				}
				return a.tr("服务端发送")
			}).Label(a.tr("请求发送位置")).Style(s.Width(220)).Disabled(func() bool { return a.activeEnvironment.Get() == "" }).OnChange(a.saveSendLocation)
			ui.Text(a.tr("本机发送由桌面所在设备发起；服务端发送由当前连接的 API 服务发起。")).Style(s.TextColor(s.Palette.TextMuted))
		})
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.TextInput(a.recordName).Placeholder(a.tr("环境名称")).Style(field)
			ui.PrimaryButton(func() string {
				if a.editingKind.Get() == "environments" {
					return a.tr("保存环境")
				}
				return a.tr("新建环境")
			}).OnClick(func() { a.saveNamedItem("environments") })
		})
		ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.For(a.environments, func(v namedItem) string { return v.ID }, func(v namedItem) {
				ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Padding(8, 0), s.Align(s.Center))).Children(func() {
					ui.Text(v.Name).Style(s.Grow(1))
					ui.Button(a.tr("编辑")).OnClick(func() { a.editNamedItem("environments", v) })
					ui.Button(a.tr("删除")).OnClick(func() { a.askDelete("environments", v.ID, v.Name) })
				})
				ui.Divider()
			})
			ui.Dynamic(func() {
				for _, variable := range a.variables.Get() {
					id := text(variable, "id")
					key := ui.NewSignal(text(variable, "key"))
					value := ui.NewSignal(text(variable, "value"))
					enabled := ui.NewSignal(boolean(variable["enabled"]))
					ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Padding(8, 0), s.Align(s.Center))).Children(func() {
						ui.Checkbox(enabled, "启用")
						ui.TextInput(key).Placeholder(a.tr("变量名")).Style(s.Width(200))
						ui.TextInput(value).Placeholder(a.tr("变量值")).Style(s.Grow(1), s.MinWidth(150))
						ui.Button(a.tr("保存")).OnClick(func() { a.saveVariable(id, key.Peek(), value.Peek(), enabled.Peek()) })
						ui.Button(a.tr("删除")).OnClick(func() { a.deleteVariable(id) })
					})
					ui.Divider()
				}
			})
		})
		a.statusLine()
	})
}

func (a *app) saveSendLocation() {
	id := a.activeEnvironment.Peek()
	items := slices.Clone(a.environments.Peek())
	for i := range items {
		if items[i].ID == id {
			items[i].Raw["sendLocation"] = a.sendLocation.Peek()
			break
		}
	}
	a.persistNamedItems("environments", items)
}

func (a *app) exportEnvironment() {
	var current *namedItem
	for i := range a.environments.Peek() {
		if a.environments.Peek()[i].ID == a.activeEnvironment.Peek() {
			current = &a.environments.Peek()[i]
			break
		}
	}
	if current == nil {
		a.message.Set(a.tr("请先选择环境"))
		return
	}
	raw, err := json.MarshalIndent(current.Raw, "", "  ")
	if err != nil {
		a.message.Set(err.Error())
		return
	}
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Title: "导出环境", DefaultPath: current.Name + ".json", Filters: []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}}})
	if err != nil {
		a.message.Set(err.Error())
		return
	}
	if path == "" {
		return
	}
	ctx := ui.Current()
	go func() {
		err := os.WriteFile(path, raw, 0o600)
		ctx.Post(func() { a.message.Set(errText(err, "环境已导出到 "+filepath.Base(path))) })
	}()
}

func (a *app) importEnvironment() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: "导入环境 JSON", Filters: []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}}})
	if err != nil {
		a.message.Set(err.Error())
		return
	}
	if len(paths) == 0 {
		return
	}
	path := paths[0]
	ctx := ui.Current()
	go func() {
		raw, readErr := os.ReadFile(path)
		ctx.Post(func() {
			if readErr != nil {
				a.message.Set(readErr.Error())
				return
			}
			var imported map[string]any
			if err := json.Unmarshal(raw, &imported); err != nil {
				a.message.Set(a.tr("环境 JSON 格式无效：") + err.Error())
				return
			}
			name := strings.TrimSpace(text(imported, "name"))
			if name == "" {
				name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
			}
			for _, existing := range a.environments.Peek() {
				if strings.EqualFold(existing.Name, name) {
					a.message.Set(a.tr("环境名称已存在，请重命名后再导入"))
					return
				}
			}
			item := namedItemFromObject(imported, name)
			items := append(slices.Clone(a.environments.Peek()), item)
			a.activeEnvironment.Set(item.ID)
			a.persistNamedItems("environments", items)
		})
	}()
}

func namedItemFromObject(raw map[string]any, name string) namedItem {
	raw = mapsClone(raw)
	id := uuid.NewString()
	raw["id"], raw["name"] = id, name
	if _, ok := raw["variables"].([]any); !ok {
		raw["variables"] = []any{}
	}
	return namedItem{ID: id, Name: name, Raw: raw}
}

func mapsClone(raw map[string]any) map[string]any {
	copy := make(map[string]any, len(raw))
	for key, value := range raw {
		copy[key] = value
	}
	return copy
}
