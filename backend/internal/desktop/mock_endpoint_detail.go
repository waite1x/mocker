package desktop

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) endpointEditorPanel() {
	editing := a.endpointEditingID.Get() != ""
	title := a.tr("新建接口")
	if editing {
		title = a.tr("接口设置")
	}
	ui.Text(title).Style(s.FontSize(18), s.FontWeight(s.Bold))
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
		ui.Select(a.endpointVerb, []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "ANY"}).Label(a.tr("方法")).Style(s.Width(140))
		ui.SelectNamed(a.endpointFolder, func() []string {
			ids := []string{""}
			for _, folder := range a.folders.Get() {
				if folder.ResponseEndpointID == nil {
					ids = append(ids, folder.ID)
				}
			}
			return ids
		}, func(id string) string {
			if id == "" {
				return a.tr("根目录")
			}
			for _, folder := range a.folders.Get() {
				if folder.ID == id {
					return folder.Name
				}
			}
			return a.tr("文件夹")
		}).Label(a.tr("目录")).Style(s.Grow(1), s.MinWidth(120))
	})
	ui.TextInput(a.endpointPath).Placeholder(a.tr("接口路径，例如 /orders")).Style(field)
	ui.TextInput(a.endpointName).Placeholder(a.tr("接口名称")).Style(field)
	ui.TextArea(a.endpointDescription).Placeholder(a.tr("用途或联调说明")).Style(s.Of(s.Width(s.Fill), s.Height(84), s.MinHeight(64)))
	ui.Checkbox(a.endpointEnabled, a.tr("启用接口"))
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		ui.PrimaryButton(func() string {
			if a.endpointEditingID.Get() != "" {
				return a.tr("保存接口")
			}
			return a.tr("添加接口")
		}).Disabled(func() bool { return a.selected.Get() == "" }).OnClick(a.createEndpoint)
		ui.Button(a.tr("清空")).OnClick(a.beginNewEndpoint)
		ui.Show(func() bool { return a.endpointEditingID.Get() != "" }, func() {
			ui.Button(a.tr("取消编辑")).OnClick(a.cancelEndpointEdit)
		})
	})
}

func (a *app) folderDetails(folderID string) {
	var folder *mockapiFolder
	for _, current := range a.folders.Get() {
		if current.ID == folderID {
			folder = &mockapiFolder{ID: current.ID, Name: current.Name, Response: current.ResponseEndpointID != nil}
			break
		}
	}
	if folder == nil {
		ui.Text(a.tr("目录不存在"))
		return
	}
	ui.Text(a.tr("目录设置")).Style(s.FontSize(18), s.FontWeight(s.Bold))
	if a.folderEditingID.Get() == folderID {
		ui.TextInput(a.folderEditName).Placeholder(a.tr("目录名称")).Style(field)
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
			ui.PrimaryButton(a.tr("保存名称")).OnClick(a.saveFolderRename)
			ui.Button(a.tr("取消")).OnClick(func() { a.folderEditingID.Set(""); a.folderEditName.Set("") })
		})
	} else {
		ui.Text(folder.Name).Style(s.FontWeight(s.Medium))
		if !folder.Response {
			ui.Button(a.tr("设为接口目录")).OnClick(func() {
				a.endpointFolder.Set(folder.ID)
				a.message.Set(a.tr("已选择接口目录"))
			})
		}
	}
	ui.TextInput(a.folderName).Placeholder(a.tr("子目录名称")).Style(field)
	ui.Button(a.tr("新建子目录")).OnClick(func() {
		a.folderParent.Set("folder:" + folder.ID)
		a.createEndpointFolder()
	})
}

func (a *app) variantEditorPanel() {
	ui.Text(a.tr("响应配置")).Style(s.FontSize(18), s.FontWeight(s.Bold))
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
		ui.SelectNamed(a.variantID, func() []string {
			for _, endpoint := range a.endpoints.Get() {
				if endpoint.ID == a.variantEndpoint.Get() {
					ids := make([]string, 0, len(endpoint.Variants))
					for _, variant := range endpoint.Variants {
						ids = append(ids, variant.ID)
					}
					return ids
				}
			}
			return nil
		}, func(id string) string {
			for _, endpoint := range a.endpoints.Get() {
				for _, variant := range endpoint.Variants {
					if variant.ID == id {
						return variant.Name
					}
				}
			}
			return a.tr("选择响应")
		}).OnChange(func() { a.selectVariantNode(a.variantEndpoint.Peek(), a.variantID.Peek()) }).Label(a.tr("响应")).Style(s.Grow(1), s.MinWidth(120))
		ui.Button(a.tr("新建")).OnClick(a.createVariant)
	})
	ui.Effect(func() {
		id := a.variantID.Get()
		if id != "" && id != a.variantDetails.Get().ID {
			a.loadVariant(a.variantEndpoint.Get(), id)
		}
	})
	ui.TextInput(a.variantName).Placeholder(a.tr("响应名称")).Style(field)
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
		ui.TextInput(a.variantStatus).Placeholder(a.tr("状态码")).Style(s.Width(120))
		ui.Checkbox(a.variantEnabled, a.tr("启用响应"))
	})
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
		ui.SelectNamed(a.variantType, []string{"json", "xml", "text", "file", "empty"}, a.option).Label(a.tr("类型")).Style(s.Grow(1), s.MinWidth(120))
		ui.TextInput(a.variantDelay).Placeholder(a.tr("延迟 ms")).Style(s.Width(130))
	})
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		ui.PrimaryButton(a.tr("保存响应")).Disabled(func() bool { return a.variantDetails.Get().ID != a.variantID.Get() || a.variantID.Get() == "" }).OnClick(a.saveVariant)
		ui.Button(a.tr("复制响应")).Disabled(func() bool { return a.variantID.Get() == "" }).OnClick(a.duplicateActiveVariant)
		ui.Button(a.tr("删除响应")).Disabled(func() bool { return a.variantID.Get() == "" }).OnClick(a.askVariantDelete)
	})
	ui.Tabs(a.variantSection, a.tr("响应正文"), a.tr("匹配条件"), a.tr("响应头"))
	ui.TabPanels(a.variantSection,
		func() { a.variantResponseEditor() },
		func() { a.variantConditionEditor() },
		func() { a.requestPairsFor(a.variantHeaders, "响应头") },
	).Style(s.Of(s.Width(s.Fill), s.Height(310), s.MinHeight(220)))
}

