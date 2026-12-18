package desktop

import "github.com/egoist/mygo/ui"

func navigationIcon(path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24"><path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" stroke-linecap="round" d="` + path + `"/></svg>`))
}

var (
	folderIcon   = navigationIcon("M3 5h7l2 2h9v12H3z")
	overviewIcon = navigationIcon("M3 3h7v7H3z M14 3h7v7h-7z M3 14h7v7H3z M14 14h7v7h-7z")
	routesIcon   = navigationIcon("M3 3h6v6H3z M15 4h6v5h-6z M15 15h6v5h-6z M6 9v8h9 M9 6h6")
	logsIcon     = navigationIcon("M4 3h16v18H4z M8 8h8 M8 12h8 M8 16h5")
	sendIcon     = navigationIcon("M3 10L21 3l-7 18-3-8z M11 13L21 3")
	settingsIcon = navigationIcon("M3 7h4m4 0h10 M7 5h4v4H7z M3 17h10m4 0h4 M13 15h4v4h-4z")
	helpIcon     = navigationIcon("M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0 M9 9a3 3 0 1 1 5 2.2L12 13v1 M12 17v.2")
)
