package desktop

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/waite1x/mocker/internal/mockapi"
)

type headerRow struct{ key, value string }

// Preserve desktop defaults for a new response when fields are absent.
type variantFields mockapi.VariantInput

type variantForm struct {
	mockapi.VariantInput
	status, delayMs, section string
	showTable                bool
	rows                     []headerRow
	bodies                   map[string]string
}

func newVariantForm(o object) (*variantForm, error) {
	f := &variantForm{section: "响应", bodies: map[string]string{}, VariantInput: mockapi.VariantInput{
		Name:         tr("默认响应"),
		ResponseBody: "{\n  \"success\": true,\n  \"message\": \"Mock response\"\n}",
	}}
	f.Enabled = true
	f.BodyFormat = "json"
	f.ResponseType = "json"
	f.Status = 200
	f.DelayMs = 0
	b, err := json.Marshal(o)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(b, (*variantFields)(&f.VariantInput)); err != nil {
		return nil, err
	}
	f.status = strconv.Itoa(f.Status)
	f.delayMs = strconv.Itoa(f.DelayMs)
	for _, k := range slices.Sorted(maps.Keys(f.ResponseHeaders)) {
		f.rows = append(f.rows, headerRow{k, f.ResponseHeaders[k]})
	}
	return f, nil
}

func (f *variantForm) input() (mockapi.VariantInput, error) {
	v := f.VariantInput
	status, err := strconv.Atoi(strings.TrimSpace(f.status))
	if err != nil {
		return v, fmt.Errorf("%s", tr("状态码应为 200 至 599 的整数"))
	}
	v.Status = status
	delayMs, err := strconv.Atoi(strings.TrimSpace(f.delayMs))
	if err != nil {
		return v, fmt.Errorf("%s", tr("响应延迟应为 0 至 60000 毫秒的整数"))
	}
	if delayMs < 0 || delayMs > 60000 {
		return v, fmt.Errorf("%s", tr("响应延迟应为 0 至 60000 毫秒的整数"))
	}
	v.DelayMs = delayMs
	v.ResponseHeaders = map[string]string{}
	for _, h := range f.rows {
		key := http.CanonicalHeaderKey(strings.TrimSpace(h.key))
		if key == "" && h.value == "" {
			continue
		}
		if key == "" || len(key) > 256 || len(h.value) > 8192 || strings.ContainsAny(key, " \t:") {
			return v, fmt.Errorf(tr("无效的响应头 %q"), key)
		}
		if _, dup := v.ResponseHeaders[key]; dup {
			return v, fmt.Errorf(tr("响应头 %s 重复"), key)
		}
		v.ResponseHeaders[key] = h.value
	}
	if v.ResponseType == "empty" {
		v.ResponseBody = ""
	}
	if v.ResponseType == "file" && v.ResponseBody == "" {
		return v, fmt.Errorf("%s", tr("请选择响应文件"))
	}
	v.Query = slices.Clone(v.Query)
	v.Headers = slices.Clone(v.Headers)
	v.Body = slices.Clone(v.Body)
	for _, group := range [][]mockapi.MatchCondition{v.Query, v.Headers, v.Body} {
		for i := range group {
			group[i].Key = strings.TrimSpace(group[i].Key)
			if noValue(group[i].Operator) {
				group[i].Value = ""
			}
		}
	}
	err = v.Validate()
	return v, err
}

func noValue(op string) bool { return op == "exists" || op == "not_exists" }

func (f *variantForm) file(file core.File) error {
	const limit = 5 << 20
	if file.Size > limit {
		return fmt.Errorf("%s", tr("响应文件不能超过 5 MB"))
	}
	handle, err := os.Open(file.Path)
	if err != nil {
		return err
	}
	defer handle.Close()
	data, err := io.ReadAll(io.LimitReader(handle, limit+1))
	if err != nil {
		return err
	}
	if len(data) > limit {
		return fmt.Errorf("%s", tr("响应文件不能超过 5 MB"))
	}
	mime := file.MIME
	if mime == "" {
		mime = "application/octet-stream"
	}
	encoded, err := json.Marshal(object{"name": file.Name, "mimeType": mime, "data": base64.StdEncoding.EncodeToString(data)})
	if err == nil {
		f.ResponseBody = string(encoded)
	}
	return err
}

func variantContentType(f *variantForm) string {
	switch f.ResponseType {
	case "json":
		return "application/json; charset=utf-8"
	case "xml":
		return "application/xml; charset=utf-8"
	case "text", "empty":
		return "text/plain; charset=utf-8"
	case "file":
		var file struct {
			MIMEType string `json:"mimeType"`
		}
		if json.Unmarshal([]byte(f.ResponseBody), &file) == nil && file.MIMEType != "" {
			return file.MIMEType
		}
		return "application/octet-stream"
	default:
		return "application/octet-stream"
	}
}

