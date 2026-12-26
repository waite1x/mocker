package desktop

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestEnvironmentWorkspace(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("{}")) }))
	defer server.Close()
	env := defaultEnv()
	env.Name = "Development"
	w := workspace{server: server.URL, page: "environments", project: "test", data: object{"data": object{
		"environments": pretty([]environment{env}), "active-environment": pretty(env.ID),
	}}}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		w.environmentEditor(env)
		return w.shell(cx)
	}, nsgotest.Size(1280, 800))
	list := a.Find("id:environment-list").Bounds()
	editor := a.Find("id:environment-editor").Bounds()
	if list.Size.Width < 220 || editor.Size.Width <= list.Size.Width || editor.Origin.X < list.Origin.X+list.Size.Width {
		t.Fatalf("environment panels list=%#v editor=%#v", list, editor)
	}
	bounds := a.Find("id:environment-editor").Bounds()
	a.Press("role:tab 本机发送")
	a.WaitUntil(time.Second, func() bool { return w.pendingWrite == nil })
	if a.Find("id:environment-editor").Bounds() != bounds {
		t.Fatal("environment panel shifted after save")
	}
	a.Press("id:environment-add-variable")
	a.Find("id:environment-editor >> text:环境变量 (1)")
	a.Press("id:environment-editor >> role:checkbox")
	current, _, _ := w.environments()
	if current[0].Variables[0].Enabled {
		t.Fatal("variable still enabled")
	}
	a.Press("id:environment-editor >> role:button 移除")
	a.Find("id:environment-editor >> text:环境变量 (0)")
	a.WaitUntil(2*time.Second, func() bool { return w.pendingWrite == nil })
	a.Press("id:environment-menu")
	a.Press("text:新建环境")
	a.Press("id:name-dialog >> role:button 保存")
	a.Find("text:请输入名称")
	a.Type("id:name-prompt-input", " development ")
	a.Press("id:name-dialog >> role:button 保存")
	a.Find("text:已存在")
	a.Press("id:name-dialog >> role:button 取消")
	a.Find("id:environment-name")
	a.Press("id:environment-menu")
	a.Press("text:新建环境")
	a.Type("id:name-prompt-input", " Staging ")
	a.Key("enter")
	a.WaitUntil(2*time.Second, func() bool {
		envs, id, _ := w.environments()
		return len(envs) == 2 && id == envs[1].ID && envs[1].Name == "Staging" && envs[1].SendLocation == "server"
	})
	a.Find("id:environment-list >> text:Staging")
	a.Find("id:environment-editor >> text:Staging")
	a.Press("id:environment-menu")
	a.Find("text:导入环境")
	a.Press("text:导出环境")
	a.Find("id:environment-editor >> text:导出环境 · Staging")
	a.Find("role:button 导出环境")
	a.Press("role:button 关闭")
	a.Find("id:environment-name")
	a.RightClick("id:environment-select-" + env.ID)
	a.Press("text:重命名")
	a.Clear("id:name-prompt-input")
	a.Type("id:name-prompt-input", "Local")
	a.Key("enter")
	a.WaitUntil(2*time.Second, func() bool {
		envs, active, _ := w.environments()
		return envs[0].Name == "Local" && active == envs[1].ID
	})
	a.Find("id:environment-editor >> text:Staging")
	a.Press("id:environment-select-" + env.ID)
	a.WaitUntil(2*time.Second, func() bool { _, active, _ := w.environments(); return active == env.ID })
	a.Find("id:environment-editor >> text:Local")
	a.RightClick("id:environment-select-" + env.ID)
	a.Press("text:删除")
	a.Press("id:confirm-dialog >> role:button 确认删除")
	a.WaitUntil(2*time.Second, func() bool { envs, active, _ := w.environments(); return len(envs) == 1 && active == envs[0].ID })
	a.Find("id:environment-editor >> text:Staging")
	a.Press("id:environment-menu")
	a.Press("text:导入环境")
	a.Type("text:JSON", `{"name":"QA","values":[{"key":"host","value":"test.example"}]}`)
	a.Press("role:button 导入环境")
	a.WaitUntil(2*time.Second, func() bool {
		envs, active, _ := w.environments()
		return len(envs) == 2 && envs[1].ID == active && envs[1].Name == "QA"
	})
	a.Find("id:environment-editor >> text:test.example")
}

