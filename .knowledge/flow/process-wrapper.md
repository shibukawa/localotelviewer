---
id: flow:process-wrapper
type: flow
title: Process Wrapper Flow
---
`localotelviewer process` starts a target with local exporter settings, preserves configured upstream OTLP settings, and serves the viewer while the target runs.

```yaml
command:
  shape: localotelviewer process -- command args...
  examples:
    - localotelviewer process -- go test ./...
    - localotelviewer process -- npm start
steps:
  - id: start-viewer
    action: start local api:otlp-ingest and ui:web-viewer server on available loopback port
  - id: capture-upstream
    action: capture inherited OTEL_EXPORTER_OTLP_* values as policy:upstream-forwarding configuration
  - id: configure-env
    action: override child OTEL_EXPORTER_OTLP_* endpoint and protocol values to use local OTLP/HTTP
  - id: run-child
    action: exec child command and stream stdout/stderr
  - id: monitor-child
    action: sample requirement:child-process-health while the child runs
  - id: open-browser
    action: open ui:web-viewer URL when desktop browser launch is available
  - id: stop
    action: stop servers when child exits unless explicit keep-open flag is used
container:
  entrypoint: localotelviewer process -- application args...
  topology: application child, OTLP receiver, forwarder, and HTTP viewer share one container
  ui_access: publish the configured HTTP port
  shutdown: forward signals to child, flush forwarding within timeout, then exit with child status
open_questions:
  - whether command should be `localotelviewer process -- <cmd>` or `localotelviewer run -- <cmd>`
  - whether browser opens by default or behind `--open`
references:
  - vision:local-otel-viewer
  - requirement:ephemeral-local-first
  - api:otlp-ingest
  - policy:upstream-forwarding
  - term:auto-instrumentation
  - requirement:child-process-health
```
