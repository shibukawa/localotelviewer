---
id: flow:standalone-collector
type: flow
title: Standalone Collector Flow
---
`localotelviewer serve` runs a local OTLP receiver and browser UI so applications can point exporters at it directly.

```yaml
command:
  shape: localotelviewer serve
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
