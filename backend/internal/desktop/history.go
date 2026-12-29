package desktop

import (
	"context"
	"net/http"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) statusLine() {
	ui.Show(func() bool { return a.message.Get() != "" }, func() {
		ui.Text(a.message).Style(s.TextColor(s.Palette.Danger))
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
