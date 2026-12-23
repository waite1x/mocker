package mockapi

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestParseOpenAPIYAMLAndExternalReferences(t *testing.T) {
	root := strings.Join([]string{
		"openapi: 3.1.0",
		"info: {title: Example, version: '1'}",
		"paths:",
		"  /users:",
		"    get:",
		"      parameters:",
		"        - $ref: ./parts/parameters.yaml#/page",
		"      responses:",
		"        '200': {$ref: '#/components/responses/Ok'}",
		"components:",
		"  responses:",
		"    Ok: {description: success}",
	}, "\n")
	input := OpenAPIParseInput{
		SourceDocument:  root,
		DocumentBaseURL: "https://example.test/spec/openapi.yaml",
		ReferenceDocuments: map[string]string{
			"https://example.test/spec/parts/parameters.yaml": "page: {name: page, in: query, schema: {$ref: './types.yaml#/number'}}",
		},
	}
	result, err := ParseOpenAPI(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.MissingReferences) != 1 || result.MissingReferences[0] != "https://example.test/spec/parts/types.yaml" {
		t.Fatalf("nested reference request was wrong: %+v", result.MissingReferences)
	}
	input.ReferenceDocuments["https://example.test/spec/parts/types.yaml"] = "number: {type: integer}"
	result, err = ParseOpenAPI(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.MissingReferences) != 0 {
		t.Fatalf("unexpected missing refs: %+v", result.MissingReferences)
	}
	path := resolveOpenAPIObject(result.Document, object(result.Document["paths"])["/users"])
	operation := object(path["get"])
	parameter := resolveOpenAPIObject(result.Document, head(operation["parameters"]))
	if parameter["name"] != "page" || resolveOpenAPIObject(result.Document, parameter["schema"])["type"] != "integer" {
		t.Fatalf("external YAML reference was not resolved: %+v", parameter)
	}
	response := resolveOpenAPIObject(result.Document, object(object(operation["responses"])["200"]))
	if response["description"] != "success" {
		t.Fatalf("internal reference was not resolved: %+v", response)
	}
}

func TestParseOpenAPIReturnsMissingExternalDocuments(t *testing.T) {
	result, err := ParseOpenAPI(OpenAPIParseInput{
		SourceDocument:  `{"openapi":"3.0.3","paths":{"/items":{"get":{"responses":{"200":{"$ref":"./common.json#/ok"}}}}}}`,
		DocumentBaseURL: "https://example.test/openapi.json",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.MissingReferences) != 1 || result.MissingReferences[0] != "https://example.test/common.json" {
		t.Fatalf("unexpected missing references: %+v", result.MissingReferences)
	}
}

func TestParseOpenAPIResolvesSharedReferencesInLargeDocuments(t *testing.T) {
	const pathCount = 1200
	properties := apiObject{}
	for index := 0; index < 160; index++ {
		properties[fmt.Sprintf("field%d", index)] = apiObject{"type": "string", "example": "value"}
	}
	paths := apiObject{}
	for index := 0; index < pathCount; index++ {
		paths[fmt.Sprintf("/resource-%d", index)] = apiObject{"get": apiObject{"parameters": []any{apiObject{"$ref": "#/components/parameters/shared"}}}}
	}
	input := OpenAPIParseInput{SourceDocument: ""}
	document := apiObject{
		"openapi": "3.0.3",
		"components": apiObject{"parameters": apiObject{"shared": apiObject{
			"name": "filter", "in": "query", "schema": apiObject{"type": "object", "properties": properties},
		}}},
		"paths": paths,
	}
	raw, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	input.SourceDocument = string(raw)
	result, err := ParseOpenAPI(input)
	if err != nil {
		t.Fatal(err)
	}
	importedPaths := object(result.Document["paths"])
	if len(importedPaths) != pathCount {
		t.Fatalf("got %d paths, want %d", len(importedPaths), pathCount)
	}
	resource := resolveOpenAPIObject(result.Document, importedPaths["/resource-1199"])
	parameter := resolveOpenAPIObject(result.Document, head(object(resource["get"])["parameters"]))
	if len(object(resolveOpenAPIObject(result.Document, parameter["schema"])["properties"])) != 160 {
		t.Fatalf("shared reference was incomplete: %+v", parameter)
	}
}

func TestParseOpenAPIReturnsUnresolvedInternalReferenceError(t *testing.T) {
	_, err := ParseOpenAPI(OpenAPIParseInput{
		SourceDocument: `{"openapi":"3.0.3","paths":{"/x":{"$ref":"#/missing"}}}`,
	})
	if err == nil {
		t.Fatal("expected unresolved internal reference error")
	}
}

func TestParseOpenAPIKeepsRecursiveSchemasFiniteAndImportable(t *testing.T) {
	result, err := ParseOpenAPI(OpenAPIParseInput{SourceDocument: `{
		"openapi":"3.0.3",
		"info":{"title":"Recursive","version":"1"},
		"paths":{"/nodes":{"post":{"requestBody":{"content":{"application/json":{"schema":{"$ref":"#/components/schemas/Node"}}}},"responses":{"200":{"description":"ok"}}}}},
		"components":{"schemas":{"Node":{"type":"object","properties":{"value":{"type":"string"},"child":{"$ref":"#/components/schemas/Node"}}}}}
	}`})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(scalar(result.Document), `"$ref":"#/components/schemas/Node"`) {
		t.Fatal("recursive schema reference was not preserved")
	}
	imported, err := SyncOpenAPI(OpenAPIInput{Document: result.Document, FolderID: "", Folders: nil})
	if err != nil {
		t.Fatal(err)
	}
	if imported.Total != 1 || !strings.Contains(str(imported.Requests[0]["body"]), `"child"`) {
		t.Fatalf("recursive schema was not imported: %+v", imported)
	}
}

func TestParseOpenAPISwagger2(t *testing.T) {
	result, err := ParseOpenAPI(OpenAPIParseInput{SourceDocument: `swagger: "2.0"
info: {title: Legacy, version: "1"}
basePath: /v1
paths:
  /users/{id}:
    get:
      parameters:
        - {name: id, in: path, required: true, type: string}
      responses:
        "200": {description: ok}
`})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(str(result.Document["openapi"]), "3.") {
		t.Fatalf("Swagger 2 was not converted: %+v", result.Document)
	}
	imported, err := SyncOpenAPI(OpenAPIInput{Document: result.Document, FolderID: ""})
	if err != nil {
		t.Fatal(err)
	}
	if imported.Total != 1 || str(imported.Requests[0]["method"]) != "GET" {
		t.Fatalf("Swagger 2 operation was not imported: %+v", imported)
	}
}
