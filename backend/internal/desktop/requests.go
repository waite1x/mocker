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
	historyRevision := ui.NewSignal(0)
	treeSelection := ui.NewSignal("")
	detail := ui.NewSignal("request")
	collectionRevision := ui.NewSignal(0)
	collectionAction := ui.NewSignal("")
	collectionName := ui.NewSignal("")
	openAPIExpanded := ui.NewSignal(false)
	mode := ui.NewSignal(0)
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
		detail.Set("request")
		if saveTabs() {
			write("active-tab", tabs[position].ID)
		}
		revision.Update(func(value int) int { return value + 1 })
	}
	ui.Toolbar(func() {
		ui.Badge("HTTP")
	}).Style(layout.Width(layout.Fill))
	ui.DynamicOn(revision.Get, func(int) {
		tab := &tabs[position]
		labels := make([]string, len(tabs))
		keys := make([]string, len(tabs))
		names := map[string]string{}
		for i, item := range tabs {
			title := item.Request.Name
			if title == "" {
				title = tr("新请求")
			}
			labels[i] = item.Request.Method + " · " + title
			keys[i], names[item.ID] = item.ID, labels[i]
		}
		active := ui.NewSignal(tab.ID)
		ui.Row().Style(layout.Width(layout.Fill), layout.Gap(8), layout.Align(layout.Center)).Children(func() {
			ui.SelectNamed(active, keys, func(k string) string { return names[k] }).OnChange(func() {
				for i, key := range keys {
					if key == active.Peek() {
						show(i)
						return
					}
				}
			}).Style(layout.Grow(1), layout.Width(0))
			ui.Button(tr("新请求")).OnClick(func() { tabs = append(tabs, newTab()); show(len(tabs) - 1) })
			ui.Button(tr("关闭标签")).OnClick(func() {
				tabs = append(tabs[:position], tabs[position+1:]...)
				if len(tabs) == 0 {
					tabs = append(tabs, newTab())
				}
				show(min(position, len(tabs)-1))
			})
			ui.SelectNamed(selected, ids, func(id string) string { return byID[id].Name }).OnChange(func() { write("active-environment", selected.Peek()) })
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
		ui.Split(ui.NewSignal(float32(275)), func() {
			ui.Column().Style(layout.Width(layout.Fill), layout.Height(layout.Fill), layout.Gap(8), layout.Padding(8), layout.Background(layout.Palette.Surface)).Children(func() {
				ui.Row().Style(layout.Width(layout.Fill), layout.Align(layout.Center), layout.Gap(6)).Children(func() {
					ui.Tabs(mode, tr("集合"), tr("历史"))
					ui.Spacer()
					ui.DynamicOn(mode.Get, func(index int) {
						if index == 0 {
							ui.DynamicOn(treeSelection.Get, func(currentSelection string) {
								ui.MenuButton(tr("更多"), func(menu *ui.Menu) {
									menu.Item(tr("新建集合")).OnClick(func() { collectionAction.Set("create-collection"); collectionName.Set("") })
									menu.Item(tr("重命名集合或文件夹")).Disabled(!requestTreeCanManage(currentSelection)).OnClick(func() {
										collectionAction.Set("rename-node")
										collectionName.Set(requestTreeName(store, treeSelection.Peek()))
									})
									menu.Item(tr("删除集合或文件夹")).Disabled(!requestTreeCanManage(currentSelection)).OnClick(func() { collectionAction.Set("delete-node") })
									menu.Item(tr("新建文件夹")).Disabled(currentSelection == "").OnClick(func() { collectionAction.Set("create-folder"); collectionName.Set("") })
									menu.Item(tr("保存当前请求")).Disabled(currentSelection == "").OnClick(func() {
										collectionID, requestID, err := saveCurrentRequestToCollection(store, currentSelection, tab)
										if err != nil {
											message.Set(err.Error())
											return
										}
										tab.SavedRef = map[string]string{"collectionId": collectionID, "requestId": requestID}
										tab.SourceHistoryID = ""
										saveTabs()
										collectionRevision.Update(func(n int) int { return n + 1 })
									})
									menu.Separator()
									menu.Item(tr("导入 Postman")).OnClick(func() {
										openFile(message, 64<<20, func(filename string, raw []byte) error {
											imported, err := importPostman(filename, raw)
											if err != nil {
												return err
											}
											if err := saveRequestCollections(store, appendRequestCollection(store, imported)); err != nil {
												return err
											}
											collectionRevision.Update(func(n int) int { return n + 1 })
											treeSelection.Set("collection:" + imported.ID)
											detail.Set("collection:" + imported.ID)
											return nil
										})
									})
									menu.Item(tr("导入 OpenAPI")).OnClick(func() {
										if treeSelection.Peek() == "" {
											collectionAction.Set("create-openapi-collection")
											collectionName.Set("")
											return
										}
										collectionNode := requestTreeCollectionKey(store, treeSelection.Peek())
										if collectionNode != "" {
											detail.Set(collectionNode)
											openAPIExpanded.Set(true)
										}
									})
									menu.Item(tr("导出 Postman")).Disabled(currentSelection == "").OnClick(func() {
										if group, _, ok := requestTreeCollection(store, currentSelection); ok {
											doc, err := group.exportPostman()
											if err != nil {
												message.Set(err.Error())
												return
											}
											saveJSON(message, "requests.postman_collection.json", doc)
										}
									})
								})
							})
						} else {
							ui.Button(tr("清空历史")).OnClick(func() {
								confirm(tr("清空历史"), func() {
									if err := store.WriteWorkspace("history", []historyEntry{}); err != nil {
										message.Set(err.Error())
									} else {
										historyRevision.Update(func(n int) int { return n + 1 })
									}
								})
							})
						}
					})
				})
				ui.DynamicOn(mode.Get, func(index int) {
					if index == 0 {
						ui.DynamicOn(collectionRevision.Get, func(int) {
							ui.DynamicOn(collectionAction.Get, func(action string) {
								if action != "" {
									apply := func() {
										applyRequestCollectionAction(store, action, treeSelection.Peek(), collectionName.Peek(), tab, func() { saveTabs() }, message, func(key string) {
											treeSelection.Set(key)
											detail.Set(key)
											collectionAction.Set("")
											if action == "create-openapi-collection" {
												openAPIExpanded.Set(true)
											}
											collectionRevision.Update(func(n int) int { return n + 1 })
										})
									}
									if action == "delete-node" {
										confirm(tr("删除集合或文件夹"), func() { apply(); collectionAction.Set("") })
									} else {
										ui.Row().Style(layout.Width(layout.Fill), layout.Gap(4)).Children(func() {
											ui.TextInput(collectionName).Placeholder(tr("名称")).Style(layout.Grow(1), layout.Width(0))
											ui.Button(tr("保存")).OnClick(apply)
											ui.Button(tr("取消")).OnClick(func() { collectionAction.Set("") })
										})
									}
								}
							})
							requestCollectionTree(store, treeSelection, func(key string) {
								if requestTreeIsRequest(key) {
									if group, item, ok := requestTreeSaved(store, key); ok {
										openSaved(group.ID, item)
									}
								} else {
									detail.Set(key)
								}
							})
						})
					} else {
						ui.DynamicOn(historyRevision.Get, func(int) {
							var entries []historyEntry
							if err := store.ReadWorkspace("history", &entries); err != nil {
								ui.Text(err.Error())
								return
							}
							for _, entry := range entries {
								item := entry
								ui.Button(fmt.Sprintf("%s  %d  %s", item.Request.Method, item.Response.Status, item.Request.URL)).OnClick(func() {
									for i, existing := range tabs {
										if existing.SourceHistoryID == item.ID {
											show(i)
											return
										}
									}
									next := newTab()
									next.Request, next.Response, next.SourceHistoryID = item.Request, &item.Response, item.ID
									tabs = append(tabs, next)
									show(len(tabs) - 1)
								}).Style(layout.Width(layout.Fill))
							}
						})
					}
				})
			})
		}, func() {
			ui.DynamicOn(detail.Get, func(key string) {
				if key == "request" {
					requestEditor(store, tab, func() { saveTabs() }, func() environment { return byID[selected.Peek()] }, message, openSaved, syncTabs, func() { historyRevision.Update(func(n int) int { return n + 1 }) }, func(entry historyEntry) {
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
				} else {
					requestCollectionDetail(store, key, openAPIExpanded, message, syncTabs, func(next collection) { collectionRevision.Update(func(n int) int { return n + 1 }) })
				}
			})
		}).Limits(ui.SplitLimits{FirstMin: 220, SecondMin: 500}).Style(layout.Grow(1), layout.Width(layout.Fill), layout.Height(layout.Fill))
	})
}

func requestEditor(store *mockapi.Store, tab *requestTab, save func(), env func() environment, message *ui.Signal[string], openSaved func(string, savedRequest), syncTabs applySync, historyChanged func(), restore func(historyEntry)) {
	data := tab.Request
	name, method, address := ui.NewSignal(data.Name), ui.NewSignal(data.Method), ui.NewSignal(data.URL)
	description, pathParams := ui.NewSignal(data.Description), pairSignal(data.PathParams)
	params, headers, form := pairSignal(data.Params), pairSignal(data.Headers), pairSignal(data.FormParams)
	mode, body, filename := ui.NewSignal(data.BodyMode), ui.NewSignal(data.Body), ui.NewSignal(data.BodyFileName)
	auth, user, password := ui.NewSignal(data.Auth), ui.NewSignal(data.AuthValue), ui.NewSignal(data.AuthPassword)
	location, key, secret := ui.NewSignal(data.APIKeyLocation), ui.NewSignal(data.APIKeyName), ui.NewSignal(data.APIKeyValue)
	files := map[string][]string{}
	snapshot := func() draft {
		return draft{Name: name.Get(), Method: method.Get(), URL: address.Get(), Description: description.Get(), PathParams: pathParams.Get(), Params: params.Get(), Headers: headers.Get(), Auth: auth.Get(), AuthValue: user.Get(), AuthPassword: password.Get(), APIKeyLocation: location.Get(), APIKeyName: key.Get(), APIKeyValue: secret.Get(), BodyMode: mode.Get(), Body: body.Get(), BodyFileName: filename.Get(), FormParams: form.Get()}
	}
	ui.Watch(func() string { raw, _ := json.Marshal(snapshot()); return string(raw) }, func(value, previous string) { tab.Request = snapshot(); save() })
	response := ui.NewSignal(tab.Response)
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
					historyChanged()
				}
			})
		}()
	}
	ui.Row().Style(layout.Width(layout.Fill), layout.Gap(8), layout.Align(layout.Center)).Children(func() {
		ui.Select(method, methods[1:]).Style(layout.Width(100))
		ui.TextInput(address).Placeholder("https://…").OnSubmit(send).Style(layout.Grow(1), layout.Width(0))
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
	row(func() {
		ui.Text(tr("请求名称")).Style(layout.TextColor(layout.Palette.TextMuted))
		ui.TextInput(name).Placeholder(tr("名称")).Style(layout.Width(220))
	})
	row(func() {
		ui.Text(tr("请求描述")).Style(layout.TextColor(layout.Palette.TextMuted))
		ui.TextInput(description).Placeholder(tr("说明此请求的用途")).Style(layout.Width(360))
	})
	section := ui.NewSignal(0)
	ui.SplitPercent(ui.NewSignal(float32(56)), func() {
		ui.Column().Style(layout.Width(layout.Fill), layout.Height(layout.Fill), layout.Gap(8)).Children(func() {
			ui.Tabs(section, tr("参数"), tr("请求头"), tr("鉴权"), tr("请求体"))
			ui.ScrollView().Style(layout.Grow(1), layout.Width(layout.Fill), layout.Gap(6)).Children(func() {
				ui.DynamicOn(section.Get, func(index int) {
					switch index {
					case 0:
						version := ui.NewSignal(0)
						ui.Button(tr("提取 URL 参数")).Style(layout.Width(175)).OnClick(func() {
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
						ui.SelectNamed(auth, []string{"none", "bearer", "basic", "api-key"}, func(value string) string {
							return map[string]string{"none": tr("无认证"), "bearer": "Bearer", "basic": "Basic", "api-key": tr("API 密钥")}[value]
						})
						ui.DynamicOn(auth.Get, func(kind string) {
							switch kind {
							case "basic":
								ui.TextInput(user).Placeholder(tr("用户名"))
								ui.TextInput(password).Password(true).Placeholder(tr("密码"))
							case "bearer":
								ui.TextInput(user).Placeholder("Token")
							case "api-key":
								ui.SelectNamed(location, []string{"header", "query"}, func(value string) string {
									return map[string]string{"header": tr("请求头"), "query": tr("查询参数")}[value]
								})
								ui.TextInput(key).Placeholder(tr("名称"))
								ui.TextInput(secret).Placeholder(tr("值"))
							}
						})
					case 3:
						ui.SelectNamed(mode, []string{"none", "json", "xml", "text", "form-urlencoded", "form-data", "binary"}, func(value string) string {
							return map[string]string{"none": tr("无请求体"), "json": "JSON", "xml": "XML", "text": tr("纯文本"), "form-urlencoded": "x-www-form-urlencoded", "form-data": "multipart/form-data", "binary": tr("二进制文件")}[value]
						})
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
					}
				})
			})
		})
	}, func() {
		ui.Column().Style(layout.Width(layout.Fill), layout.Height(layout.Fill), layout.Gap(8), layout.Padding(8, 0)).Children(func() {
			ui.DynamicOn(response.Get, func(result *mockapi.HTTPResponse) {
				if result == nil {
					ui.Spacer()
					ui.Row().Style(layout.Width(layout.Fill)).Children(func() {
						ui.Spacer()
						ui.Text(tr("尚未发送请求")).Style(layout.TextColor(layout.Palette.TextMuted))
						ui.Spacer()
					})
					ui.Spacer()
					return
				}
				view := ui.NewSignal(0)
				ui.Row().Style(layout.Width(layout.Fill), layout.Align(layout.Center), layout.Gap(10)).Children(func() {
					ui.Tabs(view, tr("格式化"), tr("原文"), tr("响应头"))
					ui.Spacer()
					ui.Badge(fmt.Sprintf("%d %s", result.Status, result.StatusText)).Tooltip(result.FinalURL)
					ui.Text(fmt.Sprintf("%d ms   %d B", result.DurationMs, result.Size)).Style(layout.SingleLine(true))
					ui.Button(tr("复制响应")).OnClick(func() { copyText(message, result.Body) })
				})
				if result.Truncated {
					ui.Text(tr("响应已截断"))
				}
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
					codePane(ui.NewSignal(content), language, true, 0)
				})
			})
		})
	}).Limits(ui.SplitLimits{FirstMin: 140, SecondMin: 120}).Style(layout.Grow(1), layout.Width(layout.Fill))
}
