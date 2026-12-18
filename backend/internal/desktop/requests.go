package desktop

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	layout "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waite1x/mocker/internal/mockapi"
)

func requests(store *mockapi.Store, message *ui.Signal[string]) {
	envs, active, err := readEnvironments(store)
	if err != nil {
		ui.Text(err.Error())
		return
	}
	ids := []string{}
	byID := map[string]environment{}
	for _, env := range envs {
		ids = append(ids, env.ID)
		byID[env.ID] = env
	}
	selected := ui.NewSignal(active)
	var tabs []requestTab
	var current string
	tabVersion, err := store.LoadWorkspace("tabs", &tabs)
	if err != nil {
		ui.Text(err.Error())
		return
	}
	if err := store.ReadWorkspace("active-tab", &current); err != nil {
		ui.Text(err.Error())
		return
	}
	if len(tabs) == 0 {
		tabs = append(tabs, newTab())
	}
	position := 0
	for index, tab := range tabs {
		if tab.ID == current {
			position = index
		}
	}
	revision := ui.NewSignal(0)
	write := func(key string, value any) {
		if err := store.WriteWorkspace(key, value); err != nil {
			message.Set(err.Error())
		}
	}
	saveTabs := func() bool {
		if err := store.CommitWorkspace(mockapi.WorkspaceEdit{Before: tabVersion, After: tabs}); err != nil {
			message.Set(err.Error())
			return false
		}
		return true
	}
	syncTabs := func(edit mockapi.WorkspaceEdit, before, after collection) error {
		next := syncedTabs(tabs, before, after)
		if err := store.CommitWorkspace(edit, mockapi.WorkspaceEdit{Before: tabVersion, After: next}); err != nil {
			return err
		}
		tabs = next
		revision.Update(func(value int) int { return value + 1 })
		return nil
	}
	show := func(index int) {
		position = index
		if saveTabs() {
			write("active-tab", tabs[position].ID)
		}
		revision.Update(func(value int) int { return value + 1 })
	}
	row(func() {
		ui.SelectNamed(selected, ids, func(id string) string { return byID[id].Name }).OnChange(func() { write("active-environment", selected.Peek()) })
		ui.Button(tr("新请求")).OnClick(func() { tabs = append(tabs, newTab()); show(len(tabs) - 1) })
		ui.Button(tr("关闭标签")).OnClick(func() {
			tabs = append(tabs[:position], tabs[position+1:]...)
			if len(tabs) == 0 {
				tabs = append(tabs, newTab())
			}
			show(min(position, len(tabs)-1))
		})
	})
	ui.DynamicOn(revision.Get, func(int) {
		tab := &tabs[position]
		options := []int{}
		for index := range tabs {
			options = append(options, index)
		}
		tabID := ui.NewSignal(tab.ID)
		labels := map[string]string{}
		var keys []string
		for _, index := range options {
			item := tabs[index]
			keys = append(keys, item.ID)
			labels[item.ID] = item.Request.Method + "  " + item.Request.Name
		}
		ui.SelectNamed(tabID, keys, func(id string) string { return labels[id] }).OnChange(func() {
			for index, item := range tabs {
				if item.ID == tabID.Peek() {
					show(index)
					return
				}
			}
		})
		openSaved := func(collectionID string, saved savedRequest) {
			for index, item := range tabs {
				if item.SavedRef["collectionId"] == collectionID && item.SavedRef["requestId"] == saved.ID {
					show(index)
					return
				}
			}
			next := newTab()
			next.Request = saved.draft
			next.SavedRef = map[string]string{"collectionId": collectionID, "requestId": saved.ID}
			tabs = append(tabs, next)
			show(len(tabs) - 1)
		}
		requestEditor(store, tab, func() { saveTabs() }, func() environment { return byID[selected.Peek()] }, message, openSaved, syncTabs, func(entry historyEntry) {
			for index, item := range tabs {
				if item.SourceHistoryID == entry.ID {
					show(index)
					return
				}
			}
			next := newTab()
			next.Request, next.Response, next.SourceHistoryID = entry.Request, &entry.Response, entry.ID
			tabs = append(tabs, next)
			show(len(tabs) - 1)
		})
	})
}

