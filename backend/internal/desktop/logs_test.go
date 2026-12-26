package desktop

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestLogSearchAndDetails(t *testing.T) {
	entry := object{"id": "one", "method": "GET", "path": "/orders", "status": 200, "durationMs": 12, "createdAt": "2026-01-01T01:02:03Z", "details": object{"requestBody": "abc"}}
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/projects/demo/requests":
			if q := r.URL.Query(); q.Get("search") != "orders" || q.Get("page") != "1" || q.Get("limit") != "25" {
				t.Errorf("unexpected query %v", q)
			}
			json.NewEncoder(rw).Encode(object{"logs": []object{entry}, "total": 1, "limit": 25})
		case "/api/projects/demo/requests/one":
			json.NewEncoder(rw).Encode(entry)
		default:
			http.NotFound(rw, r)
		}
	}))
	defer server.Close()
	w := workspace{page: "requests", project: "demo", number: 3, server: server.URL}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1240, 820))
	a.Type("id:log-search", "ord")
	a.Advance(100 * time.Millisecond)
	a.Type("id:log-search", "ers")
	a.Advance(250 * time.Millisecond)
	a.WaitUntil(2*time.Second, func() bool { return w.data != nil })
	a.Press("id:log-copy-one")
	if w.detail != nil {
		t.Fatal("copy opened details")
	}
	a.Press("id:log-row-one")
	a.WaitUntil(2*time.Second, func() bool { return w.detail != nil })
	a.Find("id:log-split")
	a.Find("id:log-request-body")
	a.Resize(760, 640)
	a.Find("id:log-request-body")
	a.Press("role:button 关闭")
	a.Find("id:log-row-one")
	if w.number != 1 || w.search != "orders" {
		t.Fatal(w.number, w.search)
	}
}

func TestNativeLogDetails(t *testing.T) {
	detail := object{
		"method": "POST", "status": 201, "path": "/orders", "matchedRuleId": "rule", "matchedRuleName": "orders response",
		"details": object{"requestHeaders": object{"X-Trace": []any{"one", "two"}}, "requestBody": `{"id":5}`, "responseBodyBase64": "YmluYXJ5", "responseBodyTruncated": true, "matchedEndpointId": "endpoint",
			"matchConditions": object{"query": []any{object{"operator": "equals", "key": "color", "value": "purple"}}}},
	}
	w := workspace{page: "requests", project: "one", number: 1}
	app := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		w.showLog(detail)
		return w.shell(cx)
	}, nsgotest.Size(1280, 940))
	app.Find("id:log-request-headers")
	app.Find("text:one")
	app.Find("text:two")
	app.Find("id:log-request-body")
	app.Press("id:log-response")
	app.Find("id:log-response-body")
	app.Find("text:内容已截断")
	app.Press("id:log-match")
	app.Find("id:log-match-query")
	app.Find("text:purple")
	app.Find("role:button 打开匹配规则")
}

func TestSyntaxTextIntegrity(t *testing.T) {
	for _, source := range []string{`{"large":9007199254740993,"a":["string",false,null,-1e-7]}`, `<?xml version="1.0"?><a xmlns:x="urn:test"><x:b key="value">A &amp; B</x:b><!--note--><empty/></a>`} {
		kind := "json"
		if strings.HasPrefix(source, "<") {
			kind = "xml"
		}
		formatted, err := formatBody(source, kind)
		if err != nil || !strings.Contains(formatted, "\n") {
			t.Fatal(formatted, err)
		}
		for _, dark := range []bool{true, false} {
			var text strings.Builder
			for _, span := range syntaxSpans(formatted, dark) {
				text.WriteString(span.Content)
			}
			if text.String() != formatted {
				t.Fatal(text.String())
			}
		}
	}
	if got, err := formatBody("<x>", "xml"); err == nil || got != "<x>" {
		t.Fatal(got, err)
	}
	if h := logHeaders(object{"X": []any{"one", "two"}}); h != "X: one\nX: two" {
		t.Fatal(h)
	}
	if text := logBody(object{"responseBodyBase64": "Ymlu"}, "response"); text != "Base64\nYmlu" {
		t.Fatal(text)
	}
}
