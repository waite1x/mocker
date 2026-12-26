package desktop

import (
	"cmp"
	"encoding/json"
	"errors"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

type postmanField struct {
	Key         string `json:"key"`
	Value       string `json:"value"`
	Disabled    bool   `json:"disabled,omitempty"`
	Description string `json:"description,omitempty"`
	Type        string `json:"type,omitempty"`
	Source      string `json:"src,omitempty"`
}

type postmanAuth struct {
	Type   string         `json:"type"`
	Basic  []postmanField `json:"basic,omitempty"`
	Bearer []postmanField `json:"bearer,omitempty"`
	APIKey []postmanField `json:"apikey,omitempty"`
}

type postmanBody struct {
	Mode    string                       `json:"mode"`
	Raw     string                       `json:"raw,omitempty"`
	Options map[string]map[string]string `json:"options,omitempty"`
	Form    []postmanField               `json:"formdata,omitempty"`
	Encoded []postmanField               `json:"urlencoded,omitempty"`
	File    *postmanField                `json:"file,omitempty"`
}

type postmanURL struct {
	Raw   string         `json:"raw"`
	Query []postmanField `json:"query"`
}

type postmanDescription string

func (value *postmanDescription) UnmarshalJSON(raw []byte) error {
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		*value = postmanDescription(text)
		return nil
	}
	var object struct {
		Content string `json:"content"`
	}
	if err := json.Unmarshal(raw, &object); err != nil {
		return err
	}
	*value = postmanDescription(object.Content)
	return nil
}

func (target *postmanURL) UnmarshalJSON(raw []byte) error {
	if len(raw) > 0 && raw[0] == '"' {
		return json.Unmarshal(raw, &target.Raw)
	}
	type object postmanURL
	return json.Unmarshal(raw, (*object)(target))
}

type postmanRequest struct {
	Description postmanDescription `json:"description,omitempty"`
	Method      string             `json:"method"`
	Header      []postmanField     `json:"header"`
	URL         postmanURL         `json:"url"`
	Body        *postmanBody       `json:"body,omitempty"`
	Auth        *postmanAuth       `json:"auth,omitempty"`
}

type postmanNode struct {
	Name    string          `json:"name"`
	Items   *[]postmanNode  `json:"item,omitempty"`
	Request *postmanRequest `json:"request,omitempty"`
	Auth    *postmanAuth    `json:"auth,omitempty"`
}

type postmanCollection struct {
	Info struct {
		Name   string `json:"name"`
		Schema string `json:"schema"`
	} `json:"info"`
	Items []postmanNode `json:"item"`
	Auth  *postmanAuth  `json:"auth,omitempty"`
}

