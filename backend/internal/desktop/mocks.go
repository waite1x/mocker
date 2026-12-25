package desktop

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	layout "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waite1x/mocker/internal/mockapi"
)

type selection struct{ kind, id, endpoint string }
type editor struct {
	store      *mockapi.Store
	tree       mockapi.ManagementTree
	selectItem func(selection)
	message    *ui.Signal[string]
	reload     func()
}

func (ed *editor) done(ok bool, err error) bool {
	if err != nil {
		ed.message.Set(err.Error())
		return false
	}
	if !ok {
		ed.message.Set(tr("记录不存在或操作无效，请刷新"))
		return false
	}
	ed.message.Set(tr("已更新"))
	ed.reload()
	return true
}

func mocks(store *mockapi.Store, message *ui.Signal[string]) {
	selected := ui.NewSignal(selection{kind: "endpoint"})
	revision := ui.NewSignal(0)
	search := ui.NewSignal("")
	method, state := ui.NewSignal(""), ui.NewSignal("")
	width := ui.NewSignal(float32(260))
	ui.Toolbar(func() {
		ui.SearchField(search).Placeholder(tr("搜索接口")).Style(layout.Width(150))
		ui.SelectNamed(method, append([]string{""}, methods...), func(value string) string {
			if value == "" {
				return tr("全部方法")
			}
			return value
		})
		ui.SelectNamed(state, []string{"", "true", "false"}, func(value string) string {
			return map[string]string{"": tr("全部"), "true": tr("启用"), "false": tr("停用")}[value]
		})
		ui.Spacer()
		ui.Button(tr("新增接口")).OnClick(func() { selected.Set(selection{kind: "endpoint"}) })
		ui.Button(tr("新建目录")).OnClick(func() { selected.Set(selection{kind: "folder"}) })
	}).Style(layout.Width(layout.Fill))
	ui.DynamicOn(revision.Get, func(int) {
		tree, err := store.ManagementTree()
		if err != nil {
			ui.Text(err.Error())
			return
		}
		ed := editor{store, tree, func(item selection) { message.Set(""); selected.Set(item) }, message, func() { revision.Update(func(value int) int { return value + 1 }) }}
		ui.Split(width, func() {
			ui.Column().Style(layout.Width(layout.Fill), layout.Height(layout.Fill), layout.Gap(8), layout.Padding(6), layout.Background(layout.Palette.Surface), layout.Radius(8)).Children(func() {
				ui.Toolbar(func() {
					ui.Button(tr("导入接口")).OnClick(func() { ed.importMocks(nil) })
					ui.Button(tr("导出全部")).OnClick(ed.exportMocks)
				})
				ui.Dynamic(func() {
					list, err := store.ListEndpoints(search.Get(), method.Get(), state.Get())
					if err != nil {
						ui.Text(err.Error())
						return
					}
					visible := map[string]bool{}
					for _, item := range list {
						visible[item.ID] = true
					}
					ed.navigation(visible, selected)
				})
			})
		}, func() {
			ui.DynamicOn(selected.Get, func(item selection) {
				ui.ScrollView().Style(layout.Width(layout.Fill), layout.Height(layout.Fill), layout.Gap(10), layout.Padding(4, 12)).Children(func() {
					switch item.kind {
					case "endpoint":
						ed.endpoint(item.id)
					case "variant":
						ed.variant(item)
					case "folder":
						ed.folder(item)
					}
				})
			})
		}).Limits(ui.SplitLimits{FirstMin: 180, FirstMax: 420, SecondMin: 415}).Style(layout.Width(layout.Fill), layout.Grow(1))
	})
}

func valueOf(id *string) string {
	if id == nil {
		return ""
	}
	return *id
}
func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
func enabledLabel(enabled bool) string {
	if enabled {
		return ""
	}
	return tr("停用 · ")
}

type mockNode struct {
	key   selection
	label string
}

