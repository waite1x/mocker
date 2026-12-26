package desktop

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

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
	option := func(key, value, title string, active bool) node {
		if active {
			title = "● " + title
		}
		return ui.Button{Variant: ui.ButtonOutline, TestID: key + "-" + value, Text: title, OnPress: func() { w.setPreference(key, value) }}
	}
	p := w.prefs
	locale := func(value, title string) node { return option("locale", value, title, p.locale == value) }
	mode := func(value, title string) node { return option("theme", value, tr(title), p.mode == value) }
	nodes := []node{core.Text{Content: tr("偏好设置"), Style: ui.TypeHeading},
		label(tr("语言")), row(locale("zh-CN", "简体中文"), locale("zh-TW", "繁體中文"), locale("en", "English")),
		label(tr("外观")), row(mode("system", "跟随系统"), mode("light", "浅色"), mode("dark", "深色")),
		label(tr("主题色"))}
	for start := 0; start < len(swatches); start += 6 {
		var line []node
		for _, hex := range swatches[start : start+6] {
			c, _ := core.ParseColor(hex)
			style := core.Style{Background: c, Width: core.Pt(44), Height: core.Pt(32)}
			if hex == p.accent {
				style.BorderWidth = 3
				style.BorderColor = cx.Palette().Text
			}
			line = append(line, core.View{TestID: "accent-" + hex[1:], Label: hex, Style: style, OnPress: func(core.PressEvent) { w.setAccent(hex) }})
		}
		nodes = append(nodes, row(line...))
	}
	color := core.NewSignal(cx, p.accent)
	nodes = append(nodes, row(ui.Input{TestID: "accent-input", Value: color.Get, OnChange: color.Set, Placeholder: tr("自定义颜色")},
		primaryBtn(tr("应用"), func() { w.setAccent(color.Get()) }), btn(tr("重置"), func() { w.setAccent(defaultAccent) })))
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
