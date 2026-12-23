package mockapi

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type OpenAPIFolder struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	ParentID string `json:"parentId,omitempty"`
	Order    int    `json:"order"`
	Linked   bool   `json:"linked,omitempty"`
}

type OpenAPIInput struct {
	Document  apiObject       `json:"document"`
	SourceURL string          `json:"sourceUrl"`
	FolderID  string          `json:"folderId"`
	Folders   []OpenAPIFolder `json:"folders"`
	Requests  []apiObject     `json:"requests"`
	Managed   []string        `json:"managedFolderIds"`
	Preview   bool            `json:"preview"`
}

type OpenAPIResult struct {
	Requests       []apiObject         `json:"requests"`
	BaseURL        string              `json:"baseUrl,omitempty"`
	Folders        []OpenAPIFolder     `json:"folders"`
	RemovedFolders []string            `json:"removedFolderIds"`
	Managed        []string            `json:"managedFolderIds"`
	RemovedIDs     []string            `json:"removedIds"`
	Changes        map[string][]string `json:"changes"`
	Added          int                 `json:"added"`
	Updated        int                 `json:"updated"`
	Removed        int                 `json:"removed"`
	Total          int                 `json:"total"`
}

func (s *Server) importOpenAPI(c *gin.Context) {
	var input OpenAPIInput
	if err := decodeBody(c, 64<<20, &input); err != nil {
		writeFailure(c, err)
		return
	}
	result, err := SyncOpenAPI(input)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if input.Preview {
		result.Requests = nil
		result.Folders = nil
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(200, result)
}

func SyncOpenAPI(input OpenAPIInput) (*OpenAPIResult, error) {
	doc := input.Document
	if err := validateDocument(doc); err != nil {
		return nil, err
	}
	result := &OpenAPIResult{Requests: []apiObject{}, Folders: []OpenAPIFolder{}, Managed: []string{}, RemovedFolders: []string{}, RemovedIDs: []string{}, Changes: map[string][]string{"added": {}, "updated": {}, "removed": {}}}
	children := map[string][]OpenAPIFolder{}
	known := map[string]bool{"": true}
	for _, folder := range input.Folders {
		if known[folder.ID] {
			return nil, errors.New("Duplicate folder ID")
		}
		known[folder.ID] = true
		children[folder.ParentID] = append(children[folder.ParentID], folder)
	}
	if !known[input.FolderID] {
		return nil, errors.New("The selected folder no longer exists")
	}
	scope := map[string]bool{input.FolderID: true}
	queue := []string{input.FolderID}
	type folderKey struct{ parent, name string }
	byName := map[folderKey]string{}
	for index := 0; index < len(queue); index++ {
		parent := queue[index]
		for _, folder := range children[parent] {
			if folder.Linked || scope[folder.ID] {
				continue
			}
			scope[folder.ID] = true
			queue = append(queue, folder.ID)
			byName[folderKey{parent, folder.Name}] = folder.ID
		}
	}
	managed := map[string]bool{}
	for _, id := range input.Managed {
		if scope[id] && id != input.FolderID {
			managed[id] = true
		}
	}
	active := map[string]bool{}
	ensureFolder := func(path string) string {
		parent := input.FolderID
		for _, part := range strings.Split(path, "/") {
			name := strings.TrimSpace(part)
			if name == "" {
				continue
			}
			key := folderKey{parent, name}
			id := byName[key]
			if id == "" {
				id = uuid.NewString()
				folder := OpenAPIFolder{ID: id, ParentID: parent, Name: name, Order: len(children[parent])}
				result.Folders = append(result.Folders, folder)
				children[parent] = append(children[parent], folder)
				byName[key] = id
				managed[id] = true
			}
			if managed[id] && !active[id] {
				result.Managed = append(result.Managed, id)
				active[id] = true
			}
			parent = id
		}
		return parent
	}
	byIdentity := map[string]apiObject{}
	byURL := map[string]apiObject{}
	byPath := map[string]apiObject{}
	matched := map[string]bool{}
	nextOrder := map[string]int{}
	ids := map[string]bool{}
	for _, item := range input.Requests {
		folder := str(item["folderId"])
		if !scope[folder] {
			continue
		}
		id := str(item["id"])
		if id == "" || ids[id] {
			return nil, errors.New("Missing or duplicate request ID")
		}
		ids[id] = true
		if identity := str(item["openApiIdentity"]); identity != "" {
			byIdentity[identity] = item
		}
		method := strings.ToUpper(str(item["method"]))
		address, _, _ := strings.Cut(str(item["url"]), "?")
		key := method + " " + strings.TrimRight(address, "/")
		byURL[key] = item
		if str(item["openApiIdentity"]) == "" {
			path := requestPath(address)
			for candidate := path; candidate != ""; {
				pathKey := method + " " + candidate
				if _, exists := byPath[pathKey]; exists {
					byPath[pathKey] = nil
				} else {
					byPath[pathKey] = item
				}
				separator := strings.Index(candidate[1:], "/")
				if separator < 0 {
					break
				}
				candidate = candidate[separator+1:]
			}
		}
		order, _ := item["order"].(float64)
		if int(order) >= nextOrder[folder] {
			nextOrder[folder] = int(order) + 1
		}
	}
	tagParents := map[string]string{}
	for _, raw := range list(doc["x-tagGroups"]) {
		group := object(raw)
		for _, tag := range list(group["tags"]) {
			tagParents[str(tag)] = str(group["name"])
		}
	}
	paths := object(doc["paths"])
	for _, route := range keys(paths) {
		if strings.HasPrefix(route, "x-") {
			continue
		}
		path := resolveOpenAPIObject(doc, paths[route])
		if !strings.HasPrefix(route, "/") || path == nil || path["$ref"] != nil {
			return nil, errors.New("Invalid or unresolved OpenAPI path")
		}
		for _, verb := range []string{"get", "post", "put", "patch", "delete", "head", "options", "trace"} {
			raw, present := path[verb]
			if !present {
				continue
			}
			operation := object(raw)
			if operation == nil || operation["$ref"] != nil {
				return nil, errors.New("Invalid OpenAPI operation")
			}
			request, schema, baseURL := operationTemplate(doc, path, operation, strings.ToUpper(verb), route, input.SourceURL)
			if baseURL != "" && !baseURLVariable.MatchString(baseURL) {
				if result.BaseURL == "" {
					result.BaseURL = baseURL
				} else if result.BaseURL != baseURL {
					request["url"] = baseURL + route
				}
			}
			tag := str(head(operation["tags"]))
			folder := ensureFolder(tagParents[tag] + "/" + tag)
			if folder != "" {
				request["folderId"] = folder
			}
			existing := byIdentity[str(request["openApiIdentity"])]
			if existing == nil {
				key := str(request["method"]) + " " + strings.TrimRight(str(request["url"]), "/")
				existing = byURL[key]
			}
			if existing == nil {
				existing = byPath[str(request["method"])+" "+requestPath(str(request["url"]))]
			}
			if matched[str(existing["id"])] {
				existing = nil
			}
			mergeRequest(request, existing, schema)
			request["id"] = uuid.NewString()
			request["savedAt"] = nowString()
			if existing != nil {
				request["id"] = existing["id"]
				matched[str(existing["id"])] = true
				if str(existing["folderId"]) == folder {
					request["order"] = existing["order"]
				}
				if requestChanged(request, existing) {
					result.Changes["updated"] = append(result.Changes["updated"], str(request["name"]))
				} else {
					request["savedAt"] = existing["savedAt"]
				}
			} else {
				result.Changes["added"] = append(result.Changes["added"], str(request["name"]))
			}
			if request["order"] == nil {
				request["order"] = nextOrder[folder]
				nextOrder[folder]++
			}
			result.Requests = append(result.Requests, request)
		}
	}
	if len(paths) > 0 && len(result.Requests) == 0 {
		return nil, errors.New("No supported OpenAPI operations found")
	}
	for _, request := range input.Requests {
		id := str(request["id"])
		if ids[id] && !matched[id] {
			result.RemovedIDs = append(result.RemovedIDs, id)
			result.Changes["removed"] = append(result.Changes["removed"], str(request["name"]))
		}
	}
	removed := map[string]bool{}
	for index := len(queue) - 1; index > 0; index-- {
		id := queue[index]
		if !managed[id] || active[id] {
			continue
		}
		empty := true
		for _, child := range children[id] {
			if !removed[child.ID] {
				empty = false
				break
			}
		}
		if empty {
			removed[id] = true
			result.RemovedFolders = append(result.RemovedFolders, id)
		}
	}
	result.Total = len(result.Requests)
	result.Added = len(result.Changes["added"])
	result.Updated = len(result.Changes["updated"])
	result.Removed = len(result.RemovedIDs)
	return result, nil
}
