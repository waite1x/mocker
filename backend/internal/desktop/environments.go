package desktop

import (
	"fmt"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/egoist/mygo"
	layout "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
	"github.com/waite1x/mocker/internal/mockapi"
)

func pairSignal(items []pair) *ui.Signal[[]pair] {
	return ui.NewSignalFunc(items, func(left, right []pair) bool { return reflect.DeepEqual(left, right) })
}

func hasDuplicateEnvironmentNames(list []environment) bool {
	seen := make(map[string]struct{}, len(list))
	for _, item := range list {
		name := strings.ToLower(strings.TrimSpace(item.Name))
		if name == "" {
			continue
		}
		if _, exists := seen[name]; exists {
			return true
		}
		seen[name] = struct{}{}
	}
	return false
}

func readEnvironments(store *mockapi.Store) ([]environment, string, error) {
	var list []environment
	var active string
	if err := store.ReadWorkspace("environments", &list); err != nil {
		return nil, "", err
	}
	if err := store.ReadWorkspace("active-environment", &active); err != nil {
		return nil, "", err
	}
	if len(list) == 0 {
		list = []environment{{uuid.NewString(), "Development", []pair{}, "server"}}
		if err := store.WriteWorkspace("environments", list); err != nil {
			return nil, "", err
		}
	}
	for _, item := range list {
		if item.ID == active {
			return list, active, nil
		}
	}
	return list, list[0].ID, nil
}

func pickFiles(multiple bool, message *ui.Signal[string], apply func([]string)) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Multiple: multiple})
	if err != nil {
		message.Set(err.Error())
		return
	}
	if len(paths) > 0 {
		apply(paths)
	}
}

func pairs(values *ui.Signal[[]pair], files map[string][]string, message *ui.Signal[string]) {
	pairEditor(values, files, message, false)
}

func pairEditor(values *ui.Signal[[]pair], files map[string][]string, message *ui.Signal[string], typed bool) {
	add := func(kind string) {
		values.Set(append(values.Peek(), pair{ID: uuid.NewString(), Enabled: true, FieldType: kind, Required: kind == "file", Multiple: kind == "file"}))
	}
	row(func() {
		ui.Button(tr("添加字段")).OnClick(func() { add("text") })
		if files != nil {
			ui.Button(tr("添加文件")).OnClick(func() { add("file") })
		}
	})
	typesChanged := ui.NewSignal(0)
	ui.DynamicOn(func() [2]int { return [2]int{len(values.Get()), typesChanged.Get()} }, func([2]int) {
		for index, item := range values.Peek() {
			if typed && files == nil && item.FieldType == "file" {
				continue
			}
			ui.Row().Style(layout.Width(layout.Fill), layout.Gap(8), layout.Align(layout.Center)).Children(func() {
				enabled, key, value, description := ui.NewSignal(item.Enabled), ui.NewSignal(item.Key), ui.NewSignal(item.Value), ui.NewSignal(item.Description)
				update := func() {
					next := append([]pair{}, values.Peek()...)
					next[index].Enabled = enabled.Peek()
					next[index].Key = key.Peek()
					next[index].Value = value.Peek()
					next[index].Description = description.Peek()
					values.Set(next)
				}
				ui.Checkbox(enabled, "").OnChange(update)
				ui.TextInput(key).Placeholder(tr("名称")).Style(layout.Width(0), layout.Grow(1)).OnChange(update)
				if typed {
					kind := item.ValueType
					if item.FieldType == "file" {
						kind = "file"
					} else if kind == "" {
						kind = "string"
					}
					selected := ui.NewSignal(kind)
					options := []string{"string", "integer", "number", "boolean"}
					if files != nil {
						options = append(options, "file")
					}
					ui.Select(selected, options).OnChange(func() {
						next := append([]pair{}, values.Peek()...)
						p := &next[index]
						p.FieldType, p.ValueType = "text", selected.Peek()
						if kind == "file" || selected.Peek() == "file" {
							delete(files, item.ID)
							p.FileName, p.FileContentType, p.Value = "", "", ""
							p.Multiple, p.Required = false, false
						}
						if selected.Peek() == "file" {
							p.FieldType, p.ValueType = "file", "string"
							p.Multiple, p.Required = true, true
						}
						values.Set(next)
						typesChanged.Update(func(n int) int { return n + 1 })
					})
				}
				if files != nil && item.FieldType == "file" {
					label := ui.NewSignal(item.FileName)
					ui.Button(tr("选择文件")).OnClick(func() {
						pickFiles(item.Multiple, message, func(paths []string) {
							files[item.ID] = paths
							var names []string
							for _, path := range paths {
								names = append(names, filepath.Base(path))
							}
							label.Set(strings.Join(names, ", "))
							next := append([]pair{}, values.Peek()...)
							next[index].FileName = label.Peek()
							values.Set(next)
						})
					})
					ui.Text(label)
				} else {
					var choices []string
					for _, option := range item.Enum {
						choices = append(choices, fmt.Sprint(option))
					}
					if typed && item.ValueType == "boolean" && len(choices) == 0 {
						choices = []string{"true", "false"}
					}
					if len(choices) > 0 {
						ui.Autocomplete(value, choices).Placeholder(tr("值")).Style(layout.Width(0), layout.Grow(2)).OnChange(update)
					} else {
						ui.TextInput(value).Placeholder(tr("值")).Style(layout.Width(0), layout.Grow(2)).OnChange(update)
					}
				}
				ui.TextInput(description).Placeholder(tr("说明")).Style(layout.Width(0), layout.Grow(1)).OnChange(update)
				ui.Button(tr("移除")).OnClick(func() {
					delete(files, item.ID)
					current := values.Peek()
					values.Set(append(append([]pair{}, current[:index]...), current[index+1:]...))
				})
			})
		}
	})
}

