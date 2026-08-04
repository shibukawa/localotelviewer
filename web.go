package main

import (
	"github.com/shibukawa/localotelviewer/viewer"
	"github.com/shibukawa/localotelviewer/viewer/webui"
)

func newViewerServer(address string, max int) (*viewer.Server, error) {
	return viewer.New(address, max, viewer.WithWebHandler(webui.Handler()))
}
