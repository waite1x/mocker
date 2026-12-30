package desktop

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/waite1x/mocker/internal/mockapi"
)

func TestWorkspaceViews(t *testing.T) {
	for _, w := range []float32{640, 768, 900, 1240, 1440} {
		for _, page := range []string{"projects", "mocks", "client", "history", "environments", "settings", "help"} {
			a := newApp("")
			a.resize(int(w))
			a.page.Set(page)
			v := ui.NewTester(a.view, w, min(w, 820))
			a.endpoints.Set([]mockapi.TreeEndpoint{{ID: "1", Method: "GET", Name: "Example endpoint", Path: "/orders/123", Enabled: true}})
			a.projects.Set([]project{{ID: "1", Name: "Example"}})
			a.collections.Set([]namedItem{{ID: "x", Name: "Example collection"}})
			v.Frame()
			if page == "mocks" && !v.HasText("Example endpoint") {
				t.Errorf("endpoint missing at width %v", w)
			}
			v.Close()
		}
	}
}

func TestProjectIsolation(t *testing.T) {
	a := newApp("")
	a.switchOpenTabs("local", "one")
	a.activeTab.Peek().URL.Set("https://example.org")
	a.endpointEditingID.Set("old")
	a.switchOpenTabs("local", "two")
	if a.activeTab.Peek().URL.Peek() != "" || a.endpointEditingID.Peek() != "" {
		t.Fatal("previous project still visible")
	}
}

func TestNestedEndpoint(t *testing.T) {
	a := newApp("")
	folder := "orders"
	a.folders.Set([]mockapi.Folder{{ID: folder}})
	a.endpointTreeSelection.Set("folder:" + folder)
	a.beginNewEndpoint()
	if a.endpointFolder.Peek() != folder {
		t.Fatal("folder selection lost")
	}
	tree := buildEndpointTree(a.folders.Peek(), []mockapi.TreeEndpoint{{ID: "get", Method: "GET", Path: "/orders", FolderID: &folder, Enabled: true}})
	matches := filterEndpointNodes(tree, "orders", "GET", "enabled")
	if len(matches) != 1 || matches[0].ID != "endpoint:get" || matches[0].Children != nil {
		t.Fatal("expected matching leaf")
	}
}

func TestWorkspaceNavigationAndResize(t *testing.T) {
	a := newApp("")
	a.locale.Set("zh-CN")
	v := ui.NewTester(a.view, 1240, 820)
	defer v.Close()
	click := func(label string) {
		t.Helper()
		if err := v.Click(label); err != nil {
			t.Fatal(err)
		}
		v.Frame()
	}
	click("发送请求")
	if a.page.Peek() != "client" {
		t.Fatal("sidebar did not open the request editor")
	}
	click("新建请求")
	draft := a.activeTab.Peek()
	draft.URL.Set("https://example.org")
	a.resize(640)
	v.Resize(640, 620)
	a.message.Set("saved")
	v.Frame()
	if v.HasText("ReqMocker") || !v.HasText("saved") {
		t.Fatal("compact navigation or status missing")
	}
	click("关闭提示")
	if v.HasText("saved") || a.activeTab.Peek() != draft || draft.URL.Peek() != "https://example.org" {
		t.Fatal("dismissal or resize changed the draft")
	}
}

func TestWorkspaceCompactFilters(t *testing.T) {
	for _, locale := range []string{"zh-CN", "zh-TW", "en"} {
		a := newApp("")
		a.locale.Set(locale)
		a.resize(640)
		a.page.Set("history")
		v := ui.NewTester(a.view, 640, 620)
		search, ok := v.Find(a.tr("刷新"))
		more, found := v.Find(a.tr("清空记录"))
		if !ok || !found || more.X+more.W > 640 || more.Y >= search.Y+search.H {
			t.Errorf("%s: filter actions outside the toolbar: %v %v", locale, search, more)
		}
		v.Close()
	}
}

func TestWebWorkspaceActions(t *testing.T) {
	a := newApp("")
	a.locale.Set("zh-CN")
	v := ui.NewTester(a.view, 1240, 820)
	defer v.Close()
	click := func(label string) {
		t.Helper()
		if err := v.Click(label); err != nil {
			t.Fatal(err)
		}
		v.Frame()
	}
	if a.page.Peek() != "mocks" || !v.HasText("根目录") {
		t.Fatal("expected root of API manager")
	}
	click("新建文件夹")
	if !a.promptOpen.Peek() {
		t.Fatal("missing folder prompt")
	}
	click("取消")
	click("新建 API")
	if !v.HasText("保存接口") {
		t.Fatal("missing endpoint editor")
	}
	click("发送请求")
	if !v.HasText("集合") || !v.HasText("历史记录") || v.HasText("响应头") {
		t.Fatal("request workspace should start without a response")
	}
	d := a.activeTab.Peek()
	d.Name.Set("请求一")
	v.Frame()
	click("新建请求")
	if a.activeTab.Peek() == d {
		t.Fatal("new tab did not activate")
	}
	click("请求一")
	if a.activeTab.Peek() != d {
		t.Fatal("could not return to first tab")
	}
	click("历史记录")
	if a.clientPanel.Peek() != 1 || !v.HasText("请求名称") {
		t.Fatal("history replaced the editor")
	}
	click("集合")
	click("项目")
	click("+ 新建项目")
	if !a.promptOpen.Peek() {
		t.Fatal("missing project dialog")
	}
}

func TestRequestPathAndQuery(t *testing.T) {
	a := newApp("")
	a.variables.Set([]map[string]any{{"key": "host", "value": "https://example.org", "enabled": true}})
	d := newRequestDraft("example")
	d.URL.Set("{{host}}/items/{id}/{id}?sort=age&sort=name")
	d.syncPathParams()
	if len(d.PathParams.Peek()) != 1 {
		t.Fatal("repeated parameter must share one value")
	}
	d.PathParams.Peek()[0].Value.Set("a/b c")
	syncQuery(d)
	restored := restoreTab(saveTab(d))
	input, ok := a.prepareRequest(restored)
	if !ok || input.URL != "https://example.org/items/a%2Fb%20c/a%2Fb%20c?sort=age&sort=name" {
		t.Fatalf("unexpected URL %q", input.URL)
	}
}
