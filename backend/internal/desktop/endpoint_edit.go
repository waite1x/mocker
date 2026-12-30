package desktop

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/waite1x/mocker/internal/mockapi"
)

func (a *app) createEndpointFolder() {
	name := strings.TrimSpace(a.folderName.Peek())
	if name == "" {
		a.message.Set(a.tr("请输入文件夹名称"))
		return
	}
	input := mockapi.FolderInput{Name: name}
	parentType, parentID, _ := strings.Cut(a.folderParent.Peek(), ":")
	if parentType == "folder" {
		input.ParentID = &parentID
	} else if parentType == "endpoint" {
		input.ParentEndpointID = &parentID
	}
	a.async(http.MethodPost, a.base()+"/folders", input, func(result map[string]any, err error) {
		a.message.Set(errText(err, a.tr("文件夹已创建")))
		if err == nil {
			if id := textObject(result, "data", "id"); id != "" {
				a.endpointTreeSelection.Set("folder:" + id)
				a.folderParent.Set("folder:" + id)
			}
			if parentType == "folder" {
				a.expandFolderAncestors(parentID)
			} else if parentType == "endpoint" {
				a.endpointTreeExpanded.Add("endpoint:" + parentID)
			}
			a.folderName.Set("")
		}
		a.refreshEndpoints()
	})
}

func (a *app) createEndpoint() {
	if a.editor == nil || a.editor.pending {
		return
	}
	name := strings.TrimSpace(a.endpointName.Peek())
	path := strings.TrimSpace(a.endpointPath.Peek())
	if name == "" || path == "" {
		a.message.Set(a.tr("请填写接口名称和路径"))
		return
	}
	folderID := a.endpointFolder.Peek()
	if folderID == "" {
		folderID = "root"
	}
	input := mockapi.EndpointInput{
		Name: name, Description: a.endpointDescription.Peek(), Method: a.endpointVerb.Peek(),
		Path: path, Enabled: a.endpointEnabled.Peek(), FolderID: &folderID,
	}
	endpointID := a.endpointEditingID.Peek()
	method, endpointPath, success := http.MethodPost, a.base()+"/endpoints", "接口已创建"
	if endpointID != "" {
		method, endpointPath, success = http.MethodPut, endpointPath+"/"+url.PathEscape(endpointID), "接口已保存"
	}
	session, snapshot := a.editor, a.editorSnapshot()
	session.pending = true
	a.async(method, endpointPath, input, func(result map[string]any, err error) {
		session.pending = false
		if err == nil {
			session.baseline = snapshot
		}
		if session != a.editor || a.endpointTreeSelection.Peek() == "" || strings.HasPrefix(a.endpointTreeSelection.Peek(), "folder:") {
			a.refreshEndpoints()
			return
		}
		a.message.Set(errText(err, success))
		if err == nil {
			if endpointID == "" {
				endpointID = textObject(result, "data", "id")
				if endpointID != "" {
					a.endpointEditingID.Set(endpointID)
					a.endpointTreeSelection.Set("endpoint:" + endpointID)
					a.folderParent.Set("endpoint:" + endpointID)
				}
			}
			if folderID != "root" {
				a.expandFolderAncestors(folderID)
			}
		}
		a.refreshEndpoints()
	})
}

func (a *app) editEndpoint(endpoint mockapi.TreeEndpoint) {
	a.editor = nil
	a.endpointEditingID.Set("")
	a.endpointTreeSelection.Set("endpoint:" + endpoint.ID)
	a.folderParent.Set("endpoint:" + endpoint.ID)
	a.variantEndpoint.Set("")
	a.revealEndpointTreeNode("endpoint", endpoint.ID, "")
	a.async(http.MethodGet, a.base()+"/endpoints/"+url.PathEscape(endpoint.ID), nil, func(result map[string]any, err error) {
		if err != nil {
			a.message.Set(err.Error())
			return
		}
		if a.endpointTreeSelection.Peek() != "endpoint:"+endpoint.ID {
			return
		}
		item, _ := result["data"].(map[string]any)
		a.endpointName.Set(text(item, "name"))
		a.endpointPath.Set(text(item, "path"))
		a.endpointDescription.Set(text(item, "description"))
		a.endpointVerb.Set(text(item, "method"))
		a.endpointEnabled.Set(item["enabled"] == true)
		a.endpointFolder.Set(text(item, "folderId"))
		a.startEditor()
		a.endpointEditingID.Set(endpoint.ID)
	})
}

func (a *app) cancelEndpointEdit() {
	a.endpointEditingID.Set("")
	a.endpointName.Set("")
	a.endpointPath.Set("/example")
	a.endpointDescription.Set("")
	a.endpointVerb.Set("GET")
	a.endpointFolder.Set("")
	a.endpointEnabled.Set(true)
}

func (a *app) askTreeDelete(kind, id, name string) {

	a.deleteKind.Set("接口目录")
	if kind == "endpoint" {
		a.deleteKind.Set("接口")
	}
	if kind == "variant" {
		a.deleteKind.Set("响应")

	}
	a.deleteID.Set(id)
	a.deleteName.Set(name)
	a.deleteOpen.Set(true)
}

func (a *app) duplicateEndpoint(endpoint mockapi.TreeEndpoint) {
	path := a.base() + "/endpoints/" + url.PathEscape(endpoint.ID) + "/copy"
	a.async(http.MethodPost, path, map[string]string{"name": endpoint.Name + " 副本"}, func(result map[string]any, err error) {
		a.message.Set(errText(err, a.tr("接口已复制")))
		if err == nil {
			if id := textObject(result, "data", "id"); id != "" {
				a.endpointTreeSelection.Set("endpoint:" + id)
				a.variantEndpoint.Set("")
				a.endpointEditingID.Set("")
				a.editEndpoint(mockapi.TreeEndpoint{ID: id})
			}
			if endpoint.FolderID != nil {
				a.expandFolderAncestors(*endpoint.FolderID)
			}
		}
		a.refreshEndpoints()
	})
}

func (a *app) findVariantEndpoint(variantID string) string {
	for _, endpoint := range a.endpoints.Peek() {
		for _, variant := range endpoint.Variants {
			if variant.ID == variantID {
				return endpoint.ID
			}
		}
	}
	return ""
}

func (a *app) duplicateVariant(endpointID string, variant mockapi.TreeVariant) {
	path := a.base() + "/endpoints/" + url.PathEscape(endpointID) + "/variants/" + url.PathEscape(variant.ID) + "/copy"
	a.async(http.MethodPost, path, map[string]string{"name": variant.Name + " 副本"}, func(result map[string]any, err error) {
		a.message.Set(errText(err, a.tr("响应已复制")))
		if err == nil {
			if id := textObject(result, "data", "id"); id != "" {
				a.selectVariantNode(endpointID, id)
			}
		}
		a.refreshEndpoints()
	})
}

func (a *app) copyMockAddress(path string) {
	projectID := a.selected.Peek()
	if projectID == "" {
		return
	}
	a.async(http.MethodGet, a.base(), nil, func(result map[string]any, err error) {
		if err != nil {
			a.message.Set(err.Error())
			return
		}
		prefix := strings.TrimRight(text(result, "mockPrefix"), "/")
		if prefix == "" {
			prefix = "/mock"
		}
		address := strings.TrimRight(a.server, "/") + prefix + "/" + url.PathEscape(projectID) + "/" + strings.TrimLeft(path, "/")
		if ui.Current() == nil {
			a.message.Set(a.tr("无法复制地址"))
			return
		}
		ui.Current().WriteClipboard(address)
		a.message.Set(a.tr("已复制地址") + "  " + address)
	})
}
