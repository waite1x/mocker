package desktop

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/waite1x/mocker/internal/application"
)

func TestNativeMockTree(t *testing.T) {
	t.Setenv("DATABASE_PATH", filepath.Join(t.TempDir(), "mock.sqlite"))
	t.Setenv("REQMOCKER_HOST", "127.0.0.1")
	t.Setenv("PORT", "0")
	t.Setenv("WEB_SUB_PATH", "/test")
	t.Setenv("MOCK_API_PREFIX", "/custom")
	server, err := application.Start(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	address := "http://127.0.0.1:" + server.Config.Port + "/test"
	request := func(method, path string, body object) object {
		t.Helper()
		result, e := call(t.Context(), address, method, path, body)
		if e != nil {
			t.Fatal(path, e)
		}
		return result
	}
	p := request("POST", "/projects", object{"name": "Orders"})["data"].(object)
	w := workspace{page: "tree", project: str(p, "id"), server: address, mockTreeWidth: 320}
	ep := request("POST", w.base()+"/endpoints", object{"name": "List", "path": "/orders", "method": "GET"})["data"].(object)
	folder := request("POST", w.base()+"/folders", object{"name": "Folder"})["data"].(object)
	id := str(ep, "id")
	variant := request("POST", w.base()+"/endpoints/"+id+"/variants", object{"name": "ok", "status": 200, "responseType": "json", "responseBody": "{}"})["data"].(object)
	vID := str(variant, "id")
	responseFolder := request("POST", w.base()+"/folders", object{"name": "Responses", "parentEndpointId": id})["data"].(object)
	request("POST", w.base()+"/tree/move", object{"type": "variant", "id": vID, "endpointId": id, "parentType": "folder", "parentId": str(responseFolder, "id")})
	w.data = request("GET", w.base()+"/tree", nil)
	w.syncMockTreeExpansion(w.data["data"].(object))
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1280, 960), nsgotest.Idiom(core.IdiomDesktop))
	wait := func() {
		t.Helper()
		a.WaitUntil(3*time.Second, func() bool { return w.message.GetUntracked() != tr("正在连接…") })
		if msg := w.message.GetUntracked(); msg != "" {
			t.Fatal(msg)
		}
	}
	menu := func(id, action string) {
		t.Helper()
		a.RightClick("id:mock-context-menu-" + id)
		a.Press(action)
		wait()
	}
	items := func() []object { return list(w.data["data"].(object)["endpoints"]) }
	a.Find("id:mock-root-context-menu")
	a.Press("id:mock-transfer-menu")
	a.Press("text:导出")
	wait()
	a.Find("id:export-preview")
	a.Find("role:button 导出")
	a.Press("role:button 关闭")
	a.Press("id:mock-transfer-menu")
	a.Press("text:导入")
	a.Find("role:button 打开文件")
	a.Press("role:button 关闭")
	menu(str(folder, "id"), "导入")
	a.Find("role:button 打开文件")
	a.Press("role:button 关闭")
	if width := a.Find("id:mock-tree-panel").Frame.Size.Width; width < 310 || width > 330 {
		t.Fatalf("tree panel width = %v, want about 320 points", width)
	}
	for _, selector := range []string{"id:mock-folder-" + str(responseFolder, "id"), "id:mock-endpoint-" + id, "id:mock-variant-" + vID} {
		if width := a.Find(selector).Frame.Size.Width; width < 140 {
			t.Fatalf("%s hit area too narrow: %v", selector, width)
		}
	}
	a.Type("id:mock-tree-search", "/orders")
	a.Find("id:mock-endpoint-" + id)
	a.Find("id:mock-folder-" + str(responseFolder, "id"))
	a.Find("id:mock-variant-" + vID)
	a.Clear("id:mock-tree-search")
	a.DragTo("id:mock-endpoint-"+id, "id:mock-folder-"+str(folder, "id"))
	wait()
	if items()[0]["folderId"] != folder["id"] {
		t.Fatal(items())
	}
	a.DragTo("id:mock-endpoint-"+id, "id:mock-root-drop-target")
	wait()
	if items()[0]["folderId"] != nil {
		t.Fatal("moving an endpoint to the root did not clear its folder", items())
	}
	a.DragTo("id:mock-endpoint-"+id, "id:mock-folder-"+str(folder, "id"))
	wait()
	a.Press("id:mock-endpoint-" + id)
	a.WaitUntil(3*time.Second, func() bool { return w.detail != nil })
	if selected := w.treeSelection.Cursor(); selected != "endpoint:"+id {
		t.Fatalf("tree cursor = %v", selected)
	}
	a.Find("text:路由路径")
	a.Find("id:endpoint-response-" + vID)
	a.Press("id:endpoint-add-response")
	a.Find("id:variant-name")
	a.Press("id:variant-back")
	a.WaitUntil(3*time.Second, func() bool { return w.treeDetailKey == "endpoint:"+id && w.loadingMockKey == "" })
	a.Press("id:endpoint-response-" + vID)
	a.WaitUntil(3*time.Second, func() bool { return w.treeDetailKey == "variant:"+vID })
	a.Press("id:variant-back")
	a.WaitUntil(3*time.Second, func() bool { return w.treeDetailKey == "endpoint:"+id })
	a.Key("escape")
	a.Press("id:mock-endpoint-" + id)
	a.WaitUntil(3*time.Second, func() bool { return w.detail != nil })
	a.Key("escape")
	menu(vID, "复制")
	if len(list(items()[0]["variants"])) != 2 {
		t.Fatal(items())
	}
	if w.treeDetailKey == "variant:"+vID || !strings.HasPrefix(w.treeDetailKey, "variant:") {
		t.Fatal("copied response was not selected", w.treeDetailKey)
	}
	a.Press("id:variant-back")
	a.WaitUntil(3*time.Second, func() bool { return w.treeDetailKey == "endpoint:"+id })
	a.Clear("id:mock-endpoint-name-input")
	a.Type("id:mock-endpoint-name-input", "Unsaved edit")
	copyID := str(list(items()[0]["variants"])[1], "id")
	a.DragTo("id:mock-variant-"+copyID, "id:mock-variant-"+vID)
	wait()
	if str(list(items()[0]["variants"])[0], "id") != copyID {
		t.Fatal("drag did not persist the response order", items())
	}
	a.Press("id:response-up-" + vID)
	wait()
	a.Press("id:response-down-" + vID)
	wait()
	if list(items()[0]["variants"])[1]["id"] != vID {
		t.Fatal("response order did not change")
	}
	a.Press("id:response-up-" + vID)
	wait()
	a.Press("id:response-toggle-" + vID)
	wait()
	if list(items()[0]["variants"])[0]["enabled"] != false {
		t.Fatal("response still enabled")
	}
	a.Press("id:response-toggle-" + vID)
	wait()
	a.Find("text:Unsaved edit")
	a.Press("id:endpoint-response-" + vID)
	a.WaitUntil(3*time.Second, func() bool { return w.treeDetailKey == "variant:"+vID })
	menu(vID, "下移")
	if list(items()[0]["variants"])[1]["id"] != vID {
		t.Fatal(items())
	}
	menu(vID, "停用")
	a.Find("id:response-body-editor")
	menu(id, "复制")
	if len(items()) != 2 {
		t.Fatal(items())
	}
	if w.treeDetailKey == "endpoint:"+id || !strings.HasPrefix(w.treeDetailKey, "endpoint:") {
		t.Fatal("copied endpoint was not selected", w.treeDetailKey)
	}
	copiedID := strings.TrimPrefix(w.treeDetailKey, "endpoint:")
	a.DragTo("id:mock-endpoint-"+copiedID, "id:mock-endpoint-"+id)
	wait()
	if str(items()[0], "id") != copiedID {
		t.Fatal("endpoint order was not saved", items())
	}
	copiedRows := func() []object { return list(lookup(items(), copiedID)["variants"]) }
	if len(copiedRows()) != 2 {
		t.Fatal(copiedRows())
	}
	a.Press("id:response-delete-" + str(copiedRows()[0], "id"))
	a.Press("id:confirm-dialog >> role:button 确认删除")
	wait()
	if len(copiedRows()) != 1 || w.treeDetailKey != "endpoint:"+copiedID {
		t.Fatal("response deletion lost endpoint", w.treeDetailKey)
	}
	a.Find("id:endpoint-add-response")
	a.RightClick("id:mock-context-menu-" + id)
	a.Press("text:复制地址")
	a.WaitUntil(2*time.Second, func() bool { return strings.Contains(w.message.GetUntracked(), address+"/custom/"+w.project+"/orders") })
	a.Press("id:mock-variant-" + vID)
	a.WaitUntil(3*time.Second, func() bool { return w.treeDetailKey == "variant:"+vID && w.detail != nil })
	a.Find("id:response-body-editor")
	a.RightClick("id:mock-root-context-menu")
	a.Press("新建接口")
	a.Clear("id:mock-endpoint-name-input")
	a.Type("id:mock-endpoint-name-input", "Created from tree")
	a.Clear("id:mock-endpoint-path-input")
	a.Type("id:mock-endpoint-path-input", "/created")
	a.Press("role:button 保存")
	a.WaitUntil(3*time.Second, func() bool {
		return strings.HasPrefix(w.treeDetailKey, "endpoint:") && w.treeDetailKey != "endpoint:"+id && w.detail != nil
	})
	createdEndpointID := strings.TrimPrefix(w.treeDetailKey, "endpoint:")
	a.Find("text:/created")
	a.RightClick("id:mock-context-menu-" + createdEndpointID)
	a.Press("新建目录")
	a.Type("id:name-prompt-input", "Response folder")
	a.Press("id:name-dialog >> role:button 保存")
	a.WaitUntil(3*time.Second, func() bool {
		return len(list(w.data["data"].(object)["folders"])) >= 2 && strings.HasPrefix(w.treeDetailKey, "folder:") && w.detail == nil
	})
	a.Find("role:button 新建目录")
	a.Press("role:button 新建目录")
	a.Type("id:name-prompt-input", "Nested response folder")
	a.Press("id:name-dialog >> role:button 保存")
	a.WaitUntil(3*time.Second, func() bool {
		return len(list(w.data["data"].(object)["folders"])) >= 3 && strings.HasPrefix(w.treeDetailKey, "folder:") && w.detail == nil
	})
	a.Press("role:button 添加响应")
	a.Press("role:button 保存")
	a.WaitUntil(3*time.Second, func() bool { return strings.HasPrefix(w.treeDetailKey, "variant:") && w.detail != nil })
	a.Find("id:response-body-editor")
	createdVariantID := strings.TrimPrefix(w.treeDetailKey, "variant:")
	if w.folded["endpoint:"+createdEndpointID] {
		t.Fatal("creating a response should reveal its ancestors")
	}
	a.Press("label:/created/ >> role:button >> nth=0")
	if !w.folded["endpoint:"+createdEndpointID] {
		t.Fatal("endpoint did not collapse")
	}
	a.Press("label:/created/ >> role:button >> nth=0")
	a.Find("id:mock-variant-" + createdVariantID)
	a.RightClick("id:mock-context-menu-" + createdVariantID)
	a.Press("删除")
	a.Press("role:button 确认删除")
	a.WaitUntil(3*time.Second, func() bool { return w.treeDetailKey == "endpoint:"+createdEndpointID && w.detail != nil })
	a.RightClick("id:mock-context-menu-" + createdEndpointID)
	a.Press("删除")
	a.Press("role:button 确认删除")
	a.WaitUntil(3*time.Second, func() bool { return w.treeDetailKey == "" && w.detail == nil })
	a.Press("role:button 新建目录")
	a.Type("id:name-prompt-input", "Created folder")
	a.Press("id:name-dialog >> role:button 保存")
	a.WaitUntil(3*time.Second, func() bool { return strings.HasPrefix(w.treeDetailKey, "folder:") && w.detail == nil })
}

