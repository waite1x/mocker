package desktop

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

const defaultAccent = "#228be6"

var swatches = []string{defaultAccent, "#15aabf", "#12b886", "#40c057", "#82c91e", "#fab005", "#fd7e14", "#fa5252", "#e64980", "#be4bdb", "#7950f2", "#495057"}

type preferences struct {
	locale, mode, accent string
}

func hexColor(raw string) string {
	digits := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(raw), "#"))
	if len(digits) != 3 && len(digits) != 6 {
		return ""
	}
	for _, r := range digits {
		if !strings.ContainsRune("0123456789abcdef", r) {
			return ""
		}
	}
	if len(digits) == 3 {
		digits = strings.Repeat(digits[:1], 2) + strings.Repeat(digits[1:2], 2) + strings.Repeat(digits[2:], 2)
	}
	return "#" + digits
}

func appTheme(accent string) *core.Theme {
	theme := core.DefaultTheme().Clone()
	c, err := core.ParseColor(accent)
	if err != nil {
		c = core.RGB(0x228be6)
	}
	linear := func(v core.Color) float64 {
		f := float64(v&255) / 255
		if f <= 0.04045 {
			return f / 12.92
		}
		return math.Pow((f+0.055)/1.055, 2.4)
	}
	lum := .2126*linear(c>>24) + .7152*linear(c>>16) + .0722*linear(c>>8)
	for _, p := range []*core.Palette{&theme.Light, &theme.Dark} {
		p.Accent = c
		p.Focus = c
		p.Selection = ui.Alpha(c, .28)
		p.AccentHover = ui.Mix(c, core.RGB(0), .14)
		p.AccentPressed = ui.Mix(c, core.RGB(0), .28)
		p.AccentText = core.RGB(0xffffff)
		if lum > .179 {
			p.AccentText = core.RGB(0)
		}
		p.SetColor("accentFill", c)
	}
	return theme
}

func hostLanguage(tag string) string {
	lower := strings.ToLower(strings.ReplaceAll(tag, "_", "-"))
	for _, prefix := range []string{"zh-tw", "zh-hk", "zh-mo", "zh-hant"} {
		if strings.HasPrefix(lower, prefix) {
			return "zh-TW"
		}
	}
	if strings.HasPrefix(lower, "en") {
		return "en"
	}
	return "zh-CN"
}

func (w *workspace) applyPreferences(settings object) {
	locale := str(settings, "locale")
	switch locale {
	case "zh-CN", "zh-TW", "en":
	default:
		locale = w.hostLocale
		if locale == "" {
			locale = "zh-CN"
		}
	}
	mode := str(settings, "theme")
	switch mode {
	case "dark", "system":
	default:
		mode = "light"
	}
	if w.prefs.accent == "" {
		raw, _ := os.ReadFile(w.config + ".accent")
		w.prefs.accent = hexColor(string(raw))
		if w.prefs.accent == "" {
			w.prefs.accent = defaultAccent
		}
	}
	w.prefs.locale = locale
	w.prefs.mode = mode
	language.Store(&locale)
	w.cx.SetLocale(locale)
	w.cx.SetAppearance(map[string]core.Appearance{"light": core.AppearanceLight, "dark": core.AppearanceDark, "system": core.AppearanceSystem}[mode])
	w.cx.SetTheme(appTheme(w.prefs.accent))
	if w.localeSignal != nil {
		w.localeSignal.Set(locale)
	}
}

func (w *workspace) setPreference(key, value string) {
	w.api("PUT", "/settings/"+key, object{"value": value}, func(object) {
		settings := object{"theme": w.prefs.mode, "locale": w.prefs.locale}
		settings[key] = value
		w.applyPreferences(settings)
	})
}

func (w *workspace) setAccent(value string) {
	color := hexColor(value)
	if color == "" {
		w.message.Set(tr("请输入三位或六位十六进制颜色"))
		return
	}
	if err := os.MkdirAll(filepath.Dir(w.config), 0700); err != nil {
		w.message.Set(err.Error())
		return
	}
	if err := os.WriteFile(w.config+".accent", []byte(color), 0600); err != nil {
		w.message.Set(err.Error())
		return
	}
	w.prefs.accent = color
	w.cx.SetTheme(appTheme(color))
	w.message.Set("")
	w.redraw()
}

