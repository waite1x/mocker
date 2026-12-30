package desktop

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
	"github.com/waite1x/mocker/internal/mockapi"
)

func (a *app) mocksView() {
	a.mockSaveCycle()
	a.mockLayout()
}

func (a *app) matchRows(label string, rows *ui.Signal[[]*matchDraft]) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(5))).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.Text(label).Style(s.FontWeight(s.Medium))
			ui.Spacer()
			ui.Button(a.tr("添加条件")).OnClick(func() { rows.Set(append(slices.Clone(rows.Peek()), newMatchDraft())) })
		})
		ui.Table(rows, func(row *matchDraft) string { return row.ID }, []ui.TableColumn{
			{Title: a.tr("字段")}, {Title: a.tr("匹配方式"), Width: 160}, {Title: a.tr("值")}, {Title: a.tr("操作"), Width: 74, Fixed: true},
		}, func(row *matchDraft, col int) {
			switch col {
			case 0:
				ui.TextInput(row.Key).Placeholder(a.tr("字段")).Style(tableControl)
			case 1:
				ui.SelectNamed(row.Operator, []string{"equals", "not_equals", "contains", "not_contains", "regex", "exists", "not_exists"}, a.option).Label(a.tr("匹配方式")).Style(tableControl)
			case 2:
				ui.TextInput(row.Value).Placeholder(a.tr("值")).Disabled(func() bool { return row.Operator.Get() == "exists" || row.Operator.Get() == "not_exists" }).Style(tableControl)
			case 3:
				ui.Button(a.tr("删除")).OnClick(func() {
					rows.Set(slices.DeleteFunc(slices.Clone(rows.Peek()), func(v *matchDraft) bool { return v.ID == row.ID }))
				})
			}
		}).RowHeight(editableTableRowHeight).Style(s.Width(s.Fill), tableContentHeight(func() int { return len(rows.Get()) }))
	})
}

func newMatchDraft() *matchDraft {
	return &matchDraft{ID: uuid.NewString(), Key: ui.NewSignal(""), Operator: ui.NewSignal("equals"), Value: ui.NewSignal("")}
}

func (a *app) newResponse(id string) { a.variantEndpoint.Set(id); a.createVariant() }
func (a *app) createVariant() {
	id := a.variantEndpoint.Peek()
	if id == "" {
		return
	}
	var folder *string
	for _, f := range a.folders.Peek() {
		if a.endpointTreeSelection.Peek() == "folder:"+f.ID && f.ResponseEndpointID != nil && *f.ResponseEndpointID == id {
			folder = &f.ID
		}
	}
	a.variantID.Set("")
	a.variantDetails.Set(mockapi.Variant{VariantInput: mockapi.VariantInput{FolderID: folder}})
	a.variantName.Set("默认响应")
	a.variantStatus.Set("200")
	a.variantEnabled.Set(true)
	a.variantType.Set("json")
	a.variantDelay.Set("0")
	a.variantBodyFormat.Set("json")
	a.variantBody.Set("{}")
	a.variantQuery.Set(nil)
	a.variantMatches.Set(nil)
	a.variantBodyRules.Set(nil)
	a.variantHeaders.Set(nil)
	a.variantFolder.Set("")
	if folder != nil {
		a.variantFolder.Set(*folder)
	}
	a.setMockSelection("new-response")
	a.treeMoveType.Set("")
	a.startEditor()
}

func (a *app) loadVariant(endpointID, variantID string) {
	if endpointID == "" || variantID == "" {
		return
	}
	a.fetchMockDetail("variant:"+variantID, a.base()+"/endpoints/"+url.PathEscape(endpointID)+"/variants/"+url.PathEscape(variantID), func(result map[string]any) error {
		// VariantInput implements UnmarshalJSON, so decoding the embedded type
		// directly would discard the surrounding variant and endpoint IDs.
		variant := mockapi.Variant{ID: variantID, EndpointID: endpointID}
		raw, err := json.Marshal(result["data"])
		if err == nil {
			err = json.Unmarshal(raw, &variant.VariantInput)
		}
		if err != nil {
			return err
		}
		a.endpointEditingID.Set("")
		a.variantEndpoint.Set(endpointID)
		a.setVariantParent(endpointID, variantID)
		a.variantFolder.Set("")
		if variant.FolderID != nil {
			a.variantFolder.Set(*variant.FolderID)
		}
		a.variantDetails.Set(variant)
		a.variantID.Set(variant.ID)
		a.variantName.Set(variant.Name)
		a.variantStatus.Set(strconv.Itoa(variant.Status))
		a.variantBody.Set(variant.ResponseBody)
		a.variantEnabled.Set(variant.Enabled)
		a.variantDelay.Set(strconv.Itoa(variant.DelayMs))
		a.variantType.Set(defaultString(variant.ResponseType, "json"))
		a.variantBodyFormat.Set(defaultString(variant.BodyFormat, "json"))
		a.variantQuery.Set(matchDrafts(variant.Query))
		a.variantMatches.Set(matchDrafts(variant.Headers))
		a.variantBodyRules.Set(matchDrafts(variant.Body))
		headerPairs := make([]*requestPair, 0, len(variant.ResponseHeaders))
		for key, value := range variant.ResponseHeaders {
			pair := newRequestPair()
			pair.Key.Set(key)
			pair.Value.Set(value)
			headerPairs = append(headerPairs, pair)
		}
		a.variantHeaders.Set(headerPairs)
		a.startEditor()
		return nil
	})
}

