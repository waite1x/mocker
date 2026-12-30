package desktop

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
)

type collectionTreeNode struct {
	Item       namedItem
	ID         string
	Kind       string
	Name       string
	Collection string
	Folder     map[string]any
	Request    map[string]any
	Children   []collectionTreeNode
}

type collectionDrag struct {
	CollectionID string
	Kind         string
	ID           string
}

func filterSaved(nodes []collectionTreeNode, query string) []collectionTreeNode {
	if query == "" {
		return nodes
	}
	var matches []collectionTreeNode
	for _, node := range nodes {
		if !strings.Contains(strings.ToLower(node.Name+" "+text(node.Request, "url")+" "+text(node.Request, "method")), query) {
			node.Children = filterSaved(node.Children, query)
			if len(node.Children) == 0 {
				continue
			}
		}
		matches = append(matches, node)
	}
	return matches
}

func (a *app) collectionTree() {
	expanded := ui.NewSet[string]()
	query := func() string { return strings.ToLower(strings.TrimSpace(a.collectionQuery.Get())) }
	roots := func() []collectionTreeNode {
		var nodes []collectionTreeNode
		for _, c := range a.collections.Get() {
			nodes = append(nodes, collectionTreeNode{ID: "collection:" + c.ID, Kind: "collection", Name: c.Name, Collection: c.ID, Item: c, Children: buildCollectionTree(c)})
		}
		return filterSaved(nodes, query())
	}
	ui.Effect(func() {
		var expand func([]collectionTreeNode)
		expand = func(nodes []collectionTreeNode) {
			for _, n := range nodes {
				expanded.Add(n.Collection + "/" + n.ID)
				if query() != "" {
					expand(n.Children)
				}
			}
		}
		expand(roots())
	})
	keyOf := func(n collectionTreeNode) string { return n.Collection + "/" + n.ID }
	open := func(n collectionTreeNode) {
		switch n.Kind {
		case "collection":
			if a.settingsCollection.Peek() != n.Collection {
				a.openCollectionSettings(n.Item)
			}
		case "folder":
			a.collectionFolderTarget.Set(n.Collection)
		case "request":
			a.openSavedRequest(n.Collection, n.Request)
		}
	}
	var visible []collectionTreeNode
	tree := ui.Tree(func() []collectionTreeNode { visible = roots(); return visible }, keyOf, func(n collectionTreeNode) []collectionTreeNode { return n.Children }, func(n collectionTreeNode, r ui.TreeRow) {
		row := ui.Row().Style(actionRow, s.Gap(4))
		if n.Kind == "request" {
			row.Style(s.Gap(2))
		}
		menu := func(m *ui.Menu) { a.savedMenu(m, n) }
		id := text(n.Folder, "id")
		if n.Kind == "request" {
			id = text(n.Request, "id")
		}
		key := keyOf(n)
		row.OnClick(func() {
			a.collectionTreeSelection.Set(key)
			open(n)
			if n.Kind == "folder" {
				r.Toggle()
			}
		})
		if n.Kind == "collection" {
			treeDrag(r.Element(), collectionGroupDrag{ID: n.Collection}, func(src collectionGroupDrag, v float64) dropHint {
				if src.ID == n.Collection {
					return noDrop
				}
				return besideNode(v)
			}, func(src collectionGroupDrag, v float64) { a.reorderCollectionGroups(src.ID, n.Collection, v > .5) })
		} else {
			treeDrag(r.Element(), collectionDrag{CollectionID: n.Collection, Kind: n.Kind, ID: id}, func(src collectionDrag, v float64) dropHint {
				if src.CollectionID != n.Collection || src.Kind == n.Kind && src.ID == id {
					return noDrop
				}
				if n.Kind == "request" {
					if src.Kind == "request" {
						return besideNode(v)
					}
					return noDrop
				}
				if src.Kind == "folder" {
					for _, c := range a.collections.Peek() {
						if c.ID == n.Collection && collectionFolderWouldCycle(objects(c.Raw["folders"]), src.ID, id) {
							return noDrop
						}
					}
					if v < .25 || v > .75 {
						return besideNode(v)
					}
				}
				return intoNode
			}, func(src collectionDrag, v float64) { a.dropCollectionNode(src, n, v) })
		}
		row.ContextMenu(menu).Children(func() {
			treeMark(r, n.Kind, text(n.Request, "method"))
			ui.Text(n.Name).Style(itemName, s.SingleLine(true)).TooltipTruncated()
		})
	})
	tree.OnChange(func() {
		n, ok := findTreeNode(visible, a.collectionTreeSelection.Peek(), func(n collectionTreeNode) (string, []collectionTreeNode) { return keyOf(n), n.Children })
		if ok {
			open(n)
		}
	})
	tree.Expanded(expanded).Select(a.collectionTreeSelection).SelectionColor(s.Palette.SurfacePressed).RowStyle(s.Hover(s.Background(s.Palette.SurfaceHover))).Style(field, s.Grow(1), s.MinHeight(0))
}

