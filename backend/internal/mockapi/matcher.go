package mockapi

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

func matchPath(pattern, requestPath string) bool {
	patternParts, requestParts := splitPath(pattern), splitPath(requestPath)
	var visit func(int, int) bool
	visit = func(i, j int) bool {
		if i == len(patternParts) {
			return j == len(requestParts)
		}
		if patternParts[i] == "**" {
			if visit(i+1, j) {
				return true
			}
			return j < len(requestParts) && visit(i, j+1)
		}
		if j >= len(requestParts) {
			return false
		}
		if patternParts[i] == "*" || strings.HasPrefix(patternParts[i], ":") {
			return visit(i+1, j+1)
		}
		left, errLeft := url.PathUnescape(patternParts[i])
		right, errRight := url.PathUnescape(requestParts[j])
		if errLeft != nil || errRight != nil || left != right {
			return false
		}
		return visit(i+1, j+1)
	}
	return visit(0, 0)
}

func splitPath(value string) []string {
	parts := strings.Split(strings.Trim(value, "/"), "/")
	if len(parts) == 1 && parts[0] == "" {
		return nil
	}
	return parts
}

func matchesConditions(variant VariantInput, request MatchRequest) bool {
	for _, condition := range variant.Query {
		if !checkCondition(request.Query[condition.Key], condition) {
			return false
		}
	}
	for _, condition := range variant.Headers {
		var values []string
		for key, headerValues := range request.Headers {
			if strings.EqualFold(key, condition.Key) {
				values = append(values, headerValues...)
			}
		}
		if !checkCondition(values, condition) {
			return false
		}
	}
	if len(variant.Body) == 0 {
		return true
	}
	var body any
	var err error
	if variant.BodyFormat == "xml" {
		body, err = parseXML(request.BodyText)
	} else {
		err = json.Unmarshal([]byte(request.BodyText), &body)
	}
	if err != nil {
		return false
	}
	for _, condition := range variant.Body {
		if !checkCondition(getValues(body, condition.Key, variant.BodyFormat == "xml"), condition) {
			return false
		}
	}
	return true
}

func checkCondition(values []string, condition MatchCondition) bool {
	if condition.Operator == "exists" {
		return len(values) > 0
	}
	if condition.Operator == "not_exists" {
		return len(values) == 0
	}
	if condition.Operator == "not_equals" || condition.Operator == "not_contains" {
		for _, value := range values {
			if condition.Operator == "not_equals" && value == condition.Value {
				return false
			}
			if condition.Operator == "not_contains" && strings.Contains(value, condition.Value) {
				return false
			}
		}
		return len(values) > 0
	}
	for _, value := range values {
		switch condition.Operator {
		case "equals":
			if value == condition.Value {
				return true
			}
		case "contains":
			if strings.Contains(value, condition.Value) {
				return true
			}
		case "regex":
			if re, err := regexp.Compile(condition.Value); err == nil && re.MatchString(value) {
				return true
			}
		}
	}
	return false
}

var bracketPath = regexp.MustCompile(`\[['"]?([^\]'" ]+)['"]?\]`)

func pathTokens(raw string) []string {
	path := strings.TrimSpace(raw)
	path = strings.TrimPrefix(path, "$")
	path = strings.TrimPrefix(path, ".")
	path = bracketPath.ReplaceAllStringFunc(path, func(segment string) string {
		if segment == "[*]" {
			return ".[*]"
		}
		return "." + strings.Trim(segment, "[]'\"")
	})
	parts := strings.Split(path, ".")
	tokens := make([]string, 0, len(parts))
	for _, item := range parts {
		if item != "" {
			tokens = append(tokens, item)
		}
	}
	return tokens
}

func getValues(root any, rawPath string, isXML bool) []string {
	tokens := pathTokens(rawPath)
	var step func(any, int) []any
	step = func(value any, index int) []any {
		if index >= len(tokens) {
			return []any{value}
		}
		token := tokens[index]
		if token == "*" || token == "[*]" {
			children := []any{}
			switch typed := value.(type) {
			case []any:
				children = typed
			case map[string]any:
				for _, child := range typed {
					children = append(children, child)
				}
			}
			result := []any{}
			for _, child := range children {
				result = append(result, step(child, index+1)...)
			}
			return result
		}
		if position, err := strconv.Atoi(token); err == nil {
			if array, ok := value.([]any); ok && position >= 0 && position < len(array) {
				return step(array[position], index+1)
			}
			return nil
		}
		if object, ok := value.(map[string]any); ok {
			if child, exists := object[token]; exists {
				_, repeated := child.([]any)
				if isXML && !repeated && !strings.HasPrefix(token, "@_") && token != "#text" &&
					index+1 < len(tokens) && (tokens[index+1] == "0" || tokens[index+1] == "[*]") {
					return step(child, index+2)
				}
				return step(child, index+1)
			}
		}
		if isXML && token == "#text" {
			if content, ok := value.(string); ok && content != "" {
				return step(content, index+1)
			}
		}
		return nil
	}
	items := step(root, 0)
	values := make([]string, 0, len(items))
	for _, item := range items {
		if item != nil {
			values = append(values, stringValue(item))
		}
	}
	return values
}