func (w *workspace) preferencesView(cx *core.Scope) node {

	p := w.prefs
	selectRow := func(title, id, current string, options []ui.Option[string], change func(string)) node {
		return row(grow(label(tr(title))), ui.Select[string]{TestID: id, Style: selectStyle(184), Options: options, Value: func() string { return current }, OnChange: change})
	}
	nodes := []node{core.Text{Content: tr("偏好设置"), Style: ui.TypeHeading},
		selectRow("语言", "locale-select", p.locale, []ui.Option[string]{
			{Label: "简体中文", Value: "zh-CN", TestID: "locale-zh-CN"}, {Label: "繁體中文", Value: "zh-TW", TestID: "locale-zh-TW"}, {Label: "English", Value: "en", TestID: "locale-en"},
		}, func(value string) { w.setPreference("locale", value) }),
		selectRow("主题", "theme-select", p.mode, []ui.Option[string]{
			{Label: tr("跟随系统"), Value: "system", TestID: "theme-system"}, {Label: tr("浅色"), Value: "light", TestID: "theme-light"}, {Label: tr("深色"), Value: "dark", TestID: "theme-dark"},
		}, func(value string) { w.setPreference("theme", value) }),
	}
	nodes = append(nodes, w.accentSettings(cx)...)
	nodes = append(nodes, w.serverSettings(cx)...)
	return scroll(nodes...)
}

func projectSelection(items []object, settings object) object {
	for _, key := range []string{"active-project", "mock-active-project", "http-active-project"} {
		if id := str(settings, key); id != "" {
			if p := lookup(items, id); p != nil {
				return p
			}
			break
		}
	}
	if len(items) > 0 {
		return items[0]
	}
	return nil
}

func loadStartup(ctx context.Context, server string) (object, error) {
	projects, err := call(ctx, server, "GET", "/projects", nil)
	if err != nil {
		return nil, err
	}
	if _, ok := projects["data"].([]any); !ok {
		return nil, fmt.Errorf("%s", tr("无效项目列表"))
	}
	settings, err := call(ctx, server, "GET", "/settings", nil)
	if err != nil {
		return nil, err
	}
	prefs, _ := settings["data"].(object)
	chosen := projectSelection(list(projects["data"]), prefs)
	if id := str(chosen, "id"); id != "" && id != str(prefs, "active-project") {
		if _, err = call(ctx, server, "PUT", "/settings/active-project", object{"value": id}); err != nil {
			return nil, err
		}
	}
	return object{"projects": projects, "settings": prefs, "selected": chosen}, nil
}

func (w *workspace) activate(id, name string) {
	w.api("PUT", "/settings/active-project", object{"value": id}, func(object) {
		w.selectProject(id, name)
		w.open("dashboard")
	})
}

func (w *workspace) accentSettings(cx *core.Scope) []node {
	active := w.prefs.accent
	if active == "" {
		active = defaultAccent
	}
	current, _ := core.ParseColor(active)
	open := core.NewSignal(cx, false)
	draft := core.NewSignal(cx, active)
	preview := func() core.Color {
		if c, err := core.ParseColor(hexColor(draft.Get())); err == nil {
			return c
		}
		return current
	}
	show := func() { draft.Set(active); open.Set(true) }
	trigger := core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, Width: core.Pt(184)}, Children: []node{
		core.View{TestID: "accent-preview", Style: core.Style{Background: current, Width: core.Pt(28), Height: core.Pt(28), CornerRadius: 6, BorderWidth: 1, BorderColor: core.ColorBorder}, OnPress: func(core.PressEvent) { show() }},
		grow(ui.Button{TestID: "accent-select", Variant: ui.ButtonOutline, Text: active, OnPress: show}),
	}}
	change := func(_ core.Color, value string) { draft.Set(value) }
	content := []node{ui.ColorPicker{TestID: "accent-color-picker", Format: base.ColorFormatHex, NoAlpha: true, Value: preview, OnChange: change, OnChangeEnd: change}}
	for start := 0; start < len(swatches); start += 6 {
		var line []node
		for _, hex := range swatches[start:min(start+6, len(swatches))] {
			c, _ := core.ParseColor(hex)
			line = append(line, core.View{TestID: "accent-" + hex[1:], Label: hex, Style: core.Style{Background: c, Height: core.Pt(24), FlexGrow: 1, CornerRadius: 4}, OnPress: func(core.PressEvent) { draft.Set(hex) }})
		}
		content = append(content, row(line...))
	}
	content = append(content, row(grow(desktopInput{TestID: "accent-input", Value: draft.Get, OnChange: draft.Set, Placeholder: tr("自定义颜色")}), btn(tr("重置"), func() { draft.Set(defaultAccent) })))
	return []node{row(grow(label(tr("主题色"))), trigger), ui.Dialog{TestID: "accent-dialog", Title: tr("主题色"), Open: open.Get, OnOpenChange: func(v bool, _ base.Reason) { open.Set(v) }, Children: content, Footer: []node{
		ui.Button{TestID: "accent-cancel", Text: tr("取消"), Variant: ui.ButtonGhost, OnPress: func() { open.Set(false) }},
		ui.Button{TestID: "accent-apply", Text: tr("应用"), Disabled: func() bool { return hexColor(draft.Get()) == "" }, OnPress: func() { w.setAccent(draft.Get()) }},
	}}}
}
