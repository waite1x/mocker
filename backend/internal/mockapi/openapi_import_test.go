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
	if user["id"] != "manual" || user["url"] != "{{baseUrl}}/users" || result.BaseURL != "https://new.test" {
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

func TestImportAddsBaseURLVariableAndPathParams(t *testing.T) {
	var input OpenAPIInput
	if err := json.Unmarshal([]byte(`{
		"document": {
			"openapi": "3.0.3",
			"servers": [{
				"url": "https://{region}.example.com/{version}",
				"variables": {"region": {"default": "us"}, "version": {"default": "v1"}}
			}],
			"paths": {
				"/users/{id}/orders/{orderId}": {
					"get": {
						"summary": "Get order",
						"description": "Order details",
						"parameters": [
							{"in": "path", "name": "id", "required": true, "description": "User identifier", "schema": {"type": "integer", "default": 7}},
							{"in": "path", "name": "orderId", "required": true, "description": "Order identifier", "schema": {"type": "string"}}
						]
					}
				}
			}
		}
	}`), &input); err != nil {
		t.Fatal(err)
	}
	result, err := SyncOpenAPI(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Requests) != 1 {
		t.Fatalf("unexpected requests: %+v", result)
	}
	request := result.Requests[0]
	address := str(request["url"])
	if address != "{{baseUrl}}/users/{id}/orders/{orderId}" || result.BaseURL != "https://us.example.com/v1" {
		t.Fatalf("base URL variable was not set: %q, base %q", address, result.BaseURL)
	}
	if request["description"] != "Order details" {
		t.Fatalf("description lost: %q", request["description"])
	}
	pathParams := pairIndex(request["pathParams"], false)
	if len(pathParams) != 2 || pathParams["id"]["value"] != "7" || pathParams["id"]["description"] != "User identifier" ||
		pathParams["id"]["required"] != true || pathParams["orderId"]["value"] != "" || pathParams["orderId"]["required"] != true {
		t.Fatalf("path params missing: %+v", pathParams)
	}
	for _, row := range list(request["pathParams"]) {
		if pair := object(row); pair["key"] == "id" {
			pair["value"] = "99"
		}
	}
	input.Requests = []apiObject{request}
	repeat, err := SyncOpenAPI(input)
	if err != nil {
		t.Fatal(err)
	}
	if repeat.Updated != 0 || repeat.Added != 0 || repeat.Removed != 0 {
		t.Fatalf("path parameter sync was not stable: %+v", repeat)
	}
	if pairIndex(repeat.Requests[0]["pathParams"], false)["id"]["value"] != "99" {
		t.Fatalf("path parameter value was overwritten: %+v", repeat.Requests[0]["pathParams"])
	}
}

func TestImportWithoutServerKeepsRelativeOpenApiPath(t *testing.T) {
	var input OpenAPIInput
	if err := json.Unmarshal([]byte(`{"document":{"openapi":"3.0.3","paths":{"/users/{id}":{"get":{"summary":"Get user"}}}}}`), &input); err != nil {
		t.Fatal(err)
	}
	result, err := SyncOpenAPI(input)
	if err != nil {
		t.Fatal(err)
	}
	address := str(result.Requests[0]["url"])
	if address != "{{baseUrl}}/users/{id}" || result.BaseURL != "" {
		t.Fatalf("unexpected fallback URL: %q", address)
	}
	params := pairIndex(result.Requests[0]["pathParams"], false)
	if len(params) != 1 || params["id"]["required"] != true || params["id"]["value"] != "" {
		t.Fatalf("route path parameter missing: %+v", params)
	}
}

func TestImportSwaggerKeepsPathVariable(t *testing.T) {
	var input OpenAPIInput
	if err := json.Unmarshal([]byte(`{
		"document": {
			"swagger": "2.0",
			"host": "api.example.org",
			"basePath": "/v1",
			"paths": {"/users/{id}": {"get": {"parameters": [
				{"in": "path", "name": "id", "required": true, "type": "string", "default": "42"}
			]}}}
		}
	}`), &input); err != nil {
		t.Fatal(err)
	}
	result, err := SyncOpenAPI(input)
	if err != nil {
		t.Fatal(err)
	}
	request := result.Requests[0]
	if str(request["url"]) != "{{baseUrl}}/users/{id}" || result.BaseURL != "https://api.example.org/v1" {
		t.Fatalf("unexpected Swagger URL: %q", request["url"])
	}
	params := pairIndex(request["pathParams"], false)
	if len(params) != 1 || params["id"]["value"] != "42" {
		t.Fatalf("Swagger path parameter missing: %+v", params)
	}
}

func TestImportDoesNotDuplicateExistingBaseURLVariable(t *testing.T) {
	var input OpenAPIInput
	if err := json.Unmarshal([]byte(`{"document":{"openapi":"3.0.3","servers":[{"url":"{{baseUrl}}/v1"}],"paths":{"/users":{"get":{}}}}}`), &input); err != nil {
		t.Fatal(err)
	}
	result, err := SyncOpenAPI(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Requests) != 1 || str(result.Requests[0]["url"]) != "{{baseUrl}}/v1/users" || result.BaseURL != "" {
		t.Fatalf("existing baseUrl variable was duplicated: %+v", result)
	}
}

func TestImportKeepsOperationServerOverrides(t *testing.T) {
	var input OpenAPIInput
	if err := json.Unmarshal([]byte(`{"document":{"openapi":"3.0.3","servers":[{"url":"https://default.test/v1"}],"paths":{"/one":{"get":{}},"/two":{"servers":[{"url":"https://special.test/api"}],"get":{}}}}}`), &input); err != nil {
		t.Fatal(err)
	}
	result, err := SyncOpenAPI(input)
	if err != nil {
		t.Fatal(err)
	}
	requests := map[string]string{}
	for _, request := range result.Requests {
		requests[str(request["openApiIdentity"])] = str(request["url"])
	}
	if result.BaseURL != "https://default.test/v1" || requests["GET /one"] != "{{baseUrl}}/one" || requests["GET /two"] != "https://special.test/api/two" {
		t.Fatalf("server URLs were not preserved: base=%q requests=%+v", result.BaseURL, requests)
	}
}

func TestRequestPathWithTemplates(t *testing.T) {
	for address, expected := range map[string]string{
		"https://{region}.example.com/users/{id}?x=1": "/users/{id}",
		"{{baseUrl}}/users/{id}#part":                 "/users/{id}",
		"{{scheme}}://{{host}}/users/{id}":            "/users/{id}",
		"/users/{id}/":                                "/users/{id}",
	} {
		if actual := requestPath(address); actual != expected {
			t.Errorf("requestPath(%q) = %q, want %q", address, actual, expected)
		}
	}
}
