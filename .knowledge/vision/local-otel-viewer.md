---
id: vision:local-otel-viewer
type: vision
title: Local OpenTelemetry Viewer
---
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
