package desktop

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/waite1x/mocker/internal/application"
)

type node = core.Node
type workspace struct {
	projects                       []object
	folded                         map[string]bool
	prefs                          preferences
	hostLocale                     string
	localeSignal                   *core.Signal[string]
	collapsed                      map[savedNode]bool
	treeKnown                      map[string]bool
	history                        historyFilter
	cx                             *core.Scope
	tick                           *core.Signal[int]
	detailTick                     *core.Signal[int]
	listTick                       *core.Signal[int]
	sendTick                       *core.Signal[int]
	loadingMockKey                 string
	message                        *core.Signal[string]
	cancel                         context.CancelFunc
	seq                            int
	sendCancels                    map[*composer]context.CancelFunc
	historyMu                      sync.Mutex
	local, server, address, config string
	mockPrefix                     string
	project, name, page            string
	treeKnownInitialized           bool
	httpPanel                      string
	httpPanelWidth                 core.Points
	compactLibraryOpen             bool
	selectedLogID                  string
	stopLogSearch                  func() bool
	requestPanelWidth              core.Points
	mockTreeWidth                  core.Points
	environmentWidth               core.Points
	pendingWrite                   *workspaceWrite
	treeDetailKey                  string
	treeSelectAfterRefresh         string
	clientHistoryFilter            historyFilter
	clientHistoryPage              int
	treeFilterOpen                 bool
	search, method, status         string
	historyPage                    int
	selected                       map[string]bool
	number                         int
	data                           object
	folders                        []object
	detail                         func(*core.Scope) node
	nameDialogOpen                 *core.Signal[bool]
	nameDialogTitle                string
	nameDialogValue                string
	nameDialogSave                 func(string)
	nameDialogValidate             func(string) string
	nameDialogError                *core.Signal[string]
	nameDialogBusy                 *core.Signal[bool]
	confirmDialogOpen              *core.Signal[bool]
	confirmDialogTitle             string
	confirmDialogSave              func()
	treeSelection                  *ui.Selection
	collectionSelection            *ui.Selection
	selectedCollectionID           string
	collectionTreeData             libraryData
	tabs                           []*composer
	active                         *composer
}

func Run() {
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	if filepath.Base(dir) == "MacOS" {
		dir = filepath.Clean(filepath.Join(dir, "../../.."))
	}
	if _, err := os.Stat(filepath.Join(dir, "portable")); err == nil {
		if err = os.Chdir(dir); err != nil {
			panic(err)
		}
	}
	if os.Getenv("REQMOCKER_HOST") == "" {
		os.Setenv("REQMOCKER_HOST", "127.0.0.1")
	}
	app, err := application.StartDesktop(nil)
	if err == nil {
		defer app.Close()
	}
	w := &workspace{config: filepath.Join("data", "desktop-server"), page: "projects", number: 1, httpPanel: "collections", httpPanelWidth: 288, requestPanelWidth: 420, mockTreeWidth: 320, clientHistoryFilter: defaultHistoryFilter(), clientHistoryPage: 1}
	if err == nil {
		c := app.Config
		host := c.Hostname
		if host == "0.0.0.0" {
			host = "127.0.0.1"
		} else if host == "::" {
			host = "::1"
		}
		w.local = "http://" + net.JoinHostPort(host, c.Port) + strings.TrimRight(c.BasePath, "/")
		w.config = filepath.Join(filepath.Dir(c.DatabasePath), "desktop-server")
	}
	b, _ := os.ReadFile(w.config)
	w.address = strings.TrimSpace(string(b))
	if w.address == "" {
		w.address = w.local
	}
	nsgo.Run(func(app *core.Scope) {
		desktop.OpenWindow(app, desktop.WindowOptions{Title: "ReqMocker"}, func(cx *core.Scope) node {
			w.cx = cx
			w.hostLocale = hostLanguage(cx.Env().Locale())
			w.applyPreferences(nil)
			w.tick = core.NewSignal(cx, 0)
			w.message = core.NewSignal(cx, "")
			if err != nil {
				w.page = "server"
				w.message.Set(err.Error())
			} else {
				w.connect(w.address)
			}
			return w.shell(cx)
		})
	}, nsgo.WindowSize(1240, 820))
	w.stop()
	if e := w.persistTabs(); e != nil {
		log.Print(e)
	}
	if w.cancel != nil {
		w.cancel()
	}
}

