// Package viewer provides an embeddable local OpenTelemetry receiver and API.
//
// A Server receives OTLP/HTTP telemetry and exposes snapshots for a viewer UI.
// A caller may optionally mount a Web UI on the same address, either its own or
// the standard one from the viewer/webui subpackage. It is intended for local
// development and demonstrations, not as a production telemetry backend.
//
// A Handler can be mounted under a path prefix, and the same handler can be
// mounted at several addresses to share one store:
//
//	go (&http.Server{Handler: handler}).Serve(receiverListener)
//	mux.Handle("/telemetry/", http.StripPrefix("/telemetry", handler))
package viewer

import (
	"context"
	"fmt"
	"net"
	"net/http"

	internalviewer "github.com/shibukawa/localotelviewer/internal/viewer"
)

// Option configures a Handler or Server.
type Option func(*options)

type options struct {
	webHandler http.Handler
}

// WithWebHandler serves handler for paths not used by the OTLP receiver or
// snapshot API. Static UI assets are not linked by this package; pass
// webui.Handler from viewer/webui to serve the standard UI.
func WithWebHandler(handler http.Handler) Option {
	return func(options *options) {
		options.webHandler = handler
	}
}

// Handler receives OTLP/HTTP telemetry and serves the snapshot API. It does
// not own a listener and can be mounted in an existing HTTP server.
type Handler struct {
	handler *internalviewer.Handler
}

var _ http.Handler = (*Handler)(nil)

// NewHandler constructs a listener-independent telemetry handler.
func NewHandler(max int, handlerOptions ...Option) *Handler {
	config := options{}
	for _, option := range handlerOptions {
		if option != nil {
			option(&config)
		}
	}
	return &Handler{handler: internalviewer.NewHandler(max, config.webHandler)}
}

// ServeHTTP implements http.Handler.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.handler.ServeHTTP(w, r)
}

// MonitorProcess samples health information for pid until the returned stop
// function is called. The latest sample is exposed by the snapshot API.
func (h *Handler) MonitorProcess(pid int) func() {
	return h.handler.MonitorProcess(pid)
}

// Server owns a listener for a Handler.
type Server struct {
	listener net.Listener
	http     *http.Server
	handler  *Handler
}

// New starts a receiver listening on address and retaining at most max items
// of each telemetry type. Use "127.0.0.1:0" to let the operating system choose
// an available port. A max value less than one uses the default limit.
//
// By default only the OTLP and snapshot API routes are served. Use
// WithWebHandler to mount the standard UI from viewer/webui or a custom one.
func New(address string, max int, serverOptions ...Option) (*Server, error) {
	handler := NewHandler(max, serverOptions...)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return nil, fmt.Errorf("listen %s: %w", address, err)
	}
	server := &Server{
		listener: listener,
		handler:  handler,
		http:     &http.Server{Handler: handler},
	}
	go server.http.Serve(listener)
	return server, nil
}

// URL returns the viewer URL, including the selected port.
func (s *Server) URL() string {
	return "http://" + s.listener.Addr().String()
}

// Shutdown gracefully stops the HTTP server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}

// MonitorProcess samples health information for pid until the returned stop
// function is called. The latest sample is exposed by the snapshot API.
func (s *Server) MonitorProcess(pid int) func() {
	return s.handler.MonitorProcess(pid)
}
