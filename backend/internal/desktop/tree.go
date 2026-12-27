package desktop

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

type mockNode struct {
	kind, id, parent, owner string
	data                    object
}

func (n mockNode) treeKey() string {
	if n.kind == "root" {
		return "root:"
	}
	return n.kind + ":" + n.id
}

func (n mockNode) treeParentKey() string {
	switch n.kind {
	case "folder":
		if n.parent != "" {
			if n.owner != "" && n.parent == n.owner {
				return "endpoint:" + n.owner
			}
			return "folder:" + n.parent
		}
		if n.owner != "" {
			return "endpoint:" + n.owner
		}
	case "endpoint":
		if n.parent != "" {
			return "folder:" + n.parent
		}
	case "variant":
		if n.parent != n.owner {
			return "folder:" + n.parent
		}
		return "endpoint:" + n.owner
	}
	return "root:"
}

func mockNodes(tree object) []mockNode {
	nodes := []mockNode{{kind: "root", data: object{"name": tr("根目录")}}}
	for _, f := range list(tree["folders"]) {
		parent := str(f, "parentId")
		if parent == "" {
			parent = str(f, "parentEndpointId")
		}
		nodes = append(nodes, mockNode{"folder", str(f, "id"), parent, str(f, "responseEndpointId"), f})
	}
	for _, e := range list(tree["endpoints"]) {
		id := str(e, "id")
		nodes = append(nodes, mockNode{"endpoint", id, str(e, "folderId"), id, e})
		for _, v := range list(e["variants"]) {
			parent := str(v, "folderId")
			if parent == "" {
				parent = id
			}
			nodes = append(nodes, mockNode{"variant", str(v, "id"), parent, id, v})
		}
	}
	return nodes
}

func (w *workspace) syncMockTreeExpansion(tree object) {
	current := map[string]bool{}
	for _, n := range mockNodes(tree) {
		if n.kind == "folder" || n.kind == "endpoint" {
			current[n.treeKey()] = true
		}
	}
	if w.folded == nil {
		w.folded = map[string]bool{}
	}
	if !w.treeKnownInitialized {
		if len(current) == 0 {
			return
		}
		w.treeKnownInitialized = true
		w.treeKnown = current
		return
	}
	for key := range current {
		if !w.treeKnown[key] {
			w.folded[key] = true
		}
	}
	for key := range w.folded {
		if !current[key] {
			delete(w.folded, key)
		}
	}
	w.treeKnown = current
}

func (n mockNode) canMove(target mockNode, index map[string]mockNode) bool {
	if n.kind == "root" || n.id == target.id || n.parent == target.id {
		return false
	}
	switch n.kind {
	case "endpoint":
		if target.kind == "root" {
			return n.parent != ""
		}
		return target.kind == "folder" && target.owner == ""
	case "variant":
		if target.kind == "endpoint" {
			return target.id == n.owner && n.parent != n.owner
		}
		return target.kind == "folder" && n.owner == target.owner
	case "folder":
		if target.kind == "root" {
			return n.owner == "" && n.parent != ""
		}
		if target.kind != "folder" && target.kind != "endpoint" {
			return false
		}
		if target.kind == "endpoint" && target.id != n.owner || target.kind == "folder" && n.owner != target.owner {
			return false
		}
		if target.kind == "folder" && target.id == n.parent {
			return false
		}
		for ancestor, steps := target.id, 0; ancestor != ""; steps++ {
			if ancestor == n.id || steps >= len(index) {
				return false
			}
			ancestor = index[ancestor].parent
		}
		return true
	}
	return false
}
func (n mockNode) title() string {
	name := str(n.data, "name")
	switch n.kind {
	case "endpoint":
		return str(n.data, "method") + "    " + str(n.data, "path") + "    " + name
	case "variant":
		return tr("响应    ") + name
	case "folder":
		return tr("目录    ") + name
	}
	return name
}

