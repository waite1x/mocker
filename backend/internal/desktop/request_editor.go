package desktop

import (
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
)

func (a *app) clientView() {
	ui.Column().Style(content).Children(func() {
		ui.Tabs(a.clientPanel, a.tr("请求"), a.tr("发送历史"))
		ui.Dynamic(func() {
			if a.clientPanel.Get() == 1 {
				a.clientHistoryView()
			} else {
				a.requestTabsView()
			}
		})
		a.statusLine()
	})
}

func (a *app) addRequestTab() {
	d := newRequestDraft("新请求")
	rows := append(slices.Clone(a.tabs.Peek()), d)
	a.tabs.Set(rows)
	a.selectRequestTab(d)
}

func (a *app) closeRequestTab(d *requestDraft) {
	a.closeRequestTabs(d, "one")
}

func (a *app) requestEditor(d *requestDraft) {
	ui.Dynamic(func() {
		if a.compact.Get() {
			ui.SplitVerticalPercent(d.SplitSize, func() { a.requestForm(d) }, func() { a.requestResponse(d) }).
				Reset(58).Limits(ui.SplitLimits{FirstMin: 230, SecondMin: 180}).
				Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)))
			return
		}
		ui.SplitPercent(d.SplitSize, func() { a.requestForm(d) }, func() { a.requestResponse(d) }).
			Reset(50).Limits(ui.SplitLimits{FirstMin: 300, SecondMin: 280}).
			Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)))
	})
}

func (a *app) requestBodyEditor(d *requestDraft) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.Gap(8))).Children(func() {
		ui.SelectNamed(d.BodyMode, []string{"none", "raw", "form-data", "urlencoded", "binary"}, a.option).Label(a.tr("正文类型")).Style(s.Width(200))
		ui.Dynamic(func() {
			switch d.BodyMode.Get() {
			case "form-data":
				a.requestFormFields(d, false)
			case "urlencoded":
				a.requestFormFields(d, true)
			case "binary":
				a.requestBinaryBody(d)
			case "none":
				ui.Text(a.tr("此请求不发送正文")).Style(s.TextColor(s.Palette.TextMuted))
			default:
				ui.TextArea(d.Body).Placeholder(a.tr("请求正文")).Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(120)))
			}
		})
	})
}

func (a *app) requestPairs(d *requestDraft, headers bool) {
	pairs := d.Params
	label := "参数"
	if headers {
		pairs, label = d.Headers, "请求头"
	}
	a.requestPairsFor(pairs, label)
}

func (a *app) requestPairsFor(pairs *ui.Signal[[]*requestPair], label string) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.Gap(6))).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
			ui.Text(label).Style(s.FontWeight(s.Medium))
			ui.Spacer()
			ui.Button(a.tr("添加")).OnClick(func() {
				items := append(slices.Clone(pairs.Peek()), newRequestPair())
				pairs.Set(items)
			})
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.For(pairs, func(item *requestPair) string { return item.ID }, func(item *requestPair) {
				ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
					ui.Checkbox(item.Enabled, "启用")
					ui.TextInput(item.Key).Placeholder(a.tr("键")).Style(s.Grow(1))
					ui.TextInput(item.Value).Placeholder(a.tr("值")).Style(s.Grow(1))
					ui.Button(a.tr("删除")).OnClick(func() {
						pairs.Set(slices.DeleteFunc(slices.Clone(pairs.Peek()), func(v *requestPair) bool { return v.ID == item.ID }))
					})
				})
			})
		})
	})
}

func newRequestPair() *requestPair {
	return &requestPair{
		ID: uuid.NewString(), Key: ui.NewSignal(""), Value: ui.NewSignal(""), Enabled: ui.NewSignal(true),
		FieldType: ui.NewSignal("text"), FileName: ui.NewSignal(""), FileContentType: ui.NewSignal("application/octet-stream"), FileBase64: ui.NewSignal(""),
	}
}

func (a *app) requestAuth(d *requestDraft) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		ui.SelectNamed(d.AuthType, []string{"inherit", "none", "bearer", "basic", "api-key"}, a.option).Label(a.tr("授权类型")).Style(s.Width(200))
		ui.Dynamic(func() {
			switch d.AuthType.Get() {
			case "bearer":
				ui.TextInput(d.AuthValue).Placeholder(a.tr("Token")).Style(field)
			case "basic":
				ui.TextInput(d.AuthValue).Placeholder(a.tr("用户名")).Style(field)
				ui.TextInput(d.AuthPassword).Placeholder(a.tr("密码")).Style(field)
			case "api-key":
				ui.TextInput(d.APIKeyName).Placeholder(a.tr("参数名")).Style(field)
				ui.TextInput(d.APIKeyValue).Placeholder(a.tr("参数值")).Style(field)
				ui.SelectNamed(d.APIKeyPlace, []string{"header", "query"}, a.option).Label(a.tr("添加到")).Style(s.Width(180))
			}
		})
	})
}

func (a *app) saveRequestToCollection() {
	d := a.activeTab.Peek()
	if d == nil {
		return
	}
	collectionID := d.CollectionID.Peek()
	var selected *namedItem
	items := a.collections.Peek()
	for i := range items {
		if items[i].ID == collectionID {
			selected = &items[i]
			break
		}
	}
	if selected == nil && len(items) > 0 {
		selected = &items[0]
	}
	if selected == nil {
		a.message.Set(a.tr("请先创建请求集合"))
		return
	}
	rows := objects(selected.Raw["requests"])
	requestID := d.SavedID
	if requestID == "" {
		requestID = uuid.NewString()
	}
	input := map[string]any{
		"id": requestID, "name": strings.TrimSpace(d.Name.Peek()), "method": d.Method.Peek(), "url": d.URL.Peek(),
		"headers": serializePairs(d.Headers.Peek()), "params": serializePairs(d.Params.Peek()), "auth": d.AuthType.Peek(),
		"authValue": d.AuthValue.Peek(), "authPassword": d.AuthPassword.Peek(), "apiKeyName": d.APIKeyName.Peek(),
		"apiKeyValue": d.APIKeyValue.Peek(), "apiKeyLocation": d.APIKeyPlace.Peek(), "bodyMode": d.BodyMode.Peek(), "body": d.Body.Peek(),
		"formParams": serializePairs(d.FormData.Peek()), "bodyFileName": d.BodyFileName.Peek(), "bodyContentType": d.BodyType.Peek(),
		"savedAt": time.Now().UTC().Format(time.RFC3339Nano),
	}
	updated := false
	for i := range rows {
		if text(rows[i], "id") == requestID {
			rows[i] = input
			updated = true
		}
	}
	if !updated {
		rows = append(rows, input)
	}
	selected.Raw["requests"] = rows
	d.SavedID, _ = input["id"].(string)
	d.CollectionID.Set(selected.ID)
	a.persistNamedItems("collections", items)
}

func serializePairs(items []*requestPair) []map[string]any {
	rows := make([]map[string]any, 0, len(items))
	for _, item := range items {
		rows = append(rows, map[string]any{
			"id": item.ID, "key": item.Key.Peek(), "value": item.Value.Peek(), "enabled": item.Enabled.Peek(),
			"fieldType": item.FieldType.Peek(), "fileName": item.FileName.Peek(), "fileContentType": item.FileContentType.Peek(),
		})
	}
	return rows
}
