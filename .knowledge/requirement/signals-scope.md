---
id: requirement:signals-scope
type: requirement
title: Telemetry Signal Scope
---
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

