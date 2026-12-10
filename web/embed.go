package web

import "embed"

// Files embeds the Vite build into the server executable.
//
//go:embed dist
var Files embed.FS
