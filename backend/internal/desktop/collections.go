package desktop

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) collectionsView() {
	ui.Column().Style(content).Children(func() {
		ui.Text(a.tr("请求集合")).Style(s.FontSize(22), s.FontWeight(s.Bold))
		ui.Text(a.tr("集合数据保存在所选项目中。"))
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.TextInput(a.recordName).Placeholder(a.tr("集合名称")).Style(s.Grow(1), s.MinWidth(140))
			ui.Button(a.tr("导入 Postman")).OnClick(a.importCollection)
			ui.Button(a.tr("导入 OpenAPI 文件")).OnClick(a.chooseOpenAPIFile)
			ui.PrimaryButton(func() string {
				if a.editingKind.Get() == "collections" {
					return a.tr("保存集合")
				}
				return a.tr("新建集合")
			}).OnClick(func() { a.saveNamedItem("collections") })
		})
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.TextInput(a.openAPIURL).Placeholder(a.tr("OpenAPI 文档 URL")).Style(s.Grow(1))
			ui.Button(a.tr("从 URL 导入")).OnClick(func() { a.runOpenAPI(a.openAPIURL.Peek(), "") })
		})
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
			ui.SelectNamed(a.collectionFolderTarget, func() []string {
				ids := make([]string, 0, len(a.collections.Get()))
				for _, item := range a.collections.Get() {
					ids = append(ids, item.ID)
				}
				return ids
			}, func(id string) string {
				for _, item := range a.collections.Get() {
					if item.ID == id {
						return item.Name
					}
				}
				return a.tr("选择集合")
			}).Label(a.tr("新目录所属集合")).Style(s.Width(240))
			ui.TextInput(a.collectionFolderName).Placeholder(a.tr("目录名称")).Style(s.Grow(1))
			ui.Button(a.tr("创建根目录")).OnClick(a.createCollectionFolder)
		})
		ui.Show(func() bool { return a.collectionMoveID.Get() != "" }, func() {
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
				ui.Text(a.tr("移动到目录")).Style(s.FontWeight(s.Medium))
				ui.SelectNamed(a.collectionMoveParent, func() []string {
					ids := []string{""}
					for _, collection := range a.collections.Get() {
						if collection.ID == a.collectionMoveCollection.Get() {
							for _, folder := range objects(collection.Raw["folders"]) {
								ids = append(ids, text(folder, "id"))
							}
						}
					}
					return ids
				}, func(id string) string { return a.collectionFolderLabel(a.collectionMoveCollection.Get(), id) }).Style(s.Grow(1))
				ui.PrimaryButton(a.tr("移动")).OnClick(a.moveCollectionNode)
				ui.Button(a.tr("取消")).OnClick(a.cancelCollectionMove)
			})
		})
		ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.For(a.collections, func(v namedItem) string { return v.ID }, func(v namedItem) {
				header := ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Padding(8, 0), s.Align(s.Center)))
				header.OnDrop(func(source collectionGroupDrag, at ui.Point) {
					bounds := header.Bounds()
					if bounds.H <= 0 {
						return
					}
					a.reorderCollectionGroups(source.ID, v.ID, float64(at.Y-bounds.Y)/float64(bounds.H) > .5)
				})
				header.Children(func() {
					ui.Text("⠿").Style(s.TextColor(s.Palette.TextMuted)).Drag(collectionGroupDrag{ID: v.ID})
					ui.Text(v.Name).Style(s.Grow(1))
					ui.Button(a.tr("配置")).OnClick(func() { a.openCollectionSettings(v) })
					ui.Button(a.tr("导出 Postman")).OnClick(func() { a.exportCollection(v) })
					ui.Show(func() bool { return v.Raw["openApiSource"] != nil }, func() {
						ui.Button(a.tr("同步 OpenAPI")).OnClick(func() {
							source, _ := v.Raw["openApiSource"].(map[string]any)
							a.runOpenAPI(text(source, "url"), v.ID)
						})
					})
					ui.Button(a.tr("编辑")).OnClick(func() { a.editNamedItem("collections", v) })
					ui.Button(a.tr("删除")).OnClick(func() { a.askDelete("collections", v.ID, v.Name) })
				})
				a.collectionTree(v)
				ui.Divider()
			})
		})
		ui.Show(func() bool { return a.settingsCollection.Get() != "" }, func() {
			ui.Divider()
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
				ui.Text(a.tr("集合默认设置")).Style(s.FontWeight(s.Medium))
				ui.Tabs(a.collectionSection, a.tr("请求头"), a.tr("授权"))
				ui.Spacer()
				ui.PrimaryButton(a.tr("保存设置")).OnClick(a.saveCollectionSettings)
			})
			ui.TabPanels(a.collectionSection,
				func() { a.requestPairsFor(a.collectionHeaders, "默认请求头") },
				func() { a.collectionAuthEditor() },
			).Style(s.Of(s.Width(s.Fill), s.Height(190), s.MinHeight(140)))
		})
		a.statusLine()
	})
}

func (a *app) openCollectionSettings(item namedItem) {
	a.settingsCollection.Set(item.ID)
	settings, _ := item.Raw["settings"].(map[string]any)
	a.collectionHeaders.Set(requestPairsFrom(settings["headers"]))
	auth, _ := settings["auth"].(map[string]any)
	a.collectionAuthType.Set(defaultString(text(auth, "type"), "none"))
	a.collectionAuthVal.Set(text(auth, "authValue"))
	a.collectionAuthPass.Set(text(auth, "authPassword"))
	a.collectionAPIName.Set(text(auth, "apiKeyName"))
	a.collectionAPIValue.Set(text(auth, "apiKeyValue"))
	a.collectionAPIPlace.Set(defaultString(text(auth, "apiKeyLocation"), "header"))
}

func (a *app) collectionAuthEditor() {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		ui.SelectNamed(a.collectionAuthType, []string{"none", "bearer", "basic", "api-key"}, a.option).Label(a.tr("默认授权")).Style(s.Width(200))
		ui.Dynamic(func() {
			switch a.collectionAuthType.Get() {
			case "bearer":
				ui.TextInput(a.collectionAuthVal).Placeholder(a.tr("Token")).Style(field)
			case "basic":
				ui.TextInput(a.collectionAuthVal).Placeholder(a.tr("用户名")).Style(field)
				ui.TextInput(a.collectionAuthPass).Placeholder(a.tr("密码")).Style(field)
			case "api-key":
				ui.TextInput(a.collectionAPIName).Placeholder(a.tr("参数名")).Style(field)
				ui.TextInput(a.collectionAPIValue).Placeholder(a.tr("参数值")).Style(field)
				ui.SelectNamed(a.collectionAPIPlace, []string{"header", "query"}, a.option).Label(a.tr("添加到")).Style(s.Width(180))
			}
		})
	})
}

func (a *app) saveCollectionSettings() {
	id := a.settingsCollection.Peek()
	items := slices.Clone(a.collections.Peek())
	for i := range items {
		if items[i].ID != id {
			continue
		}
		items[i].Raw["settings"] = map[string]any{
			"headers": serializePairs(a.collectionHeaders.Peek()),
			"auth":    map[string]any{"type": a.collectionAuthType.Peek(), "authValue": a.collectionAuthVal.Peek(), "authPassword": a.collectionAuthPass.Peek(), "apiKeyName": a.collectionAPIName.Peek(), "apiKeyValue": a.collectionAPIValue.Peek(), "apiKeyLocation": a.collectionAPIPlace.Peek()},
		}
	}
	a.persistNamedItems("collections", items)
}