func TestMockTreeExpansionMatchesWebReloads(t *testing.T) {
	w := &workspace{}
	initial := object{
		"folders":   []any{object{"id": "folder-a", "name": "A"}},
		"endpoints": []any{object{"id": "endpoint-a", "name": "A", "variants": []any{}}},
	}
	w.syncMockTreeExpansion(initial)
	if !w.treeKnownInitialized || w.folded["folder:folder-a"] || w.folded["endpoint:endpoint-a"] {
		t.Fatal("the initial tree should start expanded", w.treeKnownInitialized, w.folded)
	}
	w.folded["folder:folder-a"] = true
	reloaded := object{
		"folders": []any{
			object{"id": "folder-a", "name": "A"},
			object{"id": "folder-b", "name": "B"},
		},
		"endpoints": []any{
			object{"id": "endpoint-a", "name": "A", "variants": []any{}},
			object{"id": "endpoint-b", "name": "B", "variants": []any{}},
		},
	}
	w.syncMockTreeExpansion(reloaded)
	if !w.folded["folder:folder-a"] || !w.folded["folder:folder-b"] || !w.folded["endpoint:endpoint-b"] || w.folded["endpoint:endpoint-a"] {
		t.Fatal("reload did not preserve existing state and collapse new branches", w.folded)
	}
	w.folded["folder:folder-b"] = false
	w.syncMockTreeExpansion(reloaded)
	if w.folded["folder:folder-b"] {
		t.Fatal("reload changed an existing node's expanded state", w.folded)
	}
}

