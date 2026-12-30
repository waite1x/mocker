package desktop

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/google/uuid"
)

func (a *app) askDelete(kind, id, name string) {
	a.deleteID.Set(id)
	a.deleteName.Set(name)
	if kind == "collections" {
		a.deleteKind.Set("请求集合")
	} else if kind == "request" {
		a.deleteKind.Set("请求")
	} else {
		a.deleteKind.Set("环境")
	}
	a.deleteOpen.Set(true)
}

func (a *app) editNamedItem(kind string, item namedItem) {
	a.editingKind.Set(kind)
	a.recordID.Set(item.ID)
	a.recordName.Set(item.Name)
}

func (a *app) saveNamedItem(kind string) {
	name := strings.TrimSpace(a.recordName.Peek())
	if name == "" {
		a.message.Set(a.tr("请输入名称"))
		return
	}
	items := a.collections.Peek()
	if kind == "environments" {
		items = a.environments.Peek()
	}
	id := a.recordID.Peek()
	if a.editingKind.Peek() != kind || id == "" {
		for _, item := range items {
			if strings.EqualFold(strings.TrimSpace(item.Name), name) {
				a.message.Set(a.tr("名称已存在"))
				return
			}
		}
		created := makeNamedItem(name, kind)
		items = append(slices.Clone(items), created)
		if kind == "environments" {
			a.activeEnvironment.Set(created.ID)
		}
	} else {
		items = slices.Clone(items)
		for i := range items {
			if items[i].ID == id {
				items[i].Name = name
				items[i].Raw["name"] = name
			} else if strings.EqualFold(strings.TrimSpace(items[i].Name), name) {
				a.message.Set(a.tr("名称已存在"))
				return
			}
		}
	}
	a.persistNamedItems(kind, items)
}

func makeNamedItem(name, kind string) namedItem {
	id := uuid.NewString()
	item := namedItem{ID: id, Name: name}
	if kind == "collections" {
		item.Raw = map[string]any{
			"id": id, "name": name, "requests": []any{}, "folders": []any{},
			"settings": map[string]any{
				"headers": []any{},
				"auth": map[string]any{
					"type": "none", "authValue": "", "authPassword": "",
					"apiKeyName": "", "apiKeyValue": "", "apiKeyLocation": "header",
				},
			},
		}
	} else {
		item.Raw = map[string]any{"id": id, "name": name, "variables": []any{}, "sendLocation": "server"}
	}
	return item
}

func (a *app) persistNamedItems(kind string, items []namedItem) {
	projectID := a.selected.Get()
	if projectID == "" {
		a.message.Set(a.tr("请先选择项目"))
		return
	}
	rows := make([]map[string]any, 0, len(items))
	for _, item := range items {
		item.Raw["id"] = item.ID
		item.Raw["name"] = item.Name
		rows = append(rows, item.Raw)
	}
	raw, err := json.Marshal(rows)
	if err != nil {
		a.message.Set(err.Error())
		return
	}
	base := "/projects/" + url.PathEscape(projectID)
	a.async(http.MethodPut, base+"/http-data/"+kind, map[string]string{"value": string(raw)}, func(_ map[string]any, err error) {
		if a.selected.Peek() != projectID {
			return
		}
		if err != nil {
			a.message.Set(err.Error())
			return
		}
		if kind == "collections" {
			a.collections.Set(items)
		} else {
			a.environments.Set(items)
			activeID := a.activeEnvironment.Peek()
			if !containsNamed(items, activeID) && len(items) > 0 {
				activeID = items[0].ID
				a.activeEnvironment.Set(activeID)
			}
			a.variables.Set(variablesOf(items, activeID))
			a.sendLocation.Set(environmentSendLocation(items, activeID))
			if activeID != "" {
				a.async(http.MethodPut, a.base()+"/http-data/active-environment", map[string]string{"value": activeID}, func(_ map[string]any, activeErr error) {
					if activeErr != nil {
						a.message.Set(activeErr.Error())
					}
				})
			}
		}
		a.recordName.Set("")
		a.recordID.Set("")
		a.editingKind.Set("")
		a.message.Set(a.tr("已保存"))
	})
}