func (w *workspace) picker(value, options string, width core.Points, set func(string)) node {
	var choices []ui.Option[string]
	for _, key := range strings.Fields(options) {
		choices = append(choices, ui.Option[string]{Value: key, Label: optionText(key)})
	}
	return ui.Select[string]{Placement: core.PlaceBottom, Style: selectStyle(width), Value: func() string { return value }, Options: choices, OnChange: func(next string) { set(next); w.redrawDetail() }}
}

func (w *workspace) conditions(cx *core.Scope, group *[]mockapi.MatchCondition, hint string) []node {
	add := ui.Button{TestID: "condition-add", Icon: lucide.Plus, Variant: ui.ButtonOutline, Text: tr("添加条件"), Disabled: func() bool { return len(*group) >= 50 }, OnPress: func() { *group = append(*group, mockapi.MatchCondition{Operator: "equals"}); w.redrawDetail() }}
	nodes := []node{row(grow(core.Text{Content: tr("所有条件均满足时匹配。留空表示不限。"), Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})}), add)}
	var rows [][]node
	for i := range *group {
		item := &(*group)[i]
		suffix := strconv.Itoa(i)
		valueHint := tr("匹配值")
		if item.Operator == "regex" {
			valueHint = tr("正则表达式")
		}
		value := core.NewSignal(cx, item.Value)
		rows = append(rows, []node{fieldWithID(cx, &item.Key, hint, false, "condition-key-"+suffix),
			w.picker(item.Operator, "equals not_equals contains not_contains exists not_exists regex", 184, func(op string) { item.Operator = op }),
			desktopInput{TestID: "condition-value-" + suffix, Placeholder: valueHint, Disabled: func() bool { return noValue(item.Operator) }, Value: value.Get, OnChange: func(v string) { item.Value = v; value.Set(v) }},
			ui.IconButton{TestID: "condition-remove-" + suffix, Icon: lucide.Trash, Label: tr("删除"), Size: 24, OnPress: func() { *group = slices.Delete(*group, i, i+1); w.redrawDetail() }}})
	}
	return append(nodes, formTable("condition-table", "匹配条件", []tableColumn{{"名称", 0}, {"操作符", 184}, {"匹配值", 0}, {"", 24}}, rows))
}

func (w *workspace) folderPicker(endpoint, current string, set func(string)) node {
	options := []ui.Option[string]{{Label: tr("根目录"), Value: ""}}
	byID := map[string]object{}
	for _, f := range w.folders {
		byID[str(f, "id")] = f
	}
	found := current == ""
	for _, f := range w.folders {
		if str(f, "responseEndpointId") != endpoint {
			continue
		}
		id := str(f, "id")
		found = found || current == id
		parts := []string{str(f, "name")}
		for parent := byID[str(f, "parentId")]; parent != nil && len(parts) <= len(byID); parent = byID[str(parent, "parentId")] {
			parts = append(parts, str(parent, "name"))
		}
		slices.Reverse(parts)
		options = append(options, ui.Option[string]{Label: strings.Join(parts, " / "), Value: id})
	}
	if !found {
		options = append(options, ui.Option[string]{Label: current, Value: current})
	}
	return ui.Select[string]{Placement: core.PlaceBottom, Style: selectStyle(280), Options: options, Value: func() string { return current }, OnChange: func(id string) { set(id); w.redrawDetail() }}
}

