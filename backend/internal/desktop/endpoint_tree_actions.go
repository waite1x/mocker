package desktop

import (
	"net/http"
	"net/url"

	"github.com/egoist/mygo/ui"
	"github.com/waite1x/mocker/internal/mockapi"
)

func (a *app) endpointNodeMenu(menu *ui.Menu, node endpointTreeNode) {
	switch node.Kind {
	case "folder":
		folder := *node.Folder
		menu.Item(a.tr("设为接口目录")).Disabled(folder.ResponseEndpointID != nil).OnClick(func() {
			a.endpointFolder.Set(folder.ID)
			a.message.Set(a.tr("已选择接口目录"))
		})
		menu.Item(a.tr("重命名")).OnClick(func() {
			a.endpointTreeSelection.Set(node.ID)
			a.folderEditingID.Set(folder.ID)
			a.folderEditName.Set(folder.Name)
		})
		menu.Item(a.tr("新建子目录")).OnClick(func() {
			a.folderParent.Set("folder:" + folder.ID)
			a.endpointTreeSelection.Set(node.ID)
		})
		if folder.ResponseEndpointID == nil {
			menu.Item(a.tr("新建接口")).OnClick(func() {
				a.endpointTreeSelection.Set(node.ID)
				a.beginNewEndpoint()
			})
			menu.Item(a.tr("导入接口")).OnClick(func() {
				a.endpointFolder.Set(folder.ID)
				a.importMockEndpoints()
			})
		}
		menu.Item(a.tr("移动")).OnClick(func() { a.openTreeMove("folder", folder.ID) })
		menu.Separator()
		menu.Item(a.tr("上移")).OnClick(func() { a.reorderFolder(folder.ID, -1) })
		menu.Item(a.tr("下移")).OnClick(func() { a.reorderFolder(folder.ID, 1) })
		menu.Item(a.tr("删除")).Danger().OnClick(func() { a.askTreeDelete("folder", folder.ID, folder.Name) })
	case "endpoint":
		endpoint := *node.Endpoint
		menu.Item(a.tr("编辑")).OnClick(func() { a.editEndpoint(endpoint) })
		menu.Item(a.tr("新建接口")).OnClick(func() {
			a.endpointTreeSelection.Set(node.ID)
			a.beginNewEndpoint()
		})
		toggleLabel := a.tr("停用")
		if !endpoint.Enabled {
			toggleLabel = a.tr("启用")
		}
		menu.Item(toggleLabel).OnClick(func() {
			a.async(http.MethodPatch, a.base()+"/endpoints/"+url.PathEscape(endpoint.ID)+"/toggle", map[string]bool{"enabled": !endpoint.Enabled}, func(_ map[string]any, err error) {
				a.message.Set(errText(err, a.tr("接口状态已更新")))
				a.refreshEndpoints()
			})
		})
		menu.Item(a.tr("复制")).OnClick(func() { a.duplicateEndpoint(endpoint) })
		menu.Item(a.tr("复制地址")).OnClick(func() { a.copyMockAddress(endpoint.Path) })
		menu.Item(a.tr("添加响应")).OnClick(func() {
			a.variantEndpoint.Set(endpoint.ID)
			a.createVariant()
		})
		menu.Item(a.tr("响应")).OnClick(func() { a.openEndpoint(endpoint) })
		menu.Item(a.tr("新建响应目录")).OnClick(func() {
			a.folderParent.Set("endpoint:" + endpoint.ID)
			a.endpointTreeSelection.Set(node.ID)
		})
		menu.Item(a.tr("移动")).OnClick(func() { a.openTreeMove("endpoint", endpoint.ID) })
		menu.Separator()
		menu.Item(a.tr("上移")).OnClick(func() { a.reorderEndpoint(endpoint, -1) })
		menu.Item(a.tr("下移")).OnClick(func() { a.reorderEndpoint(endpoint, 1) })
		menu.Item(a.tr("删除")).Danger().OnClick(func() { a.askTreeDelete("endpoint", endpoint.ID, endpoint.Name) })
	case "variant":
		variant, endpointID := *node.Variant, node.VariantEndpointID()
		menu.Item(a.tr("编辑")).OnClick(func() { a.selectVariantNode(endpointID, variant.ID) })
		toggleLabel := a.tr("停用")
		if !variant.Enabled {
			toggleLabel = a.tr("启用")
		}
		menu.Item(toggleLabel).OnClick(func() {
			a.async(http.MethodPatch, a.base()+"/endpoints/"+url.PathEscape(endpointID)+"/variants/"+url.PathEscape(variant.ID)+"/toggle", map[string]bool{"enabled": !variant.Enabled}, func(_ map[string]any, err error) {
				a.message.Set(errText(err, a.tr("响应状态已更新")))
				a.refreshEndpoints()
			})
		})
		menu.Item(a.tr("复制")).OnClick(func() { a.duplicateVariant(endpointID, variant) })
		menu.Item(a.tr("移动")).OnClick(func() { a.openTreeMove("variant", variant.ID) })
		menu.Separator()
		menu.Item(a.tr("上移")).OnClick(func() { a.reorderVariant(endpointID, variant.ID, -1) })
		menu.Item(a.tr("下移")).OnClick(func() { a.reorderVariant(endpointID, variant.ID, 1) })
		menu.Item(a.tr("删除")).Danger().OnClick(func() { a.askTreeDelete("variant", variant.ID, variant.Name) })
	}
}

func (a *app) saveFolderRename() {
	id := a.folderEditingID.Peek()
	name := a.folderEditName.Peek()
	if id == "" || name == "" {
		return
	}
	a.async(http.MethodPut, a.base()+"/folders/"+url.PathEscape(id), mockapi.FolderInput{Name: name}, func(_ map[string]any, err error) {
		a.message.Set(errText(err, a.tr("目录已重命名")))
		if err == nil {
			a.folderEditingID.Set("")
			a.folderEditName.Set("")
			a.refreshEndpoints()
		}
	})
}

func (a *app) selectVariantNode(endpointID, variantID string) {
	a.endpointEditingID.Set("")
	a.variantEndpoint.Set(endpointID)
	a.variantID.Set(variantID)
	a.endpointTreeSelection.Set("variant:" + variantID)
	a.folderParent.Set("endpoint:" + endpointID)
	for _, endpoint := range a.endpoints.Peek() {
		if endpoint.ID != endpointID {
			continue
		}
		for _, variant := range endpoint.Variants {
			if variant.ID == variantID && variant.FolderID != nil {
				a.folderParent.Set("folder:" + *variant.FolderID)
			}
		}
	}
	a.revealEndpointTreeNode("variant", variantID, endpointID)
}
