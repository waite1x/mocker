package desktop

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
)

type postmanDocument struct {
	Info struct {
		Name string `json:"name"`
	} `json:"info"`
	Item []postmanItem `json:"item"`
}

type postmanItem struct {
	Name    string          `json:"name"`
	Item    []postmanItem   `json:"item"`
	Request json.RawMessage `json:"request"`
}

type postmanRequest struct {
	Method string         `json:"method"`
	URL    postmanURL     `json:"url"`
	Header []postmanField `json:"header"`
	Body   *postmanBody   `json:"body"`
	Auth   *postmanAuth   `json:"auth"`
}

type postmanURL struct {
	Raw   string         `json:"raw"`
	Query []postmanField `json:"query"`
}

func (u *postmanURL) UnmarshalJSON(raw []byte) error {
	if len(raw) > 0 && raw[0] == '"' {
		return json.Unmarshal(raw, &u.Raw)
	}
	type value postmanURL
	return json.Unmarshal(raw, (*value)(u))
}

type postmanField struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	Disabled bool   `json:"disabled,omitempty"`
	Type     string `json:"type,omitempty"`
	Source   string `json:"src,omitempty"`
}

type postmanBody struct {
	Mode       string         `json:"mode"`
	Raw        string         `json:"raw"`
	File       *postmanField  `json:"file"`
	FormData   []postmanField `json:"formdata"`
	URLEncoded []postmanField `json:"urlencoded"`
}

type postmanAuth struct {
	Type   string         `json:"type"`
	Basic  []postmanField `json:"basic"`
	Bearer []postmanField `json:"bearer"`
	APIKey []postmanField `json:"apikey"`
}

func (a *app) importCollection() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: "导入 Postman 集合", Filters: []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}}})
	if err != nil {
		a.message.Set(err.Error())
		return
	}
	if len(paths) == 0 {
		return
	}
	path := paths[0]
	ctx := ui.Current()
	go func() {
		raw, readErr := os.ReadFile(path)
		ctx.Post(func() {
			if readErr != nil {
				a.message.Set(readErr.Error())
				return
			}
			item, err := parsePostmanCollection(filepath.Base(path), raw)
			if err != nil {
				a.message.Set(err.Error())
				return
			}
			for _, existing := range a.collections.Peek() {
				if strings.EqualFold(existing.Name, item.Name) {
					a.message.Set(a.tr("集合名称已存在，请重命名后再导入"))
					return
				}
			}
			a.persistNamedItems("collections", append(append([]namedItem(nil), a.collections.Peek()...), item))
		})
	}()
}

func parsePostmanCollection(filename string, raw []byte) (namedItem, error) {
	var doc postmanDocument
	if err := json.Unmarshal(raw, &doc); err != nil {
		return namedItem{}, fmt.Errorf("Postman JSON 格式无效：%w", err)
	}
	name := strings.TrimSpace(doc.Info.Name)
	if name == "" {
		name = strings.TrimSuffix(filename, filepath.Ext(filename))
	}
	if name == "" {
		return namedItem{}, fmt.Errorf("集合缺少名称")
	}
	id := uuid.NewString()
	folders, requests := []any{}, []any{}
	var walk func([]postmanItem, string) error
	walk = func(items []postmanItem, parentID string) error {
		for _, item := range items {
			itemName := strings.TrimSpace(item.Name)
			if itemName == "" {
				itemName = "未命名请求"
			}
			if len(item.Item) > 0 {
				folderID := uuid.NewString()
				folder := map[string]any{"id": folderID, "name": itemName, "order": len(folders)}
				if parentID != "" {
					folder["parentId"] = parentID
				}
				folders = append(folders, folder)
				if err := walk(item.Item, folderID); err != nil {
					return err
				}
				continue
			}
			if len(item.Request) == 0 {
				continue
			}
			var request postmanRequest
			if err := json.Unmarshal(item.Request, &request); err != nil {
				return fmt.Errorf("请求 %q 格式无效：%w", itemName, err)
			}
			if request.Method == "" {
				request.Method = "GET"
			}
			urlText := request.URL.Raw
			if urlText == "" {
				return fmt.Errorf("请求 %q 缺少 URL", itemName)
			}
			params := request.URL.Query
			if len(params) == 0 {
				if parsed, err := url.Parse(urlText); err == nil {
					for key, values := range parsed.Query() {
						for _, value := range values {
							params = append(params, postmanField{Key: key, Value: value})
						}
					}
				}
			}
			input := map[string]any{
				"id": uuid.NewString(), "name": itemName, "method": strings.ToUpper(request.Method), "url": urlText,
				"headers": pairsFromPostman(request.Header), "params": pairsFromPostman(params), "auth": "inherit", "bodyMode": "raw", "body": "", "savedAt": "",
			}
			if parentID != "" {
				input["folderId"] = parentID
			}
			if request.Body != nil {
				switch request.Body.Mode {
				case "raw":
					input["body"] = request.Body.Raw
				case "file":
					input["bodyMode"] = "binary"
					if request.Body.File != nil {
						input["bodyFileName"] = request.Body.File.Source
					}
				case "formdata":
					input["bodyMode"] = "form-data"
					input["formParams"] = pairsFromPostman(request.Body.FormData)
				case "urlencoded":
					input["bodyMode"] = "urlencoded"
					input["formParams"] = pairsFromPostman(request.Body.URLEncoded)
				}
			}
			if request.Auth != nil {
				switch request.Auth.Type {
				case "noauth":
					input["auth"] = "none"
				case "bearer":
					input["auth"] = "bearer"
					input["authValue"] = postmanValue(request.Auth.Bearer, "token")
				case "basic":
					input["auth"] = "basic"
					input["authValue"] = postmanValue(request.Auth.Basic, "username")
					input["authPassword"] = postmanValue(request.Auth.Basic, "password")
				case "apikey":
					input["auth"] = "api-key"
					input["apiKeyName"] = postmanValue(request.Auth.APIKey, "key")
					input["apiKeyValue"] = postmanValue(request.Auth.APIKey, "value")
					input["apiKeyLocation"] = postmanValue(request.Auth.APIKey, "in")
				}
			}
			requests = append(requests, input)
		}
		return nil
	}
	if err := walk(doc.Item, ""); err != nil {
		return namedItem{}, err
	}
	return namedItem{ID: id, Name: name, Raw: map[string]any{
		"id": id, "name": name, "folders": folders, "requests": requests,
		"settings": map[string]any{"headers": []any{}, "auth": map[string]any{"type": "none", "apiKeyLocation": "header"}},
	}}, nil
}

