package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/log/global"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
	"go.opentelemetry.io/otel/trace"
)

const instrumentationName = "localotelviewer/sampleapps/goapp"

type telemetry struct {
	logger         *slog.Logger
	tracer         trace.Tracer
	requests       metric.Int64Counter
	duration       metric.Float64Histogram
	activeRequests metric.Int64UpDownCounter
	shutdown       func(context.Context) error
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// OpenTelemetry setup starts here. Applications create and own their SDK providers;
	// otelviewer only redirects the exporters by setting OTEL_EXPORTER_OTLP_* variables.
	tel, err := newTelemetry(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "initialize telemetry: %v\n", err)
		os.Exit(1)
	}
	// OpenTelemetry setup ends here.

	addr := envOr("SAMPLE_ADDR", ":8080")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", tel.index)
	mux.HandleFunc("GET /work", tel.work)
	mux.HandleFunc("GET /error", tel.fail)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.Handle("GET /debug/pprof/", http.DefaultServeMux)
	mux.Handle("GET /debug/pprof/cmdline", http.DefaultServeMux)
	mux.Handle("GET /debug/pprof/profile", http.DefaultServeMux)
	mux.Handle("GET /debug/pprof/symbol", http.DefaultServeMux)
	mux.Handle("POST /debug/pprof/symbol", http.DefaultServeMux)
	mux.Handle("GET /debug/pprof/trace", http.DefaultServeMux)

	server := &http.Server{
		Addr: addr,
		// OpenTelemetry HTTP instrumentation starts here. The wrapper creates one server
		// span per request and extracts any incoming W3C trace context.
		Handler: otelhttp.NewHandler(mux, "sample-http"),
		// OpenTelemetry HTTP instrumentation ends here.
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		tel.logger.InfoContext(ctx, "sample application started", "address", addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			tel.logger.ErrorContext(ctx, "HTTP server stopped", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		tel.logger.Error("HTTP shutdown failed", "error", err)
	}
	tel.logger.Info("sample application stopped")
	// OpenTelemetry shutdown starts here. Providers flush their buffered logs,
	// metrics, and spans before the process exits.
	if err := tel.shutdown(shutdownCtx); err != nil {
		fmt.Fprintf(os.Stderr, "flush telemetry: %v\n", err)
	}
	// OpenTelemetry shutdown ends here.
}

func newTelemetry(ctx context.Context) (*telemetry, error) {
	// OpenTelemetry resource setup starts here. A Resource identifies the service
	// that produced telemetry and is shared by traces, metrics, and logs.
	res, err := resource.New(ctx,
		resource.WithFromEnv(),
		resource.WithTelemetrySDK(),
		resource.WithAttributes(
			semconv.ServiceName(envOr("OTEL_SERVICE_NAME", "otelviewer-sample")),
			semconv.ServiceVersion("0.1.0"),
			attribute.String("deployment.environment.name", "local"),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("resource: %w", err)
	}
	// OpenTelemetry resource setup ends here.

	// OpenTelemetry trace setup starts here. The OTLP/HTTP exporter reads its
	// destination, headers, and TLS options from OTEL_EXPORTER_OTLP_* variables.
	traceExporter, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("trace exporter: %w", err)
	}
	tracerProvider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(traceExporter),
		sdktrace.WithResource(res),
	)
	// Registering the provider globally lets otelhttp and other instrumentation
	// libraries create spans without receiving the provider explicitly.
	otel.SetTracerProvider(tracerProvider)
	// OpenTelemetry trace setup ends here.

	// OpenTelemetry metrics setup starts here. The periodic reader turns recorded
	// measurements into OTLP batches; two seconds keeps this demo responsive.
	metricExporter, err := otlpmetrichttp.New(ctx)
	if err != nil {
		_ = tracerProvider.Shutdown(ctx)
		return nil, fmt.Errorf("metric exporter: %w", err)
	}
	meterProvider := sdkmetric.NewMeterProvider(
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricExporter, sdkmetric.WithInterval(2*time.Second))),
		sdkmetric.WithResource(res),
	)
	otel.SetMeterProvider(meterProvider)
	// OpenTelemetry metrics setup ends here.

	// OpenTelemetry log setup starts here. Go's slog records pass through the
	// otelslog bridge into this provider and are exported as OTLP Logs.
	logExporter, err := otlploghttp.New(ctx)
	if err != nil {
		_ = meterProvider.Shutdown(ctx)
		_ = tracerProvider.Shutdown(ctx)
		return nil, fmt.Errorf("log exporter: %w", err)
	}
	loggerProvider := sdklog.NewLoggerProvider(
		sdklog.WithProcessor(sdklog.NewBatchProcessor(logExporter)),
		sdklog.WithResource(res),
	)
	global.SetLoggerProvider(loggerProvider)
	// OpenTelemetry log setup ends here.

	// OpenTelemetry propagation setup starts here. These propagators carry trace
	// identity and baggage across HTTP process boundaries.
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))
	// OpenTelemetry propagation setup ends here.

	// OpenTelemetry metric instruments start here. Instruments are long-lived;
	// request handlers only call Add or Record on them.
	meter := meterProvider.Meter(instrumentationName)
	requests, err := meter.Int64Counter("sample.requests", metric.WithDescription("Completed sample requests"))
	if err != nil {
		return nil, err
	}
	duration, err := meter.Float64Histogram("sample.request.duration", metric.WithUnit("ms"))
	if err != nil {
		return nil, err
	}
	active, err := meter.Int64UpDownCounter("sample.requests.active")
	if err != nil {
		return nil, err
	}
	// OpenTelemetry metric instruments end here.

	// OpenTelemetry application handles start here. A tracer, bridged slog logger,
	// instruments, and one combined shutdown function are retained by the app.
	tel := &telemetry{
		logger:         otelslog.NewLogger(instrumentationName),
		tracer:         tracerProvider.Tracer(instrumentationName),
		requests:       requests,
		duration:       duration,
		activeRequests: active,
		shutdown: func(ctx context.Context) error {
			return errors.Join(
				loggerProvider.Shutdown(ctx),
				meterProvider.Shutdown(ctx),
				tracerProvider.Shutdown(ctx),
			)
		},
	}
	// OpenTelemetry application handles end here.
	return tel, nil
}

