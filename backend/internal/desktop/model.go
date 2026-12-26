package desktop

import (
	"encoding/base64"
	"fmt"
	"maps"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/waite1x/mocker/internal/mockapi"
)

type pair struct {
	Enum            []any  `json:"enum,omitempty"`
	ID              string `json:"id"`
	Key             string `json:"key"`
	Value           string `json:"value"`
	Description     string `json:"description"`
	Enabled         bool   `json:"enabled"`
	FieldType       string `json:"fieldType,omitempty"`
	ValueType       string `json:"valueType,omitempty"`
	FileName        string `json:"fileName,omitempty"`
	FileContentType string `json:"fileContentType,omitempty"`
	Multiple        bool   `json:"multiple,omitempty"`
	Required        bool   `json:"required,omitempty"`
}

type environment struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Variables    []pair `json:"variables"`
	SendLocation string `json:"sendLocation"`
}

type draft struct {
	defaults       *collectionSettings
	Name           string `json:"name"`
	Method         string `json:"method"`
	URL            string `json:"url"`
	Description    string `json:"description"`
	PathParams     []pair `json:"pathParams"`
	Params         []pair `json:"params"`
	Headers        []pair `json:"headers"`
	Auth           string `json:"auth"`
	AuthValue      string `json:"authValue"`
	AuthPassword   string `json:"authPassword"`
	APIKeyName     string `json:"apiKeyName"`
	APIKeyValue    string `json:"apiKeyValue"`
	APIKeyLocation string `json:"apiKeyLocation"`
	BodyMode       string `json:"bodyMode"`
	Body           string `json:"body"`
	BodyFileName   string `json:"bodyFileName"`
	FormParams     []pair `json:"formParams"`
}

type requestTab struct {
	ID              string                `json:"id"`
	Request         draft                 `json:"request"`
	Response        *mockapi.HTTPResponse `json:"response"`
	SavedRef        map[string]string     `json:"savedRef,omitempty"`
	SourceHistoryID string                `json:"sourceHistoryId,omitempty"`
}

func newTab() requestTab {
	return requestTab{ID: uuid.NewString(), Request: draft{Name: tr("新请求"), Method: "GET", Auth: "inherit", APIKeyLocation: "header", BodyMode: "none", PathParams: []pair{}, Params: []pair{}, Headers: []pair{}, FormParams: []pair{}}}
}

type historyEntry struct {
	ID        string               `json:"id"`
	Request   draft                `json:"request"`
	Execution *requestExecution    `json:"execution,omitempty"`
	Response  mockapi.HTTPResponse `json:"response"`
	CreatedAt string               `json:"createdAt"`
}

type requestExecution struct {
	mockapi.HTTPRequest
	SendLocation string `json:"sendLocation"`
}

func splitQuery(address string, existing []pair) (string, []pair, error) {
	before, fragment, hasFragment := strings.Cut(address, "#")
	base, raw, found := strings.Cut(before, "?")
	if !found {
		return address, existing, nil
	}
	if hasFragment {
		base += "#" + fragment
	}
	type parameter struct{ key, value string }
	matches := map[parameter][]pair{}
	for _, p := range existing {
		k := parameter{p.Key, p.Value}
		matches[k] = append(matches[k], p)
	}
	var result []pair
	seen := map[parameter]bool{}
	for field := range strings.SplitSeq(raw, "&") {
		if field == "" {
			continue
		}
		name, value, _ := strings.Cut(field, "=")
		key, decoded := formUnescape(name), formUnescape(value)
		k := parameter{key, decoded}
		seen[k] = true
		if items := matches[k]; len(items) > 0 {
			result = append(result, items[0])
			matches[k] = items[1:]
		} else {
			result = append(result, pair{ID: uuid.NewString(), Enabled: true, Key: key, Value: decoded})
		}
	}
	for _, p := range existing {
		if !seen[parameter{p.Key, p.Value}] {
			result = append(result, p)
		}
	}
	return base, result, nil
}

