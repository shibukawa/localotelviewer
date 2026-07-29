package main

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/shibukawa/localotelviewer/viewer"
)

// The standard Web UI belongs to the CLI binary. Importing the public viewer
// package does not link these assets into another application.
//
//go:embed internal/viewer/web/*
var standardViewerWeb embed.FS

func standardViewerHandler() http.Handler {
	root, err := fs.Sub(standardViewerWeb, "internal/viewer/web")
	if err != nil {
		panic(err)
	}
	return http.FileServer(http.FS(root))
}

func newViewerServer(address string, max int) (*viewer.Server, error) {
	return viewer.New(address, max, viewer.WithWebHandler(standardViewerHandler()))
}