func (w *workspace) redraw() { w.tick.Update(func(i int) int { return i + 1 }) }

func (w *workspace) redrawList() {
	if (w.page == "client" || w.page == "tree") && w.listTick != nil {
		w.listTick.Update(func(i int) int { return i + 1 })
		return
	}
	w.redraw()
}

func localView(cx *core.Scope, render func(*core.Scope, func()) node) node {
	revision := core.NewSignal(cx, 0)
	refresh := func() { revision.Update(func(i int) int { return i + 1 }) }
	return core.Dynamic(func(cx *core.Scope) node { revision.Get(); return render(cx, refresh) })
}

func (w *workspace) redrawDetail() {
	if (w.page == "tree" || w.page == "client") && w.detailTick != nil {
		w.detailTick.Update(func(i int) int { return i + 1 })
		return
	}
	w.redraw()
}

func (w *workspace) stop() {
	w.cancelOperation()
	for c, cancel := range w.sendCancels {
		c.sendSeq++
		cancel()
		c.sendCancel = nil
		c.sending = false
	}
	w.sendCancels = nil
}

func (w *workspace) cancelOperation() {
	if w.stopLogSearch != nil {
		w.stopLogSearch()
		w.stopLogSearch = nil
	}
	w.seq++
	w.loadingMockKey = ""
	if w.cancel != nil {
		w.cancel()
	}
}

func (w *workspace) run(fn func(context.Context) (object, error), done func(object)) {
	w.runOperation("", fn, func(result object) {
		done(result)
		w.redraw()
	})
}

func (w *workspace) runOperation(mockKey string, fn func(context.Context) (object, error), done func(object)) {
	w.cancelOperation()
	w.loadingMockKey = mockKey
	id := w.seq
	ctx, cancel := context.WithCancel(context.Background())
	w.cancel = cancel
	if mockKey == "" {
		w.message.Set(tr("正在连接…"))
	} else {
		w.message.Set("")
	}
	go func() {
		result, err := fn(ctx)
		w.cx.Post(func() {
			if id != w.seq {
				return
			}
			w.loadingMockKey = ""
			if mockKey != "" && (w.page != "tree" || w.selectedMockKey() != mockKey) {
				return
			}
			if mockKey == "" {
				w.message.Set("")
			}
			if err != nil {
				w.message.Set(err.Error())
				if mockKey != "" {
					w.treeDetailKey = mockKey
					w.detail = nil
					w.redrawDetail()
				}
				return
			}
			done(result)
		})
	}()
}

func (w *workspace) api(method, path string, input any, done func(object)) {
	if w.afterWorkspaceWrite(func() { w.api(method, path, input, done) }) {
		return
	}
	server := w.server
	// Editors remain live while HTTP runs. Snapshot slices and maps before leaving the UI goroutine.
	if input != nil {
		raw, err := json.Marshal(input)
		if err != nil {
			w.message.Set(err.Error())
			return
		}
		input = json.RawMessage(raw)
	}
	w.run(func(ctx context.Context) (object, error) { return call(ctx, server, method, path, input) }, done)
}

func (w *workspace) connect(raw string) {
	target, e := normalize(raw)
	if e != nil {
		w.message.Set(e.Error())
		return
	}
	w.run(func(ctx context.Context) (object, error) { return loadStartup(ctx, target) }, func(o object) {
		w.selectProject("", "")
		w.server = target
		w.address = target
		w.page = "projects"
		w.data = o["projects"].(object)
		w.projects = list(w.data["data"])
		w.mockPrefix = str(w.data, "mockPrefix")
		w.applyPreferences(o["settings"].(object))
		chosen := o["selected"].(object)
		w.selectProject(str(chosen, "id"), str(chosen, "name"))
		w.page = "projects"
		if str(chosen, "id") != "" {
			w.page = "tree"
		}
		w.detail = nil
		saved := target
		if target == w.local {
			saved = ""
		}
		if err := os.MkdirAll(filepath.Dir(w.config), 0700); err != nil {
			w.message.Set(err.Error())
		} else if err = os.WriteFile(w.config, []byte(saved), 0600); err != nil {
			w.message.Set(err.Error())
		}
		if w.page == "tree" {
			w.refresh()
		}
	})
}

