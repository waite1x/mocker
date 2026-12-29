package desktop

import (
	"github.com/egoist/mygo/ui"
	"github.com/waite1x/mocker/internal/mockapi"
	"testing"
)

func TestWorkspaceViews(t *testing.T) {
	for _, w := range []float32{640, 900, 1240} {
		for _, page := range []string{"projects", "mocks", "collections", "client", "history", "environments", "settings", "help"} {
			a := newApp("")
			a.compact.Set(w < 900)
			a.page.Set(page)
			v := ui.NewTester(a.view, w, min(w, 820))
			a.endpoints.Set([]mockapi.TreeEndpoint{{ID: "1", Method: "GET", Name: "Example endpoint", Path: "/orders/123", Enabled: true}})
			a.projects.Set([]project{{ID: "1", Name: "Example"}})
			a.collections.Set([]namedItem{{ID: "x", Name: "Example collection"}})
			v.Frame()
			if page == "mocks" && !v.HasText("Example endpoint") {
				t.Errorf("endpoint missing at width %v", w)
			}
			v.Close()
		}
	}
}

func TestProjectIsolation(t *testing.T) {
	a := newApp("")
	a.switchOpenTabs("local", "one")
	a.activeTab.Peek().URL.Set("https://example.org")
	a.endpointEditingID.Set("old")
	a.switchOpenTabs("local", "two")
	if a.activeTab.Peek().URL.Peek() != "" || a.endpointEditingID.Peek() != "" {
		t.Fatal("previous project still visible")
	}
}

func TestNestedEndpoint(t *testing.T) {
	a := newApp("")
	folder := "orders"
	a.folders.Set([]mockapi.Folder{{ID: folder}})
	a.endpointTreeSelection.Set("folder:" + folder)
	a.beginNewEndpoint()
	if a.endpointFolder.Peek() != folder {
		t.Fatal("folder selection lost")
	}
	tree := buildEndpointTree(a.folders.Peek(), []mockapi.TreeEndpoint{{ID: "get", Method: "GET", Path: "/orders", FolderID: &folder, Enabled: true}})
	matches := filterEndpointNodes(tree, "orders", "GET", "enabled")
	if len(matches) != 1 || matches[0].ID != "endpoint:get" || matches[0].Children != nil {
		t.Fatal("expected matching leaf")
	}
}
