// Package webui embeds the standard viewer Web UI.
//
// The assets live here rather than in the viewer package so that importing
// viewer alone links no static files. Importing this package is the explicit
// choice to take them.
//
// The UI references its assets relatively and resolves the snapshot API
// against the served document, so it works both at the root and under a path
// prefix:
//
//	otelHandler := viewer.NewHandler(10_000, viewer.WithWebHandler(webui.Handler()))
//	mux.Handle("/telemetry/", http.StripPrefix("/telemetry", otelHandler))
package webui

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed web
var assets embed.FS

// FS returns the UI file tree, rooted at the directory holding index.html.
func FS() fs.FS {
	root, err := fs.Sub(assets, "web")
	if err != nil {
		panic(err)
	}
	return root
}

// Handler serves the UI, for mounting through viewer.WithWebHandler.
func Handler() http.Handler {
	return http.FileServer(http.FS(FS()))
}
