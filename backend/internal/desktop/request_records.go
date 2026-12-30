package desktop

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/google/uuid"
)

func (a *app) openSavedRequest(collectionID string, raw map[string]any) {
	for _, tab := range a.tabs.Peek() {
		if tab.SavedID != "" && tab.SavedID == text(raw, "id") && tab.CollectionID.Peek() == collectionID {
			a.selectRequestTab(tab)
			return
		}
	}
	d := newRequestDraft(text(raw, "name"))
	d.Description.Set(text(raw, "description"))
	d.Method.Set(text(raw, "method"))
	d.URL.Set(text(raw, "url"))
	d.PathParams.Set(requestPairsFrom(raw["pathParams"]))
	d.syncPathParams()
	d.Body.Set(text(raw, "body"))
	d.BodyMode.Set(defaultString(text(raw, "bodyMode"), "raw"))
	d.BodyFileName.Set(text(raw, "bodyFileName"))
	d.BodyType.Set(defaultString(text(raw, "bodyContentType"), "application/octet-stream"))
	d.FormData.Set(requestPairsFrom(raw["formParams"]))
	d.AuthType.Set(defaultString(text(raw, "auth"), "inherit"))
	d.AuthValue.Set(text(raw, "authValue"))
	d.AuthPassword.Set(text(raw, "authPassword"))
	d.APIKeyName.Set(text(raw, "apiKeyName"))
	d.APIKeyValue.Set(text(raw, "apiKeyValue"))
	d.APIKeyPlace.Set(defaultString(text(raw, "apiKeyLocation"), "header"))
	d.CollectionID.Set(collectionID)
	d.SavedID = text(raw, "id")
	d.Headers.Set(requestPairsFrom(raw["headers"]))
	d.Params.Set(requestPairsFrom(raw["params"]))
	rows := append(slices.Clone(a.tabs.Peek()), d)
	a.tabs.Set(rows)
	a.selectRequestTab(d)
	a.page.Set("client")
}

func (a *app) openHistoryRequest(entry map[string]any) {
	request, _ := entry["request"].(map[string]any)
	d := newRequestDraft(defaultString(text(request, "name"), "历史请求"))
	d.Description.Set(text(request, "description"))
	d.Method.Set(defaultString(text(request, "method"), "GET"))
	d.URL.Set(text(request, "url"))
	d.PathParams.Set(requestPairsFrom(request["pathParams"]))
	d.syncPathParams()
	d.Body.Set(text(request, "body"))
	d.BodyMode.Set(defaultString(text(request, "bodyMode"), "raw"))
	d.BodyFileName.Set(text(request, "bodyFileName"))
	d.BodyType.Set(defaultString(text(request, "bodyContentType"), "application/octet-stream"))
	d.FormData.Set(requestPairsFrom(request["formParams"]))
	d.AuthType.Set(defaultString(text(request, "auth"), "inherit"))
	d.AuthValue.Set(text(request, "authValue"))
	d.AuthPassword.Set(text(request, "authPassword"))
	d.APIKeyName.Set(text(request, "apiKeyName"))
	d.APIKeyValue.Set(text(request, "apiKeyValue"))
	d.APIKeyPlace.Set(defaultString(text(request, "apiKeyLocation"), "header"))
	d.Headers.Set(requestPairsFrom(request["headers"]))
	d.Params.Set(requestPairsFrom(request["params"]))
	if response, ok := entry["response"].(map[string]any); ok {
		a.restoreResponse(d, response)
	}
	a.tabs.Set(append(slices.Clone(a.tabs.Peek()), d))
	a.selectRequestTab(d)
	a.clientPanel.Set(1)
}

func (a *app) restoreResponse(d *requestDraft, response map[string]any) {
	body := text(response, "body")
	d.ResponseBody.Set(body)
	d.ResponseDisplay.Set(prettyResponse(body))
	d.ResponseRaw.Set(false)
	d.ResponseInfo.Set(fmt.Sprintf(a.tr("%d %s"), intValue(response["status"]), text(response, "statusText")))
	d.ResponseFinalURL.Set(text(response, "finalUrl"))
	d.ResponseSize.Set(int64Value(response["size"]))
	d.ResponseDuration.Set(int64Value(response["durationMs"]))
	d.ResponseTruncated.Set(boolean(response["truncated"]))
	if headers, ok := response["headers"].(map[string]any); ok {
		values := make(map[string]string, len(headers))
		for name, value := range headers {
			values[name] = fmt.Sprint(value)
		}
		d.ResponseHeaders.Set(responseHeaderPairs(values))
	}
}

func (a *app) clearClientHistory() {
	if a.selected.Peek() == "" {
		return
	}
	a.async(http.MethodPut, a.base()+"/http-data/history", map[string]string{"value": "[]"}, func(_ map[string]any, err error) {
		a.message.Set(errText(err, a.tr("HTTP 请求历史已清空")))
		if err == nil {
			a.clientHistory.Set(nil)
			a.historyPage.Set(1)
		}
	})
}

func requestPairsFrom(raw any) []*requestPair {
	rows := make([]*requestPair, 0)
	for _, item := range objects(raw) {
		row := newRequestPair()
		row.ID = defaultString(text(item, "id"), uuid.NewString())
		row.Key.Set(text(item, "key"))
		row.Value.Set(text(item, "value"))
		row.Enabled.Set(boolean(item["enabled"]))
		row.FieldType.Set(defaultString(text(item, "fieldType"), "text"))
		row.FileName.Set(text(item, "fileName"))
		row.FileContentType.Set(defaultString(text(item, "fileContentType"), "application/octet-stream"))
		row.FileBase64.Set(text(item, "fileBase64"))
		if _, ok := item["enabled"]; !ok {
			row.Enabled.Set(true)
		}
		rows = append(rows, row)
	}
	return rows
}

func (a *app) deleteSavedRequest(collectionID, requestID string) {
	items := slices.Clone(a.collections.Peek())
	for i := range items {
		if items[i].ID != collectionID {
			continue
		}
		rows := objects(items[i].Raw["requests"])
		filtered := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			if text(row, "id") != requestID {
				filtered = append(filtered, row)
			}
		}
		items[i].Raw["requests"] = filtered
	}
	a.persistNamedItems("collections", items)
}

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