func (a *app) savedMenu(m *ui.Menu, n collectionTreeNode) {
	cid := n.Collection
	if n.Kind == "collection" {
		c := n.Item
		if source, ok := c.Raw["openApiSource"].(map[string]any); ok {
			m.Item(a.tr("同步 OpenAPI")).OnClick(func() { a.runOpenAPI(text(source, "url"), cid) })
		}
		m.Item(a.tr("新建文件夹")).OnClick(func() { a.newCollectionFolder(cid, "") })
		m.Item(a.tr("重命名集合")).OnClick(func() {
			a.editNamedItem("collections", c)
			a.prompt(a.tr("重命名"), a.tr("保存"), a.recordName, func() { a.saveNamedItem("collections") })
		})
		m.Item(a.tr("导出集合")).OnClick(func() { a.exportCollection(c) })
		m.Item(a.tr("删除集合")).Danger().OnClick(func() { a.askDelete("collections", cid, c.Name) })
		return
	}
	id, parent := text(n.Folder, "id"), text(n.Folder, "parentId")
	if n.Kind == "folder" {
		m.Item(a.tr("新建文件夹")).OnClick(func() { a.newCollectionFolder(cid, id) })
	} else {
		id, parent = text(n.Request, "id"), text(n.Request, "folderId")
		m.Item(a.tr("复制请求")).OnClick(func() {
			items := slices.Clone(a.collections.Peek())
			for i, c := range items {
				if c.ID == cid {
					copy := maps.Clone(n.Request)
					copy["id"] = uuid.NewString()
					copy["name"] = n.Name + " " + a.tr("副本")
					items[i].Raw = maps.Clone(c.Raw)
					items[i].Raw["requests"] = append(objects(c.Raw["requests"]), copy)
					a.persistNamedItems("collections", items)
					return
				}
			}
		})
	}
	m.Item(a.tr("重命名")).OnClick(func() {
		a.beginCollectionRename(cid, n.Kind, id, n.Name)
		a.prompt(a.tr("重命名"), a.tr("保存"), a.collectionEditName, a.saveCollectionRename)
	})
	m.Item(a.tr("移动")).OnClick(func() { a.beginCollectionMove(cid, n.Kind, id, parent) })
	m.Item(a.tr("删除")).Danger().OnClick(func() {
		if n.Kind == "folder" {
			a.askDeleteCollectionFolder(cid, id, n.Name)
		} else {
			a.deleteCollectionID.Set(cid)
			a.askDelete("request", id, n.Name)
		}
	})
}

func buildCollectionTree(collection namedItem) []collectionTreeNode {
	folders := objects(collection.Raw["folders"])
	requests := objects(collection.Raw["requests"])
	var build func(string, map[string]bool) []collectionTreeNode
	build = func(parent string, visiting map[string]bool) []collectionTreeNode {
		out := make([]collectionTreeNode, 0)
		folderRows := make([]map[string]any, 0)
		for _, folder := range folders {
			id := text(folder, "id")
			if text(folder, "parentId") != parent || visiting[id] {
				continue
			}
			folderRows = append(folderRows, folder)
		}
		slices.SortStableFunc(folderRows, func(left, right map[string]any) int {
			return cmp.Compare(intValue(left["order"]), intValue(right["order"]))
		})
		for _, folder := range folderRows {
			id := text(folder, "id")
			seen := make(map[string]bool, len(visiting)+1)
			for key, value := range visiting {
				seen[key] = value
			}
			seen[id] = true
			children := build(id, seen)
			out = append(out, collectionTreeNode{ID: "folder:" + id, Kind: "folder", Name: text(folder, "name"), Collection: collection.ID, Folder: folder, Children: children})
		}
		requestRows := make([]map[string]any, 0)
		for _, request := range requests {
			if text(request, "folderId") != parent {
				continue
			}
			requestRows = append(requestRows, request)
		}
		slices.SortStableFunc(requestRows, func(left, right map[string]any) int {
			return cmp.Compare(intValue(left["order"]), intValue(right["order"]))
		})
		for _, request := range requestRows {
			name := strings.TrimSpace(text(request, "name"))
			if name == "" {
				name = "未命名请求"
			}
			out = append(out, collectionTreeNode{ID: "request:" + text(request, "id"), Kind: "request", Name: name, Collection: collection.ID, Request: request})
		}
		return out
	}
	return build("", map[string]bool{})
}

func (a *app) createCollectionFolder() {
	collectionID := a.collectionFolderTarget.Peek()
	name := strings.TrimSpace(a.collectionFolderName.Peek())
	if collectionID == "" {
		a.message.Set(a.tr("请选择请求集合"))
		return
	}
	if name == "" {
		a.message.Set(a.tr("请输入目录名称"))
		return
	}
	items := slices.Clone(a.collections.Peek())
	for i := range items {
		if items[i].ID != collectionID {
			continue
		}
		folders := objects(items[i].Raw["folders"])
		folder := map[string]any{"id": uuid.NewString(), "name": name, "order": len(folders)}
		if parent := a.collectionFolderParent.Peek(); parent != "" {
			folder["parentId"] = parent
		}
		folders = append(folders, folder)
		items[i].Raw["folders"] = folders
	}
	a.persistNamedItems("collections", items)
	a.collectionFolderName.Set("")
	a.collectionFolderParent.Set("")
}
