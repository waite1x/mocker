package desktop

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/waite1x/mocker/internal/application"
)

func startDesktop(t testing.TB, app func(*core.Scope) node, options ...nsgotest.Option) *nsgotest.App {
	// Keep UI snapshots independent of whichever locale a prior connection loaded.
	locale := "zh-CN"
	language.Store(&locale)
	options = append(options, nsgotest.Idiom(core.IdiomDesktop))
	return nsgotest.Start(t, app, options...)
}

func TestNativeWorkspace(t *testing.T) {
	w := &workspace{page: "projects", data: object{"data": []any{object{"id": "abc", "name": "Demo"}}}}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1280, 820))
	centerY := func(id string) core.Points {
		v := a.Find("id:" + id)
		y := v.Frame.Size.Height / 2
		for ; v != nil; v = v.Parent {
			y += v.Frame.Origin.Y
		}
		return y
	}
	if delta := centerY("project-picker") - centerY("sidebar-toggle"); delta > 1 || delta < -1 {
		t.Fatalf("project picker offset %v", delta)
	}
	if a.Find("id:sidebar-server").Frame.Origin.Y < 500 {
		t.Fatal("server footer should sit below navigation")
	}
	a.Find("text:Demo")
	a.Press("role:button 新建项目")
	a.Find("role:button 保存")
	a.Press("id:name-dialog >> role:button 取消")
	a.Press("id:nav-settings")
	a.WaitUntil(2*time.Second, func() bool { return w.page == "preferences" })
	a.Find("id:server-add")
}

func TestAsyncPanicsBecomeErrors(t *testing.T) {
	_, err := runSafely(func(context.Context) (object, error) {
		panic("unexpected worker panic")
	}, context.Background())
	if err == nil {
		t.Fatal("background panic was not converted to an error")
	}
	if err := callSafely(func() { panic("unexpected completion panic") }); err == nil {
		t.Fatal("completion panic was not converted to an error")
	}
}

func TestProjectManagement(t *testing.T) {
	t.Setenv("DATABASE_PATH", filepath.Join(t.TempDir(), "projects.sqlite"))
	t.Setenv("PORT", "0")
	t.Setenv("REQMOCKER_HOST", "127.0.0.1")
	t.Setenv("WEB_SUB_PATH", "/sub")
	server, err := application.Start(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	w := workspace{server: "http://127.0.0.1:" + server.Config.Port + "/sub", page: "projects"}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(840, 680))
	w.refresh()
	a.WaitUntil(3*time.Second, func() bool { return len(w.projects) == 1 && w.project != "" && w.message.Get() == "" })
	original := w.project
	a.Find("role:button 至少保留一个项目")
	// A second client creates a conflicting name after the list has loaded.
	other, err := call(t.Context(), w.server, "POST", "/projects", object{"name": "Concurrent"})
	if err != nil {
		t.Fatal(err)
	}
	a.Press("id:project-create")
	a.Type("id:name-prompt-input", "Concurrent")
	a.Key("enter")
	a.WaitUntil(3*time.Second, func() bool { return w.nameDialogError.Get() != "" })
	if !w.nameDialogOpen.Get() || w.nameDialogValue != "Concurrent" || w.nameDialogBusy.Get() {
		t.Fatal("lost draft after server conflict")
	}
	if _, err = call(t.Context(), w.server, "DELETE", "/projects/"+str(other["data"].(object), "id"), nil); err != nil {
		t.Fatal(err)
	}
	a.Clear("id:name-prompt-input")
	a.Type("id:name-prompt-input", " Demo ")
	a.Key("enter")
	a.WaitUntil(3*time.Second, func() bool { return len(w.projects) == 2 && w.name == "Demo" })
	id := w.project
	a.Press("id:project-copy-" + id)
	a.Find("text:项目 ID 已复制")
	a.Press("id:project-edit-" + original)
	a.Clear("id:name-prompt-input")
	a.Type("id:name-prompt-input", " demo ")
	a.Key("enter")
	a.Find("text:项目名称已存在")
	a.Clear("id:name-prompt-input")
	a.Type("id:name-prompt-input", "Original")
	a.Key("enter")
	a.WaitUntil(3*time.Second, func() bool { return str(lookup(w.projects, original), "name") == "Original" })
	if w.project != id {
		t.Fatal("rename changed active project")
	}
	a.Press("id:project-delete-" + id)
	a.Press("id:confirm-dialog >> role:button 取消")
	a.Find("id:project-open-" + id)
	a.Press("id:project-delete-" + id)
	a.Press("id:confirm-dialog >> role:button 确认删除")
	a.WaitUntil(3*time.Second, func() bool {
		return len(w.projects) == 1 && w.project == original && w.name == "Original" && w.message.Get() == ""
	})
	a.Find("role:button 至少保留一个项目")
}