func (ed *editor) navigation(visible map[string]bool, selected *ui.Signal[selection]) {
	children := map[selection][]mockNode{}
	parent := func(folder, owner string) selection {
		if folder != "" {
			return selection{"folder", folder, owner}
		}
		if owner != "" {
			return selection{"endpoint", owner, ""}
		}
		return selection{}
	}
	for _, folder := range ed.tree.Folders {
		owner := valueOf(folder.ResponseEndpointID)
		if owner != "" && !visible[owner] {
			continue
		}
		p := parent(valueOf(folder.ParentID), owner)
		children[p] = append(children[p], mockNode{selection{"folder", folder.ID, owner}, folder.Name})
	}
	for _, e := range ed.tree.Endpoints {
		if !visible[e.ID] {
			continue
		}
		p := parent(valueOf(e.FolderID), "")
		children[p] = append(children[p], mockNode{selection{"endpoint", e.ID, ""}, enabledLabel(e.Enabled) + e.Method + " " + e.Path})
		for _, v := range e.Variants {
			p := parent(valueOf(v.FolderID), e.ID)
			children[p] = append(children[p], mockNode{selection{"variant", v.ID, e.ID}, enabledLabel(v.Enabled) + v.Name})
		}
	}
	roots := children[selection{}]
	if len(roots) == 0 {
		ui.Text(tr("暂无匹配接口")).Style(layout.TextColor(layout.Palette.TextMuted), layout.Padding(10))
		return
	}
	ui.Tree(roots, func(n mockNode) selection { return n.key }, func(n mockNode) []mockNode { return children[n.key] }, func(n mockNode, _ ui.TreeRow) {
		if n.key.kind == "folder" {
			ui.Icon(folderIcon).Style(layout.Width(16), layout.Height(16))
		}
		ui.Text(n.label).Style(layout.SingleLine(true))
	}).Select(selected).Expanded(ui.NewSet(slices.Collect(maps.Keys(children))...)).RowHeight(32).RowLabel(func(n mockNode) string { return n.label }).Label(tr("Mock 接口")).Style(layout.Grow(1), layout.Width(layout.Fill))
}

func (ed *editor) destination(owner, current, exclude string) *ui.Signal[string] {
	ids := []string{""}
	names := map[string]string{"": tr("根目录")}
	for _, folder := range ed.tree.Folders {
		if folder.ID != exclude && valueOf(folder.ResponseEndpointID) == owner {
			ids = append(ids, folder.ID)
			names[folder.ID] = folder.Name
		}
	}
	target := ui.NewSignal(current)
	ui.SelectNamed(target, ids, func(id string) string { return names[id] })
	return target
}

func (ed *editor) folder(item selection) {
	var name, parent string
	for _, folder := range ed.tree.Folders {
		if folder.ID == item.id {
			name = folder.Name
			parent = valueOf(folder.ParentID)
		}
	}
	input := ui.NewSignal(name)
	ui.TextInput(input).Placeholder(tr("目录名称"))
	target := ed.destination(item.endpoint, parent, item.id)
	if item.id != "" && item.endpoint == "" {
		ui.Button(tr("导入到此目录")).OnClick(func() { ed.importMocks(&item.id) })
	}
	ui.PrimaryButton(tr("保存目录")).OnClick(func() {
		title := strings.TrimSpace(input.Get())
		if title == "" || len([]rune(title)) > 100 {
			ed.message.Set(tr("目录名须为 1 到 100 个字符"))
			return
		}
		dest := target.Get()
		if item.id == "" {
			data := mockapi.FolderInput{Name: title, ParentID: optional(dest)}
			if dest == "" {
				data.ParentEndpointID = optional(item.endpoint)
			}
			folder, err := ed.store.CreateFolder(data)
			if ed.done(true, err) {
				ed.selectItem(selection{"folder", folder.ID, item.endpoint})
			}
			return
		}
		if dest != parent {
			move := mockapi.TreeMoveInput{Type: "folder", ID: item.id, ParentType: "folder", ParentID: dest}
			if dest == "" {
				move.ParentType = "root"
				if item.endpoint != "" {
					move.ParentType = "endpoint"
					move.ParentID = item.endpoint
				}
			}
			ok, err := ed.store.MoveTreeNode(move)
			if err != nil || !ok {
				ed.done(ok, err)
				return
			}
		}
		ed.done(ed.store.RenameFolder(item.id, title))
	})
	if item.id != "" {
		confirm(tr("删除目录"), func() {
			if ed.done(ed.store.DeleteFolder(item.id)) {
				ed.selectItem(selection{kind: "endpoint"})
			}
		})
	}
}

