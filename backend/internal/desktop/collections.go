package desktop

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"
	"time"

	layout "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
	"github.com/waite1x/mocker/internal/mockapi"
)

type savedRequest struct {
	draft
	Identity string `json:"openApiIdentity,omitempty"`
	ID       string `json:"id"`
	FolderID string `json:"folderId,omitempty"`
	Order    int    `json:"order"`
	SavedAt  string `json:"savedAt"`
}

type requestFolder struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	ParentID string          `json:"parentId,omitempty"`
	Order    int             `json:"order"`
	Source   json.RawMessage `json:"openApiSource,omitempty"`
}

type collection struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	Folders  []requestFolder `json:"folders,omitempty"`
	Requests []savedRequest  `json:"requests"`
	Source   json.RawMessage `json:"openApiSource,omitempty"`
}

func (group collection) paths() map[string]string {
	paths := map[string]string{"": tr("根目录")}
	parents := map[string]requestFolder{}
	for _, folder := range group.Folders {
		parents[folder.ID] = folder
	}
	for _, folder := range group.Folders {
		parts := []string{folder.Name}
		for id := folder.ParentID; id != "" && len(parts) <= len(parents); {
			parent, ok := parents[id]
			if !ok {
				break
			}
			parts = append(parts, parent.Name)
			id = parent.ParentID
		}
		slices.Reverse(parts)
		paths[folder.ID] = strings.Join(parts, " / ")
	}
	return paths
}

// Web orders folders and requests separately within each parent.
func sortChildren[T any](items []T, location func(*T) (string, *int)) {
	slices.SortStableFunc(items, func(a, b T) int {
		ap, ao := location(&a)
		bp, bo := location(&b)
		return cmp.Or(cmp.Compare(ap, bp), cmp.Compare(*ao, *bo))
	})
	last, order := "", 0
	for i := range items {
		parent, rank := location(&items[i])
		if last != parent {
			last, order = parent, 0
		}
		*rank = order
		order++
	}
}

func (group *collection) sortTree() {
	sortChildren(group.Folders, func(f *requestFolder) (string, *int) { return f.ParentID, &f.Order })
	sortChildren(group.Requests, func(r *savedRequest) (string, *int) { return r.FolderID, &r.Order })
}

func (group collection) validParents(id string) []string {
	parents := map[string]string{}
	for _, f := range group.Folders {
		parents[f.ID] = f.ParentID
	}
	options := []string{""}
	for _, f := range group.Folders {
		current := f.ID
		for depth := 0; current != "" && current != id && depth < len(parents); depth++ {
			current = parents[current]
		}
		if current == "" {
			options = append(options, f.ID)
		}
	}
	return options
}

func orderButtons(pos, count int, sibling func(int) bool, swap func(int)) {
	if pos > 0 && sibling(pos-1) {
		ui.Button(tr("上移")).OnClick(func() { swap(pos - 1) })
	}
	if pos+1 < count && sibling(pos+1) {
		ui.Button(tr("下移")).OnClick(func() { swap(pos + 1) })
	}
}

type applySync func(mockapi.WorkspaceEdit, collection, collection) error