func TestNativeComposer(t *testing.T) {
	request := newTab()
	active := &composer{id: request.ID, draft: request.Request, section: "正文"}
	w := &workspace{page: "client", project: "one", data: object{"data": object{}}, tabs: []*composer{active}, active: active}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1280, 820))
	for id, want := range map[string]core.Points{"project-picker": 200, "http-environment-select": 176, "http-method": 160} {
		if got := a.Find("id:" + id).Frame.Size.Width; got != want {
			t.Errorf("%s width = %v, want %v", id, got, want)
		}
	}
	a.Type("id:http-description", "List orders")
	if w.active.Description != "List orders" {
		t.Fatalf("description was not written to the request: %q", w.active.Description)
	}
	a.Press("role:tab 参数")
	a.Press("role:button 添加参数")
	a.Type("id:http-pair-key-"+w.active.Params[0].ID, "limit")
	a.Type("id:http-pair-value-"+w.active.Params[0].ID, "10")
	if w.active.Params[0].Key != "limit" || w.active.Params[0].Value != "10" {
		t.Fatal(w.active.Params)
	}
	a.Press("role:tab 请求头")
	a.Press("role:button 添加参数")
	a.Press("role:button 新建请求")
	a.Press("id:http-tab-close-" + w.active.id)
	if len(w.tabs) != 1 || len(w.active.Params) != 1 || len(w.active.Headers) != 1 {
		t.Fatal("tab lost its draft")
	}
}

func TestClosingLastRequestShowsEmptyState(t *testing.T) {
	request := newTab()
	active := &composer{id: request.ID, draft: request.Request, section: "正文"}
	w := &workspace{page: "client", project: "one", data: object{"data": object{}}, tabs: []*composer{active}, active: active}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1280, 820), nsgotest.Idiom(core.IdiomDesktop))
	a.Press("id:http-tab-close-" + active.id)
	a.Find("id:http-empty-request")
	a.Find("id:http-environment-select")
	if w.active != nil || len(w.tabs) != 0 {
		t.Fatalf("closing the last request left active tabs: active=%v tabs=%d", w.active != nil, len(w.tabs))
	}
	a.Press("id:http-new-request-empty")
	a.Find("id:http-send")
	if w.active == nil || len(w.tabs) != 1 {
		t.Fatalf("new request from the empty state did not create a tab: active=%v tabs=%d", w.active != nil, len(w.tabs))
	}
}

func TestEnvironmentPickerUpdatesActiveRequestEnvironment(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/api/projects/project/http-data/active-environment" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	defer server.Close()
	dev := environment{ID: "dev", Name: "Development", SendLocation: "browser"}
	prod := environment{ID: "prod", Name: "Production", SendLocation: "server"}
	request := newTab()
	active := &composer{id: request.ID, draft: request.Request, section: "正文", env: dev}
	w := &workspace{page: "client", project: "project", server: server.URL, local: server.URL, data: object{"data": object{
		"environments":       pretty([]environment{dev, prod}),
		"active-environment": pretty(dev.ID),
	}}, tabs: []*composer{active}, active: active}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1280, 820))
	initialWidth := a.Find("id:http-environment-select").Frame.Size.Width
	a.Press("id:http-environment-select")
	a.Find("text:Production")
	a.Press("text:Production")
	a.WaitUntil(2*time.Second, func() bool { return w.active.env.ID == prod.ID })
	if got := a.Find("id:http-environment-select").Frame.Size.Width; got != initialWidth {
		t.Fatalf("environment selection resized from %v to %v", initialWidth, got)
	}
	if !w.active.remote || w.active.env.Name != prod.Name {
		t.Fatalf("selected environment did not update the active request: env=%+v remote=%v", w.active.env, w.active.remote)
	}
}