func (a *app) saveVariant() {
	if a.editor == nil || a.editor.pending {
		return
	}
	variant := a.variantDetails.Peek()
	if variant.ID != a.variantID.Peek() || a.variantEndpoint.Peek() == "" {
		a.message.Set(a.tr("请先选择一个响应"))
		return
	}
	status, err := strconv.Atoi(strings.TrimSpace(a.variantStatus.Peek()))
	if err != nil || status < 200 || status > 599 {
		a.message.Set(a.tr("状态码应为 200 至 599 的整数"))
		return
	}
	input := variant.VariantInput
	input.FolderID = nil
	if folder := a.variantFolder.Peek(); folder != "" {
		input.FolderID = &folder
	}
	input.Name = strings.TrimSpace(a.variantName.Peek())
	input.Status = status
	input.ResponseBody = a.variantBody.Peek()
	input.Enabled = a.variantEnabled.Peek()
	input.ResponseType = a.variantType.Peek()
	input.BodyFormat = a.variantBodyFormat.Peek()
	input.DelayMs, err = strconv.Atoi(strings.TrimSpace(a.variantDelay.Peek()))
	if err != nil || input.DelayMs < 0 || input.DelayMs > 60000 {
		a.message.Set(a.tr("延迟应为 0 至 60000 毫秒"))
		return
	}
	input.Query = conditionsFrom(a.variantQuery.Peek())
	input.Headers = conditionsFrom(a.variantMatches.Peek())
	input.Body = conditionsFrom(a.variantBodyRules.Peek())
	input.ResponseHeaders = make(map[string]string)
	for _, header := range a.variantHeaders.Peek() {
		if header.Enabled.Peek() && strings.TrimSpace(header.Key.Peek()) != "" {
			input.ResponseHeaders[header.Key.Peek()] = header.Value.Peek()
		}
	}
	id := a.variantEndpoint.Peek()
	method, path := http.MethodPost, a.base()+"/endpoints/"+url.PathEscape(id)+"/variants"
	if variant.ID != "" {
		method = http.MethodPut
		path += "/" + url.PathEscape(variant.ID)
	}
	session, snapshot := a.editor, a.editorSnapshot()
	session.pending = true
	a.async(method, path, input, func(result map[string]any, err error) {
		session.pending = false
		if err == nil {
			session.baseline = snapshot
		}
		if session != a.editor {
			a.refreshEndpoints()
			return
		}
		if err == nil && variant.ID == "" && a.endpointTreeSelection.Peek() == "new-response" && a.variantEndpoint.Peek() == id {
			savedID := textObject(result, "data", "id")
			if savedID != "" {
				variant.ID = savedID
				variant.VariantInput = input
				a.variantDetails.Set(variant)
				a.variantID.Set(savedID)
				a.setMockSelection("variant:" + savedID)
				a.revealEndpointTreeNode("variant", savedID, id)
			}
		}
		a.message.Set(errText(err, a.tr("响应已保存")))
		a.refreshEndpoints()
	})
}

func matchDrafts(conditions []mockapi.MatchCondition) []*matchDraft {
	rows := make([]*matchDraft, 0, len(conditions))
	for _, condition := range conditions {
		row := newMatchDraft()
		row.Key.Set(condition.Key)
		row.Operator.Set(condition.Operator)
		row.Value.Set(condition.Value)
		rows = append(rows, row)
	}
	return rows
}

func conditionsFrom(rows []*matchDraft) []mockapi.MatchCondition {
	conditions := make([]mockapi.MatchCondition, 0, len(rows))
	for _, row := range rows {
		key := strings.TrimSpace(row.Key.Peek())
		if key != "" {
			conditions = append(conditions, mockapi.MatchCondition{Key: key, Operator: row.Operator.Peek(), Value: row.Value.Peek()})
		}
	}
	return conditions
}
