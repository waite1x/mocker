package mockapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/goccy/go-yaml"
)

const maxOpenAPIDocumentSize = 20 << 20
const maxOpenAPIReferenceCount = 64

type OpenAPIParseInput struct {
	SourceDocument     string            `json:"sourceDocument"`
	DocumentBaseURL    string            `json:"documentBaseUrl"`
	ReferenceDocuments map[string]string `json:"referenceDocuments"`
}

type OpenAPIParseResult struct {
	Document          apiObject `json:"document,omitempty"`
	MissingReferences []string  `json:"missingReferences,omitempty"`
}

func (s *Server) parseOpenAPI(c *gin.Context) {
	var input OpenAPIParseInput
	if err := decodeBody(c, 64<<20, &input); err != nil {
		writeFailure(c, err)
		return
	}
	result, err := ParseOpenAPI(input)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(200, result)
}

// ParseOpenAPI parses JSON or YAML and resolves JSON references using the
// supplied raw documents. Missing external documents are returned so the
// browser can load them under its existing CORS and credential rules.
func ParseOpenAPI(input OpenAPIParseInput) (*OpenAPIParseResult, error) {
	if strings.TrimSpace(input.SourceDocument) == "" {
		return nil, errors.New("OpenAPI document is empty")
	}
	baseURL := strings.TrimSpace(input.DocumentBaseURL)
	root, err := parseOpenAPIRaw(input.SourceDocument)
	if err != nil {
		return nil, err
	}
	if _, valid := root["openapi"]; !valid && scalar(root["swagger"]) != "2.0" {
		return nil, errors.New("Expected an OpenAPI 3.x or Swagger 2.0 document")
	}

	documents := map[string]apiObject{}
	rootURL := ""
	if baseURL != "" {
		rootURL, err = canonicalDocumentURL(baseURL)
		if err != nil {
			return nil, errors.New("OpenAPI document base URL must be absolute")
		}
		documents[rootURL] = root
	} else {
		documents[""] = root
	}
	for referenceURL, raw := range input.ReferenceDocuments {
		if len(raw) > maxOpenAPIDocumentSize {
			return nil, fmt.Errorf("Referenced OpenAPI document exceeds 20 MB: %s", referenceURL)
		}
		canonical, err := canonicalDocumentURL(referenceURL)
		if err != nil {
			return nil, fmt.Errorf("Invalid OpenAPI reference document URL: %s", referenceURL)
		}
		document, err := parseOpenAPIRaw(raw)
		if err != nil {
			return nil, fmt.Errorf("Could not parse referenced OpenAPI document %s: %w", referenceURL, err)
		}
		documents[canonical] = document
	}
	if len(documents) > maxOpenAPIReferenceCount+1 {
		return nil, errors.New("Too many external OpenAPI documents")
	}

	missing := map[string]bool{}
	refCache := map[string]apiObject{}
	budget := 5_000_000
	var resolve func(any, string, map[string]bool, int) (any, error)
	resolve = func(value any, owner string, stack map[string]bool, depth int) (any, error) {
		budget--
		if budget < 0 {
			return nil, errors.New("OpenAPI document exceeds the reference resolution limit")
		}
		if depth > 512 {
			return nil, errors.New("OpenAPI document has excessive nesting")
		}
		switch node := value.(type) {
		case []any:
			result := make([]any, len(node))
			for index, child := range node {
				resolved, err := resolve(child, owner, stack, depth+1)
				if err != nil {
					return nil, err
				}
				result[index] = resolved
			}
			return result, nil
		case map[string]any:
			fields := apiObject(node)
			inherited := apiObject{}
			if reference, ok := fields["$ref"].(string); ok {
				key, targetURL, fragment, err := resolveReferenceURL(owner, reference)
				if err != nil {
					return nil, err
				}
				if !stack[key] {
					if cached, ok := refCache[key]; ok {
						inherited = cloneObject(cached)
					} else if target, ok := documents[targetURL]; !ok {
						missing[targetURL] = true
					} else {
						target, err := resolveJSONPointer(target, fragment)
						if err != nil {
							return nil, err
						}
						nextStack := cloneBoolMap(stack)
						nextStack[key] = true
						resolved, err := resolve(target, targetURL, nextStack, depth+1)
						if err != nil {
							return nil, err
						}
						objectValue, ok := resolved.(map[string]any)
						if !ok {
							return nil, fmt.Errorf("OpenAPI reference must resolve to an object: %s", reference)
						}
						inherited = cloneObject(apiObject(objectValue))
						refCache[key] = cloneObject(inherited)
					}
				}
			}
			result := cloneObject(inherited)
			for key, child := range fields {
				if key == "$ref" {
					continue
				}
				resolved, err := resolve(child, owner, stack, depth+1)
				if err != nil {
					return nil, err
				}
				result[key] = resolved
			}
			return result, nil
		default:
			return value, nil
		}
	}

	resolved, err := resolve(root, rootURL, map[string]bool{}, 0)
	if err != nil {
		return nil, err
	}
	if len(missing) > 0 {
		if len(missing) > maxOpenAPIReferenceCount {
			return nil, errors.New("Too many external OpenAPI documents")
		}
		references := make([]string, 0, len(missing))
		for reference := range missing {
			references = append(references, reference)
		}
		sort.Strings(references)
		return &OpenAPIParseResult{MissingReferences: references}, nil
	}
	document, ok := resolved.(map[string]any)
	if !ok || object(document["paths"]) == nil {
		return nil, errors.New("Expected an OpenAPI 3.x or Swagger 2.0 document with paths")
	}
	return &OpenAPIParseResult{Document: apiObject(document)}, nil
}

