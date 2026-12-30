package desktop

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
	"github.com/waite1x/mocker/internal/mockapi"
)

func (a *app) sendRequest(d *requestDraft) {
	if d.Sending.Peek() {
		return
	}
	input, ok := a.prepareRequest(d)
	if !ok {
		return
	}
	if a.selected.Peek() != "" && strings.TrimSpace(d.Name.Peek()) != "" {
		a.saveRequestToCollection()
	}
	projectID, server := a.selected.Peek(), a.server
	sendLocation := a.sendLocation.Peek()
	requestCtx, cancel := context.WithCancel(context.Background())
	if previous := a.requestCancels[d.ID]; previous != nil {
		previous()
	}
	a.requestCancels[d.ID] = cancel
	d.SendSeq++
	sequence := d.SendSeq
	d.Sending.Set(true)
	uiContext := ui.Current()
	go func() {
		var response mockapi.HTTPResponse
		var err error
		if sendLocation == "server" {
			if server == "" {
				err = fmt.Errorf("当前服务不可用")
			} else {
				var result map[string]any
				result, err = requestContext(requestCtx, server, http.MethodPost, "/http/execute", input)
				if err == nil {
					encoded, encodeErr := json.Marshal(result)
					if encodeErr != nil {
						err = encodeErr
					} else {
						err = json.Unmarshal(encoded, &response)
					}
				}
			}
		} else {
			response, err = mockapi.ExecuteHTTP(requestCtx, input)
		}
		uiContext.Post(func() {
			if d.SendSeq != sequence {
				return
			}
			delete(a.requestCancels, d.ID)
			d.Sending.Set(false)
			if err != nil {
				if !errors.Is(err, context.Canceled) {
					a.message.Set(err.Error())
				}
				return
			}
			d.ResponseBody.Set(response.Body)
			d.ResponseDisplay.Set(prettyResponse(response.Body))
			d.ResponseRaw.Set(false)
			d.ResponseInfo.Set(fmt.Sprintf(a.tr("%d %s"), response.Status, response.StatusText))
			d.ResponseFinalURL.Set(response.FinalURL)
			d.ResponseSize.Set(response.Size)
			d.ResponseDuration.Set(response.DurationMs)
			d.ResponseTruncated.Set(response.Truncated)
			d.ResponseHeaders.Set(responseHeaderPairs(response.Headers))
			a.message.Set(a.tr(""))
			a.saveRequestHistory(server, projectID, sendLocation, d, input, response)
		})
	}()
}

func (a *app) cancelRequest(d *requestDraft) {
	if cancel := a.requestCancels[d.ID]; cancel != nil {
		d.SendSeq++
		cancel()
		delete(a.requestCancels, d.ID)
		d.Sending.Set(false)
	}
}

func responseHeaderPairs(headers map[string]string) []*requestPair {
	keys := make([]string, 0, len(headers))
	for key := range headers {
		keys = append(keys, key)
	}
	slices.SortFunc(keys, strings.Compare)
	pairs := make([]*requestPair, 0, len(keys))
	for _, key := range keys {
		pair := newRequestPair()
		pair.Key.Set(key)
		pair.Value.Set(headers[key])
		pair.Enabled.Set(false)
		pairs = append(pairs, pair)
	}
	return pairs
}

func (a *app) effectiveRequestAuth(d *requestDraft) (authType, authValue, authPassword, apiKeyName, apiKeyValue, apiKeyPlace string, headers map[string]string) {
	authType, authValue, authPassword = d.AuthType.Peek(), d.AuthValue.Peek(), d.AuthPassword.Peek()
	apiKeyName, apiKeyValue, apiKeyPlace = d.APIKeyName.Peek(), d.APIKeyValue.Peek(), d.APIKeyPlace.Peek()
	headers = map[string]string{}
	for _, collection := range a.collections.Peek() {
		if collection.ID != d.CollectionID.Peek() {
			continue
		}
		settings, _ := collection.Raw["settings"].(map[string]any)
		for _, row := range objects(settings["headers"]) {
			if boolean(row["enabled"]) && text(row, "key") != "" {
				setHeader(headers, text(row, "key"), text(row, "value"))
			}
		}
		if authType == "inherit" {
			auth, _ := settings["auth"].(map[string]any)
			authType = defaultString(text(auth, "type"), "none")
			authValue, authPassword = text(auth, "authValue"), text(auth, "authPassword")
			apiKeyName, apiKeyValue = text(auth, "apiKeyName"), text(auth, "apiKeyValue")
			apiKeyPlace = defaultString(text(auth, "apiKeyLocation"), "header")
		}
		break
	}
	if authType == "inherit" {
		authType = "none"
	}
	return
}

func setHeader(headers map[string]string, name, value string) {
	for key := range headers {
		if strings.EqualFold(key, name) {
			delete(headers, key)
		}
	}
	headers[name] = value
}

func expandVariables(value string, variables []map[string]any) string {
	for _, variable := range variables {
		if boolean(variable["enabled"]) && text(variable, "key") != "" {
			value = strings.ReplaceAll(value, "{{"+text(variable, "key")+"}}", text(variable, "value"))
		}
	}
	return value
}

