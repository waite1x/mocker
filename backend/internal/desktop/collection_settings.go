package desktop

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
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

func (w *workspace) collectionEditor(g object) {
	id := str(g, "id")
	w.selectedCollectionID = id
	settings := groupSettings(g)
	section := "headers"
	save := func() {
		data := w.collectionTreeData
		current := lookup(data, id)
		if current == nil {
			return
		}
		values, _ := current["settings"].(object)
		if values == nil {
			values = object{}
		}
		values["auth"] = settings.Auth
		values["headers"] = settings.Headers
		current["settings"] = values
		raw, err := json.Marshal(data)
		if err != nil {
			w.message.Set(err.Error())
			return
		}
		w.autosave("collections", string(raw))
	}
	change := func() { save(); w.redrawDetail() }
	w.detail = func(cx *core.Scope) node {
		cx.OnKey("mod+s", save)
		env := w.selectedEnvironment()
		count := core.NewSignal(cx, enabledKeys(settings.Headers))
		muted := ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})
		nodes := []node{
			core.Text{Content: tr("集合配置"), Style: muted},
			core.Text{Content: str(g, "name"), Style: ui.TypeHeading},
			core.Text{Content: tr("这些请求头和认证设置会应用于此集合中的请求。"), Style: muted},
			core.Dynamic(func(*core.Scope) node {
				headers := tr("请求头")
				if n := count.Get(); n > 0 {
					headers += fmt.Sprintf(" (%d)", n)
				}
				return ui.Tabs[string]{TestID: "collection-settings-tabs", Label: tr("集合配置"), Variant: ui.TabsUnderline, Options: []ui.Option[string]{{Value: "headers", Label: headers}, {Value: "auth", Label: tr("授权")}}, Value: func() string { return section }, OnChange: func(v string) { section = v; w.redrawDetail() }}
			}),
		}
		if section == "headers" {
			var rows [][]node
			for i := range settings.Headers {
				h := &settings.Headers[i]
				input := func(p *string, hint, key string, choices func() []string) node {
					return editableSuggestion(cx, p, tr(hint), "collection-header-"+key+"-"+h.ID, choices, env, func(_, _ string) { save(); count.Set(enabledKeys(settings.Headers)) })
				}
				rows = append(rows, []node{pairEnabled(cx, "collection-header", h, func() { save(); count.Set(enabledKeys(settings.Headers)) }),
					input(&h.Key, "键", "key", func() []string { return commonHeaders }),
					input(&h.Value, "值", "value", func() []string { return commonHeaderValues[strings.ToLower(strings.TrimSpace(h.Key))] }),
					input(&h.Description, "说明", "description", nil),
					pairRemove("collection-header", h, func() { settings.Headers = slices.Delete(settings.Headers, i, i+1); change() })})
			}
			nodes = append(nodes, row(grow(label(tr("请求头"))), ui.Button{Text: tr("添加请求头"), Icon: lucide.Plus, Variant: ui.ButtonGhost, OnPress: func() {
				settings.Headers = append(settings.Headers, pair{ID: uuid.NewString(), Enabled: true})
				change()
			}}), pairTable("collection-header-table", "请求头", false, false, rows))
		} else {
			nodes = append(nodes, collectionAuthorization(cx, &settings.Auth, env, save, change))
		}
		return core.Scroll{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0)}, Children: []node{core.View{Style: core.Style{Width: core.Pct(100), MaxWidth: core.Pt(1024), AlignSelf: core.AlignCenter, Padding: core.All(16), Gap: 12}, Children: nodes}}}
	}
	w.redrawDetail()
}

func collectionAuthorization(cx *core.Scope, a *collectionAuth, env environment, save, change func()) node {
	input := func(p *string, hint, id string, masked bool) node {
		value := core.NewSignal(cx, *p)
		return withVariableHint(cx, desktopInput{TestID: "collection-auth-" + id, Placeholder: tr(hint), Masked: masked, Value: value.Get, OnChange: func(text string) { *p = text; value.Set(text); save() }}, p, env)
	}
	picker := ui.Select[string]{TestID: "collection-auth-type", Placement: core.PlaceBottom, Style: selectStyle(192), Options: []ui.Option[string]{
		{Value: "none", Label: tr("无")}, {Value: "bearer", Label: tr("Bearer 令牌")}, {Value: "basic", Label: tr("Basic 认证")}, {Value: "api-key", Label: tr("API 密钥")},
	}, Value: func() string { return a.Type }, OnChange: func(v string) { a.Type = v; change() }}
	nodes := []node{label(tr("授权")), picker}
	switch a.Type {
	case "bearer":
		nodes = append(nodes, input(&a.AuthValue, "令牌", "token", true))
	case "basic":
		nodes = append(nodes, row(grow(input(&a.AuthValue, "用户名", "username", false)), grow(input(&a.AuthPassword, "密码", "password", true))))
	case "api-key":
		location := ui.Select[string]{TestID: "collection-auth-location", Placement: core.PlaceBottom, Style: selectStyle(128), Options: []ui.Option[string]{{Value: "header", Label: tr("请求头")}, {Value: "query", Label: tr("参数")}}, Value: func() string { return a.APIKeyLocation }, OnChange: func(v string) { a.APIKeyLocation = v; change() }}
		nodes = append(nodes, row(grow(input(&a.APIKeyName, "键", "key", false)), grow(input(&a.APIKeyValue, "值", "value", false)), location))
	}
	return core.View{Style: core.Style{Width: core.Pct(100), MaxWidth: core.Pt(672), Gap: 8}, Children: nodes}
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
