---
id: policy:upstream-forwarding
type: policy
title: Upstream OTLP Forwarding
---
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
