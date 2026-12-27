package desktop

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

func (w *workspace) loadServers() {
	raw, _ := os.ReadFile(w.config)
	w.address = strings.TrimSpace(string(raw))
	if w.address == "" {
		w.address = w.local
	}

	data, _ := os.ReadFile(w.config + ".servers")
	var saved []string
	_ = json.Unmarshal(data, &saved)
	w.servers = nil
	for _, item := range append(saved, w.address) {
		if addr, err := normalize(item); err == nil && addr != w.local && !slices.Contains(w.servers, addr) {
			w.servers = append(w.servers, addr)
		}
	}
}

// Keep the original active-address file readable by older desktop builds.
func (w *workspace) rememberServer(target string) error {
	servers := w.servers
	if target == w.local {
		target = ""
	} else if !slices.Contains(w.servers, target) {
		servers = append(servers, target)
	}
	if err := w.saveServers(servers); err != nil {
		return err
	}
	if w.config == "" {
		return nil
	}
	return os.WriteFile(w.config, []byte(target), 0600)
}

func (w *workspace) saveServers(servers []string) error {
	if w.config != "" {
		if err := os.MkdirAll(filepath.Dir(w.config), 0700); err != nil {
			return err
		}
		data, err := json.Marshal(servers)
		if err != nil {
			return err
		}
		if err = os.WriteFile(w.config+".servers", data, 0600); err != nil {
			return err
		}
	}
	w.servers = servers
	return nil
}

func (w *workspace) serverKind(addr string) string {
	if addr == "" {
		return tr("未连接")
	}
	if addr == w.local {
		return tr("本机服务")
	}
	return tr("远程服务")
}

func (w *workspace) serverFooter() node {
	return core.Dynamic(func(*core.Scope) node {
		w.tick.Get()
		return core.View{TestID: "sidebar-server", Style: core.Style{Borders: core.Edges{Top: 1}, BorderColors: core.EdgeColors{Top: core.ColorBorder}, Padding: core.All(12), Gap: 4}, Children: []node{
			core.Text{Content: w.serverKind(w.server), Style: ui.TypeCaption.Merge(core.Style{Color: core.ColorTextMuted})},
			core.Text{TestID: "sidebar-service-url", Content: w.server, Style: ui.TypeCaption},
		}}
	})
}

func (w *workspace) saveServer(old, raw string) {
	addr, err := normalize(raw)
	if err != nil {
		w.message.Set(err.Error())
		return
	}
	// Only remove the API suffix from the path, never from a host named "api".
	if u, _ := url.Parse(addr); strings.HasSuffix(u.EscapedPath(), "/api") {
		addr = strings.TrimSuffix(addr, "/api")
	}
	if addr == w.local || (old != addr && slices.Contains(w.servers, addr)) {
		w.message.Set(tr("该服务器已存在"))
		return
	}
	servers := slices.Clone(w.servers)
	if old == "" {
		servers = append(servers, addr)
	} else {
		i := slices.Index(servers, old)
		if i < 0 {
			return
		}
		if addr != old && (old == w.server || old == w.address) {
			// Validate changes to the active address before replacing the saved connection.
			w.connectServer(addr, old)
			return
		}
		servers[i] = addr
	}
	if err = w.saveServers(servers); err != nil {
		w.message.Set(err.Error())
		return
	}
	if old == "" {
		w.newServer = ""
	} else {
		w.editingServer, w.serverDraft = "", ""
	}
	w.message.Set("")
	w.redraw()
}

func (w *workspace) removeServer(addr string) {
	i := slices.Index(w.servers, addr)
	if i < 0 || addr == w.server {
		return
	}
	if w.address == addr {
		if err := w.rememberServer(w.local); err != nil {
			w.message.Set(err.Error())
			return
		}
		w.address = w.local
	}
	if err := w.saveServers(slices.Delete(slices.Clone(w.servers), i, i+1)); err != nil {
		w.message.Set(err.Error())
		return
	}
	w.redraw()
}

func (w *workspace) serverSettings(cx *core.Scope) []node {
	var rows [][]node
	addRow := func(addr, id string) {
		kind := label(w.serverKind(addr))
		if addr == w.editingServer {
			rows = append(rows, []node{kind, fieldWithID(cx, &w.serverDraft, "https://example.com/api", false, "server-edit-address"), row(
				ui.Button{TestID: "server-edit-save", Text: tr("保存"), OnPress: func() { w.saveServer(addr, w.serverDraft) }},
				ui.Button{TestID: "server-edit-cancel", Variant: ui.ButtonGhost, Text: tr("取消"), OnPress: func() { w.cancelOperation(); w.message.Set(""); w.editingServer, w.serverDraft = "", ""; w.redraw() }},
			)})
			return
		}
		var items []node
		var actions []node
		if addr == w.server {
			actions = append(actions, label(tr("当前服务")))
		} else {
			items = append(items, ui.MenuItem{Text: tr("设为当前服务器"), OnSelect: func() { w.connect(addr) }})
		}
		if addr != w.local {
			items = append(items, ui.MenuItem{Text: tr("编辑"), OnSelect: func() { w.editingServer, w.serverDraft = addr, addr+"/api"; w.redraw() }})
			if addr != w.server {
				items = append(items, ui.MenuItem{Text: tr("删除"), OnSelect: func() {
					w.confirmPrompt(fmt.Sprintf(tr("从本机移除服务器地址 %s？"), addr), func() { w.removeServer(addr) })
				}})
			}
		}
		if len(items) > 0 {
			actions = append(actions, ui.Menu{TestID: id, Placement: core.PlaceBottom, Label: tr("操作"), Trigger: ui.Button{Variant: ui.ButtonGhost, Icon: lucide.Ellipsis, Label: tr("操作")}, Children: items})
		}
		rows = append(rows, []node{kind, label(addr + "/api"), core.Dynamic(func(*core.Scope) node {
			if w.connectingServer.Get() == addr {
				return row(label(tr("正在连接…")), btn(tr("取消"), func() { w.cancelOperation(); w.message.Set("") }))
			}
			return row(actions...)
		})})
	}
	if w.local != "" {
		addRow(w.local, "server-menu-local")
	}
	for i, addr := range w.servers {
		addRow(addr, fmt.Sprintf("server-menu-%d", i))
	}
	rows = append(rows, []node{label(tr("远程服务")), fieldWithID(cx, &w.newServer, "https://example.com/api", false, "server-address"), ui.Button{TestID: "server-add", Text: tr("添加服务器"), OnPress: func() { w.saveServer("", w.newServer) }}})
	return []node{core.Text{Content: tr("后端 API"), Style: ui.TypeHeading},
		formTable("server-table", "后端 API", []tableColumn{{"类型", 120}, {"后端 API", 0}, {"操作", 180}}, rows),
		core.Text{Content: tr("API 地址 · 包含 Web 子路径，末尾 /api 可省略"), Style: ui.TypeCaption}}
}
