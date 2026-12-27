package desktop

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

func masked(cx *core.Scope, value *string, hint string) node {
	s := core.NewSignal(cx, *value)
	return desktopInput{Masked: true, Placeholder: hint, Value: s.Get, OnChange: func(v string) { *value = v; s.Set(v) }}
}

func (w *workspace) specTargetPicker(data libraryData) {
	target := lookup(data, w.selectedCollectionID)
	if target == nil && len(data) > 0 {
		target = data[0]
	}
	w.specEditor(data, target, "", false)
}

func specFolderOptions(g object) []ui.Option[string] {
	options := []ui.Option[string]{{Value: "root", Label: tr("集合根目录")}}
	visited := map[string]bool{}
	var walk func(string, string)
	walk = func(parent, prefix string) {
		for _, f := range ordered(list(g["folders"]), "parentId", parent) {
			id := str(f, "id")
			if id == "" || visited[id] {
				continue
			}
			visited[id] = true
			name := prefix + str(f, "name")
			options = append(options, ui.Option[string]{Value: id, Label: name})
			walk(id, name+" / ")
		}
	}
	walk("", "")
	return options
}

func (w *workspace) specEditor(data libraryData, g object, folder string, syncSource bool) {
	pending := object{"name": "OpenAPI", "id": uuid.NewString(), "folders": []any{}, "requests": []any{}}
	creating := g == nil
	if creating {
		g = pending
	}
	target := g
	if folder != "" {
		target = lookup(list(g["folders"]), folder)
	}
	var source specSource
	json.Unmarshal([]byte(pretty(target["openApiSource"])), &source)
	if !syncSource {
		source.URL = ""
		source.Auth = nil
	}
	auth := credentials{}
	useAuth := source.Auth != nil
	if useAuth {
		auth = *source.Auth
	}
	raw := w.read("collections")
	name := str(pending, "name")
	changeTarget := func(group object, folderID string) {
		creating = group == nil
		if creating {
			group = pending
		}
		g, folder = group, folderID
		syncSource = false
		w.redrawDetail()
	}
	path, pasted := "", ""
	var pickedDirectory core.Directory
	hasDirectory := false
	directoryLoading := false
	directoryFiles := []string{}
	directoryFile := ""
	directorySeq := 0
	mode := "URL"
	var form func(*core.Scope) node
	var operationID int
	taskSeq := 0
	taskActive := false
	closeEditor := func() {
		operationID++
		if taskActive && taskSeq == w.seq {
			taskActive = false
			w.cancelOperation()
			w.cancel = nil
		}
		w.closeDetail()
	}
	runEditorTask := func(fn func(context.Context) (object, error), done func(object)) {
		operationID++
		id := operationID
		w.cancelOperation()
		seq := w.seq
		ctx, cancel := context.WithCancel(context.Background())
		w.cancel = cancel
		taskSeq = seq
		taskActive = true
		w.message.Set(tr("正在连接…"))
		w.detail = func(*core.Scope) node {
			return scroll(label(tr("正在读取并比对…")), btn(tr("停止"), closeEditor))
		}
		w.redrawDetail()
		go func() {
			result, err := fn(ctx)
			cancel()
			w.cx.Post(func() {
				if id != operationID || seq != w.seq {
					return
				}
				taskActive = false
				w.cancel = nil
				w.message.Set("")
				if err != nil {
					w.message.Set(err.Error())
					w.detail = form
					w.redrawDetail()
					return
				}
				done(result)
				if w.detail == nil {
					w.redraw()
				} else {
					w.redrawDetail()
				}
			})
		}()
	}
	preview := func() {
		if creating && strings.TrimSpace(name) == "" {
			w.message.Set(tr("请输入集合名称"))
			return
		}
		selected := specSource{URL: source.URL}
		destination := g
		if folder != "" {
			destination = lookup(list(g["folders"]), folder)
		}
		var prior specSource
		json.Unmarshal([]byte(pretty(destination["openApiSource"])), &prior)
		selected.Managed = prior.Managed
		selected.URL = strings.TrimSpace(source.URL)
		localFile, body := "", ""
		var directories []core.Directory
		switch mode {
		case "文件":
			selected.URL = ""
			localFile = path
		case "文件夹":
			if !hasDirectory || directoryFile == "" {
				w.message.Set(tr("请选择文件夹中的 OpenAPI 文档"))
				return
			}
			selected.URL = ""
			localFile = directoryFile
			directories = []core.Directory{pickedDirectory}
		case "粘贴":
			selected.URL = ""
			body = pasted
		default:
			if useAuth {
				a := auth
				selected.Auth = &a
			}
		}
		server, local := w.server, w.local
		projectID := w.project
		title := str(g, "name")
		if creating {
			title = strings.TrimSpace(name)
		}
		runEditorTask(func(ctx context.Context) (object, error) {
			doc, e := loadSpec(ctx, local, selected, localFile, body, directories...)
			if e != nil {
				return nil, e
			}
			input := specSnapshot(g, folder, selected, doc)
			input["preview"] = true
			result, e := call(ctx, server, "POST", "/http/openapi/import", input)
			if e != nil {
				return nil, e
			}
			delete(input, "preview")
			return object{"input": input, "result": result}, nil
		}, func(o object) {
			summary := o["result"].(object)
			apply := func() {
				if raw != w.read("collections") || w.server != server || w.project != projectID {
					w.message.Set(tr("项目或集合已变化，请重新预览"))
					return
				}
				savePath := w.base() + "/http-data/collections"
				runEditorTask(func(ctx context.Context) (object, error) {
					result, e := call(ctx, server, "POST", "/http/openapi/import", o["input"])
					if e != nil {
						return nil, e
					}
					next := mergeSpec(g, folder, selected, result)
					next["name"] = title
					updated := append(libraryData{}, data...)
					if creating {
						updated = append(updated, next)
					} else {
						for i, item := range updated {
							if item["id"] == g["id"] {
								updated[i] = next
							}
						}
					}
					encoded, e := json.Marshal(updated)
					if e != nil {
						return nil, e
					}
					if _, e = call(ctx, server, "PUT", savePath, object{"value": string(encoded)}); e != nil {
						return nil, e
					}
					return object{"next": next, "updated": updated, "encoded": string(encoded), "result": result}, nil
				}, func(result object) {
					next := result["next"].(object)
					updated := result["updated"].(libraryData)
					current, ok := w.data["data"].(object)
					if !ok {
						w.message.Set(tr("请先加载项目数据"))
						return
					}
					current["collections"] = str(result, "encoded")
					w.reconcileLibrary(updated)
					w.selectedCollectionID = str(next, "id")
					w.detail = nil
					w.updateSyncedTabs(g, next)
					w.ensureBaseURL(str(result["result"].(object), "baseUrl"))
				})
			}
			w.detail = func(*core.Scope) node {
				nodes := []node{label(tr("预览变更") + " · " + title), label(fmt.Sprintf(tr("共 %v   新增 %v   更新 %v   移除 %v"), summary["total"], summary["added"], summary["updated"], summary["removed"])), label("baseUrl    " + str(summary, "baseUrl")), row(primaryBtn(tr("应用同步"), apply), btn(tr("返回"), func() { w.detail = form; w.redrawDetail() }))}
				changes, _ := summary["changes"].(object)
				for _, group := range []struct{ key, title string }{
					{key: "added", title: "新增"},
					{key: "updated", title: "更新"},
					{key: "removed", title: "删除"},
				} {
					key := group.key
					entries, _ := changes[key].([]any)
					if len(entries) > 0 {
						nodes = append(nodes, label(tr(group.title)))
					}
					for _, item := range entries {
						nodes = append(nodes, label(fmt.Sprint(item)))
					}
				}
				return scroll(nodes...)
			}
		})
	}
	form = func(cx *core.Scope) node {
		title := tr("导入 OpenAPI")
		if syncSource {
			title = tr("同步 OpenAPI")
		}
		nodes := []node{label(title)}
		options := []ui.Option[string]{{Value: str(pending, "id"), Label: tr("新建集合")}}
		for _, group := range data {
			options = append(options, ui.Option[string]{Value: str(group, "id"), Label: str(group, "name")})
		}
		nodes = append(nodes, row(label(tr("集合")), ui.Select[string]{TestID: "spec-collection", Placement: core.PlaceBottom, Style: selectStyle(280), Options: options, Value: func() string {
			return str(g, "id")
		}, OnChange: func(id string) { changeTarget(lookup(data, id), "") }}))
		if !creating {
			nodes = append(nodes, row(label(tr("文件夹")), ui.Select[string]{TestID: "spec-folder", Placement: core.PlaceBottom, Style: selectStyle(280), Options: specFolderOptions(g), Value: func() string {
				if folder == "" {
					return "root"
				}
				return folder
			}, OnChange: func(id string) {
				if id == "root" {
					id = ""
				}
				changeTarget(g, id)
			}}))
		}
		if creating {
			nodes = append(nodes, field(cx, &name, tr("集合名称"), false))
		}
		nodes = append(nodes, w.picker(mode, "URL 文件 文件夹 粘贴", 128, func(v string) {
			directorySeq++
			mode = v
		}))
		switch mode {
		case "文件":
			nodes = append(nodes, label(path), btn(tr("选择 JSON 或 YAML 文件"), func() {
				cx.PickFiles(core.PickFilesOptions{Types: []string{".json", ".yaml", ".yml"}}, func(files []core.File, err error) {
					if err != nil {
						w.message.Set(err.Error())
						return
					}
					if len(files) > 0 {
						path = files[0].Path
						w.redrawDetail()
					}
				})
			}))
		case "文件夹":
			directoryLabel := tr("未选择文档目录")
			if hasDirectory {
				directoryLabel = pickedDirectory.Name
			} else if directoryLoading {
				directoryLabel = tr("正在读取文档目录")
			}
			nodes = append(nodes, row(btn(tr("选择 OpenAPI 文件夹"), func() {
				cx.PickDirectories(core.PickDirectoriesOptions{Title: tr("选择 OpenAPI 文件夹")}, func(directories []core.Directory, err error) {
					if err != nil {
						w.message.Set(err.Error())
						return
					}
					if len(directories) == 0 {
						return
					}
					picked := directories[0]
					directorySeq++
					seq := directorySeq
					pickedDirectory = picked
					hasDirectory = false
					directoryLoading = true
					directoryFiles = nil
					directoryFile = ""
					w.redrawDetail()
					go func() {
						files, readErr := openAPIFiles(picked)
						w.cx.Post(func() {
							if seq != directorySeq {
								return
							}
							directoryLoading = false
							if readErr != nil {
								w.message.Set(readErr.Error())
								w.redrawDetail()
								return
							}
							hasDirectory = true
							directoryFiles = files
							directoryFile = preferredOpenAPIFile(files)
							w.message.Set("")
							w.redrawDetail()
						})
					}()
				})
			}), label(directoryLabel)))
			if hasDirectory {
				if len(directoryFiles) == 0 {
					nodes = append(nodes, label(tr("所选目录中没有 JSON 或 YAML 文档")))
				} else {
					options := make([]ui.Option[string], 0, len(directoryFiles))
					for _, file := range directoryFiles {
						options = append(options, ui.Option[string]{Value: file, Label: file})
					}
					nodes = append(nodes, row(label(tr("OpenAPI 文档")), ui.Select[string]{Placement: core.PlaceBottom, Style: selectStyle(360), Options: options, Value: func() string { return directoryFile }, OnChange: func(file string) {
						directoryFile = file
						w.redrawDetail()
					}}))
				}
			}
		case "粘贴":
			nodes = append(nodes, field(cx, &pasted, "OpenAPI JSON / YAML", true))
		default:
			nodes = append(nodes, label(tr("OpenAPI 文档 URL")), field(cx, &source.URL, "https://example.com/openapi.yaml", false), ui.Checkbox{Label: tr("使用 Basic 认证"), Checked: func() bool { return useAuth }, OnChange: func(v bool) { useAuth = v; w.redrawDetail() }})
			if useAuth {
				nodes = append(nodes, field(cx, &auth.Username, tr("用户名"), false), masked(cx, &auth.Password, tr("密码")), label(tr("应用后凭据将随同步源保存在当前服务的项目中。")))
			}
		}
		nodes = append(nodes, row(btn(tr("预览变更"), preview)))
		return scroll(nodes...)
	}
	w.detail = form
	w.redrawDetail()
}
