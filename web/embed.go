// Package web embeds the built frontend assets.
package web

import "embed"

// Dist contains the Vite build output. It is populated by `npm run build`.
//
//go:embed all:dist
var Dist embed.FS