func (w *workspace) selectProject(id, name string) {
	if w.project == id {
		w.name = name
		return
	}
	if err := w.persistTabs(); err != nil {
		log.Print(err)
	}
	w.folded = nil
	w.collapsed = nil
	w.treeSelection = nil
	w.treeDetailKey = ""
	w.treeSelectAfterRefresh = ""
	w.treeKnownInitialized = false
	w.treeKnown = nil
	w.collectionSelection = nil
	w.collectionTreeData = nil
	w.selectedCollectionID = ""
	w.historyPage = 1
	w.project = id
	w.name = name
	w.tabs = nil
	w.active = nil
	if err := w.restoreTabs(); err != nil {
		log.Print(err)
	}
}

func (w *workspace) base() string { return "/projects/" + url.PathEscape(w.project) }

func (w *workspace) open(page string) {
	if w.afterWorkspaceWrite(func() { w.open(page) }) {
		return
	}
	w.cancelOperation()
	w.message.Set("")
	w.page = page
	if page != "tree" {
		w.treeSelection = nil
		w.treeDetailKey = ""
		w.treeSelectAfterRefresh = ""
	}
	if page != "requests" {
		w.collectionSelection = nil
	}
	w.history = defaultHistoryFilter()
	w.treeFilterOpen = false
	w.historyPage = 1
	w.search = ""
	w.method = ""
	w.status = ""
	w.number = 1
	w.selected = map[string]bool{}
	w.data = nil
	w.folders = nil
	w.detail = nil
	if page != "projects" && page != "server" && page != "preferences" && page != "help" && w.project == "" {
		w.page = "projects"
	}
	w.redraw()
	w.refresh()
}

func (w *workspace) openClientPanel(panel string) {
	if panel == "collections" || panel == "history" {
		w.httpPanel = panel
	}
	w.open("client")
}

func (w *workspace) refresh() {
	if w.page == "preferences" {
		if w.server != "" {
			w.api("GET", "/settings", nil, func(o object) { settings, _ := o["data"].(object); w.applyPreferences(settings) })
		}
		return
	}
	if w.page == "server" || w.page == "help" {
		return
	}
	path := w.base() + "/" + w.page
	switch w.page {
	case "projects":
		path = "/" + w.page
	case "client", "http-data", "history", "environments":
		path = w.base() + "/http-data"
	case "requests", "endpoints":
		q := url.Values{"search": {w.search}, "method": {w.method}, "page": {fmt.Sprint(w.number)}}
		if w.page == "requests" {
			q.Set("status", w.status)
			q.Set("limit", "25")
		} else {
			q.Set("enabled", w.status)
		}
		path += "?" + q.Encode()
	}
	if w.page == "endpoints" {
		server, foldersPath := w.server, w.base()+"/folders"
		w.run(func(ctx context.Context) (object, error) {
			endpoints, err := call(ctx, server, "GET", path, nil)
			if err != nil {
				return nil, err
			}
			folders, err := call(ctx, server, "GET", foldersPath, nil)
			if err != nil {
				return nil, err
			}
			endpoints["folders"] = folders["data"]
			return endpoints, nil
		}, func(o object) { w.data = o; w.folders = list(o["folders"]) })
		return
	}
	selectAfterRefresh := w.treeSelectAfterRefresh
	w.treeSelectAfterRefresh = ""
	selectedBeforeRefresh := w.selectedMockKey()
	w.api("GET", path, nil, func(o object) {
		w.data = o
		if w.page == "projects" {
			w.projects = list(o["data"])
			w.mockPrefix = str(o, "mockPrefix")
			chosen := lookup(w.projects, w.project)
			if chosen == nil && len(w.projects) > 0 {
				chosen = w.projects[0]
			}
			if id := str(chosen, "id"); id != w.project {
				w.selectProject(id, str(chosen, "name"))
				w.api("PUT", "/settings/active-project", object{"value": id}, func(object) {})
			} else {
				w.name = str(chosen, "name")
			}
		}
		if w.page == "client" {
			if groups, err := decodeLibrary(w.read("collections")); err == nil {
				w.reconcileLibrary(groups)
			}
			envs, _, envErr := w.environments()
			if envErr != nil {
				w.message.Set(envErr.Error())
				return
			}
			if len(envs) == 0 {
				env := environment{ID: uuid.NewString(), Name: "Development", Variables: []pair{}, SendLocation: "server"}
				w.saveEnvs([]environment{env}, env.ID)
				return
			}
			w.syncEnvironment()
		} else if w.page == "environments" {
			w.syncEnvironment()
		}
		if w.page == "environments" {
			envs, active, envErr := w.environments()
			if envErr != nil {
				w.message.Set(envErr.Error())
				return
			}
			if len(envs) == 0 {
				env := defaultEnv()
				w.saveEnvs([]environment{env}, env.ID)
				return
			}
			for _, env := range envs {
				if env.ID == active {
					w.environmentEditor(env)
					break
				}
			}
		}
		if w.page == "tree" {
			tree, _ := o["data"].(object)
			w.syncMockTreeExpansion(tree)
			w.folders = list(tree["folders"])
			if selected := w.selectedMockKey(); selected != selectedBeforeRefresh {
				selectAfterRefresh = ""
			} else if selected != "" && selectAfterRefresh == "" {
				if !slices.ContainsFunc(mockNodes(tree), func(n mockNode) bool { return n.treeKey() == selected }) {
					selectAfterRefresh = "root:"
				}
			}
			if key := selectAfterRefresh; key != "" {
				if key == "root:" {
					w.treeSelection = nil
					w.treeDetailKey = ""
					w.detail = nil
					return
				}
				found := false
				for _, n := range mockNodes(tree) {
					if n.treeKey() != key {
						continue
					}
					found = true
					w.revealMockNode(tree, n)
					if n.kind == "endpoint" || n.kind == "variant" {
						w.openMockNode(n)
					} else {
						w.treeDetailKey = key
						w.detail = nil
						if w.treeSelection != nil {
							w.treeSelection.Set(key)
						}
					}
					break
				}
				if !found {
					w.treeSelection = nil
					w.treeDetailKey = ""
					w.detail = nil
				}
			}
		}
	})
}

