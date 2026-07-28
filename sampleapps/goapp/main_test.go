package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func TestQueryInt(t *testing.T) {
	tests := []struct {
		query string
		want  int
	}{
		{"", 10},
		{"?iterations=42", 42},
		{"?iterations=0", 10},
		{"?iterations=10000001", 10},
		{"?iterations=invalid", 10},
	}
	for _, test := range tests {
		req := httptest.NewRequest("GET", "/work"+test.query, nil)
		if got := queryInt(req, "iterations", 10); got != test.want {
			t.Errorf("query %q: got %d, want %d", test.query, got, test.want)
		}
	}
}

func TestCPUWork(t *testing.T) {
	if got := cpuWork(0); got != 0 {
		t.Fatalf("cpuWork(0) = %d, want 0", got)
	}
}

func TestQueryBool(t *testing.T) {
	req := httptest.NewRequest("GET", "/work?error=false", nil)
	if queryBool(req, "error", true) {
		t.Fatal("queryBool(error=false) = true")
	}
}

func TestTelemetryExportsAllOTLPSignals(t *testing.T) {
	var mu sync.Mutex
	received := make(map[string]int)
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		received[r.URL.Path]++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/x-protobuf")
		w.WriteHeader(http.StatusOK)
	}))
	defer receiver.Close()

	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", receiver.URL)
	t.Setenv("OTEL_EXPORTER_OTLP_PROTOCOL", "http/protobuf")
	t.Setenv("OTEL_METRIC_EXPORT_INTERVAL", "100")

	ctx := context.Background()
	tel, err := newTelemetry(ctx)
	if err != nil {
		t.Fatalf("newTelemetry: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/work?iterations=10&delay=false&error=false", nil)
	recorder := httptest.NewRecorder()
	wrapped := otelhttp.NewHandler(http.HandlerFunc(tel.work), "test-work")
	wrapped.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("work status = %d, want %d", recorder.Code, http.StatusOK)
	}

	failureRequest := httptest.NewRequest(http.MethodGet, "/work?iterations=10&delay=false&error=true", nil)
	failureRecorder := httptest.NewRecorder()
	wrapped.ServeHTTP(failureRecorder, failureRequest)
	if failureRecorder.Code != http.StatusInternalServerError {
		t.Fatalf("forced failure status = %d, want %d", failureRecorder.Code, http.StatusInternalServerError)
	}

	time.Sleep(150 * time.Millisecond)
	shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := tel.shutdown(shutdownCtx); err != nil {
		t.Fatalf("shutdown telemetry: %v", err)
	}

	for _, path := range []string{"/v1/traces", "/v1/logs", "/v1/metrics"} {
		mu.Lock()
		count := received[path]
		mu.Unlock()
		if count == 0 {
			t.Errorf("no OTLP request received at %s; received: %v", path, received)
		}
	}
}