func mockMethodMark(method string) node {
	full := strings.ToUpper(strings.TrimSpace(method))
	if full == "" {
		full = "HTTP"
	}
	text, color := full, uint32(0x000000)
	switch full {
	case "GET":
		color = 0x61affe
	case "POST":
		color = 0x49cc90
	case "PUT":
		color = 0xfca130
	case "PATCH":
		text, color = "PTCH", 0x50e3c2
	case "DELETE":
		text, color = "DEL", 0xf93e3e
	case "HEAD":
		color = 0x9012fe
	case "OPTIONS":
		text, color = "OPT", 0x0d5aa7
	default:
		if runes := []rune(text); len(runes) > 4 {
			text = string(runes[:4])
		}
	}
	return core.View{
		Style:    core.Style{Width: core.Pt(36), Height: core.Pt(20), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
		Children: []node{core.Text{Content: text, Style: core.Style{FontSize: 12, FontWeight: core.FontWeightBold, LineHeightMultiple: 1, Color: core.RGB(color)}}},
	}
}

func mockTreeName(name string, muted bool) node {
	style := ui.TypeBody
	style.FlexGrow = 1
	style.MinWidth = core.Pt(0)
	style.WhiteSpace = core.WhiteSpaceNoWrap
	style.NumberOfLines = 1
	style.TextOverflow = core.EllipsizeTail
	if muted {
		style.Color = core.ColorTextMuted
	}
	return core.Text{Content: name, Style: style}
}

func (n mockNode) path(base string) string {
	switch n.kind {
	case "folder":
		return base + "/folders/" + url.PathEscape(n.id)
	case "endpoint":
		return base + "/endpoints/" + url.PathEscape(n.id)
	case "variant":
		return base + "/endpoints/" + url.PathEscape(n.owner) + "/variants/" + url.PathEscape(n.id)
	}
	return base
}
func (w *workspace) moveMock(n, target mockNode) {
	ep := ""
	if n.kind == "variant" {
		ep = n.owner
	}
	w.save("POST", w.base()+"/tree/move", object{"type": n.kind, "id": n.id, "endpointId": ep, "parentType": target.kind, "parentId": target.id})
}

func treeContextMenu(cx *core.Scope, id string, trigger node, actions []node) node {
	return base.ContextMenu{
		TestID: id, Trigger: trigger, Children: actions, Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0)},
		Presentation: base.PresentPopup, Offset: 2, Margin: 8,
		PopupStyleFunc: func() core.Style {
			return ui.FinOf(cx).Menu().Over(core.Style{
				MinWidth: core.Pt(120), Padding: core.All(4), CornerRadius: ui.RadiusControl + 2,
				BorderWidth: 1, Color: core.ColorText,
			})
		},
	}
}

type treeActions []node

func (items *treeActions) add(text string, icon func() *core.SVG, fn func()) {
	*items = append(*items, ui.MenuItem{Text: tr(text), Icon: icon, OnSelect: fn})
}

func (w *workspace) selectMockRoot() {
	if w.treeSelection == nil {
		return
	}
	w.treeSelection.Set("root:")
	w.treeDetailKey = "root:"
	w.detail = nil
	w.redraw()
}

func (w *workspace) selectedMockKey() string {
	if w.treeSelection != nil {
		if keys := w.treeSelection.Keys(); len(keys) != 0 {
			key, _ := keys[0].(string)
			return key
		}
	}
	return ""
}

func (w *workspace) syncMockTreeSelection(cx *core.Scope) {
	if w.treeSelection == nil {
		return
	}
	key := w.selectedMockKey()
	if w.loadingMockKey != "" && key != w.loadingMockKey {
		w.cancelOperation()
	}
	if key == w.treeDetailKey || (w.loadingMockKey != "" && key == w.loadingMockKey) {
		return
	}
	for _, n := range mockNodes(func() object {
		data, _ := w.data["data"].(object)
		return data
	}()) {
		if n.treeKey() != key || (n.kind != "endpoint" && n.kind != "variant") {
			continue
		}
		selected, selection, seq := n, w.treeSelection, w.seq
		cx.Post(func() {
			if w.page != "tree" || w.treeSelection != selection || w.seq != seq || w.selectedMockKey() != key {
				return
			}
			w.openMockNode(selected)
		})
		return
	}
	w.treeDetailKey = key
	w.detail = nil
}

