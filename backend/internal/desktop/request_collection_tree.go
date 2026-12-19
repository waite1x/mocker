package desktop

import (
	"fmt"
	"slices"
	"strings"

	layout "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
	"github.com/waite1x/mocker/internal/mockapi"
)

type requestCollectionNode struct {
	key, label string
	kind       string
	groupID    string
	folderID   string
	requestID  string
}

func requestCollectionTree(store *mockapi.Store, selected *ui.Signal[string], onSelect func(string)) {
	var groups []collection
	if err := store.ReadWorkspace("collections", &groups); err != nil {
		ui.Text(err.Error())
		return
	}
	children := map[string][]requestCollectionNode{}
	expanded := []string{}
	for _, group := range groups {
		group.sortTree()
		root := "collection:" + group.ID
		children[""] = append(children[""], requestCollectionNode{key: root, label: group.Name, kind: "collection", groupID: group.ID})
		expanded = append(expanded, root)
		folderByID := map[string]requestFolder{}
		for _, folder := range group.Folders {
			folderByID[folder.ID] = folder
		}
		for _, folder := range group.Folders {
			parent := root
			if folder.ParentID != "" {
				parent = "folder:" + folder.ParentID
			}
			key := "folder:" + folder.ID
			children[parent] = append(children[parent], requestCollectionNode{key: key, label: folder.Name, kind: "folder", groupID: group.ID, folderID: folder.ID})
			expanded = append(expanded, key)
		}
		for _, item := range group.Requests {
			parent := root
			if item.FolderID != "" {
				if _, ok := folderByID[item.FolderID]; ok {
					parent = "folder:" + item.FolderID
				}
			}
			key := "request:" + group.ID + ":" + item.ID
			label := strings.TrimSpace(item.Method + "  " + item.Name)
			if item.Name == "" {
				label = item.Method + "  " + item.URL
			}
			children[parent] = append(children[parent], requestCollectionNode{key: key, label: label, kind: "request", groupID: group.ID, folderID: item.FolderID, requestID: item.ID})
		}
	}
	roots := children[""]
	if len(roots) == 0 {
		ui.Text(tr("暂无集合")).Style(layout.Padding(10), layout.TextColor(layout.Palette.TextMuted))
		return
	}
	ui.Tree(roots, func(n requestCollectionNode) string { return n.key }, func(n requestCollectionNode) []requestCollectionNode { return children[n.key] }, func(n requestCollectionNode, _ ui.TreeRow) {
		if n.kind == "collection" || n.kind == "folder" {
			ui.Icon(folderIcon).Style(layout.Width(16), layout.Height(16))
		}
		ui.Text(n.label).Style(layout.SingleLine(true))
	}).Select(selected).Expanded(ui.NewSet(expanded...)).RowHeight(30).RowLabel(func(n requestCollectionNode) string { return n.label }).Label(tr("集合")).Style(layout.Grow(1), layout.Width(layout.Fill))
	ui.DynamicOn(selected.Get, func(key string) {
		if key != "" {
			onSelect(key)
		}
	})
}

func requestTreeIsRequest(key string) bool { return strings.HasPrefix(key, "request:") }

func requestTreeCanManage(key string) bool {
	return strings.HasPrefix(key, "collection:") || strings.HasPrefix(key, "folder:")
}

func requestTreeCollectionKey(store *mockapi.Store, key string) string {
	if strings.HasPrefix(key, "collection:") {
		return key
	}
	group, folderID, ok := requestTreeCollection(store, key)
	if !ok {
		return ""
	}
	if folderID != "" {
		return "folder:" + folderID
	}
	return "collection:" + group.ID
}

func requestTreeCollection(store *mockapi.Store, key string) (collection, string, bool) {
	var groups []collection
	if store.ReadWorkspace("collections", &groups) != nil {
		return collection{}, "", false
	}
	for _, group := range groups {
		if key == "collection:"+group.ID {
			return group, "", true
		}
		if strings.HasPrefix(key, "folder:") {
			id := strings.TrimPrefix(key, "folder:")
			for _, folder := range group.Folders {
				if folder.ID == id {
					return group, id, true
				}
			}
		}
		prefix := "request:" + group.ID + ":"
		if strings.HasPrefix(key, prefix) {
			id := strings.TrimPrefix(key, prefix)
			for _, item := range group.Requests {
				if item.ID == id {
					return group, item.FolderID, true
				}
			}
		}
	}
	return collection{}, "", false
}

