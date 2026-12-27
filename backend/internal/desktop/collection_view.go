package desktop

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

func (w *workspace) reconcileLibrary(data libraryData) {
	if lookup(data, w.selectedCollectionID) == nil {
		w.selectedCollectionID = ""
	}
	for _, tab := range w.tabs {
		if tab.ref == nil {
			continue
		}
		g := lookup(data, tab.ref["collectionId"])
		if lookup(list(g["requests"]), tab.ref["requestId"]) == nil {
			tab.ref = nil
		}
	}
}

func (w *workspace) commitLibrary(data libraryData, done func()) {
	current, ok := w.data["data"].(object)
	if !ok {
		w.message.Set(tr("请先加载项目数据"))
		return
	}
	raw, err := json.Marshal(data)
	if err != nil {
		w.message.Set(err.Error())
		return
	}
	w.api("PUT", w.base()+"/http-data/collections", object{"value": string(raw)}, func(object) {
		current["collections"] = string(raw)
		w.reconcileLibrary(data)
		w.detail = nil
		if done != nil {
			done()
		}
	})
}

func (w *workspace) namePrompt(title, name string, done func(string)) {
	w.nameDialogError.Set("")
	w.nameDialogValidate = nil
	w.nameDialogTitle = title
	w.nameDialogValue = name
	w.nameDialogSave = done
	w.nameDialogOpen.Set(true)
}

func (w *workspace) submitName() {
	if !w.nameDialogOpen.Get() || w.nameDialogBusy.Get() {
		return
	}
	name := strings.TrimSpace(w.nameDialogValue)
	var msg string
	switch {
	case name == "":
		msg = tr("请输入名称")
	case len([]rune(name)) > 100:
		msg = tr("名称最多 100 个字符")
	case w.nameDialogValidate != nil:
		msg = w.nameDialogValidate(name)
	}
	if msg != "" {
		w.nameDialogError.Set(msg)
		return
	}
	if w.nameDialogSave != nil {
		w.nameDialogSave(name)
	}
	if !w.nameDialogBusy.Get() {
		w.nameDialogOpen.Set(false)
	}
}

func postmanFilename(name, suffix string) string {
	var safe strings.Builder
	invalid := false
	for _, r := range name {
		valid := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-'
		if valid {
			safe.WriteRune(r)
			invalid = false
		} else if !invalid {
			safe.WriteByte('-')
			invalid = true
		}
	}
	return safe.String() + suffix
}