func (w *workspace) editVariant(path string, o object) {
	f, err := newVariantForm(o)
	if err != nil {
		w.message.Set(err.Error())
		return
	}
	method := "POST"
	base, _, _ := strings.Cut(path, "/variants")
	endpoint := base[strings.LastIndex(base, "/")+1:]
	if id, e := url.PathUnescape(endpoint); e == nil {
		endpoint = id
	}
	if o["id"] != nil {
		method = "PUT"
	}
	submit := func() {
		v, e := f.input()
		if e != nil {
			w.message.Set(e.Error())
			return
		}
		w.save(method, path, v)
	}
	w.detail = func(cx *core.Scope) node {
		cx.OnKey("mod+s", submit)
		nodes := []node{}
		tree, _ := w.data["data"].(object)
		if parent := lookup(list(tree["endpoints"]), endpoint); parent != nil && w.page == "tree" {
			back := ui.IconButton{TestID: "variant-back", Icon: lucide.ArrowLeft, Label: tr("返回接口"), OnPress: func() {
				target := mockNode{kind: "endpoint", id: endpoint, owner: endpoint, parent: str(parent, "folderId"), data: parent}
				w.revealMockNode(tree, target)
				w.treeDetailKey = ""
				w.openMockNode(target)
				w.redraw()
			}}
			nodes = append(nodes, row(back, mockMethodMark(str(parent, "method")), grow(core.Text{Content: str(parent, "path") + " · " + str(parent, "name"), Selectable: core.SelectableOn, MaxLines: 2})))
		}
		nodes = append(nodes, row(grow(fieldWithID(cx, &f.Name, tr("响应名称"), false, "variant-name")), label(tr("启用")), ui.Switch{TestID: "variant-enabled", Label: tr("启用"), Checked: func() bool { return f.Enabled }, OnChange: func(enabled bool) { f.Enabled = enabled; w.redrawDetail() }}))
		conditionTab := func(name string, count int) ui.Option[string] {
			title := tr(name)
			if count > 0 {
				title += fmt.Sprintf(" (%d)", count)
			}
			return ui.Option[string]{Value: name, Label: title}
		}
		tabs := []ui.Option[string]{
			{Value: "响应", Label: tr("响应")},
			{Value: "响应头", Label: tr("响应头")},
			conditionTab("查询", len(f.Query)),
			conditionTab("请求头", len(f.Headers)),
			conditionTab("请求体", len(f.Body)),
		}
		nodes = append(nodes, ui.Tabs[string]{Variant: ui.TabsUnderline, Size: ui.SizeSmall, Label: tr("响应规则编辑器"), Options: tabs, Value: func() string { return f.section }, OnChange: func(name string) { f.section = name; w.redrawDetail() }})
		switch f.section {
		case "查询":
			nodes = append(nodes, w.conditions(cx, &f.Query, tr("查询参数名"))...)
		case "请求头":
			nodes = append(nodes, w.conditions(cx, &f.Headers, tr("请求头名称"))...)
		case "请求体":
			nodes = append(nodes, w.picker(f.BodyFormat, "json xml", 104, func(v string) { f.BodyFormat = v }))
			hint := "$.user.id"
			if f.BodyFormat == "xml" {
				hint = "order.id"
			}
			nodes = append(nodes, w.conditions(cx, &f.Body, hint)...)
		case "响应头":
			var rows [][]node
			for i := range f.rows {
				h := &f.rows[i]
				rows = append(rows, []node{field(cx, &h.key, tr("响应头名称"), false), field(cx, &h.value, tr("值"), false), ui.IconButton{Icon: lucide.Trash, Size: 24, Label: tr("删除"), OnPress: func() { f.rows = slices.Delete(f.rows, i, i+1); w.redrawDetail() }}})
			}
			nodes = append(nodes, formTable("variant-headers", "响应头", []tableColumn{{"名称", 0}, {"值", 0}, {"", 24}}, rows))
			nodes = append(nodes, row(btn(tr("添加响应头"), func() { f.rows = append(f.rows, headerRow{}); w.redrawDetail() })))
		default:
			folder := ""
			if f.FolderID != nil {
				folder = *f.FolderID
			}
			nodes = append(nodes, row(label(tr("响应目录")), w.folderPicker(endpoint, folder, func(id string) {
				if id == "" {
					f.FolderID = nil
				} else {
					f.FolderID = &id
				}
			})))
			nodes = append(nodes, row(label(tr("状态码")), grow(field(cx, &f.status, "200", false)), w.picker(f.ResponseType, "json xml text file empty", 112, func(t string) {
				f.bodies[f.ResponseType] = f.ResponseBody
				f.showTable = false
				f.ResponseType = t
				f.ResponseBody = f.bodies[t]
			})))
			nodes = append(nodes, row(label(tr("自动 Content-Type")), grow(label(variantContentType(f)))))
			nodes = append(nodes, row(label(tr("响应延迟 (ms)")), grow(fieldWithID(cx, &f.delayMs, "0", false, "variant-delay-ms"))))
			switch f.ResponseType {
			case "file":
				var file struct{ Name string }
				json.Unmarshal([]byte(f.ResponseBody), &file)
				nodes = append(nodes, label(file.Name), btn(tr("选择响应文件 · 最大 5 MB"), func() {
					cx.PickFiles(core.PickFilesOptions{}, func(files []core.File, e error) {
						if e == nil && len(files) > 0 {
							e = f.file(files[0])
						}
						if e != nil {
							w.message.Set(e.Error())
							return
						}
						w.redrawDetail()
					})
				}))
			case "empty":
				nodes = append(nodes, label(tr("不返回响应正文")))
			default:
				nodes = append(nodes, core.Text{Content: tr("请求模板使用双花括号引用请求内容，例如 {{request.body.$.user.id(json)}}、{{request.body.user.id(xml)}} 和 {{request.header.X-Token}}。"), Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})})
				if f.ResponseType == "json" || f.ResponseType == "xml" {
					if f.ResponseType == "json" {
						if f.showTable {
							nodes = append(nodes, row(btn(tr("代码"), func() { f.showTable = false; w.redrawDetail() })), responseBodyTable(bodyFields(f.ResponseBody)))
							break
						}
						nodes = append(nodes, row(btn(tr("表格"), func() {
							if len(bodyFields(f.ResponseBody)) == 0 {
								w.message.Set(tr("当前内容无法以表格显示"))
								return
							}
							f.showTable = true
							w.redrawDetail()
						})))
					}
					editor := codeEditorRange(&f.ResponseBody, tr("响应内容"), f.ResponseType, "response-body-editor", 5, 10)
					nodes = append(nodes, editorWithFormat(editor, w.formatButton(f.ResponseType, &f.ResponseBody)))
				} else {
					nodes = append(nodes, field(cx, &f.ResponseBody, tr("响应内容"), true))
				}
			}
		}
		return scroll(append(nodes, row(primaryBtn(tr("保存"), submit)))...)
	}
	w.redrawDetail()
}