func label(s string) node { return core.Text{Content: s, Style: ui.TypeBody} }

func autoButtonStyle() core.Style {
	return core.Style{AlignSelf: core.AlignStart, MaxWidth: core.Pct(100), FlexShrink: core.Shrink(1)}
}

func btn(s string, action func()) node {
	return ui.Button{Variant: ui.ButtonOutline, Style: autoButtonStyle(), Text: s, OnPress: action}
}

func primaryBtn(s string, action func()) node {
	return ui.Button{Style: autoButtonStyle(), Text: s, OnPress: action}
}

func row(nodes ...node) node {
	return core.View{Style: core.Style{Direction: core.Row, Gap: 8, AlignItems: core.AlignCenter}, Children: nodes}
}

func stack(nodes ...node) node {
	return core.View{Style: core.Style{Gap: 10, Padding: core.Edges{Top: 6, Left: 12, Right: 12, Bottom: 12}}, Children: nodes}
}

func scroll(nodes ...node) node {
	return core.Scroll{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0)}, Children: []node{stack(nodes...)}}
}

func field(cx *core.Scope, p *string, hint string, lines bool) node {
	return fieldWithID(cx, p, hint, lines, "")
}

func fieldWithID(cx *core.Scope, p *string, hint string, lines bool, testID string) node {
	if lines {
		return textInput(cx, p, hint, testID, 160)
	}
	return textInput(cx, p, hint, testID, 0)
}

func textInput(cx *core.Scope, p *string, hint, testID string, multilineHeight core.Points) node {
	s := core.NewSignal(cx, *p)
	style := core.Style{}
	lines := multilineHeight > 0
	if lines {
		style.Height = core.Pt(multilineHeight)
	}
	return ui.Input{TestID: testID, Value: s.Get, OnChange: func(v string) { *p = v; s.Set(v) }, Multiline: lines, Placeholder: hint, Style: style}
}

func grow(n node) node {
	return core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0)}, Children: []node{n}}
}