func (ed *editor) endpoint(id string) {
	data := mockapi.EndpointDetail{Enabled: true, Method: "GET", Path: "/"}
	if id != "" {
		existing, ok, err := ed.store.GetEndpoint(id)
		if err != nil || !ok {
			ui.Text(tr("无法读取接口"))
			return
		}
		data = existing
	}
	name, method, path, description := ui.NewSignal(data.Name), ui.NewSignal(data.Method), ui.NewSignal(data.Path), ui.NewSignal(data.Description)
	enabled := ui.NewSignal(data.Enabled)
	ui.Text(tr("接口配置")).Style(layout.FontSize(19))
	ui.TextInput(name).Placeholder(tr("接口名称")).Style(layout.Width(layout.Fill))
	row(func() {
		ui.Select(method, methods)
		ui.TextInput(path).Placeholder("/users/:id").Style(layout.Width(230))
	})
	ui.TextInput(description).Placeholder(tr("描述")).Style(layout.Width(layout.Fill))
	folder := ed.destination("", valueOf(data.FolderID), "")
	ui.Checkbox(enabled, tr("启用"))
	ui.PrimaryButton(tr("保存接口")).OnClick(func() {
		input := mockapi.EndpointInput{Name: name.Get(), Description: description.Get(), Method: method.Get(), Path: path.Get(), Enabled: enabled.Get(), FolderID: optional(folder.Get())}
		if err := input.Validate(); err != nil {
			ed.message.Set(err.Error())
			return
		}
		if id == "" {
			result, err := ed.store.CreateEndpoint(input)
			if ed.done(true, err) {
				ed.selectItem(selection{"endpoint", result.ID, ""})
			}
		} else {
			if input.FolderID == nil {
				root := "root"
				input.FolderID = &root
			}
			_, ok, err := ed.store.UpdateEndpoint(id, input)
			ed.done(ok, err)
		}
	})
	if id == "" {
		return
	}
	row(func() {
		ui.Button(tr("新增响应")).OnClick(func() { ed.selectItem(selection{"variant", "", id}) })
		ui.Button(tr("响应目录")).OnClick(func() { ed.selectItem(selection{"folder", "", id}) })
		confirm(tr("删除接口"), func() {
			if ed.done(ed.store.DeleteEndpoint(id)) {
				ed.selectItem(selection{kind: "endpoint"})
			}
		})
	})
	ids := make([]string, len(data.Variants))
	for index, variant := range data.Variants {
		ids[index] = variant.ID
	}
	for index, variant := range data.Variants {
		row(func() {
			ui.Button(fmt.Sprintf("%d · %s", variant.Status, variant.Name)).OnClick(func() { ed.selectItem(selection{"variant", variant.ID, id}) })
			swap := func(other int) {
				order := append([]string{}, ids...)
				order[index], order[other] = order[other], order[index]
				ed.done(ed.store.ReorderVariants(id, order))
			}
			ui.Button("↑").Disabled(index == 0).OnClick(func() { swap(index - 1) })
			ui.Button("↓").Disabled(index == len(ids)-1).OnClick(func() { swap(index + 1) })
		})
	}
}

func conditionFields(label string, initial []mockapi.MatchCondition, match bool) func() []mockapi.MatchCondition {
	type fields struct{ key, operator, value *ui.Signal[string] }
	var rows []fields
	appendRow := func(item mockapi.MatchCondition) {
		rows = append(rows, fields{ui.NewSignal(item.Key), ui.NewSignal(item.Operator), ui.NewSignal(item.Value)})
	}
	for _, item := range initial {
		appendRow(item)
	}
	count := ui.NewSignal(len(rows))
	ui.Toolbar(func() {
		ui.Button(tr("添加") + label).OnClick(func() {
			appendRow(mockapi.MatchCondition{Operator: "equals"})
			count.Set(len(rows))
		})
		ui.Badge(func() string { return strconv.Itoa(count.Get()) })
	})
	ui.DynamicOn(count.Get, func(int) {
		for index, item := range rows {
			ui.Row().Style(layout.Width(layout.Fill), layout.Gap(6), layout.Align(layout.Center)).Children(func() {
				ui.TextInput(item.key).Placeholder(label+tr("字段")).Style(layout.Width(0), layout.Grow(1))
				if match {
				ui.SelectNamed(item.operator, []string{"equals", "not_equals", "contains", "not_contains", "regex", "exists", "not_exists"}, func(value string) string {
					return map[string]string{"equals": tr("等于"), "not_equals": tr("不等于"), "contains": tr("包含"), "not_contains": tr("不包含"), "regex": tr("正则匹配"), "exists": tr("存在"), "not_exists": tr("不存在")}[value]
					}).Style(layout.Width(105))
				}
				ui.TextInput(item.value).Placeholder(label+tr("值")).Style(layout.Width(0), layout.Grow(1)).Disabled(func() bool { return item.operator.Get() == "exists" })
				ui.Button(tr("移除")).OnClick(func() {
					rows = slices.Delete(rows, index, index+1)
					count.Set(len(rows))
				})
			})
		}
	})
	return func() []mockapi.MatchCondition {
		result := make([]mockapi.MatchCondition, 0, len(rows))
		for _, item := range rows {
			condition := mockapi.MatchCondition{Key: strings.TrimSpace(item.key.Get()), Operator: item.operator.Get(), Value: item.value.Get()}
			if condition.Operator == "exists" || condition.Operator == "not_exists" {
				condition.Value = ""
			}
			result = append(result, condition)
		}
		return result
	}
}

