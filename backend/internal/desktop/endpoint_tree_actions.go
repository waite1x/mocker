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
		if folder.ResponseEndpointID != nil {
			menu.Item(a.tr("添加条件响应")).OnClick(func() { a.setMockSelection(node.ID); a.newResponse(*folder.ResponseEndpointID) })
		}
		menu.Item(a.tr("新建子文件夹")).OnClick(func() { a.newFolder(node.ID) })
		if folder.ResponseEndpointID == nil {
			menu.Item(a.tr("新建 API")).OnClick(func() { a.setMockSelection(node.ID); a.beginNewEndpoint() })
		}
		menu.Item(a.tr("重命名")).OnClick(func() {
			a.folderEditingID.Set(folder.ID)
			a.folderEditName.Set(folder.Name)
			a.prompt(a.tr("重命名"), a.tr("保存"), a.folderEditName, a.saveFolderRename)
		})
		menu.Item(a.tr("删除文件夹")).Danger().OnClick(func() { a.askTreeDelete("folder", folder.ID, folder.Name) })
	case "endpoint":
		endpoint := *node.Endpoint
		menu.Item(a.tr("新建子文件夹")).OnClick(func() { a.newFolder(node.ID) })
		menu.Item(a.tr("添加条件响应")).OnClick(func() { a.setMockSelection(node.ID); a.newResponse(endpoint.ID) })
		menu.Item(a.tr("复制接口")).OnClick(func() { a.duplicateEndpoint(endpoint) })
		menu.Item(a.tr("复制地址")).OnClick(func() { a.copyMockAddress(endpoint.Path) })
		toggleLabel := a.tr("停用接口")
		if !endpoint.Enabled {
			toggleLabel = a.tr("启用接口")
		}
		menu.Item(toggleLabel).OnClick(func() {
			a.async(http.MethodPatch, a.base()+"/endpoints/"+url.PathEscape(endpoint.ID)+"/toggle", map[string]bool{"enabled": !endpoint.Enabled}, func(_ map[string]any, err error) {
				a.message.Set(errText(err, a.tr("接口状态已更新")))
				a.refreshEndpoints()
			})
		})
		menu.Item(a.tr("删除接口")).Danger().OnClick(func() { a.askTreeDelete("endpoint", endpoint.ID, endpoint.Name) })
	case "variant":
		variant, endpointID := *node.Variant, node.VariantEndpointID()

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
		menu.Item(a.tr("复制条件响应")).OnClick(func() { a.duplicateVariant(endpointID, variant) })

		index, count := 0, 0
		for _, ep := range a.endpoints.Peek() {
			if ep.ID == endpointID {
				count = len(ep.Variants)
				for i, v := range ep.Variants {
					if v.ID == variant.ID {
						index = i
						break
					}
				}
			}
		}
		menu.Item(a.tr("上移")).Disabled(index == 0).OnClick(func() { a.reorderVariant(endpointID, variant.ID, -1) })
		menu.Item(a.tr("下移")).Disabled(index+1 >= count).OnClick(func() { a.reorderVariant(endpointID, variant.ID, 1) })
		menu.Item(a.tr("删除条件响应")).Danger().OnClick(func() { a.askTreeDelete("variant", variant.ID, variant.Name) })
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
	a.revealEndpointTreeNode("variant", variantID, endpointID)
	key := "variant:" + variantID
	if a.endpointTreeSelection.Peek() == key && a.variantEndpoint.Peek() == endpointID && a.variantDetails.Peek().ID == variantID && a.editor != nil {
		a.setMockSelection(key)
		return
	}
	a.loadVariant(endpointID, variantID)
}

func (a *app) setVariantParent(endpointID, variantID string) {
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

}
