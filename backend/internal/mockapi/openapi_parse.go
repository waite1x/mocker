package mockapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/getkin/kin-openapi/openapi2"
	"github.com/getkin/kin-openapi/openapi2conv"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/gin-gonic/gin"
)

const maxOpenAPIDocumentSize = 20 << 20
const maxOpenAPIReferenceCount = 64

var errOpenAPIReferenceDocumentMissing = errors.New("OpenAPI reference document was not provided")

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

// ParseOpenAPI parses and resolves an OpenAPI document using kin-openapi. The
// browser continues to fetch external documents so existing CORS and auth
// behavior is preserved; the loader only reads documents supplied by the caller.
func ParseOpenAPI(input OpenAPIParseInput) (*OpenAPIParseResult, error) {
	if strings.TrimSpace(input.SourceDocument) == "" {
		return nil, errors.New("OpenAPI document is empty")
	}
	if len(input.SourceDocument) > maxOpenAPIDocumentSize {
		return nil, errors.New("OpenAPI document exceeds 20 MB")
	}

	rootURL := ""
	var rootLocation *url.URL
	if baseURL := strings.TrimSpace(input.DocumentBaseURL); baseURL != "" {
		var err error
		rootURL, err = canonicalDocumentURL(baseURL)
		if err != nil {
			return nil, errors.New("OpenAPI document base URL must be absolute")
		}
		rootLocation, err = url.Parse(rootURL)
		if err != nil {
			return nil, errors.New("OpenAPI document base URL must be absolute")
		}
	}

	documents := make(map[string][]byte, len(input.ReferenceDocuments)+1)
	if rootURL != "" {
		documents[rootURL] = []byte(input.SourceDocument)
	}
	for referenceURL, raw := range input.ReferenceDocuments {
		if len(raw) > maxOpenAPIDocumentSize {
			return nil, fmt.Errorf("Referenced OpenAPI document exceeds 20 MB: %s", referenceURL)
		}
		canonical, err := canonicalDocumentURL(referenceURL)
		if err != nil {
			return nil, fmt.Errorf("Invalid OpenAPI reference document URL: %s", referenceURL)
		}
		documents[canonical] = []byte(raw)
	}
	maxDocumentCount := maxOpenAPIReferenceCount
	if rootURL != "" {
		maxDocumentCount++
	}
	if len(documents) > maxDocumentCount {
		return nil, errors.New("Too many external OpenAPI documents")
	}

	missing := map[string]bool{}
	loader := openapi3.NewLoader()
	loader.ReadFromURIFunc = func(_ *openapi3.Loader, location *url.URL) ([]byte, error) {
		if location == nil {
			return nil, errors.New("OpenAPI reference has no document URL")
		}
		canonical, err := canonicalDocumentURL(location.String())
		if err != nil {
			return nil, fmt.Errorf("OpenAPI reference must use an absolute document URL: %s", location)
		}
		if raw, ok := documents[canonical]; ok {
			return raw, nil
		}
		missing[canonical] = true
		if len(missing) > maxOpenAPIReferenceCount {
			return nil, errors.New("Too many external OpenAPI documents")
		}
		return nil, errOpenAPIReferenceDocumentMissing
	}

	data := []byte(input.SourceDocument)
	var document *openapi3.T
	var err error
	if rootLocation != nil {
		document, err = loader.LoadFromDataWithPath(data, rootLocation)
	} else {
		document, err = loader.LoadFromData(data)
	}
	if err != nil || document == nil || !strings.HasPrefix(document.OpenAPI, "3.") {
		var swagger openapi2.T
		swaggerErr := openapi2.UnmarshalFromData(data, &swagger)
		if swaggerErr == nil && swagger.Swagger == "2.0" {
			document, err = openapi2conv.ToV3WithLoader(&swagger, loader, rootLocation)
		} else if err == nil {
			return nil, errors.New("Expected an OpenAPI 3.x or Swagger 2.0 document")
		}
	}
	if err != nil {
		if errors.Is(err, errOpenAPIReferenceDocumentMissing) && len(missing) > 0 {
			references := make([]string, 0, len(missing))
			for reference := range missing {
				references = append(references, reference)
			}
			sort.Strings(references)
			return &OpenAPIParseResult{MissingReferences: references}, nil
		}
		return nil, fmt.Errorf("Could not parse OpenAPI document: %w", err)
	}
	if document == nil || document.Paths == nil {
		return nil, errors.New("Expected an OpenAPI 3.x or Swagger 2.0 document with paths")
	}

	// External references are moved into local components. The JSON response
	// keeps recursive schemas as $ref edges instead of copying the graph inline.
	document.InternalizeRefs(context.Background(), nil)
	encoded, err := json.Marshal(document)
	if err != nil {
		return nil, fmt.Errorf("Could not serialize parsed OpenAPI document: %w", err)
	}
	var parsed apiObject
	if err := json.Unmarshal(encoded, &parsed); err != nil || parsed == nil {
		return nil, errors.New("Could not serialize parsed OpenAPI document")
	}
	if object(parsed["paths"]) == nil {
		return nil, errors.New("Expected an OpenAPI 3.x or Swagger 2.0 document with paths")
	}
	return &OpenAPIParseResult{Document: parsed}, nil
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
