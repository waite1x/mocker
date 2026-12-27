package desktop

import (
	"runtime"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

const (
	inputFontSize   = 14
	inputLineHeight = 20
)

// Keep the native edit control, its placeholder and caret on the same logical
// metrics. NSGo handles display scaling and the user's text size preference.
type desktopInput ui.Input

func (f desktopInput) Render(*core.Scope) node {
	style := core.Style{FontSize: inputFontSize, LineHeight: inputLineHeight, TextAlignVertical: core.TextAlignVerticalCenter, Cursor: core.CursorText, CaretColor: core.ColorText}
	if runtime.GOOS == "windows" {
		// Use one face for Latin and Chinese instead of switching metrics mid-line.
		style.FontFamily = "Microsoft YaHei UI"
	}
	if f.Multiline {
		style.TextAlignVertical = core.TextAlignVerticalTop
	}
	f.Style = style.Merge(f.Style)
	return ui.Input(f)
}

// The styled combobox creates its own field. Keep its padding, events and
// adaptive popup while styling the editable part like a standalone input.
func suggestionField(cx *core.Scope, box ui.Combobox[string]) node {
	compact := core.NewMemo(cx, func() bool { return cx.Env().Window().Width < ui.CompactWidth })
	return core.Dynamic(func(cx *core.Scope) node {
		adapt := ui.AdaptOf(cx)
		if adapt.Compact == ui.CompactAuto {
			adapt.Compact = ui.CompactOff
			if compact.Get() {
				adapt.Compact = ui.CompactOn
			}
			ui.SetAdapt(cx, adapt)
		}
		rendered := box.Render(cx)
		combo, ok := rendered.(base.Combobox)
		if !ok || combo.Field == nil {
			return rendered
		}
		field := combo.Field
		combo.Field = func(in core.Input) node {
			n := field(in)
			if input, ok := n.(ui.Input); ok {
				return desktopInput(input)
			}
			return n
		}
		return combo
	})
}
