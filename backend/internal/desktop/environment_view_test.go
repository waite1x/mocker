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
	a.Press("role:tab 本机发送")
	a.Press("id:environment-add-variable")
	a.Find("text:环境变量 (1)")
	a.Press("id:environment-editor >> role:checkbox")
	current, _, _ := w.environments()
	if current[0].Variables[0].Enabled {
		t.Fatal("variable still enabled")
	}
	a.Press("id:environment-editor >> role:button 移除")
	a.Find("text:环境变量 (0)")
	a.WaitUntil(2*time.Second, func() bool { return w.envWrite == nil })
	a.Press("id:environment-add")
	a.Press("id:name-dialog >> role:button 保存")
	a.Find("text:请输入名称")
	a.Type("id:name-prompt-input", " development ")
	a.Press("id:name-dialog >> role:button 保存")
	a.Find("text:已存在")
	a.Press("id:name-dialog >> role:button 取消")
	a.Find("id:environment-name")
	a.Press("id:environment-add")
	a.Type("id:name-prompt-input", " Staging ")
	a.Key("enter")
	a.WaitUntil(2*time.Second, func() bool {
		envs, id, _ := w.environments()
		return len(envs) == 2 && id == envs[1].ID && envs[1].Name == "Staging" && envs[1].SendLocation == "server"
	})
	a.Find("id:environment-list >> text:Staging")
	a.Find("id:environment-editor >> text:Staging")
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
	a.Press("role:tab 本机发送")
	a.WaitUntil(time.Second, func() bool {
		select {
		case <-first:
			return true
		default:
			return false
		}
	})
	a.Type("id:environment-value-host", "localhost")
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
	a.WaitUntil(time.Second, func() bool { return w.envWrite != nil && !w.envWrite.running })
	a.Find("text:环境变量 (1)")
	a.Press("role:button 重试保存")
	a.WaitUntil(time.Second, func() bool { return w.envWrite != nil && !w.envWrite.running })
	a.Press("role:button 放弃未保存的更改")
	a.Find("text:环境变量 (0)")
	if w.envWrite != nil {
		t.Fatal("discard left pending write")
	}
}
