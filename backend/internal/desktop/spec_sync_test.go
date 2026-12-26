package desktop

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/waite1x/mocker/internal/application"
)

const specYAML = `openapi: 3.0.3
info: {title: Example, version: '1'}
servers:
  - url: https://api.example.org
paths:
  /orders:
    get:
      summary: Orders
      parameters:
        - $ref: ./params.yaml#/page
      responses:
        '200': {description: success}
`

func TestSpecSync(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATABASE_PATH", filepath.Join(dir, "test.sqlite"))
	t.Setenv("REQMOCKER_HOST", "127.0.0.1")
	t.Setenv("PORT", "0")
	t.Setenv("WEB_SUB_PATH", "/sub")
	app, err := application.Start(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	local := "http://127.0.0.1:" + app.Config.Port + "/sub"
	path := filepath.Join(dir, "openapi.yaml")
	const params = "page: {name: page, in: query, schema: {type: integer}}"
	if err = os.WriteFile(path, []byte(specYAML), 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "params.yaml"), []byte(params), 0600); err != nil {
		t.Fatal(err)
	}
	doc, err := loadSpec(t.Context(), local, specSource{}, path, "")
	if err != nil {
		t.Fatal(err)
	}
	g := object{"id": "g", "name": "Group", "settings": object{"custom": "unchanged"}}
	var src specSource
	for i := 0; i < 2; i++ {
		input := specSnapshot(g, "", src, doc)
		input["preview"] = true
		preview, e := call(t.Context(), local, "POST", "/http/openapi/import", input)
		if e != nil {
			t.Fatal(e)
		}
		if str(preview, "total") != "1" {
			t.Fatal(preview)
		}
		delete(input, "preview")
		result, e := call(t.Context(), local, "POST", "/http/openapi/import", input)
		if e != nil {
			t.Fatal(e)
		}
		g = mergeSpec(g, "", src, result)
		requests := list(g["requests"])
		if len(requests) != 1 || g["settings"] == nil || len(list(requests[0]["params"])) != 1 {
			t.Fatal(g)
		}
		if i == 1 && str(result, "added") != "0" {
			t.Fatal(result)
		}
		json.Unmarshal([]byte(pretty(g["openApiSource"])), &src)
	}
	ref := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("credentials leaked across origins")
		}
		w.Write([]byte(params))
	}))
	defer ref.Close()
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, ok := r.BasicAuth(); !ok || u != "user" || p != "pass" {
			t.Error("missing source authentication")
		}
		w.Write([]byte(strings.ReplaceAll(specYAML, "./params.yaml", ref.URL+"/params.yaml")))
	}))
	defer remote.Close()
	if _, err = loadSpec(t.Context(), local, specSource{URL: remote.URL + "/openapi.yaml", Auth: &credentials{"user", "pass"}}, "", ""); err != nil {
		t.Fatal(err)
	}
}

func TestSpecScopeAndSecrets(t *testing.T) {
	g := object{"folders": []any{object{"id": "child", "parentId": "main"}, object{"id": "external", "parentId": "main", "openApiSource": object{}}}, "requests": []any{
		object{"id": "r", "folderId": "child", "auth": "basic", "authPassword": "secret", "authValue": "user"},
		object{"id": "e", "folderId": "external", "auth": "bearer", "authValue": "secret"},
	}}
	snapshot := specSnapshot(g, "main", specSource{}, object{})
	if strings.Contains(pretty(snapshot), "secret") || len(snapshot["requests"].([]object)) != 1 {
		t.Fatal(snapshot)
	}
	next := mergeSpec(g, "main", specSource{}, object{"requests": []any{object{"id": "r", "auth": "basic"}}})
	if str(list(next["requests"])[0], "authPassword") != "secret" || len(list(next["requests"])) != 2 {
		t.Fatal(next)
	}
}

func TestSpecNativeApply(t *testing.T) {
	t.Setenv("DATABASE_PATH", filepath.Join(t.TempDir(), "api.sqlite"))
	t.Setenv("REQMOCKER_HOST", "127.0.0.1")
	t.Setenv("PORT", "0")
	t.Setenv("WEB_SUB_PATH", "/sub")
	app, err := application.Start(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	local := "http://127.0.0.1:" + app.Config.Port + "/sub"
	project, err := call(t.Context(), local, "POST", "/projects", object{"name": "Native"})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/params.yaml" {
			rw.Write([]byte("page: {name: page, in: query, schema: {type: integer}}"))
			return
		}
		rw.Write([]byte(specYAML))
	}))
	defer server.Close()
	w := workspace{server: local, local: local, page: "http-data", project: str(project["data"].(object), "id"), data: object{"data": object{}}}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		return w.shell(cx)
	}, nsgotest.Size(1280, 960))
	a.Press("id:collection-menu")
	a.Find("text:导入集合")
	a.Find("text:新建集合")
	a.Press("text:导入 OpenAPI")
	a.Type("text:https://example.com/openapi.yaml", server.URL+"/spec.yaml")
	a.Press("role:button 预览变更")
	a.WaitUntil(3*time.Second, func() bool { return w.message.GetUntracked() != "正在连接…" })
	if msg := w.message.GetUntracked(); msg != "" {
		t.Fatal(msg)
	}
	if w.read("collections") != "[]" {
		t.Fatal("preview wrote data")
	}
	a.Press("role:button 应用同步")
	a.WaitUntil(4*time.Second, func() bool { return w.message.GetUntracked() != "正在连接…" })
	if msg := w.message.GetUntracked(); msg != "" {
		t.Fatal(msg)
	}
	saved, e := call(t.Context(), local, "GET", w.base()+"/http-data", nil)
	if e != nil {
		t.Fatal(e)
	}
	state := workspace{data: saved}
	groups, e := decodeLibrary(state.read("collections"))
	if e != nil || len(groups) != 1 || len(list(groups[0]["requests"])) != 1 {
		t.Fatal(groups, e)
	}
	envs, active, e := state.environments()
	if e != nil || len(envs) != 1 || envs[0].ID != active || len(envs[0].Variables) != 1 || envs[0].Variables[0].Value != "https://api.example.org" {
		t.Fatal(envs, active, e)
	}
}
