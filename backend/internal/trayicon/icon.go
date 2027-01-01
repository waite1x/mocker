// Package trayicon provides the macOS menu bar template shared by both apps.
package trayicon

import _ "embed"

//go:generate rsvg-convert tray.svg -o tray.png

// Template is a transparent 2x mask for the 16-point status item.
//
//go:embed tray.png
var Template []byte
