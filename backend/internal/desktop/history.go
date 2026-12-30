package desktop

import (
	"context"
	"net/http"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) notifications() {
	ui.ToastViewportBase(func(v ui.Element) {
		v.Style(s.Position(s.Absolute), s.Top(68), s.Right(16), s.Gap(8))
	}, func(t ui.ToastParts) {
		t.Root.Style(s.Width(340), s.Padding(12), s.Background(s.Palette.Surface), s.Radius(8), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(t.Title).Style(flexible)
			t.CloseButton().Label(a.tr("关闭提示")).Style(flatButton).Children(func() { ui.Text("×") })
		})
	})
	ctx := ui.Current()
	ui.Effect(func() {
		if msg := a.message.Get(); msg != "" {
			ctx.AddToast(ui.Toast{Title: msg})
			a.message.Set("")
		}
	})
}

func (a *app) connectServer() {
	server, err := normalize(a.serverDraft.Peek())
	if err != nil {
		a.message.Set(err.Error())
		return
	}
	ctx := ui.Current()
	go func() {
		result, err := requestContext(context.Background(), server, http.MethodGet, "/projects", nil)
		ctx.Post(func() {
			if err != nil {
				a.message.Set(err.Error())
				return
			}
			a.saveOpenTabsFor(a.server, a.selected.Peek())
			a.server = server
			a.serverDraft.Set(server)
			saveErr := a.saveServerSettings()
			rows := make([]project, 0)
			for _, raw := range objects(result["data"]) {
				rows = append(rows, project{ID: text(raw, "id"), Name: text(raw, "name")})
			}
			a.mockPrefix.Set(defaultString(text(result, "mockPrefix"), "/mock"))
			a.projects.Set(rows)
			if len(rows) > 0 {
				a.selected.Set(rows[0].ID)
			} else {
				a.selected.Set("")
			}
			a.switchOpenTabs(server, a.selected.Peek())
			a.message.Set(errText(saveErr, a.tr("")))
			a.loadPreferences()
			a.refreshProjectData()
			a.refreshEndpoints()
			a.refreshLogs()
		})
	}()
}
