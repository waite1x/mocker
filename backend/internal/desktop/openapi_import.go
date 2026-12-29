package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
)

const maxOpenAPISourceSize = 20 << 20

func (a *app) chooseOpenAPIFile() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: mygo.FocusedWindow(), Title: "选择 OpenAPI 文档",
		Filters: []mygo.FileFilter{{Name: "OpenAPI JSON 或 YAML", Extensions: []string{"json", "yaml", "yml"}}},
	})
	if err != nil {
		a.message.Set(err.Error())
		return
	}
	if len(paths) > 0 {
		a.runOpenAPI(paths[0], "")
	}
}

func (a *app) runOpenAPI(source, targetID string) {
	source = strings.TrimSpace(source)
	if source == "" {
		a.message.Set(a.tr("请选择 OpenAPI 文件或输入文档 URL"))
		return
	}
	if a.selected.Peek() == "" {
		a.message.Set(a.tr("请先选择项目"))
		return
	}
	server, projectID := a.server, a.selected.Peek()
	ctx := ui.Current()
	go func() {
		document, _, err := loadOpenAPISource(source, server)
		if err != nil {
			ctx.Post(func() { a.message.Set(err.Error()) })
			return
		}
		dataResult, err := requestContext(context.Background(), server, http.MethodGet, "/projects/"+url.PathEscape(projectID)+"/http-data", nil)
		if err != nil {
			ctx.Post(func() { a.message.Set(err.Error()) })
			return
		}
		data, _ := dataResult["data"].(map[string]any)
		items := namedItemsFromJSON(text(data, "collections"))
		var current *namedItem
		if targetID != "" {
			for i := range items {
				if items[i].ID == targetID {
					current = &items[i]
					break
				}
			}
			if current == nil {
				ctx.Post(func() { a.message.Set(a.tr("目标集合已删除，请重新加载后再同步")) })
				return
			}
		}
		collection := map[string]any{}
		sourceInfo := map[string]any{"url": source}
		if current != nil {
			collection = current.Raw
			sourceInfo, _ = collection["openApiSource"].(map[string]any)
			if sourceInfo == nil {
				sourceInfo = map[string]any{"url": source}
			}
		}
		input := openAPISnapshot(collection, sourceInfo, document)
		input["sourceUrl"] = source
		input["preview"] = true
		preview, err := requestContext(context.Background(), server, http.MethodPost, "/http/openapi/import", input)
		if err != nil {
			ctx.Post(func() { a.message.Set(err.Error()) })
			return
		}
		detail := fmt.Sprintf(a.tr("总计 %v，新增 %v，更新 %v，移除 %v。"), preview["total"], preview["added"], preview["updated"], preview["removed"])
		choice, err := mygo.Dialog.Message(mygo.MessageOptions{
			Type: mygo.MessageQuestion, Title: "预览 OpenAPI 变更", Message: detail,
			Buttons: []string{"取消", "应用变更"}, CancelButton: 0, DefaultButton: 1,
		})
		if err != nil || choice.Button != 1 {
			return
		}
		delete(input, "preview")
		result, err := requestContext(context.Background(), server, http.MethodPost, "/http/openapi/import", input)
		if err != nil {
			ctx.Post(func() { a.message.Set(err.Error()) })
			return
		}
		if current == nil {
			name := filepath.Base(source)
			if info, ok := document["info"].(map[string]any); ok && text(info, "title") != "" {
				name = text(info, "title")
			}
			item := makeNamedItem(name, "collections")
			collection = item.Raw
			items = append(items, item)
		}
		collection = mergeOpenAPIResult(collection, sourceInfo, result)
		if current != nil {
			for i := range items {
				if items[i].ID == targetID {
					items[i].Raw = collection
					items[i].Name = text(collection, "name")
				}
			}
		} else {
			items[len(items)-1].Raw = collection
		}
		rows := make([]map[string]any, 0, len(items))
		for _, item := range items {
			rows = append(rows, item.Raw)
		}
		raw, err := json.Marshal(rows)
		if err != nil {
			ctx.Post(func() { a.message.Set(err.Error()) })
			return
		}
		base := "/projects/" + url.PathEscape(projectID)
		if _, err := requestContext(context.Background(), server, http.MethodPut, base+"/http-data/collections", map[string]string{"value": string(raw)}); err != nil {
			ctx.Post(func() { a.message.Set(err.Error()) })
			return
		}
		baseErr := error(nil)
		if baseURL := text(result, "baseUrl"); baseURL != "" {
			baseErr = saveOpenAPIBaseURL(server, base, data, baseURL)
		}
		ctx.Post(func() {
			if a.server != server || a.selected.Peek() != projectID {
				return
			}
			a.collections.Set(items)
			a.refreshProjectData()
			if baseErr != nil {
				a.message.Set(a.tr("OpenAPI 已应用，但 baseUrl 环境变量未保存：") + baseErr.Error())
				return
			}
			a.message.Set(fmt.Sprintf(a.tr("OpenAPI 已应用：新增 %v，更新 %v，移除 %v。"), result["added"], result["updated"], result["removed"]))
		})
	}()
}

