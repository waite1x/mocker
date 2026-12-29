package desktop

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waite1x/mocker/internal/mockapi"
)

func (a *app) projectsView() {
	ui.Column().Style(content).Children(func() {
		ui.Text(a.tr("项目")).Style(s.FontSize(22), s.FontWeight(s.Bold))
		ui.Text(a.tr("管理当前服务中的 Mock 项目。")).Style(s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.TextInput(a.projectName).Placeholder(a.tr("项目名称")).Style(field)
			ui.PrimaryButton(func() string {
				if a.editingID.Get() != "" {
					return a.tr("保存项目")
				}
				return a.tr("新建项目")
			}).OnClick(a.saveProject)
		})
		ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.For(a.projects, func(p project) string { return p.ID }, func(p project) {
				ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(10), s.Padding(10, 12), s.Align(s.Center))).Children(func() {
					ui.Column().Style(s.Grow(1)).Children(func() {
						ui.Text(p.Name).Style(s.FontWeight(s.Medium))
						ui.Text(p.ID).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					})
					ui.Button(a.tr("打开")).OnClick(func() {
						a.selected.Set(p.ID)
						a.saveActiveProject(p.ID)
						a.page.Set("mocks")
					})
					ui.Button(a.tr("编辑")).OnClick(func() {
						a.editingID.Set(p.ID)
						a.projectName.Set(p.Name)
					})
					ui.Button(a.tr("复制 ID")).OnClick(func() {
						ui.Current().WriteClipboard(p.ID)
						a.message.Set(a.tr("项目 ID 已复制"))
					})
					ui.Button(a.tr("删除")).OnClick(func() { a.deleteProject(p) })
				})
				ui.Divider()
			})
		})
		a.statusLine()
	})
}

func (a *app) loadProjectsAtStart() {
	result, err := request(a.server, http.MethodGet, "/projects", nil)
	if err != nil {
		a.message.Set(err.Error())
		return
	}
	rows := make([]project, 0)
	for _, raw := range objects(result["data"]) {
		rows = append(rows, project{ID: text(raw, "id"), Name: text(raw, "name")})
	}
	a.projects.Set(rows)
	if settings, settingsErr := request(a.server, http.MethodGet, "/settings", nil); settingsErr == nil {
		if values, ok := settings["data"].(map[string]any); ok {
			a.applyServerSettings(values)
		}
	}
	if a.selected.Peek() == "" && len(rows) > 0 {
		a.selected.Set(rows[0].ID)
		a.saveActiveProject(rows[0].ID)
	}
	a.switchOpenTabs(a.server, a.selected.Peek())
}

func (a *app) refreshEndpoints() {
	projectID := a.selected.Get()
	if projectID == "" {
		a.syncEndpointTreeExpansion("", mockapi.ManagementTree{})
		a.endpoints.Set(nil)
		a.folders.Set(nil)
		return
	}
	base := "/projects/" + url.PathEscape(projectID)
	a.async(http.MethodGet, base+"/tree", nil, func(result map[string]any, err error) {
		if a.selected.Peek() != projectID {
			return
		}
		if err != nil {
			a.message.Set(err.Error())
			return
		}
		var tree mockapi.ManagementTree
		if raw, marshalErr := json.Marshal(result["data"]); marshalErr == nil {
			if unmarshalErr := json.Unmarshal(raw, &tree); unmarshalErr != nil {
				a.message.Set(unmarshalErr.Error())
				return
			}
		}
		a.syncEndpointTreeExpansion(projectID, tree)
		a.endpoints.Set(tree.Endpoints)
		a.folders.Set(tree.Folders)
	})
}

