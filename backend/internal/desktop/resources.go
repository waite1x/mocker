package desktop

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/waite1x/mocker/internal/mockapi"
)

func (w *workspace) closeDetail() { w.detail = nil; w.redraw() }

func (w *workspace) treeMutationSelection(method, path string, result object) (string, bool) {
	if w.page != "tree" || !strings.HasPrefix(path, w.base()+"/") {
		return "", false
	}
	parts := strings.Split(strings.TrimPrefix(path, w.base()+"/"), "/")
	created, _ := result["data"].(object)
	createdID := str(created, "id")
	if method == "POST" && createdID != "" {
		switch {
		case len(parts) == 1 && parts[0] == "endpoints":
			return "endpoint:" + createdID, true
		case len(parts) == 1 && parts[0] == "folders":
			return "folder:" + createdID, true
		case len(parts) == 3 && parts[0] == "endpoints" && parts[2] == "variants":
			return "variant:" + createdID, true
		case len(parts) == 3 && parts[0] == "endpoints" && parts[2] == "copy":
			return "endpoint:" + createdID, true
		case len(parts) == 5 && parts[0] == "endpoints" && parts[2] == "variants" && parts[4] == "copy":
			return "variant:" + createdID, true
		}
	}
	if method != "DELETE" || w.treeSelection == nil {
		return "", false
	}
	cursor := w.selectedMockKey()
	if cursor == "" {
		return "", false
	}
	selectedKind, selectedID, _ := strings.Cut(cursor, ":")
	tree, _ := w.data["data"].(object)
	nodes := mockNodes(tree)
	find := func(kind, id string) (mockNode, bool) {
		for _, n := range nodes {
			if n.kind == kind && n.id == id {
				return n, true
			}
		}
		return mockNode{}, false
	}
	if len(parts) == 2 && parts[0] == "endpoints" {
		endpoint, ok := find("endpoint", parts[1])
		if !ok {
			return "", false
		}
		selected, ok := find(selectedKind, selectedID)
		if ok && (selected.treeKey() == endpoint.treeKey() || selected.owner == endpoint.id) {
			if endpoint.parent == "" {
				return "root:", true
			}
			return "folder:" + endpoint.parent, true
		}
	}
	if len(parts) == 4 && parts[0] == "endpoints" && parts[2] == "variants" {
		endpointKey := "endpoint:" + parts[1]
		selected, ok := find(selectedKind, selectedID)
		if cursor == "variant:"+parts[3] {
			return endpointKey, true
		}
		if ok && selected.kind == "variant" && selected.owner == parts[1] {
			return cursor, true
		}
	}
	if len(parts) == 2 && parts[0] == "folders" {
		folder, ok := find("folder", parts[1])
		if !ok || cursor != folder.treeKey() {
			return "", false
		}
		if folder.owner != "" {
			return "endpoint:" + folder.owner, true
		}
		if folder.parent != "" {
			return "folder:" + folder.parent, true
		}
		return "root:", true
	}
	return "", false
}

func (w *workspace) save(method, path string, v any) {
	w.api(method, path, v, func(result object) {
		if w.page == "tree" && method == "PUT" && strings.HasPrefix(path, w.base()+"/endpoints/") {
			w.refresh()
			return
		}
		if w.page == "tree" && ((method == "PATCH" && strings.HasSuffix(path, "/toggle")) || (method == "POST" && (path == w.base()+"/tree/move" || strings.HasSuffix(path, "/reorder") || strings.Contains(path, "/endpoints/import")))) {
			if path == w.base()+"/tree/move" {
				key := w.selectedMockKey()
				if key == "" {
					key = "root:"
				}
				w.treeSelectAfterRefresh = key
				w.detail = nil
			}
			w.refresh()
			return
		}
		if key, changed := w.treeMutationSelection(method, path, result); changed {
			w.treeSelectAfterRefresh = key
			w.detail = nil
			w.refresh()
			return
		}
		if w.page == "tree" && method == "DELETE" && strings.Contains(path, "/variants/") && strings.HasPrefix(w.treeDetailKey, "endpoint:") {
			w.refresh()
			return
		}
		if method == "DELETE" && path == w.base()+"/requests" {
			w.number = 1
		}
		if method == "DELETE" && path == w.base() {
			w.selectProject("", "")
		}
		w.closeDetail()
		w.refresh()
	})
}

