package desktop

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) endpointEditorPanel() {
	editing := a.endpointEditingID.Get() != ""
	title := a.tr("新建 API")
	if editing {
		title = a.tr("接口设置")
	}
	ui.Text(title).Style(s.FontSize(17), s.FontWeight(s.Bold))
	ui.Row().Style(actionRow).Children(func() {
		ui.TextInput(a.endpointName).Placeholder(a.tr("接口名称")).Style(flexible)
		ui.Switch(a.endpointEnabled, a.tr("启用接口"))
	})
	ui.Row().Style(actionRow).Children(func() {
		ui.Select(a.endpointVerb, []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "ANY"}).Label(a.tr("方法")).Style(s.Width(118), s.MinWidth(108))
		ui.TextInput(a.endpointPath).Placeholder(a.tr("请求路径")).Style(flexible)
	})
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
		ui.Text(a.tr("文件夹"))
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
	ui.TextArea(a.endpointDescription).Placeholder(a.tr("用途或联调说明")).Style(s.Of(s.Width(s.Fill), s.Height(84), s.MinHeight(64)))
	ui.Row().Style(actionRow, s.Justify(s.End)).Children(func() {
		ui.PrimaryButton(a.tr("保存接口")).Disabled(func() bool { return a.selected.Get() == "" }).OnClick(a.createEndpoint)
	})
	if editing {
		id := a.endpointEditingID.Peek()
		ui.Divider()
		ui.Row().Style(actionRow).Children(func() {
			ui.Text(a.tr("条件响应")).Style(itemName)
			ui.Button(a.tr("添加条件响应")).OnClick(func() { a.newResponse(id) })
		})
		for _, ep := range a.endpoints.Get() {
			if ep.ID == id {
				for i, v := range ep.Variants {
					ui.Row().Style(actionRow).Children(func() {
						ui.Button("↑").Disabled(i == 0).OnClick(func() { a.reorderVariant(id, v.ID, -1) })
						ui.Button("↓").Disabled(i == len(ep.Variants)-1).OnClick(func() { a.reorderVariant(id, v.ID, 1) })
						ui.Button(v.Name).Style(flatButton, flexible, s.SingleLine(true)).OnClick(func() { a.selectVariantNode(id, v.ID) })
						ui.Button(a.tr("删除")).Style(flatButton, s.TextColor(s.Palette.Danger)).OnClick(func() { a.askTreeDelete("variant", v.ID, v.Name) })
					})
				}
			}
		}
	}
}

func (a *app) folderDetails(id string) {
	title, parent, owner := a.tr("根目录"), "", ""
	for _, f := range a.folders.Get() {
		if f.ID == id {
			title = f.Name
			parent = "folder:" + id
			if f.ResponseEndpointID != nil {
				owner = *f.ResponseEndpointID
			}
		}
	}
	ui.Column().Style(field, s.MinHeight(230), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
		ui.Text("{ }").Style(s.FontSize(30), s.TextColor(s.Palette.TextMuted))
		ui.Text(title).Style(s.FontWeight(s.Bold))
		ui.Row().Style(actionRow, s.Wrap(true), s.Justify(s.Center)).Children(func() {
			ui.Button(a.tr("新建文件夹")).OnClick(func() { a.newFolder(parent) })
			if owner != "" {
				ui.PrimaryButton(a.tr("添加条件响应")).OnClick(func() { a.newResponse(owner) })
			} else {
				ui.PrimaryButton(a.tr("新建 API")).OnClick(a.beginNewEndpoint)
			}
		})
	})
}

