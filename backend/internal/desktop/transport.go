package desktop

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

func (a *app) async(method, path string, input any, done func(map[string]any, error)) {
	server, project := a.server, a.selected.Peek()
	a.asyncAt(server, method, path, input, func(result map[string]any, err error) {
		if a.server == server && (!strings.HasPrefix(path, "/projects/") || project == a.selected.Peek()) {
			done(result, err)
		}
	})
}

func (a *app) asyncAt(server, method, path string, input any, done func(map[string]any, error)) {
	ctx := ui.Current()
	go func() {
		result, err := requestContext(context.Background(), server, method, path, input)
		ctx.Post(func() { done(result, err) })
	}()
}

func request(server, method, path string, input any) (map[string]any, error) {
	return requestContext(context.Background(), server, method, path, input)
}

func requestContext(ctx context.Context, server, method, path string, input any) (map[string]any, error) {
	var body io.Reader
	if input != nil {
		encoded, err := json.Marshal(input)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(server, "/")+"/api"+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 90 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNoContent {
		return map[string]any{}, nil
	}
	var result map[string]any
	if err := json.NewDecoder(io.LimitReader(resp.Body, 128<<20)).Decode(&result); err != nil {
		return nil, err
	}
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("%s: %v", resp.Status, result["error"])
	}
	return result, nil
}

func normalize(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("请输入 HTTP(S) 服务地址，可包含子路径")
	}
	if strings.HasSuffix(u.EscapedPath(), "/api") {
		u.Path = strings.TrimSuffix(u.Path, "/api")
		u.RawPath = ""
	}
	return strings.TrimRight(u.String(), "/"), nil
}

func objects(value any) []map[string]any {
	var out []map[string]any
	switch items := value.(type) {
	case []any:
		out = make([]map[string]any, 0, len(items))
		for _, item := range items {
			if object, ok := item.(map[string]any); ok {
				out = append(out, object)
			}
		}
	case []map[string]any:
		out = append(out, items...)
	}
	return out
}

func text(object map[string]any, key string) string {
	if object == nil || object[key] == nil {
		return ""
	}
	return fmt.Sprint(object[key])
}

func textObject(object map[string]any, parent, key string) string {
	child, _ := object[parent].(map[string]any)
	return text(child, key)
}

func intValue(value any) int {
	if n, ok := value.(float64); ok {
		return int(n)
	}
	if n, ok := value.(int64); ok {
		return int(n)
	}
	if n, ok := value.(int); ok {
		return n
	}
	return 0
}

func int64Value(value any) int64 {
	switch n := value.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	case float64:
		return int64(n)
	case json.Number:
		parsed, _ := n.Int64()
		return parsed
	default:
		return int64(intValue(value))
	}
}

func errText(err error, success string) string {
	if err != nil {
		return err.Error()
	}
	return success
}
