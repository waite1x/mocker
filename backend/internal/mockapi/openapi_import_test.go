package mockapi

import (
	"encoding/json"
	"testing"
)

func TestImportFolderSync(t *testing.T) {
	var input OpenAPIInput
	err := json.Unmarshal([]byte(`{
 "document":{"openapi":"3.0.3","servers":[{"url":"https://new.test"}],"paths":{
 "/users":{"post":{"summary":"Save user","parameters":[
 {"in":"query","name":"count","schema":{"type":"integer","default":3}},
 {"in":"query","name":"sort","schema":{"type":"string","default":"asc"}},
 {"in":"header","name":"X-ID","schema":{"type":"string"}}],
 "requestBody":{"content":{"application/json":{"schema":{"type":"object","properties":{
 "name":{"type":"string","default":"guest"},"age":{"type":"integer","default":21},"active":{"type":"boolean","default":true}}}}}}}},
 "/health":{"get":{"tags":["Checks"]}}
 }},
 "folderId":"target",
 "folders":[{"id":"target"},{"id":"old","parentId":"target"},{"id":"other"},{"id":"nested","parentId":"target","linked":true}],
 "managedFolderIds":["old","other"],
 "requests":[{"id":"outside","folderId":"other"},{"id":"independent","folderId":"nested"},
 {"id":"stale","name":"obsolete","folderId":"old"},
 {"id":"manual","folderId":"target","openApiIdentity":"POST /users","method":"POST","url":"https://old.test/users",
 "bodyMode":"json","body":"{\"name\":\"manual\",\"age\":\"incompatible\",\"retired\":true}",
 "params":[{"key":"count","value":"oops"},{"key":"sort","value":"desc"},{"key":"retired","value":"no"}],
 "headers":[{"key":"x-id","value":"keep"}]}]
 }`), &input)
	if err != nil {
		t.Fatal(err)
	}
	result, err := SyncOpenAPI(input)
	if err != nil {
		t.Fatal(err)
	}
	if result.Added != 1 || result.Updated != 1 || result.Removed != 1 || result.RemovedIDs[0] != "stale" || len(result.RemovedFolders) != 1 || result.RemovedFolders[0] != "old" {
		t.Fatalf("bad changes: %+v", result)
	}
	if len(result.Folders) != 1 || result.Folders[0].ParentID != "target" {
		t.Fatal(result.Folders)
	}
	user := result.Requests[1]
	if user["id"] != "manual" || user["url"] != "https://new.test/users" {
		t.Fatal(user)
	}
	params := pairIndex(user["params"], false)
	if len(params) != 2 || params["count"]["value"] != "3" || params["sort"]["value"] != "desc" || pairIndex(user["headers"], true)["x-id"]["value"] != "keep" {
		t.Fatal(user)
	}
	var body apiObject
	if json.Unmarshal([]byte(str(user["body"])), &body) != nil || len(body) != 3 || body["name"] != "manual" || body["age"] != float64(21) || body["active"] != true {
		t.Fatal(user["body"])
	}
	input.Folders = append(input.Folders, result.Folders...)
	input.Managed = result.Managed
	input.Requests = result.Requests
	raw, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &input); err != nil {
		t.Fatal(err)
	}
	repeat, err := SyncOpenAPI(input)
	if err != nil || repeat.Updated+repeat.Added+repeat.Removed != 0 {
		t.Fatalf("not idempotent: %+v %v", repeat, err)
	}
}

func TestImportRejectsInvalidTargetsAndDocuments(t *testing.T) {
	input := OpenAPIInput{Document: apiObject{"openapi": "3.0.0", "paths": apiObject{}}, FolderID: "gone"}
	if _, err := SyncOpenAPI(input); err == nil {
		t.Fatal("missing folder accepted")
	}
	input.FolderID = ""
	input.Document = apiObject{"openapi": "3.0.0", "paths": []any{}}
	if _, err := SyncOpenAPI(input); err == nil {
		t.Fatal("invalid paths accepted")
	}
}

func TestImportSwaggerManualAndDefaults(t *testing.T) {
	var input OpenAPIInput
	if err := json.Unmarshal([]byte(`{"document":{"swagger":"2.0","host":"example.org","basePath":"/v1","paths":{"/users":{"get":{"parameters":[{"in":"query","name":"page","type":"integer","default":5}]}}}},"requests":[{"id":"existing","method":"GET","url":"https://example.org/v1/users","params":[{"key":"page","value":"2"}],"openApiBaseline":{"params":[{"key":"page","value":"2"}]}}]}`), &input); err != nil {
		t.Fatal(err)
	}
	result, err := SyncOpenAPI(input)
	if err != nil {
		t.Fatal(err)
	}
	if result.Added != 0 || result.Removed != 0 || result.Updated != 1 || pairIndex(result.Requests[0]["params"], false)["page"]["value"] != "5" {
		t.Fatal(result)
	}
}
