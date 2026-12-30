package desktop

import (
	"fmt"
	"os"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var accentSwatches = []string{"#228be6", "#15aabf", "#12b886", "#40c057", "#82c91e", "#fab005", "#fd7e14", "#fa5252", "#e64980", "#be4bdb", "#7950f2", "#495057"}

func (a *app) accentSettings() {
	ui.Button("").Style(s.Width(24), s.MinWidth(24), s.Height(24), s.Radius(12), s.Background(s.Palette.Accent)).Label(a.tr("主题色")).Tooltip(a.tr("主题色")).OnClick(func() {
		a.accentDraft.Set(a.accent.Peek())
		a.accentColor.Set(s.Hex(a.accent.Peek()))
		a.accentOpen.Set(true)
	})
	ui.Dialog(a.accentOpen, func(panel ui.Element) {
		panel.Style(s.Of(s.Width(480), s.Gap(12), s.Padding(18))).Children(func() {
			ui.Text(a.tr("主题色")).Style(s.FontWeight(s.Bold), s.FontSize(18))
			ui.ColorPicker(a.accentColor).Label(a.tr("主题色")).OnChange(func() {
				a.accentDraft.Set(colorHex(a.accentColor.Peek()))
			})
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(6))).Children(func() {
				for _, color := range accentSwatches {
					color := color
					ui.Button("").Label(color).Tooltip(color).Style(s.MinWidth(0), s.Width(29), s.Height(26), s.Padding(0), s.Background(s.Hex(color))).OnClick(func() {
						a.accentDraft.Set(color)
						a.accentColor.Set(s.Hex(color))
					})
				}
			})
			ui.TextInput(a.accentDraft).Placeholder(a.tr("#228be6")).OnChange(func() {
				if color, err := s.ParseHex(a.accentDraft.Peek()); err == nil {
					a.accentColor.Set(color)
				}
			})
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Justify(s.End))).Children(func() {
				ui.Button(a.tr("取消")).OnClick(func() {
					a.accentOpen.Set(false)
					a.accentDraft.Set(a.accent.Peek())
				})
				ui.PrimaryButton(a.tr("应用")).Disabled(func() bool { return normalizeHex(a.accentDraft.Get()) == "" }).OnClick(a.applyAccent)
			})
		})
	})
}

func normalizeHex(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "#")
	if len(value) != 3 && len(value) != 6 {
		return ""
	}
	color, err := s.ParseHex(value)
	if err != nil {
		return ""
	}
	return colorHex(color)
}

func colorHex(color s.Color) string {
	return fmt.Sprintf("#%02x%02x%02x", color.R, color.G, color.B)
}

func (a *app) applyAccent() {
	value := normalizeHex(a.accentDraft.Peek())
	if value == "" {
		a.message.Set(a.tr("请输入三位或六位十六进制颜色"))
		return
	}
	if a.serverPath != "" {
		if err := os.WriteFile(a.serverPath+".accent", []byte(value), 0o600); err != nil {
			a.message.Set(err.Error())
			return
		}
	}
	a.accent.Set(value)
	a.accentDraft.Set(value)
	a.accentColor.Set(s.Hex(value))
	a.applyWindowTheme()
	a.accentOpen.Set(false)
	a.message.Set(a.tr(""))
}

func (a *app) applyWindowTheme() {
	accent := s.Hex(a.accent.Peek())
	light, dark := ui.LightTheme().WithAccent(accent), ui.DarkTheme().WithAccent(accent)
	switch a.theme.Peek() {
	case "light":
		ui.Current().SetTheme(light)
	case "dark":
		ui.Current().SetTheme(dark)
	default:
		ui.Current().SetThemes(light, dark)
	}
}
