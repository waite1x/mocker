package desktop

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/waite1x/mocker/internal/mockapi"
	"image/png"
	"os"
	"testing"
)

func TestPreview(t *testing.T) {
	for _, w := range []float32{640, 900, 1240, 1440} {
		for _, p := range []string{"mocks", "client", "history", "environments", "projects", "help", "settings", "response", "collection", "sent", "endpoint", "variant"} {
			a := newApp("http://127.0.0.1:3000")
			a.locale.Set("zh-CN")
			a.page.Set(p)
			if p == "response" || p == "collection" || p == "sent" {
				a.page.Set("client")
			}
			if p == "endpoint" || p == "variant" {
				a.page.Set("mocks")
			}
			a.resize(int(w))
			v := ui.NewTester(a.view, w, min(w-20, 820))
			a.projects.Set([]project{{ID: "orders", Name: "订单服务"}, {ID: "inventory", Name: "库存管理"}})
			a.endpoints.Set([]mockapi.TreeEndpoint{{ID: "1", Method: "GET", Name: "查询订单", Path: "/orders/123", Enabled: true, Variants: []mockapi.TreeVariant{{ID: "2", Name: "正常响应", Enabled: true}}}})
			a.endpointTreeExpanded.Add("endpoint:1")
			if p == "endpoint" {
				a.endpointTreeSelection.Set("endpoint:1")
				a.endpointEditingID.Set("1")
				a.endpointName.Set("查询订单")
				a.endpointPath.Set("/orders/:id")
			}
			if p == "variant" {
				a.newResponse("1")
			}
			c := makeNamedItem("订单请求", "collections")
			r := map[string]any{"id": "r", "name": "查询订单", "method": "GET", "url": "https://api.example.com/orders/123"}
			c.Raw["requests"] = []any{r}
			a.collections.Set([]namedItem{c, makeNamedItem("订单退换", "collections")})
			a.environments.Set([]namedItem{{ID: "x", Name: "预发布"}, {ID: "y", Name: "生产环境"}})
			a.logs.Set([]map[string]any{{"id": "1", "method": "GET", "path": "/orders/123", "matchedRuleName": "默认响应", "status": 200, "durationMs": 23, "createdAt": "2026-12-30 12:30:00"}})
			a.logTotal.Set(1)
			a.activeEnvironment.Set("x")
			a.variables.Set([]map[string]any{{"id": "v", "key": "baseURL", "value": "https://api.example.com", "enabled": true}})
			a.clientHistory.Set([]map[string]any{{"request": r, "response": map[string]any{"status": 200}, "createdAt": "2026-12-30 12:30:00"}})
			d := a.activeTab.Peek()
			d.Name.Set("查询订单")
			d.URL.Set("https://api.example.com/orders/123")
			if p == "response" {
				d.ResponseInfo.Set("200 OK")
				d.ResponseDisplay.Set("{\n  \"id\": 123,\n  \"status\": \"paid\"\n}")
				d.ResponseDuration.Set(23)
				d.ResponseSize.Set(34)
			}
			if p == "sent" {
				a.clientPanel.Set(1)
			}
			if p == "collection" {
				a.openCollectionSettings(c)
			}
			v.Frame()
			v.Frame()
			v.Frame()
			f, _ := os.Create(fmt.Sprintf("/tmp/webmatch-%s-%.0f.png", p, w))
			png.Encode(f, v.Image())
			f.Close()
			v.Close()
		}
	}
}
