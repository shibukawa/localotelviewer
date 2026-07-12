---
id: requirement:trace-log-inspection
type: requirement
title: Trace Log Inspection
---
Logs carrying a trace ID should be inspected as trace context instead of duplicate top-level activity.

```yaml
classification:
  standalone_log: trace_id absent
  correlated_log: trace_id present
activity_list:
  include: [trace, standalone_log]
  exclude: [correlated_log]
trace_detail:
  correlated_logs:
    match: log.trace_id equals selected trace.trace_id
    order: timestamp ascending
    fields: [timestamp, severity, service, body, attributes, trace_id, span_id]
  selection:
    action: selecting correlated log highlights its marker and owning span
  waterfall_marker:
    time: log.timestamp relative to trace start and end
    span: log.span_id when matched
    fallback: trace-level marker when span_id is absent or unmatched
  json:
    targets: [structured body, attributes]
    presentation: indented pretty print with preserved nesting
    overflow: scroll within detail region
references:
  - data:telemetry-store
  - ui:web-viewer
```