func (w *workspace) revealMockNode(tree object, target mockNode) {
	if w.folded == nil {
		w.folded = map[string]bool{}
	}
	byKey := map[string]mockNode{}
	for _, item := range mockNodes(tree) {
		byKey[item.treeKey()] = item
	}
	current := target
	visited := map[string]bool{}
	for current.kind != "root" && !visited[current.treeKey()] {
		visited[current.treeKey()] = true
		w.folded[current.treeKey()] = false
		parent, ok := byKey[current.treeParentKey()]
		if !ok {
			return
		}
		current = parent
	}
}

func (w *workspace) openMockNode(n mockNode) {
	key := n.treeKey()
	if w.loadingMockKey != "" && w.loadingMockKey != key {
		w.cancelOperation()
	}
	if w.treeSelection == nil {
		w.treeSelection = ui.NewSelection(w.cx, false)
	}
	if !w.treeSelection.Has(key) {
		w.treeSelection.Set(key)
	}
	if w.loadingMockKey == key || (w.treeDetailKey == key && w.detail != nil) {
		return
	}
	server, path := w.server, n.path(w.base())
	w.runOperation(key, func(ctx context.Context) (object, error) {
		result, err := call(ctx, server, "GET", path, nil)
		if err == nil {
			data, _ := result["data"].(object)
			if str(data, "id") != n.id {
				return nil, fmt.Errorf("%s", tr("接口详情加载失败"))
			}
		}
		return result, err
	}, func(result object) {
		if w.page != "tree" || w.selectedMockKey() != key {
			return
		}
		if data, ok := result["data"].(object); ok {
			w.treeDetailKey = key
			w.edit(map[string]string{"endpoint": "接口", "variant": "响应"}[n.kind], path, data)
		}
	})
}

func (w *workspace) treeOverview() node {
	root := mockNode{kind: "root"}
	selected := root
	if w.treeSelection != nil {
		if key := w.selectedMockKey(); key != "" {
			for _, n := range mockNodes(func() object {
				data, _ := w.data["data"].(object)
				return data
			}()) {
				if n.treeKey() == key {
					selected = n
					break
				}
			}
		}
	}
	if selected.kind == "endpoint" || selected.kind == "variant" {
		return scroll(label(str(selected.data, "name")), label(selected.title()), btn(tr("编辑"), func() { w.openMockNode(selected) }))
	}
	title := tr("根目录")
	if selected.kind == "folder" {
		title = str(selected.data, "name")
	}
	nodes := []node{label(title)}
	if selected.kind == "folder" && selected.owner != "" {
		endpointID := selected.owner
		folderID := selected.id
		nodes = append(nodes, core.Text{Content: tr("此目录包含接口响应变体。"), Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})}, row(
			btn(tr("新建目录"), func() {
				w.namePrompt(tr("新建目录"), "", func(name string) {
					w.save("POST", w.base()+"/folders", object{"name": name, "parentId": folderID})
				})
			}),
			btn(tr("添加响应"), func() {
				w.editVariant(w.base()+"/endpoints/"+url.PathEscape(endpointID)+"/variants", object{"folderId": folderID})
			}),
		))
		return scroll(nodes...)
	}
	parentFolder := ""
	if selected.kind == "folder" {
		parentFolder = selected.id
	}
	nodes = append(nodes, core.Text{Content: tr("选择接口或响应以查看和编辑详细信息。"), Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})}, row(
		btn(tr("新建目录"), func() {
			w.namePrompt(tr("新建目录"), "", func(name string) {
				input := object{"name": name}
				if parentFolder != "" {
					input["parentId"] = parentFolder
				}
				w.save("POST", w.base()+"/folders", input)
			})
		}),
		btn(tr("新建接口"), func() {
			input := object{"enabled": true, "method": "GET", "path": "/example"}
			if parentFolder != "" {
				input["folderId"] = parentFolder
			}
			w.edit("接口", w.base()+"/endpoints", input)
		}),
	))
	return scroll(nodes...)
}

