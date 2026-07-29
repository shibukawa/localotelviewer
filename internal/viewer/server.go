package viewer

import (
	"context"
	"encoding/json"
	"io"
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

type Handler struct {
	http  http.Handler
	store *Store
}

func NewHandler(max int, webHandler http.Handler) *Handler {
	h := &Handler{store: NewStore(max)}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/traces", h.ingestTraces)
	mux.HandleFunc("/v1/logs", h.ingestLogs)
	mux.HandleFunc("/v1/metrics", h.ingestMetrics)
	mux.HandleFunc("/api/snapshot", h.snapshot)
	if webHandler != nil {
		mux.Handle("/", webHandler)
	}
	h.http = security(mux)
	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.http.ServeHTTP(w, r)
}

// MonitorProcess samples lightweight health indicators until the returned stop
// function is called. Metrics unavailable on a platform are simply omitted.
func (h *Handler) MonitorProcess(pid int) func() {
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
				h.store.SetProcessHealth(nil)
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
				h.store.SetProcessHealth(health)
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
func (h *Handler) ingestTraces(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", 405)
		return
	}
	var req collectortrace.ExportTraceServiceRequest
	if err := decode(r, &req); err != nil {
		http.Error(w, "invalid OTLP payload: "+err.Error(), 400)
		return
	}
	h.store.AddTraces(req.ResourceSpans)
	protobuf(w, &collectortrace.ExportTraceServiceResponse{})
}
func (h *Handler) ingestLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", 405)
		return
	}
	var req collectorlog.ExportLogsServiceRequest
	if err := decode(r, &req); err != nil {
		http.Error(w, "invalid OTLP payload: "+err.Error(), 400)
		return
	}
	h.store.AddLogs(req.ResourceLogs)
	protobuf(w, &collectorlog.ExportLogsServiceResponse{})
}
func (h *Handler) ingestMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", 405)
		return
	}
	var req collectormetric.ExportMetricsServiceRequest
	if err := decode(r, &req); err != nil {
		http.Error(w, "invalid OTLP payload: "+err.Error(), 400)
		return
	}
	h.store.AddMetrics(req.ResourceMetrics)
	protobuf(w, &collectormetric.ExportMetricsServiceResponse{})
}
func (h *Handler) snapshot(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(h.store.Snapshot())
}