func (a *app) refreshProjects() {
	a.async(http.MethodGet, "/projects", nil, func(result map[string]any, err error) {
		if err != nil {
			a.message.Set(err.Error())
			return
		}
		rows := make([]project, 0)
		for _, raw := range objects(result["data"]) {
			rows = append(rows, project{ID: text(raw, "id"), Name: text(raw, "name")})
		}
		a.projects.Set(rows)
		if len(rows) == 0 {
			a.selected.Set("")
			a.switchOpenTabs(a.server, "")
		} else if !containsProject(rows, a.selected.Get()) {
			a.selected.Set(rows[0].ID)
			a.switchOpenTabs(a.server, rows[0].ID)
			a.saveActiveProject(rows[0].ID)
		}
		a.message.Set(a.tr(""))
		a.refreshProjectData()
		a.refreshEndpoints()
		a.refreshLogs()
	})
}

func containsProject(rows []project, id string) bool {
	for _, p := range rows {
		if p.ID == id {
			return true
		}
	}
	return false
}

func (a *app) saveProject() {
	name := strings.TrimSpace(a.projectName.Peek())
	if name == "" {
		a.message.Set(a.tr("请输入项目名称"))
		return
	}
	method, path, success := http.MethodPost, "/projects", "项目已创建"
	if id := a.editingID.Peek(); id != "" {
		method, path, success = http.MethodPut, "/projects/"+url.PathEscape(id), "项目已保存"
	}
	a.async(method, path, map[string]any{"name": name}, func(_ map[string]any, err error) {
		a.message.Set(errText(err, success))
		a.projectName.Set("")
		a.editingID.Set("")
		a.refreshProjects()
	})
}

func (a *app) deleteProject(p project) {
	a.deleteID.Set(p.ID)
	a.deleteName.Set(p.Name)
	a.deleteKind.Set("项目")
	a.deleteOpen.Set(true)
}

func (a *app) confirmDelete() {
	id := a.deleteID.Peek()
	kind := a.deleteKind.Peek()
	if kind == "响应" {
		endpointID := a.findVariantEndpoint(id)
		a.async(http.MethodDelete, a.base()+"/endpoints/"+url.PathEscape(endpointID)+"/variants/"+url.PathEscape(id), nil, func(_ map[string]any, err error) {
			a.message.Set(errText(err, a.tr("响应已删除")))
			if err == nil {
				a.selectionAfterTreeDelete("variant", id)
				if a.variantID.Peek() == id || a.variantID.Peek() == "" {
					a.variantID.Set("")
					a.variantDetails.Set(mockapi.Variant{})
				}
			}
			a.refreshEndpoints()
		})
		return
	}
	if kind == "集合目录" {
		a.collectionDeleteConfirmed()
		return
	}
	if kind == "访问日志" {
		a.clearHistory()
		return
	}
	if kind == "接口" || kind == "接口目录" {
		path := "/endpoints/"
		if kind == "接口目录" {
			path = "/folders/"
		}
		a.async(http.MethodDelete, a.base()+path+url.PathEscape(id), nil, func(_ map[string]any, err error) {
			a.message.Set(errText(err, a.tr("已删除")))
			if err == nil {
				selectionKind := "endpoint"
				if kind == "接口目录" {
					selectionKind = "folder"
				}
				a.selectionAfterTreeDelete(selectionKind, id)
			}
			a.refreshEndpoints()
		})
		return
	}
	if kind == "请求集合" || kind == "环境" {
		key := "collections"
		items := a.collections.Peek()
		if kind == "环境" {
			key = "environments"
			items = a.environments.Peek()
		}
		filtered := make([]namedItem, 0, len(items))
		for _, item := range items {
			if item.ID != id {
				filtered = append(filtered, item)
			}
		}
		if key == "environments" && len(filtered) == 0 {
			filtered = append(filtered, makeNamedItem("Development", "environments"))
		}
		a.persistNamedItems(key, filtered)
		return
	}
	a.async(http.MethodDelete, "/projects/"+url.PathEscape(id), nil, func(_ map[string]any, err error) {
		a.message.Set(errText(err, a.tr("项目已删除")))
		if a.editingID.Peek() == id {
			a.editingID.Set("")
			a.projectName.Set("")
		}
		a.refreshProjects()
	})
}
