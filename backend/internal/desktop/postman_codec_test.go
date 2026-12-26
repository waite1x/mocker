package desktop

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/waite1x/mocker/internal/mockapi"
)

func TestPostmanWorkspaceRoundTrip(t *testing.T) {
	raw := []byte(`{"info":{"name":"Orders"},"auth":{"type":"bearer","bearer":[{"key":"token","value":"{{token}}"}]},"item":[
 {"name":"outer","item":[{"name":"inner","item":[
 {"name":"Read","request":{"description":"Read orders","method":"GET","url":{"raw":"https://example.org/orders?id=1#anchor","query":[{"key":"id","value":"1","disabled":true}]},"header":[{"key":"X-ID","value":"42"}]}},
 {"name":"Create","request":{"description":{"content":"Create an order"},"url":"https://example.org/orders","method":"POST","auth":{"type":"basic","basic":[{"key":"username","value":"name"},{"key":"password","value":"secret"}]},"body":{"mode":"raw","raw":"{}","options":{"raw":{"language":"json"}}}}},
 {"name":"Upload","request":{"method":"POST","url":"https://example.org/files","auth":{"type":"apikey","apikey":[{"key":"in","value":"query"},{"key":"key","value":"key"},{"key":"value","value":"{{key}}"}]},"body":{"mode":"formdata","formdata":[{"key":"file","type":"file","src":"C:\\files\\order.txt"}]}}}
 ]},{"name":"empty","item":[]}]}
 ]}`)
	group, err := importPostman("orders.json", raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(group.Requests) != 3 || len(group.Folders) != 3 || group.paths()[group.Requests[0].FolderID] != "outer / inner" {
		t.Fatal("incorrect folder hierarchy")
	}
	read, create, upload := group.Requests[0], group.Requests[1], group.Requests[2]
	if read.URL != "https://example.org/orders#anchor" || read.Description != "Read orders" || read.Params[0].Enabled || read.Auth != "inherit" || group.Settings.Auth.AuthValue != "{{token}}" || group.Settings.Auth.Type != "bearer" || read.Headers[0].Value != "42" {
		t.Fatal("query, header or inherited auth lost")
	}
	if create.Description != "Create an order" || create.AuthPassword != "secret" || create.AuthValue != "name" || create.BodyMode != "json" || create.Body != "{}" {
		t.Fatal("basic auth or JSON lost")
	}
	if upload.FormParams[0].FileName != "order.txt" || upload.APIKeyLocation != "query" || upload.APIKeyValue != "{{key}}" {
		t.Fatal("file or API key lost")
	}
	store, err := mockapi.OpenStore(filepath.Join(t.TempDir(), "workspace.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.WriteWorkspace("collections", []collection{group}); err != nil {
		t.Fatal(err)
	}
	var saved []collection
	if err := store.ReadWorkspace("collections", &saved); err != nil {
		t.Fatal(err)
	}
	doc, err := saved[0].exportPostman()
	if err != nil {
		t.Fatal(err)
	}
	exported, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := importPostman("roundtrip.json", exported)
	if err != nil {
		t.Fatal(err)
	}
	again, err := restored.exportPostman()
	if err != nil || !reflect.DeepEqual(doc, again) {
		t.Fatalf("round trip changed data: %v", err)
	}
	if len(restored.Requests) != 3 || restored.Requests[1].AuthPassword != "secret" || restored.Requests[2].FormParams[0].FileName != "order.txt" {
		t.Fatal("SQLite round trip lost fields")
	}
}

func TestWebPostmanFields(t *testing.T) {
	group, err := importPostman("sample.json", []byte(`{"item":[{"request":{"url":"{{baseUrl}}/users/{id}?debug={ignored}","header":[{"key":"Content-Type","value":"application/problem+json"}],"body":{"mode":"raw","raw":"{}","options":{"raw":{"language":"text"}}}}},{"name":"folder","item":[{"name":"Upload","request":{"body":{"mode":"formdata","formdata":[{"key":"title","value":"Hello"}]}}}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	r := group.Requests[0]
	if r.BodyMode != "json" || len(r.PathParams) != 1 || r.PathParams[0].Key != "id" || r.Name != "Imported request" {
		t.Fatal(r)
	}
	doc, err := group.exportPostman()
	if err != nil || doc.Items[0].Items == nil || (*doc.Items[0].Items)[0].Request.Body.Form[0].Type != "text" {
		t.Fatal(doc, err)
	}
}