func (ed *editor) variant(item selection) {
	data := mockapi.VariantInput{Enabled: true, Status: 200, BodyFormat: "json", ResponseType: "json", ResponseBody: "{}", Query: []mockapi.MatchCondition{}, Headers: []mockapi.MatchCondition{}, Body: []mockapi.MatchCondition{}, ResponseHeaders: map[string]string{}}
	if item.id != "" {
		found, ok, err := ed.store.GetVariant(item.endpoint, item.id)
		if err != nil || !ok {
			ui.Text(tr("无法读取响应"))
			return
		}
		data = found.VariantInput
	}
	name, enabled := ui.NewSignal(data.Name), ui.NewSignal(data.Enabled)
	status, kind, format := ui.NewSignal(strconv.Itoa(data.Status)), ui.NewSignal(data.ResponseType), ui.NewSignal(data.BodyFormat)
	body := ui.NewSignal(data.ResponseBody)
	ui.Text(tr("响应配置")).Style(layout.FontSize(19))
	ui.TextInput(name).Placeholder(tr("响应名称")).Style(layout.Width(layout.Fill))
	folder := ed.destination(item.endpoint, valueOf(data.FolderID), "")
	row(func() {
		ui.Checkbox(enabled, tr("启用"))
		ui.Text(tr("状态码"))
		ui.TextInput(status).Style(layout.Width(70))
		ui.SelectNamed(kind, []string{"json", "xml", "text", "empty", "file"}, func(value string) string {
			return map[string]string{"json": "JSON", "xml": "XML", "text": tr("纯文本"), "empty": tr("空响应"), "file": tr("文件")}[value]
		})
	})
	var headerRows []mockapi.MatchCondition
	for _, key := range slices.Sorted(maps.Keys(data.ResponseHeaders)) {
		headerRows = append(headerRows, mockapi.MatchCondition{Key: key, Value: data.ResponseHeaders[key]})
	}
	headers := conditionFields(tr("响应头"), headerRows, false)
	query := conditionFields(tr("查询条件"), data.Query, true)
	requestHeaders := conditionFields(tr("请求头条件"), data.Headers, true)
	row(func() { ui.Text(tr("请求体格式")); ui.SelectNamed(format, []string{"json", "xml"}, func(value string) string { return strings.ToUpper(value) }) })
	conditions := conditionFields(tr("请求体条件"), data.Body, true)
	row(func() {
		ui.Text(tr("响应内容"))
		ui.Button(tr("选择响应文件")).OnClick(func() { responseFile(ed.message, body, kind) })
	})
	ui.DynamicOn(kind.Get, func(value string) {
		if value == "file" {
			ui.Text(func() string {
				var file struct{ Name string }
				if json.Unmarshal([]byte(body.Get()), &file) != nil || file.Name == "" {
					return tr("请选择文件")
				}
				return file.Name
			})
		} else if value != "empty" {
			codePane(body, value, false, 165)
		}
	})
	ui.PrimaryButton(tr("保存响应")).OnClick(func() {
		input := mockapi.VariantInput{Name: name.Get(), Enabled: enabled.Get(), FolderID: optional(folder.Get()), BodyFormat: format.Get(), ResponseType: kind.Get(), ResponseBody: body.Get()}
		number, err := strconv.Atoi(status.Get())
		input.Status = number
		input.Query, input.Headers, input.Body = query(), requestHeaders(), conditions()
		input.ResponseHeaders = map[string]string{}
		for _, header := range headers() {
			if _, exists := input.ResponseHeaders[header.Key]; exists || header.Key == "" {
				ed.message.Set(tr("响应头名称不能为空或重复"))
				return
			}
			input.ResponseHeaders[header.Key] = header.Value
		}
		if input.ResponseType == "empty" {
			input.ResponseBody = ""
		}
		if err == nil {
			err = input.Validate()
		}
		if err != nil {
			ed.message.Set(err.Error())
			return
		}
		if item.id == "" {
			result, ok, err := ed.store.CreateVariant(item.endpoint, input)
			if ed.done(ok, err) {
				ed.selectItem(selection{"variant", result.ID, item.endpoint})
			}
		} else {
			if input.FolderID == nil {
				root := "root"
				input.FolderID = &root
			}
			_, ok, err := ed.store.UpdateVariant(item.endpoint, item.id, input)
			ed.done(ok, err)
		}
	})
	if item.id != "" {
		confirm(tr("删除响应"), func() {
			if ed.done(ed.store.DeleteVariant(item.endpoint, item.id)) {
				ed.selectItem(selection{"endpoint", item.endpoint, ""})
			}
		})
	}
}