func requestTreeName(store *mockapi.Store, key string) string {
	group, folderID, ok := requestTreeCollection(store, key)
	if !ok {
		return ""
	}
	if key == "collection:"+group.ID {
		return group.Name
	}
	if strings.HasPrefix(key, "folder:") {
		for _, folder := range group.Folders {
			if folder.ID == folderID {
				return folder.Name
			}
		}
	}
	return ""
}

func requestTreeSaved(store *mockapi.Store, key string) (collection, savedRequest, bool) {
	var groups []collection
	if store.ReadWorkspace("collections", &groups) != nil {
		return collection{}, savedRequest{}, false
	}
	for _, group := range groups {
		prefix := "request:" + group.ID + ":"
		if !strings.HasPrefix(key, prefix) {
			continue
		}
		id := strings.TrimPrefix(key, prefix)
		for _, item := range group.Requests {
			if item.ID == id {
				return group, item, true
			}
		}
	}
	return collection{}, savedRequest{}, false
}

func appendRequestCollection(store *mockapi.Store, added collection) []collection {
	var groups []collection
	_ = store.ReadWorkspace("collections", &groups)
	return append(groups, added)
}

func saveRequestCollections(store *mockapi.Store, next []collection) error {
	version, err := store.LoadWorkspace("collections", new([]collection))
	if err != nil {
		return err
	}
	return store.CommitWorkspace(mockapi.WorkspaceEdit{Before: version, After: next})
}

func saveCurrentRequestToCollection(store *mockapi.Store, selected string, tab *requestTab) (string, string, error) {
	group, folderID, ok := requestTreeCollection(store, selected)
	if !ok {
		return "", "", fmt.Errorf("%s", tr("请先选择集合或文件夹"))
	}
	if strings.TrimSpace(tab.Request.Name) == "" {
		return "", "", fmt.Errorf("%s", tr("请输入请求名称"))
	}
	var groups []collection
	version, err := store.LoadWorkspace("collections", &groups)
	if err != nil {
		return "", "", err
	}
	requestID := uuid.NewString()
	for i := range groups {
		if groups[i].ID != group.ID {
			continue
		}
		if tab.SavedRef["collectionId"] == group.ID {
			for j, saved := range groups[i].Requests {
				if saved.ID == tab.SavedRef["requestId"] {
					groups[i].Requests[j] = savedRequest{draft: tab.Request, ID: saved.ID, Identity: saved.Identity, FolderID: saved.FolderID, Order: saved.Order}
					requestID = saved.ID
					break
				}
			}
		}
		if requestID != "" && requestID == tab.SavedRef["requestId"] {
			break
		}
		groups[i].Requests = append(groups[i].Requests, savedRequest{draft: tab.Request, ID: requestID, FolderID: folderID, Order: len(groups[i].Requests)})
	}
	if err := store.CommitWorkspace(mockapi.WorkspaceEdit{Before: version, After: groups}); err != nil {
		return "", "", err
	}
	return group.ID, requestID, nil
}

