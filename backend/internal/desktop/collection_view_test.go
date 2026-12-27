package desktop

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

const sampleLibrary = `[{"id":"g","name":"Orders","settings":{"retain":true},"folders":[{"id":"f","name":"Folder"},{"id":"nested","name":"Child","parentId":"f"}],"requests":[{"id":"r","method":"GET","name":"List","params":[{"id":"param","key":"a"}]},{"id":"s","method":"GET","name":"Details","order":1}]}]`

func TestCollectionDrag(t *testing.T) {
	saved := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" || r.URL.Path != "/api/projects/p/http-data/collections" {
			http.Error(rw, "wrong path", 400)
			return
		}
		var input struct{ Value string }
		json.NewDecoder(r.Body).Decode(&input)
		saved <- input.Value
		rw.Write([]byte(`{"success":true}`))
	}))
	defer srv.Close()
	w := workspace{server: srv.URL, project: "p", page: "client", data: object{"data": object{"collections": sampleLibrary}}}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1280, 960))
	a.Find("id:collection-tree")
	root := a.Find("id:saved-g-")
	folder := a.Find("id:saved-g-f")
	for _, v := range []*nsgotest.View{root, folder, a.Find("id:saved-g-r")} {
		if v.Frame.Size.Width < 140 {
			t.Fatalf("tree hit area too narrow: %v", v.Frame.Size.Width)
		}
	}
	absX := func(v *nsgotest.View) int {
		x := 0
		for ; v != nil; v = v.Parent {
			x += int(v.Frame.Origin.X)
		}
		return x
	}
	if absX(folder) <= absX(root) {
		t.Fatalf("folder row is not indented under the collection: root x=%d folder x=%d", absX(root), absX(folder))
	}
	if a.Exists("id:saved-g-nested") {
		t.Fatal("nested folder is visible while its parent is collapsed")
	}
	a.DoublePress("id:saved-g-f")
	child := a.Find("id:saved-g-nested")
	if absX(child) <= absX(folder) {
		t.Fatalf("nested folder is not indented under its parent: parent x=%d child x=%d", absX(folder), absX(child))
	}
	if selected, ok := w.collectionSelection.Cursor().(savedNode); !ok || selected.id != "f" {
		t.Fatalf("collection tree selection = %v, want folder f", w.collectionSelection.Cursor())
	}
	a.Find("role:button 新建请求")
	a.Press("id:saved-g-")
	a.Find("id:collection-settings-tabs")
	a.Press("role:button 添加请求头")
	a.Find("role:checkbox 启用")
	a.WaitUntil(2*time.Second, func() bool { return w.pendingWrite == nil })
	<-saved
	beforeDrag := w.read("collections")
	a.Key("escape")
	a.DragTo("id:saved-g-r", "id:saved-g-f")
	a.WaitUntil(2*time.Second, func() bool { return w.read("collections") != beforeDrag })
	if !a.Exists("id:saved-g-nested") {
		t.Fatal("dropping into a collapsed folder did not expand the destination")
	}
	groups, err := decodeLibrary(<-saved)
	if err != nil {
		t.Fatal(err)
	}
	if str(lookup(list(groups[0]["requests"]), "r"), "folderId") != "f" {
		t.Fatal(groups)
	}
	a.Press("id:saved-g-r")
	if w.active == nil || w.active.ref["collectionId"] != "g" || w.active.ref["requestId"] != "r" {
		t.Fatalf("single press did not open the saved request: %#v", w.active)
	}
	a.Press("id:saved-g-f")
	a.Press("role:button 新建请求")
	a.Type("id:name-prompt-input", "Create order")
	a.Key("enter")
	a.WaitUntil(2*time.Second, func() bool { return w.active != nil && w.active.Name == "Create order" })
	groups, err = decodeLibrary(<-saved)
	if err != nil {
		t.Fatal(err)
	}
	created := lookup(list(groups[0]["requests"]), w.active.ref["requestId"])
	if str(created, "folderId") != "f" || str(created, "name") != "Create order" {
		t.Fatalf("unexpected folder request: %v", created)
	}
}