func TestNativeBodyIncludesFormEditor(t *testing.T) {
	c := &composer{draft: newTab().Request, section: "正文"}
	c.BodyMode = "form-data"
	w := &workspace{page: "client", project: "one", data: object{"data": object{}}, tabs: []*composer{c}, active: c}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1280, 820))
	a.Find("role:tab 正文")
	a.Press("role:button 添加文件")
	if len(c.FormParams) != 1 || c.FormParams[0].FieldType != "file" {
		t.Fatalf("form editor did not add a file field: %#v", c.FormParams)
	}
	a.Resize(900, 680)
	if size := a.Find("id:http-pairs-表单").Frame.Size; size.Height < 50 || size.Width > 650 {
		t.Fatalf("unexpected form table size %v", size)
	}
	if width := a.Find("id:http-pair-key-" + c.FormParams[0].ID).Frame.Size.Width; width < 60 {
		t.Fatalf("narrow form key width = %v", width)
	}
}

func TestRequestTabsScrollInsideNarrowWindow(t *testing.T) {
	w := &workspace{page: "client", project: "one", data: object{"data": object{}}}
	for i := range 12 {
		d := newTab().Request
		d.Name = fmt.Sprintf("Long request title %02d", i)
		c := &composer{draft: d, section: "正文"}
		w.tabs = append(w.tabs, c)
	}
	w.active = w.tabs[0]
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(900, 680), nsgotest.Idiom(core.IdiomDesktop))

	for _, selector := range []string{"id:request-tabs-scroll", "id:http-description", "id:http-send"} {
		bounds := a.Find(selector).Bounds()
		if bounds.Origin.X < 0 || bounds.Origin.X+bounds.Size.Width > 900 {
			t.Fatalf("%s extends outside the window: %#v", selector, bounds)
		}
	}
	workspace := a.Find("id:http-request-split").Bounds()
	if workspace.Origin.X < 0 || workspace.Origin.X+workspace.Size.Width > 900 {
		t.Fatalf("request workspace extends outside the window: %#v", workspace)
	}
	for _, selector := range []string{"id:http-request-library-panel", "id:http-request-editor-panel"} {
		bounds := a.Find(selector).Bounds()
		if bounds.Origin.X < workspace.Origin.X || bounds.Origin.X+bounds.Size.Width > workspace.Origin.X+workspace.Size.Width {
			t.Fatalf("%s extends outside the request workspace: panel=%#v workspace=%#v", selector, bounds, workspace)
		}
	}
	requestResponse := a.Find("id:http-request-response-split").Bounds()
	for _, selector := range []string{"id:http-request-form-panel", "id:http-response-panel"} {
		bounds := a.Find(selector).Bounds()
		if bounds.Origin.X < requestResponse.Origin.X || bounds.Origin.X+bounds.Size.Width > requestResponse.Origin.X+requestResponse.Size.Width {
			t.Fatalf("%s extends outside the editor: panel=%#v editor=%#v", selector, bounds, requestResponse)
		}
	}
}