func TestRevealMockNodeExpandsItsAncestors(t *testing.T) {
	data := object{
		"folders": []any{
			object{"id": "api-folder", "name": "API"},
			object{"id": "responses", "name": "Responses", "parentEndpointId": "endpoint", "responseEndpointId": "endpoint"},
			object{"id": "nested", "name": "Nested", "parentId": "responses", "responseEndpointId": "endpoint"},
		},
		"endpoints": []any{object{"id": "endpoint", "name": "Orders", "folderId": "api-folder", "variants": []any{object{"id": "variant", "name": "Created", "folderId": "nested"}}}},
	}
	nodes := mockNodes(data)
	var target mockNode
	for _, n := range nodes {
		if n.treeKey() == "variant:variant" {
			target = n
		}
	}
	w := &workspace{folded: map[string]bool{"folder:api-folder": true, "endpoint:endpoint": true, "folder:responses": true, "folder:nested": true}}
	w.revealMockNode(data, target)
	for _, key := range []string{"folder:api-folder", "endpoint:endpoint", "folder:responses", "folder:nested"} {
		if w.folded[key] {
			t.Fatalf("ancestor %q stayed collapsed: %#v", key, w.folded)
		}
	}
}

func TestMockMoveConstraints(t *testing.T) {
	root := mockNode{kind: "root"}
	folder := mockNode{kind: "folder", id: "f"}
	child := mockNode{kind: "folder", id: "c", parent: "f"}
	ep := mockNode{kind: "endpoint", id: "e", owner: "e"}
	nestedEndpoint := mockNode{kind: "endpoint", id: "nested-e", owner: "nested-e", parent: "f"}
	responseFolder := mockNode{kind: "folder", id: "r", owner: "e", parent: "e"}
	v := mockNode{kind: "variant", id: "v", owner: "e", parent: "e"}
	nestedResponseFolder := mockNode{kind: "folder", id: "nested-r", owner: "e", parent: "r"}
	nestedVariant := mockNode{kind: "variant", id: "nested-v", owner: "e", parent: "r"}
	index := map[string]mockNode{"f": folder, "c": child, "r": responseFolder, "nested-r": nestedResponseFolder, "e": ep, "nested-e": nestedEndpoint}
	if folder.canMove(child, index) || v.canMove(folder, index) || v.canMove(root, index) || ep.canMove(responseFolder, index) || !v.canMove(responseFolder, index) || !ep.canMove(folder, index) {
		t.Fatal("invalid drop scope")
	}
	if ep.canMove(root, index) || !nestedEndpoint.canMove(root, index) || v.canMove(ep, index) || !nestedVariant.canMove(ep, index) {
		t.Fatal("root and endpoint drops do not match the web tree")
	}
	if folder.canMove(root, index) || !child.canMove(root, index) || responseFolder.canMove(root, index) || !nestedResponseFolder.canMove(ep, index) {
		t.Fatal("folder drops do not match the web tree")
	}
	name := strings.Repeat("名", 100)
	copy := copyName(name, nil)
	if len([]rune(copy)) != 100 || copyName(name, []object{{"name": copy}}) == copy {
		t.Fatal(copy)
	}
}

