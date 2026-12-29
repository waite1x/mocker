package desktop

import (
	"cmp"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
)

type collectionTreeNode struct {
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

func (a *app) collectionTree(collection namedItem) {
	ui.Tree(func() []collectionTreeNode { return buildCollectionTree(collection) }, func(node collectionTreeNode) string { return node.ID }, func(node collectionTreeNode) []collectionTreeNode {
		return node.Children
	}, func(node collectionTreeNode, _ ui.TreeRow) {
		drag := collectionDrag{CollectionID: node.Collection, Kind: node.Kind, ID: text(node.Folder, "id")}
		if node.Kind == "request" {
			drag.ID = text(node.Request, "id")
		}
		row := ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Padding(4, 8), s.Align(s.Center)))
		row.OnDrop(func(source collectionDrag, at ui.Point) {
			bounds := row.Bounds()
			if bounds.H <= 0 || source.CollectionID != node.Collection {
				return
			}
			ratio := float64(at.Y-bounds.Y) / float64(bounds.H)
			a.dropCollectionNode(source, node, ratio)
		})
		row.Children(func() {
			ui.Text("⠿").Style(s.TextColor(s.Palette.TextMuted)).Drag(drag)
			if node.Kind == "folder" {
				ui.Text(a.tr("目录")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Width(72))
				ui.Show(func() bool { return !a.collectionNodeEditing(node.Collection, "folder", text(node.Folder, "id")) }, func() {
					ui.Text(node.Name).Style(s.Grow(1))
					ui.Button(a.tr("重命名")).OnClick(func() { a.beginCollectionRename(node.Collection, "folder", text(node.Folder, "id"), node.Name) })
				})
				ui.Show(func() bool { return a.collectionNodeEditing(node.Collection, "folder", text(node.Folder, "id")) }, func() {
					ui.TextInput(a.collectionEditName).Style(s.Width(200))
					ui.Button(a.tr("保存")).OnClick(a.saveCollectionRename)
					ui.Button(a.tr("取消")).OnClick(a.cancelCollectionRename)
				})
				ui.Button(a.tr("新建子目录")).OnClick(func() {
					a.collectionFolderTarget.Set(node.Collection)
					a.collectionFolderParent.Set(text(node.Folder, "id"))
				})
				ui.Button(a.tr("移动")).OnClick(func() {
					a.beginCollectionMove(node.Collection, "folder", text(node.Folder, "id"), text(node.Folder, "parentId"))
				})
				ui.Button(a.tr("↑")).OnClick(func() { a.reorderCollectionNode(node.Collection, "folder", text(node.Folder, "id"), -1) })
				ui.Button(a.tr("↓")).OnClick(func() { a.reorderCollectionNode(node.Collection, "folder", text(node.Folder, "id"), 1) })
				ui.Button(a.tr("删除目录")).OnClick(func() { a.askDeleteCollectionFolder(node.Collection, text(node.Folder, "id"), node.Name) })
				return
			}
			ui.Text(text(node.Request, "method")).Style(s.Font("monospace"), s.Width(72))
			ui.Show(func() bool { return !a.collectionNodeEditing(node.Collection, "request", text(node.Request, "id")) }, func() {
				ui.Text(node.Name).Style(s.Grow(1), s.MinWidth(0))
				ui.Button(a.tr("重命名")).OnClick(func() { a.beginCollectionRename(node.Collection, "request", text(node.Request, "id"), node.Name) })
			})
			ui.Show(func() bool { return a.collectionNodeEditing(node.Collection, "request", text(node.Request, "id")) }, func() {
				ui.TextInput(a.collectionEditName).Style(s.Width(200))
				ui.Button(a.tr("保存")).OnClick(a.saveCollectionRename)
				ui.Button(a.tr("取消")).OnClick(a.cancelCollectionRename)
			})
			ui.Text(text(node.Request, "url")).Style(s.TextColor(s.Palette.TextMuted), s.Grow(2), s.MinWidth(0))
			ui.Button(a.tr("打开")).OnClick(func() { a.openSavedRequest(node.Collection, node.Request) })
			ui.Button(a.tr("移动")).OnClick(func() {
				a.beginCollectionMove(node.Collection, "request", text(node.Request, "id"), text(node.Request, "folderId"))
			})
			ui.Button(a.tr("↑")).OnClick(func() { a.reorderCollectionNode(node.Collection, "request", text(node.Request, "id"), -1) })
			ui.Button(a.tr("↓")).OnClick(func() { a.reorderCollectionNode(node.Collection, "request", text(node.Request, "id"), 1) })
			ui.Button(a.tr("删除")).OnClick(func() { a.deleteSavedRequest(node.Collection, text(node.Request, "id")) })
		})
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
