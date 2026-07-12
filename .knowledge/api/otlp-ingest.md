---
id: api:otlp-ingest
type: api
title: OTLP Ingest API
---
OTLP ingest API accepts local OpenTelemetry exports and normalizes them into data:telemetry-store.

```yaml
protocols:
  preferred:
    - OTLP/HTTP protobuf
  supported:
    - OTLP/gRPC
  optional:
    - OTLP/HTTP json
endpoints:
  grpc:
    traces: opentelemetry.proto.collector.trace.v1.TraceService/Export
    metrics: opentelemetry.proto.collector.metrics.v1.MetricsService/Export
    logs: opentelemetry.proto.collector.logs.v1.LogsService/Export
  http:
    traces: /v1/traces
    metrics: /v1/metrics
    logs: /v1/logs
behavior:
  response: success after data is accepted into memory or embedded store
  backpressure: bounded buffers with visible dropped-count metric
  auth: none by default on loopback
  fanout: accepted telemetry is stored locally and optionally sent through policy:upstream-forwarding
references:
  - requirement:signals-scope
  - data:telemetry-store
  - policy:network-policy
  - policy:upstream-forwarding
```