func TestRequestWorkspacePanelsFitAtCompactWidths(t *testing.T) {
	for _, width := range []int{640, 760, 900, 1000, 1200, 1280} {
		t.Run(fmt.Sprintf("width-%d", width), func(t *testing.T) {
			request := newTab()
			active := &composer{id: request.ID, draft: request.Request, section: "正文"}
			w := &workspace{page: "client", project: "one", data: object{"data": object{}}, tabs: []*composer{active}, active: active}
			a := startDesktop(t, func(cx *core.Scope) node {
				w.cx = cx
				w.tick = core.NewSignal(cx, 0)
				w.message = core.NewSignal(cx, "")
				return w.shell(cx)
			}, nsgotest.Size(core.Points(width), 680), nsgotest.Idiom(core.IdiomDesktop))
			workspace := a.Find("id:http-request-split").Bounds()
			if workspace.Origin.X < 0 || workspace.Origin.X+workspace.Size.Width > core.Points(width) {
				t.Fatalf("request workspace extends outside the window: %#v", workspace)
			}
			for _, selector := range []string{"id:http-request-library-panel", "id:http-request-editor-panel"} {
				bounds := a.Find(selector).Bounds()
				if bounds.Origin.X < workspace.Origin.X || bounds.Origin.X+bounds.Size.Width > workspace.Origin.X+workspace.Size.Width {
					t.Fatalf("%s extends outside the request workspace: panel=%#v workspace=%#v", selector, bounds, workspace)
				}
			}
			library := a.Find("id:http-request-library-panel").Bounds()
			requestEditor := a.Find("id:http-request-editor-panel").Bounds()
			if requestEditor.Origin.X <= library.Origin.X {
				t.Fatalf("request editor should remain beside the library: library=%#v editor=%#v", library, requestEditor)
			}
			requestResponse := a.Find("id:http-request-response-split").Bounds()
			for _, selector := range []string{"id:http-request-form-panel", "id:http-response-panel"} {
				bounds := a.Find(selector).Bounds()
				if bounds.Origin.X < requestResponse.Origin.X || bounds.Origin.X+bounds.Size.Width > requestResponse.Origin.X+requestResponse.Size.Width {
					t.Fatalf("%s extends outside the editor: panel=%#v editor=%#v", selector, bounds, requestResponse)
				}
			}
			requestForm := a.Find("id:http-request-form-panel").Bounds()
			response := a.Find("id:http-response-panel").Bounds()
			if response.Origin.X <= requestForm.Origin.X {
				t.Fatalf("response should remain beside the request: request=%#v response=%#v", requestForm, response)
			}
		})
	}
}

func TestRequestWorkspaceRespondsToLiveResize(t *testing.T) {
	request := newTab()
	active := &composer{id: request.ID, draft: request.Request, section: "正文"}
	w := &workspace{page: "client", project: "one", data: object{"data": object{}}, tabs: []*composer{active}, active: active, httpPanelWidth: 288, requestPanelWidth: 420}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1400, 760), nsgotest.Idiom(core.IdiomDesktop))
	assertAxis := func(id, first, second string, want base.Axis) {
		left := a.Find("id:" + first).Bounds()
		right := a.Find("id:" + second).Bounds()
		axis := base.Horizontal
		if right.Origin.Y > left.Origin.Y {
			axis = base.Vertical
		}
		if axis != want {
			t.Fatalf("%s axis = %v, want %v: first=%#v second=%#v", id, axis, want, left, right)
		}
	}
	assertAxis("request library split", "http-request-library-panel", "http-request-editor-panel", base.Horizontal)
	assertAxis("request response split", "http-request-form-panel", "http-response-panel", base.Horizontal)
	a.Resize(1100, 760)
	assertAxis("request library split at compact width", "http-request-library-panel", "http-request-editor-panel", base.Horizontal)
	assertAxis("request response split at compact workspace width", "http-request-form-panel", "http-response-panel", base.Horizontal)
	a.Resize(900, 760)
	assertAxis("request library split at narrow width", "http-request-library-panel", "http-request-editor-panel", base.Horizontal)
	assertAxis("request response split at narrow width", "http-request-form-panel", "http-response-panel", base.Horizontal)
	for _, width := range []core.Points{900, 720, 640} {
		a.Resize(width, 760)
		form := a.Find("id:http-request-form-panel").Bounds()
		response := a.Find("id:http-response-panel").Bounds()
		if form.Size.Width < 318 || response.Size.Width < 278 {
			t.Fatalf("panels too small at %v: form=%v response=%v", width, form, response)
		}
	}
	a.Press("id:library-toggle")
	a.Find("id:http-request-library")
	a.Press("id:library-toggle")
	a.Press("id:sidebar-toggle")
	a.Find("id:app-sidebar")
	a.Press("id:sidebar-toggle")
	a.Resize(1100, 760)
	assertAxis("restored request library split", "http-request-library-panel", "http-request-editor-panel", base.Horizontal)
	assertAxis("restored request response split", "http-request-form-panel", "http-response-panel", base.Horizontal)
	a.Resize(1400, 760)
	assertAxis("restored request library split", "http-request-library-panel", "http-request-editor-panel", base.Horizontal)
	assertAxis("restored request response split", "http-request-form-panel", "http-response-panel", base.Horizontal)
}

