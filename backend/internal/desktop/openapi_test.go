package desktop

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/waite1x/mocker/internal/mockapi"
)

func TestSyncPreservesDrafts(t *testing.T) {
	before := collection{ID: "c"}
	after := collection{ID: "c"}
	var tabs []requestTab
	for _, id := range []string{"clean", "edited", "removed", "other"} {
		before.Requests = append(before.Requests, savedRequest{ID: id, draft: draft{URL: "old"}})
		if id != "removed" {
			after.Requests = append(after.Requests, savedRequest{ID: id, draft: draft{URL: "new"}})
		}
		tabs = append(tabs, requestTab{Request: draft{URL: "old"}, SavedRef: map[string]string{"collectionId": "c", "requestId": id}})
	}
	tabs[1].Request.URL = "mine"
	tabs[3].SavedRef["collectionId"] = "unrelated"
	next := syncedTabs(tabs, before, after)
	if next[0].Request.URL != "new" || next[0].SavedRef == nil || next[1].Request.URL != "mine" || next[1].SavedRef != nil ||
		next[2].Request.URL != "old" || next[2].SavedRef != nil || next[3].Request.URL != "old" || next[3].SavedRef == nil ||
		tabs[0].Request.URL != "old" || tabs[1].SavedRef == nil {
		t.Fatalf("unexpected sync result %+v", next)
	}
}

func TestSyncRejectsConcurrentChanges(t *testing.T) {
	root, err := mockapi.OpenStore(filepath.Join(t.TempDir(), "sync.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	project, err := root.SaveProject("", "sync")
	if err != nil {
		t.Fatal(err)
	}
	store, err := root.ProjectStore(project.ID)
	if err != nil {
		t.Fatal(err)
	}
	load := func(key string) (*mockapi.WorkspaceSnapshot, []string) {
		t.Helper()
		var data []string
		version, err := store.LoadWorkspace(key, &data)
		if err != nil {
			t.Fatal(err)
		}
		return version, data
	}
	c, _ := load("collections")
	tabs, _ := load("tabs")
	commit := func(value string) error {
		return store.CommitWorkspace(mockapi.WorkspaceEdit{Before: c, After: []string{value}}, mockapi.WorkspaceEdit{Before: tabs, After: []string{value}})
	}
	if err := commit("initial"); err != nil {
		t.Fatal(err)
	}
	if err := store.WriteWorkspace("tabs", []string{"external"}); err != nil {
		t.Fatal(err)
	}
	if err := commit("stale"); !errors.Is(err, mockapi.ErrWorkspaceChanged) {
		t.Fatal(err)
	}
	_, groups := load("collections")
	_, current := load("tabs")
	if groups[0] != "initial" || current[0] != "external" {
		t.Fatalf("partial commit %v %v", groups, current)
	}
	tabs, _ = load("tabs")
	if err := commit("fresh"); err != nil {
		t.Fatal(err)
	}
	if err := store.WriteWorkspace("collections", []string{"remote"}); err != nil {
		t.Fatal(err)
	}
	if err := commit("stale"); !errors.Is(err, mockapi.ErrWorkspaceChanged) {
		t.Fatal(err)
	}
}

func TestLocalSpecSync(t *testing.T) {
	dir := t.TempDir()
	spec := filepath.Join(dir, "root.yaml")
	if err := os.WriteFile(spec, []byte("openapi: 3.0.3\npaths:\n  /orders:\n    get:\n      $ref: './operations.yaml#/orders'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "operations.yaml"), []byte("orders:\n  operationId: listOrders\n  summary: Orders\n  parameters:\n    - name: status\n      in: query\n      schema:\n        type: string\n"), 0600); err != nil {
		t.Fatal(err)
	}
	source := specSource{URL: "root.yaml"}
	doc, err := loadSpec(t.Context(), source, spec)
	if err != nil {
		t.Fatal(err)
	}
	original := collection{ID: "one", Folders: []requestFolder{{ID: "target"}, {ID: "linked", ParentID: "target", Source: json.RawMessage(`{}`)}}, Requests: []savedRequest{{ID: "root"}, {ID: "separate", FolderID: "linked"}, {ID: "old", FolderID: "target"}}}
	plan, err := previewSpec(original, "target", source, doc)
	if err != nil {
		t.Fatal(err)
	}
	if plan.result.Removed != 1 || plan.result.RemovedIDs[0] != "old" || plan.result.Added != 1 || len(plan.group.Requests) != 3 || original.Requests[2].ID != "old" {
		t.Fatal("incorrect preview scope")
	}
	item := &plan.group.Requests[2]
	if item.Identity == "" || len(item.Params) != 1 {
		t.Fatal("missing imported operation")
	}
	item.Params[0].Value = "pending"
	next, err := previewSpec(plan.group, "target", source, doc)
	if err != nil {
		t.Fatal(err)
	}
	if next.group.Requests[2].ID != item.ID || next.group.Requests[2].Params[0].Value != "pending" {
		t.Fatal("request data lost on sync")
	}
}

func TestRemoteSpecAuth(t *testing.T) {
	external := httptest.NewServer(http.HandlerFunc(func(out http.ResponseWriter, req *http.Request) {
		if req.Header.Get("Authorization") != "" {
			t.Error("credentials sent across origins")
		}
		fmt.Fprint(out, `{"summary":"Orders"}`)
	}))
	defer external.Close()
	server := httptest.NewServer(http.HandlerFunc(func(out http.ResponseWriter, req *http.Request) {
		user, password, ok := req.BasicAuth()
		if !ok || user != "reader" || password != "example" {
			out.WriteHeader(401)
			return
		}
		fmt.Fprintf(out, `{"openapi":"3.0.3","paths":{"/orders":{"get":{"$ref":"%s"}}}}`, external.URL)
	}))
	defer server.Close()
	source := specSource{URL: server.URL, Auth: &credentials{"reader", "example"}}
	doc, err := loadSpec(t.Context(), source, "")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := previewSpec(collection{}, "", source, doc)
	if err != nil || plan.result.Added != 1 {
		t.Fatalf("import failed: %v", err)
	}
}