func (t *telemetry) index(w http.ResponseWriter, r *http.Request) {
	t.observe(r, "index", func(ctx context.Context) error {
		t.logger.InfoContext(ctx, "index requested")
		_, err := fmt.Fprintln(w, "otelviewer sample: try /work, /error, or /debug/pprof/")
		return err
	})
}

func (t *telemetry) work(w http.ResponseWriter, r *http.Request) {
	t.observe(r, "work", func(ctx context.Context) error {
		iterations := queryInt(r, "iterations", 25000)
		orderID := fmt.Sprintf("ord-%06d", rand.IntN(1_000_000))
		itemCount := 1 + rand.IntN(8)
		amount := 25 + rand.Float64()*475
		failStage := -1
		if queryBool(r, "error", rand.IntN(100) < 12) {
			failStage = len(demoStages) - 2 + rand.IntN(2)
		}

		ctx, workflow := t.tracer.Start(ctx, "checkout.workflow",
			trace.WithAttributes(
				attribute.String("demo.order.id", orderID),
				attribute.Int("demo.items.count", itemCount),
				attribute.Float64("demo.order.amount", amount),
				attribute.Int("sample.iterations", iterations),
			),
		)
		defer workflow.End()

		started := time.Now()
		results := make([]demoStageResult, 0, len(demoStages))
		for index, name := range demoStages {
			stageCtx, stage := t.tracer.Start(ctx, "checkout."+name)
			latency := 6 + rand.IntN(30)
			if queryBool(r, "delay", true) {
				time.Sleep(time.Duration(latency) * time.Millisecond)
			}
			value := cpuWork(max(1, iterations/len(demoStages)))
			stage.SetAttributes(
				attribute.Int("demo.stage.index", index+1),
				attribute.Int("demo.stage.latency_ms", latency),
				attribute.Int64("demo.stage.result", int64(value)),
				attribute.String("demo.region", []string{"ap-northeast-1", "us-west-2", "eu-west-1"}[rand.IntN(3)]),
			)
			if index == failStage {
				err := fmt.Errorf("%s rejected order %s", name, orderID)
				stage.RecordError(err)
				stage.SetStatus(codes.Error, err.Error())
				stage.End()
				workflow.RecordError(err)
				workflow.SetStatus(codes.Error, err.Error())
				t.logger.ErrorContext(stageCtx, "checkout stage failed", "stage", name, "order_id", orderID, "error", err)
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return err
			}
			t.logger.InfoContext(stageCtx, "checkout stage completed", "stage", name, "latency_ms", latency, "order_id", orderID)
			stage.End()
			results = append(results, demoStageResult{Name: name, LatencyMS: latency})
		}
		t.logger.InfoContext(ctx, "work completed",
			"order_id", orderID,
			"items", itemCount,
			"amount", amount,
			"elapsed_ms", time.Since(started).Milliseconds(),
		)
		w.Header().Set("Content-Type", "application/json")
		return json.NewEncoder(w).Encode(map[string]any{
			"orderId": orderID, "items": itemCount, "amount": amount,
			"elapsedMs": time.Since(started).Milliseconds(), "stages": results,
		})
	})
}

