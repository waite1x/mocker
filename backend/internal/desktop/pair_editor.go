package desktop

import (
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

func suggestions(cx *core.Scope, p *string, placeholder, testID string, choices func() []string, env environment) node {
	return suggestionInput(cx, p, placeholder, testID, choices, env, nil)
}

func suggestionInput(cx *core.Scope, p *string, placeholder, testID string, choices func() []string, env environment, keyChanged func()) node {
	value := core.NewSignal(cx, *p)
	change := func(s string) {
		changed := (*p == "") != (s == "")
		*p = s
		value.Set(s)
		if changed && keyChanged != nil {
			keyChanged()
		}
	}
	if choices == nil {
		input := ui.Input{TestID: testID, Placeholder: placeholder, Value: value.Get, OnChange: change}
		return withVariableHint(cx, input, p, env)
	}
	query := core.NewSignal(cx, "")
	options := func() []ui.Option[string] {
		values := slices.Clone(choices())
		if *p != "" && !slices.Contains(values, *p) {
			values = append(values, *p)
		}
		items := make([]ui.Option[string], 0, len(values))
		seen := map[string]bool{}
		for _, text := range values {
			if text == "" || seen[text] {
				continue
			}
			seen[text] = true
			items = append(items, ui.Option[string]{Value: text, Label: text})
		}
		return items
	}
	autocomplete := ui.Combobox[string]{
		TestID:      testID,
		Label:       placeholder,
		OptionsFunc: options,
		Value: func() []string {
			if *p == "" {
				return nil
			}
			return []string{*p}
		},
		Query: func() *string {
			text := query.Get()
			return &text
		},
		OnQueryChange: func(text string) {
			query.Set(text)
			change(text)
		},
		OnChange: func(values []string) {
			if len(values) > 0 {
				change(values[0])
				query.Set("")
			}
		},
		Placeholder: placeholder,
		Empty:       tr("没有建议"),
		Style:       core.Style{FlexGrow: 1, MinWidth: core.Pt(0)},
	}
	return withVariableHint(cx, autocomplete, p, env)
}

func varChoices(env environment) []string {
	var choices []string
	for _, v := range env.Variables {
		if v.Enabled && strings.TrimSpace(v.Key) != "" {
			choices = append(choices, "{{"+v.Key+"}}")
		}
	}
	return choices
}

func (c *composer) changeType(p *pair, kind string) {
	wasFile := p.FieldType == "file"
	if wasFile || kind == "file" {
		delete(c.uploads, p.ID)
		p.FileContentType = ""
		p.FileName = ""
		p.Value = ""
		p.Multiple = kind == "file"
		p.Required = p.Multiple
	}
	p.FieldType = "text"
	p.ValueType = kind
	if kind == "file" {
		p.FieldType = "file"
		p.ValueType = "string"
	}
}

func enabledKeys(rows []pair) int {
	count := 0
	for _, p := range rows {
		if p.Enabled && p.Key != "" {
			count++
		}
	}
	return count
}

func pairControl(child node) node {
	return core.View{Style: core.Style{Width: core.Pt(24), AlignItems: core.AlignCenter}, Children: []node{child}}
}

func pairColumns(form, path bool) node {
	columns := []node{pairControl(core.View{})}
	for _, name := range []string{"名称", "类型", "值", "说明"} {
		if name == "类型" && !form {
			continue
		}
		columns = append(columns, grow(core.Text{Content: tr(name), MaxLines: 1, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})}))
	}
	if !path {
		columns = append(columns, pairControl(core.View{}))
	}
	return row(columns...)
}

func pairEnabled(prefix string, p *pair, changed func()) node {
	return pairControl(ui.Checkbox{TestID: prefix + "-enabled-" + p.ID, Label: tr("启用") + " " + p.Key,
		Checked: func() bool { return p.Enabled }, OnChange: func(checked bool) { p.Enabled = checked; changed() }})
}

