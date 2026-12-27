package desktop

import (
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/waite1x/mocker/internal/mockapi"
)

func TestResponseModes(t *testing.T) {
	c := &composer{draft: newTab().Request, section: "正文", historyID: "history-1"}
	c.showResponse(&mockapi.HTTPResponse{Status: 200, Body: `{"large":9007199254740993}`, Headers: map[string]string{"content-type": "application/problem+json"}, Truncated: true})
	w := workspace{page: "client", active: c, tabs: []*composer{c}}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1280, 960))
	a.Find("id:http-request-response-split")
	a.Find("id:response-content")
	a.Find("id:http-history-response-actions")
	a.Find("id:http-history-request-actions")
	if a.Exists("id:http-send-location") || a.Exists("role:tab 环境") {
		t.Fatal("request detail should follow its selected environment")
	}
	responseTabs := a.Find("id:http-response-tabs").Bounds()
	responseActions := a.Find("id:http-history-response-actions").Bounds()
	if responseActions.Origin.X < responseTabs.Origin.X+responseTabs.Size.Width-4 {
		t.Fatalf("response actions should sit to the right of the response tabs: tabs=%#v actions=%#v", responseTabs, responseActions)
	}
	if a.Exists("id:response-body-table") {
		t.Fatal("response body should stay in the code view")
	}
	a.Find("text:9007199254740993")
	page, editor := w.tick.GetUntracked(), w.detailTick.GetUntracked()
	a.Press("role:tab 请求头")
	requestPane := a.Find("id:http-request-form-panel").Bounds()
	responsePane := a.Find("id:http-response-panel").Bounds()
	if height := a.Find("id:response-content-scroll").Bounds().Size.Height; height < responsePane.Size.Height-215 {
		t.Fatalf("response viewport height %v does not fill panel %v", height, responsePane.Size.Height)
	}
	if requestPane.Origin.X+requestPane.Size.Width > responsePane.Origin.X || responsePane.Origin.X+responsePane.Size.Width > 1280 {
		t.Fatalf("request and response panes are not side by side: request=%#v response=%#v", requestPane, responsePane)
	}
	if !strings.Contains(c.responseText(), "\n") || !strings.Contains(c.responseText(), "9007199254740993") {
		t.Fatal(c.responseText())
	}
	a.Press("id:http-history-response-actions")
	a.Press("text:原始内容")
	if c.responseText() != c.response.Body {
		t.Fatal(c.responseText())
	}
	a.Press("role:tab 响应头")
	a.Find("id:response-headers-table")
	a.Press("id:http-history-response-actions")
	a.Press("text:复制响应头")
	a.Find("text:响应头已复制")
	a.Press("id:http-history-response-actions")
	a.Find("text:保存响应头")
	if got := a.Find("id:http-response-panel").Bounds(); got != responsePane {
		t.Fatalf("copy notification moved the response pane: %v to %v", responsePane, got)
	}
	if w.tick.GetUntracked() != page || w.detailTick.GetUntracked() != editor {
		t.Fatal("changing the send location or response mode rebuilt the editor")
	}
	if !strings.Contains(c.responseText(), "application/problem+json") {
		t.Fatal(c.responseText())
	}
	a.Find("text:当前内容已截断")
}

func TestEmptyResponsePane(t *testing.T) {
	c := &composer{draft: newTab().Request, section: "正文"}
	w := &workspace{page: "client", project: "one", data: object{"data": object{}}, tabs: []*composer{c}, active: c}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1280, 960))
	a.Find("id:http-response-empty")
	a.Find("text:发送请求后，在此查看响应。")
}

func TestPlainResponseFillsPanel(t *testing.T) {
	c := &composer{draft: newTab().Request, section: "正文"}
	c.showResponse(&mockapi.HTTPResponse{Status: 200, Body: "plain text", FinalURL: "https://example.org/"})
	w := workspace{page: "client", active: c, tabs: []*composer{c}}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1120, 840))
	panel := a.Find("id:http-response-panel").Bounds()
	body := a.Find("id:response-content").Bounds()
	if body.Size.Height < panel.Size.Height-210 || body.Origin.Y+body.Size.Height > panel.Origin.Y+panel.Size.Height {
		t.Fatalf("plain text viewport %#v outside expected area in %#v", body, panel)
	}
	a.Find("text:https://example.org/")
}

func TestFormatResponseSize(t *testing.T) {
	tests := []struct {
		size int64
		want string
	}{
		{0, "0 B"},
		{1023, "1023 B"},
		{1024, "1.0 KB"},
		{1024 * 1024, "1.00 MB"},
	}
	for _, tt := range tests {
		if got := formatResponseSize(tt.size); got != tt.want {
			t.Errorf("formatResponseSize(%d) = %q, want %q", tt.size, got, tt.want)
		}
	}
}

func TestDiscoverRequestFields(t *testing.T) {
	c := composer{draft: newTab().Request}
	c.URL = "{{host}}/orders/{id}/items/{id}/{item}?limit=10&limit=20#section"
	c.PathParams = []pair{{Key: "id", Enabled: true, Value: "a/b"}}
	if err := c.syncURL(); err != nil {
		t.Fatal(err)
	}
	if len(c.PathParams) != 2 || c.PathParams[0].Value != "a/b" || c.PathParams[1].Key != "item" || len(c.Params) != 2 || !strings.HasSuffix(c.URL, "#section") {
		t.Fatal(c.draft)
	}
	if err := c.syncURL(); err != nil || len(c.Params) != 2 {
		t.Fatal(err, c.Params)
	}
}

func TestBodyFields(t *testing.T) {
	got := bodyFields(`{"a.b":[9007199254740993,true,null,{},[]],"x":"text","x":-1e-7}`)
	want := []bodyField{
		{`$["a.b"][0]`, "number", "9007199254740993"},
		{`$["a.b"][1]`, "boolean", "true"},
		{`$["a.b"][2]`, "null", "null"},
		{`$["a.b"][3]`, "object", "{}"},
		{`$["a.b"][4]`, "array", "[]"},
		{"$.x", "string", "text"}, {"$.x", "number", "-1e-7"}}
	if !slices.Equal(got, want) {
		t.Fatal(got)
	}
	for _, s := range []string{"plain", "{} []", "[1,", "[" + strings.Repeat("1,", 500) + "1]"} {
		if bodyFields(s) != nil {
			t.Fatal("expected code fallback")
		}
	}
}
