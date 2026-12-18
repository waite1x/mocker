package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/goccy/go-yaml"
)

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type specSource struct {
	URL      string       `json:"url"`
	SyncedAt string       `json:"syncedAt"`
	Managed  []string     `json:"managedFolderIds"`
	Auth     *credentials `json:"basicAuth,omitempty"`
}

func loadSpec(ctx context.Context, source specSource, local string) (map[string]any, error) {
	base, err := url.Parse(source.URL)
	if err != nil {
		return nil, err
	}
	var root *os.Root
	if local != "" {
		root, err = os.OpenRoot(filepath.Dir(local))
		if err != nil {
			return nil, err
		}
		defer root.Close()
		base = &url.URL{Scheme: "file", Path: "/" + filepath.Base(local)}
	} else if (base.Scheme != "https" && base.Scheme != "http") || base.Host == "" || base.User != nil {
		return nil, errors.New(tr("请输入 HTTP 或 HTTPS 地址"))
	}
	client := http.Client{Timeout: 30 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New(tr("重定向过多"))
		}
		if req.URL.Host != base.Host || req.URL.Scheme != base.Scheme {
			req.Header.Del("Authorization")
		}
		return nil
	}}
	cache := map[string]map[string]any{}
	remaining := int64(64 << 20)
	load := func(target *url.URL) (map[string]any, error) {
		if doc, ok := cache[target.String()]; ok {
			return doc, nil
		}
		if len(cache) >= 64 {
			return nil, errors.New(tr("引用文件过多"))
		}
		var stream io.ReadCloser
		if root != nil && target.Scheme == "file" && target.Host == "" {
			file, err := root.Open(strings.TrimPrefix(target.Path, "/"))
			if err != nil {
				return nil, err
			}
			stream = file
		} else if root == nil && (target.Scheme == "http" || target.Scheme == "https") && target.User == nil {
			req, err := http.NewRequestWithContext(ctx, "GET", target.String(), nil)
			if err != nil {
				return nil, err
			}
			if source.Auth != nil && target.Scheme == base.Scheme && target.Host == base.Host {
				req.SetBasicAuth(source.Auth.Username, source.Auth.Password)
			}
			response, err := client.Do(req)
			if err != nil {
				return nil, err
			}
			if response.StatusCode/100 != 2 {
				response.Body.Close()
				return nil, errors.New(response.Status)
			}
			stream = response.Body
		} else {
			return nil, errors.New(tr("引用地址与文档来源不匹配"))
		}
		defer stream.Close()
		raw, err := io.ReadAll(io.LimitReader(stream, min(20<<20, remaining)+1))
		if err != nil {
			return nil, err
		}
		remaining -= int64(len(raw))
		if len(raw) > 20<<20 || remaining < 0 {
			return nil, errors.New(tr("文档超过大小限制"))
		}
		var doc map[string]any
		if !json.Valid(raw) {
			raw, err = yaml.YAMLToJSON(raw)
			if err != nil {
				return nil, err
			}
		}
		if err := json.Unmarshal(raw, &doc); err != nil {
			return nil, err
		}
		cache[target.String()] = doc
		return doc, nil
	}
	base.Fragment = ""
	doc, err := load(base)
	if err != nil {
		return nil, err
	}
	stack := map[string]bool{}
	budget := 500000
	var resolve func(any, *url.URL, int) (any, error)
	resolve = func(value any, owner *url.URL, depth int) (any, error) {
		budget--
		if depth > 100 || budget < 0 {
			return nil, errors.New(tr("文档引用过于复杂"))
		}
		switch node := value.(type) {
		case []any:
			result := make([]any, len(node))
			for index, item := range node {
				child, err := resolve(item, owner, depth+1)
				if err != nil {
					return nil, err
				}
				result[index] = child
			}
			return result, nil
		case map[string]any:
			result := map[string]any{}
			if ref, ok := node["$ref"].(string); ok {
				target, err := owner.Parse(ref)
				if err != nil {
					return nil, err
				}
				key := target.String()
				if stack[key] {
					return result, nil
				}
				stack[key] = true
				defer delete(stack, key)
				fragment := target.Fragment
				target.Fragment = ""
				external, err := load(target)
				if err != nil {
					return nil, err
				}
				var pointed any = external
				if fragment != "" {
					if !strings.HasPrefix(fragment, "/") {
						return nil, fmt.Errorf(tr("不支持的引用 %s"), ref)
					}
					for _, part := range strings.Split(fragment[1:], "/") {
						field := strings.NewReplacer("~1", "/", "~0", "~").Replace(part)
						switch current := pointed.(type) {
						case map[string]any:
							pointed = current[field]
						case []any:
							index, err := strconv.Atoi(field)
							if err != nil || index < 0 || index >= len(current) {
								return nil, fmt.Errorf(tr("无效引用 %s"), ref)
							}
							pointed = current[index]
						default:
							return nil, fmt.Errorf(tr("找不到引用 %s"), ref)
						}
					}
				}
				inherited, err := resolve(pointed, target, depth+1)
				if err != nil {
					return nil, err
				}
				result, ok = inherited.(map[string]any)
				if !ok {
					return nil, fmt.Errorf(tr("无效引用 %s"), ref)
				}
			}
			for field, item := range node {
				if field == "$ref" {
					continue
				}
				child, err := resolve(item, owner, depth+1)
				if err != nil {
					return nil, err
				}
				result[field] = child
			}
			return result, nil
		}
		return value, nil
	}
	resolved, err := resolve(doc, base, 0)
	if err != nil {
		return nil, err
	}
	return resolved.(map[string]any), nil
}
