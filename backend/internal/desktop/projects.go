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
		edit := func(p project) {
			a.editingID.Set(p.ID)
			a.projectName.Set(p.Name)
			title := a.tr("新建项目")
			if p.ID != "" {
				title = a.tr("编辑项目")
			}
			a.prompt(title, a.tr("保存"), a.projectName, a.saveProject)
		}
		heading(a.tr("项目"), func() { ui.PrimaryButton("+ " + a.tr("新建项目")).OnClick(func() { edit(project{}) }) })
		ui.Table(a.projects, func(p project) string { return p.ID }, []ui.TableColumn{{Title: a.tr("名称")}, {Title: a.tr("项目 ID")}, {Width: 160}}, func(p project, col int) {
			switch col {
			case 0:
				ui.Row().Style(actionRow).Children(func() {
					ui.Text(p.Name).Style(itemName).TooltipTruncated()
					ui.Show(func() bool { return p.ID == a.selected.Get() }, func() { ui.Badge(a.tr("当前")) })
				})
			case 1:
				ui.Text(p.ID).Style(s.Font("monospace"), s.SingleLine(true)).Tooltip(a.tr("复制 ID")).OnClick(func() { ui.Current().WriteClipboard(p.ID); a.message.Set(a.tr("项目 ID 已复制")) })
			case 2:
				ui.Row().Style(actionRow, s.Justify(s.End)).Children(func() {
					ui.Button(a.tr("编辑")).Style(flatButton).OnClick(func() { edit(p) })
					ui.Button(a.tr("删除")).Style(flatButton, s.TextColor(s.Palette.Danger)).OnClick(func() { a.deleteProject(p) })
				})
			}
		}).Style(field, s.Grow(1), s.MinHeight(0))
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
	a.mockPrefix.Set(defaultString(text(result, "mockPrefix"), "/mock"))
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
		a.mockPrefix.Set(defaultString(text(result, "mockPrefix"), "/mock"))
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
	for _, p := range a.projects.Peek() {
		if p.ID != a.editingID.Peek() && strings.EqualFold(name, p.Name) {
			a.message.Set(a.tr("名称已存在"))
			return
		}
	}
	a.async(method, path, map[string]any{"name": name}, func(result map[string]any, err error) {
		if err != nil {
			a.message.Set(err.Error())
			return
		}
		if id := textObject(result, "data", "id"); method == http.MethodPost && id != "" {
			a.selected.Set(id)
			a.saveActiveProject(id)
		}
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
	if kind == "请求" {
		a.deleteSavedRequest(a.deleteCollectionID.Peek(), id)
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
		if key == "collections" && a.settingsCollection.Peek() == id {
			a.settingsCollection.Set("")
		}
		if key == "environments" && len(filtered) == 0 {
			filtered = append(filtered, makeNamedItem(a.tr("开发环境"), "environments"))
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
