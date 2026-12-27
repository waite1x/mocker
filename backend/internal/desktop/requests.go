package desktop

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/waite1x/mocker/internal/mockapi"
)

type composer struct {
	id, historyID string
	sendError     string
	sendSeq       uint64
	sendCancel    context.CancelFunc
	sending       bool
	ref           map[string]string
	response      *mockapi.HTTPResponse
	draft
	env                        environment
	remote                     bool
	section, file              string
	beforeSave                 string
	raw, showHeaders, showCode bool
	uploads                    map[string][]string
}

func (w *workspace) add(d draft) {
	w.active = &composer{id: uuid.NewString(), draft: d, section: "正文"}
	w.tabs = append(w.tabs, w.active)
	w.syncEnvironment()
	w.redraw()
}

func (w *workspace) read(key string) string {
	data, _ := w.data["data"].(object)
	s := str(data, key)
	if s == "" {
		return "[]"
	}
	return s
}

func (w *workspace) write(key, text string) {
	if _, ok := w.data["data"].(object); !ok {
		w.message.Set(tr("请先加载项目数据"))
		return
	}
	if !json.Valid([]byte(text)) {
		w.message.Set(tr("JSON 格式错误"))
		return
	}
	if key == "history" {
		w.historyPage = 1
		w.clientHistoryPage = 1
	}
	w.save("PUT", w.base()+"/http-data/"+key, object{"value": text})
}

func (w *workspace) refreshSendState(c *composer) {
	if w.page != "client" || w.detail != nil {
		return
	}
	if w.active == c {
		w.redrawDetail()
		return
	}
	if w.sendTick != nil {
		w.sendTick.Update(func(v int) int { return v + 1 })
	}
}

func (w *workspace) showSendError(c *composer, message string) {
	w.cancelSend(c)
	c.showResponse(nil)
	c.sendError = message
	w.refreshSendState(c)
}

func (w *workspace) send(c *composer, curl bool) {
	files := map[string][]string{}
	env := c.env
	if c.remote {
		env.SendLocation = "server"
	} else {
		env.SendLocation = "browser"
	}

	if err := c.syncURL(); err != nil {
		if curl {
			w.message.Set(err.Error())
		} else {
			w.showSendError(c, err.Error())
		}
		return
	}
	for id, paths := range c.uploads {
		files[id] = paths
	}
	if c.file != "" {
		files[""] = []string{c.file}
	}
	if curl {
		s, e := w.effectiveDraft(c).curl(env, files)
		if e != nil {
			w.message.Set(e.Error())
			return
		}
		w.cx.SetClipboard(s)
		w.message.Set(tr("cURL 已复制"))
		return
	}
	req, e := w.effectiveDraft(c).prepare(env, files)
	if e != nil {
		w.showSendError(c, e.Error())
		return
	}
	target := w.local
	if c.remote {
		target = w.server
	}
	if target == "" {
		w.showSendError(c, tr("本机服务不可用"))
		return
	}
	var snapshot draft
	json.Unmarshal([]byte(pretty(c.draft)), &snapshot)
	sendLocation := "browser"
	if c.remote {
		sendLocation = "server"
	}
	if c.sendCancel != nil {
		c.sendCancel()
	}
	c.sendSeq++
	id := c.sendSeq
	ctx, cancel := context.WithCancel(context.Background())
	c.sendCancel = cancel
	c.sendError = ""
	c.sending = true
	if w.sendCancels == nil {
		w.sendCancels = map[*composer]context.CancelFunc{}
	}
	w.sendCancels[c] = cancel
	server, project, projectID := w.server, w.base(), w.project
	w.refreshSendState(c)
	go func() {
		o, err := call(ctx, target, "POST", "/http/execute", req)
		cancel()
		var resp mockapi.HTTPResponse
		if err == nil {
			err = json.Unmarshal([]byte(pretty(o)), &resp)
		}
		if err == nil {
			w.cx.Post(func() {
				if c.sendSeq != id {
					return
				}
				if w.sendCancels != nil {
					delete(w.sendCancels, c)
				}
				c.sendCancel = nil
				c.sending = false
				c.showResponse(&resp)
				w.refreshSendState(c)
			})
			entry := historyEntry{ID: uuid.NewString(), Request: snapshot, Execution: &requestExecution{HTTPRequest: req, SendLocation: sendLocation}, Response: resp, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
			if server != "" && projectID != "" {
				raw, historyErr := w.persistHistory(server, project, entry)
				w.cx.Post(func() {
					if historyErr != nil {
						w.message.Set(tr("请求已完成，但历史保存失败：") + historyErr.Error())
						return
					}
					if w.server != server || w.project != projectID {
						return
					}
					if data, ok := w.data["data"].(object); ok && (w.page == "client" || w.page == "history" || w.page == "environments" || w.page == "http-data") {
						data["history"] = raw
						if w.page == "history" {
							w.historyPage = 1
							w.redraw()
						} else if w.page == "client" {
							w.clientHistoryPage = 1
							if w.httpPanel == "history" {
								w.redrawList()
							}
						}
					}
				})
			}
			return
		}
		w.cx.Post(func() {
			if c.sendSeq != id {
				return
			}
			if w.sendCancels != nil {
				delete(w.sendCancels, c)
			}
			c.sendCancel = nil
			c.sending = false
			w.showSendError(c, err.Error())
		})
	}()
}

func (w *workspace) persistHistory(server, project string, entry historyEntry) (string, error) {
	w.historyMu.Lock()
	defer w.historyMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), transport.Timeout)
	defer cancel()
	o, err := call(ctx, server, "GET", project+"/http-data", nil)
	if err != nil {
		return "", err
	}
	data, ok := o["data"].(object)
	if !ok {
		return "", fmt.Errorf("%s", tr("服务端返回的历史数据无效"))
	}
	var history []json.RawMessage
	if raw := str(data, "history"); raw != "" {
		if err = json.Unmarshal([]byte(raw), &history); err != nil {
			return "", err
		}
	}
	history = append([]json.RawMessage{json.RawMessage(pretty(entry))}, history...)
	if len(history) > 100 {
		history = history[:100]
	}
	raw := pretty(history)
	_, err = call(ctx, server, "PUT", project+"/http-data/history", object{"value": raw})
	return raw, err
}