func (a *app) saveRequestHistory(server, projectID, sendLocation string, d *requestDraft, input mockapi.HTTPRequest, response mockapi.HTTPResponse) {
	if projectID == "" {
		return
	}
	base := "/projects/" + url.PathEscape(projectID)
	a.asyncAt(server, http.MethodGet, base+"/http-data", nil, func(result map[string]any, err error) {
		if err != nil {
			a.message.Set(a.tr("请求已完成，但无法读取历史：") + err.Error())
			return
		}
		data, _ := result["data"].(map[string]any)
		var entries []any
		if raw := text(data, "history"); raw != "" {
			_ = json.Unmarshal([]byte(raw), &entries)
		}
		historyInput := input
		historyInput.BodyBase64 = ""
		for i := range historyInput.FormData {
			historyInput.FormData[i].FileBase64 = ""
		}
		encodedExecution, _ := json.Marshal(struct {
			mockapi.HTTPRequest
			SendLocation string `json:"sendLocation"`
		}{HTTPRequest: historyInput, SendLocation: sendLocation})
		var execution map[string]any
		_ = json.Unmarshal(encodedExecution, &execution)
		entry := map[string]any{
			"id": uuid.NewString(), "request": map[string]any{
				"name": d.Name.Peek(), "description": d.Description.Peek(), "pathParams": serializePairs(d.PathParams.Peek()), "method": d.Method.Peek(), "url": d.URL.Peek(), "body": d.Body.Peek(), "bodyMode": d.BodyMode.Peek(), "bodyFileName": d.BodyFileName.Peek(), "bodyContentType": d.BodyType.Peek(), "formParams": serializePairs(d.FormData.Peek()),
				"headers": serializePairs(d.Headers.Peek()), "params": serializePairs(d.Params.Peek()), "auth": d.AuthType.Peek(),
				"authValue": d.AuthValue.Peek(), "authPassword": d.AuthPassword.Peek(), "apiKeyName": d.APIKeyName.Peek(), "apiKeyValue": d.APIKeyValue.Peek(), "apiKeyLocation": d.APIKeyPlace.Peek(),
			}, "execution": execution, "response": response, "createdAt": time.Now().UTC().Format(time.RFC3339Nano),
		}
		entries = append([]any{entry}, entries...)
		if len(entries) > 100 {
			entries = entries[:100]
		}
		raw, marshalErr := json.Marshal(entries)
		if marshalErr != nil {
			a.message.Set(marshalErr.Error())
			return
		}
		a.asyncAt(server, http.MethodPut, base+"/http-data/history", map[string]string{"value": string(raw)}, func(_ map[string]any, saveErr error) {
			if saveErr != nil {
				a.message.Set(a.tr("请求已完成，但历史保存失败：") + saveErr.Error())
			} else if a.selected.Peek() == projectID {
				a.clientHistory.Set(historyItemsFromJSON(string(raw)))
			}
		})
	})
}

