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
	path := object(object(result.Document["paths"])["/users"])
	operation := object(path["get"])
	parameter := object(head(operation["parameters"]))
	if parameter["name"] != "page" || object(parameter["schema"])["type"] != "integer" {
		t.Fatalf("external YAML reference was not resolved: %+v", parameter)
	}
	response := object(object(object(result.Document["components"])["responses"])["Ok"])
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
	resource := object(importedPaths["/resource-1199"])
	parameter := object(head(object(resource["get"])["parameters"]))
	if len(object(object(parameter["schema"])["properties"])) != 160 {
		t.Fatalf("shared reference was incomplete: %+v", parameter)
	}
}

func TestParseOpenAPIRejectsUnresolvedInternalReferences(t *testing.T) {
	_, err := ParseOpenAPI(OpenAPIParseInput{
		SourceDocument: `{"openapi":"3.0.3","paths":{"/x":{"$ref":"#/missing"}}}`,
	})
	if err == nil || !strings.Contains(err.Error(), "Unresolved OpenAPI reference") {
		t.Fatalf("expected unresolved internal reference error, got %v", err)
	}
}