func TestMockTreePanelsFitAtCompactWidths(t *testing.T) {
	for _, width := range []int{640, 760, 900, 1280} {
		t.Run(fmt.Sprintf("width-%d", width), func(t *testing.T) {
			w := &workspace{page: "tree", project: "one", data: object{"data": object{"folders": []any{}, "endpoints": []any{object{"id": "e", "name": "Orders", "method": "GET", "path": "/orders", "enabled": true, "variants": []any{}}}}}, mockTreeWidth: 340}
			a := startDesktop(t, func(cx *core.Scope) node {
				w.cx = cx
				w.tick = core.NewSignal(cx, 0)
				w.message = core.NewSignal(cx, "")
				return w.shell(cx)
			}, nsgotest.Size(core.Points(width), 680), nsgotest.Idiom(core.IdiomDesktop))
			split := a.Find("id:mock-tree-split").Bounds()
			if split.Origin.X < 0 || split.Origin.X+split.Size.Width > core.Points(width) {
				t.Fatalf("Mock tree split extends outside the window: %#v", split)
			}
			for _, selector := range []string{"id:mock-tree-panel", "id:mock-detail-panel"} {
				bounds := a.Find(selector).Bounds()
				if bounds.Origin.X < split.Origin.X || bounds.Origin.X+bounds.Size.Width > split.Origin.X+split.Size.Width {
					t.Fatalf("%s extends outside the Mock tree split: panel=%#v split=%#v", selector, bounds, split)
				}
			}
			treePanel := a.Find("id:mock-tree-panel").Bounds()
			detailPanel := a.Find("id:mock-detail-panel").Bounds()
			if detailPanel.Origin.X <= treePanel.Origin.X {
				t.Fatalf("Mock detail panel should remain beside its tree: tree=%#v detail=%#v", treePanel, detailPanel)
			}
			row := a.Find("id:mock-endpoint-e").Bounds()
			if row.Origin.X < treePanel.Origin.X || row.Origin.X+row.Size.Width > treePanel.Origin.X+treePanel.Size.Width {
				t.Fatalf("Mock endpoint row extends outside its tree panel: row=%#v panel=%#v", row, treePanel)
			}
		})
	}
}

func TestMockTreeRespondsToLiveResize(t *testing.T) {
	w := &workspace{page: "tree", project: "one", data: object{"data": object{"folders": []any{}, "endpoints": []any{object{"id": "e", "name": "Orders", "method": "GET", "path": "/orders", "enabled": true, "variants": []any{}}}}}, mockTreeWidth: 340}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1400, 760), nsgotest.Idiom(core.IdiomDesktop))
	assertAxis := func(want base.Axis) {
		tree := a.Find("id:mock-tree-panel").Bounds()
		detail := a.Find("id:mock-detail-panel").Bounds()
		axis := base.Horizontal
		if detail.Origin.Y > tree.Origin.Y {
			axis = base.Vertical
		}
		if axis != want {
			t.Fatalf("Mock tree axis = %v, want %v: tree=%#v detail=%#v", axis, want, tree, detail)
		}
	}
	assertAxis(base.Horizontal)
	a.Resize(900, 760)
	assertAxis(base.Horizontal)
	a.Resize(1400, 760)
	assertAxis(base.Horizontal)
}

func TestRequestBodyUsesNativeSyntaxEditor(t *testing.T) {
	c := &composer{draft: newTab().Request, section: "正文"}
	c.BodyMode = "json"
	w := &workspace{page: "client", project: "one", data: object{"data": object{}}, tabs: []*composer{c}, active: c}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1280, 900))
	a.Find("id:http-body-editor")
	a.Type("id:http-body-editor", "true")
	if c.Body != "true" {
		t.Fatalf("native editor change was not saved to the draft: %q", c.Body)
	}
}

