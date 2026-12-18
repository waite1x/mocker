package desktop

import (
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
	paths := map[string]string{"": "根目录"}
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

func collections(store *mockapi.Store, tab *requestTab, save func(), open func(string, savedRequest), message *ui.Signal[string]) {
	selected := tab.SavedRef["collectionId"]
	destination := ""
	revision := ui.NewSignal(0)
	refresh := func() { revision.Update(func(n int) int { return n + 1 }) }
	ui.DynamicOn(revision.Get, func(int) {
		list := []collection{}
		if err := store.ReadWorkspace("collections", &list); err != nil {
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
			if err := store.WriteWorkspace("collections", next); err != nil {
				message.Set(err.Error())
				refresh()
				return false
			}
			message.Set("集合已保存")
			refresh()
			return true
		}
		title := ui.NewSignal("")
		row(func() {
			ui.TextInput(title).Placeholder("集合或目录名称").Style(layout.Width(175))
			ui.Button("新建集合").OnClick(func() {
				name := strings.TrimSpace(title.Get())
				if name == "" {
					message.Set("请输入集合名称")
					return
				}
				selected = uuid.NewString()
				destination = ""
				persist(append(list, collection{ID: selected, Name: name, Requests: []savedRequest{}}))
			})
			ui.Button("导入 Postman").OnClick(func() {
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
		selected = group.ID
		choice := ui.NewSignal(selected)
		row(func() {
			ui.SelectNamed(choice, ids, func(id string) string { return names[id] }).OnChange(func() { selected = choice.Peek(); destination = ""; refresh() })
			ui.Button("导出 Postman").OnClick(func() {
				doc, err := group.exportPostman()
				if err != nil {
					message.Set(err.Error())
					return
				}
				saveJSON(message, "requests.postman_collection.json", doc)
			})
			ui.Button("重命名集合").OnClick(func() {
				name := strings.TrimSpace(title.Get())
				if name == "" {
					message.Set("请输入集合名称")
					return
				}
				group.Name = name
				persist(list)
			})
			confirm("删除集合", func() {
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
			ui.Button("新建子目录").OnClick(func() {
				name := strings.TrimSpace(title.Get())
				if name == "" {
					message.Set("请输入目录名称")
					return
				}
				item := requestFolder{ID: uuid.NewString(), Name: name, ParentID: destination, Order: len(group.Folders)}
				group.Folders = append(group.Folders, item)
				destination = item.ID
				persist(list)
			})
			if destination != "" {
				ui.Button("重命名目录").OnClick(func() {
					name := strings.TrimSpace(title.Get())
					if name == "" {
						message.Set("请输入目录名称")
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
		openAPIControls(*group, destination, message, func(next collection) {
			list[index] = next
			persist(list)
		})
		storeRequest := func(copyRequest bool) {
			if strings.TrimSpace(tab.Request.Name) == "" {
				message.Set("请输入请求名称")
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
			ui.PrimaryButton("保存当前请求").OnClick(func() { storeRequest(false) })
			ui.Button("另存到所选目录").OnClick(func() { storeRequest(true) })
			ui.TextInput(filter).Placeholder("搜索名称或 URL").Style(layout.Width(180))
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
					if item.FolderID != destination {
						ui.Button("移入所选目录").OnClick(func() { group.Requests[pos].FolderID = destination; persist(list) })
					}
					confirm("删除请求", func() {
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
