package desktop

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

func defaultEnv() environment {
	return environment{ID: uuid.NewString(), Name: tr("开发环境"), Variables: []pair{}, SendLocation: "server"}
}

func (w *workspace) environmentNamePrompt(id, currentName string) {
	title := "新建环境"
	if id != "" {
		title = "重命名"
	}
	w.namePrompt(title, currentName, func(name string) {
		envs, active, err := w.environments()
		if err != nil {
			w.message.Set(err.Error())
			return
		}
		if id != "" {
			if env := lookupEnv(envs, id); env != nil && env.Name != name {
				env.Name = name
				w.saveEnvs(envs, active)
			}
			return
		}
		env := defaultEnv()
		env.Name = name
		w.saveEnvs(append(envs, env), env.ID)
	})
	w.nameDialogValidate = func(name string) string {
		envs, _, err := w.environments()
		if err != nil {
			return err.Error()
		}
		for _, env := range envs {
			if env.ID != id && strings.EqualFold(strings.TrimSpace(env.Name), name) {
				return fmt.Sprintf(tr("环境名称 %q 已存在"), name)
			}
		}
		return ""
	}
}

func importEnv(raw string, fallbackName ...string) (environment, error) {
	var doc object
	env := defaultEnv()
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return env, err
	}
	values, ok := doc["values"].([]any)
	if !ok || len(values) != len(list(values)) {
		return env, errors.New(tr("无效的环境文件"))
	}
	if name := strings.TrimSpace(str(doc, "name")); name != "" {
		env.Name = name
	} else if len(fallbackName) > 0 && strings.TrimSpace(fallbackName[0]) != "" {
		env.Name = strings.TrimSpace(fallbackName[0])
	}
	if doc["sendLocation"] == "browser" {
		env.SendLocation = "browser"
	}
	for _, v := range list(values) {
		env.Variables = append(env.Variables, pair{ID: uuid.NewString(), Key: str(v, "key"), Value: str(v, "value"), Description: str(v, "description"), Enabled: v["enabled"] != false})
	}
	return env, nil
}

func exportEnv(env environment) string {
	values := []object{}
	for _, v := range env.Variables {
		item := object{"key": v.Key, "value": v.Value, "enabled": v.Enabled, "type": "default"}
		if v.Description != "" {
			item["description"] = v.Description
		}
		values = append(values, item)
	}
	if env.SendLocation == "" {
		env.SendLocation = "server"
	}
	return pretty(object{"name": env.Name, "values": values, "sendLocation": env.SendLocation, "_postman_variable_scope": "environment", "_postman_exported_at": time.Now().UTC().Format(time.RFC3339Nano), "_postman_exported_using": "ReqMocker"})
}

func (w *workspace) environments() ([]environment, string, error) {
	var envs []environment
	var active string
	if e := json.Unmarshal([]byte(w.read("environments")), &envs); e != nil {
		return nil, "", e
	}
	json.Unmarshal([]byte(w.read("active-environment")), &active)
	if len(envs) > 0 && !slices.ContainsFunc(envs, func(e environment) bool { return e.ID == active }) {
		active = envs[0].ID
	}
	return envs, active, nil
}

func (w *workspace) syncEnvironment() {
	envs, active, err := w.environments()
	if err != nil {
		w.message.Set(err.Error())
		return
	}
	chosen := environment{}
	for _, env := range envs {
		if env.ID == active {
			chosen = env
			break
		}
	}
	for _, c := range w.tabs {
		if c.env.ID != chosen.ID || c.env.SendLocation != chosen.SendLocation {
			c.remote = chosen.ID != "" && chosen.SendLocation != "browser"
		}
		c.env = chosen
	}
}

func (w *workspace) selectEnv(id string) {
	w.api("PUT", w.base()+"/http-data/active-environment", object{"value": pretty(id)}, func(object) {
		current, _ := w.data["data"].(object)
		if current != nil {
			current["active-environment"] = pretty(id)
		}
		w.detail = nil
		w.syncEnvironment()
		if w.page == "environments" {
			if envs, _, err := w.environments(); err == nil {
				if env := lookupEnv(envs, id); env != nil {
					w.environmentEditor(*env)
				}
			}
		}
	})
}

