---
id: data:telemetry-store
type: data
title: Telemetry Store
---
Telemetry store keeps recent logs, traces, metrics, resources, and correlations for local UI queries.

```yaml
storage:
  default: in_memory
  optional: embedded_duckdb_if_querying_or_metric_rollups_become_simpler
entities:
  resource:
    key: resource_id
    fields:
      - service.name
      - telemetry.sdk.*
      - attributes
  trace:
    key: trace_id
    fields:
      - spans
      - root_span
      - services
      - start_time
      - duration
  span:
    key: span_id
    fields:
      - trace_id
      - parent_span_id
      - name
      - kind
      - start_time
      - end_time
      - status
      - attributes
      - events
  log:
    key: generated_id
    fields:
      - timestamp
      - severity
      - body
      - trace_id
      - span_id
      - attributes
  metric:
    key: metric_identity
    fields:
      - name
      - type
      - unit
      - datapoints
limits:
  max_items: configurable
  eviction: oldest-first by signal
  visibility: UI shows dropped and evicted counts
references:
  - requirement:ephemeral-local-first
  - requirement:signals-scope
```

