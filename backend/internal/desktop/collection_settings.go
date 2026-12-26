package desktop

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/nsgo-dev/nsgo/core"
)

type collectionAuth struct {
	Type           string `json:"type"`
	AuthValue      string `json:"authValue"`
	AuthPassword   string `json:"authPassword"`
	APIKeyName     string `json:"apiKeyName"`
	APIKeyValue    string `json:"apiKeyValue"`
	APIKeyLocation string `json:"apiKeyLocation"`
}
type collectionSettings struct {
	Headers []pair         `json:"headers"`
	Auth    collectionAuth `json:"auth"`
}

func (a collectionAuth) request() draft {
	return draft{Auth: a.Type, AuthValue: a.AuthValue, AuthPassword: a.AuthPassword, APIKeyName: a.APIKeyName, APIKeyValue: a.APIKeyValue, APIKeyLocation: a.APIKeyLocation}
}

func groupSettings(g object) collectionSettings {
	s := collectionSettings{Headers: []pair{}, Auth: collectionAuth{Type: "none", APIKeyLocation: "header"}}
	json.Unmarshal([]byte(pretty(g["settings"])), &s)
	return s
}

func (w *workspace) collectionEditor(data libraryData, g object) {
	w.selectedCollectionID = str(g, "id")
	s := groupSettings(g)
	env := w.selectedEnvironment()
	save := func() {
		settings, _ := g["settings"].(object)
		if settings == nil {
			settings = object{}
		}
		settings["auth"] = s.Auth
		settings["headers"] = s.Headers
		g["settings"] = settings
		w.commitLibrary(data, nil)
	}
	w.detail = func(cx *core.Scope) node {
		cx.OnKey("mod+s", save)
		a := &s.Auth
		nodes := []node{label(tr("集合设置 · ") + str(g, "name")),
			label(tr("默认认证")), w.picker(a.Type, "none basic bearer api-key", func(v string) { a.Type = v })}
		switch a.Type {
		case "basic":
			nodes = append(nodes, withVariableHint(cx, field(cx, &a.AuthValue, tr("用户名"), false), &a.AuthValue, env), withVariableHint(cx, masked(cx, &a.AuthPassword, tr("密码")), &a.AuthPassword, env))
		case "bearer":
			nodes = append(nodes, withVariableHint(cx, masked(cx, &a.AuthValue, "Token"), &a.AuthValue, env))
		case "api-key":
			nodes = append(nodes, withVariableHint(cx, field(cx, &a.APIKeyName, "Key", false), &a.APIKeyName, env), withVariableHint(cx, masked(cx, &a.APIKeyValue, "Value"), &a.APIKeyValue, env), choice(cx, &a.APIKeyLocation, "header query"))
		}
		nodes = append(nodes, label(tr("公共请求头 · 同名请求头以单条请求为准")))
		if len(s.Headers) > 0 {
			nodes = append(nodes, pairColumns(false, false))
		}
		for i := range s.Headers {
			h := &s.Headers[i]
			nodes = append(nodes, row(pairEnabled("collection-header", h, w.redraw), grow(suggestions(cx, &h.Key, tr("名称"), "collection-header-key-"+h.ID, func() []string { return commonHeaders }, env)), grow(suggestions(cx, &h.Value, tr("值"), "collection-header-value-"+h.ID, func() []string { return commonHeaderValues[strings.ToLower(strings.TrimSpace(h.Key))] }, env)), grow(field(cx, &h.Description, tr("说明"), false)), pairRemove("collection-header", h, func() { s.Headers = slices.Delete(s.Headers, i, i+1); w.redraw() })))
		}
		nodes = append(nodes, btn(tr("添加请求头"), func() { s.Headers = append(s.Headers, pair{ID: uuid.NewString(), Enabled: true}); w.redraw() }))
		return scroll(append(nodes, row(primaryBtn(tr("保存"), save), btn(tr("取消"), w.closeDetail)))...)
	}
	w.redraw()
}

func (w *workspace) effectiveDraft(c *composer) draft {
	d := c.draft
	if c.ref != nil {
		data, e := decodeLibrary(w.read("collections"))
		if e == nil {
			s := groupSettings(lookup(data, c.ref["collectionId"]))
			d.defaults = &s
		}
	}
	return d
}
