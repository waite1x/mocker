package desktop

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
)

func (a *app) settingsView() {
	ui.ScrollView().Style(field, s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(field, s.MaxWidth(900), s.Padding(18), s.Gap(18)).Children(func() {
			ui.Fieldset(a.tr("外观与语言"), func() {
				ui.Column().Style(panel).Children(func() {
					ui.Row().Style(actionRow, s.Justify(s.SpaceBetween)).Children(func() {
						ui.Text(a.tr("显示模式")).Style(s.Width(120), s.MinWidth(100), s.FontWeight(s.Medium))
						ui.Spacer()
						ui.SelectNamed(a.theme, []string{"system", "light", "dark"}, a.option).Style(s.Width(220)).OnChange(func() { a.savePreference("theme", a.theme.Peek()) })
					})
					ui.Row().Style(actionRow, s.Justify(s.SpaceBetween)).Children(func() {
						ui.Text(a.tr("主题色")).Style(s.Width(120), s.MinWidth(100), s.FontWeight(s.Medium))
						ui.Spacer()
						ui.Row().Style(s.Of(s.Width(220), s.Gap(8), s.Align(s.Center), s.Justify(s.End))).Children(func() {
							a.accentSettings()
							ui.Text(a.accent.Get()).Style(s.Font("monospace"), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.End))
						})
					})
					ui.Row().Style(actionRow, s.Justify(s.SpaceBetween)).Children(func() {
						ui.Text(a.tr("语言")).Style(s.Width(120), s.MinWidth(100), s.FontWeight(s.Medium))
						ui.Spacer()
						ui.SelectNamed(a.locale, []string{"zh-CN", "zh-TW", "en"}, a.option).Style(s.Width(220)).OnChange(func() { a.savePreference("locale", a.locale.Peek()) })
					})
				})
			})
			ui.Fieldset(a.tr("服务连接"), func() {
				ui.Column().Style(panel).Children(func() {
					ui.Row().Style(actionRow).Children(func() {
						ui.Text(a.tr("远程服务器")).Style(s.FontWeight(s.Medium))
						ui.Spacer()
						ui.Text(func() string {
							return a.tr("当前服务") + " · " + a.serverCurrent.Get()
						}).Style(s.MinWidth(0), s.SingleLine(true), s.TextColor(s.Palette.TextMuted)).TooltipTruncated()
						ui.PrimaryButton(a.tr("添加服务器")).OnClick(a.addServerEntry)
					})
					ui.DynamicOn(func() string {
						rows := a.serverRows()
						parts := []string{a.serverCurrent.Get()}
						for _, row := range rows {
							parts = append(parts, row.ID)
						}
						return strings.Join(parts, "\x00")
					}, func(string) {
						ui.Table(a.serverRows(), func(row *serverEntry) string { return row.ID }, []ui.TableColumn{
							{Title: a.tr("名称"), Width: 180}, {Title: a.tr("服务器地址")}, {Title: a.tr("状态"), Width: 110}, {Title: a.tr("操作"), Width: 220, Fixed: true},
						}, func(row *serverEntry, col int) {
							switch col {
							case 0:
								if row.Builtin {
									ui.Text(a.tr("本应用服务"))
								} else {
									ui.TextInput(row.Name).Placeholder(a.tr("服务器名称")).Style(tableControl)
								}
							case 1:
								if row.Builtin {
									ui.Text(row.Address.Get()).Style(s.Font("monospace"))
								} else {
									ui.TextInput(row.Address).Placeholder(a.tr("https://api.example.com")).Style(tableControl, s.Font("monospace"))
								}
							case 2:
								ui.DynamicOn(func() string { return row.Address.Get() + "\x00" + a.serverCurrent.Get() }, func(string) {
									if row.Address.Peek() == a.serverCurrent.Peek() {
										ui.Text(a.tr("当前连接")).Style(s.TextColor(s.Palette.Accent), s.FontWeight(s.Medium))
									} else if row.Builtin {
										ui.Text(a.tr("本机"))
									} else {
										ui.Text(a.tr("未连接")).Style(s.TextColor(s.Palette.TextMuted))
									}
								})
							case 3:
								ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
									if !row.Builtin {
										ui.Button(a.tr("保存")).OnClick(func() { a.saveServerEntry(row) })
									}
									ui.Button(a.tr("连接")).OnClick(func() {
										if row.Builtin {
											a.connectLocal()
										} else {
											a.serverDraft.Set(row.Address.Peek())
											a.connectServer()
										}
									})
									if !row.Builtin {
										ui.Button(a.tr("删除")).OnClick(func() { a.deleteServerEntry(row) })
									}
								})
							}
						}).RowHeight(editableTableRowHeight).Style(field, tableContentHeight(func() int {
							count := len(a.serverEntries.Get())
							if a.localServer != "" {
								count++
							}
							return count
						}))
					})
				})
			})
		})
	})
}