func (w *workspace) shell(cx *core.Scope) node {
	ui.SetAdapt(cx, ui.Adapt{Touch: ui.TouchAuto, Compact: ui.CompactAuto, System: ui.SystemAuto})
	cx.OnKey("mod+r", w.refresh)
	cx.OnKey("escape", func() {
		if w.nameDialogOpen.Get() || w.confirmDialogOpen.Get() {
			return
		}
		if w.detail != nil {
			w.closeDetail()
		}
	})
	cx.OnKey("f1", func() { w.open("help") })
	cx.OnKey("mod+,", func() { w.open("preferences") })
	open := core.NewSignal(cx, true)
	compactOpen := core.NewSignal(cx, false)
	sidebarState := func() *core.Signal[bool] {
		w.tick.Get()
		width := cx.Env().Window().Width
		if width < 860 || (w.page == "client" && width < 1120) {
			return compactOpen
		}
		return open
	}
	sidebarWidth := core.NewSignal(cx, core.Points(210))
	w.detailTick = core.NewSignal(cx, 0)
	w.listTick = core.NewSignal(cx, 0)
	w.sendTick = core.NewSignal(cx, 0)
	w.nameDialogOpen = core.NewSignal(cx, false)
	w.nameDialogError = core.NewSignal(cx, "")
	w.nameDialogBusy = core.NewSignal(cx, false)
	w.confirmDialogOpen = core.NewSignal(cx, false)
	w.localeSignal = core.NewSignal(cx, w.prefs.locale)
	toaster := ui.NewToaster(cx)
	cx.Effect(func() {
		text := w.message.Get()
		if text == "" || text == tr("正在连接…") {
			toaster.Dismiss("workspace-message")
			return
		}
		toaster.Show(ui.ToastContent{ID: "workspace-message", Title: text, OnClose: func() {
			if w.message.GetUntracked() == text {
				w.message.Set("")
			}
		}})
	})
	return core.Dynamic(func(cx *core.Scope) node {
		w.localeSignal.Get()
		sections := []ui.SidebarSection{
			{Title: tr("Mock 服务器"), Collapsible: true, TestID: "sidebar-mock-server", Items: []ui.SidebarItem{
				{ID: "mocks", Text: tr("管理 API"), Icon: lucide.Braces, TestID: "nav-manage-apis"},
				{ID: "requests", Text: tr("请求记录"), Icon: lucide.Activity, TestID: "nav-request-logs"},
			}},
			{Title: tr("HTTP 请求"), Collapsible: true, TestID: "sidebar-http-request", Items: []ui.SidebarItem{
				{ID: "http", Text: tr("发送请求"), Icon: lucide.Send, TestID: "nav-send-request"},
				{ID: "environments", Text: tr("环境设置"), Icon: lucide.Settings2, TestID: "nav-environments"},
			}},
			{Items: []ui.SidebarItem{
				{ID: "projects", Text: tr("项目"), Icon: lucide.Layers, TestID: "nav-projects"},
				{ID: "help", Text: tr("帮助"), Icon: lucide.CircleQuestionMark, TestID: "nav-help"},
			}},
		}
		selectPage := func(id string) {
			compactOpen.Set(false)
			if id == "mocks" {
				id = "tree"
			} else if id == "http" {
				w.openClientPanel("collections")
				return
			}
			w.open(id)
		}
		selectedPage := func() string {
			w.tick.Get()
			switch w.page {
			case "tree", "endpoints":
				return "mocks"
			case "client", "history", "http-data":
				return "http"
			default:
				return w.page
			}
		}
		languageItems := []node{
			ui.MenuItem{Text: "English", Checked: func() bool { return w.prefs.locale == "en" }, OnSelect: func() { w.setPreference("locale", "en") }},
			ui.MenuItem{Text: "简体中文", Checked: func() bool { return w.prefs.locale == "zh-CN" }, OnSelect: func() { w.setPreference("locale", "zh-CN") }},
			ui.MenuItem{Text: "繁體中文", Checked: func() bool { return w.prefs.locale == "zh-TW" }, OnSelect: func() { w.setPreference("locale", "zh-TW") }},
		}
		languageMenu := ui.Menu{Placement: core.PlaceBottom, TestID: "locale-menu", Label: tr("语言"), Trigger: ui.Button{Variant: ui.ButtonGhost, Icon: lucide.Languages, Label: tr("语言")}, Children: languageItems}
		themeIcon := func() *core.SVG {
			switch w.prefs.mode {
			case "dark":
				return lucide.Moon()
			case "system":
				return lucide.Monitor()
			default:
				return lucide.Sun()
			}
		}
		themeItems := []node{
			ui.MenuItem{Text: tr("跟随系统"), Icon: lucide.Monitor, Checked: func() bool { return w.prefs.mode == "system" }, OnSelect: func() { w.setPreference("theme", "system") }},
			ui.MenuItem{Text: tr("浅色"), Icon: lucide.Sun, Checked: func() bool { return w.prefs.mode == "light" }, OnSelect: func() { w.setPreference("theme", "light") }},
			ui.MenuItem{Text: tr("深色"), Icon: lucide.Moon, Checked: func() bool { return w.prefs.mode == "dark" }, OnSelect: func() { w.setPreference("theme", "dark") }},
		}
		themeMenu := ui.Menu{Placement: core.PlaceBottom, TestID: "theme-menu", Label: tr("主题"), Trigger: ui.Button{Variant: ui.ButtonGhost, Icon: themeIcon, Label: tr("主题")}, Children: themeItems}
		accentOpen := core.NewSignal(cx, false)
		accentDraft := core.NewSignal(cx, w.prefs.accent)
		accentNodes := []node{
			ui.ColorPicker{TestID: "accent-color-picker", Format: base.ColorFormatHex, NoAlpha: true, Value: func() core.Color {
				color, err := core.ParseColor(hexColor(accentDraft.Get()))
				if err != nil {
					color, _ = core.ParseColor(w.prefs.accent)
				}
				return color
			}, OnChange: func(_ core.Color, value string) { accentDraft.Set(value) }, OnChangeEnd: func(_ core.Color, value string) {
				accentDraft.Set(value)
				w.setAccent(value)
			}},
		}
		for start := 0; start < len(swatches); start += 6 {
			line := []node{}
			for _, hex := range swatches[start : start+6] {
				value := hex
				color, _ := core.ParseColor(value)
				line = append(line, core.View{TestID: "accent-" + strings.TrimPrefix(value, "#"), Label: value, Style: core.Style{Background: color, Width: core.Pt(24), Height: core.Pt(24), BorderWidth: 1, BorderColor: cx.Palette().Border}, OnPress: func(core.PressEvent) {
					accentDraft.Set(value)
					w.setAccent(value)
				}})
			}
			accentNodes = append(accentNodes, row(line...))
		}
		accentNodes = append(accentNodes, row(ui.Input{TestID: "accent-input", Value: accentDraft.Get, Placeholder: tr("自定义颜色"), OnChange: accentDraft.Set}, primaryBtn(tr("应用"), func() {
			w.setAccent(accentDraft.Get())
			accentOpen.Set(false)
		})))
		accentPicker := ui.Popover{Placement: core.PlaceBottom, TestID: "accent-popover", Label: tr("主题色"), Open: accentOpen.Get, OnOpenChange: func(value bool, _ base.Reason) {
			accentOpen.Set(value)
			if value {
				accentDraft.Set(w.prefs.accent)
			}
		}, Trigger: ui.Button{Variant: ui.ButtonGhost, Icon: lucide.Palette, Label: tr("主题色")}, Children: accentNodes, Style: core.Style{Width: core.Pt(300)}}
		headerControls := core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, MinWidth: core.Pt(0), FlexShrink: core.Shrink(1)}, Children: []node{
			w.projectPicker(), languageMenu, accentPicker, themeMenu,
		}}
		body := ui.ResizablePanelGroup{
			Axis: base.Horizontal, HandleLabel: tr("调整宽度"), Style: ui.FillRest,
			Panels: []base.ResizablePanel{
				{Visible: func() bool { return sidebarState().Get() }, Size: sidebarWidth.Get, OnResize: sidebarWidth.Set, MinSize: 180, Children: []node{
					ui.Sidebar{TestID: "app-sidebar", Selected: selectedPage, OnSelect: selectPage, Sections: sections},
				}},
				{MinSize: 320, Children: []node{core.Dynamic(func(cx *core.Scope) node {
					w.tick.Get()
					return w.content(cx)
				})}},
			},
		}
		return ui.PlainShell{
			Leading: []node{
				ui.IconButton{TestID: "sidebar-toggle", Icon: lucide.PanelLeft, Label: tr("侧栏"), Size: 32, OnPress: func() { s := sidebarState(); s.Set(!s.Get()) }},
				ui.Button{Variant: ui.ButtonGhost, Text: "ReqMocker", OnPress: func() { w.open("tree") }},
			},
			Actions: []node{headerControls},
			Content: []node{body, ui.Toasts{Toaster: toaster, Placement: ui.ToastBottomEnd, NoCloseOnEscape: true, CloseLabel: tr("关闭提示")}, ui.Dialog{TestID: "name-dialog", Open: w.nameDialogOpen.Get, OnOpenChange: func(open bool, _ base.Reason) {
				if !w.nameDialogBusy.Get() {
					w.nameDialogOpen.Set(open)
				}
			}, TitleFunc: func() string { return tr(w.nameDialogTitle) }, Children: []node{core.Dynamic(func(cx *core.Scope) node {
				value := core.NewSignal(cx, w.nameDialogValue)
				return ui.Input{TestID: "name-prompt-input", Placeholder: tr("输入名称"), Value: value.Get,
					Disabled: w.nameDialogBusy.Get, Invalid: func() bool { return w.nameDialogError.Get() != "" }, OnChange: func(v string) { w.nameDialogValue = v; value.Set(v); w.nameDialogError.Set("") },
					OnSubmit: func(string) { w.submitName() }}
			}), core.Dynamic(func(cx *core.Scope) node {
				if msg := w.nameDialogError.Get(); msg != "" {
					return ui.Badge{Variant: ui.BadgeDanger, Text: msg}
				}
				return core.View{}
			})}, Footer: []node{ui.Button{Variant: ui.ButtonGhost, Disabled: w.nameDialogBusy.Get, Text: tr("取消"), OnPress: func() { w.nameDialogOpen.Set(false) }}, ui.Button{Style: autoButtonStyle(), Text: tr("保存"), Disabled: w.nameDialogBusy.Get, OnPress: w.submitName}}}, ui.Dialog{TestID: "confirm-dialog", Open: w.confirmDialogOpen.Get, OnOpenChange: func(open bool, _ base.Reason) {
				w.confirmDialogOpen.Set(open)
			}, TitleFunc: func() string { return w.confirmDialogTitle }, Footer: []node{
				ui.Button{Variant: ui.ButtonGhost, Text: tr("取消"), OnPress: func() { w.confirmDialogOpen.Set(false) }},
				primaryBtn(tr("确认删除"), func() {
					w.confirmDialogOpen.Set(false)
					if w.confirmDialogSave != nil {
						w.confirmDialogSave()
					}
				}),
			}}},
		}
	})
}