func (w *workspace) collectionTree(cx *core.Scope) []node {
	data, err := decodeLibrary(w.read("collections"))
	if err != nil {
		return []node{label(err.Error())}
	}
	w.collectionTreeData = data
	if w.collapsed == nil {
		w.collapsed = map[savedNode]bool{}
	}
	var menu treeActions
	menu.add("新建集合", lucide.Plus, func() {
		w.namePrompt(tr("新建集合"), "", func(name string) {
			id := uuid.NewString()
			w.commitLibrary(append(data, object{"id": id, "name": name, "folders": []any{}, "requests": []any{}}), func() { w.selectedCollectionID = id })
		})
	})
	menu.add("导入 OpenAPI", lucide.Download, func() { w.specTargetPicker(data) })
	menu.add("导入集合", lucide.FilePlus, func() {
		w.importDocument(tr("导入集合"), func(s, fileName string) {
			fallbackName := importedBaseName(fileName)
			if fallbackName == "" {
				fallbackName = "Postman"
			}
			g, e := importPostman(fallbackName, []byte(s))
			if e != nil {
				w.message.Set(e.Error())
				return
			}
			data, err := decodeLibrary(w.read("collections"))
			if err != nil {
				w.message.Set(err.Error())
				return
			}
			var item object
			if err = json.Unmarshal([]byte(pretty(g)), &item); err != nil {
				w.message.Set(err.Error())
				return
			}
			w.commitLibrary(append(data, item), func() { w.selectedCollectionID = g.ID; w.message.Set(tr("集合已导入")) })
		})
	})
	create := ui.Menu{TestID: "collection-menu", Placement: core.PlaceBottom, Label: tr("集合操作"), Trigger: ui.Button{Variant: ui.ButtonGhost, Icon: lucide.Plus, Label: tr("集合操作")}, Children: menu}
	filter := core.NewSignal(cx, w.search)
	nodes := []node{row(grow(desktopInput{Placeholder: tr("筛选集合"), Value: filter.Get, OnChange: func(value string) {
		w.search = value
		filter.Set(value)
		w.redrawList()
	}}), create)}
	if pending := w.pendingWrite; pending != nil && pending.key == "collections" && !pending.running {
		nodes = append(nodes, row(btn(tr("重试保存"), func() {
			if w.pendingWrite == pending && !pending.running {
				w.flushWorkspaceWrite()
				w.redrawList()
			}
		}), btn(tr("放弃未保存的更改"), func() {
			if w.pendingWrite == pending && !pending.running {
				w.data["data"].(object)["collections"] = pending.original
				w.pendingWrite = nil
				w.message.Set("")
				w.detail = nil
				w.redraw()
			}
		})))
	}
	query := strings.ToLower(strings.TrimSpace(w.search))

	byNode := map[savedNode]object{}
	children := map[savedNode][]savedNode{}
	var roots []savedNode
	for _, g := range data {
		groupID := str(g, "id")
		root := savedNode{group: groupID, kind: "root"}
		if _, exists := w.collapsed[root]; !exists {
			w.collapsed[root] = false
		}
		roots = append(roots, root)
		byNode[root] = g
		for _, kind := range []string{"folders", "requests"} {
			for _, item := range list(g[kind]) {
				n := savedNode{group: groupID, kind: kind, id: str(item, "id")}
				if kind == "folders" {
					if _, exists := w.collapsed[n]; !exists {
						w.collapsed[n] = true
					}
				}
				byNode[n] = item
			}
		}
		// Web shows root requests before folders, and folder children before requests.
		for _, parent := range append([]savedNode{root}, mapFolders(g, groupID)...) {
			kinds := []string{"folders", "requests"}
			if parent.kind == "root" {
				kinds = []string{"requests", "folders"}
			}
			for _, kind := range kinds {
				key := "folderId"
				if kind == "folders" {
					key = "parentId"
				}
				parentID := ""
				if parent.kind == "folders" {
					parentID = parent.id
				}
				for _, item := range ordered(list(g[kind]), key, parentID) {
					children[parent] = append(children[parent], savedNode{group: groupID, kind: kind, id: str(item, "id")})
				}
			}
		}
		seen := map[savedNode]bool{root: true}
		var prune func(savedNode)
		prune = func(parent savedNode) {
			items := children[parent]
			valid := items[:0]
			for _, child := range items {
				if seen[child] {
					continue
				}
				seen[child] = true
				valid = append(valid, child)
				prune(child)
			}
			children[parent] = valid
		}
		prune(root)
		if query != "" {
			var matches func(savedNode) bool
			matches = func(n savedNode) bool {
				item := byNode[n]
				if strings.Contains(strings.ToLower(str(item, "name")+" "+str(item, "url")+" "+str(item, "method")), query) {
					return true
				}
				var keep []savedNode
				for _, child := range children[n] {
					if matches(child) {
						keep = append(keep, child)
					}
				}
				children[n] = keep
				return len(keep) > 0
			}
			if !matches(root) {
				roots = roots[:len(roots)-1]
			}
		}
	}
	if w.collectionSelection == nil {
		w.collectionSelection = ui.NewSelection(w.cx, false)
	}

	activate := func(n savedNode) {
		w.collectionSelection.Set(n)
		g := lookup(data, n.group)
		switch n.kind {
		case "root":
			w.collectionEditor(g)
		case "folders":
			w.selectedCollectionID = n.group
			w.detail = func(*core.Scope) node {
				return scroll(label(str(byNode[n], "name")), row(primaryBtn(tr("新建请求"), func() { w.addCollectionRequest(data, g, n) }), btn(tr("返回"), w.closeDetail)))
			}
			w.redrawDetail()
		default:
			var d draft
			if err := json.Unmarshal([]byte(pretty(byNode[n])), &d); err != nil {
				w.message.Set(err.Error())
				return
			}
			w.openSaved(d, n.group, n.id, "", nil)
		}
	}
	nodes = append(nodes, ui.Tree{
		TestID:      "collection-tree",
		Label:       tr("请求集合树"),
		ToggleLabel: tr("展开或折叠目录"),
		Empty:       label(tr("没有请求集合")),
		Selection:   w.collectionSelection,
		Roots: func() []any {
			keys := make([]any, len(roots))
			for i, n := range roots {
				keys[i] = n
			}
			return keys
		},
		Children: func(key any) []any {
			items := children[key.(savedNode)]
			keys := make([]any, len(items))
			for i, n := range items {
				keys[i] = n
			}
			return keys
		},
		Expanded: func(key any) bool { return query != "" || !w.collapsed[key.(savedNode)] },
		OnExpand: func(key any, expanded bool) {
			w.collapsed[key.(savedNode)] = !expanded
			w.redrawList()
		},
		RowLabel: func(key any) string {
			n := key.(savedNode)
			return str(byNode[n], "name")
		},
		OnActivate: func(key any) { activate(key.(savedNode)) },
		Row: func(rowScope *core.Scope, treeItem ui.TreeItem) node {
			n := treeItem.Key().(savedNode)
			g := lookup(data, n.group)
			item := byNode[n]
			name := str(item, "name")
			title := name
			var content []node
			switch n.kind {
			case "requests":
				title = str(item, "method") + " " + name
				content = []node{mockMethodMark(str(item, "method")), mockTreeName(name, false)}
			case "folders":
				content = []node{core.Icon{SVGFunc: lucide.Folder, Style: core.Style{Width: core.Pt(16), Height: core.Pt(16), Color: core.ColorTextMuted}}, mockTreeName(name, false)}
			default:
				content = []node{core.Icon{SVGFunc: lucide.Library, Style: core.Style{Width: core.Pt(16), Height: core.Pt(16), Color: core.ColorTextMuted}}, mockTreeName(name, false)}
			}
			var actions treeActions
			if n.kind == "requests" {
				actions.add("打开请求", lucide.ExternalLink, func() { activate(n) })
				actions.add("复制请求", lucide.Copy, func() {
					if _, err := duplicateRequest(g, n.id); err != nil {
						w.message.Set(err.Error())
						return
					}
					w.commitLibrary(data, nil)
				})
			} else {
				source, _ := item["openApiSource"].(object)
				if str(source, "url") != "" {
					actions.add("同步 OpenAPI", lucide.RefreshCw, func() { w.specEditor(data, g, n.id, true) })
				}
				actions.add("新建目录", lucide.FolderPlus, func() {
					w.addCollectionFolder(data, g, n)
				})
				actions.add("新建请求", lucide.FilePlus, func() {
					w.addCollectionRequest(data, g, n)
				})
				if n.kind == "root" {
					actions.add("导出集合", lucide.Download, func() {
						var group collection
						if err := json.Unmarshal([]byte(pretty(g)), &group); err != nil {
							w.message.Set(err.Error())
							return
						}
						doc, e := group.exportPostman()
						if e != nil {
							w.message.Set(e.Error())
							return
						}
						w.exportDocument(tr("导出集合"), group.Name, pretty(doc), postmanFilename(group.Name, ".postman_collection.json"))
					})
				}
			}
			actions.add("重命名", lucide.Pencil, func() {
				w.namePrompt(tr("重命名"), name, func(next string) {
					item["name"] = next
					w.commitLibrary(data, func() {
						if n.kind == "requests" {
							for _, tab := range w.tabs {
								if tab.ref != nil && tab.ref["collectionId"] == n.group && tab.ref["requestId"] == n.id && tab.Name == name {
									tab.Name = next
								}
							}
						}
					})
				})
			})
			actions.add("删除", lucide.Trash, func() {
				w.confirmPrompt(tr("删除「")+name+tr("」及其所有内容？此操作无法撤销。"), func() { w.commitLibrary(data.without(n), nil) })
			})
			hint := core.NewSignal(rowScope, "")
			surface := core.View{TestID: "saved-" + n.group + "-" + n.id, Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, Padding: core.All(4), FlexGrow: 1, MinWidth: core.Pt(0)}, StyleFunc: func() core.Style { return treeDropStyle(hint.Get()) }, Children: append(content, core.Text{ContentFunc: hint.Get, Style: core.Style{Color: core.ColorAccent}}),
				DragPreview: label(title),
				CanDrop: func(value any) bool {
					source, ok := value.(savedNode)
					return ok && source.canDrop(g, n)
				},
				OnDragLeave: func(core.DragEvent) { hint.Set("") },
				OnDragOver: func(e core.DragEvent) {
					source, ok := e.Value.(savedNode)
					if !ok {
						return
					}
					ratio := float64(e.Position.Y) / max(float64(e.Size.Height), 1)
					side := tr("移入")
					if source.kind == "root" || n.kind == "requests" || n.kind == "folders" && source.kind == "folders" && (ratio < .25 || ratio > .75) {
						side = tr("下方")
						if ratio <= .5 {
							side = tr("上方")
						}
					}
					hint.Set(side)
				},
				OnDrop: func(e core.DragEvent) {
					hint.Set("")
					source, ok := e.Value.(savedNode)
					if !ok || e.Size.Height <= 0 {
						return
					}
					ratio := float64(e.Position.Y) / float64(e.Size.Height)
					if source.kind == "root" {
						if source.canDrop(g, n) {
							if next := insertBeside(data, source.group, n.group, ratio > .5); next != nil {
								w.commitLibrary(next, nil)
							}
						}
						return
					}
					if err := source.move(g, n, ratio); err != nil {
						w.message.Set(err.Error())
						return
					}
					inside := n.kind == "root" || n.kind == "folders" && !(source.kind == "folders" && (ratio < .25 || ratio > .75))
					if inside {
						w.collapsed[n] = false
					}
					w.commitLibrary(data, nil)
				}}
			surface.DragValue = n
			surface.OnPress = func(e core.PressEvent) {
				if e.Clicks == 2 && n.kind != "requests" && query == "" {
					w.collapsed[n] = !w.collapsed[n]
					w.redrawList()
				} else if e.Clicks == 1 {
					activate(n)
				}
			}
			target := treeContextMenu(rowScope, "saved-context-menu-"+n.group+"-"+n.id, surface, actions)
			return target
		},
		Style: core.Style{MinHeight: core.Pt(180), FlexGrow: 1, FlexBasis: core.Pt(0)},
	})
	return nodes
}

