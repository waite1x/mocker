package desktop

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (a *app) importMockEndpoints() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: mygo.FocusedWindow(), Title: "导入 Mock 接口",
		Filters: []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}},
	})
	if err != nil {
		a.message.Set(err.Error())
		return
	}
	if len(paths) == 0 {
		return
	}
	path := paths[0]
	ctx := ui.Current()
	go func() {
		raw, err := os.ReadFile(path)
		ctx.Post(func() {
			if err != nil {
				a.message.Set(err.Error())
				return
			}
			if len(raw) > 25<<20 || !json.Valid(raw) {
				a.message.Set(a.tr("请选择有效 JSON 文件（最大 25 MB）"))
				return
			}
			folderID := a.endpointFolder.Peek()
			if folderID == "" {
				folderID = "root"
			}
			endpoint := "/endpoints/import?folderId=" + url.QueryEscape(folderID)
			a.async(http.MethodPost, a.base()+endpoint, json.RawMessage(raw), func(_ map[string]any, err error) {
				a.message.Set(errText(err, a.tr("接口已导入")))
				if err == nil {
					a.refreshEndpoints()
				}
			})
		})
	}()
}

func (a *app) importSelectedMockEndpoints() {
	a.endpointFolder.Set(a.selectedAPIFolder())
	a.importMockEndpoints()
}

func (a *app) exportMockEndpoints() {
	a.async(http.MethodGet, a.base()+"/endpoints/export", nil, func(data map[string]any, err error) {
		if err != nil {
			a.message.Set(err.Error())
			return
		}
		raw, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			a.message.Set(err.Error())
			return
		}
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent: mygo.FocusedWindow(), Title: "导出 Mock 接口", DefaultPath: "mock-api-endpoints.json",
			Filters: []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}},
		})
		if err != nil {
			a.message.Set(err.Error())
			return
		}
		if path == "" {
			return
		}
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			a.message.Set(err.Error())
			return
		}
		a.message.Set(a.tr("接口已导出到 ") + filepath.Base(path))
	})
}