const methods = "GET POST PUT PATCH DELETE HEAD OPTIONS"

var requestMethodNames = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "TRACE", "CONNECT"}

func selectStyle(width core.Points) core.Style {
	return core.Style{Width: core.Pt(width), MaxWidth: core.Pct(100), MinWidth: core.Pt(0), FlexShrink: core.Shrink(1)}
}

func choice(cx *core.Scope, p *string, options string, width core.Points) node {
	s := core.NewSignal(cx, *p)
	var values []ui.Option[string]
	for _, v := range strings.Fields(options) {
		values = append(values, ui.Option[string]{Label: v, Value: v})
	}
	return ui.Select[string]{Placement: core.PlaceBottom, Style: selectStyle(width), Value: s.Get, OnChange: func(v string) { *p = v; s.Set(v) }, Options: values}
}

func (w *workspace) projectPicker() node {
	return ui.Select[string]{Placement: core.PlaceBottom,
		Style:  selectStyle(200),
		TestID: "project-picker", Placeholder: tr("项目"), Value: func() string { w.tick.Get(); return w.project },
		OptionsFunc: func() []ui.Option[string] {
			w.tick.Get()
			var options []ui.Option[string]
			for _, p := range w.projects {
				options = append(options, ui.Option[string]{Label: str(p, "name"), Value: str(p, "id")})
			}
			return options
		},
		OnChange: func(id string) {
			if w.project == id {
				return
			}
			page := w.page
			w.api("PUT", "/settings/active-project", object{"value": id}, func(object) { w.selectProject(id, str(lookup(w.projects, id), "name")); w.open(page) })
		},
	}
}