func TestQuickSaveCollectionAndSaveAs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" || r.URL.Path != "/api/projects/p/http-data/collections" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		rw.Write([]byte("{}"))
	}))
	defer srv.Close()
	raw := strings.TrimSuffix(sampleLibrary, "]") + `,{"id":"g2","name":"Users","requests":[]}]`
	c := &composer{id: "test", draft: newTab().Request, section: "认证", historyID: "old"}
	c.Name = " User "
	c.URL = "https://example.org/users?q=one"
	w := workspace{server: srv.URL, page: "client", project: "p", active: c, tabs: []*composer{c}, data: object{"data": object{"collections": raw}}}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1280, 840))
	a.DragTo("id:saved-g2-", "id:saved-g-")
	a.WaitUntil(2*time.Second, func() bool {
		data, err := decodeLibrary(w.read("collections"))
		return err == nil && str(data[0], "id") == "g2"
	})
	a.DragTo("id:saved-g-", "id:saved-g2-")
	a.WaitUntil(2*time.Second, func() bool {
		data, err := decodeLibrary(w.read("collections"))
		return err == nil && str(data[0], "id") == "g"
	})
	a.Press("id:saved-g2-")
	if w.selectedCollectionID != "g2" {
		t.Fatalf("collection selected %q", w.selectedCollectionID)
	}
	a.Key("escape")
	a.Press("id:http-history-request-actions")
	a.Press("text:保存")
	a.WaitUntil(2*time.Second, func() bool { return c.ref["collectionId"] == "g2" })
	if c.Name != "User" || c.historyID != "" || c.section != "认证" || len(c.Params) != 1 || c.Params[0].Key != "q" {
		t.Fatal(c)
	}
	id := c.ref["requestId"]
	a.Press("id:saved-g-")
	a.Key("escape")
	a.Clear("id:http-request-name")
	a.Type("id:http-request-name", "Updated")
	a.Key("mod+s")
	a.WaitUntil(2*time.Second, func() bool { return strings.Contains(w.read("collections"), "Updated") })
	if c.ref["requestId"] != id || c.ref["collectionId"] != "g2" {
		t.Fatal(c.ref)
	}
	a.Press("role:button 另存为")
	a.Press("role:button 另存至 Orders")
	a.WaitUntil(2*time.Second, func() bool { return c.ref["collectionId"] == "g" })
	groups, err := decodeLibrary(w.read("collections"))
	if err != nil || len(list(groups[0]["requests"])) != 3 || len(list(groups[1]["requests"])) != 1 || c.section != "认证" {
		t.Fatal(groups, err)
	}
	a.Press("role:button 另存为")
	a.Press("role:button 新建集合并保存")
	a.Type("id:name-prompt-input", "Exports")
	a.Key("enter")
	a.WaitUntil(2*time.Second, func() bool { return strings.Contains(w.read("collections"), "Exports") })
	saved, err := decodeLibrary(w.read("collections"))
	if err != nil || len(saved) != 3 || saved[2]["id"] != c.ref["collectionId"] || len(list(saved[2]["requests"])) != 1 {
		t.Fatal(saved, err)
	}
	w.reconcileLibrary(groups[1:])
	if c.ref != nil || c.Name != "Updated" || w.selectedCollectionID != "" {
		t.Fatal("stale reference or missing draft")
	}
}

func TestCollectionEdits(t *testing.T) {
	data, _ := decodeLibrary(sampleLibrary)
	g := data[0]
	f := savedNode{"g", "folders", "f"}
	child := savedNode{"g", "folders", "nested"}
	r := savedNode{"g", "requests", "r"}
	s := savedNode{"g", "requests", "s"}
	if f.canDrop(g, child) || r.canDrop(g, savedNode{"other", "root", ""}) {
		t.Fatal("invalid drag allowed")
	}
	if err := r.move(g, s, 1); err != nil || str(r.item(g), "order") != "1" {
		t.Fatal(err, g)
	}
	id, err := duplicateRequest(g, "s")
	if err != nil {
		t.Fatal(err)
	}
	if str(lookup(list(g["requests"]), id), "order") != "1" {
		t.Fatal("copy not next to source")
	}
	if err = r.move(g, child, .5); err != nil {
		t.Fatal(err)
	}
	data = data.without(f)
	if len(list(g["folders"])) != 0 || len(list(g["requests"])) != 2 || data[0]["settings"] == nil {
		t.Fatal(data)
	}
}