func loadOpenAPISource(source, server string) (map[string]any, string, error) {
	var raw string
	baseURL := ""
	localRoot := ""
	parsed, parseErr := url.Parse(source)
	if parseErr == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Hostname() != "" {
		var err error
		raw, baseURL, err = readOpenAPIURL(source)
		if err != nil {
			return nil, "", err
		}
	} else {
		absolute, err := filepath.Abs(source)
		if err != nil {
			return nil, "", err
		}
		contents, err := readOpenAPIFile(absolute)
		if err != nil {
			return nil, "", err
		}
		raw, localRoot = contents, filepath.Dir(absolute)
		baseURL = (&url.URL{Scheme: "https", Host: "openapi.local", Path: "/" + filepath.Base(absolute)}).String()
	}
	references := map[string]string{}
	for len(references) <= 64 {
		result, err := requestContext(context.Background(), server, http.MethodPost, "/http/openapi/parse", map[string]any{
			"sourceDocument": raw, "documentBaseUrl": baseURL, "referenceDocuments": references,
		})
		if err != nil {
			return nil, "", err
		}
		if document, ok := result["document"].(map[string]any); ok {
			return document, baseURL, nil
		}
		missing, _ := result["missingReferences"].([]any)
		if len(missing) == 0 || len(references)+len(missing) > 64 {
			return nil, "", errors.New("OpenAPI 引用文件无效或超过 64 个")
		}
		for _, item := range missing {
			reference, ok := item.(string)
			if !ok || references[reference] != "" {
				return nil, "", fmt.Errorf("无法解析 OpenAPI 引用：%v", item)
			}
			if localRoot != "" {
				contents, err := readLocalOpenAPIReference(localRoot, reference)
				if err != nil {
					return nil, "", err
				}
				references[reference] = contents
			} else {
				contents, _, err := readOpenAPIURL(reference)
				if err != nil {
					return nil, "", err
				}
				references[reference] = contents
			}
		}
	}
	return nil, "", errors.New("OpenAPI 引用文件超过 64 个")
}

func readOpenAPIFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	contents, err := io.ReadAll(io.LimitReader(file, maxOpenAPISourceSize+1))
	if err != nil {
		return "", err
	}
	if len(contents) > maxOpenAPISourceSize {
		return "", errors.New("OpenAPI 文档超过 20 MB")
	}
	return string(contents), nil
}

func readLocalOpenAPIReference(root, reference string) (string, error) {
	u, err := url.Parse(reference)
	if err != nil || u.Host != "openapi.local" || u.Scheme != "https" {
		return "", errors.New("本地 OpenAPI 引用必须位于所选文档目录中")
	}
	relative := filepath.Clean(filepath.FromSlash(strings.TrimPrefix(u.Path, "/")))
	if relative == "." || filepath.IsAbs(relative) || strings.HasPrefix(relative, ".."+string(filepath.Separator)) || relative == ".." {
		return "", errors.New("本地 OpenAPI 引用必须位于所选文档目录中")
	}
	return readOpenAPIFile(filepath.Join(root, relative))
}

func readOpenAPIURL(address string) (string, string, error) {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Hostname() == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.User != nil {
		return "", "", errors.New("OpenAPI URL 必须使用 HTTP 或 HTTPS")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", "", err
	}
	request.Header.Set("Accept", "application/json, application/yaml, text/yaml, text/plain")
	response, err := (&http.Client{Timeout: 30 * time.Second}).Do(request)
	if err != nil {
		return "", "", err
	}
	defer response.Body.Close()
	if response.StatusCode/100 != 2 {
		return "", "", fmt.Errorf("OpenAPI 文档请求失败：%s", response.Status)
	}
	contents, err := io.ReadAll(io.LimitReader(response.Body, maxOpenAPISourceSize+1))
	if err != nil {
		return "", "", err
	}
	if len(contents) > maxOpenAPISourceSize {
		return "", "", errors.New("OpenAPI 文档超过 20 MB")
	}
	baseURL := address
	if response.Request != nil && response.Request.URL != nil {
		baseURL = response.Request.URL.String()
	}
	return string(contents), baseURL, nil
}

func saveOpenAPIBaseURL(server, base string, data map[string]any, value string) error {
	var environments []map[string]any
	if raw := text(data, "environments"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &environments); err != nil {
			return err
		}
	}
	active := text(data, "active-environment")
	var selected map[string]any
	for _, environment := range environments {
		if text(environment, "id") == active {
			selected = environment
		}
	}
	if selected == nil {
		selected = map[string]any{"id": uuid.NewString(), "name": "开发环境", "variables": []any{}, "sendLocation": "server"}
		environments = append(environments, selected)
		active = text(selected, "id")
	}
	variables := objects(selected["variables"])
	found := false
	for _, variable := range variables {
		if text(variable, "key") == "baseUrl" {
			variable["value"] = value
			variable["enabled"] = true
			found = true
		}
	}
	if !found {
		variables = append(variables, map[string]any{"id": uuid.NewString(), "key": "baseUrl", "value": value, "enabled": true, "description": ""})
	}
	selected["variables"] = variables
	raw, err := json.Marshal(environments)
	if err != nil {
		return err
	}
	if _, err = requestContext(context.Background(), server, http.MethodPut, base+"/http-data/environments", map[string]string{"value": string(raw)}); err != nil {
		return err
	}
	_, err = requestContext(context.Background(), server, http.MethodPut, base+"/http-data/active-environment", map[string]string{"value": active})
	return err
}