func parseOpenAPIRaw(raw string) (apiObject, error) {
	if len(raw) > maxOpenAPIDocumentSize {
		return nil, errors.New("OpenAPI document exceeds 20 MB")
	}
	data := []byte(raw)
	if !json.Valid(data) {
		var err error
		data, err = yaml.YAMLToJSON(data)
		if err != nil {
			return nil, fmt.Errorf("Invalid JSON or YAML OpenAPI document: %w", err)
		}
	}
	var document apiObject
	if err := json.Unmarshal(data, &document); err != nil || document == nil {
		return nil, errors.New("Invalid OpenAPI document")
	}
	return document, nil
}

func canonicalDocumentURL(raw string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil || parsed == nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", errors.New("URL must be absolute")
	}
	parsed.Fragment = ""
	parsed.RawFragment = ""
	return parsed.String(), nil
}

func resolveReferenceURL(owner, reference string) (key, targetURL, fragment string, err error) {
	parsedReference, err := url.Parse(reference)
	if err != nil {
		return "", "", "", fmt.Errorf("Invalid OpenAPI reference %q: %w", reference, err)
	}
	base, err := url.Parse(owner)
	if err != nil {
		return "", "", "", err
	}
	target := base.ResolveReference(parsedReference)
	fragment = ""
	if parsedReference.Fragment != "" {
		fragment = "#" + parsedReference.EscapedFragment()
	}
	target.Fragment = ""
	target.RawFragment = ""
	targetURL = target.String()
	if owner == "" && parsedReference.Scheme == "" && parsedReference.Path != "" {
		return "", "", "", fmt.Errorf("Relative OpenAPI reference has no document base URL: %s", reference)
	}
	return targetURL + fragment, targetURL, fragment, nil
}

func resolveJSONPointer(document any, fragment string) (any, error) {
	if fragment == "" || fragment == "#" {
		return document, nil
	}
	if !strings.HasPrefix(fragment, "#/") {
		return nil, fmt.Errorf("Unsupported OpenAPI reference fragment: %s", fragment)
	}
	current := document
	for _, encoded := range strings.Split(strings.TrimPrefix(fragment, "#/"), "/") {
		part, err := url.PathUnescape(encoded)
		if err != nil {
			return nil, fmt.Errorf("Invalid OpenAPI reference fragment: %s", fragment)
		}
		part = strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
		switch node := current.(type) {
		case map[string]any:
			value, exists := node[part]
			if !exists {
				return nil, fmt.Errorf("Unresolved OpenAPI reference: %s", fragment)
			}
			current = value
		case []any:
			index, err := parsePointerIndex(part, len(node))
			if err != nil {
				return nil, fmt.Errorf("Unresolved OpenAPI reference: %s", fragment)
			}
			current = node[index]
		default:
			return nil, fmt.Errorf("Unresolved OpenAPI reference: %s", fragment)
		}
	}
	return current, nil
}

func parsePointerIndex(value string, length int) (int, error) {
	var index int
	if value == "" {
		return 0, errors.New("empty array index")
	}
	for _, character := range value {
		if character < '0' || character > '9' {
			return 0, errors.New("invalid array index")
		}
		index = index*10 + int(character-'0')
		if index >= length {
			return 0, errors.New("array index out of range")
		}
	}
	return index, nil
}

func cloneObject(value apiObject) apiObject {
	result := apiObject{}
	for key, item := range value {
		result[key] = item
	}
	return result
}

func cloneBoolMap(value map[string]bool) map[string]bool {
	result := make(map[string]bool, len(value)+1)
	for key, item := range value {
		result[key] = item
	}
	return result
}