func requestEditor(store *mockapi.Store, tab *requestTab, save func(), env func() environment, message *ui.Signal[string], openSaved func(string, savedRequest), syncTabs applySync, restore func(historyEntry)) {
	data := tab.Request
	name, method, address := ui.NewSignal(data.Name), ui.NewSignal(data.Method), ui.NewSignal(data.URL)
	params, headers, form := pairSignal(data.Params), pairSignal(data.Headers), pairSignal(data.FormParams)
	mode, body, filename := ui.NewSignal(data.BodyMode), ui.NewSignal(data.Body), ui.NewSignal(data.BodyFileName)
	auth, user, password := ui.NewSignal(data.Auth), ui.NewSignal(data.AuthValue), ui.NewSignal(data.AuthPassword)
	location, key, secret := ui.NewSignal(data.APIKeyLocation), ui.NewSignal(data.APIKeyName), ui.NewSignal(data.APIKeyValue)
	files := map[string][]string{}
	snapshot := func() draft {
		return draft{Name: name.Get(), Method: method.Get(), URL: address.Get(), Params: params.Get(), Headers: headers.Get(), Auth: auth.Get(), AuthValue: user.Get(), AuthPassword: password.Get(), APIKeyLocation: location.Get(), APIKeyName: key.Get(), APIKeyValue: secret.Get(), BodyMode: mode.Get(), Body: body.Get(), BodyFileName: filename.Get(), FormParams: form.Get()}
	}
	ui.Watch(func() string { raw, _ := json.Marshal(snapshot()); return string(raw) }, func(value, previous string) { tab.Request = snapshot(); save() })
	response := ui.NewSignal(tab.Response)
	historyVersion := ui.NewSignal(0)
	busy := ui.NewSignal(false)
	var cancel context.CancelFunc
	alive := true
	host := ui.Current()
	ui.OnCleanup(func() {
		alive = false
		if cancel != nil {
			cancel()
		}
	})
	send := func() {
		if busy.Peek() {
			cancel()
			return
		}
		request := snapshot()
		environment := env()
		attached := map[string][]string{}
		for id, paths := range files {
			attached[id] = paths
		}
		ctx, stop := context.WithCancel(context.Background())
		cancel = stop
		busy.Set(true)
		message.Set("")
		go func() {
			defer stop()
			input, err := request.prepare(environment, attached)
			var result mockapi.HTTPResponse
			if err == nil {
				result, err = mockapi.ExecuteHTTP(ctx, input)
			}
			host.Post(func() {
				if !alive {
					return
				}
				busy.Set(false)
				if err != nil {
					message.Set(err.Error())
					return
				}
				response.Set(&result)
				tab.Response = &result
				save()
				if err := record(store, request, result); err != nil {
					message.Set(err.Error())
				} else {
					historyVersion.Update(func(n int) int { return n + 1 })
				}
			})
		}()
	}
	row(func() {
		ui.TextInput(name).Placeholder(tr("名称")).Style(layout.Width(130))
		ui.Select(method, methods[1:])
		ui.TextInput(address).Placeholder("https://…").Style(layout.Width(240))
		ui.Button(tr("复制 cURL")).OnClick(func() {
			command, err := snapshot().curl(env(), files)
			if err != nil {
				message.Set(err.Error())
				return
			}
			copyText(message, command)
		})
		ui.DynamicOn(busy.Get, func(running bool) {
			if running {
				ui.Button(tr("停止")).OnClick(send)
			} else {
				ui.PrimaryButton(tr("发送")).OnClick(send)
			}
		})
	})
	section := ui.NewSignal(0)
	ui.Tabs(section, tr("参数"), tr("请求头"), tr("鉴权"), tr("请求体"), tr("历史"), tr("集合"))
	ui.ScrollView().Style(layout.Grow(1), layout.Width(layout.Fill), layout.Gap(6)).Children(func() {
		ui.DynamicOn(section.Get, func(index int) {
			switch index {
			case 0:
				version := ui.NewSignal(0)
				ui.Button(tr("提取 URL 参数")).OnClick(func() {
					base, fields, err := splitQuery(address.Peek(), params.Peek())
					if err != nil {
						message.Set(err.Error())
						return
					}
					address.Set(base)
					params.Set(fields)
					version.Update(func(n int) int { return n + 1 })
				})
				ui.DynamicOn(version.Get, func(int) { pairs(params, nil, message) })
			case 1:
				pairs(headers, nil, message)
			case 2:
				ui.Select(auth, []string{"none", "bearer", "basic", "api-key"})
				ui.DynamicOn(auth.Get, func(kind string) {
					switch kind {
					case "basic":
						ui.TextInput(user).Placeholder(tr("用户名"))
						ui.TextInput(password).Password(true).Placeholder(tr("密码"))
					case "bearer":
						ui.TextInput(user).Placeholder("Token")
					case "api-key":
						ui.Select(location, []string{"header", "query"})
						ui.TextInput(key).Placeholder(tr("名称"))
						ui.TextInput(secret).Placeholder(tr("值"))
					}
				})
			case 3:
				ui.Select(mode, []string{"none", "json", "xml", "text", "form-urlencoded", "form-data", "binary"})
				ui.DynamicOn(mode.Get, func(kind string) {
					switch kind {
					case "binary":
						ui.Button(tr("选择文件")).OnClick(func() {
							pickFiles(false, message, func(paths []string) { files[""] = paths; filename.Set(filepath.Base(paths[0])) })
						})
						ui.Text(filename)
					case "form-data":
						pairEditor(form, files, message, true)
					case "form-urlencoded":
						pairEditor(form, nil, message, true)
					case "json", "xml", "text":
						codePane(body, kind, false, 180)
					}
				})
			case 5:
				collections(store, tab, save, openSaved, message, syncTabs)
			case 4:
				ui.DynamicOn(historyVersion.Get, func(int) {
					var entries []historyEntry
					if err := store.ReadWorkspace("history", &entries); err != nil {
						ui.Text(err.Error())
						return
					}
					confirm(tr("清空历史"), func() {
						if err := store.WriteWorkspace("history", []historyEntry{}); err != nil {
							message.Set(err.Error())
							return
						}
						section.Set(0)
					})
					for _, entry := range entries {
						ui.Button(fmt.Sprintf("%s  %d  %s  %s", entry.CreatedAt, entry.Response.Status, entry.Request.Method, entry.Request.URL)).OnClick(func() { restore(entry) })
					}
				})
			}
		})
	})
	ui.DynamicOn(response.Get, func(result *mockapi.HTTPResponse) {
		if result == nil {
			ui.Text(tr("尚未发送请求"))
			return
		}
		ui.Text(fmt.Sprintf("%d %s    %d ms    %d B    %s", result.Status, result.StatusText, result.DurationMs, result.Size, result.FinalURL))
		if result.Truncated {
			ui.Text(tr("响应已截断"))
		}
		view := ui.NewSignal(0)
		row(func() {
			ui.Tabs(view, tr("格式化"), tr("原文"), tr("响应头"))
			ui.Button(tr("复制响应")).OnClick(func() { copyText(message, result.Body) })
		})
		ui.DynamicOn(view.Get, func(index int) {
			content := result.Body
			if index == 2 {
				raw, _ := json.MarshalIndent(result.Headers, "", "  ")
				content = string(raw)
			}
			if index == 0 {
				var buffer bytes.Buffer
				if json.Indent(&buffer, []byte(content), "", "  ") == nil {
					content = buffer.String()
				}
			}
			language := "text"
			if json.Valid([]byte(content)) {
				language = "json"
			}
			codePane(ui.NewSignal(content), language, true, 180)
		})
	})
}