func copyName(name string, items []object) string {
	used := map[string]bool{}
	for _, item := range items {
		used[str(item, "name")] = true
	}
	chars := []rune(name)
	for i := 1; ; i++ {
		suffix := " (" + tr("副本") + ")"
		if i > 1 {
			suffix = fmt.Sprintf(" (%s %d)", tr("副本"), i)
		}
		candidate := string(chars[:min(len(chars), 100-len([]rune(suffix)))]) + suffix
		if !used[candidate] {
			return candidate
		}
	}
}
func (w *workspace) copyMock(path string, item object, siblings []object) {
	w.save("POST", path+"/copy", object{"name": copyName(str(item, "name"), siblings)})
}
func (w *workspace) reorder(variants string, items []object, from, to int) {
	if from < 0 || to < 0 || from >= len(items) || to >= len(items) {
		return
	}
	ids := make([]string, len(items))
	for i, item := range items {
		ids[i] = str(item, "id")
	}
	ids[from], ids[to] = ids[to], ids[from]
	w.save("POST", variants+"/reorder", object{"ids": ids})
}
func (w *workspace) serviceURL() string {
	return w.server + strings.TrimRight(w.mockPrefix, "/") + "/" + url.PathEscape(w.project)
}

func (w *workspace) mockAddress(path string) {
	copyAddress := func() {
		address := w.serviceURL() + path
		w.cx.SetClipboard(address)
		w.message.Set(tr("已复制地址") + "  " + address)
	}
	if w.mockPrefix != "" {
		copyAddress()
		return
	}
	// Older servers only report the prefix in the single-project response.
	w.api("GET", w.base(), nil, func(result object) {
		w.mockPrefix = str(result, "mockPrefix")
		copyAddress()
	})
}
func (w *workspace) mockActions(n mockNode, all []mockNode, index map[string]mockNode) []node {
	var actions treeActions
	path := n.path(w.base())
	if n.kind != "variant" {
		actions.add("新建目录", lucide.FolderPlus, func() {
			w.namePrompt(tr("新建目录"), "", func(name string) {
				input := object{"name": name}
				if n.kind == "folder" {
					input["parentId"] = n.id
				} else if n.kind == "endpoint" {
					input["parentEndpointId"] = n.id
				}
				w.save("POST", w.base()+"/folders", input)
			})
		})
		if n.owner == "" {
			actions.add("新建接口", lucide.FilePlus, func() {
				w.edit("接口", w.base()+"/endpoints", object{"enabled": true, "method": "GET", "path": "/example", "folderId": n.id})
			})
			actions.add("导入", lucide.Import, func() { w.importMockEndpoints(n.id) })
		} else {
			actions.add("添加响应", lucide.Plus, func() {
				input := object{}
				if n.kind == "folder" {
					input["folderId"] = n.id
				}
				w.editVariant(index[n.owner].path(w.base())+"/variants", input)
			})
		}
	}
	if n.kind == "root" {
		actions.add("导出", lucide.Download, w.exportMockEndpoints)
		return actions
	}
	if n.kind == "folder" {
		actions.add("重命名", lucide.Pencil, func() { w.edit("目录", path, n.data) })
	} else {
		toggle, toggleIcon := "启用", lucide.Power
		if n.data["enabled"] == true {
			toggle, toggleIcon = "停用", lucide.PowerOff
		}
		actions.add(toggle, toggleIcon, func() { w.save("PATCH", path+"/toggle", object{"enabled": n.data["enabled"] != true}) })
		if n.kind == "endpoint" {
			actions.add("复制地址", lucide.Link, func() { w.mockAddress(str(n.data, "path")) })
			actions.add("复制", lucide.Copy, func() {
				var endpoints []object
				for _, e := range all {
					if e.kind == "endpoint" {
						endpoints = append(endpoints, e.data)
					}
				}
				w.copyMock(path, n.data, endpoints)
			})
		} else {
			e := index[n.owner]
			siblings := list(e.data["variants"])
			actions.add("复制", lucide.Copy, func() { w.copyMock(path, n.data, siblings) })
			pos := slices.IndexFunc(siblings, func(item object) bool { return str(item, "id") == n.id })
			if pos > 0 {
				actions.add("上移", lucide.ArrowUp, func() { w.reorder(e.path(w.base())+"/variants", siblings, pos, pos-1) })
			}
			if pos >= 0 && pos+1 < len(siblings) {
				actions.add("下移", lucide.ArrowDown, func() { w.reorder(e.path(w.base())+"/variants", siblings, pos, pos+1) })
			}
		}
	}
	actions.add("移动", lucide.FolderInput, func() {
		w.detail = func(*core.Scope) node {
			targets := []node{row(label(tr("移动 ") + str(n.data, "name")))}
			for _, target := range all {
				if n.canMove(target, index) {
					targets = append(targets, btn(target.title(), func() { w.moveMock(n, target) }))
				}
			}
			return scroll(targets...)
		}
		w.redraw()
	})
	actions.add("删除", lucide.Trash, func() { w.remove(path, str(n.data, "name")) })
	return actions
}

