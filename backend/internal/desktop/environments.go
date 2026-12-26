package desktop

import (
	"context"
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

func (w *workspace) newEnvironment() {
	w.namePrompt("新建环境", "", func(name string) {
		envs, _, err := w.environments()
		if err != nil {
			w.message.Set(err.Error())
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
			if strings.EqualFold(strings.TrimSpace(env.Name), name) {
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
		return env, errors.New(tr("无效的 Postman 环境文件"))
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
		values = append(values, object{"key": v.Key, "value": v.Value, "enabled": v.Enabled, "type": "default", "description": v.Description})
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

type environmentWrite struct {
	failed   bool
	original string
	raw      string
	running  bool
	after    func()
}

// Navigation normally cancels the current operation. Finish the most recent
// environment snapshot first so a subsequent GET sees the edited variables.
func (w *workspace) afterEnvironmentWrite(next func()) bool {
	if w.envWrite == nil {
		return false
	}
	w.envWrite.after = next
	w.flushEnvironment()
	return true
}

func (w *workspace) flushEnvironment() {
	write := w.envWrite
	if write.running {
		return
	}
	write.running = true
	raw, server, path := write.raw, w.server, w.base()+"/http-data/environments"
	w.message.Set(tr("正在保存环境…"))
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_, err := call(ctx, server, "PUT", path, object{"value": raw})
		w.cx.Post(func() {
			if w.envWrite != write {
				return
			}
			write.running = false
			if err == nil {
				write.original = raw
			}
			if write.raw != raw {
				w.flushEnvironment()
				return
			}
			if err != nil {
				write.after = nil
				write.failed = true
				w.message.Set(err.Error())
				w.redraw()
				return
			}
			w.envWrite = nil
			w.message.Set("")
			w.syncEnvironment()
			if write.failed {
				w.redraw()
			}
			if write.after != nil {
				write.after()
			}
		})
	}()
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
		if w.envWrite == nil {
			w.envWrite = &environmentWrite{original: w.read("environments")}
		}
		data["environments"] = raw
		w.envWrite.raw = raw
		w.flushEnvironment()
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

func (w *workspace) environmentPage(cx *core.Scope) node {
	envs, active, err := w.environments()
	if err != nil {
		return scroll(label(err.Error()))
	}
	header := row(grow(label(tr("环境设置"))), ui.IconButton{TestID: "environment-add", Icon: lucide.Plus, Label: tr("新建环境"), OnPress: w.newEnvironment})
	if pending := w.envWrite; pending != nil && !pending.running {
		header = stack(header, row(btn(tr("重试保存"), func() {
			if w.envWrite == pending && !pending.running {
				w.flushEnvironment()
				w.redraw()
			}
		}), btn(tr("放弃未保存的更改"), func() {
			if w.envWrite != pending || pending.running {
				return
			}
			w.data["data"].(object)["environments"] = pending.original
			w.envWrite = nil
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
	importButton := btn(tr("导入 Postman 环境"), func() {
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
	var nodes []node
	for _, env := range envs {
		variant, icon := ui.ButtonGhost, lucide.Globe
		if env.ID == active {
			variant, icon = ui.ButtonOutline, lucide.Check
		}
		actions := []node{grow(ui.Button{TestID: "environment-select-" + env.ID, Text: env.Name, Variant: variant, Icon: icon, OnPress: func() {
			if env.ID == active {
				w.environmentEditor(env)
				return
			}
			w.selectEnv(env.ID)
		}})}
		actions = append(actions, ui.IconButton{Label: tr("导出") + " " + env.Name, Icon: lucide.Download, OnPress: func() {
			w.document(env.Name, exportEnv(env), nil, postmanFilename(env.Name, ".postman_environment.json"))
		}}, ui.IconButton{Label: tr("删除") + " " + env.Name, Icon: lucide.Trash, OnPress: func() {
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
		}})
		nodes = append(nodes, row(actions...))
	}
	right := scroll(label(tr("环境变量")))
	if w.detail != nil {
		right = w.detail(cx)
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
			}, MinSize: 220, Children: []node{stack(header), scroll(nodes...), stack(importButton)}},
			{TestID: "environment-editor", MinSize: 420, Children: []node{right}},
		}}
}
