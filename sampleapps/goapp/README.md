# Wrapped Go Sample Application

This HTTP application is the target process for `localotelviewer process`. The application owns its OpenTelemetry SDK setup; the wrapper only supplies or overrides OTLP exporter environment variables.

It emits:

- traces for inbound HTTP requests and a ten-stage checkout workflow with randomized span attributes and latency;
- correlated structured logs through the OpenTelemetry `slog` bridge;
- request count, active request, and duration metrics;
- Go runtime profiles through standard `net/http/pprof` endpoints.

Run it directly against any OTLP/HTTP receiver:

```sh
OTEL_SERVICE_NAME=sample-api \
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318 \
OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf \
go run .
```

Run it through the viewer wrapper:

```sh
localotelviewer process -- go run ./sampleapps/goapp
```

Generate telemetry:

```sh
curl http://localhost:8080/
curl 'http://localhost:8080/work?iterations=500000'
curl http://localhost:8080/error
```

`/work` fails at a random stage on roughly 12% of requests. Add `error=false` for a guaranteed successful trace or `error=true` to force an error trace.

Inspect standard Go profiles at `http://localhost:8080/debug/pprof/`, or capture a 10-second CPU profile:

```sh
go tool pprof 'http://localhost:8080/debug/pprof/profile?seconds=10'
```

OpenTelemetry Profiles are not emitted by this sample. The signal and OTLP protocol are still in development, and the Go SDK does not currently list Profiles support. The pprof surface gives the wrapper/viewer a concrete profile source without introducing a private OTLP format.

Configuration:

- `SAMPLE_ADDR`: HTTP listen address, default `:8080`.
- `OTEL_SERVICE_NAME`: resource service name, default `localotelviewer-sample`.
- Standard `OTEL_EXPORTER_OTLP_*` variables configure all exporters.

## Container

The multi-stage image builds the Go application and copies `localotelviewer` from `ghcr.io/shibukawa/localotelviewer:latest`:

```sh
docker build -t localotelviewer-go-sample .
docker run --rm -p 8080:8080 -p 19999:19999 localotelviewer-go-sample
```

Open the sample at `http://localhost:8080` and the viewer at `http://localhost:19999`.