func (w *workspace) addCollectionFolder(data libraryData, g object, n savedNode) {
	w.namePrompt(tr("新建目录"), "", func(name string) {
		folders := list(g["folders"])
		folder := object{"id": uuid.NewString(), "name": name, "order": len(ordered(folders, "parentId", n.id))}
		if n.id != "" {
			folder["parentId"] = n.id
		}
		g["folders"] = records(append(folders, folder))
		w.collapsed[n] = false
		w.commitLibrary(data, func() { w.selectedCollectionID = n.group })
	})
}

func mapFolders(g object, group string) []savedNode {
	folders := list(g["folders"])
	result := make([]savedNode, 0, len(folders))
	for _, folder := range folders {
		result = append(result, savedNode{group: group, kind: "folders", id: str(folder, "id")})
	}
	return result
}

func (w *workspace) addCollectionRequest(data libraryData, g object, n savedNode) {
	w.namePrompt(tr("新建请求"), "", func(name string) {
		d := newTab().Request
		d.Name = name
		id := uuid.NewString()
		requests := list(g["requests"])
		r := savedRequest{draft: d, ID: id, FolderID: n.id, Order: len(ordered(requests, "folderId", n.id)), SavedAt: time.Now().UTC().Format(time.RFC3339Nano)}
		var obj object
		json.Unmarshal([]byte(pretty(r)), &obj)
		g["requests"] = records(append(requests, obj))
		w.collapsed[n] = false
		w.commitLibrary(data, func() { w.openSaved(d, n.group, id, "", nil) })
	})
}