// formUnescape matches URLSearchParams' forgiving application/x-www-form-urlencoded
// decoder: malformed percent escapes remain literal and invalid UTF-8 is replaced.
func formUnescape(value string) string {
	decodeHex := func(b byte) (byte, bool) {
		switch {
		case b >= '0' && b <= '9':
			return b - '0', true
		case b >= 'a' && b <= 'f':
			return b - 'a' + 10, true
		case b >= 'A' && b <= 'F':
			return b - 'A' + 10, true
		default:
			return 0, false
		}
	}
	decoded := make([]byte, 0, len(value))
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '+':
			decoded = append(decoded, ' ')
		case '%':
			if i+2 < len(value) {
				hi, highOK := decodeHex(value[i+1])
				lo, lowOK := decodeHex(value[i+2])
				if highOK && lowOK {
					decoded = append(decoded, hi<<4|lo)
					i += 2
					continue
				}
			}
			decoded = append(decoded, '%')
		default:
			decoded = append(decoded, value[i])
		}
	}
	return strings.ToValidUTF8(string(decoded), "\uFFFD")
}

var variable = regexp.MustCompile(`\{\{\s*([^{}]+?)\s*\}\}`)

func applyPathParameters(target *url.URL, parameters []pair, expand func(string) string) {
	if target == nil || len(parameters) == 0 {
		return
	}
	path := target.Path
	escaped := target.EscapedPath()
	for _, parameter := range parameters {
		if !parameter.Enabled || parameter.Key == "" {
			continue
		}
		value := expand(parameter.Value)
		if value == "" {
			continue
		}
		token := "{" + parameter.Key + "}"
		path = strings.ReplaceAll(path, token, value)
		escaped = strings.ReplaceAll(escaped, url.PathEscape(token), encodeURIComponent(value))
	}
	target.Path = path
	target.RawPath = escaped
}

// encodeURIComponent matches the browser URL path-parameter encoder.
func encodeURIComponent(value string) string {
	escaped := strings.ReplaceAll(url.QueryEscape(value), "+", "%20")
	return strings.NewReplacer("%21", "!", "%27", "'", "%28", "(", "%29", ")", "%2A", "*").Replace(escaped)
}