func (w *workspace) importMockEndpoints(folder string) {
	if folder == "" {
		folder = "root"
	}
	w.importJSON(tr("导入"), 25<<20, func(s, _ string) {
		w.api("POST", w.base()+"/endpoints/import?folderId="+url.QueryEscape(folder), json.RawMessage(s), func(result object) {
			w.detail = nil
			w.refresh()
		})
	})
}

func (w *workspace) exportMockEndpoints() {
	w.api("GET", w.base()+"/endpoints/export", nil, func(export object) {
		w.exportDocument(tr("导出"), "", pretty(export), "mock-api-endpoints.json")
	})
}

func (w *workspace) tree(cx *core.Scope) []node {
	data, _ := w.data["data"].(object)
	all := mockNodes(data)
	index := map[string]mockNode{}
	byKey := map[string]mockNode{}
	children := map[string][]mockNode{}
	for _, n := range all {
		index[n.id] = n
		byKey[n.treeKey()] = n
		if n.kind != "root" {
			children[n.treeParentKey()] = append(children[n.treeParentKey()], n)
		}
	}
	root := all[0]
	query := strings.ToLower(strings.TrimSpace(w.search))
	filtering := query != "" || w.method != "" || w.status != ""
	var matches []mockNode
	for _, item := range all {
		if item.kind != "endpoint" {
			continue
		}
		if w.method != "" && !strings.EqualFold(str(item.data, "method"), w.method) {
			continue
		}
		if w.status != "" {
			enabled, ok := item.data["enabled"].(bool)
			if !ok || enabled != (w.status == "true") {
				continue
			}
		}
		if query != "" {
			nameMatches := strings.Contains(strings.ToLower(str(item.data, "name")), query)
			pathMatches := strings.Contains(strings.ToLower(str(item.data, "path")), query)
			if !nameMatches && !pathMatches {
				continue
			}
		}
		matches = append(matches, item)
	}
	methodOptions := []ui.Option[string]{{Value: "all", Label: tr("全部方法")}}
	for _, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "ANY"} {
		methodOptions = append(methodOptions, ui.Option[string]{Value: method, Label: method})
	}
	filterNodes := []node{
		grow(desktopInput{TestID: "mock-tree-search", Placeholder: tr("搜索路径或名称"), Value: func() string { w.listTick.Get(); return w.search }, OnChange: func(value string) {
			w.search = value
			w.redrawList()
		}}),
	}
	if w.search != "" {
		filterNodes = append(filterNodes, ui.Button{TestID: "mock-tree-clear-search", Variant: ui.ButtonGhost, Icon: lucide.X, Label: tr("清除搜索"), OnPress: func() { w.search = ""; w.redrawList() }})
	}
	filterVariant := ui.ButtonGhost
	if w.method != "" || w.status != "" {
		filterVariant = ui.ButtonOutline
	}
	filterControls := []node{grow(row(filterNodes...)), ui.Popover{Placement: core.PlaceBottom, TestID: "mock-tree-filter", Label: tr("筛选接口"), Open: func() bool { w.listTick.Get(); return w.treeFilterOpen }, OnOpenChange: func(open bool, _ base.Reason) {
		w.treeFilterOpen = open
		w.redrawList()
	}, Trigger: ui.Button{Variant: filterVariant, Icon: lucide.ListFilter, Label: tr("筛选接口"), TestID: "mock-tree-filter-trigger"}, Children: []node{
		label(tr("方法")),
		ui.Select[string]{Placement: core.PlaceBottom, Style: selectStyle(152), TestID: "mock-tree-method", Value: func() string {
			w.listTick.Get()
			if w.method == "" {
				return "all"
			}
			return w.method
		}, Options: methodOptions, OnChange: func(value string) {
			if value == "all" {
				w.method = ""
			} else {
				w.method = value
			}
			w.redrawList()
		}},
		label(tr("状态")),
		ui.Select[string]{Placement: core.PlaceBottom, Style: selectStyle(152), TestID: "mock-tree-status", Value: func() string {
			w.listTick.Get()
			if w.status == "" {
				return "all"
			}
			return w.status
		}, Options: []ui.Option[string]{{Value: "all", Label: tr("全部状态")}, {Value: "true", Label: tr("已启用")}, {Value: "false", Label: tr("已禁用")}}, OnChange: func(value string) {
			if value == "all" {
				w.status = ""
			} else {
				w.status = value
			}
			w.redrawList()
		}},
		ui.Button{TestID: "mock-tree-reset-filters", Variant: ui.ButtonOutline, Style: autoButtonStyle(), Text: tr("重置"), Disabled: func() bool { return !filtering }, OnPress: func() { w.search, w.method, w.status = "", "", ""; w.redrawList() }},
	}}}
	rootTarget := func(children []node) node {
		style := core.Style{Direction: core.Column, FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0), MinHeight: core.Pt(0)}
		target := core.View{
			TestID: "mock-root-drop-target", Style: style,
			CanDrop: func(value any) bool {
				source, ok := value.(mockNode)
				return ok && source.canMove(root, index)
			},
			OnDrop: func(e core.DragEvent) {
				if source, ok := e.Value.(mockNode); ok && source.canMove(root, index) {
					w.moveMock(source, root)
				}
			},
			Children: children,
		}
		return treeContextMenu(cx, "mock-root-context-menu", target, w.mockActions(root, all, index))
	}
	if w.treeSelection == nil {
		w.treeSelection = ui.NewSelection(w.cx, false)
	}
	filterControls = append(filterControls, core.Dynamic(func(*core.Scope) node {
		target, ok := byKey[w.selectedMockKey()]
		if !ok {
			target = root
		}
		return ui.Menu{TestID: "mock-transfer-menu", Placement: core.PlaceBottom, Label: tr("文件夹操作"), Trigger: ui.Button{Variant: ui.ButtonGhost, Icon: lucide.Ellipsis, Label: tr("文件夹操作")}, Children: []node{
			ui.MenuItem{Text: tr("导出"), Icon: lucide.Download, OnSelect: w.exportMockEndpoints},
			ui.MenuItem{Text: tr("导入"), Icon: lucide.Import, Disabled: func() bool { return target.kind != "root" && (target.kind != "folder" || target.owner != "") }, OnSelect: func() { w.importMockEndpoints(target.id) }},
		}}
	}))
	nodes := []node{row(filterControls...)}
	if filtering && len(matches) == 0 {
		nodes = append(nodes, row(label(tr("没有匹配的接口")), btn(tr("重置"), func() {
			w.search, w.method, w.status = "", "", ""
			w.redrawList()
		})))
		return []node{rootTarget(nodes)}
	}
	if w.folded == nil {
		w.folded = map[string]bool{}
	}
	nodes = append(nodes, ui.Tree{
		TestID:      "mock-tree",
		Label:       tr("Mock 接口目录树"),
		ToggleLabel: tr("展开或折叠目录"),
		Selection:   w.treeSelection,
		Roots: func() []any {
			if !filtering {
				items := children[root.treeKey()]
				keys := make([]any, len(items))
				for i, item := range items {
					keys[i] = item.treeKey()
				}
				return keys
			}
			keys := make([]any, len(matches))
			for i, item := range matches {
				keys[i] = item.treeKey()
			}
			return keys
		},
		Children: func(key any) []any {
			items := children[key.(string)]
			keys := make([]any, len(items))
			for i, item := range items {
				keys[i] = item.treeKey()
			}
			return keys
		},
		Expanded: func(key any) bool { return !w.folded[key.(string)] },
		OnExpand: func(key any, expanded bool) {
			w.folded[key.(string)] = !expanded
			w.redrawList()
		},
		RowLabel: func(key any) string {
			n := byKey[key.(string)]
			title := n.title()
			if n.data["enabled"] == false {
				title += "  ·  " + tr("已停用")
			}
			return title
		},
		Row: func(rowScope *core.Scope, item ui.TreeItem) node {
			return core.Dynamic(func(rowScope *core.Scope) node {
				key, _ := item.Key().(string)
				n, ok := byKey[key]
				if !ok {
					return core.View{}
				}
				title := n.title()
				var content []node
				switch n.kind {
				case "endpoint":
					name := str(n.data, "name")
					if n.data["enabled"] == false {
						name += " (" + tr("已停用") + ")"
					}
					content = []node{mockMethodMark(str(n.data, "method")), mockTreeName(name, n.data["enabled"] == false)}
				case "variant":
					content = []node{core.Icon{SVGFunc: lucide.GitBranch, Style: core.Style{Width: core.Pt(16), Height: core.Pt(16), Color: core.ColorTextMuted}}, mockTreeName(str(n.data, "name"), false)}
				case "folder":
					content = []node{core.Icon{SVGFunc: lucide.Folder, Style: core.Style{Width: core.Pt(16), Height: core.Pt(16), Color: core.ColorTextMuted}}, mockTreeName(str(n.data, "name"), false)}
				default:
					content = []node{mockTreeName(str(n.data, "name"), false)}
				}
				hint := core.NewSignal(rowScope, "")
				sortDrop := func(e core.DragEvent) bool {
					source, ok := e.Value.(mockNode)
					return ok && source.canSortBeside(n) && (n.kind != "folder" || e.Position.Y < e.Size.Height/4 || e.Position.Y > 3*e.Size.Height/4)
				}

				style := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, Padding: core.All(4), FlexGrow: 1, MinWidth: core.Pt(0)}

				view := core.View{
					TestID: "mock-" + n.kind + "-" + n.id, Style: style, StyleFunc: func() core.Style { return treeDropStyle(hint.Get()) },
					Children: append(content, core.Text{ContentFunc: hint.Get}), DragPreview: label(title),
					CanDrop: func(value any) bool {
						source, ok := value.(mockNode)
						return ok && (source.canSortBeside(n) || source.canMove(n, index))
					},
					OnDragLeave: func(core.DragEvent) { hint.Set("") },
					OnDragOver: func(e core.DragEvent) {
						if !sortDrop(e) {
							hint.Set(tr("移入"))
						} else if e.Position.Y > e.Size.Height/2 {
							hint.Set(tr("下方"))
						} else {
							hint.Set(tr("上方"))
						}
					},
					OnDrop: func(e core.DragEvent) {
						hint.Set("")
						source, ok := e.Value.(mockNode)
						if !ok {
							return
						}
						if sortDrop(e) {
							if n.kind != "variant" {
								position := "before"
								if e.Position.Y > e.Size.Height/2 {
									position = "after"
								}
								w.save("POST", w.base()+"/tree/move", object{"type": n.kind, "id": source.id, "targetId": n.id, "position": position})
								return
							}
							endpoint := index[n.owner]
							ids := variantOrder(list(endpoint.data["variants"]), source.id, n.id, e.Position.Y > e.Size.Height/2)
							if ids != nil {
								w.save("POST", endpoint.path(w.base())+"/variants/reorder", object{"ids": ids})
							}
						} else if source.canMove(n, index) {
							w.moveMock(source, n)
						}
					},
				}
				if n.kind != "root" {
					view.DragValue = n
				}
				if n.kind == "endpoint" || n.kind == "variant" {
					view.OnPress = func(e core.PressEvent) {
						if e.Clicks == 1 {
							current, _ := item.Key().(string)
							if current == n.treeKey() {
								w.openMockNode(n)
							}
						}
					}
				}
				actions := w.mockActions(n, all, index)
				var trigger node = view
				if n.kind == "endpoint" {
					trigger = ui.Tooltip{Text: str(n.data, "method") + " " + str(n.data, "path"), Trigger: view}
				}
				target := treeContextMenu(rowScope, "mock-context-menu-"+n.id, trigger, actions)
				return target
			})
		},
		Style: core.Style{MinHeight: core.Pt(320), FlexGrow: 1, FlexBasis: core.Pt(0)},
	})
	return []node{rootTarget(nodes)}
}
