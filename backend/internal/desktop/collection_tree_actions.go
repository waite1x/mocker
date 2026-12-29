package desktop

import (
	"maps"
	"slices"
	"strings"
)

func (a *app) collectionNodeEditing(collectionID, kind, id string) bool {
	return a.collectionEditCollectionID.Get() == collectionID && a.collectionEditKind.Get() == kind && a.collectionEditID.Get() == id
}

func (a *app) beginCollectionRename(collectionID, kind, id, name string) {
	a.collectionEditCollectionID.Set(collectionID)
	a.collectionEditKind.Set(kind)
	a.collectionEditID.Set(id)
	a.collectionEditName.Set(name)
}

func (a *app) cancelCollectionRename() {
	a.collectionEditCollectionID.Set("")
	a.collectionEditKind.Set("")
	a.collectionEditID.Set("")
	a.collectionEditName.Set("")
}

func (a *app) saveCollectionRename() {
	collectionID, kind, id := a.collectionEditCollectionID.Peek(), a.collectionEditKind.Peek(), a.collectionEditID.Peek()
	name := strings.TrimSpace(a.collectionEditName.Peek())
	if name == "" {
		a.message.Set(a.tr("名称不能为空"))
		return
	}
	items := slices.Clone(a.collections.Peek())
	key := "folders"
	if kind == "request" {
		key = "requests"
	}
	for i := range items {
		if items[i].ID != collectionID {
			continue
		}
		items[i].Raw = maps.Clone(items[i].Raw)
		rows := objects(items[i].Raw[key])
		for j, row := range rows {
			if text(row, "id") == id {
				rows[j] = maps.Clone(row)
				rows[j]["name"] = name
			}
		}
		items[i].Raw[key] = rows
	}
	if kind == "request" {
		for _, tab := range a.tabs.Peek() {
			if tab.CollectionID.Peek() == collectionID && tab.SavedID == id {
				tab.Name.Set(name)
			}
		}
		a.saveOpenTabsFor(a.server, a.selected.Peek())
	}
	a.cancelCollectionRename()
	a.persistNamedItems("collections", items)
}

func (a *app) collectionFolderLabel(collectionID, folderID string) string {
	if folderID == "" {
		return "根目录"
	}
	for _, collection := range a.collections.Get() {
		if collection.ID != collectionID {
			continue
		}
		for _, folder := range objects(collection.Raw["folders"]) {
			if text(folder, "id") == folderID {
				return text(folder, "name")
			}
		}
	}
	return "选择目录"
}

func (a *app) beginCollectionMove(collectionID, kind, id, parent string) {
	a.collectionMoveCollection.Set(collectionID)
	a.collectionMoveKind.Set(kind)
	a.collectionMoveID.Set(id)
	a.collectionMoveParent.Set(parent)
}

func (a *app) cancelCollectionMove() {
	a.collectionMoveCollection.Set("")
	a.collectionMoveKind.Set("")
	a.collectionMoveID.Set("")
	a.collectionMoveParent.Set("")
}

func (a *app) moveCollectionNode() {
	collectionID, kind, id := a.collectionMoveCollection.Peek(), a.collectionMoveKind.Peek(), a.collectionMoveID.Peek()
	parent := a.collectionMoveParent.Peek()
	items := slices.Clone(a.collections.Peek())
	key := "folders"
	if kind == "request" {
		key = "requests"
	}
	for i := range items {
		if items[i].ID != collectionID {
			continue
		}
		items[i].Raw = maps.Clone(items[i].Raw)
		if kind == "folder" && collectionFolderWouldCycle(objects(items[i].Raw["folders"]), id, parent) {
			a.message.Set(a.tr("不能将目录移动到自身或其子目录"))
			return
		}
		rows := objects(items[i].Raw[key])
		for j, row := range rows {
			if text(row, "id") != id {
				continue
			}
			rows[j] = maps.Clone(row)
			if kind == "folder" && parent == "" {
				delete(rows[j], "parentId")
			} else if kind == "request" && parent == "" {
				delete(rows[j], "folderId")
			} else if kind == "folder" {
				rows[j]["parentId"] = parent
			} else {
				rows[j]["folderId"] = parent
			}
		}
		items[i].Raw[key] = rows
	}
	a.cancelCollectionMove()
	a.persistNamedItems("collections", items)
}

func (a *app) reorderCollectionNode(collectionID, kind, id string, direction int) {
	items := slices.Clone(a.collections.Peek())
	key, parentKey := "folders", "parentId"
	if kind == "request" {
		key, parentKey = "requests", "folderId"
	}
	for i := range items {
		if items[i].ID != collectionID {
			continue
		}
		items[i].Raw = maps.Clone(items[i].Raw)
		rows := objects(items[i].Raw[key])
		parent := ""
		for _, row := range rows {
			if text(row, "id") == id {
				parent = text(row, parentKey)
				break
			}
		}
		var siblings []map[string]any
		for _, row := range rows {
			if text(row, parentKey) == parent {
				siblings = append(siblings, row)
			}
		}
		position := -1
		for j, row := range siblings {
			if text(row, "id") == id {
				position = j
			}
		}
		target := position + direction
		if position < 0 || target < 0 || target >= len(siblings) {
			return
		}
		siblings[position], siblings[target] = siblings[target], siblings[position]
		order := make(map[string]int, len(siblings))
		for j, row := range siblings {
			order[text(row, "id")] = j
		}
		for j, row := range rows {
			if next, ok := order[text(row, "id")]; ok {
				rows[j] = maps.Clone(row)
				rows[j]["order"] = next
			}
		}
		items[i].Raw[key] = rows
	}
	a.persistNamedItems("collections", items)
}

func collectionFolderWouldCycle(folders []map[string]any, movingID, parentID string) bool {
	parents := make(map[string]string, len(folders))
	for _, folder := range folders {
		parents[text(folder, "id")] = text(folder, "parentId")
	}
	seen := map[string]bool{}
	for current := parentID; current != ""; current = parents[current] {
		if current == movingID || seen[current] {
			return true
		}
		seen[current] = true
	}
	return false
}

func (a *app) askDeleteCollectionFolder(collectionID, folderID, name string) {
	a.deleteID.Set(folderID)
	a.deleteName.Set(name)
	a.deleteKind.Set("集合目录")
	a.deleteCollectionID.Set(collectionID)
	a.deleteOpen.Set(true)
}

func (a *app) deleteCollectionFolder(collectionID, folderID string) {
	items := slices.Clone(a.collections.Peek())
	for i := range items {
		if items[i].ID != collectionID {
			continue
		}
		folders, requests := objects(items[i].Raw["folders"]), objects(items[i].Raw["requests"])
		removed := map[string]bool{folderID: true}
		changed := true
		for changed {
			changed = false
			for _, folder := range folders {
				if !removed[text(folder, "id")] && removed[text(folder, "parentId")] {
					removed[text(folder, "id")] = true
					changed = true
				}
			}
		}
		keptFolders := make([]map[string]any, 0, len(folders))
		for _, folder := range folders {
			if !removed[text(folder, "id")] {
				keptFolders = append(keptFolders, folder)
			}
		}
		keptRequests := make([]map[string]any, 0, len(requests))
		for _, request := range requests {
			if !removed[text(request, "folderId")] {
				keptRequests = append(keptRequests, request)
			}
		}
		items[i].Raw["folders"], items[i].Raw["requests"] = keptFolders, keptRequests
	}
	a.persistNamedItems("collections", items)
}

func (a *app) collectionDeleteConfirmed() {
	a.deleteCollectionFolder(a.deleteCollectionID.Peek(), a.deleteID.Peek())
}
