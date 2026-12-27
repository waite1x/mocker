package desktop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type object = map[string]any

func pretty(v any) string { b, _ := json.MarshalIndent(v, "", "  "); return string(b) }

func normalize(raw string) (string, error) {
	u, e := url.Parse(strings.TrimSpace(raw))
	if e != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("%s", tr("请输入 HTTP(S) 服务地址，可包含子路径"))
	}
	return strings.TrimRight(u.String(), "/"), nil
}

var transport = &http.Client{Timeout: 90 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func call(ctx context.Context, server, method, path string, input any) (object, error) {
	var buf bytes.Buffer
	if input != nil {
		if err := json.NewEncoder(&buf).Encode(input); err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, server+"/api"+path, &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := transport.Do(req)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, fmt.Errorf("%s", tr("连接超时，请检查服务地址和网络后重试"))
		}
		if errors.Is(ctx.Err(), context.Canceled) {
			return nil, fmt.Errorf("%s", tr("操作已取消"))
		}
		return nil, fmt.Errorf("%s: %w", tr("无法连接到服务，请检查服务地址和网络"), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == 204 {
		return object{}, nil
	}
	var result object
	dec := json.NewDecoder(io.LimitReader(resp.Body, 128<<20))
	dec.UseNumber()
	err = dec.Decode(&result)
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("%s  %v", resp.Status, result["error"])
	}
	if err != nil || result == nil {
		return nil, fmt.Errorf(tr("%s 返回无效数据，请检查服务地址及子路径"), path)
	}
	return result, nil
}

func str(o object, k string) string {
	if o[k] == nil {
		return ""
	}
	return fmt.Sprint(o[k])
}

func list(v any) []object {
	var out []object
	items, _ := v.([]any)
	for _, i := range items {
		if o, ok := i.(object); ok {
			out = append(out, o)
		}
	}
	return out
}