func (a *app) variantEditorPanel() {
	id := a.variantEndpoint.Get()
	if key := a.variantID.Get(); key != "" && a.variantDetails.Get().ID != key {
		ui.Text(a.tr("正在加载条件响应…"))
		a.loadVariant(id, key)
		return
	}
	back := func() {
		for _, ep := range a.endpoints.Peek() {
			if ep.ID == id {
				a.editEndpoint(ep)
				return
			}
		}
	}
	ui.Row().Style(actionRow).Children(func() {
		title := a.tr("添加条件响应")
		if a.variantID.Get() != "" {
			title = a.tr("编辑条件响应")
		}
		ui.Text(title).Style(itemName, s.FontSize(17))
		ui.Button(a.tr("返回接口")).OnClick(back)
	})
	for _, ep := range a.endpoints.Get() {
		if ep.ID == id {
			ui.Text(a.tr("所属接口") + "   " + ep.Method + "  " + ep.Path + "   " + ep.Name).Style(s.SingleLine(true)).TooltipTruncated()
		}
	}
	ui.Column().Style(panel).Children(func() {
		ui.Text(a.tr("条件响应信息")).Style(s.FontWeight(s.Bold))
		ui.TextInput(a.variantName).Placeholder(a.tr("条件响应名称")).Style(field)
		ui.Row().Style(actionRow).Children(func() {
			ui.SelectNamed(a.variantFolder, func() []string {
				ids := []string{""}
				for _, f := range a.folders.Get() {
					if f.ResponseEndpointID != nil && *f.ResponseEndpointID == id {
						ids = append(ids, f.ID)
					}
				}
				return ids
			}, func(key string) string {
				for _, f := range a.folders.Get() {
					if f.ID == key {
						return f.Name
					}
				}
				return a.tr("根目录")
			}).Label(a.tr("文件夹")).Style(flexible)
			ui.Switch(a.variantEnabled, a.tr("启用状态"))
		})
	})
	ui.Column().Style(panel).Children(func() {
		ui.Text(a.tr("请求参数匹配")).Style(s.FontWeight(s.Bold))
		a.matchRows(a.tr("查询参数"), a.variantQuery)
		a.matchRows(a.tr("请求 Header"), a.variantMatches)
		ui.Row().Style(actionRow).Children(func() {
			ui.Text(a.tr("请求 Body 字段")).Style(itemName)
			ui.Select(a.variantBodyFormat, []string{"json", "xml"})
		})
		a.matchRows(a.tr("Body 条件"), a.variantBodyRules)
	})
	ui.Column().Style(panel).Children(func() {
		ui.Text(a.tr("命中后的响应")).Style(s.FontWeight(s.Bold))
		ui.Row().Style(actionRow).Children(func() {
			ui.Field(a.tr("HTTP 状态码"), func() { ui.TextInput(a.variantStatus).Style(field) }).Style(flexible)
			ui.Field(a.tr("响应类型"), func() {
				ui.SelectNamed(a.variantType, []string{"json", "xml", "text", "file", "empty"}, a.option).Style(field, s.MinWidth(90))
			}).Style(flexible)
		})
		ui.Field(a.tr("响应延迟 (毫秒)"), func() { ui.TextInput(a.variantDelay).Style(field) })
		ui.DynamicOn(a.variantType.Get, func(kind string) {
			switch kind {
			case "empty":
				ui.Text(a.tr("响应体为空。"))
			case "file":
				a.responseFilePicker()
			default:
				ui.Row().Style(actionRow).Children(func() {
					ui.Text(a.tr("响应体")).Style(itemName)
					if kind == "json" {
						ui.Button(a.tr("格式化")).OnClick(func() { a.variantBody.Set(prettyResponse(a.variantBody.Peek())) })
					}
				})
				ui.TextArea(a.variantBody).Style(field, s.Height(180), s.Font("monospace"))
			}
		})
		ui.Column().Style(field, s.Height(144)).Children(func() { a.requestPairsFor(a.variantHeaders, "自定义响应 Header") })
	})
	ui.Row().Style(actionRow, s.Justify(s.End)).Children(func() {
		ui.Button(a.tr("取消")).OnClick(back)
		ui.PrimaryButton(a.tr("保存条件响应")).OnClick(a.saveVariant)
	})
}

func (a *app) treeMoveEditor() {
	ui.Text(a.tr("移动到")).Style(s.FontSize(15), s.FontWeight(s.Bold))
	ui.Text(a.tr("选择目标目录")).Style(s.TextColor(s.Palette.TextMuted))
	ui.SelectNamed(a.treeMoveTarget, a.treeMoveTargets, func(id string) string { return a.treeMoveTargetName(id) }).Style(field)
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(8))).Children(func() {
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

func (a *app) beginNewEndpoint() {
	folder := a.selectedAPIFolder()
	a.cancelEndpointEdit()
	a.endpointFolder.Set(folder)
	a.treeMoveType.Set("")
	a.endpointTreeSelection.Set("new")
	a.variantEndpoint.Set("")
	a.folderParent.Set("")
	a.startEditor()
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
