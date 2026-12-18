// Package help embeds the same offline guides that Vite imports for the web UI.
package help

import _ "embed"

//go:embed help.zh-CN.md
var simplified string

//go:embed help.zh-TW.md
var traditional string

//go:embed help.en.md
var english string

func Guide(locale string) string {
	switch locale {
	case "en":
		return english
	case "zh-TW":
		return traditional
	default:
		return simplified
	}
}
