# Local OpenTelemetry Viewer

Profile: `review`

| ID | Type | Title |
| --- | --- | --- |
| `vision:local-otel-viewer` | `vision` | Local OpenTelemetry Viewer |
| `policy:upstream-forwarding` | `policy` | Upstream OTLP Forwarding |
| `flow:process-wrapper` | `flow` | Process Wrapper Flow |
| `flow:standalone-collector` | `flow` | Standalone Collector Flow |
| `requirement:ephemeral-local-first` | `requirement` | Ephemeral Local First |
| `requirement:signals-scope` | `requirement` | Telemetry Signal Scope |
| `ui:web-viewer` | `ui` | Web Viewer |
| `system:go-implementation` | `system` | Go Implementation |

## vision:local-otel-viewer

Local OpenTelemetry viewer for quick inspection without managed service, database service, or heavy local stack.

```yaml
problem:
  current_state:
    - developers need large storage-backed service or hosted product for casual OpenTelemetry checks
    - setup cost is too high for local auto instrumentation experiments
  desired_state:
    - run one Go binary
    - send OpenTelemetry logs, traces, and metrics to local endpoint
    - inspect data in browser when possible
    - run application and viewer in one container when desired
    - preserve an existing upstream telemetry pipeline through best-effort forwarding
  non_goals:
    - durable observability backend
    - production retention
    - alerting
    - multi-user access
references:
  - requirement:ephemeral-local-first
  - requirement:signals-scope
  - flow:process-wrapper
  - flow:standalone-collector
  - ui:web-viewer
  - policy:upstream-forwarding
```

## policy:upstream-forwarding

Local inspection may tee accepted telemetry to the upstream OTLP destination inherited by flow:process-wrapper.

```yaml
activation:
  automatic: inherited OTEL_EXPORTER_OTLP_ENDPOINT or per-signal endpoint exists
  disabled_by: explicit no-forward flag
capture:
  before_child_override:
    - generic and per-signal endpoints
    - generic and per-signal protocols
    - headers
    - TLS and certificate settings
behavior:
  order:
    - accept into api:otlp-ingest
    - retain in data:telemetry-store
    - enqueue independent upstream export
  delivery: best effort asynchronous
  child_response: local acceptance does not wait for upstream success
  failures: visible in viewer and stderr without failing child exports
  loop_prevention: reject forwarding target equal to any local receiver endpoint
  shutdown: bounded flush timeout
signals:
  preserve: traces, metrics, and logs retain independent upstream endpoints when configured
constraints:
  - forward OTLP payload semantics, not application stdout JSON
  - do not mutate inherited parent environment
  - bound queue memory and count dropped forwarding batches
references:
  - flow:process-wrapper
  - api:otlp-ingest
  - data:telemetry-store
```

## flow:process-wrapper

`otelviewer process` starts a target with local exporter settings, preserves configured upstream OTLP settings, and serves the viewer while the target runs.

```yaml
command:
  shape: otelviewer process -- command args...
  examples:
    - otelviewer process -- go test ./...
    - otelviewer process -- npm start
steps:
  - id: start-viewer
    action: start local api:otlp-ingest and ui:web-viewer server on available loopback port
  - id: capture-upstream
    action: capture inherited OTEL_EXPORTER_OTLP_* values as policy:upstream-forwarding configuration
  - id: configure-env
    action: override child OTEL_EXPORTER_OTLP_* endpoint and protocol values to use local OTLP/HTTP
  - id: run-child
    action: exec child command and stream stdout/stderr
  - id: open-browser
    action: open ui:web-viewer URL when desktop browser launch is available
  - id: stop
    action: stop servers when child exits unless explicit keep-open flag is used
container:
  entrypoint: otelviewer process -- application args...
  topology: application child, OTLP receiver, forwarder, and HTTP viewer share one container
  ui_access: publish the configured HTTP port
  shutdown: forward signals to child, flush forwarding within timeout, then exit with child status
open_questions:
  - whether command should be `otelviewer process -- <cmd>` or `otelviewer run -- <cmd>`
  - whether browser opens by default or behind `--open`
references:
  - vision:local-otel-viewer
  - requirement:ephemeral-local-first
  - api:otlp-ingest
  - policy:upstream-forwarding
  - term:auto-instrumentation
```