func baseName(src string) string {
	if src == "" {
		return ""
	}
	return path.Base(strings.ReplaceAll(src, `\`, "/"))
}

func importFields(fields []postmanField) []pair {
	items := make([]pair, 0, len(fields))
	for _, field := range fields {
		item := pair{ID: uuid.NewString(), Key: field.Key, Value: field.Value, Description: field.Description, Enabled: !field.Disabled}
		if field.Type == "file" {
			item.FieldType = "file"
			item.FileName = baseName(field.Source)
		}
		items = append(items, item)
	}
	return items
}

func fieldValue(fields []postmanField, key string) string {
	for _, field := range fields {
		if field.Key == key {
			return field.Value
		}
	}
	return ""
}

func (req postmanRequest) toDraft(name string, inherited *postmanAuth) draft {
	data := newTab().Request
	data.Name = name
	if name == "" {
		data.Name = "Imported request"
	}
	data.Description = string(req.Description)
	if req.Method != "" {
		data.Method = req.Method
	}
	data.URL = req.URL.Raw
	if len(req.URL.Query) > 0 {
		before, fragment, hasFragment := strings.Cut(data.URL, "#")
		data.URL, _, _ = strings.Cut(before, "?")
		if hasFragment {
			data.URL += "#" + fragment
		}
	}
	data.PathParams = syncPathParams(data.URL, nil)
	data.Params = importFields(req.URL.Query)
	data.Headers = importFields(req.Header)
	auth := req.Auth
	if auth == nil {
		auth = inherited
	}
	if auth != nil {
		switch auth.Type {
		case "noauth":
			data.Auth = "none"
		case "basic":
			data.Auth = "basic"
			data.AuthValue = fieldValue(auth.Basic, "username")
			data.AuthPassword = fieldValue(auth.Basic, "password")
		case "bearer":
			data.Auth = "bearer"
			data.AuthValue = fieldValue(auth.Bearer, "token")
		case "apikey":
			data.Auth = "api-key"
			data.APIKeyName = fieldValue(auth.APIKey, "key")
			data.APIKeyValue = fieldValue(auth.APIKey, "value")
			if fieldValue(auth.APIKey, "in") == "query" {
				data.APIKeyLocation = "query"
			}
		}
	}
	if body := req.Body; body != nil {
		switch body.Mode {
		case "file":
			data.BodyMode = "binary"
			if body.File != nil {
				data.BodyFileName = baseName(body.File.Source)
			}
		case "formdata":
			data.BodyMode = "form-data"
			data.FormParams = importFields(body.Form)
		case "urlencoded":
			data.BodyMode = "form-urlencoded"
			data.FormParams = importFields(body.Encoded)
		case "raw", "":
			if body.Raw == "" {
				break
			}
			data.Body = body.Raw
			data.BodyMode = "text"
			language := body.Options["raw"]["language"]
			if language == "json" || language == "xml" {
				data.BodyMode = language
			}
			for _, header := range req.Header {
				if strings.EqualFold(header.Key, "Content-Type") && strings.Contains(strings.ToLower(header.Value), "json") {
					data.BodyMode = "json"
					break
				}
			}
		}
	}
	return data
}

func importPostman(filename string, raw []byte) (collection, error) {
	var doc postmanCollection
	if err := json.Unmarshal(raw, &doc); err != nil {
		return collection{}, err
	}
	if doc.Items == nil {
		return collection{}, errors.New(tr("集合缺少 item 列表"))
	}
	group := collection{ID: uuid.NewString(), Name: doc.Info.Name, Requests: []savedRequest{}}
	if group.Name == "" {
		group.Name = strings.TrimSuffix(filename, ".json")
	}
	var visit func([]postmanNode, string, *postmanAuth)
	visit = func(nodes []postmanNode, parent string, auth *postmanAuth) {
		for order, node := range nodes {
			if node.Items != nil {
				id := uuid.NewString()
				group.Folders = append(group.Folders, requestFolder{ID: id, ParentID: parent, Name: node.Name, Order: order})
				childAuth := auth
				if node.Auth != nil {
					childAuth = node.Auth
				}
				visit(*node.Items, id, childAuth)
			} else if node.Request != nil {
				group.Requests = append(group.Requests, savedRequest{draft: node.Request.toDraft(node.Name, auth), ID: uuid.NewString(), SavedAt: time.Now().UTC().Format(time.RFC3339Nano), FolderID: parent, Order: order})
			}
		}
	}
	group.Settings = groupSettings(nil)
	if doc.Auth != nil {
		d := postmanRequest{Auth: doc.Auth}.toDraft("", nil)
		if d.Auth == "inherit" {
			d.Auth = "none"
		}
		group.Settings.Auth = collectionAuth{Type: d.Auth, AuthValue: d.AuthValue, AuthPassword: d.AuthPassword, APIKeyLocation: d.APIKeyLocation, APIKeyName: d.APIKeyName, APIKeyValue: d.APIKeyValue}
	}
	visit(doc.Items, "", nil)
	return group, nil
}

func exportFields(items []pair) []postmanField {
	fields := make([]postmanField, 0, len(items))
	for _, item := range items {
		fields = append(fields, postmanField{Key: item.Key, Value: item.Value, Description: item.Description, Disabled: !item.Enabled, Type: item.FieldType, Source: item.FileName})
	}
	return fields
}

func (data draft) postman() *postmanRequest {
	field := func(key, value string) postmanField { return postmanField{Key: key, Value: value, Type: "string"} }
	auth := &postmanAuth{Type: "noauth"}
	switch data.Auth {
	case "inherit":
		auth = nil
	case "basic":
		auth.Type = "basic"
		auth.Basic = []postmanField{field("username", data.AuthValue), field("password", data.AuthPassword)}
	case "bearer":
		auth.Type = "bearer"
		auth.Bearer = []postmanField{field("token", data.AuthValue)}
	case "api-key":
		auth.Type = "apikey"
		auth.APIKey = []postmanField{field("key", data.APIKeyName), field("value", data.APIKeyValue), field("in", data.APIKeyLocation)}
	}
	req := &postmanRequest{Description: postmanDescription(data.Description), Method: data.Method, Auth: auth, Header: exportFields(data.Headers), URL: postmanURL{data.URL, exportFields(data.Params)}}
	switch data.BodyMode {
	case "binary":
		req.Body = &postmanBody{Mode: "file", File: &postmanField{Source: data.BodyFileName}}
	case "form-data":
		req.Body = &postmanBody{Mode: "formdata", Form: exportFields(data.FormParams)}
		for i := range req.Body.Form {
			if req.Body.Form[i].Type == "" {
				req.Body.Form[i].Type = "text"
			}
		}
	case "form-urlencoded":
		req.Body = &postmanBody{Mode: "urlencoded", Encoded: exportFields(data.FormParams)}
	case "text", "json", "xml":
		req.Body = &postmanBody{Mode: "raw", Raw: data.Body, Options: map[string]map[string]string{"raw": {"language": data.BodyMode}}}
	}
	return req
}

func (group collection) exportPostman() (postmanCollection, error) {
	var doc postmanCollection
	doc.Info.Name = group.Name
	doc.Auth = group.Settings.Auth.request().postman().Auth
	doc.Info.Schema = "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
	type ordered struct {
		order    int
		node     postmanNode
		folderID string
	}
	children := map[string][]ordered{}
	folders := map[string]*[]postmanNode{}
	for _, folder := range group.Folders {
		if folder.ID == "" || folders[folder.ID] != nil {
			return doc, errors.New(tr("目录 ID 为空或重复"))
		}
		items := []postmanNode{}
		folders[folder.ID] = &items
		children[folder.ParentID] = append(children[folder.ParentID], ordered{folder.Order, postmanNode{Name: folder.Name, Items: &items}, folder.ID})
	}
	for _, request := range group.Requests {
		children[request.FolderID] = append(children[request.FolderID], ordered{request.Order, postmanNode{Name: request.Name, Request: request.postman()}, ""})
	}
	doc.Items = []postmanNode{}
	queue := []string{""}
	count := 0
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		nodes := children[id]
		slices.SortStableFunc(nodes, func(left, right ordered) int {
			if (left.folderID == "") != (right.folderID == "") {
				if left.folderID != "" {
					return -1
				}
				return 1
			}
			return cmp.Compare(left.order, right.order)
		})
		target := &doc.Items
		if id != "" {
			target = folders[id]
		}
		for _, entry := range nodes {
			*target = append(*target, entry.node)
			count++
			if entry.folderID != "" {
				queue = append(queue, entry.folderID)
			}
		}
	}
	if count != len(group.Folders)+len(group.Requests) {
		return doc, errors.New(tr("存在无效的目录引用"))
	}
	return doc, nil
}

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
	Settings collectionSettings `json:"settings"`
	ID       string             `json:"id"`
	Name     string             `json:"name"`
	Folders  []requestFolder    `json:"folders,omitempty"`
	Requests []savedRequest     `json:"requests"`
	Source   json.RawMessage    `json:"openApiSource,omitempty"`
}