func (w *workspace) remove(path, title string) {
	w.confirmPrompt(tr("确认删除 ")+title+tr("？此操作无法撤销。"), func() { w.save("DELETE", path, nil) })
}

func (w *workspace) confirmPrompt(title string, done func()) {
	w.confirmDialogTitle = title
	w.confirmDialogSave = done
	w.confirmDialogOpen.Set(true)
}

func (w *workspace) document(title, text string, save func(string), filename ...string) {
	var namedSave func(string, string)
	if save != nil {
		namedSave = func(content, _ string) { save(content) }
	}
	w.documentWithFileName(title, text, namedSave, filename...)
}

func (w *workspace) importDocument(title string, save func(string, string)) {
	w.documentWithFileName(title, "", save)
}

func importedBaseName(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	if name == "" {
		return ""
	}
	return strings.TrimSuffix(name, filepath.Ext(name))
}

func (w *workspace) documentWithFileName(title, text string, save func(string, string), filename ...string) {
	openedFileName := ""
	w.detail = func(cx *core.Scope) node {
		fileName := "reqmocker.json"
		if len(filename) > 0 && strings.TrimSpace(filename[0]) != "" {
			fileName = filename[0]
		}
		actions := []node{label(title), btn(tr("关闭"), w.closeDetail)}
		if save != nil {
			cx.OnKey("mod+s", func() { save(text, openedFileName) })
			actions = append(actions, btn(tr("打开文件"), func() {
				cx.PickFiles(core.PickFilesOptions{Types: []string{".json"}}, func(files []core.File, err error) {
					if err != nil {
						w.message.Set(err.Error())
						return
					}
					if len(files) == 0 {
						return
					}
					if files[0].Size > 64<<20 {
						w.message.Set(tr("文件超过 64 MB"))
						return
					}
					data, err := os.ReadFile(files[0].Path)
					if err != nil {
						w.message.Set(err.Error())
						return
					}
					text = string(data)
					openedFileName = files[0].Name
					w.redraw()
				})
			}), primaryBtn(tr("提交"), func() { save(text, openedFileName) }))
		}
		actions = append(actions, primaryBtn(tr("另存为"), func() {
			cx.SaveFile(core.SaveOptions{Name: fileName, Data: []byte(text)}, func(_ bool, _ string, err error) {
				if err != nil {
					w.message.Set(err.Error())
				}
			})
		}))
		return scroll(row(actions...), field(cx, &text, "JSON", true))
	}
	w.redraw()
}

func (w *workspace) saveProjectName(method, path, name string) {
	server := w.server
	var ctx context.Context
	w.cx.Run(func() { ctx = w.cx.Context() })
	w.nameDialogBusy.Set(true)
	w.nameDialogError.Set("")
	go func() {
		result, err := call(ctx, server, method, path, object{"name": name})
		w.cx.Post(func() {
			w.nameDialogBusy.Set(false)
			if err != nil {
				w.nameDialogError.Set(err.Error())
				return
			}
			project, _ := result["data"].(object)
			id := str(project, "id")
			if id == "" {
				w.nameDialogError.Set(tr("无效项目列表"))
				return
			}
			w.nameDialogOpen.Set(false)
			if w.server != server || w.page != "projects" {
				return
			}
			if method == "POST" {
				w.api("PUT", "/settings/active-project", object{"value": id}, func(object) { w.selectProject(id, str(project, "name")); w.refresh() })
			} else {
				w.refresh()
			}
		})
	}()
}

