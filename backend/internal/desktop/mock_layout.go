package desktop

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) mockLayout() {
	ui.Column().Style(content).Children(func() {
		ui.Text(a.tr("Mock 接口")).Style(s.FontSize(22), s.FontWeight(s.Bold))
		ui.Text(a.tr("项目接口和响应配置。")).Style(s.TextColor(s.Palette.TextMuted))
		a.mockToolbar()
		ui.Dynamic(func() {
			if a.compact.Get() {
				ui.SplitVerticalPercent(a.mockSplitSize,
					func() { a.mockTreePanel() }, func() { a.mockDetailPanel() },
				).Reset(42).Limits(ui.SplitLimits{FirstMin: 100, SecondMin: 150}).
					Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)))
				return
			}
			ui.SplitPercent(a.mockSplitSize,
				func() { a.mockTreePanel() }, func() { a.mockDetailPanel() },
			).Reset(38).Limits(ui.SplitLimits{FirstMin: 260, SecondMin: 340}).
				Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)))
		})
		a.statusLine()
	})
}

func (a *app) mockToolbar() {
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
		ui.TextInput(a.endpointSearch).Placeholder(a.tr("搜索路径或名称")).Style(s.Grow(1), s.MinWidth(120))
	})
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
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
	})
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
		ui.TextInput(a.folderName).Placeholder(a.tr("新目录名称")).Style(s.Grow(1), s.MinWidth(120))
		ui.Button(func() string {
			if strings.HasPrefix(a.folderParent.Get(), "endpoint:") {
				return a.tr("新建响应目录")
			}
			if a.folderParent.Get() != "" {
				return a.tr("新建子目录")
			}
			return a.tr("新建目录")
		}).OnClick(a.createEndpointFolder)
		ui.Button(a.tr("新建接口")).OnClick(a.beginNewEndpoint)
	})
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
		ui.Button(a.tr("导入接口")).OnClick(a.importSelectedMockEndpoints)
		ui.Button(a.tr("导出接口")).OnClick(a.exportMockEndpoints)
	})
}

func (a *app) mockTreePanel() {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Padding(4))).Children(func() {
		ui.Text(a.tr("接口目录")).Style(s.FontWeight(s.Medium))
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0))).Children(func() {
			ui.Show(func() bool { return a.endpointTreeFilteredEmpty() }, func() {
				ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
					ui.Text(a.tr("没有匹配的接口")).Style(s.TextColor(s.Palette.TextMuted), s.Grow(1))
					ui.Button(a.tr("重置筛选")).OnClick(func() {
						a.endpointSearch.Set("")
						a.endpointFilterMethod.Set("all")
						a.endpointFilterStatus.Set("all")
					})
				})
			})
			a.endpointTree()
		})
	})
}

func (a *app) mockDetailPanel() {
	ui.ScrollView().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0))).Children(func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(10), s.Padding(8))).Children(func() {
			ui.Dynamic(func() {
				if a.treeMoveType.Get() != "" {
					a.treeMoveEditor()
					return
				}
				key := a.endpointTreeSelection.Get()
				if strings.HasPrefix(key, "folder:") {
					a.folderDetails(strings.TrimPrefix(key, "folder:"))
					return
				}
				if a.variantEndpoint.Get() != "" {
					a.variantEditorPanel()
					return
				}
				a.endpointEditorPanel()
			})
		})
	})
}
