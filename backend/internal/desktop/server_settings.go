package desktop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) settingsView() {
	ui.ScrollView().Style(field, s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(field, s.MaxWidth(760), s.Padding(18), s.Gap(18)).Children(func() {
			ui.Fieldset(a.tr("服务连接"), func() {
				ui.Column().Style(panel).Children(func() {
					ui.Row().Style(actionRow).Children(func() {
						ui.Text(a.tr("后端 API 地址")).Style(s.FontWeight(s.Medium))
						ui.Spacer()
						ui.Text(func() string {
							a.knownServers.Get()
							return a.tr("当前服务") + " · " + a.server
						}).Style(s.MinWidth(0), s.SingleLine(true), s.TextColor(s.Palette.TextMuted)).TooltipTruncated()
					})
					ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
						ui.TextInput(a.serverDraft).Placeholder(a.tr("http://127.0.0.1:3000")).Style(s.Grow(1))
						ui.PrimaryButton(a.tr("连接")).OnClick(a.connectServer)
						ui.Button(a.tr("本机服务")).Disabled(func() bool { return a.localServer == "" }).OnClick(a.connectLocal)
					})
					ui.Show(func() bool { return len(a.knownServers.Get()) > 0 }, func() { ui.Divider(); ui.Text(a.tr("已保存的服务")).Style(s.FontWeight(s.Medium)) })
					ui.For(a.knownServers, func(server string) string { return server }, func(server string) {
						ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))).Children(func() {
							ui.Text(server).Style(flexible, s.SingleLine(true), s.Font("monospace")).TooltipTruncated()
							ui.Button(a.tr("连接")).OnClick(func() { a.serverDraft.Set(server); a.connectServer() })
							ui.Button(a.tr("移除")).Disabled(func() bool { a.knownServers.Get(); return a.server == server }).OnClick(func() { a.removeServer(server) })
						})
					})
				})
			})
		})
	})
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
	var saved []string
	if raw, err := os.ReadFile(a.serverPath + ".servers"); err == nil {
		_ = json.Unmarshal(raw, &saved)
	}
	servers := make([]string, 0, len(saved)+1)
	for _, candidate := range saved {
		address, err := normalize(candidate)
		if err == nil && address != a.localServer && !slices.Contains(servers, address) {
			servers = append(servers, address)
		}
	}
	if a.server != "" && a.server != a.localServer && !slices.Contains(servers, a.server) {
		servers = append(servers, a.server)
	}
	a.knownServers.Set(servers)
	a.serverDraft.Set(a.server)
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
	servers := a.knownServers.Peek()
	if a.server != "" && a.server != a.localServer && !slices.Contains(servers, a.server) {
		servers = append(slices.Clone(servers), a.server)
	}
	raw, err := json.Marshal(servers)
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
	if err := a.saveServerSettings(); err != nil {
		a.message.Set(err.Error())
		return
	}
	a.message.Set(a.tr("已切换至本机服务"))
	a.switchOpenTabs(a.server, a.selected.Peek())
	a.loadPreferences()
	a.refreshProjects()
}

func (a *app) removeServer(address string) {
	servers := slices.DeleteFunc(slices.Clone(a.knownServers.Peek()), func(value string) bool { return value == address })
	a.knownServers.Set(servers)
	if err := a.saveServerSettings(); err != nil {
		a.message.Set(err.Error())
		return
	}
	a.message.Set(a.tr("服务器地址已移除"))
}