func (w *workspace) cancelSend(c *composer) {
	if c.sendCancel == nil {
		return
	}
	c.sendSeq++
	c.sendCancel()
	c.sendCancel = nil
	c.sending = false
	if w.sendCancels != nil {
		delete(w.sendCancels, c)
	}
	w.refreshSendState(c)
}

func (w *workspace) client(cx *core.Scope) node {
	pane := core.Dynamic(func(cx *core.Scope) node { w.listTick.Get(); return w.requestLibraryPanel(cx) })
	editor := core.Dynamic(func(cx *core.Scope) node {
		if w.detailTick != nil {
			w.detailTick.Get()
		}
		if sel := w.collectionSelection; sel != nil && w.detail == nil {
			if c := w.active; c != nil && c.ref != nil {
				n := savedNode{group: c.ref["collectionId"], kind: "requests", id: c.ref["requestId"]}
				if !sel.Has(n) {
					sel.Set(n)
				}
			} else if len(sel.Keys()) > 0 {
				sel.Clear()
			}
		}
		if w.detail != nil {
			return w.detail(cx)
		}
		return w.requestEditor(cx)
	})
	return w.requestWorkspace(cx, pane, editor)
}

func (w *workspace) requestEditor(cx *core.Scope) node {
	if w.active == nil {
		cx.OnKey("mod+t", func() { w.add(newTab().Request) })
		return w.emptyClient(cx)
	}
	c := w.active
	switch c.section {
	case "说明", "表单":
		c.section = "正文"
	case "查询", "路径":
		c.section = "参数"
	}
	cx.OnKey("mod+t", func() { w.add(newTab().Request) })
	send := func() {
		if !c.sending && strings.TrimSpace(c.URL) != "" {
			w.send(c, false)
		}
	}
	cx.OnKey("mod+enter", send)
	save := func() {
		if c.section == "保存" {
			return
		}
		if c.ref != nil {
			w.storeRequest(c, c.ref["collectionId"], c.ref["requestId"])
			return
		}
		w.storeRequest(c, w.selectedCollectionID, "")
	}
	cx.OnKey("mod+s", save)
	newRequest := ui.IconButton{Icon: lucide.Plus, Label: tr("新建请求"), OnPress: func() { w.add(newTab().Request) }}
	closeTab := func(target *composer) {
		index := slices.Index(w.tabs, target)
		if index < 0 {
			return
		}
		w.cancelSend(target)
		w.tabs = slices.Delete(w.tabs, index, index+1)
		if w.active == target {
			w.active = nil
			if len(w.tabs) > 0 {
				w.active = w.tabs[min(index, len(w.tabs)-1)]
			}
		}
		if err := w.persistTabs(); err != nil {
			w.message.Set(err.Error())
		}
		w.redrawDetail()
	}
	options := make([]ui.Option[*composer], 0, len(w.tabs))
	for _, tab := range w.tabs {
		title := tab.Name
		if title == "" {
			title = tr("新请求")
		}
		if tab.historyID != "" {
			title = tr("发送历史") + " · " + title
		}
		tabText := func() string {
			w.sendTick.Get()
			if tab.sending {
				return "◌ " + title
			}
			return title
		}
		options = append(options, ui.Option[*composer]{Value: tab, Label: title, TestID: "http-tab-" + tab.id, Content: row(
			core.Text{ContentFunc: tabText, MaxLines: 1, Style: core.Style{MaxWidth: core.Pt(180)}},
			ui.IconButton{TestID: "http-tab-close-" + tab.id, Size: 22, Icon: lucide.X, Label: tr("关闭") + " " + title, OnPress: func() { closeTab(tab) }},
		)})
	}
	tabs := ui.Tabs[*composer]{TestID: "http-request-tabs", Variant: ui.TabsUnderline, Size: ui.SizeSmall, Label: tr("发送请求"), Options: options, Value: func() *composer { return w.active }, OnChange: func(tab *composer) {
		if slices.Contains(w.tabs, tab) {
			w.active = tab
			w.redrawDetail()
		}
	}}
	cx.OnKey("mod+w", func() { closeTab(c) })
	remote := core.NewSignal(cx, c.remote)
	source := ui.Button{TestID: "http-send-location", Variant: ui.ButtonOutline, Style: autoButtonStyle(), TextFunc: func() string {
		if remote.Get() {
			return tr("服务端发送")
		}
		return tr("本机发送")
	}, OnPress: func() { c.remote = !c.remote; remote.Set(c.remote) }}
	methodOptions := make([]ui.Option[string], 0, len(requestMethodNames)+1)
	for _, method := range requestMethodNames {
		methodOptions = append(methodOptions, ui.Option[string]{Value: method, Label: method, TestID: "http-method-" + strings.ToLower(method)})
	}
	methodOptions = append(methodOptions, ui.Option[string]{Value: "CUSTOM", Label: tr("自定义方法"), TestID: "http-method-custom"})
	methodControls := []node{ui.Select[string]{Placement: core.PlaceBottom, Style: selectStyle(160),
		TestID:  "http-method",
		Options: methodOptions,
		Value: func() string {
			if slices.Contains(requestMethodNames, c.Method) {
				return c.Method
			}
			return "CUSTOM"
		},
		OnChange: func(value string) {
			if value == "CUSTOM" {
				if slices.Contains(requestMethodNames, c.Method) {
					c.Method = ""
				}
			} else {
				c.Method = value
			}
			w.redrawDetail()
		},
	}}
	if !slices.Contains(requestMethodNames, c.Method) {
		method := core.NewSignal(cx, c.Method)
		methodControls = append(methodControls, desktopInput{TestID: "http-custom-method", Style: core.Style{Width: core.Pt(100), MinWidth: core.Pt(0), FlexShrink: core.Shrink(1)}, Placeholder: tr("自定义方法"), Value: method.Get, OnChange: func(value string) {
			wasCustom := !slices.Contains(requestMethodNames, c.Method)
			c.Method = value
			method.Set(value)
			if wasCustom != !slices.Contains(requestMethodNames, c.Method) {
				w.redrawDetail()
			}
		}})
	}
	methodEditor := core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, MaxWidth: core.Pct(55), FlexShrink: core.Shrink(1), Gap: 4}, Children: methodControls}
	description := core.NewSignal(cx, c.Description)
	descriptionField := desktopInput{TestID: "http-description", Placeholder: tr("请求说明"), Multiline: true, Value: description.Get, OnChange: func(value string) {
		c.Description = value
		description.Set(value)
	}, Style: core.Style{Height: core.Pt(56)}}
	address := core.NewSignal(cx, c.URL)
	urlField := desktopInput{TestID: "http-url", Placeholder: "https://", Value: address.Get,
		OnChange: func(v string) { c.URL = v; address.Set(v) },
		OnSubmit: func(string) { send() },
		OnBlur: func() {
			if c != w.active || w.page != "client" || c.sending {
				return
			}
			before := c.URL
			previousPaths := c.PathParams
			if err := c.syncURL(); err != nil {
				w.message.Set(err.Error())
				return
			}
			address.Set(c.URL)
			if before != c.URL || !slices.EqualFunc(previousPaths, c.PathParams, func(a, b pair) bool { return a.ID == b.ID && a.Key == b.Key }) {
				w.redrawDetail()
			}
		}}
	action := ui.Button{Style: autoButtonStyle(), Icon: lucide.Send, TestID: "http-send", Text: tr("发送"), Disabled: func() bool { return strings.TrimSpace(address.Get()) == "" }, OnPress: send}
	if c.sending {
		action = ui.Button{Style: autoButtonStyle(), Icon: lucide.Square, TestID: "http-stop", Text: tr("停止"), Label: tr("停止当前请求"), OnPress: func() { w.cancelSend(c) }}
	}
	header := []node{row(
		core.Scroll{Horizontal: true, HideIndicator: true, TestID: "request-tabs-scroll", Style: core.Style{Height: core.Pt(36), FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0)}, Children: []node{tabs}}, newRequest,
		w.environmentPicker(),
	),
		row(methodEditor, grow(withVariableHint(cx, urlField, &c.URL, c.env)), action)}
	if w.server != w.local {
		header = append(header, label(tr("请求与响应历史将保存到 ")+w.server))
	}
	nodes := []node{row(grow(fieldWithID(cx, &c.Name, tr("请求名"), false, "http-request-name")), source)}
	nodes = append(nodes, descriptionField)
	keyVersion := core.NewSignal(cx, 0)
	keyChanged := func() { keyVersion.Update(func(i int) int { return i + 1 }) }
	section := core.NewSignal(cx, c.section)
	selectSection := func(s string) {
		if s == "参数" {
			if err := c.syncURL(); err != nil {
				w.message.Set(err.Error())
				return
			}
		}
		address.Set(c.URL)
		c.section = s
		section.Set(s)
	}
	nodes = append(nodes, core.Dynamic(func(*core.Scope) node {
		keyVersion.Get()
		section.Get()
		var sectionOptions []ui.Option[string]
		for _, s := range []string{"参数", "请求头", "认证", "正文", "环境"} {
			title := tr(s)
			count := 0
			switch s {
			case "参数":
				count = enabledKeys(c.Params) + enabledKeys(c.PathParams)
			case "请求头":
				count = enabledKeys(c.Headers)
			}
			if count > 0 {
				title += fmt.Sprintf(" (%d)", count)
			}
			sectionOptions = append(sectionOptions, ui.Option[string]{Value: s, Label: title})
		}
		return ui.Tabs[string]{Variant: ui.TabsUnderline, Size: ui.SizeSmall, Label: tr("请求编辑器"), Options: sectionOptions, Value: func() string { return c.section }, OnChange: selectSection}
	}))
	nodes = append(nodes, core.Dynamic(func(cx *core.Scope) node {
		var nodes []node
		switch section.Get() {
		case "参数":
			nodes = append(nodes, w.pairSection(cx, c, "路径", keyChanged)...)
			nodes = append(nodes, w.pairSection(cx, c, "查询", keyChanged)...)

		case "保存":
			if groups, err := decodeLibrary(w.read("collections")); err == nil {
				for _, g := range groups {
					nodes = append(nodes, primaryBtn(tr("另存至 ")+str(g, "name"), func() { w.storeRequest(c, str(g, "id"), "") }))
				}
				nodes = append(nodes, primaryBtn(tr("新建集合并保存"), func() {
					w.namePrompt("新建集合", "", func(name string) { w.storeRequest(c, "", "", name) })
				}))
			} else {
				nodes = append(nodes, label(err.Error()))
			}
		case "正文":
			nodes = append(nodes, w.picker(c.BodyMode, "none json xml text form-urlencoded form-data binary", 192, func(v string) {
				c.BodyMode = v
			}))
			switch c.BodyMode {
			case "binary":
				nodes = append(nodes, row(btn(tr("选择文件"), func() { w.requestFile(cx, c, nil) }), label(c.BodyFileName), btn(tr("移除"), func() { c.BodyFileName = ""; c.file = ""; w.redrawDetail() })))
			case "json", "xml", "text":
				if c.BodyMode == "json" || c.BodyMode == "xml" {
					editor := codeEditor(&c.Body, tr("请求体"), c.BodyMode, "http-body-editor", 8)
					nodes = append(nodes, withVariableHint(cx, editorWithFormat(editor, w.formatButton(c.BodyMode, &c.Body)), &c.Body, c.env))
				} else {
					nodes = append(nodes, withVariableHint(cx, field(cx, &c.Body, tr("请求体"), true), &c.Body, c.env))
				}
			case "form-data", "form-urlencoded":
				nodes = append(nodes, w.pairSection(cx, c, "表单", nil)...)
			}
		case "认证":
			nodes = append(nodes, w.picker(c.Auth, "inherit none basic bearer api-key", 216, func(kind string) { c.Auth = kind }))
			switch c.Auth {
			case "inherit":
				if g := w.effectiveDraft(c).defaults; g != nil {
					nodes = append(nodes, label(tr("集合配置")+" · "+optionText(g.Auth.Type)))
				} else {
					nodes = append(nodes, label(tr("没有关联集合")))
				}
			case "basic":
				nodes = append(nodes, withVariableHint(cx, field(cx, &c.AuthValue, tr("用户名"), false), &c.AuthValue, c.env), withVariableHint(cx, masked(cx, &c.AuthPassword, tr("密码")), &c.AuthPassword, c.env))
			case "bearer":
				nodes = append(nodes, withVariableHint(cx, masked(cx, &c.AuthValue, "Token"), &c.AuthValue, c.env))
			case "api-key":
				nodes = append(nodes, row(grow(withVariableHint(cx, field(cx, &c.APIKeyName, "Key", false), &c.APIKeyName, c.env)), grow(withVariableHint(cx, masked(cx, &c.APIKeyValue, tr("值")), &c.APIKeyValue, c.env)), choice(cx, &c.APIKeyLocation, "header query", 112)))
			}
		case "环境":
			var envs []environment
			json.Unmarshal([]byte(w.read("environments")), &envs)
			nodes = append(nodes, label(tr("当前环境  ")+c.env.Name), btn(tr("无环境"), func() { c.env = environment{}; c.remote = false; w.redrawDetail() }))
			for _, env := range envs {
				nodes = append(nodes, btn(env.Name, func() { w.selectEnv(env.ID) }))
			}
		default:
			nodes = append(nodes, w.pairSection(cx, c, c.section, keyChanged)...)
		}
		if c.section != "保存" {
			nodes = append(nodes, row(primaryBtn(tr("保存"), save), btn(tr("另存为"), func() { c.beforeSave = c.section; selectSection("保存") }), btn("cURL", func() { w.send(c, true) })))
		}
		return core.View{Style: core.Style{Gap: 10}, Children: nodes}
	}))
	requestEditor := scroll(nodes...)
	axis := base.Horizontal
	editor := ui.ResizablePanelGroup{TestID: "http-request-response-split", Axis: axis, HandleLabel: tr("调整请求与响应分隔线"), Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), Height: core.Pct(100), MinWidth: core.Pt(0), MinHeight: core.Pt(0)}, OnResize: func(sizes []core.Points) {
		if len(sizes) > 0 {
			w.requestPanelWidth = sizes[0]
		}
	}, Panels: []base.ResizablePanel{
		{TestID: "http-request-form-panel", Size: func() core.Points { return w.requestPanelWidth }, MinSize: 320, Children: []node{requestEditor}},
		{TestID: "http-response-panel", MinSize: 280, Children: []node{w.responseView(cx, c)}},
	}}
	return core.View{Style: core.Style{Direction: core.Column, FlexGrow: 1, FlexBasis: core.Pt(0), MinHeight: core.Pt(0), MinWidth: core.Pt(0)}, Children: []node{stack(header...), editor}}
}

