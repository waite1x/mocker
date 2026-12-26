package desktop

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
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

// Use the in-process parser for dependency discovery so a configured remote
// server cannot choose which files or addresses the desktop reads.
func openAPIFiles(directory core.Directory) ([]string, error) {
	files := []string{}
	var walk func(string) error
	walk = func(folder string) error {
		entries, err := directory.ReadDir(folder)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			name := entry.Name()
			if folder != "." {
				name = path.Join(folder, name)
			}
			if entry.Type()&fs.ModeSymlink != 0 {
				continue
			}
			if entry.IsDir() {
				if err := walk(name); err != nil {
					return err
				}
				continue
			}
			switch strings.ToLower(filepath.Ext(name)) {
			case ".json", ".yaml", ".yml":
				files = append(files, name)
			}
		}
		return nil
	}
	if err := walk("."); err != nil {
		return nil, err
	}
	slices.Sort(files)
	return files, nil
}

func preferredOpenAPIFile(files []string) string {
	for _, name := range files {
		switch strings.ToLower(filepath.Base(name)) {
		case "openapi.json", "openapi.yaml", "openapi.yml", "swagger.json", "swagger.yaml", "swagger.yml", "api.json", "api.yaml", "api.yml":
			return name
		}
	}
	if len(files) > 0 {
		return files[0]
	}
	return ""
}

func loadSpec(ctx context.Context, localAPI string, source specSource, path, pasted string, directories ...core.Directory) (object, error) {
	if localAPI == "" {
		return nil, errors.New(tr("本机解析服务不可用"))
	}
	base, err := url.Parse(source.URL)
	if err != nil {
		return nil, err
	}
	var root *os.Root
	var openLocal func(string) (io.ReadCloser, error)
	if len(directories) > 0 && path != "" {
		directory := directories[0]
		openLocal = func(name string) (io.ReadCloser, error) { return directory.Open(name) }
		if directory.Path != "" {
			root, err = os.OpenRoot(directory.Path)
			if err != nil {
				return nil, err
			}
			openLocal = func(name string) (io.ReadCloser, error) { return root.Open(name) }
			defer root.Close()
		}
		base = &url.URL{Scheme: "https", Host: "openapi.local", Path: "/" + filepath.ToSlash(path)}
	} else if path != "" {
		root, err = os.OpenRoot(filepath.Dir(path))
		if err != nil {
			return nil, err
		}
		defer root.Close()
		openLocal = func(name string) (io.ReadCloser, error) { return root.Open(name) }
		base = &url.URL{Scheme: "https", Host: "openapi.local", Path: "/" + filepath.Base(path)}
	} else if pasted == "" && (base.Hostname() == "" || base.User != nil || (base.Scheme != "https" && base.Scheme != "http")) {
		return nil, errors.New(tr("请输入 HTTP(S) 文档地址或选择文件"))
	}
	base.Fragment = ""
	sameOrigin := func(u *url.URL) bool { return strings.EqualFold(u.Host, base.Host) && u.Scheme == base.Scheme }
	client := http.Client{Timeout: 30 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New(tr("重定向过多"))
		}
		if !sameOrigin(req.URL) {
			req.Header.Del("Authorization")
		}
		return nil
	}}
	remaining := int64(64 << 20)
	read := func(target *url.URL) (string, error) {
		if target.User != nil || target.Hostname() == "" || (target.Scheme != "http" && target.Scheme != "https") {
			return "", errors.New(tr("不支持的引用地址"))
		}
		var stream io.ReadCloser
		if openLocal != nil {
			if !sameOrigin(target) {
				return "", errors.New(tr("请选择文档目录内的引用文件"))
			}
			f, e := openLocal(strings.TrimPrefix(target.Path, "/"))
			if e != nil {
				return "", e
			}
			stream = f
		} else {
			req, e := http.NewRequestWithContext(ctx, "GET", target.String(), nil)
			if e != nil {
				return "", e
			}
			req.Header.Set("Accept", "application/json, application/yaml, text/yaml, text/plain")
			if source.Auth != nil && sameOrigin(target) {
				req.SetBasicAuth(source.Auth.Username, source.Auth.Password)
			}
			resp, e := client.Do(req)
			if e != nil {
				return "", e
			}
			if resp.StatusCode/100 != 2 {
				resp.Body.Close()
				return "", errors.New(resp.Status)
			}
			stream = resp.Body
		}
		defer stream.Close()
		b, e := io.ReadAll(io.LimitReader(stream, min(20<<20, remaining)+1))
		if e != nil {
			return "", e
		}
		remaining -= int64(len(b))
		if remaining < 0 || len(b) > 20<<20 {
			return "", errors.New(tr("文档超过大小限制"))
		}
		return string(b), nil
	}
	text := pasted
	if text == "" {
		text, err = read(base)
		if err != nil {
			return nil, err
		}
	}
	refs := map[string]string{}
	for {
		result, err := call(ctx, localAPI, "POST", "/http/openapi/parse", object{"sourceDocument": text, "documentBaseUrl": base.String(), "referenceDocuments": refs})
		if err != nil {
			return nil, err
		}
		if doc, ok := result["document"].(object); ok {
			return doc, nil
		}
		missing, _ := result["missingReferences"].([]any)
		if len(missing) == 0 || len(refs)+len(missing) > 64 {
			return nil, errors.New(tr("引用文档无效或超过 64 个"))
		}
		for _, item := range missing {
			key, ok := item.(string)
			if _, seen := refs[key]; !ok || seen {
				return nil, fmt.Errorf(tr("无法解析引用 %v"), item)
			}
			u, e := url.Parse(key)
			if e != nil {
				return nil, e
			}
			refs[key], err = read(u)
			if err != nil {
				return nil, err
			}
		}
	}
}