func (w *workspace) saveEnvs(envs []environment, active string) {
	w.persistEnvs(envs, active, false)
}

func (w *workspace) persistEnvs(envs []environment, active string, editing bool) {
	data, ok := w.data["data"].(object)
	if !ok {
		w.message.Set(tr("请先加载项目数据"))
		return
	}
	if len(envs) == 0 {
		envs = append(envs, defaultEnv())
		active = envs[0].ID
	}
	names := map[string]bool{}
	for i := range envs {
		envs[i].Name = strings.TrimSpace(envs[i].Name)
		name := strings.ToLower(envs[i].Name)
		if name == "" {
			w.message.Set(tr("请输入环境名称"))
			return
		}
		if names[name] {
			w.message.Set(fmt.Sprintf(tr("环境名称 %q 已存在"), envs[i].Name))
			return
		}
		names[name] = true
	}
	raw := pretty(envs)
	if editing {
		w.autosave("environments", raw)
		return
	}
	w.api("PUT", w.base()+"/http-data/environments", object{"value": raw}, func(object) {
		data["environments"] = raw
		if str(data, "active-environment") != pretty(active) {
			w.selectEnv(active)
		} else {
			w.detail = nil
			w.syncEnvironment()
			if w.page == "environments" {
				if env := lookupEnv(envs, active); env != nil {
					w.environmentEditor(*env)
				}
			}
		}
	})
}

func lookupEnv(envs []environment, id string) *environment {
	for i := range envs {
		if envs[i].ID == id {
			return &envs[i]
		}
	}
	return nil
}

type environmentSummary struct {
	location  string
	variables int
}

var activeEnvironmentSummary = core.NewKey[*core.Signal[environmentSummary]]("environment-summary", nil)

func (w *workspace) environmentPage(cx *core.Scope) node {
	envs, active, err := w.environments()
	if err != nil {
		return scroll(label(err.Error()))
	}
	if selected := lookupEnv(envs, active); selected != nil {
		activeEnvironmentSummary.Provide(cx, core.NewSignal(cx, environmentSummary{selected.SendLocation, len(selected.Variables)}))
	}
	header := row(grow(label(tr("环境设置"))), w.environmentMenu(active))
	if pending := w.pendingWrite; pending != nil && pending.key == "environments" && !pending.running {
		header = stack(header, row(btn(tr("重试保存"), func() {
			if w.pendingWrite == pending && !pending.running {
				w.flushWorkspaceWrite()
				w.redraw()
			}
		}), btn(tr("放弃未保存的更改"), func() {
			if w.pendingWrite != pending || pending.running {
				return
			}
			w.data["data"].(object)["environments"] = pending.original
			w.pendingWrite = nil
			w.message.Set("")
			w.syncEnvironment()
			if restored, selected, err := w.environments(); err == nil {
				if env := lookupEnv(restored, selected); env != nil {
					w.environmentEditor(*env)
				}
			}
			w.redraw()
		})))
	}
	var nodes []node
	for _, env := range envs {
		nodes = append(nodes, w.environmentRow(cx, env, env.ID == active))
	}
	right := scroll(label(tr("环境变量")))
	if w.detail != nil {
		right = w.detail(cx)
	} else if selected := lookupEnv(envs, active); selected != nil {
		right = w.environmentForm(*selected)(cx)
	}
	return ui.ResizablePanelGroup{TestID: "environment-split", Axis: base.Horizontal, HandleLabel: tr("调整目录宽度"),
		Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinHeight: core.Pt(0), MinWidth: core.Pt(0)},
		OnResize: func(sizes []core.Points) {
			if len(sizes) > 0 {
				w.environmentWidth = sizes[0]
			}
		},
		Panels: []base.ResizablePanel{
			{TestID: "environment-list", Size: func() core.Points {
				if w.environmentWidth == 0 {
					return 288
				}
				return w.environmentWidth
			}, MinSize: 220, Children: []node{stack(header), scroll(nodes...)}},
			{TestID: "environment-editor", MinSize: 420, Children: []node{right}},
		}}
}

