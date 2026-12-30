package desktop

import (
	"net/url"
	"regexp"
	"strings"
)

var placeholder = regexp.MustCompile(`\{\{[^{}]*\}\}|\{([^{}]+)\}`)

// Keep the host, environment variables and query outside path substitution.
func mapPathParams(address string, resolve func(string) string) string {
	end := strings.IndexAny(address, "?#")
	if end < 0 {
		end = len(address)
	}
	start := 0
	if i := strings.Index(address[:end], "://"); i >= 0 {
		start = i + 3
	} else if strings.HasPrefix(address, "//") {
		start = 2
	}
	if start > 0 {
		slash := strings.IndexByte(address[start:end], '/')
		if slash < 0 {
			return address
		}
		start += slash
	}
	return address[:start] + placeholder.ReplaceAllStringFunc(address[start:end], func(token string) string {
		if strings.HasPrefix(token, "{{") {
			return token
		}
		key := strings.TrimSpace(token[1 : len(token)-1])
		if key != "" {
			if value := resolve(key); value != "" {
				return strings.ReplaceAll(url.QueryEscape(value), "+", "%20")
			}
		}
		return token
	}) + address[end:]
}

func (d *requestDraft) syncPathParams() {
	byName := map[string]*requestPair{}
	for _, row := range d.PathParams.Peek() {
		byName[row.Key.Peek()] = row
	}
	var rows []*requestPair
	seen := map[string]bool{}
	mapPathParams(d.URL.Peek(), func(key string) string {
		if !seen[key] {
			seen[key] = true
			row := byName[key]
			if row == nil {
				row = newRequestPair()
				row.Key.Set(key)
			}
			rows = append(rows, row)
		}
		return ""
	})
	d.PathParams.Set(rows)
}
