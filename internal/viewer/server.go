package viewer

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"strings"
	"time"

	processutil "github.com/shirou/gopsutil/v4/process"
	collectorlog "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	collectormetric "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	collectortrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

//go:embed web/*
var web embed.FS

type Server struct {
	listener net.Listener
	http     *http.Server
	store    *Store
}

func New(address string, max int) (*Server, error) {
	ln, err := net.Listen("tcp", address)
	if err != nil {
		return nil, fmt.Errorf("listen %s: %w", address, err)
	}
	s := &Server{listener: ln, store: NewStore(max)}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/traces", s.ingestTraces)
	mux.HandleFunc("/v1/logs", s.ingestLogs)
	mux.HandleFunc("/v1/metrics", s.ingestMetrics)
	mux.HandleFunc("/api/snapshot", s.snapshot)
	root, _ := fs.Sub(web, "web")
	mux.Handle("/", http.FileServer(http.FS(root)))
	s.http = &http.Server{Handler: security(mux)}
	go s.http.Serve(ln)
	return s, nil
}
func (s *Server) URL() string                        { return "http://" + s.listener.Addr().String() }
func (s *Server) Shutdown(ctx context.Context) error { return s.http.Shutdown(ctx) }

// MonitorProcess samples lightweight health indicators until the returned stop
// function is called. Metrics unavailable on a platform are simply omitted.
func (s *Server) MonitorProcess(pid int) func() {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		proc, err := processutil.NewProcess(int32(pid))
		if err != nil {
			return
		}
		_, _ = proc.Percent(0)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				s.store.SetProcessHealth(nil)
				return
			case <-ticker.C:
				health := &ProcessHealth{PID: int32(pid), SampledAt: time.Now()}
				health.CPUPercent, _ = proc.Percent(0)
				if memory, err := proc.MemoryInfo(); err == nil && memory != nil {
					health.MemoryBytes = memory.RSS
				}
				health.Threads, _ = proc.NumThreads()
				if files, err := proc.OpenFiles(); err == nil {
					health.OpenFiles = len(files)
				}
				if ioCounters, err := proc.IOCounters(); err == nil && ioCounters != nil {
					health.ReadBytes = ioCounters.ReadBytes
					health.WrittenBytes = ioCounters.WriteBytes
				}
				s.store.SetProcessHealth(health)
			}
		}
	}()
	return cancel
}
func security(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
func decode(r *http.Request, m proto.Message) error {
	defer r.Body.Close()
	body, err := io.ReadAll(io.LimitReader(r.Body, 32<<20))
	if err != nil {
		return err
	}
	if strings.Contains(r.Header.Get("Content-Type"), "json") {
		return protojson.Unmarshal(body, m)
	}
	return proto.Unmarshal(body, m)
}
func protobuf(w http.ResponseWriter, m proto.Message) {
	body, err := proto.Marshal(m)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "application/x-protobuf")
	w.Write(body)
}
func (s *Server) ingestTraces(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", 405)
		return
	}
	var req collectortrace.ExportTraceServiceRequest
	if err := decode(r, &req); err != nil {
		http.Error(w, "invalid OTLP payload: "+err.Error(), 400)
		return
	}
	s.store.AddTraces(req.ResourceSpans)
	protobuf(w, &collectortrace.ExportTraceServiceResponse{})
}
func (s *Server) ingestLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", 405)
		return
	}
	var req collectorlog.ExportLogsServiceRequest
	if err := decode(r, &req); err != nil {
		http.Error(w, "invalid OTLP payload: "+err.Error(), 400)
		return
	}
	s.store.AddLogs(req.ResourceLogs)
	protobuf(w, &collectorlog.ExportLogsServiceResponse{})
}
func (s *Server) ingestMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", 405)
		return
	}
	var req collectormetric.ExportMetricsServiceRequest
	if err := decode(r, &req); err != nil {
		http.Error(w, "invalid OTLP payload: "+err.Error(), 400)
		return
	}
	s.store.AddMetrics(req.ResourceMetrics)
	protobuf(w, &collectormetric.ExportMetricsServiceResponse{})
}
func (s *Server) snapshot(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(s.store.Snapshot())
}