func TestServerAddress(t *testing.T) {
	if s, err := normalize(" https://example.org/test/ "); err != nil || s != "https://example.org/test" {
		t.Fatal(s, err)
	}
	for _, raw := range []string{"file:///tmp", "http://user:password@example.org", "https://example.org/?token=1", "https://"} {
		if _, err := normalize(raw); err == nil {
			t.Fatal(raw)
		}
	}
}

func TestNativeServerConnectionSavesRemoteAddress(t *testing.T) {
	t.Setenv("DATABASE_PATH", filepath.Join(t.TempDir(), "remote.sqlite"))
	t.Setenv("PORT", "0")
	t.Setenv("REQMOCKER_HOST", "127.0.0.1")
	t.Setenv("WEB_SUB_PATH", "/remote")
	t.Setenv("MOCK_API_PREFIX", "/custom")
	app, err := application.Start(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	remote := "http://127.0.0.1:" + app.Config.Port + "/remote"
	project, err := call(t.Context(), remote, "POST", "/projects", object{"name": "Remote"})
	if err != nil {
		t.Fatal(err)
	}
	projectID := str(project["data"].(object), "id")
	if _, err = call(t.Context(), remote, "PUT", "/settings/active-project", object{"value": projectID}); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(t.TempDir(), "settings", "desktop-server")
	w := &workspace{page: "preferences", config: config, local: "http://127.0.0.1:1", hostLocale: "en"}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(960, 720))
	a.Type("id:server-address", remote+"/api/")
	a.Press("id:server-add")
	a.Find("id:server-table")
	a.Type("id:server-address", "https://example.com:8081/test/api")
	a.Press("id:server-add")
	saved := &workspace{config: config, local: w.local}
	saved.loadServers()
	if len(saved.servers) != 2 || saved.servers[1] != "https://example.com:8081/test" || saved.address != w.local {
		t.Fatal(saved.servers, saved.address)
	}
	a.Press("id:server-menu-1")
	a.Press("text:编辑")
	a.Clear("id:server-edit-address")
	a.Type("id:server-edit-address", "https://example.com:9090/api")
	a.Press("id:server-edit-save")
	saved.loadServers()
	if saved.servers[1] != "https://example.com:9090" {
		t.Fatal(saved.servers)
	}
	a.Press("id:server-menu-1")
	a.Press("text:删除")
	a.Press("id:confirm-dialog >> role:button 确认删除")
	if len(w.servers) != 1 {
		t.Fatal(w.servers)
	}
	a.Press("id:server-menu-0")
	a.Press("text:设为当前服务器")
	a.WaitUntil(3*time.Second, func() bool { return w.server == remote && w.project == projectID })
	if msg := w.message.GetUntracked(); msg != fmt.Sprintf(tr("已切换至 %s"), remote) {
		t.Fatal(msg)
	}
	if got, err := os.ReadFile(config); err != nil || string(got) != remote {
		t.Fatalf("saved server address = %q, error = %v", got, err)
	}
	a.Press("id:server-menu-0")
	a.Press("text:" + tr("编辑"))
	a.Clear("id:server-edit-address")
	a.Type("id:server-edit-address", remote+"/missing/api")
	a.Press("id:server-edit-save")
	a.WaitUntil(3*time.Second, func() bool { return w.message.GetUntracked() != tr("正在连接…") })
	if w.server != remote || w.servers[0] != remote || w.message.GetUntracked() == "" {
		t.Fatal("invalid server edit changed active connection", w.server)
	}
	a.Press("id:server-edit-cancel")
	restored := &workspace{config: config, local: w.local}
	restored.loadServers()
	if restored.address != remote || len(restored.servers) != 1 || restored.servers[0] != remote {
		t.Fatal("remote was not restored")
	}
	if err := restored.rememberServer(w.local); err != nil {
		t.Fatal(err)
	}
	restored.loadServers()
	if restored.address != w.local || len(restored.servers) != 1 || restored.servers[0] != remote {
		t.Fatal("switching to local lost server history")
	}
	a.Find("id:sidebar-service-url")
	a.Find("id:sidebar-server >> text:" + remote)
	a.Find("id:sidebar-server >> text:" + tr("远程服务"))
	for _, id := range []string{"sidebar-copy-id", "sidebar-copy-url"} {
		if a.Exists("id:" + id) {
			t.Fatalf("unexpected sidebar footer %s", id)
		}
	}
	if got := w.serviceURL(); got != remote+"/custom/"+projectID {
		t.Fatal(got)
	}
}

