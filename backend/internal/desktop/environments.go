package desktop

import (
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
	add := func(kind string) {
		values.Set(append(values.Peek(), pair{ID: uuid.NewString(), Enabled: true, FieldType: kind}))
	}
	row(func() {
		ui.Button(tr("添加字段")).OnClick(func() { add("text") })
		if files != nil {
			ui.Button(tr("添加文件")).OnClick(func() { add("file") })
		}
	})
	ui.DynamicOn(func() int { return len(values.Get()) }, func(int) {
		for index, item := range values.Peek() {
			row(func() {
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
				ui.TextInput(key).Placeholder(tr("名称")).Style(layout.Width(130)).OnChange(update)
				if files != nil && item.FieldType == "file" {
					label := ui.NewSignal(item.FileName)
					ui.Button(tr("选择文件")).OnClick(func() {
						pickFiles(true, message, func(paths []string) {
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
					ui.TextInput(value).Placeholder(tr("值")).Style(layout.Width(180)).OnChange(update)
				}
				ui.TextInput(description).Placeholder(tr("说明")).Style(layout.Width(100)).OnChange(update)
				ui.Button(tr("移除")).OnClick(func() {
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
	persist := func(next []environment, selected string) {
		if err := store.WriteWorkspace("environments", next); err != nil {
			message.Set(err.Error())
			return
		}
		list = next
		active = selected
		if err := store.WriteWorkspace("active-environment", active); err != nil {
			message.Set(err.Error())
			return
		}
		message.Set(tr("环境已保存"))
		revision.Update(func(value int) int { return value + 1 })
	}
	ui.DynamicOn(revision.Get, func(int) {
		ids := []string{}
		names := map[string]string{}
		for _, item := range list {
			ids = append(ids, item.ID)
			names[item.ID] = item.Name
		}
		selected := ui.NewSignal(active)
		row(func() {
			ui.SelectNamed(selected, ids, func(id string) string { return names[id] }).OnChange(func() {
				active = selected.Peek()
				if err := store.WriteWorkspace("active-environment", active); err != nil {
					message.Set(err.Error())
				}
			})
			ui.Button(tr("新增环境")).OnClick(func() {
				item := environment{uuid.NewString(), tr("新环境"), []pair{}, "server"}
				persist(append(list, item), item.ID)
			})
			ui.Button(tr("导入环境")).OnClick(func() {
				importEnvironment(message, func(item environment) { persist(append(list, item), item.ID) })
			})
		})
		ui.DynamicOn(selected.Get, func(id string) {
			for index, item := range list {
				if item.ID != id {
					continue
				}
				name, variables, location := ui.NewSignal(item.Name), pairSignal(item.Variables), ui.NewSignal(item.SendLocation)
				if item.SendLocation == "" {
					location.Set("server")
				}
				ui.Button(tr("导出 Postman 环境")).OnClick(func() {
					saveJSON(message, "environment.postman_environment.json", map[string]any{"name": name.Get(), "sendLocation": location.Get(), "values": variables.Get(), "_postman_variable_scope": "environment"})
				})
				row(func() {
					ui.TextInput(name).Placeholder(tr("环境名称"))
					ui.Text(tr("Web 发送位置"))
					ui.Select(location, []string{"server", "browser"})
					ui.PrimaryButton(tr("保存")).OnClick(func() {
						if strings.TrimSpace(name.Get()) == "" {
							message.Set(tr("请输入环境名称"))
							return
						}
						next := append([]environment{}, list...)
						next[index] = environment{id, name.Get(), variables.Get(), location.Get()}
						persist(next, id)
					})
					if len(list) > 1 {
						confirm(tr("删除环境"), func() {
							next := append(append([]environment{}, list[:index]...), list[index+1:]...)
							persist(next, next[0].ID)
						})
					}
				})
				ui.ScrollView().Style(layout.Width(layout.Fill), layout.Grow(1), layout.Gap(8)).Children(func() { pairs(variables, nil, message) })
			}
		})
	})
}
