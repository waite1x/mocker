package desktop

import (
	layout "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	codeeditor "github.com/egoist/mygo/ui/editor"
)

func codePane(text *ui.Signal[string], language string, readOnly bool, height int) {
	buffer := codeeditor.NewBuffer(text.Peek())
	if lang := codeeditor.LanguageNamed(language); lang != nil {
		buffer.SetLanguage(lang)
	}
	state := &codeeditor.State{Buffer: buffer, ReadOnly: readOnly, SoftWrap: true}
	view := codeeditor.View(state).Style(layout.Width(layout.Fill))
	if height == 0 {
		view.Style(layout.Grow(1))
	} else {
		view.Style(layout.Height(height))
	}
	if !readOnly {
		ui.Watch(state.Version, func(_, _ uint64) { text.Set(buffer.String()) })
	}
}
