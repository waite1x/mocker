package web

import "embed"

// Files embeds the Vite build into the server executable.
//
//go:embed all:dist
var Files embed.FS
