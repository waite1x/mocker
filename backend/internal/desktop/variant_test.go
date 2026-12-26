package desktop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/waite1x/mocker/internal/mockapi"
)

func TestRuleEditor(t *testing.T) {
	w := &workspace{page: "endpoints", project: "project"}
	a := startDesktop(t, func(cx *core.Scope) node {
		w.cx = cx
		w.tick = core.NewSignal(cx, 0)
		w.message = core.NewSignal(cx, "")
		w.editVariant("/projects/project/endpoints/one/variants", object{"name": "Demo"})
		return w.shell(cx)
	})
	a.Find("text:响应目录")
	a.Find("id:response-body-editor")
	a.Press("role:button 表格")
	a.Find("id:response-body-table")
	a.Press("role:button 代码")
	a.Find("id:response-body-editor")
	a.Press("role:tab 请求体")
	a.Press("role:button 添加条件")
	a.Find("id:condition-table")
	a.Type("id:condition-key-0", "$.user.id")
	a.Type("id:condition-value-0", "42")
	a.Press("role:tab 响应头")
	a.Press("role:button 添加响应头")
	a.Find("id:variant-headers")
	a.Find("text:响应头名称")
	a.Press("role:tab 请求体")
	a.Find("text:$.user.id")
}

func TestResponseFile(t *testing.T) {
	f, err := newVariantForm(object{"name": "Download", "responseType": "file"})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "file.bin")
	if err = os.WriteFile(path, []byte{0, 1, 2}, 0600); err != nil {
		t.Fatal(err)
	}
	file := core.File{Path: path, Name: "file.bin"}
	if err = f.file(file); err != nil {
		t.Fatal(err)
	}
	v, err := f.input()
	if err != nil {
		t.Fatal(err)
	}
	var doc object
	if json.Unmarshal([]byte(v.ResponseBody), &doc) != nil || doc["name"] != "file.bin" || doc["data"] != "AAEC" || doc["mimeType"] != "application/octet-stream" {
		t.Fatal(doc)
	}
	file.Size = (5 << 20) + 1
	if f.file(file) == nil {
		t.Fatal("oversize file accepted")
	}
}

func TestRuleValidation(t *testing.T) {
	f, _ := newVariantForm(object{"name": "Example"})
	f.rows = []headerRow{{"X-One", "a"}, {"x-one", "b"}}
	if _, err := f.input(); err == nil {
		t.Fatal("duplicate header accepted")
	}
	f.rows = nil
	f.Query = []mockapi.MatchCondition{{Key: "token", Operator: "exists", Value: "stale"}}
	v, err := f.input()
	if err != nil || v.Query[0].Value != "" {
		t.Fatal(err, v.Query)
	}
	if f.Query[0].Value != "stale" {
		t.Fatal("preparing a submission mutated the editor")
	}
	f.Query[0].Operator = "regex"
	f.Query[0].Value = "["
	if _, err := f.input(); err == nil {
		t.Fatal("invalid regex accepted")
	}
}
