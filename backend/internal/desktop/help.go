package desktop

import (
	"strings"

	layout "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waite1x/mocker/help"
)

func guideText(line string) string {
	parts := strings.Split(line, "`")
	for i := 0; i < len(parts); i += 2 {
		parts[i] = strings.ReplaceAll(parts[i], "**", "")
	}
	return strings.Join(parts, "")
}

func showHelp(lang string) {
	ui.ScrollView().Style(layout.Width(layout.Fill), layout.Grow(1), layout.Gap(10)).Children(func() {
		code := false
		for _, raw := range strings.Split(help.Guide(lang), "\n") {
			line := strings.TrimSuffix(raw, "\r")
			switch {
			case strings.HasPrefix(line, "```"):
				code = !code
			case line == "", strings.HasPrefix(line, "| ---"):
				continue
			case code:
				ui.Text(line)
			case strings.HasPrefix(line, "#"):
				ui.Text(strings.TrimLeft(line, "# ")).Style(layout.FontSize(19))
			case strings.HasPrefix(line, "|"):
				key, value, _ := strings.Cut(strings.Trim(line, "| "), "|")
				row(func() {
					ui.Text(guideText(strings.TrimSpace(key))).Style(layout.Width(230))
					ui.Text(guideText(strings.TrimSpace(value))).Style(layout.Grow(1))
				})
			default:
				ui.Text(guideText(line)).Style(layout.Width(layout.Fill))
			}
		}
	})
}
