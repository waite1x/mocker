package mockapi

import (
	"encoding/json"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

func compatibleValue(value any, schema apiObject) bool {
	if text, ok := value.(string); ok && strings.Contains(text, "{{") && strings.Contains(text, "}}") {
		return true
	}
	if options := list(schema["enum"]); len(options) > 0 {
		found := false
		for _, option := range options {
			if reflect.DeepEqual(option, value) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	switch schema["type"] {
	case "string":
		_, ok := value.(string)
		return ok
	case "number":
		_, ok := value.(float64)
		return ok
	case "integer":
		number, ok := value.(float64)
		return ok && math.Trunc(number) == number
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "object":
		return object(value) != nil
	case "array":
		return list(value) != nil
	}
	return true
}

func compatiblePair(text string, pair apiObject) bool {
	if strings.Contains(text, "{{") && strings.Contains(text, "}}") {
		return true
	}
	if options := list(pair["enum"]); len(options) > 0 {
		for _, option := range options {
			if scalar(option) == text {
				return true
			}
		}
		return false
	}
	switch pair["valueType"] {
	case "integer":
		_, err := strconv.ParseInt(text, 10, 64)
		return err == nil
	case "number":
		number, err := strconv.ParseFloat(text, 64)
		return err == nil && !math.IsNaN(number) && !math.IsInf(number, 0)
	case "boolean":
		return text == "true" || text == "false"
	case "object", "array":
		var value any
		if json.Unmarshal([]byte(text), &value) != nil {
			return false
		}
		return (pair["valueType"] == "object" && object(value) != nil) || (pair["valueType"] == "array" && list(value) != nil)
	}
	return true
}

func mergeJSON(fresh, manual, baseline any, schema apiObject, hasBaseline bool) any {
	if hasBaseline && reflect.DeepEqual(manual, baseline) {
		return fresh
	}
	if !compatibleValue(manual, schema) {
		return fresh
	}
	if fields := object(fresh); fields != nil {
		previous := object(manual)
		if previous == nil {
			return fresh
		}
		properties := object(schema["properties"])
		result := apiObject{}
		for key, definition := range properties {
			if _, exists := fields[key]; !exists {
				if saved, present := previous[key]; present && compatibleValue(saved, object(definition)) {
					old, known := object(baseline)[key]
					if !known || !reflect.DeepEqual(old, saved) {
						result[key] = mergeJSON(schemaExample(object(definition), 0), saved, old, object(definition), known)
					}
				}
			}
		}
		for key, value := range fields {
			result[key] = value
			if saved, exists := previous[key]; exists {
				old, known := object(baseline)[key]
				result[key] = mergeJSON(value, saved, old, object(properties[key]), known)
			}
		}
		if len(fields) == 0 && schema["additionalProperties"] != false && len(properties) == 0 {
			return previous
		}
		return result
	}
	if items := list(fresh); items != nil {
		saved := list(manual)
		if saved == nil {
			return fresh
		}
		result := []any{}
		for index, item := range saved {
			var sample, old any
			if index < len(items) {
				sample = items[index]
			} else if len(items) > 0 {
				sample = items[0]
			} else {
				sample = schemaExample(object(schema["items"]), 0)
			}
			known := index < len(list(baseline))
			if known {
				old = list(baseline)[index]
			}
			if compatibleValue(item, object(schema["items"])) {
				result = append(result, mergeJSON(sample, item, old, object(schema["items"]), known))
			}
		}
		if len(result) == 0 && len(saved) > 0 {
			return fresh
		}
		return result
	}
	if fresh != nil && reflect.TypeOf(fresh) != reflect.TypeOf(manual) {
		return fresh
	}
	return manual
}

func mergeBody(request, existing, baseline, schema apiObject) {
	if request["bodyMode"] != existing["bodyMode"] {
		return
	}
	manual := str(existing["body"])
	if manual == "" || manual == str(baseline["body"]) {
		return
	}
	switch request["bodyMode"] {
	case "json":
		var saved, example, old any
		if json.Unmarshal([]byte(manual), &saved) != nil {
			return
		}
		if json.Unmarshal([]byte(str(request["body"])), &example) != nil {
			if schema == nil {
				request["body"] = manual
			}
			return
		}
		known := json.Unmarshal([]byte(str(baseline["body"])), &old) == nil
		merged := mergeJSON(example, saved, old, schema, known)
		if reflect.DeepEqual(saved, merged) {
			request["body"] = manual
		} else if !reflect.DeepEqual(example, merged) {
			encoded, _ := json.MarshalIndent(merged, "", "  ")
			request["body"] = string(encoded)
		}
	case "xml":
		parsed, err := parseXML(manual)
		if err != nil {
			return
		}
		if template, err := parseXML(str(request["body"])); err == nil {
			for root := range object(template) {
				if _, ok := object(parsed)[root]; !ok {
					return
				}
			}
		}
		request["body"] = manual
	case "text":
		request["body"] = manual
	}
}

func pairIndex(rows any, header bool) map[string]apiObject {
	result := map[string]apiObject{}
	for _, raw := range list(rows) {
		pair := object(raw)
		key := str(pair["key"])
		if header {
			key = strings.ToLower(key)
		}
		result[key] = pair
	}
	return result
}

func mergeRequest(request, existing, schema apiObject) {
	previous := object(existing["openApiBaseline"])
	baseline := apiObject{"body": request["body"], "bodyMode": request["bodyMode"]}
	for _, group := range []string{"pathParams", "params", "headers", "formParams"} {
		header := group == "headers"
		saved := pairIndex(existing[group], header)
		defaults := pairIndex(previous[group], header)
		rows := []any{}
		baseline[group] = request[group]
		for _, raw := range list(request[group]) {
			definition := object(raw)
			key := str(definition["key"])
			if header {
				key = strings.ToLower(key)
			}
			pair := apiObject{}
			for field, value := range definition {
				pair[field] = value
			}
			pair["id"] = uuid.NewString()
			old := saved[key]
			prior := defaults[key]
			if old != nil && (old["fieldType"] == "file") == (pair["fieldType"] == "file") {
				if id := str(old["id"]); id != "" {
					pair["id"] = id
				}
				if enabled, ok := old["enabled"].(bool); ok && pair["required"] != true {
					pair["enabled"] = enabled
				}
				manual, ok := old["value"].(string)
				if ok && manual != prior["value"] && compatiblePair(manual, pair) && !(header && key == "content-type") {
					pair["value"] = manual
				}
				if pair["fieldType"] == "file" && old["multiple"] == pair["multiple"] {
					pair["fileName"] = str(old["fileName"])
					pair["fileContentType"] = str(old["fileContentType"])
				}
			}
			rows = append(rows, pair)
		}
		request[group] = rows
	}
	request["openApiBaseline"] = baseline
	if existing == nil {
		return
	}
	if request["auth"] == existing["auth"] {
		switch request["auth"] {
		case "basic", "bearer":
			request["authValue"] = str(existing["authValue"])
			if request["auth"] == "basic" {
				request["authPassword"] = str(existing["authPassword"])
			}
		case "api-key":
			if existing["apiKeyLocation"] == request["apiKeyLocation"] && existing["apiKeyName"] == request["apiKeyName"] {
				request["apiKeyValue"] = str(existing["apiKeyValue"])
			}
		}
	}
	mergeBody(request, existing, previous, schema)
}

func requestChanged(request, existing apiObject) bool {
	for _, field := range []string{"name", "description", "method", "url", "folderId", "bodyMode", "body", "auth", "apiKeyName", "apiKeyLocation"} {
		if str(existing[field]) != str(request[field]) {
			return true
		}
	}
	for _, group := range []string{"pathParams", "params", "headers", "formParams"} {
		old, next := list(existing[group]), list(request[group])
		if len(old) != len(next) {
			return true
		}
		for index, row := range next {
			for _, field := range []string{"key", "value", "description", "enabled", "fieldType", "multiple", "required", "valueType", "enum"} {
				if !reflect.DeepEqual(object(row)[field], object(old[index])[field]) {
					return true
				}
			}
		}
	}
	return false
}