func (w *workspace) environmentMenu(active string) node {
	var menu treeActions
	menu.add("新建环境", lucide.Plus, func() { w.environmentNamePrompt("", "") })
	menu.add("导入环境", lucide.FilePlus, func() {
		w.importDocument(tr("导入环境"), func(s, fileName string) {
			env, err := importEnv(s, importedBaseName(fileName))
			if err != nil {
				w.message.Set(err.Error())
				return
			}
			current, _, err := w.environments()
			if err != nil {
				w.message.Set(err.Error())
				return
			}
			w.saveEnvs(append(current, env), env.ID)
		})
	})
	menu = append(menu, ui.MenuItem{Text: tr("导出环境"), Icon: lucide.Download, Disabled: func() bool { return active == "" }, OnSelect: func() {
		envs, id, err := w.environments()
		if err != nil {
			w.message.Set(err.Error())
			return
		}
		if env := lookupEnv(envs, id); env != nil {
			w.exportDocument(tr("导出环境"), env.Name, exportEnv(*env), postmanFilename(env.Name, ".postman_environment.json"))
		}
	}})
	return ui.Menu{TestID: "environment-menu", Placement: core.PlaceBottom, Label: tr("环境操作"), Trigger: ui.Button{Variant: ui.ButtonGhost, Icon: lucide.Plus, Label: tr("环境操作")}, Children: menu}
}

func (w *workspace) environmentRow(cx *core.Scope, env environment, selected bool) node {
	var menu treeActions
	menu.add("重命名", lucide.Pencil, func() { w.environmentNamePrompt(env.ID, env.Name) })
	menu.add("删除", lucide.Trash, func() {
		w.confirmPrompt(tr("确认删除环境「")+env.Name+tr("」？"), func() {
			current, active, err := w.environments()
			if err != nil {
				w.message.Set(err.Error())
				return
			}
			next := slices.DeleteFunc(current, func(e environment) bool { return e.ID == env.ID })
			if active == env.ID && len(next) > 0 {
				active = next[0].ID
			}
			w.saveEnvs(next, active)
		})
	})
	summary := activeEnvironmentSummary.Use(cx)
	subtitle := func() string {
		state := environmentSummary{env.SendLocation, len(env.Variables)}
		if selected {
			state = summary.Get()
		}
		location := tr("服务端发送")
		if state.location == "browser" {
			location = tr("本机发送")
		}
		return fmt.Sprintf("%s · %s (%d)", location, tr("环境变量"), state.variables)
	}
	icon := lucide.Globe
	color := core.ColorTextMuted
	if selected {
		icon = lucide.Check
		color = core.ColorAccent
	}
	item := base.Button{TestID: "environment-select-" + env.ID, Label: env.Name, Selected: func() bool { return selected },
		Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, Padding: core.All(10), CornerRadius: ui.RadiusControl, MinWidth: core.Pt(0), Hover: &core.Style{Background: core.ColorSurfaceHover}, Selected: &core.Style{Background: core.ColorAccent.Faded(.14)}},
		Children: []node{
			core.Icon{SVGFunc: icon, Style: core.Style{Width: core.Pt(16), Height: core.Pt(16), Color: color}},
			core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0), Gap: 3}, Children: []node{
				core.Text{Content: env.Name, MaxLines: 1, Style: ui.TypeBody.Merge(core.Style{TextOverflow: core.EllipsizeTail})},
				core.Text{ContentFunc: subtitle, MaxLines: 1, Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted, TextOverflow: core.EllipsizeTail})},
			}},
		}, OnPress: func(core.PressEvent) {
			if !selected {
				w.selectEnv(env.ID)
				return
			}
			w.closeDetail()
		}}
	return row(treeContextMenu(cx, "environment-context-"+env.ID, item, menu))
}