func (data draft) curl(env environment, files map[string][]string) (string, error) {
	input, err := data.prepare(env, files)
	if err != nil {
		return "", err
	}
	quote := func(value string) string { return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'" }
	args := []string{"curl", "--request", quote(input.Method), "--url", quote(input.URL)}
	for _, key := range slices.Sorted(maps.Keys(input.Headers)) {
		args = append(args, "--header", quote(key+": "+input.Headers[key]))
	}
	switch input.BodyMode {
	case "binary":
		if input.Headers["Content-Type"] == "" {
			args = append(args, "--header", quote("Content-Type: "+input.BodyContentType))
		}
		args = append(args, "--data-binary", quote("@"+files[""][0]))
	case "form-data":
		var paths []string
		for _, field := range data.FormParams {
			if field.Enabled && field.Key != "" && field.FieldType == "file" {
				paths = append(paths, files[field.ID]...)
			}
		}
		for _, field := range input.FormData {
			if field.IsFile {
				if strings.ContainsAny(field.Key, "=\r\n") {
					return "", fmt.Errorf("%s", tr("无效文件字段名称"))
				}
				path := strings.NewReplacer("\\", "\\\\", "\"", "\\\"").Replace(paths[0])
				paths = paths[1:]
				args = append(args, "--form", quote(field.Key+"=@\""+path+"\""))
			} else {
				args = append(args, "--form-string", quote(field.Key+"="+field.Value))
			}
		}
	default:
		if input.Body != "" {
			args = append(args, "--data-raw", quote(input.Body))
		}
	}
	return strings.Join(args, " "), nil
}

var integerPattern = regexp.MustCompile(`^[+-]?[0-9]+$`)
var numberPattern = regexp.MustCompile(`^[+-]?(?:[0-9]+\.?[0-9]*|\.[0-9]+)(?:[eE][+-]?[0-9]+)?$`)

type queryValue struct{ key, value string }

func setQueryValue(raw string, additions []queryValue, key, value string) string {
	parts := []string{}
	if raw != "" {
		for _, part := range strings.Split(raw, "&") {
			if part != "" {
				parts = append(parts, part)
			}
		}
	}
	for _, item := range additions {
		parts = append(parts, formEscape(item.key)+"="+formEscape(item.value))
	}
	replacement := formEscape(key) + "=" + formEscape(value)
	result := make([]string, 0, len(parts)+1)
	replaced := false
	for _, part := range parts {
		name, _, _ := strings.Cut(part, "=")
		if formUnescape(name) == key {
			if !replaced {
				result = append(result, replacement)
				replaced = true
			}
			continue
		}
		result = append(result, part)
	}
	if !replaced {
		result = append(result, replacement)
	}
	return strings.Join(result, "&")
}

func hasQueryKey(raw, key string) bool {
	for _, part := range strings.Split(raw, "&") {
		if part == "" {
			continue
		}
		name, _, _ := strings.Cut(part, "=")
		if formUnescape(name) == key {
			return true
		}
	}
	return false
}

// formEscape matches URLSearchParams' application/x-www-form-urlencoded
// serializer, including its treatment of '*' and '~'.
func formEscape(value string) string {
	escaped := strings.ReplaceAll(url.QueryEscape(value), "%2A", "*")
	return strings.ReplaceAll(escaped, "~", "%7E")
}

func (p pair) validValue(expanded string) bool {
	if p.FieldType == "file" || (!p.Required && p.Value == "") {
		return true
	}
	value := strings.TrimSpace(expanded)
	switch p.ValueType {
	case "boolean":
		return value == "true" || value == "false"
	case "integer":
		return integerPattern.MatchString(value)
	case "number":
		_, err := strconv.ParseFloat(value, 64)
		return err == nil && numberPattern.MatchString(value)
	}
	return true
}

func (data draft) prepare(env environment, files map[string][]string) (mockapi.HTTPRequest, error) {
	vars := map[string]string{}
	for _, item := range env.Variables {
		if item.Enabled && item.Key != "" {
			vars[item.Key] = item.Value
		}
	}
	expand := func(value string) string {
		return variable.ReplaceAllStringFunc(value, func(match string) string {
			if replacement, ok := vars[strings.TrimSpace(match[2:len(match)-2])]; ok {
				return replacement
			}
			return match
		})
	}
	input := mockapi.HTTPRequest{Method: strings.ToUpper(data.Method), BodyMode: data.BodyMode, Headers: map[string]string{}}
	address, params, err := splitQuery(expand(strings.TrimSpace(data.URL)), data.Params)
	if err != nil {
		return input, err
	}
	target, err := url.Parse(address)
	if err != nil {
		return input, err
	}
	applyPathParameters(target, data.PathParams, expand)
	var query []queryValue
	addQuery := func(key, value string) {
		query = append(query, queryValue{key: expand(key), value: expand(value)})
	}

	headers := http.Header{}
	applyHeaders := func(items []pair) {
		for _, h := range items {
			if h.Enabled && h.Key != "" {
				headers.Set(expand(h.Key), expand(h.Value))
			}
		}
	}
	applyAuth := func(auth draft, inherited bool) {
		switch auth.Auth {
		case "basic":
			headers.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(expand(auth.AuthValue)+":"+expand(auth.AuthPassword))))
		case "bearer":
			headers.Set("Authorization", "Bearer "+expand(auth.AuthValue))
		case "api-key":
			if auth.APIKeyName == "" {
				return
			}
			if auth.APIKeyLocation == "query" {
				key := expand(auth.APIKeyName)
				if inherited && (hasQueryKey(target.RawQuery, key) || slices.ContainsFunc(params, func(p pair) bool { return p.Enabled && expand(p.Key) == key })) {
					return
				}
				if inherited {
					addQuery(auth.APIKeyName, auth.APIKeyValue)
				} else {
					target.RawQuery = setQueryValue(target.RawQuery, query, key, expand(auth.APIKeyValue))
					query = nil
				}
			} else {
				headers.Set(expand(auth.APIKeyName), expand(auth.APIKeyValue))
			}
		}
	}
	if data.defaults != nil {
		applyHeaders(data.defaults.Headers)
		if data.Auth == "inherit" {
			applyAuth(data.defaults.Auth.request(), true)
		}
	}
	for _, p := range params {
		if p.Enabled && p.Key != "" {
			addQuery(p.Key, p.Value)
		}
	}
	applyHeaders(data.Headers)
	if data.Auth != "inherit" {
		applyAuth(data, false)
	}
	if len(query) > 0 {
		if target.RawQuery != "" {
			target.RawQuery += "&"
		}
		values := make([]string, len(query))
		for i, item := range query {
			values[i] = formEscape(item.key) + "=" + formEscape(item.value)
		}
		target.RawQuery += strings.Join(values, "&")
	}
	input.URL = target.String()
	remaining := int64(10 << 20)
	load := func(path string) (string, string, error) {
		info, err := os.Stat(path)
		if err != nil {
			return "", "", err
		}
		if !info.Mode().IsRegular() || info.Size() > remaining {
			return "", "", fmt.Errorf("%s", tr("请选择总大小不超过 10 MB 的普通文件"))
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return "", "", err
		}
		remaining -= int64(len(raw))
		kind := mime.TypeByExtension(filepath.Ext(path))
		if kind == "" {
			kind = http.DetectContentType(raw)
		}
		return base64.StdEncoding.EncodeToString(raw), kind, nil
	}
	switch data.BodyMode {
	case "binary":
		if len(files[""]) == 0 {
			return input, fmt.Errorf("%s", tr("请选择文件"))
		}
		input.BodyBase64, input.BodyContentType, err = load(files[""][0])
		if err != nil {
			return input, err
		}
	case "form-urlencoded", "form-data":
		var form []string
		for _, field := range data.FormParams {
			if !field.Enabled || field.Key == "" || (data.BodyMode == "form-urlencoded" && field.FieldType == "file") {
				continue
			}
			key, value := expand(field.Key), expand(field.Value)
			if !field.validValue(value) {
				return input, fmt.Errorf(tr("字段 %s 的值不符合类型 %s"), key, field.ValueType)
			}
			if data.BodyMode == "form-urlencoded" {
				form = append(form, formEscape(key)+"="+formEscape(value))
				continue
			}
			if field.FieldType != "file" {
				input.FormData = append(input.FormData, mockapi.FormField{Key: key, Value: value})
				continue
			}
			if len(files[field.ID]) == 0 {
				if !field.Required {
					continue
				}
				return input, fmt.Errorf(tr("请为 %s 选择文件"), key)
			}
			for _, path := range files[field.ID] {
				encoded, kind, err := load(path)
				if err != nil {
					return input, err
				}
				input.FormData = append(input.FormData, mockapi.FormField{Key: key, IsFile: true, FileBase64: encoded, FileContentType: kind, FileName: filepath.Base(path)})
			}
		}
		input.Body = strings.Join(form, "&")
	case "text", "json", "xml":
		input.Body = expand(data.Body)
	}
	types := map[string]string{"xml": "application/xml; charset=utf-8", "form-urlencoded": "application/x-www-form-urlencoded"}
	if data.BodyMode == "json" && data.Body != "" {
		types["json"] = "application/json"
	}
	if data.BodyMode == "text" && env.SendLocation == "browser" {
		types["text"] = "text/plain;charset=UTF-8"
	}
	if kind := types[data.BodyMode]; kind != "" && headers.Get("Content-Type") == "" {
		headers.Set("Content-Type", kind)
	}
	for key := range headers {
		input.Headers[key] = headers.Get(key)
	}
	return input, nil
}
