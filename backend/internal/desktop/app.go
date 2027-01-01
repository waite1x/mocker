package desktop

import (
	"context"
	_ "embed"
	"log"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/google/uuid"
	"github.com/waite1x/mocker/internal/application"
	"github.com/waite1x/mocker/internal/mockapi"
	"github.com/waite1x/mocker/internal/trayicon"
)

var frame = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0))
var field = s.Of(s.Width(s.Fill), s.MinWidth(0))

//go:embed assets/reqmocker-icon.png
var trayIcon []byte

func Run() {
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	if filepath.Base(dir) == "MacOS" {
		dir = filepath.Clean(filepath.Join(dir, "../../.."))
	}
	if _, err := os.Stat(filepath.Join(dir, "portable")); err == nil {
		if err := os.Chdir(dir); err != nil {
			log.Printf("could not enter portable directory %q: %v", dir, err)
		}
	}
	if os.Getenv("REQMOCKER_HOST") == "" {
		_ = os.Setenv("REQMOCKER_HOST", "127.0.0.1")
	}
	backend, err := application.StartDesktop(nil)
	if err != nil {
		log.Printf("start local service: %v", err)
	}
	if backend != nil {
		defer backend.Close()
	}
	server := ""
	serverConfigPath := filepath.Join("data", "desktop-server")
	if backend != nil {
		host := backend.Config.Hostname
		if host == "0.0.0.0" {
			host = "127.0.0.1"
		} else if host == "::" {
			host = "::1"
		}
		server = "http://" + net.JoinHostPort(host, backend.Config.Port) + strings.TrimRight(backend.Config.BasePath, "/")
		serverConfigPath = filepath.Join(filepath.Dir(backend.Config.DatabasePath), "desktop-server")
	}
	a := newApp(server)
	a.localServer = server
	a.serverPath = serverConfigPath
	a.tabsPath = serverConfigPath + ".tabs"
	a.loadServerSettings()
	if err != nil {
		a.message.Set(err.Error())
		a.page.Set("settings")
	} else {
		a.loadProjectsAtStart()
	}
	mygo.App.OnQuit(func() { a.saveOpenTabsFor(a.server, a.selected.Peek()) })
	mygo.App.WhenReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{
			Title:          "ReqMocker",
			Width:          1240,
			Height:         820,
			MinWidth:       640,
			MinHeight:      620,
			TitleBarStyle:  mygo.TitleBarHidden,
			TitleBarHeight: 60,
			Content:        ui.View(a.view),
		})
		a.window = window
		window.OnClose(func(event *mygo.CloseEvent) {
			if !event.Quitting {
				event.PreventDefault()
				window.Hide()
			}
		})
		icon := trayIcon
		if runtime.GOOS == "darwin" {
			icon = trayicon.Template
		}
		tray, trayErr := mygo.NewTray(mygo.TrayOptions{
			ID:             "reqmocker-desktop",
			Icon:           icon,
			IconIsTemplate: runtime.GOOS == "darwin",
			ToolTip:        "ReqMocker",
			Menu: mygo.NewMenu([]*mygo.MenuItem{
				{Label: "显示窗口", Click: func(*mygo.MenuItem, *mygo.Window) {
					window.Show()
					window.Focus()
				}},
				mygo.Separator(),
				{Label: "退出 ReqMocker", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
			}),
		})
		if trayErr != nil {
			log.Printf("create desktop tray: %v", trayErr)
		} else {
			a.tray = tray
		}
		width, _ := window.Size()
		a.resize(width)
		window.OnResize(func() {
			width, _ := window.Size()
			a.resize(width)
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (a *app) resize(width int) {
	a.compact.Set(width < 768)
	a.stackMock.Set(width < 1280)
	a.collapseLibrary.Set(width < 900)
}

func newApp(server string) *app {
	a := &app{
		mockPrefix:                 ui.NewSignal("/mock"),
		promptOpen:                 ui.NewSignal(false),
		stackMock:                  ui.NewSignal(true),
		collapseLibrary:            ui.NewSignal(false),
		clientSidebar:              ui.NewSignal(float32(288)),
		collectionQuery:            ui.NewSignal(""),
		collectionTreeSelection:    ui.NewSignal(""),
		clientDrawer:               ui.NewSignal(false),
		server:                     server,
		page:                       ui.NewSignal("mocks"),
		selected:                   ui.NewSignal(""),
		projects:                   ui.NewSignalFunc([]project{}, nil),
		message:                    ui.NewSignal(""),
		projectName:                ui.NewSignal(""),
		editingID:                  ui.NewSignal(""),
		deleteOpen:                 ui.NewSignal(false),
		deleteID:                   ui.NewSignal(""),
		deleteName:                 ui.NewSignal(""),
		deleteKind:                 ui.NewSignal(""),
		recordName:                 ui.NewSignal(""),
		editingKind:                ui.NewSignal(""),
		recordID:                   ui.NewSignal(""),
		activeEnvironment:          ui.NewSignal(""),
		sendLocation:               ui.NewSignal("server"),
		variables:                  ui.NewSignalFunc([]map[string]any{}, nil),
		endpointName:               ui.NewSignal(""),
		endpointPath:               ui.NewSignal("/example"),
		endpointDescription:        ui.NewSignal(""),
		endpointVerb:               ui.NewSignal("GET"),
		endpointFolder:             ui.NewSignal(""),
		endpointEnabled:            ui.NewSignal(true),
		endpointEditingID:          ui.NewSignal(""),
		endpointSearch:             ui.NewSignal(""),
		endpointFilterMethod:       ui.NewSignal("all"),
		endpointFilterStatus:       ui.NewSignal("all"),
		endpointTreeSelection:      ui.NewSignal(""),
		endpointCursor:             ui.NewSignal(""),
		endpointTreeExpanded:       ui.NewSet[string](),
		treeMoveType:               ui.NewSignal(""),
		treeMoveID:                 ui.NewSignal(""),
		treeMoveTarget:             ui.NewSignal("root"),
		folderName:                 ui.NewSignal(""),
		folderParent:               ui.NewSignal(""),
		folderEditingID:            ui.NewSignal(""),
		folderEditName:             ui.NewSignal(""),
		variantEndpoint:            ui.NewSignal(""),
		variantID:                  ui.NewSignal(""),
		variantName:                ui.NewSignal(""),
		variantStatus:              ui.NewSignal("200"),
		variantBody:                ui.NewSignal("{\n  \"success\": true,\n  \"message\": \"Mock response\"\n}"),
		variantDetails:             ui.NewSignalFunc(mockapi.Variant{}, nil),
		variantEnabled:             ui.NewSignal(true),
		variantDelay:               ui.NewSignal("0"),
		variantType:                ui.NewSignal("json"),
		variantBodyFormat:          ui.NewSignal("json"),
		variantFolder:              ui.NewSignal(""),
		variantQuery:               ui.NewSignalFunc([]*matchDraft{}, nil),
		variantMatches:             ui.NewSignalFunc([]*matchDraft{}, nil),
		variantBodyRules:           ui.NewSignalFunc([]*matchDraft{}, nil),
		variantHeaders:             ui.NewSignalFunc([]*requestPair{}, nil),
		tabs:                       ui.NewSignalFunc([]*requestDraft{newRequestDraft("新请求")}, nil),
		activeTab:                  ui.NewSignal[*requestDraft](nil),
		clientPanel:                ui.NewSignal(0),
		clientHistory:              ui.NewSignalFunc([]map[string]any{}, nil),
		historyClearOpen:           ui.NewSignal(false),
		historyQuery:               ui.NewSignal(""),
		historyMethod:              ui.NewSignal("all"),
		historyStatus:              ui.NewSignal("all"),
		historyPeriod:              ui.NewSignal("all"),
		historyPage:                ui.NewSignal(1),
		requestTabIndex:            ui.NewSignal(0),
		requestCancels:             map[string]context.CancelFunc{},
		compact:                    ui.NewSignal(false),
		mockSplitSize:              ui.NewSignal[float32](320),
		serverDraft:                ui.NewSignal(server),
		serverCurrent:              ui.NewSignal(server),
		knownServers:               ui.NewSignalFunc([]string{}, nil),
		serverEntries:              ui.NewSignalFunc([]*serverEntry{}, nil),
		locale:                     ui.NewSignal(""),
		theme:                      ui.NewSignal("system"),
		accent:                     ui.NewSignal("#228be6"),
		accentDraft:                ui.NewSignal("#228be6"),
		accentColor:                ui.NewSignal(s.Hex("#228be6")),
		accentOpen:                 ui.NewSignal(false),
		collections:                ui.NewSignalFunc([]namedItem{}, nil),
		openAPIURL:                 ui.NewSignal(""),
		settingsCollection:         ui.NewSignal(""),
		collectionSection:          ui.NewSignal(0),
		collectionHeaders:          ui.NewSignalFunc([]*requestPair{}, nil),
		collectionAuthType:         ui.NewSignal("none"),
		collectionAuthVal:          ui.NewSignal(""),
		collectionAuthPass:         ui.NewSignal(""),
		collectionAPIName:          ui.NewSignal(""),
		collectionAPIValue:         ui.NewSignal(""),
		collectionAPIPlace:         ui.NewSignal("header"),
		collectionFolderName:       ui.NewSignal(""),
		collectionFolderParent:     ui.NewSignal(""),
		collectionFolderTarget:     ui.NewSignal(""),
		collectionEditCollectionID: ui.NewSignal(""),
		collectionEditKind:         ui.NewSignal(""),
		collectionEditID:           ui.NewSignal(""),
		collectionEditName:         ui.NewSignal(""),
		collectionMoveCollection:   ui.NewSignal(""),
		collectionMoveKind:         ui.NewSignal(""),
		collectionMoveID:           ui.NewSignal(""),
		collectionMoveParent:       ui.NewSignal(""),
		deleteCollectionID:         ui.NewSignal(""),
		environments:               ui.NewSignalFunc([]namedItem{}, nil),
		logs:                       ui.NewSignalFunc([]map[string]any{}, nil),
		logDetail:                  ui.NewSignalFunc(map[string]any{}, nil),
		logDetailTab:               ui.NewSignal(0),
		logSearch:                  ui.NewSignal(""),
		logMethod:                  ui.NewSignal(""),
		logStatus:                  ui.NewSignal(""),
		logPage:                    ui.NewSignal(1),
		logTotal:                   ui.NewSignal(0),
		endpoints:                  ui.NewSignalFunc([]mockapi.TreeEndpoint{}, nil),
		folders:                    ui.NewSignalFunc([]mockapi.Folder{}, nil),
	}
	a.activeTab.Set(a.tabs.Peek()[0])
	return a
}

func newRequestDraft(name string) *requestDraft {
	return &requestDraft{
		ID: uuid.NewString(), Name: ui.NewSignal(name), Description: ui.NewSignal(""), Method: ui.NewSignal("GET"), URL: ui.NewSignal(""), Body: ui.NewSignal(""),
		PathParams: ui.NewSignalFunc([]*requestPair{}, nil), BodyMode: ui.NewSignal("none"), FormData: ui.NewSignalFunc([]*requestPair{}, nil),
		BodyFileName: ui.NewSignal(""), BodyType: ui.NewSignal("application/octet-stream"), BodyBase64: ui.NewSignal(""),
		Section: ui.NewSignal(0), Headers: ui.NewSignalFunc([]*requestPair{}, nil), Params: ui.NewSignalFunc([]*requestPair{}, nil),
		AuthType: ui.NewSignal("inherit"), AuthValue: ui.NewSignal(""), AuthPassword: ui.NewSignal(""),
		APIKeyName: ui.NewSignal(""), APIKeyValue: ui.NewSignal(""), APIKeyPlace: ui.NewSignal("header"),
		CollectionID: ui.NewSignal(""),
		ResponseBody: ui.NewSignal(""), ResponseDisplay: ui.NewSignal(""), ResponseRaw: ui.NewSignal(false), ResponseInfo: ui.NewSignal(""),
		ResponseHeaders: ui.NewSignalFunc([]*requestPair{}, nil), ResponseFinalURL: ui.NewSignal(""),
		ResponseSize: ui.NewSignal[int64](0), ResponseDuration: ui.NewSignal[int64](0), ResponseTruncated: ui.NewSignal(false), ResponseSection: ui.NewSignal(0),
		Sending: ui.NewSignal(false), SplitSize: ui.NewSignal[float32](50),
	}
}
