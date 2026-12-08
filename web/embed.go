// Package web embeds the compiled Vue 3 SPA production assets.
package web

import "embed"

// DistFS embeds the built Vue 3 SPA from web/dist.
//
//go:embed all:dist
var DistFS embed.FS
