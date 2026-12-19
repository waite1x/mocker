package desktop

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/waite1x/mocker/internal/application"
	"github.com/waite1x/mocker/internal/mockapi"
)

func TestNativeSendAndRestore(t *testing.T) {
	t.Setenv("HOSTNAME", "127.0.0.1")
	t.Setenv("PORT", "0")
	t.Setenv("DATABASE_PATH", filepath.Join(t.TempDir(), "send.sqlite"))
	t.Setenv("VITE_BASE_PATH", "/studio")
	t.Setenv("MOCK_API_PREFIX", "/mock")
	app, err := application.Start(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	projects, err := app.Store.ListProjects()
	if err != nil {
		t.Fatal(err)
	}
	project, err := app.Store.ProjectStore(projects[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	endpoint, err := project.CreateEndpoint(mockapi.EndpointInput{Name: "Orders", Enabled: true, Method: "GET", Path: "/orders"})
	if err != nil {
		t.Fatal(err)
	}
	_, ok, err := project.CreateVariant(endpoint.ID, mockapi.VariantInput{Name: "Paid", Enabled: true, Status: 200, ResponseType: "json", ResponseBody: `{"paid":true}`, BodyFormat: "json"})
	if err != nil || !ok {
		t.Fatalf("variant: %v %v", ok, err)
	}
	render := func() { View(app, func(string) {}) }
	window := ui.NewTester(render, 1220, 820)
	click := func(label string) {
		t.Helper()
		if err := window.Click(label); err != nil {
			t.Fatalf("%v %q", err, window.Texts())
		}
	}
	address := mockAddress(app.Config, projects[0].ID) + "/orders"
	click("HTTP 请求")
	click("https://…")
	window.Type(address + "?z=1&a=2&z=3")
	click("提取 URL 参数")
	click("历史")
	click("发送")
	deadline := time.Now().Add(3 * time.Second)
	for !slices.Contains(window.Texts(), "复制响应") && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		window.Frame()
	}
	if !strings.Contains(strings.Join(window.Texts(), "\n"), "200  GET  "+address) {
		t.Fatalf("history did not refresh: %q", window.Texts())
	}
	window = ui.NewTester(render, 1220, 820)
	click("HTTP 请求")
	window.Resize(900, 600)
	previewWindow(t, window, "response")
	click("复制 cURL")
	if !strings.Contains(window.Clipboard(), address+"?z=1&a=2&z=3") {
		t.Fatalf("restored query %q", window.Clipboard())
	}
	click("复制响应")
	if window.Clipboard() != `{"paid":true}` {
		t.Fatalf("restored response %q", window.Clipboard())
	}
	click("历史")
	click("清空历史")
	click("确认清空历史")
	var entries []historyEntry
	if err := project.ReadWorkspace("history", &entries); err != nil || len(entries) != 0 {
		t.Fatalf("clear history: %v %v", entries, err)
	}
}

func TestSplitQuery(t *testing.T) {
	existing := []pair{{ID: "original", Key: "q", Value: "a b", Description: "keep"}, {Key: "extra"}}
	base, fields, err := splitQuery("{{host}}/path?q=a+b&q=a%20b#part?x", existing)
	if err != nil || base != "{{host}}/path#part?x" || len(fields) != 3 || fields[0].Description != "keep" || fields[0].Enabled || fields[1].ID == "original" || !fields[1].Enabled || fields[2].Key != "extra" {
		t.Fatalf("split %q %+v %v", base, fields, err)
	}
}

func TestPreparePathParameters(t *testing.T) {
	d := draft{
		URL: "https://example.com/users/{id}/posts/{postId}",
		PathParams: []pair{
			{Enabled: true, Key: "id", Value: "{{userId}}"},
			{Enabled: true, Key: "postId", Value: "a/b"},
		},
	}
	env := environment{Variables: []pair{{Enabled: true, Key: "userId", Value: "user 1"}}}
	input, err := d.prepare(env, nil)
	if err != nil {
		t.Fatal(err)
	}
	if input.URL != "https://example.com/users/user%201/posts/a%2Fb" {
		t.Fatalf("unexpected URL %q", input.URL)
	}
}

func TestTypedFormValues(t *testing.T) {
	for _, tc := range []struct {
		kind, value string
		valid       bool
	}{
		{"integer", "+32", true}, {"integer", "1.5", false},
		{"number", "-.4e+3", true}, {"number", "1e9999", false},
		{"number", "NaN", false}, {"number", "0x1p5", false},
		{"boolean", "false", true}, {"boolean", "TRUE", false},
		{"integer", "", false},
	} {
		field := pair{Enabled: true, Key: "test", ValueType: tc.kind, Value: "{{input}}", Required: true}
		env := environment{Variables: []pair{{Enabled: true, Key: "input", Value: tc.value}}}
		for _, mode := range []string{"form-data", "form-urlencoded"} {
			d := draft{BodyMode: mode, FormParams: []pair{field}}
			if _, err := d.prepare(env, nil); (err == nil) != tc.valid {
				t.Errorf("%s %s %q: %v", mode, tc.kind, tc.value, err)
			}
		}
	}
}

func TestOptionalFormFile(t *testing.T) {
	d := draft{BodyMode: "form-data", FormParams: []pair{{Enabled: true, Key: "upload", FieldType: "file"}}}
	if input, err := d.prepare(environment{}, nil); err != nil || len(input.FormData) != 0 {
		t.Fatalf("optional upload: %+v %v", input, err)
	}
	d.FormParams[0].Required = true
	if _, err := d.prepare(environment{}, nil); err == nil {
		t.Fatal("missing required file accepted")
	}
	d.BodyMode = "form-urlencoded"
	if input, err := d.prepare(environment{}, nil); err != nil || input.Body != "" {
		t.Fatalf("unexpected upload field: %+v %v", input, err)
	}
}