func TestLocalAPI(t *testing.T) {
	t.Setenv("DATABASE_PATH", filepath.Join(t.TempDir(), "data.sqlite"))
	t.Setenv("PORT", "0")
	t.Setenv("REQMOCKER_HOST", "127.0.0.1")
	t.Setenv("WEB_SUB_PATH", "/sub")
	t.Setenv("MOCK_API_PREFIX", "/demo")
	app, e := application.Start(nil)
	if e != nil {
		t.Fatal(e)
	}
	defer app.Close()
	root := "http://127.0.0.1:" + app.Config.Port + "/sub"
	request := func(method, path string, v any) object {
		result, e := call(t.Context(), root, method, path, v)
		if e != nil {
			t.Fatal(path, e)
		}
		return result
	}
	p := request("POST", "/projects", object{"name": "Demo"})["data"].(object)
	prefix := "/projects/" + str(p, "id")
	request("PUT", prefix+"/http-data/collections", object{"value": "[]"})
	if request("GET", prefix+"/http-data", nil)["data"].(object)["collections"] != "[]" {
		t.Fatal("workspace data lost")
	}
	ep := request("POST", prefix+"/endpoints", object{"name": "hello", "method": "GET", "path": "/hello", "enabled": true})["data"].(object)
	path := prefix + "/endpoints/" + str(ep, "id")
	form, err := newVariantForm(object{"name": "ok", "status": 201, "responseBody": "{}", "query": []any{object{"key": "mode", "operator": "equals", "value": "demo"}}, "responseHeaders": object{"X-Mode": "mock"}})
	if err != nil {
		t.Fatal(err)
	}
	input, err := form.input()
	if err != nil {
		t.Fatal(err)
	}
	saved := request("POST", path+"/variants", input)["data"].(object)
	variantPath := path + "/variants/" + str(saved, "id")
	loaded, err := newVariantForm(request("GET", variantPath, nil)["data"].(object))
	if err != nil || len(loaded.Query) != 1 || len(loaded.rows) != 1 {
		t.Fatal(err, loaded)
	}
	loaded.status = "202"
	updated, err := loaded.input()
	if err != nil {
		t.Fatal(err)
	}
	request("PUT", variantPath, updated)
	mockURL := root + "/demo/" + str(p, "id") + "/hello?mode=demo"
	response := request("POST", "/http/execute", object{"method": "GET", "url": mockURL})
	if str(response, "status") != "202" || response["headers"].(object)["X-Mode"] != "mock" {
		t.Fatal(response)
	}
	if len(list(request("GET", path, nil)["data"].(object)["variants"])) != 1 {
		t.Fatal("missing variant")
	}
	if str(request("POST", "/http/execute", object{"url": root + "/api/health", "method": "GET"}), "status") != "200" {
		t.Fatal("execute")
	}
	request("DELETE", prefix, nil)
}

func TestServerSwitchFeedback(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer slow.Close()
	w := &workspace{page: "preferences", local: "http://127.0.0.1:8080", servers: []string{slow.URL}}
	w.server = w.local
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(960, 720))
	defer w.stop()
	a.Press("id:server-menu-0")
	a.Press("text:设为当前服务器")
	a.Find("id:server-table >> text:正在连接…")
	a.Press("id:server-table >> role:button 取消")
	a.Find("id:server-menu-0")
	if w.server != w.local || w.connectingServer.GetUntracked() != "" {
		t.Fatal("cancel changed the current server")
	}
}
