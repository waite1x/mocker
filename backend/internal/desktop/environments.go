package desktop

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

func defaultEnv() environment {
	return environment{ID: uuid.NewString(), Name: tr("开发环境"), Variables: []pair{}, SendLocation: "server"}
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

func (w *workspace) saveEnvs(envs []environment, active string) {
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

func (w *workspace) environmentPage() []node {
	envs, active, err := w.environments()
	if err != nil {
		return []node{label(err.Error())}
	}
	nodes := []node{row(btn(tr("新建环境"), func() { e := defaultEnv(); e.Name = ""; w.environmentEditor(e) }), btn(tr("导入 Postman 环境"), func() {
		w.importDocument(tr("导入环境"), func(s, fileName string) {
			env, err := importEnv(s, importedBaseName(fileName))
			if err != nil {
				w.message.Set(err.Error())
				return
			}
			w.saveEnvs(append(envs, env), env.ID)
		})
	}))}
	for i, env := range envs {
		title := env.Name
		if env.ID == active {
			title = "● " + title
		}
		actions := []node{grow(btn(title, func() {
			if env.ID == active {
				w.environmentEditor(env)
				return
			}
			w.selectEnv(env.ID)
		}))}
		actions = append(actions, btn(tr("导出"), func() {
			w.document(env.Name, exportEnv(env), nil, postmanFilename(env.Name, ".postman_environment.json"))
		}), btn(tr("删除"), func() {
			w.confirmPrompt(tr("确认删除环境「")+env.Name+tr("」？"), func() {
				next := slices.Delete(slices.Clone(envs), i, i+1)
				if active == env.ID && len(next) > 0 {
					active = next[0].ID
				}
				w.saveEnvs(next, active)
			})
		}))
		nodes = append(nodes, row(actions...))
	}
	return nodes
}