func (w *workspace) environmentEditor(env environment) {
	w.detail = w.environmentForm(env)
	w.redraw()
}

func (w *workspace) environmentForm(env environment) func(*core.Scope) node {
	if env.SendLocation == "" {
		env.SendLocation = "server"
	}
	persist := func(explicit bool) {
		envs, _, err := w.environments()
		if err != nil {
			w.message.Set(err.Error())
			return
		}
		i := slices.IndexFunc(envs, func(e environment) bool { return e.ID == env.ID })
		if i < 0 {
			return
		}
		previous := envs[i].Name
		if !explicit {
			envs[i].Variables = env.Variables
			envs[i].SendLocation = env.SendLocation
		} else {
			env.Name = strings.TrimSpace(env.Name)
			envs[i] = env
		}
		w.persistEnvs(envs, env.ID, true)
		if explicit && env.Name != previous {
			current, _, _ := w.environments()
			env.Name = current[i].Name
			w.redraw()
		}
	}
	save := func() { persist(true) }
	return func(cx *core.Scope) node {
		summary := activeEnvironmentSummary.Use(cx)
		if summary == nil {
			summary = core.NewSignal(cx, environmentSummary{env.SendLocation, len(env.Variables)})
		}
		change := func() { persist(false); summary.Set(environmentSummary{env.SendLocation, len(env.Variables)}) }
		cx.OnKey("mod+s", save)
		input := func(p *string, hint, id string, name bool) node {
			value := core.NewSignal(cx, *p)
			field := desktopInput{TestID: id, Placeholder: tr(hint), Value: value.Get, OnChange: func(v string) {
				*p = v
				value.Set(v)
				if !name {
					persist(false)
				}
			}}
			if name {
				field.OnSubmit = func(string) { save() }
				field.OnBlur = func() {
					envs, _, _ := w.environments()
					if old := lookupEnv(envs, env.ID); old != nil && old.Name != env.Name {
						save()
					}
				}
			}
			return field
		}
		header := input(&env.Name, "环境名称", "environment-name", true)
		variableCount := core.NewSignal(cx, len(env.Variables))
		resize := func() { change(); variableCount.Set(len(env.Variables)) }
		add := ui.Button{TestID: "environment-add-variable", Variant: ui.ButtonOutline, Icon: lucide.Plus, Text: tr("添加变量"), OnPress: func() { env.Variables = append(env.Variables, pair{ID: uuid.NewString(), Enabled: true}); resize() }}
		toolbar := row(grow(core.Text{ContentFunc: func() string { return fmt.Sprintf("%s (%d)", tr("环境变量"), summary.Get().variables) }}), add)
		table := core.Dynamic(func(cx *core.Scope) node {
			variableCount.Get()
			var rows [][]node
			for i := range env.Variables {
				p := &env.Variables[i]
				rows = append(rows, []node{pairEnabled(cx, "environment", p, change), input(&p.Key, "变量", "environment-key-"+p.ID, false), input(&p.Value, "值", "environment-value-"+p.ID, false), input(&p.Description, "说明", "environment-description-"+p.ID, false), pairRemove("environment", p, func() { env.Variables = slices.Delete(env.Variables, i, i+1); resize() })})
			}
			return pairTable("environment-table", "环境变量", false, false, rows)
		})
		location := ui.Tabs[string]{TestID: "environment-location", Label: tr("发送位置"), Size: ui.SizeSmall,
			Options: []ui.Option[string]{{Value: "browser", Label: tr("本机发送")}, {Value: "server", Label: tr("服务端发送")}},
			Value: func() string {
				if summary.Get().location == "browser" {
					return "browser"
				}
				return "server"
			}, OnChange: func(v string) {
				if v != env.SendLocation {
					env.SendLocation = v
					change()
				}
			}}
		return core.View{Style: core.Style{Direction: core.Column, FlexGrow: 1, FlexBasis: core.Pt(0), MinHeight: core.Pt(0)}, Children: []node{stack(header, row(label(tr("发送位置")), location), toolbar), scroll(table, row(primaryBtn(tr("保存环境"), save)))}}
	}
}

func (group collection) paths() map[string]string {
	paths := map[string]string{"": tr("根目录")}
	parents := map[string]requestFolder{}
	for _, folder := range group.Folders {
		parents[folder.ID] = folder
	}
	for _, folder := range group.Folders {
		parts := []string{folder.Name}
		for id := folder.ParentID; id != "" && len(parts) <= len(parents); {
			parent, ok := parents[id]
			if !ok {
				break
			}
			parts = append(parts, parent.Name)
			id = parent.ParentID
		}
		slices.Reverse(parts)
		paths[folder.ID] = strings.Join(parts, " / ")
	}
	return paths
}