type savedServer struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func (a *app) serverRows() []*serverEntry {
	a.knownServers.Get()
	rows := make([]*serverEntry, 0, len(a.serverEntries.Get())+1)
	if a.localServer != "" {
		rows = append(rows, &serverEntry{ID: "builtin-local", Name: ui.NewSignal(a.tr("本应用服务")), Address: ui.NewSignal(a.localServer), Builtin: true})
	}
	return append(rows, a.serverEntries.Get()...)
}

func (a *app) addServerEntry() {
	rows := slices.Clone(a.serverEntries.Peek())
	rows = append(rows, &serverEntry{ID: uuid.NewString(), Name: ui.NewSignal(""), Address: ui.NewSignal("")})
	a.serverEntries.Set(rows)
}

func (a *app) saveServerEntry(row *serverEntry) {
	address, err := normalize(row.Address.Peek())
	if err != nil {
		a.message.Set(err.Error())
		return
	}
	if address == a.localServer {
		a.message.Set(a.tr("该地址由本应用管理"))
		return
	}
	for _, existing := range a.serverEntries.Peek() {
		existingAddress, existingErr := normalize(existing.Address.Peek())
		if existing.ID != row.ID && existingErr == nil && existingAddress == address {
			a.message.Set(a.tr("服务器地址已存在"))
			return
		}
	}
	row.Address.Set(address)
	name := strings.TrimSpace(row.Name.Peek())
	if name == "" {
		name = defaultServerName(address)
	}
	row.Name.Set(name)
	if err := a.saveServerSettings(); err != nil {
		a.message.Set(err.Error())
		return
	}
	a.message.Set(a.tr("服务器配置已保存"))
}

func (a *app) deleteServerEntry(row *serverEntry) {
	if row.Builtin {
		return
	}
	if row.Address.Peek() == a.serverCurrent.Peek() && a.localServer == "" {
		a.message.Set(a.tr("请先连接其他服务器再删除"))
		return
	}
	a.serverEntries.Set(slices.DeleteFunc(slices.Clone(a.serverEntries.Peek()), func(entry *serverEntry) bool { return entry.ID == row.ID }))
	if row.Address.Peek() == a.serverCurrent.Peek() && a.localServer != "" {
		a.connectLocal()
		a.message.Set(a.tr("服务器已删除"))
		return
	}
	if err := a.saveServerSettings(); err != nil {
		a.message.Set(err.Error())
		return
	}
	a.message.Set(a.tr("服务器已删除"))
}

func defaultServerName(address string) string {
	parsed, err := url.Parse(address)
	if err == nil && parsed.Hostname() != "" {
		return parsed.Hostname()
	}
	return address
}

