package mockapi

import (
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

var bracketParameter = regexp.MustCompile(`\{[^{}]+\}`)
var baseURLVariable = regexp.MustCompile(`(?i)\{\{\s*baseurl\s*\}\}`)

type apiObject = map[string]any

func object(value any) apiObject { result, _ := value.(apiObject); return result }
func list(value any) []any       { result, _ := value.([]any); return result }
func str(value any) string       { result, _ := value.(string); return result }
func cloneObject(value apiObject) apiObject {
	result := apiObject{}
	for key, item := range value {
		result[key] = item
	}
	return result
}
func first(values ...any) any {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}
func head(value any) any {
	if items := list(value); len(items) > 0 {
		return items[0]
	}
	return nil
}
func keys(values apiObject) []string {
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
func scalar(value any) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	data, _ := json.Marshal(value)
	return string(data)
}

func resolveOpenAPIObject(doc apiObject, value any) apiObject {
	current := object(value)
	seen := map[string]bool{}
	for current != nil {
		reference := str(current["$ref"])
		if reference == "" || seen[reference] {
			return current
		}
		parsed, err := url.Parse(reference)
		if err != nil || parsed.Path != "" || parsed.Host != "" || parsed.Scheme != "" {
			return current
		}
		target, err := resolveJSONPointer(doc, reference)
		if err != nil {
			return current
		}
		resolved := object(target)
		if resolved == nil {
			return current
		}
		seen[reference] = true
		merged := cloneObject(resolved)
		for key, child := range current {
			if key != "$ref" {
				merged[key] = child
			}
		}
		current = merged
	}
	return nil
}

func schemaExample(schema apiObject, depth int) any {
	budget := 20_000
	return schemaExampleForDocument(nil, schema, depth, &budget)
}

func schemaExampleForDocument(doc apiObject, schema apiObject, depth int, budget *int) any {
	if depth > 12 || *budget <= 0 {
		return nil
	}
	(*budget)--
	schema = resolveOpenAPIObject(doc, schema)
	if schema == nil {
		return nil
	}
	if sample := first(schema["example"], schema["default"], head(schema["enum"])); sample != nil {
		return sample
	}
	if alternative := first(head(schema["oneOf"]), head(schema["anyOf"])); alternative != nil {
		return schemaExampleForDocument(doc, object(alternative), depth+1, budget)
	}
	properties := object(schema["properties"])
	if properties != nil || str(schema["type"]) == "object" || schema["allOf"] != nil {
		result := apiObject{}
		for _, part := range list(schema["allOf"]) {
			for key, value := range object(schemaExampleForDocument(doc, object(part), depth+1, budget)) {
				result[key] = value
			}
		}
		for key, child := range properties {
			result[key] = schemaExampleForDocument(doc, object(child), depth+1, budget)
		}
		return result
	}
	switch str(schema["type"]) {
	case "array":
		return []any{schemaExampleForDocument(doc, object(schema["items"]), depth+1, budget)}
	case "integer", "number":
		return 0
	case "boolean":
		return false
	}
	return ""
}

func serverBase(doc, path, operation apiObject, source string) string {
	var sourceURL *url.URL
	if parsed, err := url.Parse(source); err == nil && parsed.Host != "" {
		sourceURL = parsed
	}
	sourceOrigin := ""
	if sourceURL != nil {
		sourceOrigin = sourceURL.Scheme + "://" + sourceURL.Host
	}
	resolveBase := func(base string) string {
		if base == "" {
			return strings.TrimRight(sourceOrigin, "/")
		}
		if sourceURL != nil {
			if strings.HasPrefix(base, "/") {
				return strings.TrimRight(sourceOrigin+base, "/")
			}
			if !strings.Contains(base, "{") {
				if relative, err := url.Parse(base); err == nil && !relative.IsAbs() {
					return strings.TrimRight(sourceURL.ResolveReference(relative).String(), "/")
				}
			}
		}
		return strings.TrimRight(base, "/")
	}
	if doc["swagger"] != nil {
		basePath := str(doc["basePath"])
		if host := str(doc["host"]); host != "" {
			scheme := str(head(doc["schemes"]))
			if scheme == "" && sourceURL != nil {
				scheme = sourceURL.Scheme
			}
			if scheme == "" {
				scheme = "https"
			}
			return strings.TrimRight(scheme+"://"+host+basePath, "/")
		}
		return resolveBase(basePath)
	}
	server := object(first(head(operation["servers"]), head(path["servers"]), head(doc["servers"])))
	base := str(server["url"])
	for name, rawVariable := range object(server["variables"]) {
		defaultValue := str(object(rawVariable)["default"])
		if defaultValue != "" {
			base = strings.ReplaceAll(base, "{"+name+"}", defaultValue)
		}
	}
	if base == "" {
		return resolveBase("")
	}
	return resolveBase(base)
}

func mediaType(content apiObject) string {
	names := keys(content)
	for _, kind := range []string{"json", "xml", "application/x-www-form-urlencoded", "multipart/form-data", ""} {
		for _, name := range names {
			if strings.Contains(strings.ToLower(name), kind) {
				return name
			}
		}
	}
	return ""
}

func requestBody(doc apiObject, request apiObject, content apiObject) apiObject {
	name := mediaType(content)
	if name == "" {
		return nil
	}
	media := object(content[name])
	schema := resolveOpenAPIObject(doc, media["schema"])
	example := media["example"]
	for _, key := range keys(object(media["examples"])) {
		if example == nil {
			example = object(object(media["examples"])[key])["value"]
		}
	}
	if example == nil && schema != nil {
		budget := 20_000
		example = schemaExampleForDocument(doc, schema, 0, &budget)
	}
	kind := strings.ToLower(strings.TrimSpace(strings.SplitN(name, ";", 2)[0]))
	switch {
	case strings.Contains(kind, "json"):
		request["bodyMode"] = "json"
		if example != nil {
			data, _ := json.MarshalIndent(example, "", "  ")
			request["body"] = string(data)
		}
	case strings.Contains(kind, "xml"):
		request["bodyMode"] = "xml"
		request["body"] = str(example)
	case kind == "application/x-www-form-urlencoded" || kind == "multipart/form-data":
		request["bodyMode"] = "form-urlencoded"
		if kind == "multipart/form-data" {
			request["bodyMode"] = "form-data"
		}
		required := map[string]bool{}
		for _, field := range list(schema["required"]) {
			required[str(field)] = true
		}
		properties := object(schema["properties"])
		for _, key := range keys(properties) {
			field := resolveOpenAPIObject(doc, properties[key])
			item := object(field["items"])
			format := str(first(field["format"], field["contentEncoding"], item["format"]))
			pair := apiPair(doc, key, field, object(example)[key])
			pair["required"] = required[key]
			if format == "binary" || format == "base64" {
				pair["fieldType"] = "file"
				pair["multiple"] = field["type"] == "array"
			}
			request["formParams"] = append(list(request["formParams"]), pair)
		}
	case kind == "application/octet-stream" || kind == "application/pdf" || strings.HasPrefix(kind, "image/"):
		request["bodyMode"] = "binary"
	default:
		request["bodyMode"] = "text"
		request["body"] = scalar(example)
	}
	if request["bodyMode"] != "form-data" {
		for _, header := range list(request["headers"]) {
			if strings.EqualFold(str(object(header)["key"]), "Content-Type") {
				return schema
			}
		}
		request["headers"] = append(list(request["headers"]), apiPair(doc, "Content-Type", nil, name))
	}
	return schema
}

func apiPair(doc apiObject, key string, definition apiObject, sample any) apiObject {
	schema := resolveOpenAPIObject(doc, definition["schema"])
	if schema == nil {
		schema = definition
	}
	return apiObject{"key": key, "value": scalar(sample), "description": str(definition["description"]), "fieldType": "text", "required": definition["required"] == true, "valueType": str(schema["type"]), "enum": schema["enum"], "enabled": true}
}

func operationTemplate(doc, path, op apiObject, method, route, source string) (apiObject, apiObject, string) {
	identity := method + " " + route
	name := str(op["summary"])
	if name == "" {
		name = str(op["operationId"])
	}
	if name == "" {
		name = identity
	}
	request := apiObject{"openApiIdentity": identity, "name": name, "description": str(op["description"]), "method": method, "pathParams": []any{}, "params": []any{}, "headers": []any{}, "formParams": []any{}, "body": "", "bodyFileName": "", "bodyMode": "none", "auth": "none", "authValue": "", "authPassword": "", "apiKeyName": "", "apiKeyValue": "", "apiKeyLocation": "header"}
	schemes := object(first(object(doc["components"])["securitySchemes"], doc["securityDefinitions"]))
	for _, entry := range list(first(op["security"], doc["security"])) {
		for _, key := range keys(object(entry)) {
			scheme := resolveOpenAPIObject(doc, schemes[key])
			switch scheme["type"] {
			case "apiKey":
				request["auth"] = "api-key"
				request["apiKeyName"] = str(scheme["name"])
				if scheme["in"] == "query" {
					request["apiKeyLocation"] = "query"
				}
			case "basic":
				request["auth"] = "basic"
			case "http":
				if scheme["scheme"] == "basic" || scheme["scheme"] == "bearer" {
					request["auth"] = scheme["scheme"]
				}
			}
			if request["auth"] != "none" {
				break
			}
		}
		if request["auth"] != "none" {
			break
		}
	}
	content := object(resolveOpenAPIObject(doc, op["requestBody"])["content"])
	params := append(append([]any{}, list(path["parameters"])...), list(op["parameters"])...)
	consumes := list(first(op["consumes"], doc["consumes"]))
	for _, raw := range params {
		param := resolveOpenAPIObject(doc, raw)
		key := str(param["name"])
		schema := resolveOpenAPIObject(doc, param["schema"])
		sample := first(param["example"], schema["example"], schema["default"], param["default"])
		pair := apiPair(doc, key, param, sample)
		switch param["in"] {
		case "path":
			pair["required"] = true
			rows := list(request["pathParams"])
			found := false
			for index, row := range rows {
				if object(row)["key"] == key {
					rows[index] = pair
					found = true
					break
				}
			}
			if found {
				request["pathParams"] = rows
			} else {
				request["pathParams"] = append(rows, pair)
			}
		case "body":
			content = apiObject{}
			for _, kind := range consumes {
				content[str(kind)] = apiObject{"schema": schema, "example": sample}
			}
			if len(content) == 0 {
				content["application/json"] = apiObject{"schema": schema, "example": sample}
			}
		case "formData", "query", "header":
			group := map[string]string{"formData": "formParams", "query": "params", "header": "headers"}[str(param["in"])]
			if group == "formParams" {
				if request["bodyMode"] == "none" {
					request["bodyMode"] = "form-urlencoded"
				}
				if param["type"] == "file" {
					pair["fieldType"] = "file"
					request["bodyMode"] = "form-data"
				}
				for _, kind := range consumes {
					if kind == "multipart/form-data" {
						request["bodyMode"] = "form-data"
					}
				}
			}
			rows := list(request[group])
			found := false
			for index, row := range rows {
				if object(row)["key"] == key {
					rows[index] = pair
					found = true
					break
				}
			}
			if !found {
				request[group] = append(rows, pair)
			}
		}
	}
	for _, token := range bracketParameter.FindAllString(route, -1) {
		key := token[1 : len(token)-1]
		found := false
		for _, row := range list(request["pathParams"]) {
			if object(row)["key"] == key {
				found = true
				break
			}
		}
		if !found {
			pair := apiPair(doc, key, apiObject{}, nil)
			pair["required"] = true
			request["pathParams"] = append(list(request["pathParams"]), pair)
		}
	}
	serverURL := serverBase(doc, path, op, source)
	requestBase := serverURL
	if !baseURLVariable.MatchString(requestBase) {
		requestBase = "{{baseUrl}}"
	}
	request["url"] = requestBase + route
	return request, requestBody(doc, request, content), serverURL
}

func requestPath(address string) string {
	if end := strings.IndexAny(address, "?#"); end >= 0 {
		address = address[:end]
	}
	if scheme := strings.Index(address, "://"); scheme >= 0 {
		if path := strings.Index(address[scheme+3:], "/"); path >= 0 {
			address = address[scheme+3+path:]
		} else {
			address = ""
		}
	} else if strings.HasPrefix(address, "//") {
		if path := strings.Index(address[2:], "/"); path >= 0 {
			address = address[2+path:]
		} else {
			address = ""
		}
	} else if strings.HasPrefix(address, "{{") {
		offset := 0
		for strings.HasPrefix(address[offset:], "{{") {
			end := strings.Index(address[offset+2:], "}}")
			if end < 0 {
				break
			}
			offset += 2 + end + 2
		}
		if strings.HasPrefix(address[offset:], "/") {
			address = address[offset:]
		}
	}
	return strings.TrimRight(address, "/")
}

func validateDocument(doc apiObject) error {
	if (!strings.HasPrefix(str(doc["openapi"]), "3.") && scalar(doc["swagger"]) != "2.0") || object(doc["paths"]) == nil {
		return errors.New("Expected an OpenAPI 3.x or Swagger 2.0 document with paths")
	}
	return nil
}