func (w *workspace) edit(kind, path string, o object) {
	if kind == "响应" {
		w.editVariant(path, o)
		return
	}
	if kind == "项目" || kind == "目录" {
		title := "名称"
		if o["id"] == nil {
			title = "新建" + kind
		} else {
			title = "重命名"
		}
		w.namePrompt(title, str(o, "name"), func(name string) {
			method := "POST"
			if o["id"] != nil {
				method = "PUT"
			}
			if kind == "项目" {
				w.saveProjectName(method, path, name)
				return
			}
			w.save(method, path, object{"name": name})
		})
		if kind == "项目" {
			w.nameDialogValidate = func(name string) string {
				for _, project := range w.projects {
					if str(project, "id") != str(o, "id") && strings.EqualFold(strings.TrimSpace(str(project, "name")), name) {
						return tr("项目名称已存在")
					}
				}
				return ""
			}
		}
		return
	}
	if kind == "接口" {
		w.editEndpoint(path, o)
	}
}

func (w *workspace) editEndpoint(path string, o object) {
	input := mockapi.EndpointInput{
		Name: str(o, "name"), Path: str(o, "path"), Method: str(o, "method"), Description: str(o, "description"), Enabled: o["enabled"] != false,
	}
	folder := str(o, "folderId")
	method, title := "PUT", "接口详情"
	if o["id"] == nil {
		method, title = "POST", "新建接口"
		if input.Name == "" {
			input.Name = tr("新建接口")
		}
		if input.Method == "" {
			input.Method = "GET"
		}
		if input.Path == "" {
			input.Path = "/example"
		}
	}
	submit := func() {
		v := input
		if folder != "" {
			v.FolderID = &folder
		}
		if strings.TrimSpace(v.Name) == "" || strings.TrimSpace(v.Path) == "" {
			w.message.Set(tr("接口名称和路由路径不能为空"))
			return
		}
		if len([]rune(strings.TrimSpace(v.Name))) > 100 || len([]rune(v.Description)) > 500 {
			w.message.Set(tr("接口名称最多 100 个字符，说明最多 500 个字符"))
			return
		}
		if err := v.Validate(); err != nil {
			w.message.Set(tr("路由路径必须以 / 开头，不能包含查询参数或片段，且最多 500 个字符"))
			return
		}
		input.Name, input.Path = v.Name, v.Path
		w.save(method, path, v)
	}
	w.detail = func(cx *core.Scope) node {
		cx.OnKey("mod+s", submit)
		header := stack(row(grow(label(tr(title))), primaryBtn(tr("保存"), submit), btn(tr("取消"), w.closeDetail)))
		enabled := ui.Switch{TestID: "endpoint-enabled", Label: tr("启用"), Checked: func() bool { return input.Enabled }, OnChange: func(enabled bool) {
			if method == "POST" {
				input.Enabled = enabled
				w.redrawDetail()
				return
			}
			w.api("PATCH", path+"/toggle", object{"enabled": enabled}, func(object) {
				input.Enabled = enabled
				o["enabled"] = enabled
				tree, _ := w.data["data"].(object)
				if item := lookup(list(tree["endpoints"]), str(o, "id")); item != nil {
					item["enabled"] = enabled
				}
				if enabled {
					w.message.Set(tr("接口已启用"))
				} else {
					w.message.Set(tr("接口已停用"))
				}
			})
		}}
		nodes := []node{
			row(label(tr("名称")), grow(fieldWithID(cx, &input.Name, tr("接口名称"), false, "mock-endpoint-name-input")), label(tr("启用")), enabled),
			label(tr("路由路径")),
			row(choice(cx, &input.Method, "ANY "+methods), grow(fieldWithID(cx, &input.Path, "/api/users/:id", false, "mock-endpoint-path-input"))),
			core.Text{Content: tr("支持 :id、* 单段通配符和 ** 多段通配符。路径尾部斜线会自动忽略。"), Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})},
			row(label(tr("所属目录")), grow(w.folderPicker("", folder, func(id string) { folder = id }))),
			label(tr("说明")), textInput(cx, &input.Description, tr("用途或联调说明"), "mock-endpoint-description", 62),
		}
		if method == "PUT" && w.page == "tree" {
			nodes = append(nodes, w.endpointResponses(o)...)
		}
		return core.View{Style: core.Style{Direction: core.Column, FlexGrow: 1, FlexBasis: core.Pt(0), MinHeight: core.Pt(0)}, Children: []node{header, scroll(nodes...)}}
	}
	w.redrawDetail()
}

