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

func (a *app) environmentPicker() {
	ui.SelectNamed(a.activeEnvironment, func() []string {
		ids := []string{}
		for _, v := range a.environments.Get() {
			ids = append(ids, v.ID)
		}
		return ids
	}, func(id string) string {
		for _, v := range a.environments.Get() {
			if v.ID == id {
				return v.Name
			}
		}
		return a.tr("选择环境")
	}).Label(a.tr("当前环境")).Style(s.Width(148)).OnChange(func() {
		for _, v := range a.environments.Peek() {
			if v.ID == a.activeEnvironment.Peek() {
				a.activateEnvironment(v)
				return
			}
		}
	})
}

func (a *app) environmentsView() {
	ui.Row().Style(content).Children(func() {
		ui.Column().Style(panel, s.Width(198), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(actionRow).Children(func() {
				ui.Text(a.tr("环境设置")).Style(itemName)
				ui.Button("+").Label(a.tr("新建环境")).OnClick(func() {
					a.editingKind.Set("")
					a.recordName.Set("")
					a.prompt(a.tr("新建环境"), a.tr("创建"), a.recordName, func() { a.saveNamedItem("environments") })
				})
			})
			ui.ScrollView().Style(field, s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.For(a.environments, func(v namedItem) string { return v.ID }, func(v namedItem) {
					active := func() bool { return a.activeEnvironment.Get() == v.ID }
					ui.Button(func() string {
						if active() {
							return "✓  " + v.Name
						}
						return v.Name
					}).Style(flatButton, field, s.SingleLine(true), s.TextAlign(s.Start), s.When(active, s.Background(s.Palette.Accent.Alpha(.12)), s.TextColor(s.Palette.Accent))).Tooltip(v.Name).OnClick(func() { a.activateEnvironment(v) })
				})
			})
			ui.Button(a.tr("导入环境")).Style(flatButton).OnClick(a.importEnvironment)
		})
		ui.Column().Style(panel, flexible, s.Height(s.Fill)).Children(func() {
			type environmentHeader struct{ id, name string }
			ui.DynamicOn(func() environmentHeader {
				id := a.activeEnvironment.Get()
				for _, v := range a.environments.Get() {
					if v.ID == id {
						return environmentHeader{id, v.Name}
					}
				}
				return environmentHeader{}
			}, func(header environmentHeader) {
				if header.id == "" {
					emptyHint(a.tr("选择环境"))
					return
				}
				a.environmentDetails(namedItem{ID: header.id, Name: header.name})
			})
		})
	})
}

func (a *app) environmentDetails(v namedItem) {
	name := ui.NewSignal(v.Name)
	save := func() {
		if name.Peek() == v.Name || a.activeEnvironment.Peek() != v.ID {
			return
		}
		a.editNamedItem("environments", v)
		a.recordName.Set(name.Peek())
		a.saveNamedItem("environments")
	}
	ui.Text(a.tr("环境名称"))
	ui.Row().Style(actionRow, s.Wrap(true)).Children(func() {
		ui.TextInput(name).OnSubmit(save).Style(flexible, s.MinWidth(138)).OnFocusLeave(save)
		ui.Button(a.tr("导出环境")).OnClick(a.exportEnvironment)
		ui.Button(a.tr("删除环境")).Style(s.TextColor(s.Palette.Danger)).OnClick(func() { a.askDelete("environments", v.ID, v.Name) })
	})
	ui.Text(a.tr("请求发送位置"))
	ui.SelectNamed(a.sendLocation, []string{"browser", "server"}, func(value string) string {
		if value == "browser" {
			return a.tr("本机发送")
		}
		return a.tr("服务端发送")
	}).Style(field, s.MaxWidth(380)).OnChange(a.saveSendLocation)
	ui.Row().Style(actionRow).Children(func() {
		ui.Text(a.tr("环境变量")).Style(itemName)
		ui.Button(a.tr("添加变量")).OnClick(a.addVariable)
	})
	ui.ScrollView().Style(field, s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.For(a.variables, func(variable map[string]any) string { return text(variable, "id") }, func(variable map[string]any) {
			id := text(variable, "id")
			key := ui.NewSignal(text(variable, "key"))
			value := ui.NewSignal(text(variable, "value"))
			enabled := ui.NewSignal(boolean(variable["enabled"]))
			persist := func() {
				if a.activeEnvironment.Peek() == v.ID && (key.Peek() != text(variable, "key") || value.Peek() != text(variable, "value") || enabled.Peek() != boolean(variable["enabled"])) {
					a.saveVariable(id, key.Peek(), value.Peek(), enabled.Peek())
				}
			}
			ui.Row().Style(actionRow, s.Padding(5, 0)).OnFocusLeave(persist).Children(func() {
				ui.Checkbox(enabled, "").Label(a.tr("启用")).OnChange(persist)
				ui.TextInput(key).Placeholder(a.tr("变量名")).OnSubmit(persist).Style(flexible)
				ui.TextInput(value).Placeholder(a.tr("变量值")).OnSubmit(persist).Style(flexible)
				ui.Button("×").Label(a.tr("删除")).OnClick(func() { a.deleteVariable(id) })
			})
		})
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