func collections(store *mockapi.Store, tab *requestTab, save func(), open func(string, savedRequest), message *ui.Signal[string], syncTabs applySync) {
	selected := tab.SavedRef["collectionId"]
	destination := ""
	revision := ui.NewSignal(0)
	refresh := func() { revision.Update(func(n int) int { return n + 1 }) }
	ui.DynamicOn(revision.Get, func(int) {
		list := []collection{}
		version, err := store.LoadWorkspace("collections", &list)
		if err != nil {
			ui.Text(err.Error())
			return
		}
		index := 0
		ids := []string{}
		names := map[string]string{}
		for pos, item := range list {
			if item.ID == selected {
				index = pos
			}
			ids = append(ids, item.ID)
			names[item.ID] = item.Name
		}
		persist := func(next []collection) bool {
			if err := store.CommitWorkspace(mockapi.WorkspaceEdit{Before: version, After: next}); err != nil {
				message.Set(err.Error())
				refresh()
				return false
			}
			message.Set(tr("集合已保存"))
			refresh()
			return true
		}
		title := ui.NewSignal("")
		row(func() {
			ui.TextInput(title).Placeholder(tr("集合或目录名称")).Style(layout.Width(175))
			ui.Button(tr("新建集合")).OnClick(func() {
				name := strings.TrimSpace(title.Get())
				if name == "" {
					message.Set(tr("请输入集合名称"))
					return
				}
				selected = uuid.NewString()
				destination = ""
				persist(append(list, collection{ID: selected, Name: name, Requests: []savedRequest{}}))
			})
			ui.Button(tr("导入 Postman")).OnClick(func() {
				openFile(message, 64<<20, func(filename string, raw []byte) error {
					imported, err := importPostman(filename, raw)
					if err != nil {
						return err
					}
					selected, destination = imported.ID, ""
					persist(append(list, imported))
					return nil
				})
			})
		})
		if len(list) == 0 {
			return
		}
		group := &list[index]
		group.sortTree()
		selected = group.ID
		choice := ui.NewSignal(selected)
		row(func() {
			ui.SelectNamed(choice, ids, func(id string) string { return names[id] }).OnChange(func() { selected = choice.Peek(); destination = ""; refresh() })
			ui.Button(tr("导出 Postman")).OnClick(func() {
				doc, err := group.exportPostman()
				if err != nil {
					message.Set(err.Error())
					return
				}
				saveJSON(message, "requests.postman_collection.json", doc)
			})
			ui.Button(tr("重命名集合")).OnClick(func() {
				name := strings.TrimSpace(title.Get())
				if name == "" {
					message.Set(tr("请输入集合名称"))
					return
				}
				group.Name = name
				persist(list)
			})
			confirm(tr("删除集合"), func() {
				if tab.SavedRef["collectionId"] == group.ID {
					tab.SavedRef = nil
					save()
				}
				selected = ""
				destination = ""
				persist(slices.Delete(list, index, index+1))
			})
		})
		paths := group.paths()
		folders := []string{""}
		for _, folder := range group.Folders {
			folders = append(folders, folder.ID)
		}
		if _, ok := paths[destination]; !ok {
			destination = ""
		}
		folder := ui.NewSignal(destination)
		row(func() {
			ui.SelectNamed(folder, folders, func(id string) string { return paths[id] }).OnChange(func() { destination = folder.Peek(); refresh() })
			ui.Button(tr("新建子目录")).OnClick(func() {
				name := strings.TrimSpace(title.Get())
				if name == "" {
					message.Set(tr("请输入目录名称"))
					return
				}
				item := requestFolder{ID: uuid.NewString(), Name: name, ParentID: destination, Order: len(group.Folders)}
				group.Folders = append(group.Folders, item)
				destination = item.ID
				persist(list)
			})
			if destination != "" {
				ui.Button(tr("重命名目录")).OnClick(func() {
					name := strings.TrimSpace(title.Get())
					if name == "" {
						message.Set(tr("请输入目录名称"))
						return
					}
					for pos, item := range group.Folders {
						if item.ID == destination {
							group.Folders[pos].Name = name
						}
					}
					persist(list)
				})
			}
		})
		for i, f := range group.Folders {
			if f.ID != destination {
				continue
			}
			row(func() {
				fs := group.Folders
				orderButtons(i, len(fs), func(j int) bool { return fs[j].ParentID == f.ParentID }, func(j int) {
					fs[i].Order, fs[j].Order = fs[j].Order, fs[i].Order
					persist(list)
				})
				parent := ui.NewSignal(f.ParentID)
				ui.SelectNamed(parent, group.validParents(f.ID), func(id string) string { return paths[id] })
				ui.Button(tr("更改父目录")).OnClick(func() {
					if parent.Peek() != f.ParentID {
						fs[i].ParentID, fs[i].Order = parent.Peek(), len(fs)
						persist(list)
					}
				})
			})
		}
		openAPIControls(*group, destination, message, func(next collection) {
			updated := slices.Clone(list)
			updated[index] = next
			if err := syncTabs(mockapi.WorkspaceEdit{Before: version, After: updated}, *group, next); err != nil {
				message.Set(err.Error())
				refresh()
				return
			}
			message.Set(tr("集合已保存"))
		})
		storeRequest := func(copyRequest bool) {
			if strings.TrimSpace(tab.Request.Name) == "" {
				message.Set(tr("请输入请求名称"))
				return
			}
			item := savedRequest{draft: tab.Request, ID: uuid.NewString(), FolderID: destination, Order: len(group.Requests), SavedAt: time.Now().UTC().Format(time.RFC3339Nano)}
			replace := -1
			if !copyRequest && tab.SavedRef["collectionId"] == group.ID {
				for pos, saved := range group.Requests {
					if saved.ID == tab.SavedRef["requestId"] {
						replace = pos
						item.ID = saved.ID
						item.Identity = saved.Identity
						item.Order = saved.Order
						item.FolderID = saved.FolderID
						break
					}
				}
			}
			if replace < 0 {
				group.Requests = append(group.Requests, item)
			} else {
				group.Requests[replace] = item
			}
			if persist(list) {
				tab.SavedRef = map[string]string{"collectionId": group.ID, "requestId": item.ID}
				tab.SourceHistoryID = ""
				save()
			}
		}
		filter := ui.NewSignal("")
		row(func() {
			ui.PrimaryButton(tr("保存当前请求")).OnClick(func() { storeRequest(false) })
			ui.Button(tr("另存到所选目录")).OnClick(func() { storeRequest(true) })
			ui.TextInput(filter).Placeholder(tr("搜索名称或 URL")).Style(layout.Width(180))
		})
		ui.Dynamic(func() {
			needle := strings.ToLower(filter.Get())
			for pos, item := range group.Requests {
				if !strings.Contains(strings.ToLower(item.Name+" "+item.URL), needle) {
					continue
				}
				row(func() {
					ui.Text(paths[item.FolderID])
					ui.Button(item.Method + "  " + item.Name).OnClick(func() { open(group.ID, item) })
					rs := group.Requests
					orderButtons(pos, len(rs), func(j int) bool { return rs[j].FolderID == item.FolderID }, func(j int) {
						rs[pos].Order, rs[j].Order = rs[j].Order, rs[pos].Order
						persist(list)
					})
					if item.FolderID != destination {
						ui.Button(tr("移入所选目录")).OnClick(func() {
							rs[pos].FolderID, rs[pos].Order = destination, len(rs)
							persist(list)
						})
					}
					confirm(tr("删除请求"), func() {
						group.Requests = slices.Delete(group.Requests, pos, pos+1)
						if tab.SavedRef["requestId"] == item.ID {
							tab.SavedRef = nil
							save()
						}
						persist(list)
					})
				})
			}
		})
	})
}