func (w *workspace) toggle(p string, o object) node {
	on := o["enabled"] == true
	return ui.Switch{LabelFunc: func() string {
		if on {
			return tr("停用")
		}
		return tr("启用")
	}, Checked: func() bool { return on }, OnChange: func(enabled bool) {
		w.save("PATCH", p+"/toggle", object{"enabled": enabled})
	}}
}

func (w *workspace) loadEditor(kind, p string) {
	w.api("GET", p, nil, func(o object) {
		if v, ok := o["data"].(object); ok {
			w.edit(kind, p, v)
		}
	})
}

func (w *workspace) projectPage(cx *core.Scope, projects []object) node {
	create := ui.Button{TestID: "project-create", Icon: lucide.Plus, Text: tr("新建项目"), OnPress: func() { w.edit("项目", "/projects", object{}) }}
	column := func(text string) node {
		return core.Text{Content: tr(text), Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})}
	}
	columns := func(name, id, actions node) node {
		return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, Padding: core.Symmetric(6, 12), CornerRadius: ui.RadiusControl, Hover: &core.Style{Background: core.ColorSurfaceHover}},
			Children: []node{grow(name), grow(id), core.View{Style: core.Style{Width: core.Pt(76)}, Children: []node{actions}}}}
	}
	header := stack(row(grow(label(tr("项目"))), create), columns(column("项目名称"), column("项目 ID"), core.View{}))
	rows := make([]node, 0, len(projects))
	for _, project := range projects {
		id, name := str(project, "id"), str(project, "name")
		path := "/projects/" + url.PathEscape(id)
		nameCell := []node{grow(base.Button{TestID: "project-open-" + id, Label: name, OnPress: func(core.PressEvent) { w.activate(id, name) }, Children: []node{core.Text{Content: name, MaxLines: 2}}})}
		if id == w.project {
			nameCell = append(nameCell, ui.Badge{Variant: ui.BadgeAccent, Text: tr("当前项目")})
		}
		idCell := row(grow(core.Text{Content: id, Selectable: core.SelectableOn, Style: core.Style{FontFamily: "monospace", FontSize: 12}}), ui.IconButton{TestID: "project-copy-" + id, Icon: lucide.Copy, Label: tr("复制项目 ID") + " " + name, OnPress: func() { cx.SetClipboard(id); w.message.Set(tr("项目 ID 已复制")) }})
		delLabel := tr("删除") + " " + name
		if len(projects) == 1 {
			delLabel = tr("至少保留一个项目")
		}
		actions := row(ui.IconButton{TestID: "project-edit-" + id, Icon: lucide.Pencil, Label: tr("重命名") + " " + name, OnPress: func() { w.edit("项目", path, project) }},
			ui.IconButton{TestID: "project-delete-" + id, Icon: lucide.Trash, Label: delLabel, Disabled: func() bool { return len(projects) <= 1 }, OnPress: func() { w.remove(path, name) }})
		rows = append(rows, columns(row(nameCell...), idCell, actions))
	}
	return core.View{TestID: "project-page", Style: core.Style{Direction: core.Column, FlexGrow: 1, MinHeight: core.Pt(0)}, Children: []node{header, scroll(rows...)}}
}

