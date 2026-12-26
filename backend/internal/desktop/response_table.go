package desktop

import (
	"encoding/json"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
)

func tableText(value string) node {
	return core.Text{Content: value, Selectable: core.SelectableOn}
}

func responseHeadersTable(headers map[string]string) node {
	var entries []headerRow
	for _, key := range slices.Sorted(maps.Keys(headers)) {
		entries = append(entries, headerRow{key, headers[key]})
	}
	return headerTable("response-headers-table", "响应头", entries)
}

func headerTable(id, title string, entries []headerRow) node {
	var rows [][]node
	for _, h := range entries {
		rows = append(rows, []node{tableText(h.key), tableText(h.value)})
	}
	return dataTable(id, title, []tableColumn{{"名称", 0}, {"值", 0}}, rows)
}

type bodyField struct{ path, kind, value string }

// Walk tokens in source order so duplicate keys and numeric literals survive.
// Large documents stay in the scrollable code viewer instead of mounting thousands of cells.
func bodyFields(body string) []bodyField {
	if len(body) > 512<<10 {
		return nil
	}
	dec := json.NewDecoder(strings.NewReader(body))
	dec.UseNumber()
	var fields []bodyField
	var visit func(string, int) bool
	visit = func(path string, depth int) bool {
		if depth > 64 || len(fields) >= 500 || len(path) > 4096 {
			return false
		}
		token, err := dec.Token()
		if err != nil {
			return false
		}
		kind, value := "null", "null"
		switch v := token.(type) {
		case json.Delim:
			if v != '{' && v != '[' {
				return false
			}
			empty := !dec.More()
			for i := 0; dec.More(); i++ {
				var child string
				if v == '{' {
					key, err := dec.Token()
					name, ok := key.(string)
					if err != nil || !ok {
						return false
					}
					child = path + "." + name
					if name == "" || strings.ContainsAny(name, ".[] \"\\") {
						child = path + "[" + strconv.Quote(name) + "]"
					}
				} else {
					child = path + "[" + strconv.Itoa(i) + "]"
				}
				if !visit(child, depth+1) {
					return false
				}
			}
			if _, err := dec.Token(); err != nil {
				return false
			}
			if !empty {
				return true
			}
			kind, value = "array", "[]"
			if v == '{' {
				kind, value = "object", "{}"
			}
		case string:
			kind, value = "string", v
			if value == "" {
				value = `""`
			}
		case json.Number:
			kind, value = "number", v.String()
		case bool:
			kind, value = "boolean", strconv.FormatBool(v)
		}
		fields = append(fields, bodyField{path, kind, value})
		return true
	}
	if !visit("$", 0) {
		return nil
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil
	}
	return fields
}

func responseBodyTable(fields []bodyField) node {
	return bodyTable("response-body-table", "响应正文", fields)
}

func bodyTable(id, title string, fields []bodyField) node {
	rows := make([][]node, 0, len(fields))
	for _, field := range fields {
		rows = append(rows, []node{tableText(field.path), tableText(field.kind), tableText(field.value)})
	}
	return dataTable(id, title, []tableColumn{{"路径", 0}, {"类型", 68}, {"值", 0}}, rows)
}
