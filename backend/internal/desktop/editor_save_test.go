package desktop

import (
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/waite1x/mocker/internal/mockapi"
)

func TestDesktopMockSaveCycle(t *testing.T) {
	store, err := mockapi.OpenStore(filepath.Join(t.TempDir(), "mock.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	p, err := store.SaveProject("", "test")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(mockapi.NewRouter(mockapi.Config{MockPrefix: "/examples"}, store))
	defer server.Close()
	a := newApp(server.URL)
	a.locale.Set("zh-CN")
	a.selected.Set(p.ID)
	v := ui.NewTester(a.view, 1440, 820)
	defer v.Close()
	await := func(done func() bool) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for !done() {
			if time.Now().After(deadline) {
				t.Fatalf("timed out: %v", v.Texts())
			}
			time.Sleep(time.Millisecond)
			v.Frame()
		}
	}
	await(func() bool { return a.endpointTreeProject == p.ID })
	if err := v.Click("新建 API"); err != nil {
		t.Fatal(err)
	}
	a.endpointName.Set("查询订单")
	a.endpointPath.Set("/orders")
	v.Advance(11 * time.Second)
	await(func() bool { return len(a.endpoints.Peek()) == 1 && a.endpointEditingID.Peek() != "" })
	if err := v.Click("添加条件响应"); err != nil {
		t.Fatal(err)
	}
	a.variantName.Set("正常订单")
	a.variantBody.Set(`{"id":1}`)
	v.Key(ui.Cmd, ui.KeyS)
	await(func() bool { return a.variantID.Peek() != "" && len(a.endpoints.Peek()[0].Variants) == 1 })
	id := a.variantID.Peek()
	a.variantName.Set("已更新")
	v.Advance(11 * time.Second)
	await(func() bool { return a.endpoints.Peek()[0].Variants[0].Name == "已更新" })
	if len(a.endpoints.Peek()[0].Variants) != 1 || a.variantID.Peek() != id {
		t.Fatal("save duplicated a response")
	}
	if err := v.Click("返回接口"); err != nil {
		t.Fatal(err)
	}
	await(func() bool { return a.editor != nil && a.variantEndpoint.Peek() == "" })
	if err := v.Click("已更新"); err != nil {
		t.Fatal(err)
	}
	await(func() bool {
		return a.endpointTreeSelection.Peek() == "variant:"+id && a.pendingDetail == "" && a.variantDetails.Peek().ID == id && a.editor != nil
	})
	if a.variantBody.Peek() != `{"id":1}` {
		t.Fatal("response body not restored")
	}
	a.variantName.Set("重新打开后保存")
	v.Key(ui.Cmd, ui.KeyS)
	await(func() bool { return a.endpoints.Peek()[0].Variants[0].Name == "重新打开后保存" })
	if len(a.endpoints.Peek()[0].Variants) != 1 {
		t.Fatal("reopening and saving inserted another response")
	}
	if err := v.Click("发送请求"); err != nil {
		t.Fatal(err)
	}
	d := a.activeTab.Peek()
	d.Name.Set("测试请求")
	d.URL.Set(server.URL + "/examples/" + p.ID + "/orders")
	v.Frame()
	if err := v.Click("发送"); err != nil {
		t.Fatal(err)
	}
	await(func() bool { return len(a.clientHistory.Peek()) == 1 && len(a.collections.Peek()) > 0 })
	if d.ResponseBody.Peek() != `{"id":1}` {
		t.Fatalf("unexpected response: %s", d.ResponseBody.Peek())
	}
	if err := v.Click("历史记录"); err != nil {
		t.Fatal(err)
	}
	v.Frame()
	if !v.HasText("测试请求") || !v.HasText("响应头") {
		t.Fatal("history or response not displayed")
	}
}