## flow:standalone-collector

`otelviewer serve` runs a local OTLP receiver and browser UI so applications can point exporters at it directly.

```yaml
command:
  shape: otelviewer serve
  flags:
    - --listen
    - --otlp-grpc
    - --otlp-http
    - --ui
    - --open
usage:
  direct_env:
    OTEL_EXPORTER_OTLP_ENDPOINT: http://localhost:<port>
  docker_compose:
    role: simple sidecar or host-published collector target
    requirement: no durable volume by default
  single_container:
    role: flow:process-wrapper runs viewer and application together
steps:
  - start api:otlp-ingest
  - start ui:web-viewer
  - print endpoints and sample environment variables
  - optionally open browser
references:
  - vision:local-otel-viewer
  - requirement:ephemeral-local-first
  - policy:upstream-forwarding
```

## requirement:ephemeral-local-first

The product optimizes for immediate local feedback and may discard all telemetry when the process exits.

```yaml
requirements:
  persistence:
    default: none
    acceptable_loss: all data lost on exit
    optional_internal_store: duckdb or embedded store only if it simplifies implementation
  operation:
    install_surface: single Go CLI binary preferred
    required_external_services: none for primary workflow
    docker_compose: acceptable secondary workflow
  scale:
    target: local development session
    retention: bounded memory or short session window
references:
  - vision:local-otel-viewer
  - policy:storage-policy
```

## requirement:signals-scope

The viewer should ingest and display OpenTelemetry logs, traces, and metrics from local applications.

```yaml
signals:
  traces:
    priority: high
    display:
      - service
      - trace tree
      - span timing
      - attributes
      - events
      - status
  logs:
    priority: high
    display:
      - timestamp
      - severity
      - body
      - attributes
      - trace correlation when available
  metrics:
    priority: medium
    display:
      - name
      - type
      - resource
      - labels
      - latest value or short time series
references:
  - api:otlp-ingest
  - data:telemetry-store
  - ui:web-viewer
```

## ui:web-viewer

Web viewer provides immediate browser inspection for local OpenTelemetry data.

```yaml
views:
  overview:
    purpose: show services, signal counts, dropped counts, and recent activity
  traces:
    purpose: list traces and inspect span tree, waterfall, attributes, events, status
  logs:
    purpose: filter logs by time, severity, service, trace_id, and text
  metrics:
    purpose: inspect metric names, resources, labels, latest values, and short session trends
  correlations:
    purpose: navigate trace to related logs and logs to trace when IDs exist
interaction:
  refresh: live or polling
  filters: local in-session filters
  empty_state: show exact OTLP endpoint and env vars to send data
references:
  - requirement:signals-scope
  - data:telemetry-store
  - flow:process-wrapper
  - flow:standalone-collector
```

## system:go-implementation

Implementation should be a Go application with embedded server, OTLP receiver, and web assets.

```yaml
language: Go
components:
  cli:
    responsibilities:
      - parse commands
      - launch child process for flow:process-wrapper
      - print endpoints
  receiver:
    responsibilities:
      - implement api:otlp-ingest
      - convert OTLP protobuf payloads
  forwarder:
    responsibilities:
      - implement policy:upstream-forwarding
      - preserve upstream protocol, headers, TLS, and per-signal endpoint configuration
  store:
    responsibilities:
      - maintain data:telemetry-store
      - enforce policy:storage-policy
  ui_server:
    responsibilities:
      - serve ui:web-viewer
      - expose query endpoints or websocket stream
packaging:
  binary: single static-ish binary preferred
  web_assets: embed via Go embed
  container: one image may wrap one application and expose the viewer HTTP port
references:
  - vision:local-otel-viewer
  - api:otlp-ingest
  - data:telemetry-store
  - policy:upstream-forwarding
```

## Review Checklist

- [ ] Scope is correct.
- [ ] Missing references are resolved.
- [ ] Policies and permissions are explicit.
- [ ] Generated output is not written back as source.