func pairsFromPostman(fields []postmanField) []map[string]any {
	rows := make([]map[string]any, 0, len(fields))
	for _, field := range fields {
		rows = append(rows, map[string]any{"id": uuid.NewString(), "key": field.Key, "value": field.Value, "enabled": !field.Disabled, "fieldType": field.Type, "fileName": field.Source})
	}
	return rows
}

func postmanValue(fields []postmanField, key string) string {
	for _, field := range fields {
		if field.Key == key {
			return field.Value
		}
	}
	return ""
}

func (a *app) exportCollection(item namedItem) {
	raw, err := json.MarshalIndent(postmanCollection(item), "", "  ")
	if err != nil {
		a.message.Set(err.Error())
		return
	}
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Title: "导出 Postman 集合", DefaultPath: item.Name + ".postman_collection.json", Filters: []mygo.FileFilter{{Name: "Postman Collection", Extensions: []string{"json"}}}})
	if err != nil {
		a.message.Set(err.Error())
		return
	}
	if path == "" {
		return
	}
	ctx := ui.Current()
	go func() {
		err := os.WriteFile(path, raw, 0o600)
		ctx.Post(func() { a.message.Set(errText(err, "集合已导出到 "+filepath.Base(path))) })
	}()
}

func postmanCollection(item namedItem) map[string]any {
	folders, requests := objects(item.Raw["folders"]), objects(item.Raw["requests"])
	var buildFolder func(string) []any
	buildFolder = func(parent string) []any {
		out := []any{}
		for _, folder := range folders {
			if text(folder, "parentId") != parent {
				continue
			}
			node := map[string]any{"name": text(folder, "name"), "item": buildFolder(text(folder, "id"))}
			for _, request := range requests {
				if text(request, "folderId") == text(folder, "id") {
					node["item"] = append(node["item"].([]any), postmanRequestItem(request))
				}
			}
			out = append(out, node)
		}
		for _, request := range requests {
			if text(request, "folderId") == parent {
				out = append(out, postmanRequestItem(request))
			}
		}
		return out
	}
	return map[string]any{"info": map[string]any{"name": item.Name, "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"}, "item": buildFolder("")}
}

func postmanRequestItem(request map[string]any) map[string]any {
	query := objects(request["params"])
	parsed, _ := url.Parse(text(request, "url"))
	if parsed == nil {
		parsed = &url.URL{}
	}
	values := parsed.Query()
	for _, pair := range query {
		if !boolean(pair["enabled"]) {
			continue
		}
		key := text(pair, "key")
		if key != "" {
			values.Set(key, text(pair, "value"))
		}
	}
	parsed.RawQuery = values.Encode()
	headers := postmanFields(objects(request["headers"]))
	requestBody := map[string]any{"mode": "raw", "raw": text(request, "body")}
	switch text(request, "bodyMode") {
	case "form-data":
		requestBody = map[string]any{"mode": "formdata", "formdata": postmanFields(objects(request["formParams"]))}
	case "urlencoded":
		requestBody = map[string]any{"mode": "urlencoded", "urlencoded": postmanFields(objects(request["formParams"]))}
	case "binary":
		requestBody = map[string]any{"mode": "file", "file": map[string]any{"src": text(request, "bodyFileName")}}
	case "none":
		requestBody = nil
	}
	auth := postmanAuthObject(request)
	value := map[string]any{"method": defaultString(text(request, "method"), "GET"), "url": map[string]any{"raw": parsed.String()}, "header": headers, "auth": auth}
	if requestBody != nil {
		value["body"] = requestBody
	}
	return map[string]any{"name": text(request, "name"), "request": value}
}

func postmanFields(rows []map[string]any) []map[string]any {
	fields := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		fields = append(fields, map[string]any{"key": text(row, "key"), "value": text(row, "value"), "disabled": !boolean(row["enabled"]), "type": text(row, "fieldType"), "src": text(row, "fileName")})
	}
	return fields
}

func postmanAuthObject(request map[string]any) map[string]any {
	typ := text(request, "auth")
	switch typ {
	case "bearer":
		return map[string]any{"type": typ, "bearer": []map[string]string{{"key": "token", "value": text(request, "authValue")}}}
	case "basic":
		return map[string]any{"type": typ, "basic": []map[string]string{{"key": "username", "value": text(request, "authValue")}, {"key": "password", "value": text(request, "authPassword")}}}
	case "api-key":
		return map[string]any{"type": "apikey", "apikey": []map[string]string{{"key": "key", "value": text(request, "apiKeyName")}, {"key": "value", "value": text(request, "apiKeyValue")}, {"key": "in", "value": defaultString(text(request, "apiKeyLocation"), "header")}}}
	default:
		return map[string]any{"type": "noauth"}
	}
}