func (a *app) prepareRequest(d *requestDraft) (mockapi.HTTPRequest, bool) {
	address := expandVariables(strings.TrimSpace(d.URL.Peek()), a.variables.Peek())
	address = mapPathParams(address, func(key string) string {
		for _, row := range d.PathParams.Peek() {
			if row.Key.Peek() == key && row.Enabled.Peek() {
				return expandVariables(row.Value.Peek(), a.variables.Peek())
			}
		}
		return ""
	})
	if address == "" {
		a.message.Set(a.tr("请输入请求 URL"))
		return mockapi.HTTPRequest{}, false
	}
	u, err := url.ParseRequestURI(address)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		a.message.Set(a.tr("请输入有效的 HTTP(S) URL"))
		return mockapi.HTTPRequest{}, false
	}
	method := d.Method.Peek()
	authType, authValue, authPassword, apiKeyName, apiKeyValue, apiKeyPlace, sharedHeaders := a.effectiveRequestAuth(d)
	params := url.Values{}
	for _, pair := range d.Params.Peek() {
		if pair.Enabled.Peek() && strings.TrimSpace(pair.Key.Peek()) != "" {
			params.Add(expandVariables(pair.Key.Peek(), a.variables.Peek()), expandVariables(pair.Value.Peek(), a.variables.Peek()))
		}
	}
	if authType == "api-key" && apiKeyPlace == "query" && strings.TrimSpace(apiKeyName) != "" {
		params.Set(expandVariables(apiKeyName, a.variables.Peek()), expandVariables(apiKeyValue, a.variables.Peek()))
	}
	parsed, _ := url.Parse(address)
	query := parsed.Query()
	for key, values := range params {
		query.Del(key)
		for _, value := range values {
			query.Add(key, value)
		}
	}
	parsed.RawQuery = query.Encode()
	headers := map[string]string{}
	for key, value := range sharedHeaders {
		setHeader(headers, key, expandVariables(value, a.variables.Peek()))
	}
	for _, pair := range d.Headers.Peek() {
		if pair.Enabled.Peek() && strings.TrimSpace(pair.Key.Peek()) != "" {
			setHeader(headers, pair.Key.Peek(), expandVariables(pair.Value.Peek(), a.variables.Peek()))
		}
	}
	switch authType {
	case "bearer":
		setHeader(headers, "Authorization", "Bearer "+expandVariables(authValue, a.variables.Peek()))
	case "basic":
		credentials := authValue + ":" + authPassword
		setHeader(headers, "Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(expandVariables(credentials, a.variables.Peek()))))
	case "api-key":
		if apiKeyPlace == "header" && strings.TrimSpace(apiKeyName) != "" {
			setHeader(headers, apiKeyName, expandVariables(apiKeyValue, a.variables.Peek()))
		}
	}
	bodyMode := d.BodyMode.Peek()
	body := expandVariables(d.Body.Peek(), a.variables.Peek())
	formData := []mockapi.FormField{}
	bodyBase64 := ""
	bodyContentType := ""
	switch bodyMode {
	case "none":
		body, bodyMode = "", "raw"
	case "form-data":
		for _, field := range d.FormData.Peek() {
			if field.Enabled.Peek() && strings.TrimSpace(field.Key.Peek()) != "" {
				row := mockapi.FormField{Key: expandVariables(field.Key.Peek(), a.variables.Peek()), Value: expandVariables(field.Value.Peek(), a.variables.Peek())}
				if field.FieldType.Peek() == "file" {
					fileName, contentType, encoded, err := fileField(field)
					if err != nil {
						a.message.Set(err.Error())
						return mockapi.HTTPRequest{}, false
					}
					row.IsFile, row.FileName, row.FileContentType, row.FileBase64 = true, fileName, contentType, encoded
				}
				formData = append(formData, row)
			}
		}
	case "json", "xml", "text":
		if headers["Content-Type"] == "" {
			headers["Content-Type"] = map[string]string{"json": "application/json", "xml": "application/xml; charset=utf-8", "text": "text/plain; charset=utf-8"}[bodyMode]
		}
		bodyMode = "raw"
	case "urlencoded", "form-urlencoded":
		form := url.Values{}
		for _, field := range d.FormData.Peek() {
			if field.Enabled.Peek() && strings.TrimSpace(field.Key.Peek()) != "" {
				form.Add(expandVariables(field.Key.Peek(), a.variables.Peek()), expandVariables(field.Value.Peek(), a.variables.Peek()))
			}
		}
		body, bodyMode = form.Encode(), "raw"
		if _, ok := headers["Content-Type"]; !ok {
			headers["Content-Type"] = "application/x-www-form-urlencoded"
		}
	case "binary":
		body = ""
		bodyBase64, bodyContentType = d.BodyBase64.Peek(), d.BodyType.Peek()
		if bodyBase64 == "" {
			a.message.Set(a.tr("请选择二进制正文文件"))
			return mockapi.HTTPRequest{}, false
		}
	}
	input := mockapi.HTTPRequest{Method: method, URL: parsed.String(), Headers: headers, Body: body, BodyMode: bodyMode, BodyBase64: bodyBase64, BodyContentType: bodyContentType, FormData: formData}

	return input, true
}

func (a *app) copyCurl(d *requestDraft) {
	input, ok := a.prepareRequest(d)
	if !ok {
		return
	}
	ui.Current().WriteClipboard(curlCommand(input, d.BodyFileName.Peek()))
	a.message.Set(a.tr("已复制 cURL"))
}

func curlCommand(input mockapi.HTTPRequest, file string) string {
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }
	args := []string{"curl", "-X", quote(input.Method)}
	for _, k := range slices.Sorted(maps.Keys(input.Headers)) {
		if input.BodyMode == "form-data" && strings.EqualFold(k, "Content-Type") {
			continue
		}
		args = append(args, "-H", quote(k+": "+input.Headers[k]))
	}
	switch input.BodyMode {
	case "binary":
		args = append(args, "--data-binary", quote("@"+file))
	case "form-data":
		for _, f := range input.FormData {
			if f.IsFile {
				args = append(args, "-F", quote(f.Key+"=@"+f.FileName))
			} else {
				args = append(args, "--form-string", quote(f.Key+"="+f.Value))
			}
		}
	default:
		if input.Body != "" {
			args = append(args, "--data-raw", quote(input.Body))
		}
	}
	return strings.Join(append(args, "--url", quote(input.URL)), " ")
}

func syncQuery(d *requestDraft) {
	before, fragment, hash := strings.Cut(d.URL.Peek(), "#")
	base, query, ok := strings.Cut(before, "?")
	if !ok {
		return
	}
	if hash {
		base += "#" + fragment
	}
	var rows []*requestPair
	for _, part := range strings.Split(query, "&") {
		if part == "" {
			continue
		}
		k, v, _ := strings.Cut(part, "=")
		key, err := url.QueryUnescape(k)
		if err != nil {
			return
		}
		value, err := url.QueryUnescape(v)
		if err != nil {
			return
		}
		pair := newRequestPair()
		pair.Key.Set(key)
		pair.Value.Set(value)
		rows = append(rows, pair)
	}
	d.URL.Set(base)
	d.Params.Set(rows)
}
