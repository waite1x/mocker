package desktop

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) collectionMenu() {
	importOpen := ui.NewSignal(false)
	ui.Dialog(importOpen, func(box ui.Element) {
		box.Style(s.Width(480), s.Padding(18), s.Gap(12)).Children(func() {
			ui.Text(a.tr("导入 OpenAPI")).Style(s.FontWeight(s.Bold), s.FontSize(18))
			ui.TextInput(a.openAPIURL).Placeholder(a.tr("OpenAPI 文档 URL")).Style(field)
			ui.Row().Style(actionRow).Children(func() {
				ui.Button(a.tr("选择文件")).OnClick(func() { importOpen.Set(false); a.chooseOpenAPIFile() })
				ui.Spacer()
				ui.Button(a.tr("取消")).OnClick(func() { importOpen.Set(false) })
				ui.PrimaryButton(a.tr("预览")).Disabled(func() bool { return a.openAPIURL.Get() == "" }).OnClick(func() { importOpen.Set(false); a.runOpenAPI(a.openAPIURL.Peek(), "") })
			})
		})
	})

	ui.Button("…").Style(flatButton).Label(a.tr("集合操作")).PopoverMenuButton(func(m *ui.Menu) {
		m.Item(a.tr("新建集合")).OnClick(func() {
			a.editingKind.Set("")
			a.recordName.Set("")
			a.prompt(a.tr("新建集合"), a.tr("创建"), a.recordName, func() { a.saveNamedItem("collections") })
		})
		var target namedItem
		for _, c := range a.collections.Peek() {
			if target.ID == "" || c.ID == a.collectionFolderTarget.Peek() {
				target = c
			}
		}
		m.Item(a.tr("新建文件夹")).Subtitle(target.Name).Disabled(target.ID == "").OnClick(func() { a.newCollectionFolder(target.ID, "") })
		m.Separator()
		m.Item(a.tr("导入集合")).OnClick(a.importCollection)
		m.Item(a.tr("导入 OpenAPI")).OnClick(func() { importOpen.Set(true) })
	})
}

func (a *app) newCollectionFolder(collection, parent string) {
	a.collectionFolderTarget.Set(collection)
	a.collectionFolderParent.Set(parent)
	a.collectionFolderName.Set("")
	a.prompt(a.tr("新建文件夹"), a.tr("创建"), a.collectionFolderName, a.createCollectionFolder)
}

func (a *app) collectionsView() {
	ui.Column().Style(field, s.Grow(1), s.MinHeight(0), s.Gap(8)).Children(func() {
		ui.SearchField(a.collectionQuery).Placeholder(a.tr("搜索")).Style(field)
		ui.Show(func() bool { return a.collectionMoveID.Get() != "" }, func() {
			ui.Row().Style(actionRow, s.Wrap(true)).Children(func() {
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

		ui.Show(func() bool { return len(a.collections.Get()) == 0 }, func() { emptyHint(a.tr("没有请求集合")) })
		a.collectionTree()
	})
}

func (a *app) collectionSettingsPanel() {
	ui.Column().Style(field, s.Grow(1), s.MinHeight(0), s.Gap(10)).Children(func() {
		ui.Row().Style(actionRow, s.Wrap(true)).Children(func() {
			ui.Tabs(a.collectionSection, a.tr("请求头"), a.tr("授权"))
			ui.Spacer()
			ui.Button(a.tr("关闭")).OnClick(func() { a.closeRequestTab(a.activeTab.Peek()) })
			ui.PrimaryButton(a.tr("保存设置")).OnClick(a.saveCollectionSettings)
		})
		ui.TabPanels(a.collectionSection,
			func() { a.requestPairsFor(a.collectionHeaders, "默认请求头") },
			func() { a.collectionAuthEditor() },
		).Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)))
	})
}

func (a *app) openCollectionSettings(item namedItem) {
	for _, tab := range a.tabs.Peek() {
		if tab.CollectionSettingsID == item.ID {
			a.selectRequestTab(tab)
			return
		}
	}
	tab := newRequestDraft(item.Name)
	tab.CollectionSettingsID = item.ID
	a.tabs.Set(append(slices.Clone(a.tabs.Peek()), tab))
	a.selectRequestTab(tab)
}

func (a *app) loadCollectionSettings(id string) {
	a.collectionFolderTarget.Set(id)
	a.settingsCollection.Set(id)
	for _, item := range a.collections.Peek() {
		if item.ID != id {
			continue
		}
		settings, _ := item.Raw["settings"].(map[string]any)
		a.collectionHeaders.Set(requestPairsFrom(settings["headers"]))
		auth, _ := settings["auth"].(map[string]any)
		a.collectionAuthType.Set(defaultString(text(auth, "type"), "none"))
		a.collectionAuthVal.Set(text(auth, "authValue"))
		a.collectionAuthPass.Set(text(auth, "authPassword"))
		a.collectionAPIName.Set(text(auth, "apiKeyName"))
		a.collectionAPIValue.Set(text(auth, "apiKeyValue"))
		a.collectionAPIPlace.Set(defaultString(text(auth, "apiKeyLocation"), "header"))
		return
	}
	a.collectionHeaders.Set(requestPairsFrom(nil))
	a.collectionAuthType.Set("none")
	a.collectionAuthVal.Set("")
	a.collectionAuthPass.Set("")
	a.collectionAPIName.Set("")
	a.collectionAPIValue.Set("")
	a.collectionAPIPlace.Set("header")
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
