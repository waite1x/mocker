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
	w := workspace{server: srv.URL, project: "p", page: "http-data", data: object{"data": object{"collections": sampleLibrary}}}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1280, 960))
	a.Find("id:collection-tree")
	root := a.Find("id:saved-g-")
	folder := a.Find("id:saved-g-f")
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
	a.RightClick("id:saved-context-menu-g-")
	a.Press("text:集合设置")
	a.Find("text:默认认证")
	a.Press("role:button 添加请求头")
	a.Find("role:checkbox 启用")
	a.Press("role:button 取消")
	a.DragTo("id:saved-g-r", "id:saved-g-f")
	a.WaitUntil(2*time.Second, func() bool { return w.read("collections") != sampleLibrary })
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
	a.Press("id:saved-g2-")
	if w.selectedCollectionID != "g2" {
		t.Fatalf("collection selected %q", w.selectedCollectionID)
	}
	a.Press("role:button 保存")
	a.WaitUntil(2*time.Second, func() bool { return c.ref["collectionId"] == "g2" })
	if c.Name != "User" || c.historyID != "" || c.section != "认证" || len(c.Params) != 1 || c.Params[0].Key != "q" {
		t.Fatal(c)
	}
	id := c.ref["requestId"]
	a.Press("id:saved-g-")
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