func environments(store *mockapi.Store, message *ui.Signal[string]) {
	list, active, err := readEnvironments(store)
	if err != nil {
		ui.Text(err.Error())
		return
	}
	revision := ui.NewSignal(0)
	persist := func(next []environment, selected string) bool {
		if hasDuplicateEnvironmentNames(next) {
			message.Set(tr("\u73af\u5883\u540d\u79f0\u5df2\u5b58\u5728"))
			return false
		}
		if err := store.WriteWorkspace("environments", next); err != nil {
			message.Set(err.Error())
			return false
		}
		list = next
		active = selected
		if err := store.WriteWorkspace("active-environment", active); err != nil {
			message.Set(err.Error())
			return false
		}
		message.Set(tr("环境已保存"))
		revision.Update(func(value int) int { return value + 1 })
		return true
	}
	saveCurrent := func() bool { return true }
	ui.DynamicOn(revision.Get, func(int) {
		selected := ui.NewSignal(active)
		ui.Toolbar(func() {
			ui.Text(tr("环境")).Style(layout.FontSize(20))
			ui.Spacer()
			ui.Button(tr("新增环境")).OnClick(func() {
				if !saveCurrent() {
					return
				}
				item := environment{uuid.NewString(), tr("新环境"), []pair{}, "server"}
				persist(append(list, item), item.ID)
			})
			ui.Button(tr("导入环境")).OnClick(func() {
				if !saveCurrent() {
					return
				}
				importEnvironment(message, func(item environment) { persist(append(list, item), item.ID) })
			})
		}).Style(layout.Width(layout.Fill))
		ui.Split(ui.NewSignal(float32(190)), func() {
			ui.Sidebar(selected, func() {
				for _, item := range list {
					ui.SidebarItem(item.ID, settingsIcon, item.Name).Children(func() { ui.Badge(fmt.Sprint(len(item.Variables))) })
				}
			}).OnChange(func() {
				if !saveCurrent() {
					selected.Set(active)
					return
				}
				active = selected.Peek()
				if err := store.WriteWorkspace("active-environment", active); err != nil {
					message.Set(err.Error())
				}
			}).Style(layout.Width(layout.Fill), layout.Height(layout.Fill))
		}, func() {
			ui.Column().Style(layout.Width(layout.Fill), layout.Height(layout.Fill), layout.Padding(6, 12), layout.Gap(12)).Children(func() {
				ui.DynamicOn(selected.Get, func(id string) {
					for index, item := range list {
						if item.ID != id {
							continue
						}
						name, variables, location := ui.NewSignal(item.Name), pairSignal(item.Variables), ui.NewSignal(item.SendLocation)
						if item.SendLocation == "" {
							location.Set("server")
						}
						saved := item
						saved.SendLocation = location.Peek()
						current := func() environment { return environment{id, name.Get(), variables.Get(), location.Get()} }
						save := func() bool {
							nextItem := current()
							nextItem.Name = strings.TrimSpace(nextItem.Name)
							if reflect.DeepEqual(saved, nextItem) {
								return true
							}
							if strings.TrimSpace(nextItem.Name) == "" {
								message.Set(tr("请输入环境名称"))
								return false
							}
							next := append([]environment{}, list...)
							next[index] = nextItem
							if !persist(next, id) {
								return false
							}
							saved = nextItem
							return true
						}
						saveCurrent = save
						ui.Toolbar(func() {
							ui.Text(tr("环境变量")).Style(layout.FontSize(18))
							ui.Spacer()
							ui.Dynamic(func() {
								current := current()
								dirty := !reflect.DeepEqual(saved, current)
								if dirty {
									ui.Badge(tr("未保存更改"))
								} else {
									ui.Badge(tr("已保存"))
								}
								ui.PrimaryButton(tr("保存")).Disabled(!dirty).OnClick(func() { save() })
							})
							ui.Button(tr("导出 Postman 环境")).OnClick(func() {
								saveJSON(message, "environment.postman_environment.json", map[string]any{"name": name.Get(), "sendLocation": location.Get(), "values": variables.Get(), "_postman_variable_scope": "environment"})
							})
						}).Style(layout.Width(layout.Fill))
						ui.Row().Style(layout.Width(layout.Fill), layout.Gap(8), layout.Align(layout.Center)).Children(func() {
							ui.TextInput(name).Placeholder(tr("环境名称")).Style(layout.Width(0), layout.Grow(1))
							ui.Text(tr("Web 发送位置"))
							ui.SelectNamed(location, []string{"server", "browser"}, func(value string) string {
								return map[string]string{"server": tr("服务端"), "browser": tr("浏览器")}[value]
							})
						})
						ui.Divider()
						ui.ScrollView().Style(layout.Width(layout.Fill), layout.Grow(1), layout.Gap(8)).Children(func() { pairs(variables, nil, message) })
						ui.Toolbar(func() {
							if len(list) > 1 {
								confirm(tr("删除环境"), func() {
									next := append(append([]environment{}, list[:index]...), list[index+1:]...)
									persist(next, next[0].ID)
								})
							}
						})
					}
				})
			})
		}).Limits(ui.SplitLimits{FirstMin: 125, FirstMax: 300, SecondMin: 435}).Style(layout.Width(layout.Fill), layout.Grow(1))
	})
}