func stringValue(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	return string(encoded)
}

var responseBodyPlaceholder = regexp.MustCompile(`\{\{\s*request\.body\.(.*?)\((json|xml)\)\s*\}\}|\{\{\s*request\.header\.([^{}]+?)\s*\}\}`)

func renderResponseTemplate(template string, request MatchRequest) string {
	var jsonBody, xmlBody any
	var jsonParsed, xmlParsed bool
	return responseBodyPlaceholder.ReplaceAllStringFunc(template, func(placeholder string) string {
		parts := responseBodyPlaceholder.FindStringSubmatch(placeholder)
		if len(parts) != 4 {
			return placeholder
		}
		if parts[3] != "" {
			for name, values := range request.Headers {
				if strings.EqualFold(name, strings.TrimSpace(parts[3])) && len(values) > 0 {
					return values[0]
				}
			}
			return placeholder
		}
		var root any
		if parts[2] == "json" {
			if !jsonParsed {
				_ = json.Unmarshal([]byte(request.BodyText), &jsonBody)
				jsonParsed = true
			}
			root = jsonBody
		} else {
			if !xmlParsed {
				xmlBody, _ = parseXML(request.BodyText)
				xmlParsed = true
			}
			root = xmlBody
		}
		values := getValues(root, parts[1], parts[2] == "xml")
		if len(values) == 0 {
			return placeholder
		}
		return values[0]
	})
}

type xmlNode struct {
	name       string
	attributes map[string]any
	children   map[string]any
	text       strings.Builder
}

func parseXML(input string) (any, error) {
	decoder := xml.NewDecoder(strings.NewReader(input))
	stack := []*xmlNode{}
	var rootName string
	var rootValue any
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch typed := token.(type) {
		case xml.StartElement:
			if len(stack) == 0 && rootName != "" {
				return nil, fmt.Errorf("multiple XML root elements")
			}
			node := &xmlNode{name: typed.Name.Local, attributes: map[string]any{}, children: map[string]any{}}
			for _, attribute := range typed.Attr {
				node.attributes["@_"+attribute.Name.Local] = attribute.Value
			}
			if len(stack) == 0 {
				rootName = node.name
			}
			stack = append(stack, node)
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text.Write([]byte(typed))
			} else if strings.TrimSpace(string(typed)) != "" {
				return nil, fmt.Errorf("text outside XML root element")
			}
		case xml.EndElement:
			if len(stack) == 0 {
				return nil, fmt.Errorf("unexpected XML end element")
			}
			node := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			value := finishXMLNode(node)
			if len(stack) == 0 {
				rootValue = value
			} else {
				addXMLChild(stack[len(stack)-1].children, node.name, value)
			}
		}
	}
	if rootName == "" || rootValue == nil || len(stack) != 0 {
		return nil, fmt.Errorf("incomplete XML document")
	}
	return map[string]any{rootName: rootValue}, nil
}

func addXMLChild(children map[string]any, name string, value any) {
	if previous, exists := children[name]; exists {
		if list, ok := previous.([]any); ok {
			children[name] = append(list, value)
		} else {
			children[name] = []any{previous, value}
		}
	} else {
		children[name] = value
	}
}

func finishXMLNode(node *xmlNode) any {
	content := strings.TrimSpace(node.text.String())
	if len(node.attributes) == 0 && len(node.children) == 0 {
		return content
	}
	result := make(map[string]any, len(node.attributes)+len(node.children)+1)
	for key, value := range node.attributes {
		result[key] = value
	}
	for key, value := range node.children {
		result[key] = value
	}
	if content != "" {
		result["#text"] = content
	}
	return result
}

func validXML(input string) bool {
	_, err := parseXML(input)
	return err == nil
}