var demoStages = []string{
	"authenticate", "load-customer", "catalog-lookup", "reserve-inventory", "calculate-price",
	"apply-discount", "fraud-check", "authorize-payment", "create-shipment", "send-notification",
}

type demoStageResult struct {
	Name      string `json:"name"`
	LatencyMS int    `json:"latencyMs"`
}

func (t *telemetry) fail(w http.ResponseWriter, r *http.Request) {
	t.observe(r, "error", func(ctx context.Context) error {
		err := errors.New("intentional sample failure")
		// OpenTelemetry error recording starts here. RecordError adds an exception
		// event to the active span; the Context also correlates the error log.
		span := trace.SpanFromContext(ctx)
		span.RecordError(err)
		t.logger.ErrorContext(ctx, "request failed intentionally", "error", err)
		// OpenTelemetry error recording ends here.
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return err
	})
}

func (t *telemetry) observe(r *http.Request, operation string, fn func(context.Context) error) {
	ctx := r.Context()
	// OpenTelemetry metric recording starts here. Attributes provide dimensions
	// for filtering and grouping values in the viewer.
	attrs := metric.WithAttributes(attribute.String("sample.operation", operation))
	started := time.Now()
	t.activeRequests.Add(ctx, 1, attrs)
	defer func() {
		t.activeRequests.Add(ctx, -1, attrs)
		t.requests.Add(ctx, 1, attrs)
		t.duration.Record(ctx, float64(time.Since(started).Microseconds())/1000, attrs)
	}()
	// OpenTelemetry metric recording ends here. The deferred measurements run
	// after the application handler returns.
	_ = fn(ctx)
}

func cpuWork(iterations int) uint64 {
	var result uint64
	for i := 0; i < iterations; i++ {
		result ^= uint64(rand.IntN(1_000_000)) * uint64(i+1)
	}
	return result
}

func queryInt(r *http.Request, name string, fallback int) int {
	value, err := strconv.Atoi(r.URL.Query().Get(name))
	if err != nil || value < 1 || value > 10_000_000 {
		return fallback
	}
	return value
}

func queryBool(r *http.Request, name string, fallback bool) bool {
	value := r.URL.Query().Get(name)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