func TestEnvironmentWriteBeforeSwitch(t *testing.T) {
	first := make(chan struct{})
	release := make(chan struct{})
	requests := make(chan string, 12)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct{ Value string }
		json.NewDecoder(r.Body).Decode(&payload)
		requests <- payload.Value
		if len(requests) == 1 {
			close(first)
			select {
			case <-release:
			case <-r.Context().Done():
			case <-time.After(4 * time.Second):
			}
		}
		w.Write([]byte("{}"))
	}))
	defer server.Close()
	env := defaultEnv()
	env.Variables = []pair{{ID: "host", Key: "host", Enabled: true}}
	other := environment{ID: "other", Name: "Production"}
	w := workspace{server: server.URL, page: "environments", project: "test", data: object{"data": object{
		"environments": pretty([]environment{env, other}), "active-environment": pretty(env.ID),
	}}}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		w.environmentEditor(env)
		return w.shell(cx)
	}, nsgotest.Size(1280, 800))
	bounds := a.Find("id:environment-editor").Bounds()
	table := a.Find("id:environment-table").Bounds()
	revision := w.tick.GetUntracked()
	a.Press("role:tab 本机发送")
	a.WaitUntil(time.Second, func() bool {
		select {
		case <-first:
			return true
		default:
			return false
		}
	})
	checkLayout := func() {
		t.Helper()
		if a.Find("id:environment-editor").Bounds() != bounds || a.Find("id:environment-table").Bounds() != table || w.tick.GetUntracked() != revision {
			t.Fatal("saving changed the environment layout or rebuilt the page")
		}
	}
	checkLayout()
	a.Find("id:environment-list >> text:本机发送")
	a.Press("role:tab 服务端发送")
	checkLayout()
	a.Press("role:tab 本机发送")
	checkLayout()
	a.Type("id:environment-value-host", "localhost")
	checkLayout()
	a.Press("id:environment-select-other")
	if len(requests) != 1 {
		t.Fatal("overlapping writes")
	}
	close(release)
	a.WaitUntil(2*time.Second, func() bool { _, id, _ := w.environments(); return id == other.ID })
	if len(requests) != 3 {
		t.Fatalf("expected two writes then selection, got %d", len(requests))
	}
	<-requests
	var saved []environment
	if json.Unmarshal([]byte(<-requests), &saved) != nil || len(saved) != 2 || saved[0].SendLocation != "browser" || saved[0].Variables[0].Value != "localhost" || <-requests != pretty(other.ID) {
		t.Fatal(saved)
	}
}

func TestEnvironmentWriteFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "offline", http.StatusServiceUnavailable)
	}))
	defer server.Close()
	env := defaultEnv()
	w := workspace{server: server.URL, page: "environments", project: "test", data: object{"data": object{
		"environments": pretty([]environment{env}), "active-environment": pretty(env.ID),
	}}}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		w.environmentEditor(env)
		return w.shell(cx)
	}, nsgotest.Size(1280, 800))
	a.Press("id:environment-add-variable")
	a.WaitUntil(time.Second, func() bool { return w.pendingWrite != nil && !w.pendingWrite.running })
	a.Find("id:environment-editor >> text:环境变量 (1)")
	a.Press("role:button 重试保存")
	a.WaitUntil(time.Second, func() bool { return w.pendingWrite != nil && !w.pendingWrite.running })
	a.Press("role:button 放弃未保存的更改")
	a.Find("id:environment-editor >> text:环境变量 (0)")
	if w.pendingWrite != nil {
		t.Fatal("discard left pending write")
	}
}