func (a *app) treeMoveEditor() {
	ui.Text(a.tr("移动到")).Style(s.FontSize(18), s.FontWeight(s.Bold))
	ui.Text(a.tr("选择目标目录")).Style(s.TextColor(s.Palette.TextMuted))
	ui.SelectNamed(a.treeMoveTarget, a.treeMoveTargets, func(id string) string { return a.treeMoveTargetName(id) }).Style(field)
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		ui.PrimaryButton(a.tr("移动")).OnClick(a.moveTreeToTarget)
		ui.Button(a.tr("取消")).OnClick(func() { a.treeMoveType.Set("") })
	})
}

func (a *app) treeMoveTargets() []string {
	kind, id := a.treeMoveType.Get(), a.treeMoveID.Get()
	owner := ""
	if kind == "variant" {
		owner = a.variantEndpoint.Get()
	} else if kind == "folder" {
		for _, folder := range a.folders.Get() {
			if folder.ID == id && folder.ResponseEndpointID != nil {
				owner = *folder.ResponseEndpointID
				break
			}
		}
	}
	targets := []string{}
	if kind == "variant" {
		targets = append(targets, "endpoint:"+owner)
	} else if kind == "endpoint" || (kind == "folder" && owner == "") {
		targets = append(targets, "root")
	} else if kind == "folder" && owner != "" {
		targets = append(targets, "endpoint:"+owner)
	}
	for _, folder := range a.folders.Get() {
		if folder.ID == id || kind == "folder" && a.folderIsDescendant(folder.ID, id) {
			continue
		}
		if (kind == "variant" || (kind == "folder" && owner != "")) && folder.ResponseEndpointID != nil && *folder.ResponseEndpointID == owner {
			if kind == "folder" && a.folderIsDescendant(folder.ID, id) {
				continue
			}
			targets = append(targets, "folder:"+folder.ID)
		} else if kind != "variant" && owner == "" && folder.ResponseEndpointID == nil {
			targets = append(targets, "folder:"+folder.ID)
		}
	}
	return targets
}

type mockapiFolder struct {
	ID       string
	Name     string
	Response bool
}

func (a *app) beginNewEndpoint() {
	folder := a.selectedAPIFolder()
	a.cancelEndpointEdit()
	a.endpointFolder.Set(folder)
	a.treeMoveType.Set("")
	a.endpointTreeSelection.Set("")
	a.variantEndpoint.Set("")
	a.folderParent.Set("")
}

func (a *app) endpointTreeFilteredEmpty() bool {
	if strings.TrimSpace(a.endpointSearch.Get()) == "" && a.endpointFilterMethod.Get() == "all" && a.endpointFilterStatus.Get() == "all" {
		return false
	}
	return len(filterEndpointNodes(
		buildEndpointTree(a.folders.Get(), a.endpoints.Get()),
		strings.TrimSpace(a.endpointSearch.Get()), a.endpointFilterMethod.Get(), a.endpointFilterStatus.Get(),
	)) == 0
}

func (a *app) selectedAPIFolder() string {
	key := a.endpointTreeSelection.Peek()
	kind, id, _ := strings.Cut(key, ":")
	switch kind {
	case "folder":
		for _, folder := range a.folders.Peek() {
			if folder.ID == id && folder.ResponseEndpointID == nil {
				return folder.ID
			}
		}
	case "endpoint", "variant":
		endpointID := id
		if kind == "variant" {
			endpointID = a.variantEndpoint.Peek()
		}
		for _, endpoint := range a.endpoints.Peek() {
			if endpoint.ID == endpointID && endpoint.FolderID != nil {
				return *endpoint.FolderID
			}
		}
	}
	return ""
}
