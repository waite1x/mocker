package desktop

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/waite1x/mocker/internal/mockapi"
)

type specPreview struct {
	group  collection
	result *mockapi.OpenAPIResult
}

func previewSpec(group collection, folderID string, source specSource, doc map[string]any) (*specPreview, error) {
	input := mockapi.OpenAPIInput{Document: doc, SourceURL: source.URL, FolderID: folderID, Managed: source.Managed}
	for _, folder := range group.Folders {
		input.Folders = append(input.Folders, mockapi.OpenAPIFolder{ID: folder.ID, Name: folder.Name, ParentID: folder.ParentID, Order: folder.Order, Linked: len(folder.Source) > 0})
	}
	raw, err := json.Marshal(group.Requests)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &input.Requests); err != nil {
		return nil, err
	}
	result, err := mockapi.SyncOpenAPI(input)
	if err != nil {
		return nil, err
	}
	source.Managed = result.Managed
	source.SyncedAt = time.Now().UTC().Format(time.RFC3339Nano)
	link, err := json.Marshal(source)
	if err != nil {
		return nil, err
	}
	next := collection{ID: group.ID, Name: group.Name, Source: group.Source, Requests: []savedRequest{}}
	if folderID == "" {
		next.Source = link
	}
	for _, folder := range group.Folders {
		if slices.Contains(result.RemovedFolders, folder.ID) {
			continue
		}
		if folder.ID == folderID {
			folder.Source = link
		}
		next.Folders = append(next.Folders, folder)
	}
	for _, folder := range result.Folders {
		next.Folders = append(next.Folders, requestFolder{ID: folder.ID, Name: folder.Name, Order: folder.Order, ParentID: folder.ParentID})
	}
	raw, err = json.Marshal(result.Requests)
	if err != nil {
		return nil, err
	}
	var requests []savedRequest
	if err := json.Unmarshal(raw, &requests); err != nil {
		return nil, err
	}
	byID := map[string]savedRequest{}
	for _, item := range requests {
		byID[item.ID] = item
	}
	for _, item := range group.Requests {
		if slices.Contains(result.RemovedIDs, item.ID) {
			continue
		}
		if replacement, ok := byID[item.ID]; ok {
			item = replacement
			delete(byID, item.ID)
		}
		next.Requests = append(next.Requests, item)
	}
	for _, item := range requests {
		if _, ok := byID[item.ID]; ok {
			next.Requests = append(next.Requests, item)
		}
	}
	return &specPreview{next, result}, nil
}

// Preserve local edits as independent drafts when a sync replaces their source.
func syncedTabs(tabs []requestTab, before, after collection) []requestTab {
	old := make(map[string]draft)
	next := make(map[string]draft)
	for _, item := range before.Requests {
		old[item.ID] = item.draft
	}
	for _, item := range after.Requests {
		next[item.ID] = item.draft
	}
	result := slices.Clone(tabs)
	for i, tab := range tabs {
		if tab.SavedRef["collectionId"] != before.ID {
			continue
		}
		id := tab.SavedRef["requestId"]
		previous, existed := old[id]
		updated, kept := next[id]
		if !existed || (kept && reflect.DeepEqual(previous, updated)) {
			continue
		}
		if !kept || !reflect.DeepEqual(previous, tab.Request) {
			result[i].SavedRef = nil
		} else {
			result[i].Request = updated
		}
	}
	return result
}

func openAPIControls(group collection, folderID string, message *ui.Signal[string], apply func(collection)) {
	expanded := ui.NewSignal(false)
	openAPIControlsExpanded(group, folderID, message, expanded, apply)
}

func openAPIControlsExpanded(group collection, folderID string, message *ui.Signal[string], expanded *ui.Signal[bool], apply func(collection)) {
	ui.Checkbox(expanded, tr("OpenAPI 导入与同步 · ")+group.paths()[folderID])
	ui.Show(expanded, func() {
		link := group.Source
		if folderID != "" {
			link = nil
			for _, folder := range group.Folders {
				if folder.ID == folderID {
					link = folder.Source
				}
			}
		}
		var previous specSource
		if len(link) > 0 {
			if err := json.Unmarshal(link, &previous); err != nil {
				ui.Text(err.Error())
				return
			}
		}
		address := ui.NewSignal(previous.URL)
		username, password := ui.NewSignal(""), ui.NewSignal("")
		if previous.Auth != nil {
			username.Set(previous.Auth.Username)
			password.Set(previous.Auth.Password)
		}
		preview := ui.NewSignal[*specPreview](nil)
		busy := ui.NewSignal(false)
		host := ui.Current()
		ctx, cancel := context.WithCancel(context.Background())
		ui.OnCleanup(cancel)
		start := func(local string) {
			if busy.Peek() {
				return
			}
			source := specSource{URL: strings.TrimSpace(address.Peek()), Managed: previous.Managed}
			if local != "" {
				source.URL = filepath.Base(local)
			} else if username.Peek() != "" {
				source.Auth = &credentials{username.Peek(), password.Peek()}
			}
			preview.Set(nil)
			busy.Set(true)
			message.Set(tr("正在读取文档…"))
			// Folder moves and request renames can run while the document loads.
			snapshot := group
			snapshot.Folders = slices.Clone(group.Folders)
			snapshot.Requests = slices.Clone(group.Requests)
			go func() {
				doc, err := loadSpec(ctx, source, local)
				var plan *specPreview
				if err == nil {
					plan, err = previewSpec(snapshot, folderID, source, doc)
				}
				if ctx.Err() != nil {
					return
				}
				host.Post(func() {
					if ctx.Err() != nil {
						return
					}
					busy.Set(false)
					if err != nil {
						message.Set(err.Error())
						return
					}
					message.Set("")
					preview.Set(plan)
				})
			}()
		}
		reset := func() { preview.Set(nil) }
		ui.TextInput(address).Placeholder("OpenAPI URL").Disabled(busy).OnChange(reset)
		row(func() {
			ui.TextInput(username).Placeholder(tr("Basic 用户名")).Disabled(busy).OnChange(reset)
			ui.TextInput(password).Password(true).Placeholder(tr("密码")).Disabled(busy).OnChange(reset)
		})
		row(func() {
			ui.Button(tr("预览 URL")).Disabled(busy).OnClick(func() { start("") })
			ui.Button(tr("选择 JSON 或 YAML")).Disabled(busy).OnClick(func() { pickFiles(false, message, func(files []string) { start(files[0]) }) })
		})
		ui.DynamicOn(preview.Get, func(plan *specPreview) {
			if plan == nil {
				return
			}
			result := plan.result
			ui.Text(fmt.Sprintf(tr("共 %d 条 · 新增 %d · 更新 %d · 删除 %d"), result.Total, result.Added, result.Updated, result.Removed))
			for _, kind := range []string{"added", "updated", "removed"} {
				if names := result.Changes[kind]; len(names) > 0 {
					ui.Text(kind + " · " + strings.Join(names, "、"))
				}
			}
			if result.Removed > 0 {
				ui.Text(tr("同步会删除所选范围内未列入文档的请求，包括手动添加的请求。"))
			}
			ui.PrimaryButton(tr("应用同步")).OnClick(func() { apply(plan.group) })
		})
	})
}
