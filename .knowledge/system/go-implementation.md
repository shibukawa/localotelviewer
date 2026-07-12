---
id: system:go-implementation
type: system
title: Go Implementation
---
Implementation should be a Go application with embedded server, OTLP receiver, and web assets.

```yaml
language: Go
components:
  cli:
    responsibilities:
      - parse commands
      - launch child process for flow:process-wrapper
      - print endpoints
      - collect requirement:child-process-health via gopsutil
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
  - requirement:child-process-health
```
