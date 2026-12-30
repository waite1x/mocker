package desktop

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) mockLayout() {
	ui.Column().Style(content).Children(func() {
		ui.DynamicOn(a.stackMock.Get, func(stacked bool) {
			if stacked {
				ui.SplitVerticalPercent(ui.NewSignal(float32(30)), a.mockTreePanel, a.mockDetailPanel).Gap(12).Reset(30).Limits(ui.SplitLimits{FirstMin: 145, SecondMin: 180}).Style(frame)
			} else {
				ui.Split(a.mockSplitSize, a.mockTreePanel, a.mockDetailPanel).Gap(8).Reset(320).Limits(ui.SplitLimits{FirstMin: 256, SecondMin: 340}).Style(frame)
			}
		})
	})
}

func (a *app) mockToolbar() {
	ui.Row().Style(actionRow).Children(func() {
		ui.Button(a.tr("文件夹")).Style(flatButton, s.FontWeight(s.Bold)).OnClick(func() {
			a.setMockSelection("")
			a.variantEndpoint.Set("")
			a.folderParent.Set("")
			a.treeMoveType.Set("")
		})
		ui.Spacer()
		ui.Button("…").Style(flatButton).Label(a.tr("文件夹操作")).PopoverMenuButton(func(m *ui.Menu) {
			m.Item(a.tr("导出")).OnClick(a.exportMockEndpoints)
			m.Item(a.tr("导入")).OnClick(a.importSelectedMockEndpoints)
			m.Item(a.tr("新建文件夹")).OnClick(func() { a.newFolder(a.folderParent.Peek()) })
			m.Item(a.tr("新建 API")).OnClick(a.beginNewEndpoint)
			if id := a.selectedEndpointID(); id != "" {
				m.Item(a.tr("添加条件响应")).OnClick(func() { a.newResponse(id) })
			}
		})
	})
	ui.Row().Style(actionRow).Children(func() {
		ui.SearchField(a.endpointSearch).Placeholder(a.tr("搜索接口名称或路径")).Style(flexible)
		open := ui.NewSignal(false)
		anchor := ui.Button("≡").Label(a.tr("筛选接口")).Tooltip(a.tr("筛选接口")).OnClick(func() { open.Set(!open.Peek()) })
		ui.Popover(anchor, open, func(box ui.Element) {
			box.Style(s.Width(210), s.Padding(12), s.Gap(8)).Children(func() {
				ui.SelectNamed(a.endpointFilterMethod, []string{"all", "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "ANY"}, func(value string) string {
					if value == "all" {
						return a.tr("全部方法")
					}
					return value
				}).Label(a.tr("方法")).Style(s.Width(150))
				ui.SelectNamed(a.endpointFilterStatus, []string{"all", "enabled", "disabled"}, func(value string) string {
					switch value {
					case "enabled":
						return a.tr("已启用")
					case "disabled":
						return a.tr("已停用")
					default:
						return a.tr("全部状态")
					}
				}).Label(a.tr("状态")).Style(s.Width(150))
				ui.Button(a.tr("重置筛选")).OnClick(a.resetFilters)
			})
		})
	})
}
func (a *app) resetFilters() {
	a.endpointSearch.Set("")
	a.endpointFilterMethod.Set("all")
	a.endpointFilterStatus.Set("all")
}
func (a *app) newFolder(parent string) {
	a.folderParent.Set(parent)
	a.folderName.Set("")
	a.prompt(a.tr("新建文件夹"), a.tr("创建"), a.folderName, a.createEndpointFolder)
}
func (a *app) selectedEndpointID() string {
	if id, ok := strings.CutPrefix(a.endpointTreeSelection.Peek(), "endpoint:"); ok {
		return id
	}
	return a.variantEndpoint.Peek()
}

func (a *app) mockTreePanel() {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), panel)).Children(func() {
		a.mockToolbar()
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0))).Children(func() {
			ui.Show(func() bool { return a.endpointTreeFilteredEmpty() }, func() {
				ui.Row().Style(actionRow).Children(func() {
					ui.Text(a.tr("没有匹配的接口")).Style(s.TextColor(s.Palette.TextMuted), s.Grow(1))
					ui.Button(a.tr("重置筛选")).OnClick(a.resetFilters)
				})
			})
			a.endpointTree()
		})
	})
}

func (a *app) mockDetailPanel() {
	ui.ScrollView().Style(s.Of(frame, panel, s.Padding(0))).Children(func() {
		ui.Column().DimDisabled(false).Disabled(func() bool { return a.endpointCursor.Get() != a.endpointTreeSelection.Get() }).Style(s.Of(s.Width(s.Fill), s.Gap(10), s.Padding(8, 14))).Children(func() {
			ui.DynamicOn(func() string {
				if a.treeMoveType.Get() != "" {
					return "move:" + a.treeMoveID.Get()
				}
				key := a.endpointTreeSelection.Get()
				switch {
				case key == "new":
					return "endpoint:new"
				case strings.HasPrefix(key, "endpoint:"):
					if a.endpointEditingID.Get() == "" {
						return "endpoint:new"
					}
					return "endpoint:edit"
				case strings.HasPrefix(key, "variant:") || key == "new-response":
					return "response:" + a.variantEndpoint.Get()
				default:
					return key
				}
			}, func(key string) {
				switch {
				case strings.HasPrefix(key, "move:"):
					a.treeMoveEditor()
				case key == "" || strings.HasPrefix(key, "folder:"):
					ui.Dynamic(func() { a.folderDetails(strings.TrimPrefix(key, "folder:")) })
				case strings.HasPrefix(key, "response:"):
					a.variantEditorPanel()
				case strings.HasPrefix(key, "endpoint:"):
					a.endpointEditorPanel()
				default:
					a.folderDetails("")
				}
			})
		})
	})
}
