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
	a.mockLayout()
}

func (a *app) askVariantDelete() {
	a.deleteID.Set(a.variantID.Peek())
	a.deleteName.Set(a.variantName.Peek())
	a.deleteKind.Set("响应")
	a.deleteOpen.Set(true)
}

func (a *app) variantResponseEditor() {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		ui.TextArea(a.variantBody).Placeholder(a.tr("响应正文")).Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(160)))
	})
}

func (a *app) variantConditionEditor() {
	ui.ScrollView().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))).Children(func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
			ui.SelectNamed(a.variantBodyFormat, []string{"json", "xml"}, a.option).Label(a.tr("条件正文"))
			a.matchRows("Query 参数", a.variantQuery)
			a.matchRows("请求头", a.variantMatches)
			ui.Dynamic(func() { a.matchRows(strings.ToUpper(a.variantBodyFormat.Get())+" "+a.tr("正文"), a.variantBodyRules) })
		})
	})
}

func (a *app) matchRows(label string, rows *ui.Signal[[]*matchDraft]) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(5))).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.Text(label).Style(s.FontWeight(s.Medium))
			ui.Spacer()
			ui.Button(a.tr("添加条件")).OnClick(func() { rows.Set(append(slices.Clone(rows.Peek()), newMatchDraft())) })
		})
		ui.For(rows, func(row *matchDraft) string { return row.ID }, func(row *matchDraft) {
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(6), s.Align(s.Center))).Children(func() {
				ui.TextInput(row.Key).Placeholder(a.tr("字段")).Style(s.Grow(1))
				ui.SelectNamed(row.Operator, []string{"equals", "not_equals", "contains", "not_contains", "regex", "exists", "not_exists"}, a.option).Label(a.tr("匹配方式")).Style(s.Width(150))
				ui.TextInput(row.Value).Placeholder(a.tr("值")).Style(s.Grow(1))
				ui.Button(a.tr("删除")).OnClick(func() {
					rows.Set(slices.DeleteFunc(slices.Clone(rows.Peek()), func(v *matchDraft) bool { return v.ID == row.ID }))
				})
			})
		})
	})
}

func newMatchDraft() *matchDraft {
	return &matchDraft{ID: uuid.NewString(), Key: ui.NewSignal(""), Operator: ui.NewSignal("equals"), Value: ui.NewSignal("")}
}

func (a *app) openEndpoint(endpoint mockapi.TreeEndpoint) {
	a.endpointTreeSelection.Set("endpoint:" + endpoint.ID)
	a.endpointEditingID.Set("")
	a.revealEndpointTreeNode("endpoint", endpoint.ID, "")
	a.variantEndpoint.Set(endpoint.ID)
	if len(endpoint.Variants) == 0 {
		a.variantID.Set("")
		a.createVariant()
		return
	}
	a.selectVariantNode(endpoint.ID, endpoint.Variants[0].ID)
}

func (a *app) createVariant() {
	endpointID := a.variantEndpoint.Peek()
	if endpointID == "" {
		return
	}
	input := mockapi.VariantInput{
		Name: "默认响应", Enabled: true, Status: 200, BodyFormat: "json", ResponseType: "json",
		ResponseBody: "{\n  \"success\": true,\n  \"message\": \"Mock response\"\n}",
		Query:        []mockapi.MatchCondition{}, Headers: []mockapi.MatchCondition{}, Body: []mockapi.MatchCondition{},
		ResponseHeaders: map[string]string{},
	}
	a.async(http.MethodPost, a.base()+"/endpoints/"+url.PathEscape(endpointID)+"/variants", input, func(result map[string]any, err error) {
		if err != nil {
			a.message.Set(err.Error())
			return
		}
		id := ""
		if variant, ok := result["data"].(map[string]any); ok {
			id = text(variant, "id")
		}
		a.selectVariantNode(endpointID, id)
		a.refreshEndpoints()
	})
}

func (a *app) loadVariant(endpointID, variantID string) {
	if endpointID == "" || variantID == "" {
		return
	}
	a.async(http.MethodGet, a.base()+"/endpoints/"+url.PathEscape(endpointID)+"/variants/"+url.PathEscape(variantID), nil, func(result map[string]any, err error) {
		if err != nil {
			a.message.Set(err.Error())
			return
		}
		if a.variantEndpoint.Peek() != endpointID || a.variantID.Peek() != variantID {
			return
		}
		var variant mockapi.Variant
		if raw, marshalErr := json.Marshal(result["data"]); marshalErr == nil {
			if unmarshalErr := json.Unmarshal(raw, &variant); unmarshalErr != nil {
				a.message.Set(unmarshalErr.Error())
				return
			}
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
		a.message.Set(a.tr(""))
	})
}

func (a *app) saveVariant() {
	variant := a.variantDetails.Peek()
	if variant.ID != a.variantID.Peek() || variant.ID == "" || a.variantEndpoint.Peek() == "" {
		a.message.Set(a.tr("请先选择一个响应"))
		return
	}
	status, err := strconv.Atoi(strings.TrimSpace(a.variantStatus.Peek()))
	if err != nil || status < 200 || status > 599 {
		a.message.Set(a.tr("状态码应为 200 至 599 的整数"))
		return
	}
	input := variant.VariantInput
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
	a.async(http.MethodPut, a.base()+"/endpoints/"+url.PathEscape(a.variantEndpoint.Peek())+"/variants/"+url.PathEscape(variant.ID), input, func(_ map[string]any, err error) {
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