func TestMockTreeParentKeys(t *testing.T) {
	tests := []struct {
		name string
		node mockNode
		want string
	}{
		{"root folder", mockNode{kind: "folder", id: "root-folder"}, "root:"},
		{"nested regular folder", mockNode{kind: "folder", id: "child", parent: "parent"}, "folder:parent"},
		{"response folder", mockNode{kind: "folder", id: "response-folder", parent: "endpoint", owner: "endpoint"}, "endpoint:endpoint"},
		{"nested response folder", mockNode{kind: "folder", id: "child", parent: "response-folder", owner: "endpoint"}, "folder:response-folder"},
		{"endpoint", mockNode{kind: "endpoint", id: "endpoint", parent: "folder"}, "folder:folder"},
		{"root response", mockNode{kind: "variant", id: "variant", parent: "endpoint", owner: "endpoint"}, "endpoint:endpoint"},
		{"nested response", mockNode{kind: "variant", id: "variant", parent: "response-folder", owner: "endpoint"}, "folder:response-folder"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.node.treeParentKey(); got != tt.want {
				t.Fatalf("treeParentKey() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestVariantDropOrder(t *testing.T) {
	items := []object{{"id": "a"}, {"id": "x", "folderId": "f"}, {"id": "b"}, {"id": "c"}}
	if got := variantOrder(items, "a", "c", true); !slices.Equal(got, []string{"b", "x", "c", "a"}) {
		t.Fatal(got)
	}
	if got := variantOrder(items, "c", "a", false); !slices.Equal(got, []string{"c", "x", "a", "b"}) {
		t.Fatal(got)
	}
	if variantOrder(items, "a", "x", true) != nil || variantOrder(items, "b", "c", false) != nil {
		t.Fatal("invalid or redundant reorder")
	}
}
