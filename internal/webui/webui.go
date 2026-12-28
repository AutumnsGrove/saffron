// Package webui embeds the built SvelteKit app. Only dist/.gitkeep is committed.
package webui

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// FS returns the built app rooted at its index.html.
func FS() (fs.FS, error) { return fs.Sub(dist, "dist") }
