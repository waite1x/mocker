package desktop

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) requestTabsView() {
	ui.Column().Style(panel, s.Height(s.Fill), s.MinHeight(0), s.Padding(8), s.Gap(6)).Children(func() {
		ui.Row().Style(actionRow, s.Gap(4)).Children(func() {
			ui.Show(a.collapseLibrary.Get, func() { ui.Button("☰").Label(a.tr("集合")).OnClick(func() { a.clientDrawer.Set(true) }) })
			bar := ui.TabsBase(a.requestTabIndex)
			bar.Reorder(func(from, to int) {
				rows := ui.MoveItems(a.tabs.Peek(), []int{from}, to)
				active := a.activeTab.Peek()
				a.tabs.Set(rows)
				a.selectRequestTab(active)
			})
			bar.OnClose(func(index int) {
				rows := a.tabs.Peek()
				if index >= 0 && index < len(rows) {
					a.closeRequestTab(rows[index])
				}
			})
			bar.List.OnChange(func() {
				rows, index := a.tabs.Peek(), a.requestTabIndex.Peek()
				if index >= 0 && index < len(rows) {
					a.selectRequestTab(rows[index])
				}
			}).Style(s.Of(flexible, s.Gap(4), s.Align(s.Center), s.Overflow(s.Scroll))).Children(func() {
				ui.For(a.tabs, func(d *requestDraft) string { return d.ID }, func(d *requestDraft) {
					label := func() string {
						if d.CollectionSettingsID != "" {
							for _, collection := range a.collections.Get() {
								if collection.ID == d.CollectionSettingsID {
									return collection.Name
								}
							}
						}
						label := strings.TrimSpace(d.Name.Get())
						if label == "" {
							return a.tr("新请求")
						}
						return label
					}
					bar.Tab().OnClick(func() { a.selectRequestTab(d) }).Label(label).ContextMenu(func(m *ui.Menu) { a.requestTabMenu(m, d) }).Style(s.Of(s.Gap(6), s.Padding(6, 10), s.Background(s.Palette.Surface), s.Checked(s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent)), s.Radius(5), s.MaxWidth(220))).Children(func() {
						ui.Text(label).Style(s.MaxLines(1), s.MinWidth(30))
						bar.CloseButton().Style(s.Padding(0, 4)).Children(func() { ui.Text(a.tr("×")) })
					})
				})
			})
			ui.Button("+").Label(a.tr("新建请求")).Tooltip(a.tr("新建请求")).OnClick(a.addRequestTab)
			a.environmentPicker()
			ui.Button("⚙").Label(a.tr("环境设置")).Style(flatButton).OnClick(func() { a.page.Set("environments") })
		})
		ui.Divider()
		ui.Dynamic(func() {
			d := a.activeTab.Get()
			if d != nil {
				if d.CollectionSettingsID != "" {
					a.collectionSettingsPanel()
					return
				}
				a.requestEditor(d)
			} else {
				ui.PrimaryButton(a.tr("新建请求")).OnClick(a.addRequestTab)
			}
		})
	})
}

func (a *app) selectRequestTab(d *requestDraft) {
	if d == nil {
		return
	}
	for index, item := range a.tabs.Peek() {
		if item.ID == d.ID {
			collectionKey := ""
			if item.CollectionSettingsID != "" {
				a.loadCollectionSettings(item.CollectionSettingsID)
				collectionKey = item.CollectionSettingsID + "/collection:" + item.CollectionSettingsID
			} else {
				a.settingsCollection.Set("")
			}
			a.clientDrawer.Set(false)
			a.requestTabIndex.Set(index)
			a.activeTab.Set(item)
			if item.CollectionSettingsID == "" && item.SavedID != "" {
				collectionKey = item.CollectionID.Peek() + "/request:" + item.SavedID
			}
			a.collectionTreeSelection.Set(collectionKey)
			return
		}
	}
}

func (a *app) requestTabMenu(m *ui.Menu, d *requestDraft) {
	rows := a.tabs.Peek()
	i := slices.Index(rows, d)
	if i < 0 {
		return
	}
	item := func(label, mode string, disabled bool) {
		m.Item(a.tr(label)).Disabled(disabled).OnClick(func() { a.closeRequestTabs(d, mode) })
	}
	item("关闭标签页", "one", false)
	item("关闭其他标签页", "others", len(rows) == 1)
	item("关闭左侧标签页", "left", i == 0)
	item("关闭右侧标签页", "right", i == len(rows)-1)
	m.Separator()
	item("关闭全部标签页", "all", false)
}

func (a *app) closeRequestTabs(d *requestDraft, mode string) {
	rows := a.tabs.Peek()
	i := slices.Index(rows, d)
	if i < 0 {
		return
	}
	active := a.activeTab.Peek()
	kept := make([]*requestDraft, 0, len(rows))
	for j, row := range rows {
		if mode == "all" || mode == "one" && j == i || mode == "others" && j != i || mode == "left" && j < i || mode == "right" && j > i {
			a.cancelRequest(row)
		} else {
			kept = append(kept, row)
		}
	}
	if len(kept) == 0 {
		a.tabs.Set(kept)
		a.activeTab.Set(nil)
		a.settingsCollection.Set("")
		a.collectionTreeSelection.Set("")
		a.requestTabIndex.Set(0)
		return
	}
	if !slices.Contains(kept, active) {
		active = d
		if !slices.Contains(kept, d) {
			active = kept[min(i, len(kept)-1)]
		}
	}
	a.tabs.Set(kept)
	a.selectRequestTab(active)
}

func (a *app) removeCollectionSettingsTabs(collectionID string) {
	rows := a.tabs.Peek()
	active := a.activeTab.Peek()
	activeIndex := slices.Index(rows, active)
	kept := make([]*requestDraft, 0, len(rows))
	for _, row := range rows {
		if row.CollectionSettingsID != collectionID {
			kept = append(kept, row)
		}
	}
	if len(kept) == len(rows) {
		return
	}
	a.tabs.Set(kept)
	if slices.Contains(kept, active) {
		a.selectRequestTab(active)
		return
	}
	if len(kept) == 0 {
		a.activeTab.Set(nil)
		a.requestTabIndex.Set(0)
		a.settingsCollection.Set("")
		a.collectionTreeSelection.Set("")
		return
	}
	a.selectRequestTab(kept[min(max(activeIndex, 0), len(kept)-1)])
}
