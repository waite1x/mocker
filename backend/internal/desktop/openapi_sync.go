package desktop

import (
	"maps"
	"time"
)

func openAPISnapshot(collection map[string]any, source map[string]any, document map[string]any) map[string]any {
	folders := objects(collection["folders"])
	children := map[string][]string{}
	apiFolders := make([]map[string]any, 0, len(folders))
	for _, folder := range folders {
		id, parent := text(folder, "id"), text(folder, "parentId")
		apiFolders = append(apiFolders, map[string]any{
			"id": id, "name": text(folder, "name"), "parentId": parent,
			"order": intValue(folder["order"]), "linked": folder["openApiSource"] != nil,
		})
		if folder["openApiSource"] == nil {
			children[parent] = append(children[parent], id)
		}
	}
	scope := map[string]bool{"": true}
	queue := []string{""}
	for i := 0; i < len(queue); i++ {
		for _, id := range children[queue[i]] {
			if !scope[id] {
				scope[id] = true
				queue = append(queue, id)
			}
		}
	}
	requests := make([]map[string]any, 0)
	for _, request := range objects(collection["requests"]) {
		if !scope[text(request, "folderId")] {
			continue
		}
		item := maps.Clone(request)
		delete(item, "authValue")
		delete(item, "authPassword")
		delete(item, "apiKeyValue")
		requests = append(requests, item)
	}
	return map[string]any{
		"document": document, "sourceUrl": text(source, "url"), "folderId": "", "folders": apiFolders,
		"managedFolderIds": source["managedFolderIds"], "requests": requests,
	}
}

func mergeOpenAPIResult(collection map[string]any, source map[string]any, result map[string]any) map[string]any {
	next := maps.Clone(collection)
	nextSource := maps.Clone(source)
	nextSource["syncedAt"] = time.Now().UTC().Format(time.RFC3339Nano)
	nextSource["managedFolderIds"] = result["managedFolderIds"]
	removedFolders := stringSet(result["removedFolderIds"])
	folders := make([]map[string]any, 0)
	for _, folder := range objects(collection["folders"]) {
		id := text(folder, "id")
		if removedFolders[id] {
			continue
		}
		folders = append(folders, folder)
	}
	folders = append(folders, objects(result["folders"])...)
	next["folders"] = folders
	next["openApiSource"] = nextSource

	incoming := map[string]map[string]any{}
	for _, request := range objects(result["requests"]) {
		incoming[text(request, "id")] = request
	}
	removed := stringSet(result["removedIds"])
	requests := make([]map[string]any, 0)
	for _, old := range objects(collection["requests"]) {
		id := text(old, "id")
		if removed[id] {
			continue
		}
		updated, ok := incoming[id]
		if !ok {
			requests = append(requests, old)
			continue
		}
		delete(incoming, id)
		updated = maps.Clone(updated)
		copyOpenAPIAuth(updated, old)
		requests = append(requests, updated)
	}
	for _, updated := range objects(result["requests"]) {
		if _, ok := incoming[text(updated, "id")]; ok {
			requests = append(requests, updated)
		}
	}
	next["requests"] = requests
	return next
}

func copyOpenAPIAuth(next, old map[string]any) {
	if text(next, "auth") != text(old, "auth") {
		return
	}
	switch text(next, "auth") {
	case "basic":
		next["authPassword"] = old["authPassword"]
		fallthrough
	case "bearer":
		next["authValue"] = old["authValue"]
	case "api-key":
		if next["apiKeyName"] == old["apiKeyName"] && next["apiKeyLocation"] == old["apiKeyLocation"] {
			next["apiKeyValue"] = old["apiKeyValue"]
		}
	}
}

func stringSet(value any) map[string]bool {
	set := map[string]bool{}
	for _, item := range objects(value) {
		if id := text(item, "id"); id != "" {
			set[id] = true
		}
	}
	if values, ok := value.([]any); ok {
		for _, item := range values {
			if id, ok := item.(string); ok {
				set[id] = true
			}
		}
	}
	return set
}
