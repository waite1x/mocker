package desktop

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/waite1x/mocker/internal/mockapi"
)

func TestTabIsolation(t *testing.T) {
	w := workspace{config: filepath.Join(t.TempDir(), "desktop-server"), server: "https://one.example"}
	w.selectProject("p", "First")
	c := &composer{id: "a", draft: newTab().Request, file: "local-only", ref: map[string]string{"collectionId": "group", "requestId": "req"}}
	c.URL = "https://example.org"
	c.showResponse(&mockapi.HTTPResponse{Status: 202, Body: "ok"})
	w.tabs = []*composer{{id: "b", draft: newTab().Request}, c}
	w.active = c
	w.selectProject("other", "Other")
	if w.active != nil {
		t.Fatal("cross-project draft")
	}
	w.server = "https://two.example"
	w.selectProject("p", "Second")
	if w.active != nil {
		t.Fatal("cross-server draft")
	}
	w.selectProject("", "")
	w.server = "https://one.example"
	w.selectProject("p", "First")
	if len(w.tabs) != 2 || w.active != w.tabs[1] || w.active.file != "" || w.active.response == nil || w.active.response.Body != c.response.Body || w.active.response.Status != 202 || w.active.URL != c.URL || w.active.ref["requestId"] != "req" {
		t.Fatal("failed to restore active draft and response")
	}
}

func TestSaveDraftRetainsMetadata(t *testing.T) {
	raw := "[{\"id\":\"g\",\"settings\":{\"enabled\":true},\"requests\":[{\"id\":\"r\",\"folderId\":\"orders\",\"order\":8,\"openApiIdentity\":\"read\"}]}]"
	d := newTab().Request
	d.Name = " Updated "
	updated, ref, err := saveDraft(raw, d, "g", "r")
	if err != nil || ref["requestId"] != "r" {
		t.Fatal(err, ref)
	}
	var groups []object
	if err = json.Unmarshal([]byte(updated), &groups); err != nil {
		t.Fatal(err)
	}
	entries := list(groups[0]["requests"])
	if len(entries) != 1 || entries[0]["folderId"] != "orders" || entries[0]["openApiIdentity"] != "read" || entries[0]["name"] != "Updated" || entries[0]["order"] != float64(8) || groups[0]["settings"] == nil {
		t.Fatal(updated)
	}
	if _, _, err = saveDraft(raw, d, "g", "deleted"); err == nil {
		t.Fatal("missing request silently replaced")
	}
}

func TestFirstQuickSaveCreatesOneCollection(t *testing.T) {
	d := newTab().Request
	first, ref, err := saveDraft("[]", d, "", "")
	if err != nil {
		t.Fatal(err)
	}
	next, second, err := saveDraft(first, d, "", "")
	if err != nil {
		t.Fatal(err)
	}
	groups, err := decodeLibrary(next)
	if err != nil || len(groups) != 1 || groups[0]["name"] != tr("请求") || second["collectionId"] != ref["collectionId"] || len(list(groups[0]["requests"])) != 2 {
		t.Fatal(next, err)
	}
}
