package desktop

import (
	"encoding/json"
	"maps"
	"reflect"
	"strings"
	"time"

	"github.com/google/uuid"
)

func specSnapshot(g object, folder string, source specSource, doc object) object {
	children := map[string][]string{}
	folders := []object{}
	for _, f := range list(g["folders"]) {
		linked := f["openApiSource"] != nil
		folders = append(folders, object{"id": f["id"], "name": f["name"], "parentId": f["parentId"], "order": f["order"], "linked": linked})
		if !linked {
			p := str(f, "parentId")
			children[p] = append(children[p], str(f, "id"))
		}
	}
	scope := map[string]bool{folder: true}
	queue := []string{folder}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, id := range children[p] {
			if !scope[id] {
				scope[id] = true
				queue = append(queue, id)
			}
		}
	}
	requests := []object{}
	for _, r := range list(g["requests"]) {
		if !scope[str(r, "folderId")] {
			continue
		}
		item := maps.Clone(r)
		for _, k := range []string{"authValue", "authPassword", "apiKeyValue"} {
			delete(item, k)
		}
		requests = append(requests, item)
	}
	return object{"document": doc, "sourceUrl": source.URL, "folderId": folder, "folders": folders, "managedFolderIds": source.Managed, "requests": requests}
}

func stringSet(v any) map[string]bool {
	ids := map[string]bool{}
	values, _ := v.([]any)
	for _, id := range values {
		if s, ok := id.(string); ok {
			ids[s] = true
		}
	}
	return ids
}

func mergeSpec(g object, folder string, source specSource, result object) object {
	next := maps.Clone(g)
	source.SyncedAt = time.Now().UTC().Format(time.RFC3339Nano)
	source.Managed = []string{}
	for id := range stringSet(result["managedFolderIds"]) {
		source.Managed = append(source.Managed, id)
	}
	removedFolders := stringSet(result["removedFolderIds"])
	folders := []object{}
	for _, f := range list(g["folders"]) {
		if removedFolders[str(f, "id")] {
			continue
		}
		if folder == str(f, "id") {
			f = maps.Clone(f)
			f["openApiSource"] = source
		}
		folders = append(folders, f)
	}
	if folder == "" {
		next["openApiSource"] = source
	}
	next["folders"] = records(append(folders, list(result["folders"])...))
	incoming := map[string]object{}
	for _, item := range list(result["requests"]) {
		incoming[str(item, "id")] = item
	}
	removed := stringSet(result["removedIds"])
	requests := []object{}
	for _, old := range list(g["requests"]) {
		id := str(old, "id")
		if removed[id] {
			continue
		}
		r, ok := incoming[id]
		if !ok {
			requests = append(requests, old)
			continue
		}
		delete(incoming, id)
		r = maps.Clone(r)
		if r["auth"] == old["auth"] {
			switch r["auth"] {
			case "basic":
				r["authPassword"] = old["authPassword"]
				fallthrough
			case "bearer":
				r["authValue"] = old["authValue"]
			case "api-key":
				if r["apiKeyName"] == old["apiKeyName"] && r["apiKeyLocation"] == old["apiKeyLocation"] {
					r["apiKeyValue"] = old["apiKeyValue"]
				}
			}
		}
		requests = append(requests, r)
	}
	for _, r := range list(result["requests"]) {
		if _, ok := incoming[str(r, "id")]; ok {
			requests = append(requests, r)
		}
	}
	next["requests"] = records(requests)
	return next
}

func (w *workspace) updateSyncedTabs(before, after object) {
	for _, tab := range w.tabs {
		if tab.ref == nil || tab.ref["collectionId"] != str(before, "id") {
			continue
		}
		id := tab.ref["requestId"]
		old := lookup(list(before["requests"]), id)
		updated := lookup(list(after["requests"]), id)
		if reflect.DeepEqual(old, updated) {
			continue
		}
		var previous, next draft
		if old == nil || updated == nil || json.Unmarshal([]byte(pretty(old)), &previous) != nil || json.Unmarshal([]byte(pretty(updated)), &next) != nil || !reflect.DeepEqual(previous, tab.draft) {
			tab.ref = nil
			continue
		}
		tab.draft = next
		tab.uploads = nil
		tab.file = ""
	}
}

func (w *workspace) ensureBaseURL(url string) {
	var envs []object
	if err := json.Unmarshal([]byte(w.read("environments")), &envs); err != nil {
		w.message.Set(err.Error())
		return
	}
	var active string
	json.Unmarshal([]byte(w.read("active-environment")), &active)
	env := lookup(envs, active)
	create := len(envs) == 0
	if create {
		env = object{"id": uuid.NewString(), "name": "Development", "sendLocation": "server"}
		envs = append(envs, env)
	} else if env == nil {
		env = envs[0]
	}
	variables := list(env["variables"])
	for _, v := range variables {
		if strings.TrimSpace(str(v, "key")) == "baseUrl" {
			return
		}
	}
	env["variables"] = records(append(variables, object{"id": uuid.NewString(), "key": "baseUrl", "value": url, "description": "", "enabled": true}))
	w.api("PUT", w.base()+"/http-data/environments", object{"value": pretty(envs)}, func(object) {
		if create {
			w.write("active-environment", pretty(env["id"]))
		} else {
			w.refresh()
		}
	})
}