func (w *workspace) content(cx *core.Scope) node {
	if w.page == "help" {
		return w.guide(cx)
	}
	if w.page == "preferences" {
		return w.preferencesView(cx)
	}
	if w.page == "server" {
		return scroll(label(tr("服务地址 · 包含 Web 子路径，无需填写 /api")), fieldWithID(cx, &w.address, "https://example.com", false, "server-address"), row(
			ui.Button{TestID: "server-connect", Text: tr("连接并保存"), OnPress: func() { w.connect(w.address) }},
			ui.Button{Variant: ui.ButtonOutline, TestID: "server-use-local", Text: tr("使用本机服务"), OnPress: func() { w.connect(w.local) }},
		), label(tr("本机服务  ")+w.local))
	}
	if w.page == "client" {
		return w.client(cx)
	}
	var nodes []node
	path := w.base() + "/" + w.page
	items := list(w.data["data"])
	switch w.page {
	case "projects":
		return w.projectPage(cx, items)
	case "tree":
		nodes = w.tree(cx)
	case "dashboard":
		if w.data != nil {
			nodes = append(nodes, label(tr("项目概览")), row(
				grow(btn(tr("接口   ")+str(w.data, "enabledEndpoints")+" / "+str(w.data, "endpoints")+tr(" 已启用"), func() { w.open("endpoints") })),
				grow(btn(tr("响应   ")+str(w.data, "enabledVariants")+" / "+str(w.data, "variants")+tr(" 已启用"), func() { w.open("endpoints") })),
				grow(btn(tr("访问   ")+str(w.data, "requests")+tr("   错误   ")+str(w.data, "errors"), func() { w.open("requests") }))),
				label(tr("最近访问")))
			for _, log := range list(w.data["recent"]) {
				nodes = append(nodes, w.logRow(log))
			}
		}
	case "history":
		nodes = w.historyView(cx)
	case "environments":
		return w.environmentPage(cx)
	case "http-data":
		nodes = w.library(cx)
	case "requests":
		return w.logPage(cx)
	case "endpoints":
		nodes = append(nodes, w.filterControls(cx))
		nodes = append(nodes, row(btn(tr("新建接口"), func() { w.edit("接口", path, object{"enabled": true, "method": "GET", "path": "/example"}) }), btn(tr("批量删除"), func() {
			var ids []string
			for _, item := range items {
				if id := str(item, "id"); w.selected[id] {
					ids = append(ids, id)
				}
			}
			if len(ids) == 0 {
				w.message.Set(tr("请先选择接口"))
				return
			}
			w.confirmPrompt(fmt.Sprintf(tr("确认删除选中的 %d 个接口及其响应？"), len(ids)), func() { w.save("POST", path+"/bulk", object{"ids": ids}) })
		}), btn(tr("导入"), func() {
			w.document(tr("导入接口"), "", func(s string) { w.save("POST", path+"/import", json.RawMessage(s)) })
		}), btn(tr("导出"), func() {
			w.api("GET", path+"/export", nil, func(o object) { w.document(tr("导出接口"), pretty(o), nil) })
		})))
	}
	if w.page == "tree" {
		left := scroll(nodes...)
		right := core.Dynamic(func(cx *core.Scope) node {
			if w.detailTick != nil {
				w.detailTick.Get()
			}
			w.syncMockTreeSelection(cx)
			if w.detail != nil {
				return w.detail(cx)
			}
			return w.treeOverview()
		})
		return ui.ResizablePanelGroup{TestID: "mock-tree-split", Axis: base.Horizontal, HandleLabel: tr("调整目录宽度"), Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), Height: core.Pct(100), MinWidth: core.Pt(0), MinHeight: core.Pt(0)}, OnResize: func(sizes []core.Points) {
			if len(sizes) > 0 {
				w.mockTreeWidth = sizes[0]
			}
		}, Panels: []base.ResizablePanel{
			{TestID: "mock-tree-panel", Size: func() core.Points { return w.mockTreeWidth }, MinSize: 256, Children: []node{left}},
			{TestID: "mock-detail-panel", MinSize: 360, Children: []node{right}},
		}}
	}
	for _, o := range items {
		id, name := str(o, "id"), str(o, "name")
		p := path + "/" + url.PathEscape(id)
		del := btn(tr("删除"), func() { w.remove(p, name) })
		switch w.page {
		case "endpoints":
			mark := "□"
			if w.selected[id] {
				mark = "☑"
			}
			nodes = append(nodes, row(btn(mark, func() { w.selected[id] = !w.selected[id]; w.redraw() }), label(str(o, "method")), grow(btn(name+"    "+str(o, "path"), func() { w.loadEditor("接口", p) })), w.toggle(p, o), btn(tr("复制地址"), func() { w.mockAddress(str(o, "path")) }), btn(tr("复制"), func() { w.copyMock(p, o, items) }), del))
		}
	}
	if w.detail == nil {
		return scroll(nodes...)
	}
	left := scroll(nodes...)
	return core.View{Style: core.Style{Direction: core.Row, FlexGrow: 1}, Children: []node{left, w.detail(cx)}}
}
