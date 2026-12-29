package desktop

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/waite1x/mocker/help"
)

func (a *app) helpView() {
	ui.ScrollView().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))).Children(func() {
		ui.Dynamic(func() {
			markdown.View(help.Guide(a.locale.Get()), nil).Style(s.Of(s.Width(s.Fill), s.MaxWidth(940), s.Padding(24)))
		})
	})
}