func applyRequestCollectionAction(store *mockapi.Store, action, selected, name string, tab *requestTab, save func(), message *ui.Signal[string], choose func(string)) {
	name = strings.TrimSpace(name)
	var groups []collection
	version, err := store.LoadWorkspace("collections", &groups)
	if err != nil {
		message.Set(err.Error())
		return
	}
	var selectedGroup collection
	var selectedFolder string
	if selected != "" {
		selectedGroup, selectedFolder, _ = requestTreeCollection(store, selected)
	}
	nextSelected := selected
	switch action {
	case "create-collection", "create-openapi-collection":
		if name == "" {
			message.Set(tr("请输入集合名称"))
			return
		}
		added := collection{ID: uuid.NewString(), Name: name, Requests: []savedRequest{}}
		groups = append(groups, added)
		nextSelected = "collection:" + added.ID
	case "rename-node":
		if name == "" {
			message.Set(tr("请输入名称"))
			return
		}
		updated := false
		for i := range groups {
			if groups[i].ID != selectedGroup.ID {
				continue
			}
			if selected == "collection:"+selectedGroup.ID {
				groups[i].Name, updated = name, true
			}
			if strings.HasPrefix(selected, "folder:") {
				for j := range groups[i].Folders {
					if groups[i].Folders[j].ID == selectedFolder {
						groups[i].Folders[j].Name, updated = name, true
					}
				}
			}
		}
		if !updated {
			message.Set(tr("请选择集合或文件夹"))
			return
		}
	case "create-folder":
		if name == "" {
			message.Set(tr("请输入文件夹名称"))
			return
		}
		if selectedGroup.ID == "" {
			message.Set(tr("请先选择集合"))
			return
		}
		for i := range groups {
			if groups[i].ID == selectedGroup.ID {
				parent := ""
				if strings.HasPrefix(selected, "folder:") {
					parent = selectedFolder
				}
				folder := requestFolder{ID: uuid.NewString(), Name: name, ParentID: parent, Order: len(groups[i].Folders)}
				groups[i].Folders = append(groups[i].Folders, folder)
				nextSelected = "folder:" + folder.ID
			}
		}
	case "delete-node":
		if selectedGroup.ID == "" {
			message.Set(tr("请选择集合或文件夹"))
			return
		}
		for i := range groups {
			if groups[i].ID != selectedGroup.ID {
				continue
			}
			if selected == "collection:"+selectedGroup.ID {
				groups = slices.Delete(groups, i, i+1)
				if tab.SavedRef["collectionId"] == selectedGroup.ID {
					tab.SavedRef = nil
					save()
				}
				nextSelected = ""
				break
			}
			if strings.HasPrefix(selected, "folder:") {
				removed := map[string]bool{selectedFolder: true}
				for changed := true; changed; {
					changed = false
					for _, folder := range groups[i].Folders {
						if removed[folder.ParentID] && !removed[folder.ID] {
							removed[folder.ID], changed = true, true
						}
					}
				}
				if tab.SavedRef["collectionId"] == selectedGroup.ID && requestTreeFolderRemoved(selectedGroup, selectedFolder, tab.SavedRef["requestId"]) {
					tab.SavedRef = nil
					save()
				}
				groups[i].Folders = slices.DeleteFunc(groups[i].Folders, func(folder requestFolder) bool { return removed[folder.ID] })
				groups[i].Requests = slices.DeleteFunc(groups[i].Requests, func(item savedRequest) bool { return removed[item.FolderID] })
				nextSelected = "collection:" + selectedGroup.ID
			}
		}
	default:
		return
	}
	if err := store.CommitWorkspace(mockapi.WorkspaceEdit{Before: version, After: groups}); err != nil {
		message.Set(err.Error())
		return
	}
	message.Set(tr("集合已更新"))
	choose(nextSelected)
}

func requestTreeFolderRemoved(group collection, folderID, requestID string) bool {
	folderSet := map[string]bool{folderID: true}
	for changed := true; changed; {
		changed = false
		for _, folder := range group.Folders {
			if folderSet[folder.ParentID] && !folderSet[folder.ID] {
				folderSet[folder.ID], changed = true, true
			}
		}
	}
	for _, item := range group.Requests {
		if item.ID == requestID && folderSet[item.FolderID] {
			return true
		}
	}
	return false
}

func requestCollectionDetail(store *mockapi.Store, key string, openAPI *ui.Signal[bool], message *ui.Signal[string], syncTabs applySync, refresh func(collection)) {
	group, folderID, ok := requestTreeCollection(store, key)
	if !ok {
		ui.Text(tr("请选择集合或文件夹"))
		return
	}
	label := group.Name
	if folderID != "" {
		label = group.paths()[folderID]
	}
	ui.Text(label).Style(layout.FontSize(18))
	if folderID == "" {
		ui.Text(fmt.Sprintf(tr("%d 个请求 · %d 个文件夹"), len(group.Requests), len(group.Folders))).Style(layout.TextColor(layout.Palette.TextMuted))
	} else {
		count := 0
		for _, item := range group.Requests {
			if item.FolderID == folderID {
				count++
			}
		}
		ui.Text(fmt.Sprintf(tr("%d 个请求"), count)).Style(layout.TextColor(layout.Palette.TextMuted))
	}
	openAPIControlsExpanded(group, folderID, message, openAPI, func(next collection) {
		var list []collection
		version, err := store.LoadWorkspace("collections", &list)
		if err != nil {
			message.Set(err.Error())
			return
		}
		for i := range list {
			if list[i].ID == group.ID {
				after := replaceRequestCollection(list, next)
				if err := syncTabs(mockapi.WorkspaceEdit{Before: version, After: after}, group, next); err != nil {
					message.Set(err.Error())
					return
				}
				refresh(next)
				return
			}
		}
		message.Set(tr("集合不存在"))
	})
}

func replaceRequestCollection(groups []collection, replacement collection) []collection {
	for i := range groups {
		if groups[i].ID == replacement.ID {
			groups[i] = replacement
			break
		}
	}
	return groups
}
