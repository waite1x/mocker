package desktop

import (
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/waite1x/mocker/internal/application"
	"github.com/waite1x/mocker/internal/mockapi"
)

// Set MOCK_UI_PREVIEWS to an existing directory to inspect native layouts.
func previewWindow(t *testing.T, window *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("MOCK_UI_PREVIEWS")
	if dir == "" {
		return
	}
	out, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if err := png.Encode(out, window.Image()); err != nil {
		t.Fatal(err)
	}
}

func TestNativeWorkspace(t *testing.T) {
	store, err := mockapi.OpenStore(filepath.Join(t.TempDir(), "native.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	app := &application.Application{Store: store, Config: mockapi.Config{Port: "3000", MockPrefix: "/mock"}}
	var theme string
	render := func() { View(app, func(value string) { theme = value }) }
	window := ui.NewTester(render, 1220, 820)
	click := func(label string) {
		t.Helper()
		if err := window.Click(label); err != nil {
			t.Fatalf("%v %q", err, window.Texts())
		}
	}
	click("新建")
	click("项目名称")
	window.Type("Desktop")
	click("保存")
	click("跟随系统")
	click("深色")
	if theme != "dark" {
		t.Fatalf("theme %q", theme)
	}
	theme = ""
	window = ui.NewTester(render, 1220, 820)
	if theme != "dark" {
		t.Fatalf("restored theme %q", theme)
	}
	projects, err := store.ListProjects()
	if err != nil || len(projects) != 2 || projects[1].Name != "Desktop" {
		t.Fatalf("projects %v: %v", projects, err)
	}
	click("复制 ID")
	if window.Clipboard() != projects[1].ID {
		t.Fatal("wrong project id")
	}
	click("复制 Mock 地址")
	if window.Clipboard() != "http://127.0.0.1:3000/mock/"+projects[1].ID {
		t.Fatal("wrong project URL")
	}
	click("Mock 接口")
	previewWindow(t, window, "mocks")
	click("接口名称")
	window.Type("Orders")
	click("保存接口")
	project, err := store.ProjectStore(projects[1].ID)
	if err != nil {
		t.Fatal(err)
	}
	items, err := project.ListEndpoints("", "", "")
	if err != nil || len(items) != 1 || items[0].Name != "Orders" {
		t.Fatalf("endpoints %v %v %q", items, err, window.Texts())
	}
	click("新增响应")
	click("响应名称")
	window.Type("Paid")
	click("添加查询条件")
	click("查询条件字段")
	window.Type("status")
	click("查询条件值")
	window.Type("paid")
	window.Resize(1220, 1200)
	click("保存响应")
	previewWindow(t, window, "variant")
	match, err := project.FindMatch(mockapi.MatchRequest{Method: "GET", Path: "/", Query: map[string][]string{"status": {"paid"}}})
	if err != nil || match == nil || match.Variant.Name != "Paid" {
		t.Fatalf("match %v %v", match, err)
	}
	window.Resize(1220, 820)
	click("请求日志")
	for i := 0; i < 26; i++ {
		if err := project.AddRequestLog(mockapi.RequestLog{Method: "GET", Path: "/orders", Status: 200}); err != nil {
			t.Fatal(err)
		}
	}
	if err := project.AddRequestLog(mockapi.RequestLog{Method: "POST", Path: "/missing", Status: 404}); err != nil {
		t.Fatal(err)
	}
	click("刷新")
	window.Resize(900, 600)
	previewWindow(t, window, "logs")
	click("下一页")
	if !slices.Contains(window.Texts(), "第 2 页 · 共 27 条") {
		t.Fatal("log pagination failed")
	}
	click("路径或匹配规则")
	window.Type("missing")
	if !slices.Contains(window.Texts(), "第 1 页 · 共 1 条") {
		t.Fatalf("failed to reset page on search: %q", window.Texts())
	}
	click("复制路径")
	if window.Clipboard() != "/missing" {
		t.Fatal("incorrect filtered path")
	}
	click("清空日志")
	click("确认清空日志")
	if !slices.Contains(window.Texts(), "第 1 页 · 共 0 条") {
		t.Fatal("logs not cleared")
	}
	click("HTTP 请求")
	window.Resize(1220, 820)
	previewWindow(t, window, "http")
	click("新请求")
	click("https://…")
	window.Type("https://example.org/orders")
	click("复制 cURL")
	if window.Clipboard() != "curl --request 'GET' --url 'https://example.org/orders'" {
		t.Fatal(window.Clipboard())
	}
	click("请求体")
	click("集合")
	click("集合或目录名称")
	window.Type("Orders")
	click("新建集合")
	click("保存当前请求")
	var groups []collection
	if err := project.ReadWorkspace("collections", &groups); err != nil || len(groups) != 1 || len(groups[0].Requests) != 1 {
		t.Fatalf("collections %v %v", groups, err)
	}
	click("环境")
	previewWindow(t, window, "environment")
	click("新增环境")
	click("添加字段")
	window.Resize(900, 600)
	previewWindow(t, window, "variables")
	previewWindow(t, window, "unsaved-environment")
	click("Development")
	var activeEnv string
	if err := project.ReadWorkspace("active-environment", &activeEnv); err != nil || activeEnv == "" {
		t.Fatalf("missing environment selection: %v", err)
	}
	var savedEnvironments []environment
	if err := project.ReadWorkspace("environments", &savedEnvironments); err != nil || len(savedEnvironments) != 2 || len(savedEnvironments[1].Variables) != 1 {
		t.Fatalf("unsaved environment changes were lost: %+v %v", savedEnvironments, err)
	}
	window.Resize(1220, 820)
	click("帮助")
	for _, step := range [][2]string{{"简体中文", "繁體中文"}, {"繁體中文", "English"}} {
		click(step[0])
		click(step[1])
	}
	for _, label := range []string{"Mock API Help", "JSON paths", "$.items[*].sku", "XML paths", "order.item[*].sku", "Requests and responses"} {
		if !slices.Contains(window.Texts(), label) {
			t.Fatalf("missing %q in help", label)
		}
	}
	click("Overview")
	window = ui.NewTester(render, 1220, 820)
	click("Mocks")
	click("New endpoint")
	click("English")
	click("简体中文")
	click("概览")
}

func TestCodePaneEditing(t *testing.T) {
	for _, readOnly := range []bool{false, true} {
		var text *ui.Signal[string]
		window := ui.NewTester(func() {
			text = ui.NewSignal("")
			codePane(text, "json", readOnly, 160)
		}, 480, 200)
		window.ClickAt(ui.Point{X: 95, Y: 12})
		window.Type("42")
		window.Frame()
		want := "42"
		if readOnly {
			want = ""
		}
		if text.Peek() != want {
			t.Fatalf("readOnly=%v, editor value %q", readOnly, text.Peek())
		}
	}
}

func TestGuidePreservesWildcards(t *testing.T) {
	if guideText("**path** `/**`") != "path /**" {
		t.Fatal("lost path wildcard")
	}
}

func TestTranslationFormats(t *testing.T) {
	format := regexp.MustCompile("%[ds]")
	for key, entry := range translations {
		for _, value := range []string{entry.english, entry.traditional} {
			if value == "" || !slices.Equal(format.FindAllString(key, -1), format.FindAllString(value, -1)) {
				t.Errorf("invalid translation of %q: %q", key, value)
			}
		}
	}
}