func pairRemove(prefix string, p *pair, remove func()) node {
	return pairControl(ui.IconButton{TestID: prefix + "-remove-" + p.ID, Icon: lucide.Trash, Size: 22, Label: tr("移除") + " " + p.Key, OnPress: remove})
}

func (w *workspace) pairSection(cx *core.Scope, c *composer, section string, keyChanged func()) []node {
	params := map[string]*[]pair{"查询": &c.Params, "路径": &c.PathParams, "请求头": &c.Headers, "表单": &c.FormParams}[section]
	if params == nil {
		return nil
	}
	path, form, headers := section == "路径", section == "表单", section == "请求头"
	vars := varChoices(c.env)
	var nodes []node
	if path && len(*params) == 0 {
		nodes = append(nodes, label(tr("在路径中使用 {id} 添加参数")))
	} else if len(*params) > 0 {
		nodes = append(nodes, pairColumns(form, path))
	}
	for i := range *params {
		p := &(*params)[i]
		var key node
		switch {
		case path:
			key = ui.Input{Readonly: true, TestID: "http-pair-key-" + p.ID, Value: func() string { return p.Key }}
		case headers:
			key = suggestionInput(cx, &p.Key, tr("名称"), "http-pair-key-"+p.ID, func() []string { return commonHeaders }, c.env, keyChanged)
		default:
			key = suggestionInput(cx, &p.Key, tr("名称"), "http-pair-key-"+p.ID, nil, c.env, keyChanged)
		}
		cells := []node{pairEnabled("http-pair", p, w.redraw), grow(key)}
		if form {
			kind := p.ValueType
			if kind == "" {
				kind = "string"
			}
			if p.FieldType == "file" {
				kind = "file"
			}
			types := "string integer number boolean"
			if c.BodyMode == "form-data" {
				types += " file"
			}
			cells = append(cells, grow(w.picker(kind, types, func(v string) { c.changeType(p, v) })))
		}
		if form && p.FieldType == "file" {
			title := tr("选择文件")
			if len(c.uploads[p.ID]) != 0 {
				title = p.FileName
			}
			file := btn(title, func() { w.requestFile(cx, c, p) })
			if len(c.uploads[p.ID]) > 0 {
				file = row(grow(file), ui.IconButton{Size: 20, Icon: lucide.X, Label: tr("移除") + " " + title, OnPress: func() { delete(c.uploads, p.ID); p.FileName = ""; p.FileContentType = ""; w.redraw() }})
			}
			cells = append(cells, grow(file))
		} else {
			var choices func() []string
			if headers || len(vars) > 0 || len(p.Enum) > 0 || p.ValueType == "boolean" {
				choices = func() []string {
					options := slices.Clone(vars)
					if headers {
						options = append(options, commonHeaderValues[strings.ToLower(strings.TrimSpace(p.Key))]...)
					}
					if p.ValueType == "boolean" {
						options = append(options, "true", "false")
					}
					for _, v := range p.Enum {
						options = append(options, fmt.Sprint(v))
					}
					return options
				}
			}
			cells = append(cells, grow(suggestions(cx, &p.Value, tr("值"), "http-pair-value-"+p.ID, choices, c.env)))
		}
		cells = append(cells, grow(field(cx, &p.Description, tr("说明"), false)))
		if !path {
			cells = append(cells, pairRemove("http-pair", p, func() { delete(c.uploads, p.ID); *params = slices.Delete(*params, i, i+1); w.redraw() }))
		}
		nodes = append(nodes, row(cells...))
	}
	if !path {
		add := func(file bool) {
			p := pair{ID: uuid.NewString(), Enabled: true}
			if file {
				c.changeType(&p, "file")
			}
			*params = append(*params, p)
			w.redraw()
		}
		buttons := []node{btn(tr("添加参数"), func() { add(false) })}
		if form && c.BodyMode == "form-data" {
			buttons = append(buttons, btn(tr("添加文件"), func() { add(true) }))
		}
		nodes = append([]node{row(buttons...)}, nodes...)
	}
	return nodes
}