func TestCollectionTreeFitsAtCompactWidths(t *testing.T) {
	for _, width := range []int{640, 760, 900} {
		t.Run(fmt.Sprintf("width-%d", width), func(t *testing.T) {
			w := workspace{data: object{"data": object{"collections": sampleLibrary}}}
			a := startDesktop(t, func(cx *core.Scope) node {
				w.cx = cx
				w.tick = core.NewSignal(cx, 0)
				return core.View{Style: core.Style{Direction: core.Column, Width: core.Pct(100), Height: core.Pct(100)}, Children: w.collectionTree(cx)}
			}, nsgotest.Size(core.Points(width), 680))
			tree := a.Find("id:collection-tree").Bounds()
			if tree.Origin.X < 0 || tree.Origin.X+tree.Size.Width > core.Points(width) {
				t.Fatalf("collection tree extends outside the window: %#v", tree)
			}
			for _, selector := range []string{"id:saved-g-", "id:saved-g-f"} {
				row := a.Find(selector).Bounds()
				if row.Origin.X < tree.Origin.X || row.Origin.X+row.Size.Width > tree.Origin.X+tree.Size.Width {
					t.Fatalf("%s extends outside the collection tree: row=%#v tree=%#v", selector, row, tree)
				}
			}
		})
	}
}

func TestCollectionSettingsAutosave(t *testing.T) {
	writes := make(chan string, 32)
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" || r.URL.Path != "/api/projects/p/http-data/collections" {
			t.Errorf("unexpected %s %s", r.Method, r.URL)
		}
		var payload struct{ Value string }
		json.NewDecoder(r.Body).Decode(&payload)
		writes <- payload.Value
		rw.Write([]byte("{}"))
	}))
	defer server.Close()
	w := workspace{server: server.URL, page: "client", project: "p", data: object{"data": object{"collections": sampleLibrary}}}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1280, 900))
	a.Press("id:saved-g-")
	a.Find("text:集合配置")
	a.Press("role:button 添加请求头")
	a.Type("id:collection-header-table >> role:combobox >> nth=0", "X-Trace")
	a.Find("role:tab 请求头 (1)")
	a.Press("role:tab 授权")
	a.Press("id:collection-auth-type")
	a.Press("role:option API 密钥")
	a.Type("id:collection-auth-key", "token")
	a.Type("id:collection-auth-value", "{{secret}}")
	a.Press("id:collection-auth-location")
	a.Press("role:option 参数")
	a.Press("id:saved-g-r")
	a.WaitUntil(2*time.Second, func() bool { return w.pendingWrite == nil })
	var raw string
	for len(writes) > 0 {
		raw = <-writes
	}
	data, err := decodeLibrary(raw)
	if err != nil {
		t.Fatal(err)
	}
	stored := groupSettings(data[0])
	if len(stored.Headers) != 1 || stored.Headers[0].Key != "X-Trace" || stored.Auth.Type != "api-key" || stored.Auth.APIKeyName != "token" || stored.Auth.APIKeyValue != "{{secret}}" || stored.Auth.APIKeyLocation != "query" || data[0]["settings"].(object)["retain"] != true {
		t.Fatalf("lost collection settings: %s", raw)
	}
	a.Press("id:saved-g-")
	a.Find("role:tab 请求头 (1)")
	a.Press("role:tab 授权")
	a.Find("id:collection-auth-key")
	a.RightClick("id:saved-context-menu-g-")
	a.Press("text:导出集合")
	a.Find("id:export-preview")
	a.Find("role:button 导出集合")
	a.Press("role:button 关闭")
	a.Press("id:collection-menu")
	a.Press("text:导入 OpenAPI")
	a.Find("id:spec-collection")
	a.Press("id:spec-folder")
	a.Press("role:option Folder / Child")
	a.Find("id:spec-folder >> text:Folder / Child")
	a.Key("escape")
	a.Press("id:collection-menu")
	a.Press("text:导入集合")
	a.Type("text:JSON", `{"info":{"name":"Imported"},"item":[]}`)
	a.Press("role:button 导入集合")
	a.WaitUntil(2*time.Second, func() bool { return strings.Contains(w.read("collections"), "Imported") })
	a.Find("text:集合已导入")
}
