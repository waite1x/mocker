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
		ui.Dynamic(func() {
			if a.collapseLibrary.Get() {
				ui.Dialog(a.clientDrawer, func(box ui.Element) { box.Style(s.Width(350), s.Height(500)).Children(a.clientLibrary) })
				a.requestTabsView()
				return
			}
			ui.Split(a.clientSidebar, a.clientLibrary, a.requestTabsView).Gap(8).Reset(288).Limits(ui.SplitLimits{FirstMin: 240, SecondMin: 400}).Style(frame)
		})
	})
}

func (a *app) clientLibrary() {
	ui.Column().Style(panel, s.Height(s.Fill), s.MinHeight(0), s.Padding(8)).Children(func() {
		ui.Row().Style(actionRow, s.Gap(3)).Children(func() {
			ui.Tabs(a.clientPanel, a.tr("集合"), a.tr("历史记录"))
			ui.Spacer()
			ui.Dynamic(func() {
				if a.clientPanel.Get() == 0 {
					a.collectionMenu()
				} else {
					ui.Button("×").Label(a.tr("清空")).Disabled(func() bool { return len(a.clientHistory.Get()) == 0 }).OnClick(func() { a.historyClearOpen.Set(true) })
				}
			})
		})
		ui.TabPanels(a.clientPanel, a.collectionsView, a.clientHistoryView).Style(field, s.Grow(1), s.MinHeight(0))
	})
}

func (a *app) addRequestTab() {
	d := newRequestDraft(a.tr("新请求"))
	rows := append(slices.Clone(a.tabs.Peek()), d)
	a.tabs.Set(rows)
	a.selectRequestTab(d)
}

func (a *app) closeRequestTab(d *requestDraft) {
	a.closeRequestTabs(d, "one")
}

func (a *app) requestEditor(d *requestDraft) {
	box := ui.Column().Style(field, s.Grow(1), s.MinHeight(0))
	size := box.Size()
	box.Children(func() {
		ui.DynamicOn(func() int {
			if d.ResponseInfo.Get() == "" {
				return 0
			}
			if size.Get().Width >= 760 {
				return 2
			}
			return 1
		}, func(mode int) {
			form := func() { a.requestForm(d) }
			response := func() { a.requestResponse(d) }
			switch mode {
			case 0:
				form()
			case 1:
				ui.SplitVerticalPercent(d.SplitSize, form, response).Reset(56).Limits(ui.SplitLimits{FirstMin: 244, SecondMin: 160}).Style(frame)
			case 2:
				ui.SplitPercent(d.SplitSize, form, response).Reset(56).Limits(ui.SplitLimits{FirstMin: 370, SecondMin: 280}).Style(frame)
			}
		})
	})
}

func (a *app) requestBodyEditor(d *requestDraft) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.Gap(8))).Children(func() {
		ui.SelectNamed(d.BodyMode, []string{"none", "json", "xml", "text", "raw", "form-data", "form-urlencoded", "binary"}, a.option).Label(a.tr("正文类型")).Style(s.Width(200))
		ui.Dynamic(func() {
			switch d.BodyMode.Get() {
			case "form-data":
				a.requestFormFields(d, false)
			case "urlencoded", "form-urlencoded":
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
	if headers {
		a.requestPairsFor(d.Headers, "请求头")
		return
	}
	ui.ScrollView().Style(field, s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(field, s.Gap(8)).Children(func() {
			ui.Text(a.tr("路径参数")).Style(s.FontWeight(s.Medium))
			ui.Show(func() bool { return len(d.PathParams.Get()) == 0 }, func() {
				ui.Text(a.tr("在 URL 路径中添加 {name} 这样的变量后，会在这里自动列出。")).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(12))
			})
			ui.Table(d.PathParams, func(p *requestPair) string { return p.ID }, []ui.TableColumn{{Title: a.tr("启用"), Width: 76}, {Title: a.tr("路径参数")}, {Title: a.tr("值")}}, func(p *requestPair, col int) {
				switch col {
				case 0:
					ui.Checkbox(p.Enabled, "")
				case 1:
					ui.TextInput(p.Key).ReadOnly(true).Style(tableControl)
				case 2:
					ui.TextInput(p.Value).Placeholder(a.tr("值")).Style(tableControl)
				}
			}).RowHeight(editableTableRowHeight).Style(field, tableContentHeight(func() int { return len(d.PathParams.Get()) }))
			a.requestPairsFor(d.Params, "查询参数")
		})
	})
}

func (a *app) requestPairsFor(pairs *ui.Signal[[]*requestPair], label string) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.Gap(6))).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
			ui.Text(a.tr(label)).Style(s.FontWeight(s.Medium))
			ui.Spacer()
			ui.Button(a.tr("添加")).OnClick(func() {
				items := append(slices.Clone(pairs.Peek()), newRequestPair())
				pairs.Set(items)
			})
		})
		ui.Table(pairs, func(item *requestPair) string { return item.ID }, []ui.TableColumn{
			{Title: a.tr("启用"), Width: 76}, {Title: a.tr("键")}, {Title: a.tr("值")}, {Title: a.tr("操作"), Width: 74, Fixed: true},
		}, func(item *requestPair, col int) {
			switch col {
			case 0:
				ui.Checkbox(item.Enabled, "")
			case 1:
				ui.TextInput(item.Key).Placeholder(a.tr("键")).Style(tableControl)
			case 2:
				ui.TextInput(item.Value).Placeholder(a.tr("值")).Style(tableControl)
			case 3:
				ui.Button(a.tr("删除")).OnClick(func() { pairs.Set(filterPairs(pairs.Peek(), item.ID)) })
			}
		}).RowHeight(editableTableRowHeight).Style(s.Width(s.Fill), tableContentHeight(func() int { return len(pairs.Get()) }))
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
	if strings.TrimSpace(d.Name.Peek()) == "" {
		a.message.Set(a.tr("请输入请求名称"))
		return
	}
	collectionID := d.CollectionID.Peek()
	if collectionID == "" {
		collectionID = a.collectionFolderTarget.Peek()
	}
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
		items = append(items, makeNamedItem(a.tr("请求"), "collections"))
		selected = &items[len(items)-1]
	}
	rows := objects(selected.Raw["requests"])
	requestID := d.SavedID
	if requestID == "" {
		requestID = uuid.NewString()
	}
	input := map[string]any{
		"description": d.Description.Peek(), "pathParams": serializePairs(d.PathParams.Peek()), "id": requestID, "name": strings.TrimSpace(d.Name.Peek()), "method": d.Method.Peek(), "url": d.URL.Peek(),
		"headers": serializePairs(d.Headers.Peek()), "params": serializePairs(d.Params.Peek()), "auth": d.AuthType.Peek(),
		"authValue": d.AuthValue.Peek(), "authPassword": d.AuthPassword.Peek(), "apiKeyName": d.APIKeyName.Peek(),
		"apiKeyValue": d.APIKeyValue.Peek(), "apiKeyLocation": d.APIKeyPlace.Peek(), "bodyMode": d.BodyMode.Peek(), "body": d.Body.Peek(),
		"formParams": serializePairs(d.FormData.Peek()), "bodyFileName": d.BodyFileName.Peek(), "bodyContentType": d.BodyType.Peek(),
		"savedAt": time.Now().UTC().Format(time.RFC3339Nano),
	}
	updated := false
	for i := range rows {
		if text(rows[i], "id") == requestID {
			for k, v := range rows[i] {
				if _, ok := input[k]; !ok {
					input[k] = v
				}
			}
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