func (a *app) applyPreferences(values map[string]any) {
	locale := text(values, "locale")
	if locale != "zh-CN" && locale != "zh-TW" && locale != "en" {
		locale = ""
	}
	theme := text(values, "theme")
	if theme != "light" && theme != "dark" {
		theme = "system"
	}
	a.locale.Set(locale)
	a.theme.Set(theme)
	accent := a.accent.Peek()
	if value, ok := values["accent"]; ok {
		if normalized := normalizeHex(text(map[string]any{"accent": value}, "accent")); normalized != "" {
			accent = normalized
		}
	}
	a.accent.Set(accent)
	a.accentDraft.Set(accent)
	a.accentColor.Set(s.Hex(accent))
	mygo.App.SetLocale(locale)
	switch theme {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
	if mygo.App.IsReady() {
		a.applyWindowTheme()
	}
}

func (a *app) applyServerSettings(values map[string]any) {
	a.applyPreferences(values)
	activeID := text(values, "active-project")
	if containsProject(a.projects.Peek(), activeID) {
		a.selected.Set(activeID)
		return
	}
	if a.selected.Peek() == "" && len(a.projects.Peek()) > 0 {
		activeID = a.projects.Peek()[0].ID
		a.selected.Set(activeID)
	}
	if activeID != "" {
		a.saveActiveProject(activeID)
	}
}

func (a *app) saveActiveProject(id string) {
	if id == "" {
		return
	}
	input := map[string]string{"value": id}
	if mygo.App.IsReady() {
		a.async("PUT", "/settings/active-project", input, func(_ map[string]any, err error) {
			if err != nil {
				a.message.Set(err.Error())
			}
		})
		return
	}
	server := a.server
	go func() { _, _ = request(server, "PUT", "/settings/active-project", input) }()
}

func (a *app) savePreference(key, value string) {
	a.async("PUT", "/settings/"+key, map[string]string{"value": value}, func(_ map[string]any, err error) {
		if err != nil {
			a.message.Set(err.Error())
			return
		}
		values := map[string]any{"locale": a.locale.Peek(), "theme": a.theme.Peek(), "accent": a.accent.Peek()}
		values[key] = value
		a.applyPreferences(values)
		a.message.Set(a.tr(""))
	})
}

func (a *app) loadPreferences() {
	a.async("GET", "/settings", nil, func(result map[string]any, err error) {
		if err != nil {
			a.message.Set(err.Error())
			return
		}
		if values, ok := result["data"].(map[string]any); ok {
			a.applyServerSettings(values)
		}
	})
}

func (a *app) loadServerSettings() {
	if a.serverPath == "" {
		return
	}
	if raw, err := os.ReadFile(a.serverPath); err == nil {
		if address, normalizeErr := normalize(string(raw)); normalizeErr == nil && address != a.localServer {
			a.server = address
		}
	}
	if raw, err := os.ReadFile(a.serverPath + ".accent"); err == nil {
		if color := normalizeHex(string(raw)); color != "" {
			a.accent.Set(color)
			a.accentDraft.Set(color)
			a.accentColor.Set(s.Hex(color))
		}
	}
	var saved []json.RawMessage
	if raw, err := os.ReadFile(a.serverPath + ".servers"); err == nil {
		_ = json.Unmarshal(raw, &saved)
	}
	servers := make([]string, 0, len(saved)+1)
	entries := make([]*serverEntry, 0, len(saved)+1)
	for _, rawServer := range saved {
		candidate := ""
		name := ""
		if len(rawServer) > 0 && rawServer[0] == '"' {
			_ = json.Unmarshal(rawServer, &candidate)
		} else {
			var item savedServer
			if json.Unmarshal(rawServer, &item) == nil {
				candidate, name = item.URL, item.Name
			}
		}
		address, err := normalize(candidate)
		if err == nil && address != a.localServer && !slices.Contains(servers, address) {
			servers = append(servers, address)
			if strings.TrimSpace(name) == "" {
				name = defaultServerName(address)
			}
			entries = append(entries, &serverEntry{ID: uuid.NewString(), Name: ui.NewSignal(name), Address: ui.NewSignal(address)})
		}
	}
	if a.server != "" && a.server != a.localServer && !slices.Contains(servers, a.server) {
		servers = append(servers, a.server)
		entries = append(entries, &serverEntry{ID: uuid.NewString(), Name: ui.NewSignal(defaultServerName(a.server)), Address: ui.NewSignal(a.server)})
	}
	a.knownServers.Set(servers)
	a.serverEntries.Set(entries)
	a.serverDraft.Set(a.server)
	a.serverCurrent.Set(a.server)
}

func (a *app) saveServerSettings() error {
	if a.serverPath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(a.serverPath), 0o700); err != nil {
		return err
	}
	active := a.server
	if active == a.localServer {
		active = ""
	}
	if err := os.WriteFile(a.serverPath, []byte(active), 0o600); err != nil {
		return err
	}
	entries := a.serverEntries.Peek()
	servers := make([]string, 0, len(entries)+1)
	saved := make([]savedServer, 0, len(entries)+1)
	for _, entry := range entries {
		address, normalizeErr := normalize(entry.Address.Peek())
		if normalizeErr != nil || address == a.localServer {
			continue
		}
		if slices.Contains(servers, address) {
			continue
		}
		name := strings.TrimSpace(entry.Name.Peek())
		if name == "" {
			name = defaultServerName(address)
		}
		entry.Address.Set(address)
		entry.Name.Set(name)
		servers = append(servers, address)
		saved = append(saved, savedServer{Name: name, URL: address})
	}
	raw, err := json.Marshal(saved)
	if err != nil {
		return err
	}
	if err := os.WriteFile(a.serverPath+".servers", raw, 0o600); err != nil {
		return err
	}
	a.knownServers.Set(servers)
	return nil
}

func (a *app) connectLocal() {
	if a.localServer == "" {
		a.message.Set(a.tr("本机服务尚未启动"))
		return
	}
	a.saveOpenTabsFor(a.server, a.selected.Peek())
	a.server = a.localServer
	a.serverDraft.Set(a.localServer)
	a.serverCurrent.Set(a.localServer)
	if err := a.saveServerSettings(); err != nil {
		a.message.Set(err.Error())
		return
	}
	a.message.Set(a.tr("已切换至本机服务"))
	a.switchOpenTabs(a.server, a.selected.Peek())
	a.loadPreferences()
	a.refreshProjects()
}
