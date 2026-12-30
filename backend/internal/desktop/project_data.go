package desktop

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"

	"github.com/google/uuid"
)

func (a *app) refreshProjectData() {
	projectID := a.selected.Get()
	if projectID == "" {
		a.collections.Set(nil)
		a.environments.Set(nil)
		a.variables.Set(nil)
		a.sendLocation.Set("server")
		a.clientHistory.Set(nil)
		return
	}
	base := "/projects/" + url.PathEscape(projectID)
	a.async(http.MethodGet, base+"/http-data", nil, func(result map[string]any, err error) {
		if a.selected.Peek() != projectID {
			return
		}
		if err != nil {
			a.message.Set(err.Error())
			return
		}
		data, _ := result["data"].(map[string]any)
		collections := namedItemsFromJSON(text(data, "collections"))
		environments := namedItemsFromJSON(text(data, "environments"))
		a.clientHistory.Set(historyItemsFromJSON(text(data, "history")))
		a.historyPage.Set(1)
		a.collections.Set(collections)
		if active := a.activeTab.Peek(); active != nil && active.CollectionSettingsID != "" {
			if containsNamed(collections, active.CollectionSettingsID) {
				a.loadCollectionSettings(active.CollectionSettingsID)
			} else {
				a.removeCollectionSettingsTabs(active.CollectionSettingsID)
			}
		}
		a.environments.Set(environments)
		activeID := text(data, "active-environment")
		if !containsNamed(environments, activeID) && len(environments) > 0 {
			activeID = environments[0].ID
		}
		a.activeEnvironment.Set(activeID)
		a.variables.Set(variablesOf(environments, activeID))
		a.sendLocation.Set(environmentSendLocation(environments, activeID))
		a.message.Set(a.tr(""))
	})
}

func historyItemsFromJSON(raw string) []map[string]any {
	var rows []map[string]any
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &rows)
	}
	return rows
}

func namedItemsFromJSON(raw string) []namedItem {
	var values []map[string]any
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		return nil
	}
	out := make([]namedItem, 0, len(values))
	for _, value := range values {
		id := text(value, "id")
		name := text(value, "name")
		if name != "" {
			if id == "" {
				id = uuid.NewString()
				value["id"] = id
			}
			out = append(out, namedItem{ID: id, Name: name, Raw: value})
		}
	}
	return out
}

func containsNamed(items []namedItem, id string) bool {
	for _, item := range items {
		if item.ID == id {
			return true
		}
	}
	return false
}

func variablesOf(items []namedItem, id string) []map[string]any {
	for _, item := range items {
		if item.ID == id {
			values, _ := item.Raw["variables"].([]any)
			out := make([]map[string]any, 0, len(values))
			for _, raw := range values {
				if variable, ok := raw.(map[string]any); ok {
					out = append(out, variable)
				}
			}
			return out
		}
	}
	return nil
}

func environmentSendLocation(items []namedItem, id string) string {
	for _, item := range items {
		if item.ID == id && text(item.Raw, "sendLocation") == "browser" {
			return "browser"
		}
	}
	return "server"
}

func boolean(value any) bool {
	b, _ := value.(bool)
	return b
}

func (a *app) activateEnvironment(item namedItem) {
	a.activeEnvironment.Set(item.ID)
	a.variables.Set(variablesOf(a.environments.Peek(), item.ID))
	a.sendLocation.Set(environmentSendLocation(a.environments.Peek(), item.ID))
	a.async(http.MethodPut, a.base()+"/http-data/active-environment", map[string]string{"value": item.ID}, func(_ map[string]any, err error) {
		a.message.Set(errText(err, a.tr("环境已切换")))
	})
}

func (a *app) addVariable() {
	id := a.activeEnvironment.Peek()
	items := slices.Clone(a.environments.Peek())
	for i := range items {
		if items[i].ID != id {
			continue
		}
		variables, _ := items[i].Raw["variables"].([]any)
		items[i].Raw["variables"] = append(variables, map[string]any{
			"id": uuid.NewString(), "enabled": true, "key": "", "value": "", "description": "",
		})
	}
	a.persistNamedItems("environments", items)
}

func (a *app) saveVariable(id, key, value string, enabled bool) {
	items := slices.Clone(a.environments.Peek())
	for i := range items {
		if items[i].ID != a.activeEnvironment.Peek() {
			continue
		}
		variables, _ := items[i].Raw["variables"].([]any)
		for _, raw := range variables {
			if variable, ok := raw.(map[string]any); ok && text(variable, "id") == id {
				variable["key"], variable["value"], variable["enabled"] = key, value, enabled
			}
		}
	}
	a.persistNamedItems("environments", items)
}

func (a *app) deleteVariable(id string) {
	items := slices.Clone(a.environments.Peek())
	for i := range items {
		if items[i].ID != a.activeEnvironment.Peek() {
			continue
		}
		variables, _ := items[i].Raw["variables"].([]any)
		filtered := make([]any, 0, len(variables))
		for _, raw := range variables {
			if variable, ok := raw.(map[string]any); !ok || text(variable, "id") != id {
				filtered = append(filtered, raw)
			}
		}
		items[i].Raw["variables"] = filtered
	}
	a.persistNamedItems("environments", items)
}
